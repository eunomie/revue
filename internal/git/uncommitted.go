package git

import (
	"context"
	"strconv"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// Sentinel SHAs for the two synthetic "pseudo-commits" that represent
// uncommitted state. A leading ':' is invalid in a git ref, so these can never
// collide with a real object name.
const (
	StagedSHA   = ":staged:"
	WorktreeSHA = ":worktree:"
)

// IsPseudo reports whether sha is one of the uncommitted-state sentinels.
func IsPseudo(sha string) bool {
	return sha == StagedSHA || sha == WorktreeSHA
}

// HasStaged reports whether the index differs from HEAD (staged changes exist).
func HasStaged(ctx context.Context, repoDir string) (bool, error) {
	_, code, err := runAllowExit1(ctx, repoDir, "diff", "--cached", "--quiet")
	if err != nil {
		return false, err
	}
	return code == 1, nil
}

// HasWorktree reports whether the working tree has unstaged tracked changes or
// any untracked (non-ignored) files.
func HasWorktree(ctx context.Context, repoDir string) (bool, error) {
	_, code, err := runAllowExit1(ctx, repoDir, "diff", "--quiet")
	if err != nil {
		return false, err
	}
	if code == 1 {
		return true, nil
	}
	others, err := RunLines(ctx, repoDir, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return false, err
	}
	return len(others) > 0, nil
}

// StagedFileStats returns per-file stats for the index vs HEAD (HEAD -> index).
func StagedFileStats(ctx context.Context, repoDir string) ([]models.FileStat, error) {
	statusLines, err := RunLines(ctx, repoDir, "diff", "--cached", "--name-status")
	if err != nil {
		return nil, err
	}
	numLines, err := RunLines(ctx, repoDir, "diff", "--cached", "--numstat")
	if err != nil {
		return nil, err
	}
	return parseFileStats(statusLines, numLines), nil
}

// WorktreeFileStats returns per-file stats for the working tree vs the index
// (index -> worktree) plus untracked files (status "?").
func WorktreeFileStats(ctx context.Context, repoDir string) ([]models.FileStat, error) {
	statusLines, err := RunLines(ctx, repoDir, "diff", "--name-status")
	if err != nil {
		return nil, err
	}
	numLines, err := RunLines(ctx, repoDir, "diff", "--numstat")
	if err != nil {
		return nil, err
	}
	stats := parseFileStats(statusLines, numLines)
	untracked, err := untrackedFileStats(ctx, repoDir)
	if err != nil {
		return nil, err
	}
	return append(stats, untracked...), nil
}

// untrackedLineCounts returns the additions/deletions for an untracked file by
// diffing it against /dev/null. Binary files report 0/0.
func untrackedLineCounts(ctx context.Context, repoDir, path string) (int, int) {
	out, _, err := runAllowExit1(ctx, repoDir, "diff", "--no-index", "--numstat", "/dev/null", path)
	if err != nil {
		return 0, 0
	}
	fields := strings.Split(strings.TrimSpace(out), "\t")
	if len(fields) < 2 {
		return 0, 0
	}
	adds, _ := strconv.Atoi(fields[0])
	dels, _ := strconv.Atoi(fields[1])
	return adds, dels
}

// PseudoCommitDetail synthesizes a CommitDetail for a sentinel SHA.
func PseudoCommitDetail(ctx context.Context, repoDir, sha string) (*models.CommitDetail, error) {
	detail := &models.CommitDetail{SHA: sha}
	switch sha {
	case StagedSHA:
		detail.Short = "staged"
		detail.Subject = "Staged changes"
		files, err := StagedFileStats(ctx, repoDir)
		if err != nil {
			return nil, err
		}
		detail.Files = files
	case WorktreeSHA:
		detail.Short = "working"
		detail.Subject = "Working tree changes"
		files, err := WorktreeFileStats(ctx, repoDir)
		if err != nil {
			return nil, err
		}
		detail.Files = files
	}
	return detail, nil
}

// untrackedFileStats lists untracked, non-ignored files as additions with
// status "?". (Temporary home; a later task moves this into filestats.go.)
func untrackedFileStats(ctx context.Context, repoDir string) ([]models.FileStat, error) {
	others, err := RunLines(ctx, repoDir, "ls-files", "--others", "--exclude-standard")
	if err != nil {
		return nil, err
	}
	var stats []models.FileStat
	for _, path := range others {
		adds, dels := untrackedLineCounts(ctx, repoDir, path)
		stats = append(stats, models.FileStat{Path: path, Status: "?", Additions: adds, Deletions: dels})
	}
	return stats, nil
}
