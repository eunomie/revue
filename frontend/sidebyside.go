package frontend

import (
	"fmt"
	"strings"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// SideBySideDiff renders a file diff in side-by-side format.
type SideBySideDiff struct {
	app.Compo
	Hunks       []models.Hunk
	BaseName    string
	HeadName    string
	FilePath    string
	SearchQuery string
	Comments    []models.Comment

	ActiveCommentLine int
	OnLineClick       func(lineIdx int)
	OnAddComment      func(startLine, endLine int, snippet, body string)
	OnCancelComment   func()
	OnEditComment     func(id, body string)
	OnDeleteComment   func(id string)
	OnResolveComment  func(id string)
	OnStartEdit       func(id string)
	OnCancelEdit      func()
	EditingCommentID  string
}

// sidePair represents aligned left/right lines.
type sidePair struct {
	Left  *models.Line
	Right *models.Line
	Index int
}

func (sbs *SideBySideDiff) Render() app.UI {
	var allPairs []sidePair
	idx := 0
	for _, hunk := range sbs.Hunks {
		pairs := sbs.buildPairs(hunk, &idx)
		allPairs = append(allPairs, pairs...)
	}

	// Render as a CSS Grid with 2 columns. Each pair produces one grid row
	// (left cell + right cell). Grid rows auto-size to the tallest cell,
	// so comments on the right keep the left side aligned.
	var gridItems []app.UI

	// Header row
	gridItems = append(gridItems,
		app.Div().Class("sbs-cell sbs-left side-label").Text("BASE ("+sbs.BaseName+")"),
		app.Div().Class("sbs-cell sbs-right side-label").Text("HEAD ("+sbs.HeadName+")"),
	)

	for _, p := range allPairs {
		leftContent := []app.UI{sbs.renderSideLine(p.Left, "left", p.Index)}
		rightContent := []app.UI{sbs.renderSideLine(p.Right, "right", p.Index)}

		// Determine line number for comment matching
		lineNum := 0
		commentLine := p.Right
		if commentLine == nil {
			commentLine = p.Left
		}
		if commentLine != nil {
			lineNum = commentLine.NewNum
			if lineNum == 0 {
				lineNum = commentLine.OldNum
			}
		}

		// Render existing comments
		for _, c := range sbs.Comments {
			if c.StartLine == lineNum {
				comment := c
				rightContent = append(rightContent, &InlineComment{
					Comment: comment,
					Editing: sbs.EditingCommentID == comment.ID,
					OnSave: func(id, body string) {
						if sbs.OnEditComment != nil {
							sbs.OnEditComment(id, body)
						}
					},
					OnDelete: func(id string) {
						if sbs.OnDeleteComment != nil {
							sbs.OnDeleteComment(id)
						}
					},
					OnResolve: func(id string) {
						if sbs.OnResolveComment != nil {
							sbs.OnResolveComment(id)
						}
					},
					OnStartEdit:  sbs.OnStartEdit,
					OnCancelEdit: sbs.OnCancelEdit,
				})
			}
		}

		// New comment form
		if sbs.ActiveCommentLine > 0 && p.Index == sbs.ActiveCommentLine && commentLine != nil {
			rightContent = append(rightContent, &NewCommentForm{
				FilePath:  sbs.FilePath,
				StartLine: lineNum,
				EndLine:   lineNum,
				Snippet:   commentLine.Content,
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

		gridItems = append(gridItems,
			app.Div().Class("sbs-cell sbs-left").Body(leftContent...),
			app.Div().Class("sbs-cell sbs-right").Body(rightContent...),
		)
	}

	return app.Div().Class("diff-content sbs-grid").Body(gridItems...)
}

func (sbs *SideBySideDiff) buildPairs(hunk models.Hunk, idx *int) []sidePair {
	var pairs []sidePair
	var delBuf, addBuf []models.Line
	var delIdx, addIdx []int

	flush := func() {
		for len(delBuf) > 0 || len(addBuf) > 0 {
			var p sidePair
			if len(delBuf) > 0 {
				l := delBuf[0]
				p.Left = &l
				p.Index = delIdx[0]
				delBuf = delBuf[1:]
				delIdx = delIdx[1:]
			}
			if len(addBuf) > 0 {
				r := addBuf[0]
				p.Right = &r
				if p.Index == 0 {
					p.Index = addIdx[0]
				}
				addBuf = addBuf[1:]
				addIdx = addIdx[1:]
			}
			pairs = append(pairs, p)
		}
	}

	for _, line := range hunk.Lines {
		*idx++
		switch line.Type {
		case "del":
			delBuf = append(delBuf, line)
			delIdx = append(delIdx, *idx)
		case "add":
			addBuf = append(addBuf, line)
			addIdx = append(addIdx, *idx)
		case "context":
			flush()
			l := line
			pairs = append(pairs, sidePair{Left: &l, Right: &l, Index: *idx})
		}
	}
	flush()
	return pairs
}

func (sbs *SideBySideDiff) renderSideLine(line *models.Line, side string, pairIdx int) app.UI {
	if line == nil {
		return app.Div().Class("diff-line sbs-placeholder").Body(
			app.Span().Class("diff-line-num").Text(""),
			app.Span().Class("diff-line-content").Text("\u00a0"),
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

	children := []app.UI{
		app.Span().Class("diff-line-num").Text(num),
		app.Span().Class("diff-line-content").Body(
			sbs.renderTokens(line.Content, line.Tokens, line.WordTokens),
		),
	}

	if side == "right" || (side == "left" && line.Type == "del") {
		capturedIdx := pairIdx
		children = append(children,
			app.Span().
				Class("add-comment-btn").
				Text("+").
				Title("Add comment").
				OnClick(func(ctx app.Context, e app.Event) {
					if sbs.OnLineClick != nil {
						sbs.OnLineClick(capturedIdx)
					}
				}),
		)
	}

	return app.Div().Class(lineClass).Body(children...)
}

func (sbs *SideBySideDiff) renderTokens(text string, tokens []models.Token, wordTokens []models.Token) app.UI {
	if len(wordTokens) > 0 && sbs.SearchQuery == "" {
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
	if len(tokens) > 0 && sbs.SearchQuery == "" {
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
	if sbs.SearchQuery != "" {
		return sbs.renderSearchHighlight(text)
	}
	return app.Text(text)
}

func (sbs *SideBySideDiff) renderSearchHighlight(text string) app.UI {
	lower := strings.ToLower(text)
	query := strings.ToLower(sbs.SearchQuery)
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
		parts = append(parts, app.Span().Class("search-highlight").Text(remaining[idx:idx+len(sbs.SearchQuery)]))
		remaining = remaining[idx+len(sbs.SearchQuery):]
	}
	return app.Span().Body(parts...)
}
