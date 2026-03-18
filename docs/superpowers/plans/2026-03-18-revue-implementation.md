# Revue Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking. Use `/stg` skill for patches instead of git commits.

**Goal:** Build a local code review web application that shows git diffs between the current branch and a base branch, with comments, reviewed-file tracking, and markdown export.

**Architecture:** Go backend shells out to git CLI and parses output into structured JSON. Go-app WASM frontend renders the UI. All user state (comments, reviewed files, collapsed files) is stored in browser localStorage. Backend is stateless.

**Tech Stack:** Go, go-app v10 (WASM), git CLI, browser localStorage

**Spec:** `docs/superpowers/specs/2026-03-18-revue-design.md`

---

## File Structure

```
revue/
├── main.go                     # Entry point: CLI flags, server startup, go-app routes
├── go.mod
├── go.sum
├── CLAUDE.md                   # Project conventions for Claude
│
├── internal/
│   ├── git/
│   │   ├── git.go              # Git CLI execution helper (run commands, capture output)
│   │   ├── git_test.go
│   │   ├── diff.go             # Diff parser: git diff output → DiffFile/Hunk/Line structs
│   │   ├── diff_test.go
│   │   ├── log.go              # Log parser: git log output → Commit structs
│   │   ├── log_test.go
│   │   ├── summary.go          # Summary builder: combines log + diff-stat into Summary
│   │   ├── summary_test.go
│   │   ├── base.go             # Base branch auto-detection logic
│   │   └── base_test.go
│   │
│   ├── api/
│   │   ├── handler.go          # HTTP handlers: /api/summary, /api/diff, /api/file
│   │   └── handler_test.go
│   │
│   └── models/
│       └── models.go           # Shared data types: Commit, DiffFile, Hunk, Line, FileStat, Summary
│
├── frontend/
│   ├── app.go                  # Root app component, routing, theme init
│   ├── toolbar.go              # Toolbar component: branch info, diff mode, theme, export
│   ├── sidebar.go              # Sidebar container: collapsible, holds file tree + commits
│   ├── filetree.go             # File tree component: directory tree, checkboxes, filter
│   ├── commitlist.go           # Commit list component: checkboxes, select all
│   ├── diffview.go             # Main diff area: renders list of file diffs
│   ├── filediff.go             # Single file diff: header, actions, hunk rendering
│   ├── unifieddiff.go          # Unified diff renderer
│   ├── sidebyside.go           # Side-by-side diff renderer
│   ├── fullfile.go             # Full file with diff highlights renderer
│   ├── comment.go              # Comment component: inline display, edit, resolve
│   ├── outdated.go             # Outdated comments section
│   ├── storage.go              # localStorage wrapper: read/write comments, reviewed, collapsed, theme
│   ├── export.go               # Markdown export logic
│   └── theme.go                # Theme CSS variables, system detection, toggle
│
└── web/                        # Static assets served by go-app
    └── app.css                 # Theme CSS custom properties + layout styles
```

---

### Task 1: Project Scaffolding

**Files:**
- Create: `go.mod`, `main.go`, `internal/models/models.go`, `frontend/app.go`, `web/app.css`

- [ ] **Step 1: Initialize Go module**

```bash
cd /Users/yves/dev/src/github.com/eunomie/revue
go mod init github.com/eunomie/revue
```

- [ ] **Step 2: Add go-app dependency**

```bash
go get -u github.com/maxence-charriere/go-app/v10/pkg/app
```

- [ ] **Step 3: Create shared models**

Create `internal/models/models.go` with the core data types used by both backend and frontend:

```go
package models

// FileStat represents a changed file in the summary.
type FileStat struct {
    Path       string `json:"path"`
    Status     string `json:"status"` // "M", "A", "D", "R"
    Additions  int    `json:"additions"`
    Deletions  int    `json:"deletions"`
    OldPath    string `json:"oldPath,omitempty"` // for renames
}

// Commit represents a single git commit.
type Commit struct {
    SHA     string `json:"sha"`
    Short   string `json:"short"`
    Subject string `json:"subject"`
    Author  string `json:"author"`
}

// Summary is the eager-loaded initial data.
type Summary struct {
    RepoPath string     `json:"repoPath"`
    Branch   string     `json:"branch"`
    Base     string     `json:"base"`
    HeadSHA  string     `json:"headSHA"`
    BaseSHA  string     `json:"baseSHA"`
    Commits  []Commit   `json:"commits"`
    Files    []FileStat `json:"files"`
}

// Line represents a single line in a diff hunk.
type Line struct {
    Type     string `json:"type"` // "context", "add", "del"
    Content  string `json:"content"`
    OldNum   int    `json:"oldNum,omitempty"` // line number in base
    NewNum   int    `json:"newNum,omitempty"` // line number in head
}

// Hunk represents a diff hunk.
type Hunk struct {
    Header string `json:"header"` // @@ line
    Lines  []Line `json:"lines"`
}

// DiffFile represents the parsed diff for a single file.
type DiffFile struct {
    Path      string `json:"path"`
    Status    string `json:"status"`
    OldPath   string `json:"oldPath,omitempty"`
    Hunks     []Hunk `json:"hunks"`
}

// FileContent represents the full content of a file at a ref.
type FileContent struct {
    Path    string `json:"path"`
    Ref     string `json:"ref"`
    Content string `json:"content"`
}

// Comment represents a review comment stored in localStorage.
type Comment struct {
    ID          string `json:"id"`
    FilePath    string `json:"filePath"`
    CommitSHA   string `json:"commitSHA"`
    StartLine   int    `json:"startLine"`
    EndLine     int    `json:"endLine"`
    LineSnippet string `json:"lineSnippet"`
    Body        string `json:"body"`
    Resolved    bool   `json:"resolved"`
    CreatedAt   int64  `json:"createdAt"`
    UpdatedAt   int64  `json:"updatedAt"`
}
```

- [ ] **Step 4: Create minimal main.go**

Create `main.go` with CLI flag parsing, go-app routing, and HTTP server:

```go
package main

import (
    "flag"
    "fmt"
    "log"
    "net/http"
    "os"
    "path/filepath"

    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/frontend"
)

func main() {
    var (
        baseBranch string
        port       int
    )
    flag.StringVar(&baseBranch, "base", "", "Base branch for diff (auto-detected if not set)")
    flag.IntVar(&port, "port", 8080, "Port for the web server")
    flag.Parse()

    // Determine repo path: positional arg or cwd
    repoPath := "."
    if flag.NArg() > 0 {
        repoPath = flag.Arg(0)
    }
    repoPath, err := filepath.Abs(repoPath)
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\n", err)
        os.Exit(1)
    }

    // go-app component routing (runs in browser via WASM)
    app.Route("/", func() app.Composer { return &frontend.App{} })
    app.RunWhenOnBrowser()

    // HTTP server
    mux := http.NewServeMux()

    // API routes will be added in Task 5
    // mux.Handle("/api/", ...)

    // go-app handler serves the WASM app
    mux.Handle("/", &app.Handler{
        Name:  "Revue",
        Title: "Revue — Local Code Review",
        Styles: []string{
            "/web/app.css",
        },
    })

    addr := fmt.Sprintf(":%d", port)
    fmt.Printf("Revue listening on http://localhost%s\n", addr)
    fmt.Printf("Reviewing: %s\n", repoPath)
    if err := http.ListenAndServe(addr, mux); err != nil {
        log.Fatal(err)
    }
}
```

- [ ] **Step 5: Create minimal frontend App component**

Create `frontend/app.go`:

```go
package frontend

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// App is the root component of the revue application.
type App struct {
    app.Compo
}

func (a *App) Render() app.UI {
    return app.Div().Class("revue-app").Body(
        app.H1().Text("Revue"),
        app.P().Text("Local code review — loading..."),
    )
}
```

- [ ] **Step 6: Create base CSS with theme variables**

Create `web/app.css` with CSS custom properties for both themes:

