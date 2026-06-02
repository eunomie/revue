package git

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func setupRepoWithFiles(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	cmds := [][]string{
		{"git", "init", "-b", "main", "."},
	}
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@test.com",
			"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@test.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("setup cmd %v failed: %v\n%s", args, err, out)
		}
	}

	// Create a file and commit on main
	os.WriteFile(filepath.Join(dir, "existing.go"), []byte("package main\n"), 0644)
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-m", "init with file")

	// Create feature branch with changes
	gitRun(t, dir, "checkout", "-b", "feature")
	os.WriteFile(filepath.Join(dir, "new.go"), []byte("package main\n\nfunc New() {}\n"), 0644)
	os.WriteFile(filepath.Join(dir, "existing.go"), []byte("package main\n\nfunc Existing() {}\n"), 0644)
	gitRun(t, dir, "add", ".")
	gitRun(t, dir, "commit", "-m", "add and modify files")

	return dir
}

func gitRun(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(cmd.Environ(),
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@test.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@test.com",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, out)
	}
}

func TestListFileStats(t *testing.T) {
	dir := setupRepoWithFiles(t)
	stats, err := ListFileStats(context.Background(), dir, "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(stats) != 2 {
		t.Fatalf("expected 2 files, got %d", len(stats))
	}

	// Check we have both files
	paths := map[string]bool{}
	for _, s := range stats {
		paths[s.Path] = true
		if s.Path == "new.go" && s.Status != "A" {
			t.Errorf("expected new.go to be Added, got %s", s.Status)
		}
		if s.Path == "existing.go" && s.Status != "M" {
			t.Errorf("expected existing.go to be Modified, got %s", s.Status)
		}
	}
	if !paths["new.go"] || !paths["existing.go"] {
		t.Errorf("missing expected files: %v", paths)
	}
}

func TestBuildSummary_PseudoCommits(t *testing.T) {
	dir := dirtyRepo(t) // defined in uncommitted_test.go (same package)
	summary, err := BuildSummary(context.Background(), dir, "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(summary.Commits) < 2 {
		t.Fatalf("expected >= 2 commits incl. pseudo, got %d", len(summary.Commits))
	}
	// Newest-first: worktree leads, then staged, then the real commit(s).
	if summary.Commits[0].SHA != WorktreeSHA {
		t.Errorf("expected Commits[0] = worktree sentinel, got %q", summary.Commits[0].SHA)
	}
	if summary.Commits[1].SHA != StagedSHA {
		t.Errorf("expected Commits[1] = staged sentinel, got %q", summary.Commits[1].SHA)
	}
}

func TestBuildSummary_CleanTreeNoPseudo(t *testing.T) {
	dir := setupRepoWithFiles(t) // clean worktree
	summary, err := BuildSummary(context.Background(), dir, "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, c := range summary.Commits {
		if IsPseudo(c.SHA) {
			t.Fatalf("clean tree must have no pseudo-commits, got %q", c.SHA)
		}
	}
}

func TestListFileStats_IncludesUncommitted(t *testing.T) {
	dir := setupRepoWithFiles(t)
	// Unstaged modification + untracked file on top of the committed feature diff.
	if err := os.WriteFile(filepath.Join(dir, "existing.go"), []byte("package main\n\nfunc Existing() { _ = 2 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "untracked.go"), []byte("package main\n\n// new\n"), 0644); err != nil {
		t.Fatal(err)
	}
	stats, err := ListFileStats(context.Background(), dir, "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	got := map[string]string{}
	for _, s := range stats {
		got[s.Path] = s.Status
	}
	// Committed: new.go (A). Aggregate base->worktree: existing.go still M.
	if got["new.go"] != "A" {
		t.Errorf("expected new.go A, got %q", got["new.go"])
	}
	if got["existing.go"] != "M" {
		t.Errorf("expected existing.go M, got %q", got["existing.go"])
	}
	if got["untracked.go"] != "?" {
		t.Errorf("expected untracked.go \"?\", got %q", got["untracked.go"])
	}
}
