package frontend

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// SearchBar is the search overlay component.
type SearchBar struct {
	app.Compo
	Query   string
	Visible bool

	OnQueryChange func(query string)
	OnClose       func()
}

func (s *SearchBar) Render() app.UI {
	if !s.Visible {
		return app.Text("")
	}

	return app.Div().Class("search-bar").Body(
		app.Input().
			Class("search-input").
			Type("text").
			Placeholder("Search in diff...").
			Value(s.Query).
			AutoFocus(true).
			OnInput(func(ctx app.Context, e app.Event) {
				if s.OnQueryChange != nil {
					s.OnQueryChange(ctx.JSSrc().Get("value").String())
				}
			}).
			OnKeyDown(func(ctx app.Context, e app.Event) {
				if e.Get("key").String() == "Escape" {
					if s.OnClose != nil {
						s.OnClose()
					}
				}
			}),
		app.Button().Class("toolbar-btn").Text("\u2715").OnClick(func(ctx app.Context, e app.Event) {
			if s.OnClose != nil {
				s.OnClose()
			}
		}),
	)
}