```css
/* Theme: Solarized Light (default) */
:root,
[data-theme="light"] {
    --bg-editor: #fdf6e3;
    --bg-sidebar: #eee8d5;
    --bg-panel: #e8e1cb;
    --text-primary: #657b83;
    --text-secondary: #93a1a1;
    --text-emphasis: #586e75;
    --color-add: #859900;
    --color-del: #dc322f;
    --color-link: #268bd2;
    --bg-add: rgba(133, 153, 0, 0.08);
    --bg-del: rgba(220, 50, 47, 0.08);
    --border: #d3cbb7;
    --bg-hover: rgba(0, 0, 0, 0.04);
    --bg-selected: rgba(38, 139, 210, 0.08);
    --bg-comment: #e8e1cb;
    --color-comment-border: #268bd2;
    --bg-input: #fdf6e3;
}

/* Theme: Darcula */
[data-theme="dark"] {
    --bg-editor: #2b2b2b;
    --bg-sidebar: #313335;
    --bg-panel: #3c3f41;
    --text-primary: #a9b7c6;
    --text-secondary: #666666;
    --text-emphasis: #a9b7c6;
    --color-add: #6a8759;
    --color-del: #cc7832;
    --color-link: #6897bb;
    --bg-add: rgba(42, 82, 42, 0.3);
    --bg-del: rgba(120, 40, 40, 0.3);
    --border: #4e5254;
    --bg-hover: rgba(255, 255, 255, 0.04);
    --bg-selected: rgba(104, 151, 187, 0.15);
    --bg-comment: #344038;
    --color-comment-border: #6897bb;
    --bg-input: #2b2b2b;
}

/* Follow system preference when no explicit theme is set */
@media (prefers-color-scheme: dark) {
    :root:not([data-theme]) {
        --bg-editor: #2b2b2b;
        --bg-sidebar: #313335;
        --bg-panel: #3c3f41;
        --text-primary: #a9b7c6;
        --text-secondary: #666666;
        --text-emphasis: #a9b7c6;
        --color-add: #6a8759;
        --color-del: #cc7832;
        --color-link: #6897bb;
        --bg-add: rgba(42, 82, 42, 0.3);
        --bg-del: rgba(120, 40, 40, 0.3);
        --border: #4e5254;
        --bg-hover: rgba(255, 255, 255, 0.04);
        --bg-selected: rgba(104, 151, 187, 0.15);
        --bg-comment: #344038;
        --color-comment-border: #6897bb;
        --bg-input: #2b2b2b;
    }
}

/* Base layout */
* {
    margin: 0;
    padding: 0;
    box-sizing: border-box;
}

body {
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    background: var(--bg-editor);
    color: var(--text-primary);
}

.revue-app {
    display: flex;
    flex-direction: column;
    height: 100vh;
}

/* Toolbar */
.toolbar {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 12px;
    background: var(--bg-panel);
    border-bottom: 1px solid var(--border);
    font-size: 13px;
}

.toolbar-left, .toolbar-right {
    display: flex;
    align-items: center;
    gap: 12px;
}

.toolbar-btn {
    background: var(--bg-sidebar);
    color: var(--text-primary);
    border: 1px solid var(--border);
    padding: 3px 10px;
    border-radius: 4px;
    cursor: pointer;
    font-size: 12px;
}

.toolbar-btn:hover {
    background: var(--bg-hover);
}

.toolbar-btn.active {
    background: var(--bg-selected);
    border-color: var(--color-link);
}

/* Main body: sidebar + diff area */
.main-body {
    display: flex;
    flex: 1;
    overflow: hidden;
}

/* Sidebar */
.sidebar {
    width: 260px;
    background: var(--bg-sidebar);
    border-right: 1px solid var(--border);
    display: flex;
    flex-direction: column;
    overflow-y: auto;
    flex-shrink: 0;
    transition: width 0.2s ease;
}

.sidebar.collapsed {
    width: 40px;
}

.sidebar-section {
    padding: 8px;
}

.sidebar-section-title {
    font-weight: bold;
    font-size: 12px;
    color: var(--text-emphasis);
    margin-bottom: 6px;
    display: flex;
    align-items: center;
    justify-content: space-between;
}

/* Filter input */
.filter-input {
    width: 100%;
    padding: 4px 8px;
    background: var(--bg-input);
    border: 1px solid var(--border);
    border-radius: 3px;
    color: var(--text-primary);
    font-size: 12px;
    margin-bottom: 8px;
}

.filter-input::placeholder {
    color: var(--text-secondary);
}

/* File tree */
.file-tree-item {
    display: flex;
    align-items: center;
    padding: 2px 4px;
    font-size: 12px;
    cursor: pointer;
    border-radius: 3px;
    gap: 4px;
}

.file-tree-item:hover {
    background: var(--bg-hover);
}

.file-tree-item.selected {
    background: var(--bg-selected);
}

.file-status {
    font-weight: bold;
    width: 14px;
    text-align: center;
}

.file-status.added { color: var(--color-add); }
.file-status.deleted { color: var(--color-del); }
.file-status.modified { color: var(--color-add); }
.file-status.renamed { color: var(--color-link); }

.file-stats {
    margin-left: auto;
    font-size: 11px;
    color: var(--text-secondary);
}

.file-reviewed {
    color: var(--color-add);
    font-size: 11px;
}

/* Commit list */
.commit-item {
    padding: 4px 6px;
    font-size: 11px;
    border-radius: 3px;
    cursor: pointer;
    display: flex;
    align-items: flex-start;
    gap: 6px;
}

.commit-item:hover {
    background: var(--bg-hover);
}

.commit-sha {
    color: var(--color-link);
    font-family: monospace;
    font-size: 11px;
    flex-shrink: 0;
}

.commit-message {
    color: var(--text-primary);
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
}

/* Diff area */
.diff-area {
    flex: 1;
    overflow-y: auto;
    padding: 12px;
    background: var(--bg-editor);
}

/* File diff block */
.file-diff {
    margin-bottom: 16px;
}

.file-diff-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 6px 10px;
    background: var(--bg-panel);
    border-radius: 4px;
    margin-bottom: 4px;
    font-size: 13px;
}

.file-diff-header .filename {
    font-weight: bold;
    color: var(--text-emphasis);
}

.file-diff-actions {
    display: flex;
    gap: 6px;
}

/* Diff content */
.diff-content {
    font-family: "JetBrains Mono", "Fira Code", "SF Mono", "Menlo", monospace;
    font-size: 12px;
    line-height: 1.6;
}

.diff-hunk-header {
    color: var(--text-secondary);
    padding: 2px 8px;
    font-size: 11px;
}

.diff-line {
    display: flex;
    white-space: pre;
}

.diff-line-num {
    width: 50px;
    text-align: right;
    padding-right: 8px;
    color: var(--text-secondary);
    user-select: none;
    flex-shrink: 0;
    font-size: 11px;
}

.diff-line-content {
    flex: 1;
    padding: 0 8px;
}

.diff-line.add {
    background: var(--bg-add);
    border-left: 3px solid var(--color-add);
}

.diff-line.add .diff-line-content {
    color: var(--color-add);
}

.diff-line.del {
    background: var(--bg-del);
    border-left: 3px solid var(--color-del);
}

.diff-line.del .diff-line-content {
    color: var(--color-del);
}

.diff-line.context {
    border-left: 3px solid transparent;
}

/* Side-by-side */
.side-by-side {
    display: flex;
}

.side-by-side .side {
    flex: 1;
    overflow-x: auto;
}

.side-by-side .side:first-child {
    border-right: 1px solid var(--border);
}

.side-label {
    color: var(--color-link);
    font-size: 11px;
    padding: 4px 8px;
    border-bottom: 1px solid var(--border);
}

/* Comments */
.comment-inline {
    margin: 4px 0 4px 24px;
    padding: 8px;
    background: var(--bg-comment);
    border-left: 3px solid var(--color-comment-border);
    border-radius: 4px;
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    font-size: 13px;
}

.comment-header {
    color: var(--color-link);
    font-size: 11px;
    margin-bottom: 4px;
}

.comment-body {
    color: var(--text-primary);
}

.comment-actions {
    display: flex;
    gap: 6px;
    margin-top: 6px;
}

.comment-resolved-icon {
    cursor: pointer;
    color: var(--color-add);
    font-size: 12px;
}

.comment-textarea {
    width: 100%;
    min-height: 60px;
    padding: 8px;
    background: var(--bg-input);
    border: 1px solid var(--border);
    border-radius: 4px;
    color: var(--text-primary);
    font-family: -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto, sans-serif;
    font-size: 13px;
    resize: vertical;
}

/* Outdated comments section */
.outdated-section {
    margin: 8px 0;
    padding: 8px;
    background: var(--bg-panel);
    border-radius: 4px;
    opacity: 0.8;
}

.outdated-header {
    font-size: 12px;
    color: var(--text-secondary);
    cursor: pointer;
    display: flex;
    align-items: center;
    gap: 4px;
}

/* Expand control */
.expand-control {
    color: var(--color-link);
    font-size: 11px;
    padding: 2px 8px;
    cursor: pointer;
}

.expand-control:hover {
    text-decoration: underline;
}

/* Checkbox / tri-state */
.tree-checkbox {
    width: 14px;
    height: 14px;
    cursor: pointer;
    accent-color: var(--color-link);
}

/* Scrollbar styling */
::-webkit-scrollbar {
    width: 8px;
    height: 8px;
}

::-webkit-scrollbar-track {
    background: var(--bg-editor);
}

::-webkit-scrollbar-thumb {
    background: var(--border);
    border-radius: 4px;
}
```

- [ ] **Step 7: Verify the app builds and runs**

```bash
# Build WASM
GOARCH=wasm GOOS=js go build -o web/app.wasm .
# Build server
go build -o revue .
# Run (will fail on git commands but should serve the page)
./revue
```

Open http://localhost:8080 and verify the "Revue — loading..." placeholder renders.

- [ ] **Step 8: Create patch**

```bash
stg new scaffolding -m "Project scaffolding: go module, models, go-app setup, theme CSS"
stg refresh
```

---

### Task 2: Git CLI Execution Helper

**Files:**
- Create: `internal/git/git.go`, `internal/git/git_test.go`

- [ ] **Step 1: Write test for git command execution**

Create `internal/git/git_test.go`:

```go
package git

import (
    "context"
    "testing"
)

func TestRun_GitVersion(t *testing.T) {
    out, err := Run(context.Background(), ".", "version")
    if err != nil {
        t.Fatalf("expected no error, got: %v", err)
    }
    if len(out) == 0 {
        t.Fatal("expected output from git version")
    }
}

func TestRun_InvalidRepo(t *testing.T) {
    _, err := Run(context.Background(), "/nonexistent-path-xyz", "status")
    if err == nil {
        t.Fatal("expected error for invalid repo path")
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
cd /Users/yves/dev/src/github.com/eunomie/revue
go test ./internal/git/ -v
```

Expected: FAIL — package does not exist yet.

- [ ] **Step 3: Implement git.Run**

Create `internal/git/git.go`:

```go
package git

import (
    "bytes"
    "context"
    "fmt"
    "os/exec"
    "strings"
)

// Run executes a git command in the given repo directory and returns stdout.
func Run(ctx context.Context, repoDir string, args ...string) (string, error) {
    cmd := exec.CommandContext(ctx, "git", args...)
    cmd.Dir = repoDir

    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr

    if err := cmd.Run(); err != nil {
        return "", fmt.Errorf("git %s: %w\n%s", strings.Join(args, " "), err, stderr.String())
    }

    return stdout.String(), nil
}

// RunLines executes a git command and returns output split into lines (empty lines removed).
func RunLines(ctx context.Context, repoDir string, args ...string) ([]string, error) {
    out, err := Run(ctx, repoDir, args...)
    if err != nil {
        return nil, err
    }
    var lines []string
    for _, line := range strings.Split(out, "\n") {
        if line != "" {
            lines = append(lines, line)
        }
    }
    return lines, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/git/ -v
```

Expected: PASS

- [ ] **Step 5: Create patch**

```bash
stg new git-helper -m "Git CLI execution helper: Run and RunLines"
stg refresh
```

---

### Task 3: Base Branch Auto-Detection

**Files:**
- Create: `internal/git/base.go`, `internal/git/base_test.go`

- [ ] **Step 1: Write test for base branch detection**

Create `internal/git/base_test.go`:

```go
package git

import (
    "context"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

// setupTestRepo creates a temporary git repo with a given default branch.
func setupTestRepo(t *testing.T, branchName string) string {
    t.Helper()
    dir := t.TempDir()

    cmds := [][]string{
        {"git", "init", "-b", branchName, "."},
        {"git", "commit", "--allow-empty", "-m", "init"},
    }
    for _, args := range cmds {
        cmd := exec.Command(args[0], args[1:]...)
        cmd.Dir = dir
        if out, err := cmd.CombinedOutput(); err != nil {
            t.Fatalf("setup cmd %v failed: %v\n%s", args, err, out)
        }
    }
    return dir
}

func TestDetectBase_Main(t *testing.T) {
    dir := setupTestRepo(t, "main")
    base, err := DetectBase(context.Background(), dir)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if base != "main" {
        t.Errorf("expected main, got %s", base)
    }
}

func TestDetectBase_Master(t *testing.T) {
    dir := setupTestRepo(t, "master")
    base, err := DetectBase(context.Background(), dir)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if base != "master" {
        t.Errorf("expected master, got %s", base)
    }
}

func TestDetectBase_NotFound(t *testing.T) {
    dir := setupTestRepo(t, "feature-only")
    _, err := DetectBase(context.Background(), dir)
    if err == nil {
        t.Fatal("expected error when no known base branch exists")
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./internal/git/ -run TestDetectBase -v
```

Expected: FAIL — `DetectBase` not defined.

- [ ] **Step 3: Implement DetectBase**

Create `internal/git/base.go`:

```go
package git

import (
    "context"
    "fmt"
    "strings"
)

// defaultBranches lists candidate base branches in priority order.
var defaultBranches = []string{"main", "master", "develop"}

// DetectBase finds the base branch by checking for known default branch names.
// It checks local branches first, then remote tracking branches.
// It skips any candidate that is the current branch (diffing against yourself is empty).
func DetectBase(ctx context.Context, repoDir string) (string, error) {
    // Get current branch name
    currentBranch, err := Run(ctx, repoDir, "rev-parse", "--abbrev-ref", "HEAD")
    if err != nil {
        return "", err
    }
    currentBranch = strings.TrimSpace(currentBranch)

    // Get list of local branches
    out, err := Run(ctx, repoDir, "branch", "--format=%(refname:short)")
    if err != nil {
        return "", err
    }
    locals := strings.Fields(out)

    for _, candidate := range defaultBranches {
        if candidate == currentBranch {
            continue // skip — can't diff a branch against itself
        }
        for _, local := range locals {
            if local == candidate {
                return candidate, nil
            }
        }
    }

    // Check remote branches
    out, err = Run(ctx, repoDir, "branch", "-r", "--format=%(refname:short)")
    if err != nil {
        return "", err
    }
    remotes := strings.Fields(out)

    for _, candidate := range defaultBranches {
        for _, remote := range remotes {
            // Match "origin/main", "origin/master", etc.
            if strings.HasSuffix(remote, "/"+candidate) {
                return candidate, nil
            }
        }
    }

    return "", fmt.Errorf("no base branch found: tried %v", defaultBranches)
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/git/ -run TestDetectBase -v
```

Expected: PASS

- [ ] **Step 5: Create patch**

```bash
stg new base-detection -m "Base branch auto-detection: main, master, develop"
stg refresh
```

---

### Task 4: Git Log Parser + Diff Stat Parser

**Files:**
- Create: `internal/git/log.go`, `internal/git/log_test.go`, `internal/git/summary.go`, `internal/git/summary_test.go`

- [ ] **Step 1: Write test for log parsing**

Create `internal/git/log_test.go`:

