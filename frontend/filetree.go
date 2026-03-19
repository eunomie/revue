package frontend

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"

	"github.com/maxence-charriere/go-app/v10/pkg/app"

	"github.com/eunomie/revue/internal/models"
)

// TreeNode represents a file or directory in the tree.
type TreeNode struct {
	Name     string
	Path     string
	IsDir    bool
	File     *models.FileStat // nil for directories
	Children []*TreeNode
}

// buildTree converts a flat file list into a tree structure.
func buildTree(files []models.FileStat) []*TreeNode {
	root := &TreeNode{IsDir: true}
	for i := range files {
		parts := strings.Split(files[i].Path, "/")
		node := root
		for j, part := range parts {
			isLast := j == len(parts)-1
			found := false
			for _, child := range node.Children {
				if child.Name == part {
					node = child
					found = true
					break
				}
			}
			if !found {
				child := &TreeNode{
					Name:  part,
					Path:  strings.Join(parts[:j+1], "/"),
					IsDir: !isLast,
				}
				if isLast {
					child.File = &files[i]
				}
				node.Children = append(node.Children, child)
				node = child
			}
		}
	}
	sortTree(root)
	return root.Children
}

func sortTree(node *TreeNode) {
	sort.Slice(node.Children, func(i, j int) bool {
		// Directories first, then alphabetical
		if node.Children[i].IsDir != node.Children[j].IsDir {
			return node.Children[i].IsDir
		}
		return node.Children[i].Name < node.Children[j].Name
	})
	for _, child := range node.Children {
		if child.IsDir {
			sortTree(child)
		}
	}
}

// SortFilesAsTree returns files sorted in tree order (dirs-first, alphabetical at each level).
func SortFilesAsTree(files []models.FileStat) []models.FileStat {
	tree := buildTree(files)
	fileMap := make(map[string]models.FileStat, len(files))
	for _, f := range files {
		fileMap[f.Path] = f
	}
	paths := collectLeafPaths(tree)
	sorted := make([]models.FileStat, 0, len(paths))
	for _, p := range paths {
		if f, ok := fileMap[p]; ok {
			sorted = append(sorted, f)
		}
	}
	return sorted
}

func collectLeafPaths(nodes []*TreeNode) []string {
	var paths []string
	for _, n := range nodes {
		if n.IsDir {
			paths = append(paths, collectLeafPaths(n.Children)...)
		} else {
			paths = append(paths, n.Path)
		}
	}
	return paths
}

// checkState returns "all", "none", or "mixed" for a directory.
func checkState(node *TreeNode, visible map[string]bool) string {
	if !node.IsDir {
		if visible[node.Path] {
			return "all"
		}
		return "none"
	}
	hasChecked, hasUnchecked := false, false
	for _, child := range node.Children {
		state := checkState(child, visible)
		switch state {
		case "all":
			hasChecked = true
		case "none":
			hasUnchecked = true
		case "mixed":
			return "mixed"
		}
		if hasChecked && hasUnchecked {
			return "mixed"
		}
	}
	if hasChecked {
		return "all"
	}
	return "none"
}

// allFilePaths returns all file paths under a tree node.
func allFilePaths(node *TreeNode) []string {
	if !node.IsDir {
		return []string{node.Path}
	}
	var paths []string
	for _, child := range node.Children {
		paths = append(paths, allFilePaths(child)...)
	}
	return paths
}

// FileTree is the file tree sidebar component.
type FileTree struct {
	app.Compo
	Files         []models.FileStat
	Visible       map[string]bool
	ReviewedFiles map[string]bool
	CommentCounts map[string]int
	Filter        string

	OnToggleVisible func(paths []string, visible bool)
	OnClickFile     func(path string)
	OnFilterChange  func(filter string)
}

func (ft *FileTree) Render() app.UI {
	tree := buildTree(ft.Files)
	return app.Div().Class("sidebar-section").Body(
		app.Div().Class("sidebar-section-title").Body(
			app.Text("Files"),
			app.Span().Class("file-stats").Text(
				fmt.Sprintf("(%d changed)", len(ft.Files)),
			),
		),
		app.Input().
			Class("filter-input").
			Type("text").
			Placeholder("Filter files...").
			Value(ft.Filter).
			OnInput(func(ctx app.Context, e app.Event) {
				if ft.OnFilterChange != nil {
					ft.OnFilterChange(ctx.JSSrc().Get("value").String())
				}
			}),
		app.Div().Body(
			app.Range(tree).Slice(func(i int) app.UI {
				return ft.renderNode(tree[i], 0)
			}),
		),
	)
}

