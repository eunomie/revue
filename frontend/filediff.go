package frontend

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// FileDiffView represents a single file's diff block with header and content.
type FileDiffView struct {
	app.Compo
	FileStat  models.FileStat
	Diff      *models.DiffFile // nil if not loaded yet
	Collapsed bool
	Reviewed  bool
	DiffMode  DiffMode
	BaseName  string
	HeadName  string
	Loading   bool
	Comments  []models.Comment
	SearchQuery string

	ActiveCommentLine int

	OnToggleCollapse func(ctx app.Context, path string)
	OnToggleReviewed func(ctx app.Context, path string)
	OnLineClick      func(filePath string, lineNum int, snippet string)
	OnAddComment     func(filePath string, startLine, endLine int, snippet, body string)
	OnCancelComment  func()
	OnEditComment    func(id, body string)
	OnDeleteComment  func(id string)
	OnResolveComment func(id string)
	OnStartEdit      func(id string)
	OnCancelEdit     func()
	EditingCommentID string
}

func (fd *FileDiffView) Render() app.UI {
	statsText := fmt.Sprintf("+%d -%d", fd.FileStat.Additions, fd.FileStat.Deletions)

	// If collapsed, show just the header
	if fd.Collapsed {
		return app.Div().Class("file-diff").ID("file-"+fd.FileStat.Path).Body(
			app.Div().Class("file-diff-header").
				Style("opacity", "0.7").
				Style("cursor", "pointer").
				OnClick(func(ctx app.Context, e app.Event) {
					if fd.OnToggleCollapse != nil {
						fd.OnToggleCollapse(ctx, fd.FileStat.Path)
					}
				}).
				Body(
					app.Span().Body(
						app.Text("\u25b6 "),
						app.Span().Class("filename").Text(fd.FileStat.Path),
						app.Text(" "),
						app.Span().Class("file-stats").Text(statsText),
					),
					app.If(fd.Reviewed, func() app.UI {
						return app.Span().Class("file-reviewed").Text("\u2713 Reviewed")
					}),
				),
		)
	}

	return app.Div().Class("file-diff").ID("file-"+fd.FileStat.Path).Body(
		// Header
		app.Div().Class("file-diff-header").Body(
			app.Span().Body(
				app.Span().
					Style("cursor", "pointer").
					Text("\u25bc ").
					OnClick(func(ctx app.Context, e app.Event) {
						if fd.OnToggleCollapse != nil {
							fd.OnToggleCollapse(ctx, fd.FileStat.Path)
						}
					}),
				app.Span().Class("filename").Text(fd.FileStat.Path),
				app.Text(" "),
				app.Span().Style("color", "var(--color-add)").Text(fmt.Sprintf("+%d", fd.FileStat.Additions)),
				app.Text(" "),
				app.Span().Style("color", "var(--color-del)").Text(fmt.Sprintf("-%d", fd.FileStat.Deletions)),
			),
			app.Div().Class("file-diff-actions").Body(
				app.Button().
					Class("toolbar-btn", activeIf(fd.Reviewed)).
					Text(reviewedText(fd.Reviewed)).
					OnClick(func(ctx app.Context, e app.Event) {
						if fd.OnToggleReviewed != nil {
							fd.OnToggleReviewed(ctx, fd.FileStat.Path)
						}
					}),
			),
		),
		// Content
		app.If(fd.Loading, func() app.UI {
			return app.P().Style("padding", "12px").Text("Loading diff...")
		}).ElseIf(fd.Diff != nil && fd.Diff.Binary, func() app.UI {
			return fd.renderBinary()
		}).ElseIf(fd.Diff != nil, func() app.UI {
			return fd.renderDiff()
		}),
	)
}

