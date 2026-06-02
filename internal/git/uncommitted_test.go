package git

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// dirtyRepo returns a feature-branch repo (from setupRepoWithFiles) with one
// staged modification, one unstaged modification, and one untracked file.
func dirtyRepo(t *testing.T) string {
	t.Helper()
	dir := setupRepoWithFiles(t)
	// Staged modification of new.go.
	if err := os.WriteFile(filepath.Join(dir, "new.go"), []byte("package main\n\nfunc New() { _ = 1 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "add", "new.go")
	// Unstaged modification of existing.go.
	if err := os.WriteFile(filepath.Join(dir, "existing.go"), []byte("package main\n\nfunc Existing() { _ = 2 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// Untracked file.
	if err := os.WriteFile(filepath.Join(dir, "untracked.go"), []byte("package main\n\n// brand new\n"), 0644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestHasStagedAndWorktree(t *testing.T) {
	clean := setupRepoWithFiles(t)
	if s, err := HasStaged(context.Background(), clean); err != nil || s {
		t.Fatalf("clean: HasStaged = (%v, %v), want (false, nil)", s, err)
	}
	if w, err := HasWorktree(context.Background(), clean); err != nil || w {
		t.Fatalf("clean: HasWorktree = (%v, %v), want (false, nil)", w, err)
	}

	dir := dirtyRepo(t)
	if s, err := HasStaged(context.Background(), dir); err != nil || !s {
		t.Fatalf("dirty: HasStaged = (%v, %v), want (true, nil)", s, err)
	}
	if w, err := HasWorktree(context.Background(), dir); err != nil || !w {
		t.Fatalf("dirty: HasWorktree = (%v, %v), want (true, nil)", w, err)
	}

	// Untracked-only: no staged or unstaged tracked changes, just a new file.
	// Exercises HasWorktree's ls-files fallback (the diff --quiet branch is clean).
	untrackedOnly := setupRepoWithFiles(t)
	if err := os.WriteFile(filepath.Join(untrackedOnly, "newfile.go"), []byte("package main\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if s, err := HasStaged(context.Background(), untrackedOnly); err != nil || s {
		t.Fatalf("untracked-only: HasStaged = (%v, %v), want (false, nil)", s, err)
	}
	if w, err := HasWorktree(context.Background(), untrackedOnly); err != nil || !w {
		t.Fatalf("untracked-only: HasWorktree = (%v, %v), want (true, nil)", w, err)
	}
}

func TestStagedFileStats(t *testing.T) {
	dir := dirtyRepo(t)
	stats, err := StagedFileStats(context.Background(), dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stats) != 1 || stats[0].Path != "new.go" || stats[0].Status != "M" {
		t.Fatalf("expected only staged new.go (M), got %+v", stats)
	}
}

func TestWorktreeFileStats(t *testing.T) {
	dir := dirtyRepo(t)
	stats, err := WorktreeFileStats(context.Background(), dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := map[string]string{}
	for _, s := range stats {
		got[s.Path] = s.Status
	}
	if got["existing.go"] != "M" {
		t.Errorf("expected existing.go modified in worktree, got %q", got["existing.go"])
	}
	if got["untracked.go"] != "?" {
		t.Errorf("expected untracked.go status \"?\", got %q", got["untracked.go"])
	}
	var untrackedAdds int
	for _, s := range stats {
		if s.Path == "untracked.go" {
			untrackedAdds = s.Additions
		}
	}
	if untrackedAdds == 0 {
		t.Errorf("expected untracked.go to report additions > 0, got 0")
	}
	if _, ok := got["new.go"]; ok {
		t.Errorf("staged-only new.go must NOT appear in worktree stats: %+v", stats)
	}
}

func TestIsPseudo(t *testing.T) {
	if !IsPseudo(StagedSHA) || !IsPseudo(WorktreeSHA) {
		t.Fatal("sentinels must be pseudo")
	}
	if IsPseudo("deadbeef") {
		t.Fatal("real sha must not be pseudo")
	}
}
