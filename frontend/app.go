package frontend

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// App is the root component of the revue application.
type App struct {
	app.Compo

	summary            *models.Summary
	theme              string
	diffMode           DiffMode
	sidebarCollapsed   bool
	fileFilter         string
	visibleFiles       map[string]bool
	collapsedFiles     map[string]bool
	reviewedFiles      map[string]bool
	selectedCommits    map[string]bool
	diffs   map[string]*models.DiffFile
	loading map[string]bool
	comments           []models.Comment
	commentFormFile    string
	commentFormLine    int
	commentFormSnippet string
	codeFontSize       CodeFontSize
	showHelp           bool
	showSearch         bool
	searchQuery        string
	err                string
}

// OnMount initializes the app state and triggers the initial data fetch.
func (a *App) OnMount(ctx app.Context) {
	a.visibleFiles = make(map[string]bool)
	a.collapsedFiles = make(map[string]bool)
	a.reviewedFiles = make(map[string]bool)
	a.selectedCommits = make(map[string]bool)
	a.diffs = make(map[string]*models.DiffFile)
	a.loading = make(map[string]bool)
	a.diffMode = DiffModeUnified
	a.codeFontSize = FontSizeSmall
	a.theme = initTheme()

	// Register global keyboard handler
	app.Window().Get("document").Call("addEventListener", "keydown", app.FuncOf(func(this app.Value, args []app.Value) any {
		e := args[0]
		// Don't handle shortcuts when typing in an input/textarea
		tag := e.Get("target").Get("tagName").String()
		if tag == "INPUT" || tag == "TEXTAREA" {
			return nil
		}
		a.handleKeydown(ctx, e)
		return nil
	}))

	ctx.Async(func() {
		a.fetchSummary(ctx)
	})
}

// fetchSummary loads the initial summary from the API.
func (a *App) fetchSummary(ctx app.Context) {
	body := httpGet("/api/summary")
	if body == "" {
		ctx.Dispatch(func(ctx app.Context) {
			a.err = "Failed to load summary from server"
		})
		return
	}

	var summary models.Summary
	if err := json.Unmarshal([]byte(body), &summary); err != nil {
		ctx.Dispatch(func(ctx app.Context) {
			a.err = fmt.Sprintf("Failed to parse summary: %v", err)
		})
		return
	}

	ctx.Dispatch(func(ctx app.Context) {
		a.summary = &summary

		// Init visible files (all true)
		for _, f := range summary.Files {
			a.visibleFiles[f.Path] = true
		}

		// Select all commits by default
		for _, c := range summary.Commits {
			a.selectedCommits[c.SHA] = true
		}

		// Load persisted state
		a.reviewedFiles = LoadReviewedFiles(summary.RepoPath, summary.Branch)
		a.collapsedFiles = LoadCollapsedFiles(summary.RepoPath, summary.Branch)
		a.comments = LoadComments(summary.RepoPath, summary.Branch)

		// Auto-collapse reviewed files
		for path, reviewed := range a.reviewedFiles {
			if reviewed {
				a.collapsedFiles[path] = true
			}
		}

		// Auto-load diffs for visible, non-collapsed files
		for _, f := range summary.Files {
			if a.visibleFiles[f.Path] && !a.collapsedFiles[f.Path] {
				path := f.Path
				a.loading[path] = true
				ep := a.buildDiffEndpoint(path)
				ctx.Async(func() {
					a.fetchDiff(ctx, path, ep)
				})
			}
		}
	})
}

// buildDiffEndpoint constructs the API endpoint URL for a file diff.
// Must be called from the UI goroutine (safe to read a.selectedCommits and a.summary).
func (a *App) buildDiffEndpoint(path string) string {
	endpoint := "/api/diff?file=" + url.QueryEscape(path)
	if a.summary != nil && len(a.selectedCommits) < len(a.summary.Commits) && len(a.selectedCommits) > 0 {
		var shas []string
		for sha := range a.selectedCommits {
			shas = append(shas, sha)
		}
		endpoint += "&commits=" + url.QueryEscape(strings.Join(shas, ","))
	}
	return endpoint
}

// fetchDiff fetches a single file diff from the API.
func (a *App) fetchDiff(ctx app.Context, path, endpoint string) {
	body := httpGet(endpoint)
	if body == "" {
		ctx.Dispatch(func(ctx app.Context) {
			a.loading[path] = false
		})
		return
	}

	var diff models.DiffFile
	if err := json.Unmarshal([]byte(body), &diff); err != nil {
		ctx.Dispatch(func(ctx app.Context) {
			a.loading[path] = false
		})
		return
	}

	ctx.Dispatch(func(ctx app.Context) {
		a.diffs[path] = &diff
		a.loading[path] = false
	})
}

