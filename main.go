package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/frontend"
)

func main() {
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

	// go-app component routing (runs in browser via WASM)
	app.Route("/", func() app.Composer { return &frontend.App{} })
	app.RunWhenOnBrowser()

	// HTTP server
	mux := http.NewServeMux()

	// API routes will be added in Task 5
	// mux.Handle("/api/", ...)

	// go-app handler serves the WASM app
	mux.Handle("/", &app.Handler{
		Name:  "Revue",
		Title: "Revue — Local Code Review",
		Styles: []string{
			"/web/app.css",
		},
	})

	addr := fmt.Sprintf(":%d", port)
	fmt.Printf("Revue listening on http://localhost%s\n", addr)
	fmt.Printf("Reviewing: %s\n", repoPath)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatal(err)
	}
}
