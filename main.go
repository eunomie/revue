package main

import (
	"context"
	"embed"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/eunomie/revue/internal/api"
	"github.com/eunomie/revue/internal/git"
)

// uiFS holds the built frontend (Vite output). Run `make ui` to populate it.
//
//go:embed all:ui/dist
var uiFS embed.FS

func main() {
	var (
		baseBranch string
		port       int
	)
	flag.StringVar(&baseBranch, "base", "", "Base branch for diff (auto-detected if not set)")
	flag.IntVar(&port, "port", 8080, "Port for the web server")
	flag.Parse()

	repoPath := "."
	if flag.NArg() > 0 {
		repoPath = flag.Arg(0)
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

	addr := fmt.Sprintf("localhost:%d", port)
	fmt.Printf("Revue listening on http://%s\n", addr)
	fmt.Printf("Reviewing: %s (base: %s)\n", repoPath, baseBranch)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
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