func (fd *FileDiffView) renderDiff() app.UI {
	switch fd.DiffMode {
	case DiffModeSplit:
		return &SideBySideDiff{
			Hunks:             fd.Diff.Hunks,
			BaseName:          fd.BaseName,
			HeadName:          fd.HeadName,
			FilePath:          fd.FileStat.Path,
			SearchQuery:       fd.SearchQuery,
			Comments:          fd.Comments,
			ActiveCommentLine: fd.ActiveCommentLine,
			OnLineClick: func(lineIdx int) {
				if fd.OnLineClick != nil {
					fd.OnLineClick(fd.FileStat.Path, lineIdx, "")
				}
			},
			OnAddComment: func(startLine, endLine int, snippet, body string) {
				if fd.OnAddComment != nil {
					fd.OnAddComment(fd.FileStat.Path, startLine, endLine, snippet, body)
				}
			},
			OnCancelComment: func() {
				if fd.OnCancelComment != nil {
					fd.OnCancelComment()
				}
			},
			OnEditComment:    fd.OnEditComment,
			OnDeleteComment:  fd.OnDeleteComment,
			OnResolveComment: fd.OnResolveComment,
			OnStartEdit:      fd.OnStartEdit,
			OnCancelEdit:     fd.OnCancelEdit,
			EditingCommentID: fd.EditingCommentID,
		}
	default:
		return &UnifiedDiff{
			Hunks:             fd.Diff.Hunks,
			FilePath:          fd.FileStat.Path,
			SearchQuery:       fd.SearchQuery,
			Comments:          fd.Comments,
			ActiveCommentLine: fd.ActiveCommentLine,
			OnLineClick: func(lineIdx int) {
				if fd.OnLineClick != nil {
					fd.OnLineClick(fd.FileStat.Path, lineIdx, "")
				}
			},
			OnAddComment: func(startLine, endLine int, snippet, body string) {
				if fd.OnAddComment != nil {
					fd.OnAddComment(fd.FileStat.Path, startLine, endLine, snippet, body)
				}
			},
			OnCancelComment: func() {
				if fd.OnCancelComment != nil {
					fd.OnCancelComment()
				}
			},
			OnEditComment:    fd.OnEditComment,
			OnDeleteComment:  fd.OnDeleteComment,
			OnResolveComment: fd.OnResolveComment,
			OnStartEdit:      fd.OnStartEdit,
			OnCancelEdit:     fd.OnCancelEdit,
			EditingCommentID: fd.EditingCommentID,
		}
	}
}

func (fd *FileDiffView) renderBinary() app.UI {
	ext := strings.ToLower(filepath.Ext(fd.FileStat.Path))
	isImage := ext == ".png" || ext == ".jpg" || ext == ".jpeg" || ext == ".gif" || ext == ".svg" || ext == ".webp" || ext == ".ico"

	if isImage {
		return app.Div().Class("binary-diff").Body(
			app.Div().Class("binary-diff-images").Body(
				app.Div().Class("binary-diff-side").Body(
					app.Div().Class("binary-diff-label").Text("Base"),
					app.If(fd.FileStat.Status != "A", func() app.UI {
						return app.Img().
							Src("/api/file-raw?path="+url.QueryEscape(fd.FileStat.Path)+"&ref="+url.QueryEscape(fd.BaseName)).
							Class("binary-diff-img")
					}).Else(func() app.UI {
						return app.P().Class("binary-diff-placeholder").Text("(new file)")
					}),
				),
				app.Div().Class("binary-diff-side").Body(
					app.Div().Class("binary-diff-label").Text("Head"),
					app.If(fd.FileStat.Status != "D", func() app.UI {
						return app.Img().
							Src("/api/file-raw?path="+url.QueryEscape(fd.FileStat.Path)+"&ref=HEAD").
							Class("binary-diff-img")
					}).Else(func() app.UI {
						return app.P().Class("binary-diff-placeholder").Text("(deleted)")
					}),
				),
			),
		)
	}

	return app.Div().Class("binary-diff").Body(
		app.P().Class("binary-diff-message").Text("Binary file changed"),
	)
}

func reviewedText(reviewed bool) string {
	if reviewed {
		return "\u2713 Reviewed"
	}
	return "Mark reviewed"
}