func fileIcon(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".go":
		return "code"
	case ".js", ".mjs", ".cjs", ".ts", ".tsx":
		return "javascript"
	case ".py":
		return "code"
	case ".rs", ".c", ".cpp", ".h", ".hpp":
		return "code"
	case ".rb":
		return "code"
	case ".java", ".kt":
		return "coffee"
	case ".css", ".scss", ".less":
		return "palette"
	case ".html", ".htm", ".tmpl":
		return "language"
	case ".json", ".yaml", ".yml", ".toml":
		return "data_object"
	case ".md", ".txt", ".rst":
		return "description"
	case ".sh", ".bash", ".zsh":
		return "terminal"
	case ".sql":
		return "storage"
	case ".proto":
		return "hub"
	case ".mod", ".sum":
		return "package_2"
	default:
		if strings.HasSuffix(path, "Dockerfile") {
			return "deployed_code"
		}
		if strings.HasSuffix(path, "Makefile") {
			return "build"
		}
		return "draft"
	}
}

func (ft *FileTree) renderNode(node *TreeNode, depth int) app.UI {
	// Apply filter
	if ft.Filter != "" {
		if !node.IsDir && !strings.Contains(strings.ToLower(node.Path), strings.ToLower(ft.Filter)) {
			return app.Text("")
		}
		if node.IsDir && !ft.dirMatchesFilter(node) {
			return app.Text("")
		}
	}

	indent := depth * 16

	if node.IsDir {
		state := checkState(node, ft.Visible)
		return app.Div().Body(
			app.Div().Class("file-tree-item").
				Style("padding-left", fmt.Sprintf("%dpx", indent)).
				Body(
					ft.renderCheckbox(state, func() {
						// Compute state at click time from the live map, not the captured render-time value
						currentState := checkState(node, ft.Visible)
						newState := currentState != "all"
						paths := allFilePaths(node)
						if ft.OnToggleVisible != nil {
							ft.OnToggleVisible(paths, newState)
						}
					}),
					app.Span().Class("material-symbols-outlined file-icon").Text("folder"),
				app.Span().Text(node.Name),
				),
			app.Div().Body(
				app.Range(node.Children).Slice(func(i int) app.UI {
					return ft.renderNode(node.Children[i], depth+1)
				}),
			),
		)
	}

	// File node
	file := node.File
	return app.Div().Class("file-tree-item").
		Style("padding-left", fmt.Sprintf("%dpx", indent)).
		Body(
			ft.renderCheckbox(boolToState(ft.Visible[node.Path]), func() {
				if ft.OnToggleVisible != nil {
					ft.OnToggleVisible([]string{node.Path}, !ft.Visible[node.Path])
				}
			}),
			app.Span().Class("file-status", statusClass(file.Status)).Text(file.Status),
			app.Span().Class("material-symbols-outlined file-icon").Text(fileIcon(node.Path)),
			app.Span().
				Style("cursor", "pointer").
				Text(node.Name).
				OnClick(func(ctx app.Context, e app.Event) {
					if ft.OnClickFile != nil {
						ft.OnClickFile(node.Path)
					}
				}),
			app.If(ft.ReviewedFiles[node.Path], func() app.UI {
				return app.Span().Class("file-reviewed").Text("✓")
			}),
			app.If(ft.CommentCounts[node.Path] > 0, func() app.UI {
				return app.Span().Class("file-stats").Text(
					fmt.Sprintf("💬%d", ft.CommentCounts[node.Path]),
				)
			}),
			app.Span().Class("file-stats").Text(
				fmt.Sprintf("+%d -%d", file.Additions, file.Deletions),
			),
		)
}

func (ft *FileTree) renderCheckbox(state string, onClick func()) app.UI {
	icon := "check_box_outline_blank"
	if state == "all" {
		icon = "check_box"
	} else if state == "mixed" {
		icon = "indeterminate_check_box"
	}
	return app.Span().
		Class("material-symbols-outlined tree-checkbox").
		Text(icon).
		OnClick(func(ctx app.Context, e app.Event) {
			onClick()
		})
}

func (ft *FileTree) dirMatchesFilter(node *TreeNode) bool {
	for _, child := range node.Children {
		if child.IsDir {
			if ft.dirMatchesFilter(child) {
				return true
			}
		} else {
			if strings.Contains(strings.ToLower(child.Path), strings.ToLower(ft.Filter)) {
				return true
			}
		}
	}
	return false
}

func boolToState(b bool) string {
	if b {
		return "all"
	}
	return "none"
}

func statusClass(status string) string {
	switch status {
	case "A":
		return "added"
	case "D":
		return "deleted"
	case "M":
		return "modified"
	case "R":
		return "renamed"
	default:
		return ""
	}
}
