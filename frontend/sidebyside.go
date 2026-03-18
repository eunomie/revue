package frontend

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// SideBySideDiff renders a file diff in side-by-side format.
type SideBySideDiff struct {
	app.Compo
	Hunks    []models.Hunk
	BaseName string // e.g. "main"
	HeadName string // e.g. "feature/auth"
	FilePath string

	ActiveCommentLine int
	OnLineClick       func(lineIdx int)
	OnAddComment      func(startLine, endLine int, snippet, body string)
	OnCancelComment   func()
}

// sidePair represents aligned left/right lines.
type sidePair struct {
	Left  *models.Line
	Right *models.Line
}

func (sbs *SideBySideDiff) Render() app.UI {
	// Render as interleaved rows so both sides stay aligned
	var rows []app.UI
	for _, hunk := range sbs.Hunks {
		pairs := sbs.buildPairs(hunk)
		for _, p := range pairs {
			rows = append(rows, sbs.renderPairRow(p))
		}
	}

	return app.Div().Class("diff-content side-by-side").Body(
		// Header row with labels
		app.Div().Class("sbs-row").Body(
			app.Div().Class("sbs-cell side-label").Text("BASE ("+sbs.BaseName+")"),
			app.Div().Class("sbs-cell side-label").Text("HEAD ("+sbs.HeadName+")"),
		),
		app.Div().Body(rows...),
	)
}

func (sbs *SideBySideDiff) renderPairRow(p sidePair) app.UI {
	leftUI := sbs.renderSideLine(p.Left, "left")
	rightUI := sbs.renderSideLine(p.Right, "right")

	elements := []app.UI{
		app.Div().Class("sbs-row").Body(
			app.Div().Class("sbs-cell").Body(leftUI),
			app.Div().Class("sbs-cell").Body(rightUI),
		),
	}

	// Show comment form after the row if the right-side line matches active comment
	if p.Right != nil && sbs.ActiveCommentLine > 0 {
		lineNum := p.Right.NewNum
		if lineNum == 0 {
			lineNum = p.Right.OldNum
		}
		if lineNum == sbs.ActiveCommentLine {
			snippet := p.Right.Content
			capturedLine := lineNum
			elements = append(elements, &NewCommentForm{
				FilePath:  sbs.FilePath,
				StartLine: capturedLine,
				EndLine:   capturedLine,
				Snippet:   snippet,
				OnSubmit: func(filePath string, startLine, endLine int, snippetVal, body string) {
					if sbs.OnAddComment != nil {
						sbs.OnAddComment(startLine, endLine, snippetVal, body)
					}
				},
				OnCancel: func() {
					if sbs.OnCancelComment != nil {
						sbs.OnCancelComment()
					}
				},
			})
		}
	}

	return app.Div().Body(elements...)
}

func (sbs *SideBySideDiff) buildPairs(hunk models.Hunk) []sidePair {
	var pairs []sidePair
	var delBuf, addBuf []models.Line

	flush := func() {
		for len(delBuf) > 0 || len(addBuf) > 0 {
			var p sidePair
			if len(delBuf) > 0 {
				l := delBuf[0]
				p.Left = &l
				delBuf = delBuf[1:]
			}
			if len(addBuf) > 0 {
				r := addBuf[0]
				p.Right = &r
				addBuf = addBuf[1:]
			}
			pairs = append(pairs, p)
		}
	}

	for _, line := range hunk.Lines {
		switch line.Type {
		case "del":
			delBuf = append(delBuf, line)
		case "add":
			addBuf = append(addBuf, line)
		case "context":
			flush()
			l := line
			pairs = append(pairs, sidePair{Left: &l, Right: &l})
		}
	}
	flush()
	return pairs
}

func (sbs *SideBySideDiff) renderSideLine(line *models.Line, side string) app.UI {
	if line == nil {
		return app.Div().Class("diff-line").Body(
			app.Span().Class("diff-line-num").Text(""),
			app.Span().Class("diff-line-content").Text(""),
		)
	}

	lineClass := "diff-line"
	num := ""
	switch line.Type {
	case "del":
		lineClass += " del"
		num = fmt.Sprintf("%d", line.OldNum)
	case "add":
		lineClass += " add"
		num = fmt.Sprintf("%d", line.NewNum)
	case "context":
		if side == "left" {
			num = fmt.Sprintf("%d", line.OldNum)
		} else {
			num = fmt.Sprintf("%d", line.NewNum)
		}
	}

	lineNum := line.NewNum
	if lineNum == 0 {
		lineNum = line.OldNum
	}

	children := []app.UI{
		app.Span().Class("diff-line-num").Text(num),
		app.Span().Class("diff-line-content").Text(line.Content),
	}

	// Add comment button on the right (HEAD) side only
	if side == "right" {
		capturedNum := lineNum
		children = append(children,
			app.Span().
				Class("add-comment-btn").
				Text("+").
				Title("Add comment").
				OnClick(func(ctx app.Context, e app.Event) {
					if sbs.OnLineClick != nil {
						sbs.OnLineClick(capturedNum)
					}
				}),
		)
	}

	return app.Div().Class(lineClass).Body(children...)
}
