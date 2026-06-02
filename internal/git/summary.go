package git

import (
	"context"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// ListFileStats returns per-file stats for changes between base and HEAD.
func ListFileStats(ctx context.Context, repoDir, base string) ([]models.FileStat, error) {
	statusLines, err := RunLines(ctx, repoDir, "diff", "--name-status", base+"...HEAD")
	if err != nil {
		return nil, err
	}
	numLines, err := RunLines(ctx, repoDir, "diff", "--numstat", base+"...HEAD")
	if err != nil {
		return nil, err
	}
	return parseFileStats(statusLines, numLines), nil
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
