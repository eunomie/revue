package frontend

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// DiffMode represents the current diff view mode.
type DiffMode string

const (
	DiffModeUnified DiffMode = "unified"
	DiffModeSplit   DiffMode = "split"
)

// CodeFontSize represents the available code font sizes.
type CodeFontSize int

const (
	FontSizeSmall  CodeFontSize = 12
	FontSizeMedium CodeFontSize = 14
	FontSizeLarge  CodeFontSize = 16
)

func (s CodeFontSize) Label() string {
	switch s {
	case FontSizeSmall:
		return "S"
	case FontSizeMedium:
		return "M"
	case FontSizeLarge:
		return "L"
	default:
		return "S"
	}
}

func (s CodeFontSize) CSS() string {
	return fmt.Sprintf("%dpx", s)
}

// Toolbar is the top toolbar component.
type Toolbar struct {
	app.Compo
	Branch         string
	Base           string
	DiffMode       DiffMode
	Theme          string
	CodeFontSize   CodeFontSize
	ReviewedCount  int
	TotalCount     int
	TotalAdditions int
	TotalDeletions int

	OnDiffModeChange    func(DiffMode)
	OnThemeToggle       func()
	OnExport            func()
	OnFontSizeChange    func(CodeFontSize)
	OnCollapseAll       func()
	OnExpandAll         func()
	OnJumpNextUnreviewed func()
}

func (t *Toolbar) Render() app.UI {
	return app.Div().Class("toolbar").Body(
		// Left: branch info
		app.Div().Class("toolbar-left").Body(
			app.Span().Body(
				app.Text("branch: "),
				app.Strong().Text(t.Branch),
			),
			app.Span().Class("toolbar-separator").Text("\u2192"),
			app.Span().Body(
				app.Text("base: "),
				app.Strong().Text(t.Base),
			),
			app.Span().Class("review-progress").Text(fmt.Sprintf("%d/%d reviewed", t.ReviewedCount, t.TotalCount)),
			app.Span().Class("toolbar-stats").Body(
				app.Span().Style("color", "var(--color-add)").Text(fmt.Sprintf("+%d", t.TotalAdditions)),
				app.Text(" "),
				app.Span().Style("color", "var(--color-del)").Text(fmt.Sprintf("-%d", t.TotalDeletions)),
			),
		),
		// Right: controls
		app.Div().Class("toolbar-right").Body(
			app.Button().
				Class("toolbar-btn", activeIf(t.DiffMode == DiffModeUnified)).
				Text("Unified").
				OnClick(func(ctx app.Context, e app.Event) {
					if t.OnDiffModeChange != nil {
						t.OnDiffModeChange(DiffModeUnified)
					}
				}),
			app.Button().
				Class("toolbar-btn", activeIf(t.DiffMode == DiffModeSplit)).
				Text("Side-by-side").
				OnClick(func(ctx app.Context, e app.Event) {
					if t.OnDiffModeChange != nil {
						t.OnDiffModeChange(DiffModeSplit)
					}
				}),
			app.Span().Class("toolbar-separator").Text("|"),
			app.Button().
				Class("toolbar-btn").
				Text("Collapse all").
				OnClick(func(ctx app.Context, e app.Event) {
					if t.OnCollapseAll != nil {
						t.OnCollapseAll()
					}
				}),
			app.Button().
				Class("toolbar-btn").
				Text("Expand all").
				OnClick(func(ctx app.Context, e app.Event) {
					if t.OnExpandAll != nil {
						t.OnExpandAll()
					}
				}),
			app.Button().
				Class("toolbar-btn").
				Text("Next unreviewed").
				OnClick(func(ctx app.Context, e app.Event) {
					if t.OnJumpNextUnreviewed != nil {
						t.OnJumpNextUnreviewed()
					}
				}),
			// Font size selector
			app.Span().Class("toolbar-separator").Text("|"),
			t.fontSizeBtn(FontSizeSmall),
			t.fontSizeBtn(FontSizeMedium),
			t.fontSizeBtn(FontSizeLarge),
			app.Span().Class("toolbar-separator").Text("|"),
			app.Button().
				Class("toolbar-btn").
				Text(themeIcon(t.Theme)).
				OnClick(func(ctx app.Context, e app.Event) {
					if t.OnThemeToggle != nil {
						t.OnThemeToggle()
					}
				}),
			app.Button().
				Class("toolbar-btn").
				Text("Export").
				OnClick(func(ctx app.Context, e app.Event) {
					if t.OnExport != nil {
						t.OnExport()
					}
				}),
		),
	)
}

func (t *Toolbar) fontSizeBtn(size CodeFontSize) app.UI {
	return app.Button().
		Class("toolbar-btn font-size-btn", activeIf(t.CodeFontSize == size)).
		Text(size.Label()).
		Title(fmt.Sprintf("Code font size: %dpx", size)).
		OnClick(func(ctx app.Context, e app.Event) {
			if t.OnFontSizeChange != nil {
				t.OnFontSizeChange(size)
			}
		})
}

func activeIf(cond bool) string {
	if cond {
		return "active"
	}
	return ""
}

func themeIcon(theme string) string {
	if theme == "dark" {
		return "\u2600\ufe0f Light"
	}
	return "\U0001f319 Dark"
}
