package git

import (
	"context"
	"os/exec"
	"testing"
)

// initTempRepo creates a temporary git repo with the given initial branch name,
// creates an initial commit, then optionally checks out a new branch.
func initTempRepo(t *testing.T, initialBranch, featureBranch string) string {
	t.Helper()
	dir := t.TempDir()

	gitEnv := []string{
		"GIT_AUTHOR_NAME=Test",
		"GIT_AUTHOR_EMAIL=test@example.com",
		"GIT_COMMITTER_NAME=Test",
		"GIT_COMMITTER_EMAIL=test@example.com",
	}

	runCmd := func(name string, args ...string) {
		t.Helper()
		cmd := exec.Command(name, args...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), gitEnv...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("command %s %v failed: %v\n%s", name, args, err, out)
		}
	}

	runCmd("git", "init", "-b", initialBranch, ".")
	runCmd("git", "config", "user.email", "test@example.com")
	runCmd("git", "config", "user.name", "Test")
	runCmd("git", "commit", "--allow-empty", "-m", "initial commit")

	if featureBranch != "" {
		runCmd("git", "checkout", "-b", featureBranch)
	}

	return dir
}

func TestDetectBase_Main(t *testing.T) {
	dir := initTempRepo(t, "main", "feature-branch")

	base, err := DetectBase(context.Background(), dir)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if base != "main" {
		t.Fatalf("expected base branch 'main', got %q", base)
	}
}

func TestDetectBase_Master(t *testing.T) {
	dir := initTempRepo(t, "master", "feature-branch")

	base, err := DetectBase(context.Background(), dir)
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if base != "master" {
		t.Fatalf("expected base branch 'master', got %q", base)
	}
}

func TestDetectBase_NotFound(t *testing.T) {
	dir := initTempRepo(t, "feature-only", "")

	_, err := DetectBase(context.Background(), dir)
	if err == nil {
		t.Fatal("expected error when no base branch found")
	}
}
