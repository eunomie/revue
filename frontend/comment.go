package frontend

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// InlineComment renders a comment attached to diff lines.
type InlineComment struct {
	app.Compo
	Comment  models.Comment
	Editing  bool
	EditBody string

	OnSave    func(id, body string)
	OnDelete  func(id string)
	OnResolve func(id string)
}

func (ic *InlineComment) Render() app.UI {
	if ic.Comment.Resolved {
		return ic.renderResolved()
	}

	if ic.Editing {
		return ic.renderEditor()
	}

	return app.Div().Class("comment-inline").Body(
		app.Div().Class("comment-header").Text(
			"\U0001f4ac Comment",
		),
		app.Div().Class("comment-body").Text(ic.Comment.Body),
		app.Div().Class("comment-actions").Body(
			app.Button().Class("toolbar-btn").Text("Edit").
				OnClick(func(ctx app.Context, e app.Event) {
					ic.Editing = true
					ic.EditBody = ic.Comment.Body
				}),
			app.Button().Class("toolbar-btn").Text("Resolve").
				OnClick(func(ctx app.Context, e app.Event) {
					if ic.OnResolve != nil {
						ic.OnResolve(ic.Comment.ID)
					}
				}),
			app.Button().Class("toolbar-btn").Text("Delete").
				OnClick(func(ctx app.Context, e app.Event) {
					if ic.OnDelete != nil {
						ic.OnDelete(ic.Comment.ID)
					}
				}),
		),
	)
}

func (ic *InlineComment) renderResolved() app.UI {
	return app.Span().
		Class("comment-resolved-icon").
		Title(ic.Comment.Body).
		Text("\U0001f4ac\u2713").
		OnClick(func(ctx app.Context, e app.Event) {
			if ic.OnResolve != nil {
				ic.OnResolve(ic.Comment.ID)
			}
		})
}

func (ic *InlineComment) renderEditor() app.UI {
	return app.Div().Class("comment-inline").Body(
		app.Textarea().
			Class("comment-textarea").
			ID("comment-edit-textarea").
			Text(ic.EditBody),
		app.Div().Class("comment-actions").Body(
			app.Button().Class("toolbar-btn").Text("Save").
				OnClick(func(ctx app.Context, e app.Event) {
					// Read value from DOM at click time — component fields may be stale
					ta := app.Window().Get("document").Call("getElementById", "comment-edit-textarea")
					body := ""
					if !ta.IsNull() && !ta.IsUndefined() {
						body = ta.Get("value").String()
					}
					if ic.OnSave != nil && body != "" {
						ic.OnSave(ic.Comment.ID, body)
					}
					ic.Editing = false
				}),
			app.Button().Class("toolbar-btn").Text("Cancel").
				OnClick(func(ctx app.Context, e app.Event) {
					ic.Editing = false
				}),
		),
	)
}

// NewCommentForm is the form for adding a new comment on selected lines.
type NewCommentForm struct {
	app.Compo
	FilePath  string
	StartLine int
	EndLine   int
	Snippet   string

	OnSubmit func(filePath string, startLine, endLine int, snippet, body string)
	OnCancel func()
}

func (ncf *NewCommentForm) Render() app.UI {
	return app.Div().Class("comment-inline").Body(
		app.Div().Class("comment-header").Text("New comment"),
		app.Textarea().
			Class("comment-textarea").
			ID("new-comment-textarea").
			Placeholder("Write a comment...").
			AutoFocus(true),
		app.Div().Class("comment-actions").Body(
			app.Button().Class("toolbar-btn").Text("Comment").
				OnClick(func(ctx app.Context, e app.Event) {
					// Read value from DOM at click time — the textarea value
					// can't be stored in a component field because parent
					// re-renders overwrite it with the initial empty value.
					ta := app.Window().Get("document").Call("getElementById", "new-comment-textarea")
					body := ""
					if !ta.IsNull() && !ta.IsUndefined() {
						body = ta.Get("value").String()
					}
					if ncf.OnSubmit != nil && body != "" {
						ncf.OnSubmit(ncf.FilePath, ncf.StartLine, ncf.EndLine, ncf.Snippet, body)
					}
				}),
			app.Button().Class("toolbar-btn").Text("Cancel").
				OnClick(func(ctx app.Context, e app.Event) {
					if ncf.OnCancel != nil {
						ncf.OnCancel()
					}
				}),
		),
	)
}