```go
package git

import (
    "context"
    "os/exec"
    "testing"
)

func setupRepoWithCommits(t *testing.T) string {
    t.Helper()
    dir := t.TempDir()

    cmds := [][]string{
        {"git", "init", "-b", "main", "."},
        {"git", "commit", "--allow-empty", "-m", "init"},
        {"git", "checkout", "-b", "feature"},
        {"git", "commit", "--allow-empty", "-m", "first change"},
        {"git", "commit", "--allow-empty", "-m", "second change"},
    }
    for _, args := range cmds {
        cmd := exec.Command(args[0], args[1:]...)
        cmd.Dir = dir
        cmd.Env = append(cmd.Environ(),
            "GIT_AUTHOR_NAME=Test",
            "GIT_AUTHOR_EMAIL=test@test.com",
            "GIT_COMMITTER_NAME=Test",
            "GIT_COMMITTER_EMAIL=test@test.com",
        )
        if out, err := cmd.CombinedOutput(); err != nil {
            t.Fatalf("setup cmd %v failed: %v\n%s", args, err, out)
        }
    }
    return dir
}

func TestListCommits(t *testing.T) {
    dir := setupRepoWithCommits(t)
    commits, err := ListCommits(context.Background(), dir, "main")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(commits) != 2 {
        t.Fatalf("expected 2 commits, got %d", len(commits))
    }
    if commits[0].Subject != "second change" {
        t.Errorf("expected newest first, got %q", commits[0].Subject)
    }
    if commits[1].Subject != "first change" {
        t.Errorf("expected oldest second, got %q", commits[1].Subject)
    }
}
```

- [ ] **Step 2: Implement ListCommits**

Create `internal/git/log.go`:

```go
package git

import (
    "context"
    "strings"

    "github.com/eunomie/revue/internal/models"
)

// ListCommits returns commits between base and HEAD, newest first.
func ListCommits(ctx context.Context, repoDir, base string) ([]models.Commit, error) {
    // Format: short-sha<TAB>subject<TAB>author-name
    lines, err := RunLines(ctx, repoDir, "log",
        "--format=%h\t%s\t%an",
        base+"..HEAD",
    )
    if err != nil {
        return nil, err
    }

    commits := make([]models.Commit, 0, len(lines))
    for _, line := range lines {
        parts := strings.SplitN(line, "\t", 3)
        if len(parts) < 3 {
            continue
        }
        // Also get the full SHA
        fullSHA, err := Run(ctx, repoDir, "rev-parse", parts[0])
        if err != nil {
            continue
        }
        commits = append(commits, models.Commit{
            SHA:     strings.TrimSpace(fullSHA),
            Short:   parts[0],
            Subject: parts[1],
            Author:  parts[2],
        })
    }
    return commits, nil
}
```

- [ ] **Step 3: Run test to verify it passes**

```bash
go test ./internal/git/ -run TestListCommits -v
```

Expected: PASS

- [ ] **Step 4: Write test for file stat parsing**

Create `internal/git/summary_test.go`:

```go
package git

import (
    "context"
    "os"
    "os/exec"
    "path/filepath"
    "testing"
)

func setupRepoWithFiles(t *testing.T) string {
    t.Helper()
    dir := t.TempDir()

    cmds := [][]string{
        {"git", "init", "-b", "main", "."},
    }
    for _, args := range cmds {
        cmd := exec.Command(args[0], args[1:]...)
        cmd.Dir = dir
        cmd.Env = append(cmd.Environ(),
            "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@test.com",
            "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@test.com",
        )
        if out, err := cmd.CombinedOutput(); err != nil {
            t.Fatalf("setup cmd %v failed: %v\n%s", args, err, out)
        }
    }

    // Create a file and commit on main
    os.WriteFile(filepath.Join(dir, "existing.go"), []byte("package main\n"), 0644)
    gitRun(t, dir, "add", ".")
    gitRun(t, dir, "commit", "-m", "init with file")

    // Create feature branch with changes
    gitRun(t, dir, "checkout", "-b", "feature")
    os.WriteFile(filepath.Join(dir, "new.go"), []byte("package main\n\nfunc New() {}\n"), 0644)
    os.WriteFile(filepath.Join(dir, "existing.go"), []byte("package main\n\nfunc Existing() {}\n"), 0644)
    gitRun(t, dir, "add", ".")
    gitRun(t, dir, "commit", "-m", "add and modify files")

    return dir
}

func gitRun(t *testing.T, dir string, args ...string) {
    t.Helper()
    cmd := exec.Command("git", args...)
    cmd.Dir = dir
    cmd.Env = append(cmd.Environ(),
        "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@test.com",
        "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@test.com",
    )
    if out, err := cmd.CombinedOutput(); err != nil {
        t.Fatalf("git %v failed: %v\n%s", args, err, out)
    }
}

func TestListFileStats(t *testing.T) {
    dir := setupRepoWithFiles(t)
    stats, err := ListFileStats(context.Background(), dir, "main")
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if len(stats) != 2 {
        t.Fatalf("expected 2 files, got %d", len(stats))
    }

    // Check we have both files
    paths := map[string]bool{}
    for _, s := range stats {
        paths[s.Path] = true
        if s.Path == "new.go" && s.Status != "A" {
            t.Errorf("expected new.go to be Added, got %s", s.Status)
        }
        if s.Path == "existing.go" && s.Status != "M" {
            t.Errorf("expected existing.go to be Modified, got %s", s.Status)
        }
    }
    if !paths["new.go"] || !paths["existing.go"] {
        t.Errorf("missing expected files: %v", paths)
    }
}
```

- [ ] **Step 5: Implement ListFileStats**

Create `internal/git/summary.go`:

```go
package git

import (
    "context"
    "strconv"
    "strings"

    "github.com/eunomie/revue/internal/models"
)

// ListFileStats returns per-file stats for changes between base and HEAD.
func ListFileStats(ctx context.Context, repoDir, base string) ([]models.FileStat, error) {
    // --numstat gives: additions<TAB>deletions<TAB>path
    // --diff-filter gives status letters
    // We combine --name-status and --numstat in two calls for clarity.

    // Get status per file
    statusLines, err := RunLines(ctx, repoDir, "diff", "--name-status", base+"...HEAD")
    if err != nil {
        return nil, err
    }
    statusMap := make(map[string]string)
    renameMap := make(map[string]string) // newPath -> oldPath
    for _, line := range statusLines {
        parts := strings.Split(line, "\t")
        if len(parts) < 2 {
            continue
        }
        status := parts[0]
        if strings.HasPrefix(status, "R") {
            // Rename: R100\told\tnew
            if len(parts) >= 3 {
                statusMap[parts[2]] = "R"
                renameMap[parts[2]] = parts[1]
            }
        } else {
            statusMap[parts[1]] = status[:1]
        }
    }

    // Get numstat
    numLines, err := RunLines(ctx, repoDir, "diff", "--numstat", base+"...HEAD")
    if err != nil {
        return nil, err
    }

    var stats []models.FileStat
    for _, line := range numLines {
        parts := strings.Split(line, "\t")
        if len(parts) < 3 {
            continue
        }
        path := parts[2]
        // Handle renames: "old => new" or "{old => new}/path"
        if strings.Contains(path, " => ") {
            // Extract the new path for lookup
            path = extractNewPath(path)
        }

        adds, _ := strconv.Atoi(parts[0])
        dels, _ := strconv.Atoi(parts[1])

        stat := models.FileStat{
            Path:      path,
            Status:    statusMap[path],
            Additions: adds,
            Deletions: dels,
        }
        if old, ok := renameMap[path]; ok {
            stat.OldPath = old
        }
        if stat.Status == "" {
            stat.Status = "M" // fallback
        }
        stats = append(stats, stat)
    }
    return stats, nil
}

// extractNewPath handles git's rename path format.
func extractNewPath(path string) string {
    // Simple case: "old.go => new.go"
    if idx := strings.Index(path, " => "); idx >= 0 {
        // Check for brace syntax: "{old => new}/rest"
        if braceStart := strings.Index(path, "{"); braceStart >= 0 {
            braceEnd := strings.Index(path, "}")
            if braceEnd > braceStart {
                prefix := path[:braceStart]
                suffix := path[braceEnd+1:]
                inner := path[braceStart+1 : braceEnd]
                parts := strings.SplitN(inner, " => ", 2)
                if len(parts) == 2 {
                    return prefix + parts[1] + suffix
                }
            }
        }
        parts := strings.SplitN(path, " => ", 2)
        return parts[1]
    }
    return path
}

// BuildSummary creates the full summary for the initial load.
func BuildSummary(ctx context.Context, repoDir, base string) (*models.Summary, error) {
    branch, err := Run(ctx, repoDir, "rev-parse", "--abbrev-ref", "HEAD")
    if err != nil {
        return nil, err
    }

    headSHA, err := Run(ctx, repoDir, "rev-parse", "HEAD")
    if err != nil {
        return nil, err
    }

    baseSHA, err := Run(ctx, repoDir, "merge-base", base, "HEAD")
    if err != nil {
        return nil, err
    }

    commits, err := ListCommits(ctx, repoDir, base)
    if err != nil {
        return nil, err
    }

    files, err := ListFileStats(ctx, repoDir, base)
    if err != nil {
        return nil, err
    }

    return &models.Summary{
        RepoPath: repoDir,
        Branch:   strings.TrimSpace(branch),
        Base:     base,
        HeadSHA:  strings.TrimSpace(headSHA),
        BaseSHA:  strings.TrimSpace(baseSHA),
        Commits:  commits,
        Files:    files,
    }, nil
}
```

- [ ] **Step 6: Run all tests**

```bash
go test ./internal/git/ -v
```

Expected: All PASS

- [ ] **Step 7: Create patch**

```bash
stg new log-summary -m "Git log parser and file stat summary builder"
stg refresh
```

---

### Task 5: Diff Parser

**Files:**
- Create: `internal/git/diff.go`, `internal/git/diff_test.go`

- [ ] **Step 1: Write test for diff parsing**

Create `internal/git/diff_test.go`:

```go
package git

import (
    "testing"
)

func TestParseDiff(t *testing.T) {
    raw := `diff --git a/file.go b/file.go
index abc1234..def5678 100644
--- a/file.go
+++ b/file.go
@@ -1,4 +1,6 @@
 package main

-func old() {}
+func new() {
+    return
+}

`
    files := ParseDiff(raw)
    if len(files) != 1 {
        t.Fatalf("expected 1 file, got %d", len(files))
    }
    f := files[0]
    if f.Path != "file.go" {
        t.Errorf("expected path file.go, got %s", f.Path)
    }
    if len(f.Hunks) != 1 {
        t.Fatalf("expected 1 hunk, got %d", len(f.Hunks))
    }
    h := f.Hunks[0]

    // Count line types
    adds, dels, ctx := 0, 0, 0
    for _, l := range h.Lines {
        switch l.Type {
        case "add":
            adds++
        case "del":
            dels++
        case "context":
            ctx++
        }
    }
    if adds != 3 {
        t.Errorf("expected 3 additions, got %d", adds)
    }
    if dels != 1 {
        t.Errorf("expected 1 deletion, got %d", dels)
    }
    if ctx != 2 {
        t.Errorf("expected 2 context lines, got %d", ctx)
    }
}

func TestParseDiff_NewFile(t *testing.T) {
    raw := `diff --git a/new.go b/new.go
new file mode 100644
index 0000000..abc1234
--- /dev/null
+++ b/new.go
@@ -0,0 +1,3 @@
+package main
+
+func New() {}
`
    files := ParseDiff(raw)
    if len(files) != 1 {
        t.Fatalf("expected 1 file, got %d", len(files))
    }
    if files[0].Status != "A" {
        t.Errorf("expected status A, got %s", files[0].Status)
    }
}

func TestParseDiff_DeletedFile(t *testing.T) {
    raw := `diff --git a/old.go b/old.go
deleted file mode 100644
index abc1234..0000000
--- a/old.go
+++ /dev/null
@@ -1,2 +0,0 @@
-package main
-
`
    files := ParseDiff(raw)
    if len(files) != 1 {
        t.Fatalf("expected 1 file, got %d", len(files))
    }
    if files[0].Status != "D" {
        t.Errorf("expected status D, got %s", files[0].Status)
    }
}

func TestParseDiff_MultipleFiles(t *testing.T) {
    raw := `diff --git a/a.go b/a.go
index abc..def 100644
--- a/a.go
+++ b/a.go
@@ -1,1 +1,2 @@
 package main
