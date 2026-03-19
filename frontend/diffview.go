package frontend

import (
	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// DiffView is the main diff area showing all file diffs.
type DiffView struct {
	app.Compo
	Files     []models.FileStat
	Diffs     map[string]*models.DiffFile
	Collapsed map[string]bool
	Reviewed  map[string]bool
	Visible   map[string]bool
	Loading   map[string]bool
	DiffMode  DiffMode
	BaseName  string
	HeadName  string
	Comments  []models.Comment
	SearchQuery string

	ActiveCommentFile string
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

func (dv *DiffView) Render() app.UI {
	// Sort files in tree order (dirs-first, alphabetical) to match the sidebar
	sortedFiles := SortFilesAsTree(dv.Files)

	return app.Div().Class("diff-area").Body(
		app.Range(sortedFiles).Slice(func(i int) app.UI {
			f := sortedFiles[i]
			if !dv.Visible[f.Path] {
				return app.Text("")
			}

			// Filter comments for this file
			var fileComments []models.Comment
			for _, c := range dv.Comments {
				if c.FilePath == f.Path {
					fileComments = append(fileComments, c)
				}
			}

			activeCommentLine := 0
			if dv.ActiveCommentFile == f.Path {
				activeCommentLine = dv.ActiveCommentLine
			}

			return &FileDiffView{
				FileStat:          f,
				Diff:              dv.Diffs[f.Path],
				Collapsed:         dv.Collapsed[f.Path],
				Reviewed:          dv.Reviewed[f.Path],
				DiffMode:          dv.DiffMode,
				BaseName:          dv.BaseName,
				HeadName:          dv.HeadName,
				Loading:           dv.Loading[f.Path],
				Comments:          fileComments,
				SearchQuery:       dv.SearchQuery,
				ActiveCommentLine: activeCommentLine,
				OnToggleCollapse:  dv.OnToggleCollapse,
				OnToggleReviewed:  dv.OnToggleReviewed,
				OnLineClick:       dv.OnLineClick,
				OnAddComment:      dv.OnAddComment,
				OnCancelComment:   dv.OnCancelComment,
				OnEditComment:     dv.OnEditComment,
				OnDeleteComment:   dv.OnDeleteComment,
				OnResolveComment:  dv.OnResolveComment,
				OnStartEdit:       dv.OnStartEdit,
				OnCancelEdit:      dv.OnCancelEdit,
				EditingCommentID:  dv.EditingCommentID,
			}
		}),
	)
}
