package git

import (
	"context"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// ListFileStats returns per-file stats for the aggregate change set: from the
// merge-base of base and HEAD all the way to the current working tree
// (committed + staged + unstaged), plus untracked files. This is the "full"
// review view.
func ListFileStats(ctx context.Context, repoDir, base string) ([]models.FileStat, error) {
	baseSHA, err := Run(ctx, repoDir, "merge-base", base, "HEAD")
	if err != nil {
		return nil, err
	}
	baseSHA = strings.TrimSpace(baseSHA)
	statusLines, err := RunLines(ctx, repoDir, "diff", "--name-status", baseSHA)
	if err != nil {
		return nil, err
	}
	numLines, err := RunLines(ctx, repoDir, "diff", "--numstat", baseSHA)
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

// extractNewPath handles git's rename path format.
func extractNewPath(path string) string {
	// Simple case: "old.go => new.go"
	if idx := strings.Index(path, " => "); idx >= 0 {
		// Check for brace syntax: "{old => new}/rest"
		if braceStart := strings.Index(path, "{"); braceStart >= 0 {
			braceEnd := strings.Index(path, "}")
			if braceEnd > braceStart {
				prefix := path[:braceStart]
				suffix := path[braceEnd+1:]
				inner := path[braceStart+1 : braceEnd]
				parts := strings.SplitN(inner, " => ", 2)
				if len(parts) == 2 {
					return prefix + parts[1] + suffix
				}
			}
		}
		parts := strings.SplitN(path, " => ", 2)
		return parts[1]
	}
	return path
}

// BuildSummary creates the full summary for the initial load.
func BuildSummary(ctx context.Context, repoDir, base string) (*models.Summary, error) {
	branch, err := Run(ctx, repoDir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return nil, err
	}

	headSHA, err := Run(ctx, repoDir, "rev-parse", "HEAD")
	if err != nil {
		return nil, err
	}

	baseSHA, err := Run(ctx, repoDir, "merge-base", base, "HEAD")
	if err != nil {
		return nil, err
	}

	commits, err := ListCommits(ctx, repoDir, base)
	if err != nil {
		return nil, err
	}

	// Prepend uncommitted-state pseudo-commits (newest-first: worktree leads,
	// then staged) so that after the UI reverses to oldest-first they become
	// the final review steps on top of HEAD. Only present when non-empty.
	var pseudo []models.Commit
	if has, err := HasWorktree(ctx, repoDir); err != nil {
		return nil, err
	} else if has {
		pseudo = append(pseudo, models.Commit{SHA: WorktreeSHA, Short: "working", Subject: "Working tree changes"})
	}
	if has, err := HasStaged(ctx, repoDir); err != nil {
		return nil, err
	} else if has {
		pseudo = append(pseudo, models.Commit{SHA: StagedSHA, Short: "staged", Subject: "Staged changes"})
	}
	commits = append(pseudo, commits...)

	files, err := ListFileStats(ctx, repoDir, base)
	if err != nil {
		return nil, err
	}

	return &models.Summary{
		RepoPath: repoDir,
		Branch:   strings.TrimSpace(branch),
		Base:     base,
		HeadSHA:  strings.TrimSpace(headSHA),
		BaseSHA:  strings.TrimSpace(baseSHA),
		Commits:  commits,
		Files:    files,
	}, nil
}
