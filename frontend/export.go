package frontend

import (
	"fmt"
	"sort"
	"strings"

	"github.com/eunomie/revue/internal/models"
)

// GenerateMarkdown creates a markdown export of active, unresolved comments.
func GenerateMarkdown(branch, base string, comments []models.Comment) string {
	// Filter to unresolved only
	var active []models.Comment
	for _, c := range comments {
		if !c.Resolved {
			active = append(active, c)
		}
	}

	if len(active) == 0 {
		return fmt.Sprintf("# Code Review — %s → %s\n\nNo comments.\n", branch, base)
	}

	// Group by file
	grouped := make(map[string][]models.Comment)
	var fileOrder []string
	for _, c := range active {
		if _, exists := grouped[c.FilePath]; !exists {
			fileOrder = append(fileOrder, c.FilePath)
		}
		grouped[c.FilePath] = append(grouped[c.FilePath], c)
	}
	sort.Strings(fileOrder)

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Code Review — %s → %s\n\n", branch, base))

	for _, filePath := range fileOrder {
		sb.WriteString(fmt.Sprintf("## %s\n\n", filePath))

		// Sort comments by start line
		fileComments := grouped[filePath]
		sort.Slice(fileComments, func(i, j int) bool {
			return fileComments[i].StartLine < fileComments[j].StartLine
		})

		for _, c := range fileComments {
			lineRef := fmt.Sprintf("Line %d", c.StartLine)
			if c.EndLine > c.StartLine {
				lineRef = fmt.Sprintf("Lines %d-%d", c.StartLine, c.EndLine)
			}
			sha := c.CommitSHA
			if len(sha) > 7 {
				sha = sha[:7]
			}
			sb.WriteString(fmt.Sprintf("### %s (commit %s)\n\n", lineRef, sha))

			if c.LineSnippet != "" {
				sb.WriteString("```\n")
				sb.WriteString(c.LineSnippet + "\n")
				sb.WriteString("```\n\n")
			}

			sb.WriteString(fmt.Sprintf("> %s\n\n", c.Body))
		}
	}

	return sb.String()
}
