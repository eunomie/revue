package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/frontend"
	"github.com/eunomie/revue/internal/api"
	"github.com/eunomie/revue/internal/git"
)

func main() {
	// go-app client routing — must be first, before any server-side logic.
	// In the browser (WASM), RunWhenOnBrowser starts the client app and never returns.
	// On the server, it's a no-op and execution continues below.
	app.Route("/", func() app.Composer { return &frontend.App{} })
	app.RunWhenOnBrowser()

	var (
		baseBranch string
		port       int
	)
	flag.StringVar(&baseBranch, "base", "", "Base branch for diff (auto-detected if not set)")
	flag.IntVar(&port, "port", 8080, "Port for the web server")
	flag.Parse()

	// Determine repo path: positional arg or cwd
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

	// HTTP server
	mux := http.NewServeMux()

	apiHandler := api.NewHandler(repoPath, baseBranch)
	mux.HandleFunc("/api/summary", apiHandler.HandleSummary)
	mux.HandleFunc("/api/diff", apiHandler.HandleDiff)
	mux.HandleFunc("/api/file", apiHandler.HandleFile)

	// go-app handler serves the WASM app
	handler := &app.Handler{
		Name:  "Revue",
		Title: "Revue — Local Code Review",
		Styles: []string{
			"https://fonts.googleapis.com/css2?family=Material+Symbols+Outlined:opsz,wght,FILL,GRAD@20,400,0,0",
			"/web/app.css",
		},
	}
	// If REVUE_RESOURCES_DIR is set, serve web resources from that directory
	// (used in Docker where the working directory is /src for repo mounts)
	if resDir := os.Getenv("REVUE_RESOURCES_DIR"); resDir != "" {
		handler.Resources = app.LocalDir(resDir)
	}
	mux.Handle("/", handler)

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Revue listening on http://localhost%s\n", addr)
	fmt.Printf("Reviewing: %s\n", repoPath)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
