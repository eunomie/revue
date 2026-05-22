package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eunomie/revue/internal/api"
	"github.com/eunomie/revue/internal/models"
)

func setupIntegrationRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	env := []string{
		"GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@test.com",
		"GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@test.com",
	}

	run := func(args ...string) {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Dir = dir
		cmd.Env = append(cmd.Environ(), env...)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("cmd %v failed: %v\n%s", args, err, out)
		}
	}

	run("git", "init", "-b", "main", ".")

	// Initial files on main
	os.MkdirAll(filepath.Join(dir, "src"), 0755)
	os.WriteFile(filepath.Join(dir, "src/main.go"), []byte("package main\n\nfunc main() {}\n"), 0644)
	os.WriteFile(filepath.Join(dir, "src/utils.go"), []byte("package main\n"), 0644)
	run("git", "add", ".")
	run("git", "commit", "-m", "initial commit")

	// Feature branch
	run("git", "checkout", "-b", "feature/auth")
	os.WriteFile(filepath.Join(dir, "src/auth.go"), []byte("package main\n\nfunc Auth() error {\n\treturn nil\n}\n"), 0644)
	os.WriteFile(filepath.Join(dir, "src/main.go"), []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(Auth())\n}\n"), 0644)
	run("git", "add", ".")
	run("git", "commit", "-m", "add auth")

	os.WriteFile(filepath.Join(dir, "src/auth.go"), []byte("package main\n\nimport \"errors\"\n\nfunc Auth() error {\n\treturn errors.New(\"unimplemented\")\n}\n"), 0644)
	run("git", "add", ".")
	run("git", "commit", "-m", "implement auth error")

	return dir
}

func TestIntegration_FullWorkflow(t *testing.T) {
	dir := setupIntegrationRepo(t)
	h := api.NewHandler(dir, "main")

	// 1. Get summary
	req := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
	w := httptest.NewRecorder()
	h.HandleSummary(w, req)

	if w.Code != 200 {
		t.Fatalf("summary: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	var summary models.Summary
	if err := json.Unmarshal(w.Body.Bytes(), &summary); err != nil {
		t.Fatalf("failed to parse summary: %v", err)
	}

	if summary.Branch != "feature/auth" {
		t.Errorf("expected branch feature/auth, got %s", summary.Branch)
	}
	if len(summary.Commits) != 2 {
		t.Errorf("expected 2 commits, got %d", len(summary.Commits))
	}
	if len(summary.Files) < 2 {
		t.Errorf("expected at least 2 changed files, got %d", len(summary.Files))
	}

	// 2. Get the raw patch for a file (fed to @pierre/diffs on the frontend)
	req = httptest.NewRequest(http.MethodGet, "/api/patch?file=src/auth.go", nil)
	w = httptest.NewRecorder()
	h.HandlePatch(w, req)

	if w.Code != 200 {
		t.Fatalf("patch: expected 200, got %d: %s", w.Code, w.Body.String())
	}

	patch := w.Body.String()
	if !strings.Contains(patch, "diff --git") || !strings.Contains(patch, "src/auth.go") {
		t.Errorf("expected a unified diff for src/auth.go, got:\n%s", patch)
	}
	if !strings.Contains(patch, "@@") {
		t.Error("expected at least one hunk header in the patch")
	}

	// 3. Path traversal is rejected
	req = httptest.NewRequest(http.MethodGet, "/api/patch?file=../etc/passwd", nil)
	w = httptest.NewRecorder()
	h.HandlePatch(w, req)
	if w.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for path traversal, got %d", w.Code)
	}
}
