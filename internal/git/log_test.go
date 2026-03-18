package git

import (
	"context"
	"os/exec"
	"testing"
)

func setupRepoWithCommits(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	cmds := [][]string{
		{"git", "init", "-b", "main", "."},
		{"git", "commit", "--allow-empty", "-m", "init"},
		{"git", "checkout", "-b", "feature"},
		{"git", "commit", "--allow-empty", "-m", "first change"},
		{"git", "commit", "--allow-empty", "-m", "second change"},
	}
	for _, args := range cmds {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(),
			"GIT_AUTHOR_NAME=Test",
			"GIT_AUTHOR_EMAIL=test@test.com",
			"GIT_COMMITTER_NAME=Test",
			"GIT_COMMITTER_EMAIL=test@test.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("setup cmd %v failed: %v\n%s", args, err, out)
		}
	}
	return dir
}

func TestListCommits(t *testing.T) {
	dir := setupRepoWithCommits(t)
	commits, err := ListCommits(context.Background(), dir, "main")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(commits) != 2 {
		t.Fatalf("expected 2 commits, got %d", len(commits))
	}
	if commits[0].Subject != "second change" {
		t.Errorf("expected newest first, got %q", commits[0].Subject)
	}
	if commits[1].Subject != "first change" {
		t.Errorf("expected oldest second, got %q", commits[1].Subject)
	}
}
