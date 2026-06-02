package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGetCommitDetail_Staged(t *testing.T) {
	dir := dirtyRepo(t)
	detail, err := GetCommitDetail(context.Background(), dir, StagedSHA)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if detail.Subject != "Staged changes" {
		t.Errorf("expected 'Staged changes', got %q", detail.Subject)
	}
	if len(detail.Files) != 1 || detail.Files[0].Path != "new.go" {
		t.Errorf("expected staged new.go, got %+v", detail.Files)
	}
}

func TestRawPatch_Staged(t *testing.T) {
	dir := dirtyRepo(t)
	patch, err := RawPatch(context.Background(), dir, "main", "new.go", []string{StagedSHA})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(patch, "diff --git") || !strings.Contains(patch, "new.go") {
		t.Errorf("expected staged diff for new.go, got:\n%s", patch)
	}
}

func TestRawPatch_WorktreeUnstaged(t *testing.T) {
	dir := dirtyRepo(t)
	patch, err := RawPatch(context.Background(), dir, "main", "existing.go", []string{WorktreeSHA})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(patch, "existing.go") || !strings.Contains(patch, "@@") {
		t.Errorf("expected worktree diff for existing.go, got:\n%s", patch)
	}
}

func TestRawPatch_WorktreeUntracked(t *testing.T) {
	dir := dirtyRepo(t)
	patch, err := RawPatch(context.Background(), dir, "main", "untracked.go", []string{WorktreeSHA})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(patch, "untracked.go") || !strings.Contains(patch, "brand new") {
		t.Errorf("expected untracked file shown as added, got:\n%s", patch)
	}
}

func TestRawPatch_AggregateUntracked(t *testing.T) {
	dir := dirtyRepo(t)
	patch, err := RawPatch(context.Background(), dir, "main", "untracked.go", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(patch, "untracked.go") || !strings.Contains(patch, "brand new") {
		t.Errorf("expected untracked file shown as added in aggregate view, got:\n%s", patch)
	}
}

func TestPartiallyStagedSameFile(t *testing.T) {
	dir := setupRepoWithFiles(t)
	// Commit a multi-line body so staged and unstaged edits can touch disjoint
	// regions of the same file.
	base := "package main\n\nfunc A() {}\n\nfunc B() {}\n\nfunc C() {}\n"
	if err := os.WriteFile(filepath.Join(dir, "existing.go"), []byte(base), 0644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "commit", "-am", "multiline existing")

	// Stage an edit to the top region (func A).
	staged := "package main\n\nfunc A() { _ = 1 }\n\nfunc B() {}\n\nfunc C() {}\n"
	if err := os.WriteFile(filepath.Join(dir, "existing.go"), []byte(staged), 0644); err != nil {
		t.Fatal(err)
	}
	gitRun(t, dir, "add", "existing.go")

	// Edit a disjoint bottom region (func C) WITHOUT staging.
	worktree := "package main\n\nfunc A() { _ = 1 }\n\nfunc B() {}\n\nfunc C() { _ = 3 }\n"
	if err := os.WriteFile(filepath.Join(dir, "existing.go"), []byte(worktree), 0644); err != nil {
		t.Fatal(err)
	}

	// Appears in BOTH stat lists.
	stagedStats, err := StagedFileStats(context.Background(), dir)
	if err != nil {
		t.Fatalf("StagedFileStats: %v", err)
	}
	wtStats, err := WorktreeFileStats(context.Background(), dir)
	if err != nil {
		t.Fatalf("WorktreeFileStats: %v", err)
	}
	inStaged, inWt := false, false
	for _, s := range stagedStats {
		if s.Path == "existing.go" {
			inStaged = true
		}
	}
	for _, s := range wtStats {
		if s.Path == "existing.go" {
			inWt = true
		}
	}
	if !inStaged || !inWt {
		t.Fatalf("partially-staged existing.go must appear in BOTH steps: staged=%v worktree=%v", inStaged, inWt)
	}

	// Patches target DISJOINT hunks: staged touches func A (_ = 1), worktree
	// touches func C (_ = 3); neither leaks the other's change.
	stagedPatch, err := RawPatch(context.Background(), dir, "main", "existing.go", []string{StagedSHA})
	if err != nil {
		t.Fatalf("staged RawPatch: %v", err)
	}
	wtPatch, err := RawPatch(context.Background(), dir, "main", "existing.go", []string{WorktreeSHA})
	if err != nil {
		t.Fatalf("worktree RawPatch: %v", err)
	}
	// Use "+func" prefix to match added diff lines (not hunk header context).
	if !strings.Contains(stagedPatch, "+func A() { _ = 1 }") || strings.Contains(stagedPatch, "_ = 3") {
		t.Errorf("staged patch should contain only the func A change, got:\n%s", stagedPatch)
	}
	if !strings.Contains(wtPatch, "+func C() { _ = 3 }") || strings.Contains(wtPatch, "+func A() { _ = 1 }") {
		t.Errorf("worktree patch should contain only the func C change, got:\n%s", wtPatch)
	}
}