// requestDiff initiates an async diff fetch for a file path.
func (a *App) requestDiff(ctx app.Context, path string) {
	if a.diffs[path] != nil || a.loading[path] {
		return
	}
	a.loading[path] = true
	// Build endpoint in the UI goroutine (safe to read a.selectedCommits here)
	endpoint := a.buildDiffEndpoint(path)
	ctx.Async(func() {
		a.fetchDiff(ctx, path, endpoint)
	})
}

// reloadVisibleDiffs clears cached diffs and re-fetches visible, non-collapsed files.
func (a *App) reloadVisibleDiffs(ctx app.Context) {
	a.diffs = make(map[string]*models.DiffFile)
	a.loading = make(map[string]bool)
	for _, f := range a.summary.Files {
		if a.visibleFiles[f.Path] && !a.collapsedFiles[f.Path] {
			a.requestDiff(ctx, f.Path)
		}
	}
}

// addComment creates a new comment and saves to localStorage.
func (a *App) addComment(filePath string, startLine, endLine int, snippet, body string) {
	comment := models.Comment{
		ID:          fmt.Sprintf("%d", time.Now().UnixNano()),
		FilePath:    filePath,
		CommitSHA:   a.summary.HeadSHA,
		StartLine:   startLine,
		EndLine:     endLine,
		LineSnippet: snippet,
		Body:        body,
		CreatedAt:   time.Now().Unix(),
		UpdatedAt:   time.Now().Unix(),
	}
	a.comments = append(a.comments, comment)
	SaveComments(a.summary.RepoPath, a.summary.Branch, a.comments)
	// Clear comment form
	a.commentFormFile = ""
	a.commentFormLine = 0
}

func (a *App) handleKeydown(ctx app.Context, e app.Value) {
	if a.summary == nil {
		return
	}
	key := e.Get("key").String()

	ctx.Dispatch(func(ctx app.Context) {
		switch key {
		case "j": // Next file
			a.jumpToFile(1)
		case "k": // Previous file
			a.jumpToFile(-1)
		case "n": // Next unreviewed
			a.jumpToNextUnreviewed()
		case "x": // Toggle reviewed on focused file
			a.toggleReviewedOnFocused()
		case "e", "E": // Expand all / Collapse all
			if e.Get("shiftKey").Bool() {
				// Shift+E: collapse all
				for _, f := range a.summary.Files {
					a.collapsedFiles[f.Path] = true
				}
			} else {
				// e: expand all
				for _, f := range a.summary.Files {
					a.collapsedFiles[f.Path] = false
				}
			}
			SaveCollapsedFiles(a.summary.RepoPath, a.summary.Branch, a.collapsedFiles)
		case "u": // Unified mode
			a.diffMode = DiffModeUnified
		case "s": // Side-by-side mode
			a.diffMode = DiffModeSplit
		case "?": // Show help
			a.showHelp = !a.showHelp
		case "Escape":
			a.showHelp = false
			a.showSearch = false
			a.commentFormFile = ""
			a.commentFormLine = 0
		case "/": // Open search
			a.showSearch = !a.showSearch
			if a.showSearch {
				// Focus will be handled by the search component
				e.Call("preventDefault")
			}
		}
	})
}

// jumpToFile scrolls to the next (direction=1) or previous (direction=-1) visible file
func (a *App) jumpToFile(direction int) {
	visibleFiles := SortFilesAsTree(a.summary.Files)
	var visible []string
	for _, f := range visibleFiles {
		if a.visibleFiles[f.Path] {
			visible = append(visible, f.Path)
		}
	}
	if len(visible) == 0 {
		return
	}

	// Find which file is currently in view (closest to top of diff area)
	currentIdx := 0 // default to first
	for i, path := range visible {
		el := app.Window().Get("document").Call("getElementById", "file-"+path)
		if !el.IsNull() && !el.IsUndefined() {
			rect := el.Call("getBoundingClientRect")
			if rect.Get("top").Float() >= -50 {
				currentIdx = i
				break
			}
		}
	}

	nextIdx := currentIdx + direction
	if nextIdx < 0 {
		nextIdx = 0
	}
	if nextIdx >= len(visible) {
		nextIdx = len(visible) - 1
	}

	el := app.Window().Get("document").Call("getElementById", "file-"+visible[nextIdx])
	if !el.IsNull() && !el.IsUndefined() {
		el.Call("scrollIntoView", map[string]interface{}{"behavior": "smooth", "block": "start"})
	}
}

