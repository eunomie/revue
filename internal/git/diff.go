package git

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

var (
	diffFileRe = regexp.MustCompile(`^diff --git a/.+ b/(.+)$`)
	hunkRe     = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@(.*)$`)
)

// ParseDiff parses the output of git diff into structured DiffFile objects.
func ParseDiff(raw string) []models.DiffFile {
	lines := strings.Split(raw, "\n")
	var files []models.DiffFile
	var current *models.DiffFile
	var currentHunk *models.Hunk
	var oldLine, newLine int

	for _, line := range lines {
		// New file header
		if m := diffFileRe.FindStringSubmatch(line); m != nil {
			if current != nil {
				if currentHunk != nil {
					current.Hunks = append(current.Hunks, *currentHunk)
					currentHunk = nil
				}
				files = append(files, *current)
			}
			current = &models.DiffFile{
				Path:   m[1],
				Status: "M", // default, overridden below
			}
			continue
		}

		if current == nil {
			continue
		}

		// Detect file status from special lines
		if strings.HasPrefix(line, "new file mode") {
			current.Status = "A"
			continue
		}
		if strings.HasPrefix(line, "deleted file mode") {
			current.Status = "D"
			continue
		}
		if strings.HasPrefix(line, "rename from ") {
			current.OldPath = strings.TrimPrefix(line, "rename from ")
			current.Status = "R"
			continue
		}
		if strings.HasPrefix(line, "rename to ") {
			current.Path = strings.TrimPrefix(line, "rename to ")
			continue
		}

		// Skip index, ---, +++ lines
		if strings.HasPrefix(line, "index ") ||
			strings.HasPrefix(line, "--- ") ||
			strings.HasPrefix(line, "+++ ") {
			continue
		}

		// Hunk header
		if m := hunkRe.FindStringSubmatch(line); m != nil {
			if currentHunk != nil {
				current.Hunks = append(current.Hunks, *currentHunk)
			}
			oldLine, _ = strconv.Atoi(m[1])
			newLine, _ = strconv.Atoi(m[2])
			currentHunk = &models.Hunk{
				Header: line,
			}
			continue
		}

		if currentHunk == nil {
			continue
		}

		// Diff lines
		switch {
		case strings.HasPrefix(line, "+"):
			currentHunk.Lines = append(currentHunk.Lines, models.Line{
				Type:    "add",
				Content: line[1:],
				NewNum:  newLine,
			})
			newLine++
		case strings.HasPrefix(line, "-"):
			currentHunk.Lines = append(currentHunk.Lines, models.Line{
				Type:    "del",
				Content: line[1:],
				OldNum:  oldLine,
			})
			oldLine++
		case strings.HasPrefix(line, " "):
			currentHunk.Lines = append(currentHunk.Lines, models.Line{
				Type:    "context",
				Content: line[1:],
				OldNum:  oldLine,
				NewNum:  newLine,
			})
			oldLine++
			newLine++
		case line == `\ No newline at end of file`:
			// skip
		}
	}

	// Flush last file/hunk
	if current != nil {
		if currentHunk != nil {
			current.Hunks = append(current.Hunks, *currentHunk)
		}
		files = append(files, *current)
	}

	return files
}

// GetFileDiff returns the parsed diff for a specific file, optionally filtered by commits.
// When commitSHAs is provided, we create a temporary combined diff by applying
// only the selected commits' changes. We do this by generating individual diffs
// per commit and merging them, or by using git diff with the merge-base approach.
func GetFileDiff(ctx context.Context, repoDir, base, filePath string, commitSHAs []string) (*models.DiffFile, error) {
	var raw string
	var err error

	if len(commitSHAs) == 0 {
		// Full diff between base and HEAD
		raw, err = Run(ctx, repoDir, "diff", base+"...HEAD", "--", filePath)
	} else if len(commitSHAs) == 1 {
		// Single commit diff
		raw, err = Run(ctx, repoDir, "diff", commitSHAs[0]+"^.."+commitSHAs[0], "--", filePath)
	} else {
		// Multiple commits: sort by topology to find the range.
		// Use git log to determine the correct order among selected commits.
		// Then diff from the earliest parent to the latest commit.
		// Note: for non-contiguous selections this shows all changes in the
		// range including unselected commits — a known simplification.
		sortedSHAs, sortErr := sortCommitsByTopology(ctx, repoDir, base, commitSHAs)
		if sortErr != nil {
			return nil, sortErr
		}
		oldest := sortedSHAs[len(sortedSHAs)-1]
		newest := sortedSHAs[0]
		raw, err = Run(ctx, repoDir, "diff", oldest+"^.."+newest, "--", filePath)
	}
	if err != nil {
		return nil, err
	}

	files := ParseDiff(raw)
	if len(files) == 0 {
		return nil, fmt.Errorf("no diff found for %s", filePath)
	}
	return &files[0], nil
}

// sortCommitsByTopology returns the given SHAs sorted newest-first using git log.
func sortCommitsByTopology(ctx context.Context, repoDir, base string, shas []string) ([]string, error) {
	shaSet := make(map[string]bool, len(shas))
	for _, s := range shas {
		shaSet[s] = true
	}

	// Get all commits in topology order (newest first)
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

// GetFileContent returns the content of a file at a given ref.
func GetFileContent(ctx context.Context, repoDir, filePath, ref string) (*models.FileContent, error) {
	content, err := Run(ctx, repoDir, "show", ref+":"+filePath)
	if err != nil {
		return nil, err
	}
	return &models.FileContent{
		Path:    filePath,
		Ref:     ref,
		Content: content,
	}, nil
}
