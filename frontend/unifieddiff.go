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

	OnLineClick  func(lineIdx int)
	OnAddComment func(startLine, endLine int, snippet string)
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
			return ud.renderLine(line)
		}),
	)
}

func (ud *UnifiedDiff) renderLine(line models.Line) app.UI {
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
	)
}
