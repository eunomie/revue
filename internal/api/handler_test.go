package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/eunomie/revue/internal/models"
)

// setupTestRepo creates a temp git repo with main + feature branch for testing.
func setupTestRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	gitCmd := func(args ...string) {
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

	gitCmd("init", "-b", "main", ".")

	// Initial commit on main
	if err := os.WriteFile(filepath.Join(dir, "base.go"), []byte("package main\n"), 0644); err != nil {
		t.Fatalf("write base.go: %v", err)
	}
	gitCmd("add", ".")
	gitCmd("commit", "-m", "initial commit on main")

	// Feature branch with a new file and modified file
	gitCmd("checkout", "-b", "feature")
	if err := os.WriteFile(filepath.Join(dir, "feature.go"), []byte("package main\n\nfunc Feature() {}\n"), 0644); err != nil {
		t.Fatalf("write feature.go: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "base.go"), []byte("package main\n\nfunc Base() {}\n"), 0644); err != nil {
		t.Fatalf("write base.go: %v", err)
	}
	gitCmd("add", ".")
	gitCmd("commit", "-m", "add feature and update base")

	return dir
}

func TestSummaryHandler(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/summary", nil)
	rec := httptest.NewRecorder()

	h.HandleSummary(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var summary models.Summary
	if err := json.NewDecoder(rec.Body).Decode(&summary); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if summary.Branch != "feature" {
		t.Errorf("expected branch 'feature', got %q", summary.Branch)
	}
	if len(summary.Commits) == 0 {
		t.Error("expected at least one commit")
	}
	if len(summary.Files) == 0 {
		t.Error("expected at least one file")
	}
}

func TestDiffHandler(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/diff?file=feature.go", nil)
	rec := httptest.NewRecorder()

	h.HandleDiff(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var diff models.DiffFile
	if err := json.NewDecoder(rec.Body).Decode(&diff); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if diff.Path != "feature.go" {
		t.Errorf("expected path 'feature.go', got %q", diff.Path)
	}
	if len(diff.Hunks) == 0 {
		t.Error("expected at least one hunk")
	}
}

func TestDiffHandler_MissingFile(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/diff", nil)
	rec := httptest.NewRecorder()

	h.HandleDiff(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestFileHandler(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/file?path=feature.go&ref=HEAD", nil)
	rec := httptest.NewRecorder()

	h.HandleFile(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var content models.FileContent
	if err := json.NewDecoder(rec.Body).Decode(&content); err != nil {
		t.Fatalf("decode response: %v", err)
	}

	if content.Path != "feature.go" {
		t.Errorf("expected path 'feature.go', got %q", content.Path)
	}
	if content.Content == "" {
		t.Error("expected non-empty content")
	}
}

func TestFileHandler_MissingParams(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	// Missing ref
	req := httptest.NewRequest(http.MethodGet, "/api/file?path=feature.go", nil)
	rec := httptest.NewRecorder()
	h.HandleFile(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing ref, got %d", rec.Code)
	}

	// Missing path
	req2 := httptest.NewRequest(http.MethodGet, "/api/file?ref=HEAD", nil)
	rec2 := httptest.NewRecorder()
	h.HandleFile(rec2, req2)
	if rec2.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing path, got %d", rec2.Code)
	}
}
