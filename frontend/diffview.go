package frontend

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// DiffView is the main diff area showing all file diffs.
type DiffView struct {
	app.Compo
	Files     []models.FileStat
	Diffs     map[string]*models.DiffFile    // path -> diff
	FullFiles map[string]*models.FileContent // path -> content
	Collapsed map[string]bool
	Reviewed  map[string]bool
	Visible   map[string]bool
	ViewModes map[string]string // path -> "diff"|"fullfile"|"base"|"head"
	Loading   map[string]bool
	DiffMode  DiffMode
	BaseName  string
	HeadName  string
	Comments  []models.Comment

	OnToggleCollapse func(ctx app.Context, path string)
	OnToggleReviewed func(ctx app.Context, path string)
	OnRequestDiff    func(ctx app.Context, path string)
	OnRequestFile    func(ctx app.Context, path, ref string)
}

func (dv *DiffView) Render() app.UI {
	return app.Div().Class("diff-area").Body(
		app.Range(dv.Files).Slice(func(i int) app.UI {
			f := dv.Files[i]
			if !dv.Visible[f.Path] {
				return app.Text("")
			}

			viewMode := dv.ViewModes[f.Path]
			if viewMode == "" {
				viewMode = "diff"
			}

			// Filter comments for this file
			var fileComments []models.Comment
			for _, c := range dv.Comments {
				if c.FilePath == f.Path {
					fileComments = append(fileComments, c)
				}
			}

			return &FileDiffView{
				FileStat:         f,
				Diff:             dv.Diffs[f.Path],
				FullFile:         dv.FullFiles[f.Path],
				Collapsed:        dv.Collapsed[f.Path],
				Reviewed:         dv.Reviewed[f.Path],
				DiffMode:         dv.DiffMode,
				BaseName:         dv.BaseName,
				HeadName:         dv.HeadName,
				ViewMode:         viewMode,
				Loading:          dv.Loading[f.Path],
				Comments:         fileComments,
				OnToggleCollapse: dv.OnToggleCollapse,
				OnToggleReviewed: dv.OnToggleReviewed,
				OnRequestDiff:    dv.OnRequestDiff,
				OnRequestFile:    dv.OnRequestFile,
			}
		}),
	)
}