+// a
diff --git a/b.go b/b.go
index abc..def 100644
--- a/b.go
+++ b/b.go
@@ -1,1 +1,2 @@
 package main
+// b
`
    files := ParseDiff(raw)
    if len(files) != 2 {
        t.Fatalf("expected 2 files, got %d", len(files))
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./internal/git/ -run TestParseDiff -v
```

Expected: FAIL — `ParseDiff` not defined.

- [ ] **Step 3: Implement ParseDiff**

Create `internal/git/diff.go`:

```go
package git

import (
    "context"
    "fmt"
    "regexp"
    "strconv"
    "strings"

    "github.com/eunomie/revue/internal/models"
)

var (
    diffFileRe = regexp.MustCompile(`^diff --git a/.+ b/(.+)$`)
    hunkRe     = regexp.MustCompile(`^@@ -(\d+)(?:,\d+)? \+(\d+)(?:,\d+)? @@(.*)$`)
)

// ParseDiff parses the output of git diff into structured DiffFile objects.
func ParseDiff(raw string) []models.DiffFile {
    lines := strings.Split(raw, "\n")
    var files []models.DiffFile
    var current *models.DiffFile
    var currentHunk *models.Hunk
    var oldLine, newLine int

    for _, line := range lines {
        // New file header
        if m := diffFileRe.FindStringSubmatch(line); m != nil {
            if current != nil {
                if currentHunk != nil {
                    current.Hunks = append(current.Hunks, *currentHunk)
                    currentHunk = nil
                }
                files = append(files, *current)
            }
            current = &models.DiffFile{
                Path:   m[1],
                Status: "M", // default, overridden below
            }
            continue
        }

        if current == nil {
            continue
        }

        // Detect file status from special lines
        if strings.HasPrefix(line, "new file mode") {
            current.Status = "A"
            continue
        }
        if strings.HasPrefix(line, "deleted file mode") {
            current.Status = "D"
            continue
        }
        if strings.HasPrefix(line, "rename from ") {
            current.OldPath = strings.TrimPrefix(line, "rename from ")
            current.Status = "R"
            continue
        }
        if strings.HasPrefix(line, "rename to ") {
            current.Path = strings.TrimPrefix(line, "rename to ")
            continue
        }

        // Skip index, ---, +++ lines
        if strings.HasPrefix(line, "index ") ||
            strings.HasPrefix(line, "--- ") ||
            strings.HasPrefix(line, "+++ ") {
            continue
        }

        // Hunk header
        if m := hunkRe.FindStringSubmatch(line); m != nil {
            if currentHunk != nil {
                current.Hunks = append(current.Hunks, *currentHunk)
            }
            oldLine, _ = strconv.Atoi(m[1])
            newLine, _ = strconv.Atoi(m[2])
            currentHunk = &models.Hunk{
                Header: line,
            }
            continue
        }

        if currentHunk == nil {
            continue
        }

        // Diff lines
        switch {
        case strings.HasPrefix(line, "+"):
            currentHunk.Lines = append(currentHunk.Lines, models.Line{
                Type:    "add",
                Content: line[1:],
                NewNum:  newLine,
            })
            newLine++
        case strings.HasPrefix(line, "-"):
            currentHunk.Lines = append(currentHunk.Lines, models.Line{
                Type:    "del",
                Content: line[1:],
                OldNum:  oldLine,
            })
            oldLine++
        case strings.HasPrefix(line, " "):
            currentHunk.Lines = append(currentHunk.Lines, models.Line{
                Type:    "context",
                Content: line[1:],
                OldNum:  oldLine,
                NewNum:  newLine,
            })
            oldLine++
            newLine++
        case line == `\ No newline at end of file`:
            // skip
        }
    }

    // Flush last file/hunk
    if current != nil {
        if currentHunk != nil {
            current.Hunks = append(current.Hunks, *currentHunk)
        }
        files = append(files, *current)
    }

    return files
}

// GetFileDiff returns the parsed diff for a specific file, optionally filtered by commits.
// When commitSHAs is provided, we create a temporary combined diff by applying
// only the selected commits' changes. We do this by generating individual diffs
// per commit and merging them, or by using git diff with the merge-base approach.
func GetFileDiff(ctx context.Context, repoDir, base, filePath string, commitSHAs []string) (*models.DiffFile, error) {
    var raw string
    var err error

    if len(commitSHAs) == 0 {
        // Full diff between base and HEAD
        raw, err = Run(ctx, repoDir, "diff", base+"...HEAD", "--", filePath)
    } else if len(commitSHAs) == 1 {
        // Single commit diff
        raw, err = Run(ctx, repoDir, "diff", commitSHAs[0]+"^.."+commitSHAs[0], "--", filePath)
    } else {
        // Multiple commits: sort by topology to find the range.
        // Use git log to determine the correct order among selected commits.
        // Then diff from the earliest parent to the latest commit.
        // Note: for non-contiguous selections this shows all changes in the
        // range including unselected commits — a known simplification.
        // A more accurate approach would diff each commit individually and merge.
        sortedSHAs, sortErr := sortCommitsByTopology(ctx, repoDir, base, commitSHAs)
        if sortErr != nil {
            return nil, sortErr
        }
        oldest := sortedSHAs[len(sortedSHAs)-1]
        newest := sortedSHAs[0]
        raw, err = Run(ctx, repoDir, "diff", oldest+"^.."+newest, "--", filePath)
    }
    if err != nil {
        return nil, err
    }

    files := ParseDiff(raw)
    if len(files) == 0 {
        return nil, fmt.Errorf("no diff found for %s", filePath)
    }
    return &files[0], nil
}

// sortCommitsByTopology returns the given SHAs sorted newest-first using git log.
func sortCommitsByTopology(ctx context.Context, repoDir, base string, shas []string) ([]string, error) {
    shaSet := make(map[string]bool, len(shas))
    for _, s := range shas {
        shaSet[s] = true
    }

    // Get all commits in topology order (newest first)
    allLines, err := RunLines(ctx, repoDir, "log", "--format=%H", base+"..HEAD")
    if err != nil {
        return nil, err
    }

    var sorted []string
    for _, sha := range allLines {
        if shaSet[strings.TrimSpace(sha)] {
            sorted = append(sorted, strings.TrimSpace(sha))
        }
    }
    if len(sorted) == 0 {
        return shas, nil // fallback
    }
    return sorted, nil
}

// GetFileContent returns the content of a file at a given ref.
func GetFileContent(ctx context.Context, repoDir, filePath, ref string) (*models.FileContent, error) {
    content, err := Run(ctx, repoDir, "show", ref+":"+filePath)
    if err != nil {
        return nil, err
    }
    return &models.FileContent{
        Path:    filePath,
        Ref:     ref,
        Content: content,
    }, nil
}
```

- [ ] **Step 4: Run tests to verify they pass**

```bash
go test ./internal/git/ -run TestParseDiff -v
```

Expected: All PASS

- [ ] **Step 5: Create patch**

```bash
stg new diff-parser -m "Diff parser: git diff output to structured DiffFile/Hunk/Line"
stg refresh
```

---

### Task 6: API Handlers

**Files:**
- Create: `internal/api/handler.go`, `internal/api/handler_test.go`
- Modify: `main.go` — wire up API routes

- [ ] **Step 1: Write test for summary endpoint**

Create `internal/api/handler_test.go`:

```go
package api

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "os/exec"
    "path/filepath"
    "testing"

    "github.com/eunomie/revue/internal/models"
)

func setupTestRepo(t *testing.T) string {
    t.Helper()
    dir := t.TempDir()
    env := []string{
        "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@test.com",
        "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@test.com",
    }

    run := func(args ...string) {
        cmd := exec.Command(args[0], args[1:]...)
        cmd.Dir = dir
        cmd.Env = append(cmd.Environ(), env...)
        if out, err := cmd.CombinedOutput(); err != nil {
            t.Fatalf("cmd %v failed: %v\n%s", args, err, out)
        }
    }

    run("git", "init", "-b", "main", ".")
    os.WriteFile(filepath.Join(dir, "hello.go"), []byte("package main\n"), 0644)
    run("git", "add", ".")
    run("git", "commit", "-m", "init")
    run("git", "checkout", "-b", "feature")
    os.WriteFile(filepath.Join(dir, "hello.go"), []byte("package main\n\nfunc Hello() {}\n"), 0644)
    run("git", "add", ".")
    run("git", "commit", "-m", "add hello func")

    return dir
}

func TestSummaryHandler(t *testing.T) {
    dir := setupTestRepo(t)
    h := NewHandler(dir, "main")

    req := httptest.NewRequest("GET", "/api/summary", nil)
    w := httptest.NewRecorder()

    h.HandleSummary(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
    }

    var summary models.Summary
    if err := json.Unmarshal(w.Body.Bytes(), &summary); err != nil {
        t.Fatalf("invalid json: %v", err)
    }

    if summary.Branch != "feature" {
        t.Errorf("expected branch feature, got %s", summary.Branch)
    }
    if len(summary.Commits) != 1 {
        t.Errorf("expected 1 commit, got %d", len(summary.Commits))
    }
    if len(summary.Files) != 1 {
        t.Errorf("expected 1 file, got %d", len(summary.Files))
    }
}

func TestDiffHandler(t *testing.T) {
    dir := setupTestRepo(t)
    h := NewHandler(dir, "main")

    req := httptest.NewRequest("GET", "/api/diff?file=hello.go", nil)
    w := httptest.NewRecorder()

    h.HandleDiff(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
    }

    var diff models.DiffFile
    if err := json.Unmarshal(w.Body.Bytes(), &diff); err != nil {
        t.Fatalf("invalid json: %v", err)
    }

    if diff.Path != "hello.go" {
        t.Errorf("expected hello.go, got %s", diff.Path)
    }
    if len(diff.Hunks) == 0 {
        t.Error("expected at least 1 hunk")
    }
}

func TestFileHandler(t *testing.T) {
    dir := setupTestRepo(t)
    h := NewHandler(dir, "main")

    req := httptest.NewRequest("GET", "/api/file?path=hello.go&ref=HEAD", nil)
    w := httptest.NewRecorder()

    h.HandleFile(w, req)

    if w.Code != http.StatusOK {
        t.Fatalf("expected 200, got %d: %s", w.Code, w.Body.String())
    }

    var fc models.FileContent
    if err := json.Unmarshal(w.Body.Bytes(), &fc); err != nil {
        t.Fatalf("invalid json: %v", err)
    }

    if fc.Path != "hello.go" {
        t.Errorf("expected hello.go, got %s", fc.Path)
    }
    if fc.Content == "" {
        t.Error("expected non-empty content")
    }
}
```

- [ ] **Step 2: Implement API handlers**

Create `internal/api/handler.go`:

```go
package api

import (
    "encoding/json"
    "net/http"
    "strings"

    "github.com/eunomie/revue/internal/git"
)

// Handler holds the configuration for API endpoints.
type Handler struct {
    repoDir string
    base    string
}

// NewHandler creates a new API handler.
func NewHandler(repoDir, base string) *Handler {
    return &Handler{repoDir: repoDir, base: base}
}

func writeJSON(w http.ResponseWriter, v any) {
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(v); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}

func writeError(w http.ResponseWriter, msg string, code int) {
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(code)
    json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// HandleSummary returns the initial summary: commits, file tree, refs.
func (h *Handler) HandleSummary(w http.ResponseWriter, r *http.Request) {
    summary, err := git.BuildSummary(r.Context(), h.repoDir, h.base)
    if err != nil {
        writeError(w, err.Error(), http.StatusInternalServerError)
        return
    }
    writeJSON(w, summary)
}

// HandleDiff returns the parsed diff for a specific file.
func (h *Handler) HandleDiff(w http.ResponseWriter, r *http.Request) {
    filePath := r.URL.Query().Get("file")
    if filePath == "" {
        writeError(w, "file parameter is required", http.StatusBadRequest)
        return
    }

    var commitSHAs []string
    if commits := r.URL.Query().Get("commits"); commits != "" {
        commitSHAs = strings.Split(commits, ",")
    }

    diff, err := git.GetFileDiff(r.Context(), h.repoDir, h.base, filePath, commitSHAs)
    if err != nil {
        writeError(w, err.Error(), http.StatusInternalServerError)
        return
    }
    writeJSON(w, diff)
}

// HandleFile returns the full content of a file at a given ref.
func (h *Handler) HandleFile(w http.ResponseWriter, r *http.Request) {
    filePath := r.URL.Query().Get("path")
    ref := r.URL.Query().Get("ref")
    if filePath == "" || ref == "" {
        writeError(w, "path and ref parameters are required", http.StatusBadRequest)
        return
    }

    content, err := git.GetFileContent(r.Context(), h.repoDir, filePath, ref)
    if err != nil {
        writeError(w, err.Error(), http.StatusInternalServerError)
        return
    }
    writeJSON(w, content)
}
```

