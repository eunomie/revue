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
}

// sidePair represents aligned left/right lines.
type sidePair struct {
	Left  *models.Line
	Right *models.Line
}

func (sbs *SideBySideDiff) Render() app.UI {
	return app.Div().Class("diff-content side-by-side").Body(
		app.Div().Class("side").Body(
			app.Div().Class("side-label").Text("BASE ("+sbs.BaseName+")"),
			app.Range(sbs.Hunks).Slice(func(i int) app.UI {
				return sbs.renderHunkSide(sbs.Hunks[i], "left")
			}),
		),
		app.Div().Class("side").Body(
			app.Div().Class("side-label").Text("HEAD ("+sbs.HeadName+")"),
			app.Range(sbs.Hunks).Slice(func(i int) app.UI {
				return sbs.renderHunkSide(sbs.Hunks[i], "right")
			}),
		),
	)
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

func (sbs *SideBySideDiff) renderHunkSide(hunk models.Hunk, side string) app.UI {
	pairs := sbs.buildPairs(hunk)
	return app.Div().Body(
		app.Range(pairs).Slice(func(i int) app.UI {
			p := pairs[i]
			var line *models.Line
			if side == "left" {
				line = p.Left
			} else {
				line = p.Right
			}
			return sbs.renderSideLine(line, side)
		}),
	)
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

	return app.Div().Class(lineClass).Body(
		app.Span().Class("diff-line-num").Text(num),
		app.Span().Class("diff-line-content").Text(line.Content),
	)
}
