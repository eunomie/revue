package frontend

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// CommitList displays the list of commits with selection checkboxes.
type CommitList struct {
	app.Compo
	Commits  []models.Commit
	Selected map[string]bool // SHA -> selected

	OnToggleCommit func(ctx app.Context, sha string)
	OnSelectAll    func(ctx app.Context)
	OnDeselectAll  func(ctx app.Context)
}

func (cl *CommitList) Render() app.UI {
	allSelected := len(cl.Selected) == len(cl.Commits) && len(cl.Commits) > 0
	noneSelected := len(cl.Selected) == 0

	return app.Div().Class("sidebar-section").Body(
		app.Div().Class("sidebar-section-title").Body(
			app.Text("Commits"),
			app.Span().Class("file-stats").Text(
				fmt.Sprintf("(%d)", len(cl.Commits)),
			),
		),
		// Select all / deselect all
		app.Div().Style("display", "flex").Style("gap", "6px").Style("margin-bottom", "6px").Body(
			app.Button().
				Class("toolbar-btn").
				Text("Select all").
				Disabled(allSelected).
				OnClick(func(ctx app.Context, e app.Event) {
					if cl.OnSelectAll != nil {
						cl.OnSelectAll(ctx)
					}
				}),
			app.Button().
				Class("toolbar-btn").
				Text("Deselect all").
				Disabled(noneSelected).
				OnClick(func(ctx app.Context, e app.Event) {
					if cl.OnDeselectAll != nil {
						cl.OnDeselectAll(ctx)
					}
				}),
		),
		// Commit list
		app.Div().Body(
			app.Range(cl.Commits).Slice(func(i int) app.UI {
				c := cl.Commits[i]
				return app.Div().Class("commit-item").Body(
					app.Input().
						Type("checkbox").
						Checked(cl.Selected[c.SHA]).
						Style("flex-shrink", "0").
						OnClick(func(ctx app.Context, e app.Event) {
							if cl.OnToggleCommit != nil {
								cl.OnToggleCommit(ctx, c.SHA)
							}
						}),
					app.Div().Class("commit-detail").Body(
						app.Div().Body(
							app.Span().Class("commit-sha").Text(c.Short),
							app.Span().Class("commit-author").Text(c.Author),
						),
						app.Div().Class("commit-subject").Text(c.Subject),
					),
				)
			}),
		),
	)
}