- [ ] **Step 3: Run tests**

```bash
go test ./internal/api/ -v
```

Expected: All PASS

- [ ] **Step 4: Wire up API routes in main.go**

Update `main.go` to register API routes:

```go
// Replace the API placeholder comment with:
apiHandler := api.NewHandler(repoPath, baseBranch)
mux.HandleFunc("/api/summary", apiHandler.HandleSummary)
mux.HandleFunc("/api/diff", apiHandler.HandleDiff)
mux.HandleFunc("/api/file", apiHandler.HandleFile)
```

Also add base branch detection before the handler creation:

```go
// After repoPath is resolved, before go-app routing:
if baseBranch == "" {
    detected, err := git.DetectBase(context.Background(), repoPath)
    if err != nil {
        fmt.Fprintf(os.Stderr, "error: %v\nUse --base flag to specify the base branch.\n", err)
        os.Exit(1)
    }
    baseBranch = detected
}
```

- [ ] **Step 5: Run all tests**

```bash
go test ./... -v
```

Expected: All PASS

- [ ] **Step 6: Create patch**

```bash
stg new api-handlers -m "API handlers: /api/summary, /api/diff, /api/file"
stg refresh
```

---

### Task 7: Frontend — localStorage Wrapper

**Files:**
- Create: `frontend/storage.go`

- [ ] **Step 1: Implement localStorage wrapper**

Create `frontend/storage.go` using go-app's state management with persistence:

```go
package frontend

import (
    "encoding/json"

    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/internal/models"
)

// storageKey builds a localStorage key scoped to repo and branch.
func storageKey(repoPath, branch, suffix string) string {
    return "revue:" + repoPath + ":" + branch + ":" + suffix
}

// LoadReviewedFiles loads the reviewed state map from localStorage.
func LoadReviewedFiles(repoPath, branch string) map[string]bool {
    key := storageKey(repoPath, branch, "reviewed")
    raw := app.Window().Get("localStorage").Call("getItem", key)
    if raw.IsNull() || raw.IsUndefined() {
        return make(map[string]bool)
    }
    var m map[string]bool
    if err := json.Unmarshal([]byte(raw.String()), &m); err != nil {
        return make(map[string]bool)
    }
    return m
}

// SaveReviewedFiles saves the reviewed state map to localStorage.
func SaveReviewedFiles(repoPath, branch string, m map[string]bool) {
    key := storageKey(repoPath, branch, "reviewed")
    data, _ := json.Marshal(m)
    app.Window().Get("localStorage").Call("setItem", key, string(data))
}

// LoadCollapsedFiles loads the collapsed state map from localStorage.
func LoadCollapsedFiles(repoPath, branch string) map[string]bool {
    key := storageKey(repoPath, branch, "collapsed")
    raw := app.Window().Get("localStorage").Call("getItem", key)
    if raw.IsNull() || raw.IsUndefined() {
        return make(map[string]bool)
    }
    var m map[string]bool
    if err := json.Unmarshal([]byte(raw.String()), &m); err != nil {
        return make(map[string]bool)
    }
    return m
}

// SaveCollapsedFiles saves the collapsed state map to localStorage.
func SaveCollapsedFiles(repoPath, branch string, m map[string]bool) {
    key := storageKey(repoPath, branch, "collapsed")
    data, _ := json.Marshal(m)
    app.Window().Get("localStorage").Call("setItem", key, string(data))
}

// LoadComments loads comments from localStorage.
func LoadComments(repoPath, branch string) []models.Comment {
    key := storageKey(repoPath, branch, "comments")
    raw := app.Window().Get("localStorage").Call("getItem", key)
    if raw.IsNull() || raw.IsUndefined() {
        return nil
    }
    var comments []models.Comment
    if err := json.Unmarshal([]byte(raw.String()), &comments); err != nil {
        return nil
    }
    return comments
}

// SaveComments saves comments to localStorage.
func SaveComments(repoPath, branch string, comments []models.Comment) {
    key := storageKey(repoPath, branch, "comments")
    data, _ := json.Marshal(comments)
    app.Window().Get("localStorage").Call("setItem", key, string(data))
}

// LoadTheme loads the theme preference. Returns "" if not set (follow system).
func LoadTheme() string {
    raw := app.Window().Get("localStorage").Call("getItem", "revue:theme")
    if raw.IsNull() || raw.IsUndefined() {
        return ""
    }
    return raw.String()
}

// SaveTheme saves the theme preference. Pass "" to clear (follow system).
func SaveTheme(theme string) {
    if theme == "" {
        app.Window().Get("localStorage").Call("removeItem", "revue:theme")
    } else {
        app.Window().Get("localStorage").Call("setItem", "revue:theme", theme)
    }
}
```

- [ ] **Step 2: Create patch**

```bash
stg new storage -m "Frontend localStorage wrapper for comments, reviewed, collapsed, theme"
stg refresh
```

---

### Task 8: Frontend — Theme Management

**Files:**
- Create: `frontend/theme.go`

- [ ] **Step 1: Implement theme management**

Create `frontend/theme.go`:

```go
package frontend

import (
    "github.com/maxence-charriere/go-app/v10/pkg/app"
)

// initTheme sets the initial theme based on localStorage or system preference.
func initTheme() string {
    saved := LoadTheme()
    if saved != "" {
        applyTheme(saved)
        return saved
    }

    // Follow system preference
    if isDarkSystem() {
        applyTheme("dark")
        return "dark"
    }
    applyTheme("light")
    return "light"
}

// applyTheme sets the data-theme attribute on the document root.
func applyTheme(theme string) {
    app.Window().Get("document").Get("documentElement").Call("setAttribute", "data-theme", theme)
}

// isDarkSystem checks if the system prefers dark mode.
func isDarkSystem() bool {
    mq := app.Window().Call("matchMedia", "(prefers-color-scheme: dark)")
    return mq.Get("matches").Bool()
}

// toggleTheme switches between light and dark themes.
func toggleTheme(current string) string {
    next := "dark"
    if current == "dark" {
        next = "light"
    }
    SaveTheme(next)
    applyTheme(next)
    return next
}
```

- [ ] **Step 2: Create patch**

```bash
stg new theme-mgmt -m "Frontend theme management: system detection, toggle, persistence"
stg refresh
```

---

### Task 9: Frontend — Toolbar Component

**Files:**
- Create: `frontend/toolbar.go`

- [ ] **Step 1: Implement the toolbar**

Create `frontend/toolbar.go`:

```go
package frontend

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// DiffMode represents the current diff view mode.
type DiffMode string

const (
    DiffModeUnified  DiffMode = "unified"
    DiffModeSplit    DiffMode = "split"
    DiffModeFullFile DiffMode = "fullfile"
)

// Toolbar is the top toolbar component.
type Toolbar struct {
    app.Compo
    Branch   string
    Base     string
    DiffMode DiffMode
    Theme    string

    OnDiffModeChange func(DiffMode)
    OnThemeToggle    func()
    OnExport         func()
}

func (t *Toolbar) Render() app.UI {
    return app.Div().Class("toolbar").Body(
        // Left: branch info
        app.Div().Class("toolbar-left").Body(
            app.Span().Body(
                app.Text("branch: "),
                app.Strong().Text(t.Branch),
            ),
            app.Span().Class("toolbar-separator").Text("→"),
            app.Span().Body(
                app.Text("base: "),
                app.Strong().Text(t.Base),
            ),
        ),
        // Right: controls
        app.Div().Class("toolbar-right").Body(
            app.Button().
                Class("toolbar-btn", activeIf(t.DiffMode == DiffModeUnified)).
                Text("Unified").
                OnClick(func(ctx app.Context, e app.Event) {
                    if t.OnDiffModeChange != nil {
                        t.OnDiffModeChange(DiffModeUnified)
                    }
                }),
            app.Button().
                Class("toolbar-btn", activeIf(t.DiffMode == DiffModeSplit)).
                Text("Side-by-side").
                OnClick(func(ctx app.Context, e app.Event) {
                    if t.OnDiffModeChange != nil {
                        t.OnDiffModeChange(DiffModeSplit)
                    }
                }),
            app.Button().
                Class("toolbar-btn").
                Text(themeIcon(t.Theme)).
                OnClick(func(ctx app.Context, e app.Event) {
                    if t.OnThemeToggle != nil {
                        t.OnThemeToggle()
                    }
                }),
            app.Button().
                Class("toolbar-btn").
                Text("Export").
                OnClick(func(ctx app.Context, e app.Event) {
                    if t.OnExport != nil {
                        t.OnExport()
                    }
                }),
        ),
    )
}

func activeIf(cond bool) string {
    if cond {
        return "active"
    }
    return ""
}

func themeIcon(theme string) string {
    if theme == "dark" {
        return "☀️ Light"
    }
    return "🌙 Dark"
}
```

- [ ] **Step 2: Create patch**

```bash
stg new toolbar -m "Frontend toolbar component: branch info, diff mode, theme, export"
stg refresh
```

---

### Task 10: Frontend — File Tree Component

**Files:**
- Create: `frontend/filetree.go`

- [ ] **Step 1: Implement the file tree**

Create `frontend/filetree.go` with directory tree, tri-state checkboxes, filter, and click-to-scroll:

```go
package frontend

import (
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
                        newState := state != "all"
                        paths := allFilePaths(node)
                        if ft.OnToggleVisible != nil {
                            ft.OnToggleVisible(paths, newState)
                        }
                    }),
                    app.Span().Text("📁 "+node.Name),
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
    cb := app.Input().
        Class("tree-checkbox").
        Type("checkbox").
        OnClick(func(ctx app.Context, e app.Event) {
            onClick()
        })

    switch state {
    case "all":
        cb = cb.Checked(true)
    case "mixed":
        cb = cb.Checked(false) // will need JS to set indeterminate
    default:
        cb = cb.Checked(false)
    }
    return cb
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
```

Note: This file requires `"fmt"` import — add it to the imports.

- [ ] **Step 2: Create patch**

```bash
stg new filetree -m "Frontend file tree component with tri-state checkboxes and filter"
stg refresh
```

---

### Task 11: Frontend — Commit List Component

**Files:**
- Create: `frontend/commitlist.go`

- [ ] **Step 1: Implement the commit list**

Create `frontend/commitlist.go`:

```go
package frontend

import (
    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/internal/models"
)

// CommitList displays the list of commits with selection checkboxes.
type CommitList struct {
    app.Compo
    Commits  []models.Commit
    Selected map[string]bool // SHA -> selected

    OnToggleCommit func(sha string)
    OnSelectAll    func()
    OnDeselectAll  func()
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
                        cl.OnSelectAll()
                    }
                }),
            app.Button().
                Class("toolbar-btn").
                Text("Deselect all").
                Disabled(noneSelected).
                OnClick(func(ctx app.Context, e app.Event) {
                    if cl.OnDeselectAll != nil {
                        cl.OnDeselectAll()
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
                        OnClick(func(ctx app.Context, e app.Event) {
                            if cl.OnToggleCommit != nil {
                                cl.OnToggleCommit(c.SHA)
                            }
                        }),
                    app.Span().Class("commit-sha").Text(c.Short),
                    app.Span().Class("commit-message").Text(c.Subject),
                )
            }),
        ),
    )
}
```

Note: This file requires `"fmt"` import.

- [ ] **Step 2: Create patch**