func (a *App) jumpToNextUnreviewed() {
	for _, f := range a.summary.Files {
		if a.visibleFiles[f.Path] && !a.reviewedFiles[f.Path] {
			el := app.Window().Get("document").Call("getElementById", "file-"+f.Path)
			if !el.IsNull() && !el.IsUndefined() {
				el.Call("scrollIntoView", map[string]interface{}{"behavior": "smooth", "block": "start"})
			}
			break
		}
	}
}

func (a *App) toggleReviewedOnFocused() {
	visibleFiles := SortFilesAsTree(a.summary.Files)
	for _, f := range visibleFiles {
		if !a.visibleFiles[f.Path] {
			continue
		}
		el := app.Window().Get("document").Call("getElementById", "file-"+f.Path)
		if !el.IsNull() && !el.IsUndefined() {
			rect := el.Call("getBoundingClientRect")
			if rect.Get("top").Float() >= -50 && rect.Get("top").Float() < 200 {
				a.reviewedFiles[f.Path] = !a.reviewedFiles[f.Path]
				if a.reviewedFiles[f.Path] {
					a.collapsedFiles[f.Path] = true
				}
				SaveReviewedFiles(a.summary.RepoPath, a.summary.Branch, a.reviewedFiles)
				SaveCollapsedFiles(a.summary.RepoPath, a.summary.Branch, a.collapsedFiles)
				break
			}
		}
	}
}

func helpRow(key, desc string) app.UI {
	return app.Div().Class("help-row").Body(
		app.Span().Class("help-key").Text(key),
		app.Span().Class("help-desc").Text(desc),
	)
}

// httpGet uses Go's standard net/http which works in WASM (uses fetch under the hood).
// Must be called inside ctx.Async goroutines only.
func httpGet(reqURL string) string {
	resp, err := http.Get(reqURL)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return ""
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}
	return string(body)
}

func downloadText(filename, content string) {
	blob := app.Window().Get("Blob").New([]interface{}{content}, map[string]interface{}{"type": "text/markdown"})
	u := app.Window().Get("URL").Call("createObjectURL", blob)
	a := app.Window().Get("document").Call("createElement", "a")
	a.Set("href", u)
	a.Set("download", filename)
	a.Call("click")
	app.Window().Get("URL").Call("revokeObjectURL", u)
}

