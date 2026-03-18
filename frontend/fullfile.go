package frontend

import (
	"fmt"
	"strings"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// FullFileView renders the full file content with diff highlights.
type FullFileView struct {
	app.Compo
	Content        string          // full file content
	Hunks          []models.Hunk   // diff hunks for highlighting
	ExpandedRanges map[string]bool // "start-end" -> expanded
}

// lineInfo describes how to render a line in full-file view.
type lineInfo struct {
	Num     int
	Content string
	Type    string // "context", "add", "del", "unchanged"
}

func (fv *FullFileView) Render() app.UI {
	lines := fv.buildLineInfos()
	return app.Div().Class("diff-content").Body(
		app.Range(lines).Slice(func(i int) app.UI {
			li := lines[i]
			class := "diff-line"
			if li.Type == "add" {
				class += " add"
			}
			return app.Div().Class(class).Body(
				app.Span().Class("diff-line-num").Text(fmt.Sprintf("%d", li.Num)),
				app.Span().Class("diff-line-content").Text(li.Content),
			)
		}),
	)
}

func (fv *FullFileView) buildLineInfos() []lineInfo {
	fileLines := strings.Split(fv.Content, "\n")

	// Build a set of changed line numbers from hunks
	changedLines := map[int]string{} // lineNum -> "add"
	for _, hunk := range fv.Hunks {
		for _, line := range hunk.Lines {
			if line.Type == "add" && line.NewNum > 0 {
				changedLines[line.NewNum] = "add"
			}
		}
	}

	var infos []lineInfo
	for i, content := range fileLines {
		num := i + 1
		typ := "unchanged"
		if t, ok := changedLines[num]; ok {
			typ = t
		}
		infos = append(infos, lineInfo{
			Num:     num,
			Content: content,
			Type:    typ,
		})
	}
	return infos
}
