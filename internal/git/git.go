package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Run executes a git command in the given repo directory and returns stdout.
func Run(ctx context.Context, repoDir string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = repoDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, stderr.String())
	}
	return stdout.String(), nil
}

// runAllowExit1 runs git and tolerates exit status 1, which several git
// commands (diff --quiet, diff --no-index) use to mean "differences found"
// rather than a failure. The returned int is the process exit code (0 or 1).
// Exit codes >= 2 are still returned as an error.
func runAllowExit1(ctx context.Context, repoDir string, args ...string) (string, int, error) {
	cmd := exec.CommandContext(ctx, "git", args...)
	cmd.Dir = repoDir
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	if err == nil {
		return stdout.String(), 0, nil
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && exitErr.ExitCode() == 1 {
		return stdout.String(), 1, nil
	}
	return "", -1, fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, stderr.String())
}

// RunLines executes a git command and returns output split into lines (empty lines removed).
func RunLines(ctx context.Context, repoDir string, args ...string) ([]string, error) {
	out, err := Run(ctx, repoDir, args...)
	if err != nil {
		return nil, err
	}
	var lines []string
	for _, line := range strings.Split(out, "\n") {
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines, nil
}
