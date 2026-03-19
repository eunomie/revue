package frontend

import (
	"fmt"
	"strings"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// UnifiedDiff renders a file diff in unified format.
type UnifiedDiff struct {
	app.Compo
	Hunks    []models.Hunk
	Comments []models.Comment
	FilePath string
	SearchQuery string

	// ActiveCommentLine is a unique index identifying the line where the comment
	// form is open. We use a global index across all hunks (1-based, 0 = none).
	ActiveCommentLine int

	OnLineClick      func(lineIdx int)
	OnAddComment     func(startLine, endLine int, snippet, body string)
	OnCancelComment  func()
	OnEditComment    func(id, body string)
	OnDeleteComment  func(id string)
	OnResolveComment func(id string)
	OnStartEdit      func(id string)
	OnCancelEdit     func()
	EditingCommentID string
}

func (ud *UnifiedDiff) Render() app.UI {
	// Assign a global index to each line across all hunks
	idx := 0
	var hunkUIs []app.UI
	for _, hunk := range ud.Hunks {
		var lineUIs []app.UI
		for _, line := range hunk.Lines {
			idx++
			lineUIs = append(lineUIs, ud.renderLineWithComment(line, idx))
		}
		hunkUIs = append(hunkUIs, app.Div().Body(
			app.Div().Class("diff-hunk-header").Text(hunk.Header),
			app.Div().Body(lineUIs...),
		))
	}
	return app.Div().Class("diff-content").Body(hunkUIs...)
}

func (ud *UnifiedDiff) renderLineWithComment(line models.Line, idx int) app.UI {
	elements := []app.UI{ud.renderLine(line, idx)}

	lineNum := line.NewNum
	if lineNum == 0 {
		lineNum = line.OldNum
	}

	// Render existing comments on this line
	for _, c := range ud.Comments {
		if c.StartLine == lineNum {
			comment := c
			elements = append(elements, &InlineComment{
				Comment: comment,
				Editing: ud.EditingCommentID == comment.ID,
				OnSave: func(id, body string) {
					if ud.OnEditComment != nil {
						ud.OnEditComment(id, body)
					}
				},
				OnDelete: func(id string) {
					if ud.OnDeleteComment != nil {
						ud.OnDeleteComment(id)
					}
				},
				OnResolve: func(id string) {
					if ud.OnResolveComment != nil {
						ud.OnResolveComment(id)
					}
				},
				OnStartEdit:  ud.OnStartEdit,
				OnCancelEdit: ud.OnCancelEdit,
			})
		}
	}

	// If this line has an active comment form, render it below
	if ud.ActiveCommentLine > 0 && idx == ud.ActiveCommentLine {
		snippet := line.Content
		elements = append(elements, &NewCommentForm{
			FilePath:  ud.FilePath,
			StartLine: lineNum,
			EndLine:   lineNum,
			Snippet:   snippet,
			OnSubmit: func(filePath string, startLine, endLine int, snippetVal, body string) {
				if ud.OnAddComment != nil {
					ud.OnAddComment(startLine, endLine, snippetVal, body)
				}
			},
			OnCancel: func() {
				if ud.OnCancelComment != nil {
					ud.OnCancelComment()
				}
			},
		})
	}

	return app.Div().Body(elements...)
}

func (ud *UnifiedDiff) renderLine(line models.Line, idx int) app.UI {
	lineClass := "diff-line " + line.Type

	oldNum := ""
	if line.OldNum > 0 {
		oldNum = fmt.Sprintf("%d", line.OldNum)
	}
	newNum := ""
	if line.NewNum > 0 {
		newNum = fmt.Sprintf("%d", line.NewNum)
	}

	prefix := " "
	switch line.Type {
	case "add":
		prefix = "+"
	case "del":
		prefix = "-"
	}

	capturedIdx := idx
	return app.Div().Class(lineClass).Body(
		app.Span().Class("diff-line-num").Text(oldNum),
		app.Span().Class("diff-line-num").Text(newNum),
		app.Span().Class("diff-line-content").Body(
			app.Text(prefix),
			ud.renderTokens(line.Content, line.Tokens, line.WordTokens),
		),
		app.Span().
			Class("add-comment-btn").
			Text("+").
			Title("Add comment").
			OnClick(func(ctx app.Context, e app.Event) {
				if ud.OnLineClick != nil {
					ud.OnLineClick(capturedIdx)
				}
			}),
	)
}

func (ud *UnifiedDiff) renderTokens(text string, tokens []models.Token, wordTokens []models.Token) app.UI {
	// Word tokens take precedence (show character-level changes)
	if len(wordTokens) > 0 && ud.SearchQuery == "" {
		var parts []app.UI
		for _, tok := range wordTokens {
			if tok.Type != "" {
				parts = append(parts, app.Span().Class(tok.Type).Text(tok.Value))
			} else {
				parts = append(parts, app.Text(tok.Value))
			}
		}
		return app.Span().Body(parts...)
	}
	// Syntax tokens
	if len(tokens) > 0 && ud.SearchQuery == "" {
		var parts []app.UI
		for _, tok := range tokens {
			if tok.Type != "" {
				parts = append(parts, app.Span().Class(tok.Type).Text(tok.Value))
			} else {
				parts = append(parts, app.Text(tok.Value))
			}
		}
		return app.Span().Body(parts...)
	}
	// Search or plain
	if ud.SearchQuery != "" {
		return ud.renderSearchHighlight(text)
	}
	return app.Text(text)
}

func (ud *UnifiedDiff) renderSearchHighlight(text string) app.UI {
	lower := strings.ToLower(text)
	query := strings.ToLower(ud.SearchQuery)
	if !strings.Contains(lower, query) {
		return app.Text(text)
	}

	var parts []app.UI
	remaining := text
	for {
		idx := strings.Index(strings.ToLower(remaining), query)
		if idx < 0 {
			if remaining != "" {
				parts = append(parts, app.Text(remaining))
			}
			break
		}
		if idx > 0 {
			parts = append(parts, app.Text(remaining[:idx]))
		}
		parts = append(parts, app.Span().Class("search-highlight").Text(remaining[idx:idx+len(ud.SearchQuery)]))
		remaining = remaining[idx+len(ud.SearchQuery):]
	}
	return app.Span().Body(parts...)
}
