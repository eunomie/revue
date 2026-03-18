package frontend

import (
	"fmt"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// FileDiffView represents a single file's diff block with header and content.
type FileDiffView struct {
	app.Compo
	FileStat  models.FileStat
	Diff      *models.DiffFile    // nil if not loaded yet
	FullFile  *models.FileContent
	Collapsed bool
	Reviewed  bool
	DiffMode  DiffMode
	BaseName  string
	HeadName  string
	ViewMode  string // "diff", "fullfile", "base", "head"
	Loading   bool
	Comments  []models.Comment

	OnToggleCollapse func(ctx app.Context, path string)
	OnToggleReviewed func(ctx app.Context, path string)
	OnRequestDiff    func(ctx app.Context, path string)
	OnRequestFile    func(ctx app.Context, path, ref string)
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
						app.Text("▶ "),
						app.Span().Class("filename").Text(fd.FileStat.Path),
						app.Text(" "),
						app.Span().Class("file-stats").Text(statsText),
					),
					app.If(fd.Reviewed, func() app.UI {
						return app.Span().Class("file-reviewed").Text("✓ Reviewed")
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
					Text("▼ ").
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
				app.Button().Class("toolbar-btn").Text("Full file").
					OnClick(func(ctx app.Context, e app.Event) {
						if fd.OnRequestFile != nil {
							fd.OnRequestFile(ctx, fd.FileStat.Path, "HEAD")
						}
					}),
				app.Button().Class("toolbar-btn").Text("Base").
					OnClick(func(ctx app.Context, e app.Event) {
						if fd.OnRequestFile != nil {
							fd.OnRequestFile(ctx, fd.FileStat.Path, "base")
						}
					}),
				app.Button().Class("toolbar-btn").Text("Head").
					OnClick(func(ctx app.Context, e app.Event) {
						if fd.OnRequestFile != nil {
							fd.OnRequestFile(ctx, fd.FileStat.Path, "head")
						}
					}),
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
		}),
		app.If(fd.Diff != nil && fd.ViewMode == "diff", func() app.UI {
			return fd.renderDiff()
		}),
		app.If(fd.FullFile != nil && fd.ViewMode != "diff", func() app.UI {
			return fd.renderFullFile()
		}),
	)
}

func (fd *FileDiffView) renderDiff() app.UI {
	switch fd.DiffMode {
	case DiffModeSplit:
		return &SideBySideDiff{
			Hunks:    fd.Diff.Hunks,
			BaseName: fd.BaseName,
			HeadName: fd.HeadName,
		}
	default:
		return &UnifiedDiff{
			Hunks:    fd.Diff.Hunks,
			FilePath: fd.FileStat.Path,
		}
	}
}

func (fd *FileDiffView) renderFullFile() app.UI {
	hunks := []models.Hunk{}
	if fd.Diff != nil {
		hunks = fd.Diff.Hunks
	}
	return &FullFileView{
		Content: fd.FullFile.Content,
		Hunks:   hunks,
	}
}

func reviewedText(reviewed bool) string {
	if reviewed {
		return "✓ Reviewed"
	}
	return "Mark reviewed"
}
