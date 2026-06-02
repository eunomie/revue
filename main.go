package main

import (
	"context"
	"embed"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/eunomie/revue/internal/api"
	"github.com/eunomie/revue/internal/git"
)

// defaultPort is used when --port is not provided. If it is already in use, the
// server falls back to a random free port.
const defaultPort = 8080

// uiFS holds the built frontend (Vite output). Run `make ui` to populate it.
//
//go:embed all:ui/dist
var uiFS embed.FS

func main() {
	var (
		baseBranch string
		port       int
	)
	flags := flag.NewFlagSet("revue", flag.ExitOnError)
	flags.StringVar(&baseBranch, "base", "", "Base branch for diff (auto-detected if not set)")
	flags.IntVar(&port, "port", defaultPort, "Port for the web server (falls back to a random free port if busy)")

	// The stdlib flag parser stops at the first non-flag argument, which would
	// make flags placed after the repo path (e.g. `revue . --base main`) be
	// silently ignored. Collect positional args and resume parsing after each
	// one so flags work regardless of position.
	var rest []string
	for args := os.Args[1:]; ; {
		flags.Parse(args)
		args = flags.Args()
		if len(args) == 0 {
			break
		}
		rest = append(rest, args[0])
		args = args[1:]
	}

	// Track whether the user explicitly set --port: if not, we are allowed to
	// fall back to a random port when the default is already taken.
	portSet := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			portSet = true
		}
	})

	repoPath := "."
	if len(rest) > 0 {
		repoPath = rest[0]
	}
	repoPath, err := filepath.Abs(repoPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	if baseBranch == "" {
		detected, err := git.DetectBase(context.Background(), repoPath)
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\nUse --base flag to specify the base branch.\n", err)
			os.Exit(1)
		}
		baseBranch = detected
	}

	mux := http.NewServeMux()

	apiHandler := api.NewHandler(repoPath, baseBranch)
	mux.HandleFunc("/api/summary", apiHandler.HandleSummary)
	mux.HandleFunc("/api/commit", apiHandler.HandleCommit)
	mux.HandleFunc("/api/patch", apiHandler.HandlePatch)
	mux.HandleFunc("/api/file-raw", apiHandler.HandleFileRaw)

	dist, err := fs.Sub(uiFS, "ui/dist")
	if err != nil {
		log.Fatal(err)
	}
	mux.Handle("/", spaHandler(dist))

	listener, err := listen(port, portSet)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}

	actualPort := listener.Addr().(*net.TCPAddr).Port
	fmt.Printf("Revue listening on http://localhost:%d\n", actualPort)
	fmt.Printf("Reviewing: %s (base: %s)\n", repoPath, baseBranch)
	if err := http.Serve(listener, mux); err != nil {
		log.Fatal(err)
	}
}

// listen binds the web server to all interfaces on the given port. When the
// port was not set explicitly and the default port is already in use, it falls
// back to a random free port chosen by the OS.
func listen(port int, portSet bool) (net.Listener, error) {
	ln, err := net.Listen("tcp", fmt.Sprintf(":%d", port))
	if err == nil {
		return ln, nil
	}
	if portSet || !errors.Is(err, syscall.EADDRINUSE) {
		return nil, err
	}
	fmt.Fprintf(os.Stderr, "port %d is in use, falling back to a random free port\n", port)
	return net.Listen("tcp", ":0")
}

// spaHandler serves static files from the embedded build, falling back to
// index.html for unknown paths so the single-page app can handle routing.
func spaHandler(dist fs.FS) http.Handler {
	fileServer := http.FileServer(http.FS(dist))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(dist, p); err != nil {
			// Unknown path: serve the SPA shell.
			r.URL.Path = "/"
		}
		fileServer.ServeHTTP(w, r)
	})
}
