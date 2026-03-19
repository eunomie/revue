package frontend

import (
	"bytes"

	"github.com/maxence-charriere/go-app/v10/pkg/app"
	"github.com/yuin/goldmark"

	"github.com/eunomie/revue/internal/models"
)

// renderMarkdown converts markdown text to HTML wrapped in a single <div>.
// The wrapping div is needed because go-app's app.Raw() only renders the first
// root element, and goldmark produces multiple sibling elements (e.g. <p>...<p>).
// Goldmark's default config strips raw HTML tags, preventing XSS.
func renderMarkdown(text string) string {
	var buf bytes.Buffer
	if err := goldmark.Convert([]byte(text), &buf); err != nil {
		return "<div>" + text + "</div>"
	}
	return "<div>" + buf.String() + "</div>"
}

// InlineComment renders a comment attached to diff lines.
type InlineComment struct {
	app.Compo
	Comment models.Comment
	Editing bool // managed by parent via EditingCommentID

	OnSave      func(id, body string)
	OnDelete    func(id string)
	OnResolve   func(id string)
	OnStartEdit func(id string)
	OnCancelEdit func()
}

func (ic *InlineComment) Render() app.UI {
	if ic.Editing {
		return ic.renderEditor()
	}

	resolvedClass := ""
	if ic.Comment.Resolved {
		resolvedClass = " comment-resolved"
	}

	return app.Div().Class("comment-inline"+resolvedClass).Body(
		app.Div().Class("comment-header").Body(
			app.Span().Text("\U0001f4ac "),
			app.If(ic.Comment.Resolved, func() app.UI {
				return app.Span().Class("comment-resolved-badge").Text("Resolved")
			}),
		),
		app.Div().Class("comment-body").Body(
			app.Raw(renderMarkdown(ic.Comment.Body)),
		),
		app.Div().Class("comment-actions").Body(
			app.Button().Class("toolbar-btn").Text("Edit").
				OnClick(func(ctx app.Context, e app.Event) {
					if ic.OnStartEdit != nil {
						ic.OnStartEdit(ic.Comment.ID)
					}
				}),
			app.If(ic.Comment.Resolved, func() app.UI {
				return app.Button().Class("toolbar-btn").Text("Unresolve").
					OnClick(func(ctx app.Context, e app.Event) {
						if ic.OnResolve != nil {
							ic.OnResolve(ic.Comment.ID)
						}
					})
			}).Else(func() app.UI {
				return app.Button().Class("toolbar-btn").Text("Resolve").
					OnClick(func(ctx app.Context, e app.Event) {
						if ic.OnResolve != nil {
							ic.OnResolve(ic.Comment.ID)
						}
					})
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

func (ic *InlineComment) renderEditor() app.UI {
	return app.Div().Class("comment-inline").Body(
		app.Div().Class("comment-header").Text("Edit comment"),
		app.Textarea().
			Class("comment-textarea").
			ID("comment-edit-textarea").
			Text(ic.Comment.Body),
		app.Div().Class("comment-actions").Body(
			app.Button().Class("toolbar-btn").Text("Save").
				OnClick(func(ctx app.Context, e app.Event) {
					ta := app.Window().Get("document").Call("getElementById", "comment-edit-textarea")
					body := ""
					if !ta.IsNull() && !ta.IsUndefined() {
						body = ta.Get("value").String()
					}
					if ic.OnSave != nil && body != "" {
						ic.OnSave(ic.Comment.ID, body)
					}
				}),
			app.Button().Class("toolbar-btn").Text("Cancel").
				OnClick(func(ctx app.Context, e app.Event) {
					if ic.OnCancelEdit != nil {
						ic.OnCancelEdit()
					}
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
