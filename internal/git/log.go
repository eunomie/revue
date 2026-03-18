package git

import (
	"context"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// ListCommits returns commits between base and HEAD, newest first.
func ListCommits(ctx context.Context, repoDir, base string) ([]models.Commit, error) {
	// Format: short-sha<TAB>subject<TAB>author-name
	lines, err := RunLines(ctx, repoDir, "log",
		"--format=%h\t%s\t%an",
		base+"..HEAD",
	)
	if err != nil {
		return nil, err
	}

	commits := make([]models.Commit, 0, len(lines))
	for _, line := range lines {
		parts := strings.SplitN(line, "\t", 3)
		if len(parts) < 3 {
			continue
		}
		// Also get the full SHA
		fullSHA, err := Run(ctx, repoDir, "rev-parse", parts[0])
		if err != nil {
			continue
		}
		commits = append(commits, models.Commit{
			SHA:     strings.TrimSpace(fullSHA),
			Short:   parts[0],
			Subject: parts[1],
			Author:  parts[2],
		})
	}
	return commits, nil
}
