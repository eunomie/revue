package frontend

import (
	"strings"
	"testing"

	"github.com/eunomie/revue/internal/models"
)

func TestGenerateMarkdown(t *testing.T) {
	comments := []models.Comment{
		{
			FilePath:    "src/auth.go",
			CommitSHA:   "abc1234",
			StartLine:   14,
			EndLine:     17,
			LineSnippet: "+    token := r.Header.Get(\"Auth\")",
			Body:        "Check token format",
			Resolved:    false,
		},
		{
			FilePath:    "src/auth.go",
			CommitSHA:   "abc1234",
			StartLine:   20,
			EndLine:     20,
			LineSnippet: "+    return nil",
			Body:        "Should return error",
			Resolved:    true, // should be excluded
		},
		{
			FilePath:    "src/routes.go",
			CommitSHA:   "def5678",
			StartLine:   8,
			EndLine:     8,
			LineSnippet: "+    router.Use(auth.Middleware())",
			Body:        "Add rate limiting",
			Resolved:    false,
		},
	}

	md := GenerateMarkdown("feature/auth", "main", comments)

	if !strings.Contains(md, "feature/auth → main") {
		t.Error("missing branch info in header")
	}
	if !strings.Contains(md, "src/auth.go") {
		t.Error("missing file path")
	}
	if !strings.Contains(md, "Check token format") {
		t.Error("missing unresolved comment")
	}
	if strings.Contains(md, "Should return error") {
		t.Error("resolved comment should be excluded")
	}
	if !strings.Contains(md, "Add rate limiting") {
		t.Error("missing second file comment")
	}
}
