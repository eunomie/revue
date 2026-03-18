package frontend

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// OutdatedComments renders the section for comments that no longer match current code.
type OutdatedComments struct {
	app.Compo
	Comments []models.Comment
	Expanded bool

	OnResolve func(id string)
	OnDelete  func(id string)
}

func (oc *OutdatedComments) Render() app.UI {
	if len(oc.Comments) == 0 {
		return app.Text("")
	}

	return app.Div().Class("outdated-section").Body(
		app.Div().Class("outdated-header").
			OnClick(func(ctx app.Context, e app.Event) {
				oc.Expanded = !oc.Expanded
			}).
			Body(
				app.If(oc.Expanded, func() app.UI {
					return app.Text("▼ ")
				}).Else(func() app.UI {
					return app.Text("▶ ")
				}),
				app.Text(fmt.Sprintf("Outdated comments (%d)", len(oc.Comments))),
			),
		app.If(oc.Expanded, func() app.UI {
			return app.Div().Body(
				app.Range(oc.Comments).Slice(func(i int) app.UI {
					c := oc.Comments[i]
					if c.Resolved {
						return app.Div().Style("padding", "2px 0").Body(
							app.Span().
								Class("comment-resolved-icon").
								Title(fmt.Sprintf("%s:%d — %s", c.FilePath, c.StartLine, c.Body)).
								Text("💬✓"),
							app.Span().Class("file-stats").Text(
								fmt.Sprintf(" %s:%d", c.FilePath, c.StartLine),
							),
						)
					}
					return app.Div().Class("comment-inline").
						Style("opacity", "0.7").
						Body(
							app.Div().Class("comment-header").Text(
								fmt.Sprintf("💬 %s:%d (outdated)", c.FilePath, c.StartLine),
							),
							app.Div().Class("comment-body").Text(c.Body),
							app.Div().Class("comment-actions").Body(
								app.Button().Class("toolbar-btn").Text("Resolve").
									OnClick(func(ctx app.Context, e app.Event) {
										if oc.OnResolve != nil {
											oc.OnResolve(c.ID)
										}
									}),
								app.Button().Class("toolbar-btn").Text("Delete").
									OnClick(func(ctx app.Context, e app.Event) {
										if oc.OnDelete != nil {
											oc.OnDelete(c.ID)
										}
									}),
							),
						)
				}),
			)
		}),
	)
}
