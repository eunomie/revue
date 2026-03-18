package frontend

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// DiffMode represents the current diff view mode.
type DiffMode string

const (
	DiffModeUnified  DiffMode = "unified"
	DiffModeSplit    DiffMode = "split"
	DiffModeFullFile DiffMode = "fullfile"
)

// Toolbar is the top toolbar component.
type Toolbar struct {
	app.Compo
	Branch   string
	Base     string
	DiffMode DiffMode
	Theme    string

	OnDiffModeChange func(DiffMode)
	OnThemeToggle    func()
	OnExport         func()
}

func (t *Toolbar) Render() app.UI {
	return app.Div().Class("toolbar").Body(
		// Left: branch info
		app.Div().Class("toolbar-left").Body(
			app.Span().Body(
				app.Text("branch: "),
				app.Strong().Text(t.Branch),
			),
			app.Span().Class("toolbar-separator").Text("→"),
			app.Span().Body(
				app.Text("base: "),
				app.Strong().Text(t.Base),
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

func activeIf(cond bool) string {
	if cond {
		return "active"
	}
	return ""
}

func themeIcon(theme string) string {
	if theme == "dark" {
		return "☀️ Light"
	}
	return "🌙 Dark"
}
