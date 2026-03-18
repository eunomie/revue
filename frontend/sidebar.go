package frontend

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// Sidebar is the collapsible left sidebar.
type Sidebar struct {
	app.Compo
	Collapsed bool
	Children  []app.UI

	OnToggleCollapse func()
}

func (s *Sidebar) Render() app.UI {
	class := "sidebar"
	if s.Collapsed {
		class += " collapsed"
	}

	if s.Collapsed {
		return app.Div().Class(class).Body(
			app.Div().
				Style("display", "flex").
				Style("flex-direction", "column").
				Style("align-items", "center").
				Style("padding-top", "8px").
				Style("gap", "12px").
				Body(
					app.Span().
						Style("cursor", "pointer").
						Style("font-size", "16px").
						Text("📁").
						Title("Files").
						OnClick(func(ctx app.Context, e app.Event) {
							if s.OnToggleCollapse != nil {
								s.OnToggleCollapse()
							}
						}),
					app.Span().
						Style("cursor", "pointer").
						Style("font-size", "16px").
						Text("📝").
						Title("Commits"),
				),
		)
	}

	return app.Div().Class(class).Body(
		app.Div().
			Style("display", "flex").
			Style("justify-content", "flex-end").
			Style("padding", "4px").
			Body(
				app.Button().
					Class("toolbar-btn").
					Text("◀").
					Title("Collapse sidebar").
					OnClick(func(ctx app.Context, e app.Event) {
						if s.OnToggleCollapse != nil {
							s.OnToggleCollapse()
						}
					}),
			),
		app.Range(s.Children).Slice(func(i int) app.UI {
			return s.Children[i]
		}),
	)
}
