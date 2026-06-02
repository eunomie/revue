package git

import (
	"context"
	"strconv"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// parseFileStats merges paired `git diff --name-status` and `--numstat` output
// into FileStats. Renames (R) carry their old path; rows missing a status fall
// back to "M".
func parseFileStats(statusLines, numLines []string) []models.FileStat {
	statusMap := make(map[string]string)
	renameMap := make(map[string]string) // newPath -> oldPath
	for _, line := range statusLines {
		parts := strings.Split(line, "\t")
		if len(parts) < 2 {
			continue
		}
		status := parts[0]
		if strings.HasPrefix(status, "R") {
			if len(parts) >= 3 {
				statusMap[parts[2]] = "R"
				renameMap[parts[2]] = parts[1]
			}
		} else {
			statusMap[parts[1]] = status[:1]
		}
	}

	var stats []models.FileStat
	for _, line := range numLines {
		parts := strings.Split(line, "\t")
		if len(parts) < 3 {
			continue
		}
		path := parts[2]
		if strings.Contains(path, " => ") {
			path = extractNewPath(path)
		}
		adds, _ := strconv.Atoi(parts[0])
		dels, _ := strconv.Atoi(parts[1])
		stat := models.FileStat{Path: path, Status: statusMap[path], Additions: adds, Deletions: dels}
		if old, ok := renameMap[path]; ok {
			stat.OldPath = old
		}
		if stat.Status == "" {
			stat.Status = "M"
		}
		stats = append(stats, stat)
	}
	return stats
}

// untrackedFileStats lists untracked, non-ignored files as additions with
// status "?". Plain `git diff` omits them, so they are gathered separately.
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
