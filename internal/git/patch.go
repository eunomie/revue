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
// Sentinel handling: :staged: maps to git diff --cached; :worktree: maps to the
// unstaged diff (with a no-index fallback for untracked files).
//
// When commitSHAs is empty, the aggregate merge-base→worktree diff is returned
// (untracked files fall back to a no-index diff). With a single real commit, just
// that commit's changes. With multiple commits, the range spanning them (a known
// simplification: non-contiguous selections include intermediate commits).
func RawPatch(ctx context.Context, repoDir, base, filePath string, commitSHAs []string) (string, error) {
	switch {
	case len(commitSHAs) == 1 && commitSHAs[0] == StagedSHA:
		return Run(ctx, repoDir, "diff", "--cached", "--", filePath)
	case len(commitSHAs) == 1 && commitSHAs[0] == WorktreeSHA:
		return worktreePatch(ctx, repoDir, filePath)
	case len(commitSHAs) == 0:
		baseSHA, err := Run(ctx, repoDir, "merge-base", base, "HEAD")
		if err != nil {
			return "", err
		}
		return aggregatePatch(ctx, repoDir, strings.TrimSpace(baseSHA), filePath)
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

// worktreePatch returns the unstaged diff for a file (index -> worktree). For an
// untracked file `git diff` is empty, so it is shown in full as an addition via
// a no-index diff against /dev/null. (Only files present in WorktreeFileStats —
// unstaged-tracked or untracked — are ever requested here.)
func worktreePatch(ctx context.Context, repoDir, filePath string) (string, error) {
	out, err := Run(ctx, repoDir, "diff", "--", filePath)
	if err != nil {
		return "", err
	}
	if out != "" {
		return out, nil
	}
	patch, _, err := runAllowExit1(ctx, repoDir, "diff", "--no-index", "/dev/null", filePath)
	return patch, err
}

// aggregatePatch returns the merge-base -> worktree diff for a file. An untracked
// file is unknown to baseSHA, so it falls back to a no-index diff.
func aggregatePatch(ctx context.Context, repoDir, baseSHA, filePath string) (string, error) {
	out, err := Run(ctx, repoDir, "diff", baseSHA, "--", filePath)
	if err != nil {
		return "", err
	}
	if out != "" {
		return out, nil
	}
	patch, _, err := runAllowExit1(ctx, repoDir, "diff", "--no-index", "/dev/null", filePath)
	return patch, err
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
