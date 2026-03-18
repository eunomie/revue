package frontend

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"
)

// initTheme sets the initial theme based on localStorage or system preference.
func initTheme() string {
	saved := LoadTheme()
	if saved != "" {
		applyTheme(saved)
		return saved
	}

	// Follow system preference
	if isDarkSystem() {
		applyTheme("dark")
		return "dark"
	}
	applyTheme("light")
	return "light"
}

// applyTheme sets the data-theme attribute on the document root.
func applyTheme(theme string) {
	app.Window().Get("document").Get("documentElement").Call("setAttribute", "data-theme", theme)
}

// isDarkSystem checks if the system prefers dark mode.
func isDarkSystem() bool {
	mq := app.Window().Call("matchMedia", "(prefers-color-scheme: dark)")
	return mq.Get("matches").Bool()
}

// applyCodeFontSize sets the --code-font-size CSS custom property on the root element.
func applyCodeFontSize(size CodeFontSize) {
	app.Window().Get("document").Get("documentElement").Get("style").Call("setProperty", "--code-font-size", size.CSS())
}

// toggleTheme switches between light and dark themes.
func toggleTheme(current string) string {
	next := "dark"
	if current == "dark" {
		next = "light"
	}
	SaveTheme(next)
	applyTheme(next)
	return next
}
