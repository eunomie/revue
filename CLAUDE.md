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

# Review the last N commits
./revue --base HEAD~5
```

## Docker

```bash
docker build -t revue .

docker run --rm -p 8080:8080 \
  -v ./my-repo:/src/my-repo \
  revue my-repo --base main
```

## Test

```bash
# All tests
go test ./...

# Specific package
go test ./internal/git/ -v
go test ./internal/api/ -v
go test ./internal/highlight/ -v
go test ./frontend/ -v

# Integration tests
go test -v -run TestIntegration
```

## Architecture

```
revue/
├── main.go                        # Entry point: CLI flags, HTTP server, go-app routes
├── Dockerfile                     # Multi-stage build for containerized usage
│
├── internal/
│   ├── git/
│   │   ├── git.go                 # Git CLI execution helper (Run, RunLines)
│   │   ├── base.go                # Base branch auto-detection
│   │   ├── log.go                 # Log parser: git log → Commit structs
│   │   ├── summary.go             # Summary builder: commits + file stats
│   │   └── diff.go                # Diff parser + syntax/word highlighting
│   │
│   ├── api/
│   │   └── handler.go             # HTTP handlers: /api/summary, /api/diff, /api/file
│   │
│   ├── highlight/
│   │   ├── highlight.go           # Chroma-based syntax tokenization
│   │   └── worddiff.go            # LCS-based word-level diff computation
│   │
│   └── models/
│       └── models.go              # Shared types: Commit, DiffFile, Hunk, Line, Comment, Token
│
├── frontend/
│   ├── app.go                     # Root component: state management, API calls, keyboard shortcuts
│   ├── toolbar.go                 # Toolbar: branch info, diff mode, font size, theme, export
│   ├── sidebar.go                 # Collapsible sidebar container
│   ├── filetree.go                # File tree: directory tree, tri-state checkboxes, filter, icons
│   ├── commitlist.go              # Commit list: checkboxes, select/deselect all
│   ├── diffview.go                # Main diff area: orchestrates file diffs
│   ├── filediff.go                # Single file diff: header, actions, view mode dispatch
│   ├── unifieddiff.go             # Unified diff renderer with inline comments
│   ├── sidebyside.go              # Side-by-side diff renderer (CSS Grid aligned)
│   ├── comment.go                 # Inline comment display (markdown), edit, new comment form
│   ├── outdated.go                # Outdated comments section
│   ├── search.go                  # Search bar component
│   ├── export.go                  # Markdown export of comments
│   ├── storage.go                 # localStorage wrapper for persisted state
│   └── theme.go                   # Theme + font size management
│
└── web/
    └── app.css                    # All CSS: themes, layout, diff, comments, icons
```

### Key patterns

- **Backend** (`main.go`, `internal/`): Go HTTP server, shells out to git CLI, parses output into JSON. Stateless.
- **Frontend** (`frontend/`): Go-app v10 WASM components running in browser.
- **State**: all user state (comments, reviewed files, collapsed files, theme) in browser localStorage.
- **Syntax highlighting**: Chroma tokenizes on the backend, CSS classes render colors on the frontend.
- **Word-level diffs**: LCS algorithm pairs changed words within del/add line pairs.
- **Side-by-side alignment**: CSS Grid with `grid-template-columns: 1fr 1fr` — rows auto-size to tallest cell.
- **Comments**: rendered as markdown (goldmark), stored in localStorage keyed by repo+branch.
- **Keyboard shortcuts**: global JS keydown listener + `ctx.Dispatch(nil)` to trigger go-app re-renders.

## Conventions

- Use `go-app` v10 declarative syntax for UI components
- Backend is stateless — all user state in browser localStorage
- Git operations shell out to `git` CLI and parse output in Go
- Diff parsing is behind functions (designed for future interface extraction for difftastic)
- Themes: Solarized Light (default) + Darcula, via CSS custom properties
- Material Symbols Outlined for file icons (loaded from Google Fonts CDN)
- Use `stg` (Stacked Git) for patch management instead of git commits
- No Co-Authored-By lines in commits/patches
- API paths are validated against traversal attacks (no `..`, no absolute paths, SHA format check)
