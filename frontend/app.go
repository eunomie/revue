package frontend

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// App is the root component of the revue application.
type App struct {
	app.Compo
}

func (a *App) Render() app.UI {
	return app.Div().Class("revue-app").Body(
		app.H1().Text("Revue"),
		app.P().Text("Local code review — loading..."),
	)
}