// Render composes all child components into the root layout.
func (a *App) Render() app.UI {
	// Error state
	if a.err != "" {
		return app.Div().Class("revue-app").Body(
			app.Div().Class("error-banner").Body(
				app.H2().Text("Error"),
				app.P().Text(a.err),
			),
		)
	}

	// Loading state
	if a.summary == nil {
		return app.Div().Class("revue-app").Body(
			app.Div().Class("loading").Body(
				app.P().Text("Loading..."),
			),
		)
	}

	// Compute comment counts by file
	commentCounts := make(map[string]int)
	for _, c := range a.comments {
		if !c.Resolved {
			commentCounts[c.FilePath]++
		}
	}

	// Compute reviewed count
	reviewedCount := 0
	for _, f := range a.summary.Files {
		if a.reviewedFiles[f.Path] {
			reviewedCount++
		}
	}

	return app.Div().Class("revue-app").Body(
		// Help overlay
		app.If(a.showHelp, func() app.UI {
			return app.Div().Class("help-overlay").Body(
				app.Div().Class("help-modal").Body(
					app.H2().Text("Keyboard Shortcuts"),
					app.Div().Class("help-shortcuts").Body(
						helpRow("j / k", "Next / Previous file"),
						helpRow("n", "Jump to next unreviewed"),
						helpRow("x", "Toggle reviewed on current file"),
						helpRow("e / Shift+E", "Expand all / Collapse all"),
						helpRow("u / s", "Unified / Side-by-side mode"),
						helpRow("/", "Search within diff"),
						helpRow("?", "Toggle this help"),
						helpRow("Esc", "Close overlays"),
					),
				),
			)
		}),
		// Toolbar
		&Toolbar{
			Branch:        a.summary.Branch,
			Base:          a.summary.Base,
			DiffMode:      a.diffMode,
			Theme:         a.theme,
			CodeFontSize:  a.codeFontSize,
			ReviewedCount: reviewedCount,
			TotalCount:    len(a.summary.Files),
			OnDiffModeChange: func(mode DiffMode) {
				a.diffMode = mode
			},
			OnFontSizeChange: func(size CodeFontSize) {
				a.codeFontSize = size
				applyCodeFontSize(size)
			},
			OnThemeToggle: func() {
				a.theme = toggleTheme(a.theme)
			},
			OnExport: func() {
				md := GenerateMarkdown(a.summary.Branch, a.summary.Base, a.comments)
				downloadText("review.md", md)
			},
			OnCollapseAll: func() {
				for _, f := range a.summary.Files {
					a.collapsedFiles[f.Path] = true
				}
				SaveCollapsedFiles(a.summary.RepoPath, a.summary.Branch, a.collapsedFiles)
			},
			OnExpandAll: func() {
				for _, f := range a.summary.Files {
					a.collapsedFiles[f.Path] = false
				}
				SaveCollapsedFiles(a.summary.RepoPath, a.summary.Branch, a.collapsedFiles)
			},
			OnJumpNextUnreviewed: func() {
				for _, f := range a.summary.Files {
					if a.visibleFiles[f.Path] && !a.reviewedFiles[f.Path] {
						el := app.Window().Get("document").Call("getElementById", "file-"+f.Path)
						if !el.IsNull() && !el.IsUndefined() {
							el.Call("scrollIntoView", map[string]interface{}{"behavior": "smooth", "block": "start"})
						}
						break
					}
				}
			},
		},
		// Search bar
		&SearchBar{
			Query:   a.searchQuery,
			Visible: a.showSearch,
			OnQueryChange: func(query string) {
				a.searchQuery = query
			},
			OnClose: func() {
				a.showSearch = false
				a.searchQuery = ""
			},
		},
		// Main body
		app.Div().Class("main-body").Body(
			// Sidebar
			&Sidebar{
				Collapsed: a.sidebarCollapsed,
				OnToggleCollapse: func() {
					a.sidebarCollapsed = !a.sidebarCollapsed
				},
				Children: []app.UI{
					&FileTree{
						Files:         a.summary.Files,
						Visible:       a.visibleFiles,
						ReviewedFiles: a.reviewedFiles,
						CommentCounts: commentCounts,
						Filter:        a.fileFilter,
						OnToggleVisible: func(paths []string, visible bool) {
							for _, p := range paths {
								a.visibleFiles[p] = visible
							}
						},
						OnClickFile: func(path string) {
							// Scroll to the file in the diff area
							app.Window().Get("document").Call("getElementById", "file-"+path).Call("scrollIntoView", map[string]interface{}{"behavior": "smooth"})
						},
						OnFilterChange: func(filter string) {
							a.fileFilter = filter
						},
					},
					&CommitList{
						Commits:  a.summary.Commits,
						Selected: a.selectedCommits,
						OnToggleCommit: func(ctx app.Context, sha string) {
							if a.selectedCommits[sha] {
								delete(a.selectedCommits, sha)
							} else {
								a.selectedCommits[sha] = true
							}
							a.reloadVisibleDiffs(ctx)
						},
						OnSelectAll: func(ctx app.Context) {
							for _, c := range a.summary.Commits {
								a.selectedCommits[c.SHA] = true
							}
							a.reloadVisibleDiffs(ctx)
						},
						OnDeselectAll: func(ctx app.Context) {
							a.selectedCommits = make(map[string]bool)
							a.reloadVisibleDiffs(ctx)
						},
					},
				},
			},
			// Diff view
			&DiffView{
				Files:     a.summary.Files,
				Diffs:     a.diffs,
				Collapsed: a.collapsedFiles,
				Reviewed:  a.reviewedFiles,
				Visible:   a.visibleFiles,
				Loading:   a.loading,
				DiffMode:  a.diffMode,
				BaseName:  a.summary.Base,
				HeadName:  a.summary.Branch,
				Comments:  a.comments,
				SearchQuery: a.searchQuery,
				OnToggleCollapse: func(ctx app.Context, path string) {
					a.collapsedFiles[path] = !a.collapsedFiles[path]
					if !a.collapsedFiles[path] && a.diffs[path] == nil {
						a.requestDiff(ctx, path)
					}
					SaveCollapsedFiles(a.summary.RepoPath, a.summary.Branch, a.collapsedFiles)
				},
				OnToggleReviewed: func(ctx app.Context, path string) {
					a.reviewedFiles[path] = !a.reviewedFiles[path]
					if a.reviewedFiles[path] {
						a.collapsedFiles[path] = true
					}
					SaveReviewedFiles(a.summary.RepoPath, a.summary.Branch, a.reviewedFiles)
					SaveCollapsedFiles(a.summary.RepoPath, a.summary.Branch, a.collapsedFiles)
				},
				OnLineClick: func(filePath string, lineNum int, snippet string) {
					a.commentFormFile = filePath
					a.commentFormLine = lineNum
					a.commentFormSnippet = snippet
				},
				OnAddComment: func(filePath string, startLine, endLine int, snippet, body string) {
					a.addComment(filePath, startLine, endLine, snippet, body)
				},
				OnCancelComment: func() {
					a.commentFormFile = ""
					a.commentFormLine = 0
				},
				ActiveCommentFile: a.commentFormFile,
				ActiveCommentLine: a.commentFormLine,
			},
		),
	)
}
