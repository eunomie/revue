package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/eunomie/revue/internal/git"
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

func TestCommitHandler(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	// Resolve the feature commit's SHA.
	cmd := exec.Command("git", "rev-parse", "HEAD")
	cmd.Dir = dir
	out, err := cmd.Output()
	if err != nil {
		t.Fatalf("rev-parse: %v", err)
	}
	sha := strings.TrimSpace(string(out))

	req := httptest.NewRequest(http.MethodGet, "/api/commit?sha="+sha, nil)
	rec := httptest.NewRecorder()
	h.HandleCommit(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	var detail models.CommitDetail
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if detail.Subject == "" {
		t.Error("expected a commit subject")
	}
	if len(detail.Files) == 0 {
		t.Error("expected at least one file in the commit")
	}
}

func TestCommitHandler_InvalidSHA(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")
	req := httptest.NewRequest(http.MethodGet, "/api/commit?sha=nope", nil)
	rec := httptest.NewRecorder()
	h.HandleCommit(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid sha, got %d", rec.Code)
	}
}

func TestPatchHandler(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/patch?file=feature.go", nil)
	rec := httptest.NewRecorder()

	h.HandlePatch(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	patch := rec.Body.String()
	if !strings.Contains(patch, "diff --git") || !strings.Contains(patch, "feature.go") {
		t.Errorf("expected unified diff for feature.go, got:\n%s", patch)
	}
	if !strings.Contains(patch, "@@") {
		t.Error("expected at least one hunk header")
	}
}

func TestPatchHandler_MissingFile(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/patch", nil)
	rec := httptest.NewRecorder()

	h.HandlePatch(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400, got %d", rec.Code)
	}
}

func TestPatchHandler_PathTraversal(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/patch?file=../../etc/passwd", nil)
	rec := httptest.NewRecorder()
	h.HandlePatch(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for path traversal, got %d", rec.Code)
	}
}

func TestPatchHandler_InvalidCommit(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/patch?file=feature.go&commits=not-a-sha", nil)
	rec := httptest.NewRecorder()
	h.HandlePatch(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for invalid commit SHA, got %d", rec.Code)
	}
}

func TestFileRawHandler(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/file-raw?path=feature.go&ref=HEAD", nil)
	rec := httptest.NewRecorder()

	h.HandleFileRaw(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if rec.Body.Len() == 0 {
		t.Error("expected non-empty content")
	}
}

func TestFileRawHandler_MissingParams(t *testing.T) {
	dir := setupTestRepo(t)
	h := NewHandler(dir, "main")

	req := httptest.NewRequest(http.MethodGet, "/api/file-raw?path=feature.go", nil)
	rec := httptest.NewRecorder()
	h.HandleFileRaw(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing ref, got %d", rec.Code)
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/file-raw?ref=HEAD", nil)
	rec2 := httptest.NewRecorder()
	h.HandleFileRaw(rec2, req2)
	if rec2.Code != http.StatusBadRequest {
		t.Errorf("expected 400 for missing path, got %d", rec2.Code)
	}
}

func TestCommitHandler_StagedSentinel(t *testing.T) {
	dir := setupTestRepo(t)
	// Stage a modification so there is staged content.
	if err := os.WriteFile(filepath.Join(dir, "feature.go"), []byte("package main\n\nfunc Feature() { _ = 1 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitInDir(t, dir, "add", "feature.go")

	req := httptest.NewRequest(http.MethodGet, "/api/commit?sha="+git.StagedSHA, nil)
	rec := httptest.NewRecorder()
	NewHandler(dir, "main").HandleCommit(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for staged sentinel, got %d: %s", rec.Code, rec.Body.String())
	}
	var detail models.CommitDetail
	if err := json.NewDecoder(rec.Body).Decode(&detail); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if detail.Subject != "Staged changes" {
		t.Errorf("expected 'Staged changes', got %q", detail.Subject)
	}
}

func TestPatchHandler_StagedSentinel(t *testing.T) {
	dir := setupTestRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "feature.go"), []byte("package main\n\nfunc Feature() { _ = 1 }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	gitInDir(t, dir, "add", "feature.go")

	req := httptest.NewRequest(http.MethodGet, "/api/patch?file=feature.go&commits="+git.StagedSHA, nil)
	rec := httptest.NewRecorder()
	NewHandler(dir, "main").HandlePatch(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if !strings.Contains(rec.Body.String(), "feature.go") {
		t.Errorf("expected staged diff for feature.go, got:\n%s", rec.Body.String())
	}
}

// gitInDir runs a git command in dir for test setup.
func gitInDir(t *testing.T, dir string, args ...string) {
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
