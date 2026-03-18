package frontend

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// UnifiedDiff renders a file diff in unified format.
type UnifiedDiff struct {
	app.Compo
	Hunks         []models.Hunk
	Comments      []models.Comment
	FilePath      string
	SelectedLines map[int]bool // line indices selected for commenting

	ActiveCommentLine int // line number where comment form is open (0 = none)

	OnLineClick     func(lineIdx int)
	OnAddComment    func(startLine, endLine int, snippet, body string)
	OnCancelComment func()
}

func (ud *UnifiedDiff) Render() app.UI {
	return app.Div().Class("diff-content").Body(
		app.Range(ud.Hunks).Slice(func(i int) app.UI {
			return ud.renderHunk(ud.Hunks[i])
		}),
	)
}

func (ud *UnifiedDiff) renderHunk(hunk models.Hunk) app.UI {
	return app.Div().Body(
		app.Div().Class("diff-hunk-header").Text(hunk.Header),
		app.Range(hunk.Lines).Slice(func(i int) app.UI {
			line := hunk.Lines[i]
			return ud.renderLineWithComment(line)
		}),
	)
}

func (ud *UnifiedDiff) renderLineWithComment(line models.Line) app.UI {
	lineNum := line.NewNum
	if lineNum == 0 {
		lineNum = line.OldNum
	}

	elements := []app.UI{ud.renderLine(line, lineNum)}

	// If this line has an active comment form, render it below
	if ud.ActiveCommentLine > 0 && lineNum == ud.ActiveCommentLine {
		snippet := line.Content
		capturedLine := lineNum
		elements = append(elements, &NewCommentForm{
			FilePath:  ud.FilePath,
			StartLine: capturedLine,
			EndLine:   capturedLine,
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

func (ud *UnifiedDiff) renderLine(line models.Line, lineNum int) app.UI {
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

	return app.Div().Class(lineClass).Body(
		app.Span().Class("diff-line-num").Text(oldNum),
		app.Span().Class("diff-line-num").Text(newNum),
		app.Span().Class("diff-line-content").Text(prefix+line.Content),
		// Add comment button on each line
		app.Span().
			Class("add-comment-btn").
			Text("+").
			Title("Add comment").
			OnClick(func(ctx app.Context, e app.Event) {
				if ud.OnLineClick != nil {
					ud.OnLineClick(lineNum)
				}
			}),
	)
}
