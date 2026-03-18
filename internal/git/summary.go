package git

import (
	"context"
	"strconv"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// ListFileStats returns per-file stats for changes between base and HEAD.
func ListFileStats(ctx context.Context, repoDir, base string) ([]models.FileStat, error) {
	// Get status per file
	statusLines, err := RunLines(ctx, repoDir, "diff", "--name-status", base+"...HEAD")
	if err != nil {
		return nil, err
	}
	statusMap := make(map[string]string)
	renameMap := make(map[string]string) // newPath -> oldPath
	for _, line := range statusLines {
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		status := parts[0]
		if strings.HasPrefix(status, "R") {
			// Rename: R100\told\tnew
			if len(parts) >= 3 {
				statusMap[parts[2]] = "R"
				renameMap[parts[2]] = parts[1]
			}
		} else {
			statusMap[parts[1]] = status[:1]
		}
	}

	// Get numstat
	numLines, err := RunLines(ctx, repoDir, "diff", "--numstat", base+"...HEAD")
	if err != nil {
		return nil, err
	}

	var stats []models.FileStat
	for _, line := range numLines {
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		path := parts[2]
		// Handle renames: "old => new" or "{old => new}/path"
		if strings.Contains(path, " => ") {
			path = extractNewPath(path)
		}

		adds, _ := strconv.Atoi(parts[0])
		dels, _ := strconv.Atoi(parts[1])

		stat := models.FileStat{
			Path:      path,
			Status:    statusMap[path],
			Additions: adds,
			Deletions: dels,
		}
		if old, ok := renameMap[path]; ok {
			stat.OldPath = old
		}
		if stat.Status == "" {
			stat.Status = "M" // fallback
		}
		stats = append(stats, stat)
	}
	return stats, nil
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