```bash
stg new commitlist -m "Frontend commit list component with multi-select"
stg refresh
```

---

### Task 12: Frontend — Sidebar Container

**Files:**
- Create: `frontend/sidebar.go`

- [ ] **Step 1: Implement the sidebar container**

Create `frontend/sidebar.go`:

```go
package frontend

import "github.com/maxence-charriere/go-app/v10/pkg/app"

// Sidebar is the collapsible left sidebar.
type Sidebar struct {
    app.Compo
    Collapsed bool
    Children  []app.UI

    OnToggleCollapse func()
}

func (s *Sidebar) Render() app.UI {
    class := "sidebar"
    if s.Collapsed {
        class += " collapsed"
    }

    if s.Collapsed {
        return app.Div().Class(class).Body(
            app.Div().
                Style("display", "flex").
                Style("flex-direction", "column").
                Style("align-items", "center").
                Style("padding-top", "8px").
                Style("gap", "12px").
                Body(
                    app.Span().
                        Style("cursor", "pointer").
                        Style("font-size", "16px").
                        Text("📁").
                        Title("Files").
                        OnClick(func(ctx app.Context, e app.Event) {
                            if s.OnToggleCollapse != nil {
                                s.OnToggleCollapse()
                            }
                        }),
                    app.Span().
                        Style("cursor", "pointer").
                        Style("font-size", "16px").
                        Text("📝").
                        Title("Commits"),
                ),
        )
    }

    return app.Div().Class(class).Body(
        app.Div().
            Style("display", "flex").
            Style("justify-content", "flex-end").
            Style("padding", "4px").
            Body(
                app.Button().
                    Class("toolbar-btn").
                    Text("◀").
                    Title("Collapse sidebar").
                    OnClick(func(ctx app.Context, e app.Event) {
                        if s.OnToggleCollapse != nil {
                            s.OnToggleCollapse()
                        }
                    }),
            ),
        app.Range(s.Children).Slice(func(i int) app.UI {
            return s.Children[i]
        }),
    )
}
```

- [ ] **Step 2: Create patch**

```bash
stg new sidebar -m "Frontend collapsible sidebar container"
stg refresh
```

---

### Task 13: Frontend — Unified Diff Renderer

**Files:**
- Create: `frontend/unifieddiff.go`

- [ ] **Step 1: Implement unified diff rendering**

Create `frontend/unifieddiff.go`:

```go
package frontend

import (
    "fmt"

    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/internal/models"
)

// UnifiedDiff renders a file diff in unified format.
type UnifiedDiff struct {
    app.Compo
    Hunks         []models.Hunk
    Comments      []models.Comment
    FilePath      string
    SelectedLines map[int]bool // line indices selected for commenting

    OnLineClick func(lineIdx int)
    OnAddComment func(startLine, endLine int, snippet string)
}

func (ud *UnifiedDiff) Render() app.UI {
    return app.Div().Class("diff-content").Body(
        app.Range(ud.Hunks).Slice(func(i int) app.UI {
            return ud.renderHunk(ud.Hunks[i])
        }),
    )
}

func (ud *UnifiedDiff) renderHunk(hunk models.Hunk) app.UI {
    return app.Div().Body(
        app.Div().Class("diff-hunk-header").Text(hunk.Header),
        app.Range(hunk.Lines).Slice(func(i int) app.UI {
            line := hunk.Lines[i]
            return ud.renderLine(line)
        }),
    )
}

func (ud *UnifiedDiff) renderLine(line models.Line) app.UI {
    lineClass := "diff-line " + line.Type

    oldNum := ""
    if line.OldNum > 0 {
        oldNum = fmt.Sprintf("%d", line.OldNum)
    }
    newNum := ""
    if line.NewNum > 0 {
        newNum = fmt.Sprintf("%d", line.NewNum)
    }

    prefix := " "
    switch line.Type {
    case "add":
        prefix = "+"
    case "del":
        prefix = "-"
    }

    return app.Div().Class(lineClass).Body(
        app.Span().Class("diff-line-num").Text(oldNum),
        app.Span().Class("diff-line-num").Text(newNum),
        app.Span().Class("diff-line-content").Text(prefix + line.Content),
    )
}
```

- [ ] **Step 2: Create patch**

```bash
stg new unified-diff -m "Frontend unified diff renderer component"
stg refresh
```

---

### Task 14: Frontend — Side-by-Side Diff Renderer

**Files:**
- Create: `frontend/sidebyside.go`

- [ ] **Step 1: Implement side-by-side diff rendering**

Create `frontend/sidebyside.go`:

```go
package frontend

import (
    "fmt"

    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/internal/models"
)

// SideBySideDiff renders a file diff in side-by-side format.
type SideBySideDiff struct {
    app.Compo
    Hunks    []models.Hunk
    BaseName string // e.g. "main"
    HeadName string // e.g. "feature/auth"
}

// sidePair represents aligned left/right lines.
type sidePair struct {
    Left  *models.Line
    Right *models.Line
}

func (sbs *SideBySideDiff) Render() app.UI {
    return app.Div().Class("diff-content side-by-side").Body(
        app.Div().Class("side").Body(
            app.Div().Class("side-label").Text("BASE ("+sbs.BaseName+")"),
            app.Range(sbs.Hunks).Slice(func(i int) app.UI {
                return sbs.renderHunkSide(sbs.Hunks[i], "left")
            }),
        ),
        app.Div().Class("side").Body(
            app.Div().Class("side-label").Text("HEAD ("+sbs.HeadName+")"),
            app.Range(sbs.Hunks).Slice(func(i int) app.UI {
                return sbs.renderHunkSide(sbs.Hunks[i], "right")
            }),
        ),
    )
}

func (sbs *SideBySideDiff) buildPairs(hunk models.Hunk) []sidePair {
    var pairs []sidePair
    var delBuf, addBuf []models.Line

    flush := func() {
        for len(delBuf) > 0 || len(addBuf) > 0 {
            var p sidePair
            if len(delBuf) > 0 {
                l := delBuf[0]
                p.Left = &l
                delBuf = delBuf[1:]
            }
            if len(addBuf) > 0 {
                r := addBuf[0]
                p.Right = &r
                addBuf = addBuf[1:]
            }
            pairs = append(pairs, p)
        }
    }

    for _, line := range hunk.Lines {
        switch line.Type {
        case "del":
            delBuf = append(delBuf, line)
        case "add":
            addBuf = append(addBuf, line)
        case "context":
            flush()
            l := line
            pairs = append(pairs, sidePair{Left: &l, Right: &l})
        }
    }
    flush()
    return pairs
}

func (sbs *SideBySideDiff) renderHunkSide(hunk models.Hunk, side string) app.UI {
    pairs := sbs.buildPairs(hunk)
    return app.Div().Body(
        app.Range(pairs).Slice(func(i int) app.UI {
            p := pairs[i]
            var line *models.Line
            if side == "left" {
                line = p.Left
            } else {
                line = p.Right
            }
            return sbs.renderSideLine(line, side)
        }),
    )
}

func (sbs *SideBySideDiff) renderSideLine(line *models.Line, side string) app.UI {
    if line == nil {
        return app.Div().Class("diff-line").Body(
            app.Span().Class("diff-line-num").Text(""),
            app.Span().Class("diff-line-content").Text(""),
        )
    }

    lineClass := "diff-line"
    num := ""
    switch line.Type {
    case "del":
        lineClass += " del"
        num = fmt.Sprintf("%d", line.OldNum)
    case "add":
        lineClass += " add"
        num = fmt.Sprintf("%d", line.NewNum)
    case "context":
        if side == "left" {
            num = fmt.Sprintf("%d", line.OldNum)
        } else {
            num = fmt.Sprintf("%d", line.NewNum)
        }
    }

    return app.Div().Class(lineClass).Body(
        app.Span().Class("diff-line-num").Text(num),
        app.Span().Class("diff-line-content").Text(line.Content),
    )
}
```

- [ ] **Step 2: Create patch**

```bash
stg new sidebyside -m "Frontend side-by-side diff renderer component"
stg refresh
```

---

### Task 15: Frontend — Full File Renderer

**Files:**
- Create: `frontend/fullfile.go`

- [ ] **Step 1: Implement full file with diff highlights**

Create `frontend/fullfile.go`:

```go
package frontend

import (
    "fmt"
    "strings"

    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/internal/models"
)

// FullFileView renders the full file content with diff highlights.
type FullFileView struct {
    app.Compo
    Content      string          // full file content
    Hunks        []models.Hunk   // diff hunks for highlighting
    ExpandedRanges map[string]bool // "start-end" -> expanded
}

// lineInfo describes how to render a line in full-file view.
type lineInfo struct {
    Num     int
    Content string
    Type    string // "context", "add", "del", "unchanged"
}

func (fv *FullFileView) Render() app.UI {
    lines := fv.buildLineInfos()
    return app.Div().Class("diff-content").Body(
        app.Range(lines).Slice(func(i int) app.UI {
            li := lines[i]
            class := "diff-line"
            if li.Type == "add" {
                class += " add"
            }
            return app.Div().Class(class).Body(
                app.Span().Class("diff-line-num").Text(fmt.Sprintf("%d", li.Num)),
                app.Span().Class("diff-line-content").Text(li.Content),
            )
        }),
    )
}

func (fv *FullFileView) buildLineInfos() []lineInfo {
    fileLines := strings.Split(fv.Content, "\n")

    // Build a set of changed line numbers from hunks
    changedLines := map[int]string{} // lineNum -> "add"
    for _, hunk := range fv.Hunks {
        for _, line := range hunk.Lines {
            if line.Type == "add" && line.NewNum > 0 {
                changedLines[line.NewNum] = "add"
            }
        }
    }

    var infos []lineInfo
    for i, content := range fileLines {
        num := i + 1
        typ := "unchanged"
        if t, ok := changedLines[num]; ok {
            typ = t
        }
        infos = append(infos, lineInfo{
            Num:     num,
            Content: content,
            Type:    typ,
        })
    }
    return infos
}
```

- [ ] **Step 2: Create patch**

```bash
stg new fullfile -m "Frontend full file renderer with diff highlights"
stg refresh
```

---

### Task 16: Frontend — File Diff Component (Header + Actions)

**Files:**
- Create: `frontend/filediff.go`

- [ ] **Step 1: Implement file diff block with header and actions**

Create `frontend/filediff.go`:

```go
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
    Diff      *models.DiffFile // nil if not loaded yet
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
                            fd.OnToggleCollapse(fd.FileStat.Path)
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
```

- [ ] **Step 2: Create patch**

```bash
stg new filediff -m "Frontend file diff component with header, actions, and view modes"
stg refresh
```

---

### Task 17: Frontend — Main Diff Area

**Files:**
- Create: `frontend/diffview.go`

- [ ] **Step 1: Implement the main diff area**

Create `frontend/diffview.go`:

```go
package frontend

import (
    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/internal/models"
)

// DiffView is the main diff area showing all file diffs.
type DiffView struct {
    app.Compo
    Files          []models.FileStat
    Diffs          map[string]*models.DiffFile    // path -> diff
    FullFiles      map[string]*models.FileContent // path -> content
    Collapsed      map[string]bool
    Reviewed       map[string]bool
    Visible        map[string]bool
    ViewModes      map[string]string // path -> "diff"|"fullfile"|"base"|"head"
    Loading        map[string]bool
    DiffMode       DiffMode
    BaseName       string
    HeadName       string
    Comments       []models.Comment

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
```

- [ ] **Step 2: Create patch**

```bash
stg new diffview -m "Frontend main diff area component orchestrating file diffs"
stg refresh
```

---

### Task 18: Frontend — Comment Component

**Files:**
- Create: `frontend/comment.go`

- [ ] **Step 1: Implement inline comment component**

Create `frontend/comment.go`:

```go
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
            "💬 Comment",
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
        Text("💬✓").
        OnClick(func(ctx app.Context, e app.Event) {
            // Expand on click — unresolve
            if ic.OnResolve != nil {
                ic.OnResolve(ic.Comment.ID)
            }
        })
}

func (ic *InlineComment) renderEditor() app.UI {
    return app.Div().Class("comment-inline").Body(
        app.Textarea().
            Class("comment-textarea").
            Text(ic.EditBody).
            OnInput(func(ctx app.Context, e app.Event) {
                ic.EditBody = ctx.JSSrc().Get("value").String()
            }),
        app.Div().Class("comment-actions").Body(
            app.Button().Class("toolbar-btn").Text("Save").
                OnClick(func(ctx app.Context, e app.Event) {
                    if ic.OnSave != nil {
                        ic.OnSave(ic.Comment.ID, ic.EditBody)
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
    Body      string

    OnSubmit func(filePath string, startLine, endLine int, snippet, body string)
    OnCancel func()
}

func (ncf *NewCommentForm) Render() app.UI {
    return app.Div().Class("comment-inline").Body(
        app.Div().Class("comment-header").Text("New comment"),
        app.Textarea().
            Class("comment-textarea").
            Placeholder("Write a comment...").
            AutoFocus(true).
            OnInput(func(ctx app.Context, e app.Event) {
                ncf.Body = ctx.JSSrc().Get("value").String()
            }),
        app.Div().Class("comment-actions").Body(
            app.Button().Class("toolbar-btn").Text("Comment").
                OnClick(func(ctx app.Context, e app.Event) {
                    if ncf.OnSubmit != nil && ncf.Body != "" {
                        ncf.OnSubmit(ncf.FilePath, ncf.StartLine, ncf.EndLine, ncf.Snippet, ncf.Body)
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
```

- [ ] **Step 2: Create patch**

```bash
stg new comment -m "Frontend comment component: inline display, edit, resolve, new comment form"
stg refresh
```

---

### Task 19: Frontend — Outdated Comments Section

**Files:**
- Create: `frontend/outdated.go`

- [ ] **Step 1: Implement outdated comments section**

Create `frontend/outdated.go`:

```go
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
```

- [ ] **Step 2: Create patch**

```bash
stg new outdated -m "Frontend outdated comments section"
stg refresh
```

---

### Task 20: Frontend — Markdown Export

**Files:**
- Create: `frontend/export.go`

- [ ] **Step 1: Write test for markdown export**

Add export logic tests. Since this runs in WASM, we test the pure logic:

Create `frontend/export_test.go` (will run with standard Go, not WASM):

```go
package frontend

import (
    "strings"
    "testing"

    "github.com/eunomie/revue/internal/models"
)

func TestGenerateMarkdown(t *testing.T) {
    comments := []models.Comment{
        {
            FilePath:    "src/auth.go",
            CommitSHA:   "abc1234",
            StartLine:   14,
            EndLine:     17,
            LineSnippet: "+    token := r.Header.Get(\"Auth\")",
            Body:        "Check token format",
            Resolved:    false,
        },
        {
            FilePath:    "src/auth.go",
            CommitSHA:   "abc1234",
            StartLine:   20,
            EndLine:     20,
            LineSnippet: "+    return nil",
            Body:        "Should return error",
            Resolved:    true, // should be excluded
        },
        {
            FilePath:    "src/routes.go",
            CommitSHA:   "def5678",
            StartLine:   8,
            EndLine:     8,
            LineSnippet: "+    router.Use(auth.Middleware())",
            Body:        "Add rate limiting",
            Resolved:    false,
        },
    }

    md := GenerateMarkdown("feature/auth", "main", comments)

    if !strings.Contains(md, "feature/auth → main") {
        t.Error("missing branch info in header")
    }
    if !strings.Contains(md, "src/auth.go") {
        t.Error("missing file path")
    }
    if !strings.Contains(md, "Check token format") {
        t.Error("missing unresolved comment")
    }
    if strings.Contains(md, "Should return error") {
        t.Error("resolved comment should be excluded")
    }
    if !strings.Contains(md, "Add rate limiting") {
        t.Error("missing second file comment")
    }
}
```

- [ ] **Step 2: Run test to verify it fails**

```bash
go test ./frontend/ -run TestGenerateMarkdown -v
```

Expected: FAIL — `GenerateMarkdown` not defined.

- [ ] **Step 3: Implement markdown export**

Create `frontend/export.go`:

```go
package frontend

import (
    "fmt"
    "sort"
    "strings"

    "github.com/eunomie/revue/internal/models"
)

// GenerateMarkdown creates a markdown export of active, unresolved comments.
func GenerateMarkdown(branch, base string, comments []models.Comment) string {
    // Filter to unresolved only
    var active []models.Comment
    for _, c := range comments {
        if !c.Resolved {
            active = append(active, c)
        }
    }

    if len(active) == 0 {
        return fmt.Sprintf("# Code Review — %s → %s\n\nNo comments.\n", branch, base)
    }

    // Group by file
    grouped := make(map[string][]models.Comment)
    var fileOrder []string
    for _, c := range active {
        if _, exists := grouped[c.FilePath]; !exists {
            fileOrder = append(fileOrder, c.FilePath)
        }
        grouped[c.FilePath] = append(grouped[c.FilePath], c)
    }
    sort.Strings(fileOrder)

    var sb strings.Builder
    sb.WriteString(fmt.Sprintf("# Code Review — %s → %s\n\n", branch, base))

    for _, filePath := range fileOrder {
        sb.WriteString(fmt.Sprintf("## %s\n\n", filePath))

        // Sort comments by start line
        fileComments := grouped[filePath]
        sort.Slice(fileComments, func(i, j int) bool {
            return fileComments[i].StartLine < fileComments[j].StartLine
        })

        for _, c := range fileComments {
            lineRef := fmt.Sprintf("Line %d", c.StartLine)
            if c.EndLine > c.StartLine {
                lineRef = fmt.Sprintf("Lines %d-%d", c.StartLine, c.EndLine)
            }
            sb.WriteString(fmt.Sprintf("### %s (commit %s)\n\n", lineRef, c.CommitSHA[:7]))

            if c.LineSnippet != "" {
                sb.WriteString("```\n")
                sb.WriteString(c.LineSnippet + "\n")
                sb.WriteString("```\n\n")
            }

            sb.WriteString(fmt.Sprintf("> %s\n\n", c.Body))
        }
    }

    return sb.String()
}
```

- [ ] **Step 4: Run test to verify it passes**

```bash
go test ./frontend/ -run TestGenerateMarkdown -v
```

Expected: PASS

- [ ] **Step 5: Create patch**

```bash
stg new export -m "Markdown export: active unresolved comments grouped by file"
stg refresh
```

---

### Task 21: Frontend — Root App Component (Wire Everything Together)

**Files:**
- Modify: `frontend/app.go` — full rewrite with all state management and component composition

- [ ] **Step 1: Implement the full root App component**

Rewrite `frontend/app.go` to wire together all components, manage state, and handle API calls:

```go
package frontend

import (
    "encoding/json"
    "fmt"
    "net/url"
    "strings"
    "time"

    "github.com/maxence-charriere/go-app/v10/pkg/app"

    "github.com/eunomie/revue/internal/models"
)

// App is the root component of the revue application.
type App struct {
    app.Compo

    // Data from API
    summary *models.Summary

    // UI state
    theme            string
    diffMode         DiffMode
    sidebarCollapsed bool
    fileFilter       string
    visibleFiles     map[string]bool
    collapsedFiles   map[string]bool
    reviewedFiles    map[string]bool
    selectedCommits  map[string]bool

    // Diff data (lazy loaded)
    diffs     map[string]*models.DiffFile
    fullFiles map[string]*models.FileContent
    viewModes map[string]string
    loading   map[string]bool

    // Comments
    comments []models.Comment

    // Error state
    err string
}

func (a *App) OnMount(ctx app.Context) {
    a.theme = initTheme()
    a.diffMode = DiffModeUnified
    a.visibleFiles = make(map[string]bool)
    a.collapsedFiles = make(map[string]bool)
    a.reviewedFiles = make(map[string]bool)
    a.selectedCommits = make(map[string]bool)
    a.diffs = make(map[string]*models.DiffFile)
    a.fullFiles = make(map[string]*models.FileContent)
    a.viewModes = make(map[string]string)
    a.loading = make(map[string]bool)

    ctx.Async(func() {
        a.fetchSummary(ctx)
    })
}

func (a *App) fetchSummary(ctx app.Context) {
    var summary models.Summary
    raw := httpGet("/api/summary")
    if raw == "" {
        ctx.Dispatch(func(ctx app.Context) {
            a.err = "Failed to load summary"
        })
        return
    }
    if err := json.Unmarshal([]byte(raw), &summary); err != nil {
        ctx.Dispatch(func(ctx app.Context) {
            a.err = "Failed to parse summary: " + err.Error()
        })
        return
    }

    ctx.Dispatch(func(ctx app.Context) {
        a.summary = &summary

        // Initialize visibility: all files visible
        for _, f := range summary.Files {
            a.visibleFiles[f.Path] = true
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
                a.requestDiff(ctx, f.Path)
            }
        }
    })
}

func (a *App) requestDiff(ctx app.Context, path string) {
    if a.diffs[path] != nil || a.loading[path] {
        return
    }
    a.loading[path] = true

    ctx.Async(func() {
        endpoint := "/api/diff?file=" + url.QueryEscape(path)

        // Add commit filter if any commits are selected
        if len(a.selectedCommits) > 0 {
            var shas []string
            for sha := range a.selectedCommits {
                shas = append(shas, sha)
            }
            endpoint += "&commits=" + strings.Join(shas, ",")
        }

        raw := httpGet(endpoint)
        if raw == "" {
            ctx.Dispatch(func(ctx app.Context) {
                a.loading[path] = false
            })
            return
        }

        var diff models.DiffFile
        if err := json.Unmarshal([]byte(raw), &diff); err != nil {
            ctx.Dispatch(func(ctx app.Context) {
                a.loading[path] = false
            })
            return
        }

        ctx.Dispatch(func(ctx app.Context) {
            a.diffs[path] = &diff
            a.loading[path] = false
        })
    })
}

func (a *App) requestFile(ctx app.Context, path, ref string) {
    ctx.Async(func() {
        endpoint := fmt.Sprintf("/api/file?path=%s&ref=%s",
            url.QueryEscape(path), url.QueryEscape(ref))

        raw := httpGet(endpoint)
        if raw == "" {
            return
        }

        var fc models.FileContent
        if err := json.Unmarshal([]byte(raw), &fc); err != nil {
            return
        }

        ctx.Dispatch(func(ctx app.Context) {
            a.fullFiles[path] = &fc
            a.viewModes[path] = "fullfile"
        })
    })
}

func (a *App) Render() app.UI {
    if a.err != "" {
        return app.Div().Class("revue-app").Body(
            app.P().Style("padding", "20px").Style("color", "var(--color-del)").Text("Error: "+a.err),
        )
    }

    if a.summary == nil {
        return app.Div().Class("revue-app").Body(
            app.P().Style("padding", "20px").Text("Loading..."),
        )
    }

    // Compute comment counts per file
    commentCounts := make(map[string]int)
    for _, c := range a.comments {
        if !c.Resolved {
            commentCounts[c.FilePath]++
        }
    }

    return app.Div().Class("revue-app").Body(
        // Toolbar
        &Toolbar{
            Branch:   a.summary.Branch,
            Base:     a.summary.Base,
            DiffMode: a.diffMode,
            Theme:    a.theme,
            OnDiffModeChange: func(mode DiffMode) {
                a.diffMode = mode
            },
            OnThemeToggle: func() {
                a.theme = toggleTheme(a.theme)
            },
            OnExport: func() {
                md := GenerateMarkdown(a.summary.Branch, a.summary.Base, a.comments)
                // Download as file via JS
                downloadText("review.md", md)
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
                            // Scroll to file diff
                            app.Window().Get("document").
                                Call("getElementById", "file-"+path).
                                Call("scrollIntoView", map[string]interface{}{
                                    "behavior": "smooth",
                                })
                        },
                        OnFilterChange: func(filter string) {
                            a.fileFilter = filter
                        },
                    },
                    &CommitList{
                        Commits:  a.summary.Commits,
                        Selected: a.selectedCommits,
                        OnToggleCommit: func(sha string) {
                            if a.selectedCommits[sha] {
                                delete(a.selectedCommits, sha)
                            } else {
                                a.selectedCommits[sha] = true
                            }
                            // Clear cached diffs and reload
                            a.diffs = make(map[string]*models.DiffFile)
                        },
                        OnSelectAll: func() {
                            for _, c := range a.summary.Commits {
                                a.selectedCommits[c.SHA] = true
                            }
                            a.diffs = make(map[string]*models.DiffFile)
                        },
                        OnDeselectAll: func() {
                            a.selectedCommits = make(map[string]bool)
                            a.diffs = make(map[string]*models.DiffFile)
                        },
                    },
                },
            },
            // Diff area
            &DiffView{
                Files:     a.summary.Files,
                Diffs:     a.diffs,
                FullFiles: a.fullFiles,
                Collapsed: a.collapsedFiles,
                Reviewed:  a.reviewedFiles,
                Visible:   a.visibleFiles,
                ViewModes: a.viewModes,
                Loading:   a.loading,
                DiffMode:  a.diffMode,
                BaseName:  a.summary.Base,
                HeadName:  a.summary.Branch,
                Comments:  a.comments,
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
                OnRequestDiff: func(ctx app.Context, path string) {
                    a.viewModes[path] = "diff"
                    a.requestDiff(ctx, path)
                },
                OnRequestFile: func(ctx app.Context, path, ref string) {
                    a.requestFile(ctx, path, ref)
                },
            },
        ),
    )
}

