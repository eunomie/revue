package git

import (
	"context"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// GetCommitDetail returns the full message and per-file stats for a single
// commit (the diff of that commit against its parent). Used by commit-by-commit
// review mode.
func GetCommitDetail(ctx context.Context, repoDir, sha string) (*models.CommitDetail, error) {
	if IsPseudo(sha) {
		return PseudoCommitDetail(ctx, repoDir, sha)
	}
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
	numLines, err := RunLines(ctx, repoDir, "diff-tree", "--no-commit-id", "--numstat", "-r", sha)
	if err != nil {
		return nil, err
	}
	return parseFileStats(statusLines, numLines), nil
}
