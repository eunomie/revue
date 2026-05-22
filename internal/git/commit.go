package git

import (
	"context"
	"strconv"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// GetCommitDetail returns the full message and per-file stats for a single
// commit (the diff of that commit against its parent). Used by commit-by-commit
// review mode.
func GetCommitDetail(ctx context.Context, repoDir, sha string) (*models.CommitDetail, error) {
	// %h short, %an author, %aI ISO date, %s subject, %b body — NUL-separated.
	out, err := Run(ctx, repoDir, "show", "-s", "--format=%h%x00%an%x00%aI%x00%s%x00%b", sha)
	if err != nil {
		return nil, err
	}
	parts := strings.SplitN(strings.TrimRight(out, "\n"), "\x00", 5)
	detail := &models.CommitDetail{SHA: sha}
	if len(parts) > 0 {
		detail.Short = parts[0]
	}
	if len(parts) > 1 {
		detail.Author = parts[1]
	}
	if len(parts) > 2 {
		detail.Date = parts[2]
	}
	if len(parts) > 3 {
		detail.Subject = parts[3]
	}
	if len(parts) > 4 {
		detail.Body = strings.TrimSpace(parts[4])
	}

	files, err := listCommitFiles(ctx, repoDir, sha)
	if err != nil {
		return nil, err
	}
	detail.Files = files
	return detail, nil
}

// listCommitFiles returns per-file stats for a single commit using diff-tree,
// which handles the root commit (no parent) gracefully.
func listCommitFiles(ctx context.Context, repoDir, sha string) ([]models.FileStat, error) {
	statusLines, err := RunLines(ctx, repoDir, "diff-tree", "--no-commit-id", "--name-status", "-r", sha)
	if err != nil {
		return nil, err
	}
	statusMap := make(map[string]string)
	renameMap := make(map[string]string)
	for _, line := range statusLines {
		fields := strings.Split(line, "\t")
		if len(fields) < 2 {
			continue
		}
		status := fields[0]
		if strings.HasPrefix(status, "R") && len(fields) >= 3 {
			statusMap[fields[2]] = "R"
			renameMap[fields[2]] = fields[1]
		} else {
			statusMap[fields[1]] = status[:1]
		}
	}

	numLines, err := RunLines(ctx, repoDir, "diff-tree", "--no-commit-id", "--numstat", "-r", sha)
	if err != nil {
		return nil, err
	}

	var stats []models.FileStat
	for _, line := range numLines {
		fields := strings.Split(line, "\t")
		if len(fields) < 3 {
			continue
		}
		path := fields[2]
		if strings.Contains(path, " => ") {
			path = extractNewPath(path)
		}
		adds, _ := strconv.Atoi(fields[0])
		dels, _ := strconv.Atoi(fields[1])
		stat := models.FileStat{Path: path, Status: statusMap[path], Additions: adds, Deletions: dels}
		if old, ok := renameMap[path]; ok {
			stat.OldPath = old
		}
		if stat.Status == "" {
			stat.Status = "M"
		}
		stats = append(stats, stat)
	}
	return stats, nil
}