// httpGet is a synchronous HTTP GET using JS fetch (for use in Async goroutines).
func httpGet(url string) string {
    promise := app.Window().Call("fetch", url)
    resp := await(promise)
    if resp.IsNull() || resp.IsUndefined() {
        return ""
    }
    if !resp.Get("ok").Bool() {
        return ""
    }
    textPromise := resp.Call("text")
    text := await(textPromise)
    return text.String()
}

// await waits for a JS Promise to resolve.
func await(promise app.Value) app.Value {
    ch := make(chan app.Value, 1)
    promise.Call("then", app.FuncOf(func(this app.Value, args []app.Value) any {
        ch <- args[0]
        return nil
    }))
    return <-ch
}

// downloadText triggers a file download in the browser.
func downloadText(filename, content string) {
    blob := app.Window().Get("Blob").New(
        []interface{}{content},
        map[string]interface{}{"type": "text/markdown"},
    )
    url := app.Window().Get("URL").Call("createObjectURL", blob)
    a := app.Window().Get("document").Call("createElement", "a")
    a.Set("href", url)
    a.Set("download", filename)
    a.Call("click")
    app.Window().Get("URL").Call("revokeObjectURL", url)
}
```

**Note:** This component has complexity around async API calls in WASM. The `httpGet`/`await` pattern bridges JS Promises to Go channels. This may need refinement during implementation — the exact go-app async patterns should be verified against the framework's documentation.

- [ ] **Step 2: Verify everything compiles**

```bash
GOARCH=wasm GOOS=js go build -o web/app.wasm .
go build -o revue .
```

- [ ] **Step 3: Create patch**

```bash
stg new root-app -m "Frontend root App component: wires all components, state, and API calls"
stg refresh
```

---

### Task 22: Integration Test — End to End

**Files:**
- Create: `integration_test.go`

- [ ] **Step 1: Write integration test for the API**

Create `integration_test.go`:

```go
package main

import (
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "os"
    "os/exec"
    "path/filepath"
    "testing"

    "github.com/eunomie/revue/internal/api"
    "github.com/eunomie/revue/internal/models"
)

func setupIntegrationRepo(t *testing.T) string {
    t.Helper()
    dir := t.TempDir()
    env := []string{
        "GIT_AUTHOR_NAME=Test", "GIT_AUTHOR_EMAIL=test@test.com",
        "GIT_COMMITTER_NAME=Test", "GIT_COMMITTER_EMAIL=test@test.com",
    }

    run := func(args ...string) {
        cmd := exec.Command(args[0], args[1:]...)
        cmd.Dir = dir
        cmd.Env = append(cmd.Environ(), env...)
        if out, err := cmd.CombinedOutput(); err != nil {
            t.Fatalf("cmd %v failed: %v\n%s", args, err, out)
        }
    }

    run("git", "init", "-b", "main", ".")

    // Initial files on main
    os.MkdirAll(filepath.Join(dir, "src"), 0755)
    os.WriteFile(filepath.Join(dir, "src/main.go"), []byte("package main\n\nfunc main() {}\n"), 0644)
    os.WriteFile(filepath.Join(dir, "src/utils.go"), []byte("package main\n"), 0644)
    run("git", "add", ".")
    run("git", "commit", "-m", "initial commit")

    // Feature branch
    run("git", "checkout", "-b", "feature/auth")
    os.WriteFile(filepath.Join(dir, "src/auth.go"), []byte("package main\n\nfunc Auth() error {\n\treturn nil\n}\n"), 0644)
    os.WriteFile(filepath.Join(dir, "src/main.go"), []byte("package main\n\nimport \"fmt\"\n\nfunc main() {\n\tfmt.Println(Auth())\n}\n"), 0644)
    run("git", "add", ".")
    run("git", "commit", "-m", "add auth")

    os.WriteFile(filepath.Join(dir, "src/auth.go"), []byte("package main\n\nimport \"errors\"\n\nfunc Auth() error {\n\treturn errors.New(\"unimplemented\")\n}\n"), 0644)
    run("git", "add", ".")
    run("git", "commit", "-m", "implement auth error")

    return dir
}

func TestIntegration_FullWorkflow(t *testing.T) {
    dir := setupIntegrationRepo(t)
    h := api.NewHandler(dir, "main")

    // 1. Get summary
    req := httptest.NewRequest("GET", "/api/summary", nil)
    w := httptest.NewRecorder()
    h.HandleSummary(w, req)

    if w.Code != 200 {
        t.Fatalf("summary: expected 200, got %d: %s", w.Code, w.Body.String())
    }

    var summary models.Summary
    json.Unmarshal(w.Body.Bytes(), &summary)

    if summary.Branch != "feature/auth" {
        t.Errorf("expected branch feature/auth, got %s", summary.Branch)
    }
    if len(summary.Commits) != 2 {
        t.Errorf("expected 2 commits, got %d", len(summary.Commits))
    }
    if len(summary.Files) < 2 {
        t.Errorf("expected at least 2 changed files, got %d", len(summary.Files))
    }

    // 2. Get diff for a file
    req = httptest.NewRequest("GET", "/api/diff?file=src/auth.go", nil)
    w = httptest.NewRecorder()
    h.HandleDiff(w, req)

    if w.Code != 200 {
        t.Fatalf("diff: expected 200, got %d: %s", w.Code, w.Body.String())
    }

    var diff models.DiffFile
    json.Unmarshal(w.Body.Bytes(), &diff)

    if diff.Path != "src/auth.go" {
        t.Errorf("expected src/auth.go, got %s", diff.Path)
    }
    if len(diff.Hunks) == 0 {
        t.Error("expected hunks in diff")
    }

    // 3. Get file content
    req = httptest.NewRequest("GET", "/api/file?path=src/auth.go&ref=HEAD", nil)
    w = httptest.NewRecorder()
    h.HandleFile(w, req)

    if w.Code != 200 {
        t.Fatalf("file: expected 200, got %d: %s", w.Code, w.Body.String())
    }

    var fc models.FileContent
    json.Unmarshal(w.Body.Bytes(), &fc)

    if fc.Content == "" {
        t.Error("expected non-empty file content")
    }
}
```

- [ ] **Step 2: Run integration tests**

```bash
go test -v -run TestIntegration
```

Expected: PASS

- [ ] **Step 3: Create patch**

```bash
stg new integration-test -m "Integration test: full API workflow with test git repo"
stg refresh
```

---

### Task 23: CLAUDE.md and Documentation

**Files:**
- Create: `CLAUDE.md`
- Update: `docs/superpowers/specs/2026-03-18-revue-design.md` (if needed)
- Update: `docs/superpowers/plans/2026-03-18-revue-implementation.md` (mark progress)

- [ ] **Step 1: Create CLAUDE.md**

Create `CLAUDE.md`:

```markdown
# Revue

Local code review web application for reviewing git changes before opening a Pull Request.

## Build & Run

```bash
# Build WASM frontend
GOARCH=wasm GOOS=js go build -o web/app.wasm .

# Build server
go build -o revue .

# Run against current directory
./revue

# Run against specific repo with options
./revue /path/to/repo --base main --port 9090
```

## Test

```bash
# All tests
go test ./...

# Specific package
go test ./internal/git/ -v
go test ./internal/api/ -v
go test ./frontend/ -v

# Integration tests
go test -v -run TestIntegration
```

## Architecture

- **Backend** (`main.go`, `internal/`): Go HTTP server, shells out to git CLI, serves JSON API
- **Frontend** (`frontend/`): Go-app WASM components, runs in browser
- **Models** (`internal/models/`): Shared data types between backend and frontend
- **Git** (`internal/git/`): Git CLI wrapper, diff/log parsers, base branch detection
- **API** (`internal/api/`): HTTP handlers for `/api/summary`, `/api/diff`, `/api/file`
- **Static** (`web/`): CSS and compiled WASM

## Conventions

- Use `go-app` v10 declarative syntax for UI components
- Backend is stateless — all user state in browser localStorage
- Git operations shell out to `git` CLI and parse output in Go
- Diff parsing is behind functions (designed for future interface extraction for difftastic)
- Themes: Solarized Light + Darcula, CSS custom properties
- Use `/stg` (Stacked Git) for patch management instead of git commits
```

- [ ] **Step 2: Create patch**

```bash
stg new claude-md -m "Add CLAUDE.md with build, test, and architecture docs"
stg refresh
```

---

## Known Limitations & Follow-up Work

These are acknowledged gaps that should be addressed in follow-up patches:

1. **Comment line-selection UX:** The `UnifiedDiff` component has `OnLineClick` and `OnAddComment` callback stubs but the comment creation workflow (select lines → "Add comment" button → form) is not fully wired in the root App. This needs a follow-up patch to integrate.
2. **Commit selection → file tree filtering:** The spec says "Selecting commits updates the file tree to show only files changed in those commits." Currently, commit selection clears cached diffs but doesn't filter the file tree. Follow-up needed.
3. **Side-by-side scroll synchronization:** The two side panels scroll independently. Synchronized scrolling needs JS interop.
4. **`matchMedia` listener for live theme updates:** Currently only checks system preference at init. A live listener should be added.
5. **WASM test isolation:** `frontend/export_test.go` may have build issues alongside WASM-dependent files. May need build tags or moving pure logic to a shared package.
6. **Non-contiguous commit selection:** Selecting commits 1 and 3 (but not 2) shows all changes in the range. True per-commit filtering would require diffing each commit individually and merging.

---

## Summary of Patches (in order)

| # | Patch Name | Description |
|---|---|---|
| 1 | scaffolding | Go module, models, go-app setup, theme CSS |
| 2 | git-helper | Git CLI execution helper |
| 3 | base-detection | Base branch auto-detection |
| 4 | log-summary | Git log parser and file stat summary |
| 5 | diff-parser | Diff parser |
| 6 | api-handlers | API HTTP handlers |
| 7 | storage | Frontend localStorage wrapper |
| 8 | theme-mgmt | Frontend theme management |
| 9 | toolbar | Frontend toolbar component |
| 10 | filetree | Frontend file tree with tri-state checkboxes |
| 11 | commitlist | Frontend commit list with multi-select |
| 12 | sidebar | Frontend collapsible sidebar |
| 13 | unified-diff | Frontend unified diff renderer |
| 14 | sidebyside | Frontend side-by-side diff renderer |
| 15 | fullfile | Frontend full file renderer |
| 16 | filediff | Frontend file diff component |
| 17 | diffview | Frontend main diff area |
| 18 | comment | Frontend comment component |
| 19 | outdated | Frontend outdated comments section |
| 20 | export | Markdown export |
| 21 | root-app | Root App component wiring everything |
| 22 | integration-test | Integration tests |
| 23 | claude-md | CLAUDE.md documentation |
