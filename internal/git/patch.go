package git

import (
	"context"
	"os/exec"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// RawPatch returns the raw unified diff (git patch text) for a specific file,
// optionally filtered by commits. The output is fed directly to the frontend's
// @pierre/diffs PatchDiff component, which parses and highlights it client-side.
//
// When commitSHAs is empty, the full base...HEAD diff is returned. With a single
// commit, just that commit's changes. With multiple commits, the range spanning
// them (a known simplification: non-contiguous selections include intermediate
// commits).
func RawPatch(ctx context.Context, repoDir, base, filePath string, commitSHAs []string) (string, error) {
	switch {
	case len(commitSHAs) == 0:
		return Run(ctx, repoDir, "diff", base+"...HEAD", "--", filePath)
	case len(commitSHAs) == 1:
		return Run(ctx, repoDir, "diff", commitSHAs[0]+"^.."+commitSHAs[0], "--", filePath)
	default:
		sorted, err := sortCommitsByTopology(ctx, repoDir, base, commitSHAs)
		if err != nil {
			return "", err
		}
		oldest := sorted[len(sorted)-1]
		newest := sorted[0]
		return Run(ctx, repoDir, "diff", oldest+"^.."+newest, "--", filePath)
	}
}

// sortCommitsByTopology returns the given SHAs sorted newest-first using git log.
func sortCommitsByTopology(ctx context.Context, repoDir, base string, shas []string) ([]string, error) {
	shaSet := make(map[string]bool, len(shas))
	for _, s := range shas {
		shaSet[s] = true
	}

	allLines, err := RunLines(ctx, repoDir, "log", "--format=%H", base+"..HEAD")
	if err != nil {
		return nil, err
	}

	var sorted []string
	for _, sha := range allLines {
		if shaSet[strings.TrimSpace(sha)] {
			sorted = append(sorted, strings.TrimSpace(sha))
		}
	}
	if len(sorted) == 0 {
		return shas, nil // fallback
	}
	return sorted, nil
}

// GetFileContentRaw returns the raw bytes of a file at a given ref. Used to
// serve binary content such as images.
func GetFileContentRaw(ctx context.Context, repoDir, filePath, ref string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", "show", ref+":"+filePath)
	cmd.Dir = repoDir
	return cmd.Output()
}

// GetFileContent returns the content of a file at a given ref.
func GetFileContent(ctx context.Context, repoDir, filePath, ref string) (*models.FileContent, error) {
	content, err := Run(ctx, repoDir, "show", ref+":"+filePath)
	if err != nil {
		return nil, err
	}
	return &models.FileContent{Path: filePath, Ref: ref, Content: content}, nil
}
