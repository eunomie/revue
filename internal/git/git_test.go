package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRun_GitVersion(t *testing.T) {
	out, err := Run(context.Background(), ".", "version")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("expected output from git version")
	}
}

func TestRun_InvalidRepo(t *testing.T) {
	_, err := Run(context.Background(), "/nonexistent-path-xyz", "status")
	if err == nil {
		t.Fatal("expected error for invalid repo path")
	}
}

func TestRunAllowExit1_DiffQuiet(t *testing.T) {
	dir := setupRepoWithFiles(t) // feature branch, clean worktree
	// Clean worktree: `git diff --quiet` exits 0.
	out, code, err := runAllowExit1(context.Background(), dir, "diff", "--quiet")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if code != 0 || out != "" {
		t.Fatalf("clean tree: expected (\"\", 0), got (%q, %d)", out, code)
	}

	// Dirty the worktree: `git diff --quiet` now exits 1, must NOT be an error.
	if err := os.WriteFile(filepath.Join(dir, "existing.go"), []byte("package main\n// dirty\n"), 0644); err != nil {
		t.Fatal(err)
	}
	_, code, err = runAllowExit1(context.Background(), dir, "diff", "--quiet")
	if err != nil {
		t.Fatalf("dirty tree: expected no error, got %v", err)
	}
	if code != 1 {
		t.Fatalf("dirty tree: expected exit code 1, got %d", code)
	}
}

func TestRunAllowExit1_RealError(t *testing.T) {
	_, _, err := runAllowExit1(context.Background(), "/nonexistent-path-xyz", "status")
	if err == nil {
		t.Fatal("expected error for invalid repo path")
	}
}
