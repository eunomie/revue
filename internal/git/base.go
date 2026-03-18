package git

import (
	"context"
	"fmt"
	"strings"
)

var defaultBranches = []string{"main", "master", "develop"}

// DetectBase finds the base branch. Skips the current branch to avoid empty diffs.
func DetectBase(ctx context.Context, repoDir string) (string, error) {
	currentBranch, err := Run(ctx, repoDir, "rev-parse", "--abbrev-ref", "HEAD")
	if err != nil {
		return "", err
	}
	currentBranch = strings.TrimSpace(currentBranch)

	out, err := Run(ctx, repoDir, "branch", "--format=%(refname:short)")
	if err != nil {
		return "", err
	}
	locals := strings.Fields(out)

	for _, candidate := range defaultBranches {
		if candidate == currentBranch {
			continue
		}
		for _, local := range locals {
			if local == candidate {
				return candidate, nil
			}
		}
	}

	// Check remote branches
	out, err = Run(ctx, repoDir, "branch", "-r", "--format=%(refname:short)")
	if err != nil {
		return "", err
	}
	remotes := strings.Fields(out)

	for _, candidate := range defaultBranches {
		if candidate == currentBranch {
			continue
		}
		for _, remote := range remotes {
			if strings.HasSuffix(remote, "/"+candidate) {
				return candidate, nil
			}
		}
	}

	return "", fmt.Errorf("no base branch found: tried %v", defaultBranches)
}
