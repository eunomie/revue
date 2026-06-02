# Revue

Local code review web application for reviewing git changes before opening a Pull Request.

The frontend is a React + TypeScript single-page app built with [Vite](https://vite.dev/)
and powered by [`@pierre/diffs`](https://diffs.com) (diff rendering, Shiki syntax
highlighting, inline annotations) and [`@pierre/trees`](https://trees.software)
(the file tree). The Go backend is a thin, stateless git wrapper that serves the
built SPA and a small JSON/text API. The built frontend is embedded into the Go
binary via `go:embed`, so a single binary is fully self-contained.

## Build & Run

```bash
# Build everything (frontend → ui/dist, then the embedding Go binary)
make build

# Or step by step:
make ui              # cd ui && npm install && npm run build:fast  → ui/dist
go build -o revue .  # embeds ui/dist

# Run against current directory
./revue

# Run against specific repo with options
./revue /path/to/repo --base main --port 9090

# Review the last N commits
./revue --base HEAD~5
```

### Frontend dev loop

```bash
# Terminal 1: backend API on :8080
./revue --base main

# Terminal 2: Vite dev server with HMR (proxies /api to :8080)
make dev   # → http://localhost:5173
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
# Go: all tests
go test ./...

# Go: specific package
go test ./internal/git/ -v
go test ./internal/api/ -v
go test -v -run TestIntegration

# Frontend: type-check
cd ui && npm run typecheck
```

## Architecture

```
revue/
├── main.go                        # Entry point: CLI flags, HTTP server, embeds ui/dist
├── Dockerfile                     # 3-stage build: node (ui) → go (binary) → alpine
│
├── internal/
│   ├── git/
│   │   ├── git.go                 # Git CLI execution helper (Run, RunLines)
│   │   ├── base.go                # Base branch auto-detection
│   │   ├── log.go                 # Log parser: git log → Commit structs
│   │   ├── summary.go             # Summary builder: commits + file stats
│   │   ├── patch.go               # Raw `git diff` patch text + file content helpers
│   │   └── commit.go              # Single-commit detail (message + per-file stats)
│   ├── api/
│   │   └── handler.go             # HTTP handlers: /api/summary, /api/commit, /api/patch, /api/file-raw
│   └── models/
│       └── models.go              # Shared types: Commit, CommitDetail, FileStat, Summary, FileContent
│
└── ui/                            # React + TypeScript frontend (Vite)
    ├── index.html
    ├── vite.config.ts             # /api proxy for dev; builds to ui/dist
    ├── dist/                      # Build output, embedded by Go (gitignored; .gitkeep tracked)
    └── src/
        ├── main.tsx               # React entry
        ├── App.tsx                # State orchestration: theme, view mode, patches, search
        ├── api.ts                 # Backend client + types (mirrors internal/models)
        ├── comments.ts            # localStorage comment store + Markdown export
        ├── reviewed.ts            # localStorage reviewed set (flat + per-commit)
        ├── fileOrder.ts           # Order files like the tree (path-store natural sort)
        ├── search.ts              # Patch scanner → in-diff matches (file/side/line)
        ├── theme.ts               # resolveTheme → app chrome vars + themeToTreeStyles
        ├── styles.css             # App chrome (toolbar, sidebar, comment thread, commit header)
        └── components/
            ├── Toolbar.tsx        # Branch info, view mode, search, reviewed progress, theme, export
            ├── FileTreePane.tsx   # @pierre/trees file tree with git-status badges (theme-styled)
            ├── FileDiffCard.tsx   # @pierre/diffs PatchDiff + comments, reviewed toggle, search highlight
            ├── CommentThread.tsx  # Inline comment thread (markdown, edit/delete/resolve)
            └── CommitHeader.tsx   # Sticky commit message + Prev/Next nav (commit-by-commit mode)
```

### Key patterns

- **Backend** (`main.go`, `internal/`): stateless Go HTTP server. Shells out to
  `git`, returns JSON (summary) and raw patch text. Serves the embedded SPA with
  an index.html fallback. **Zero third-party Go dependencies.**
- **Frontend** (`ui/`): React 19 + TypeScript. `@pierre/diffs` does its own diff
  parsing and Shiki highlighting client-side, so the backend just hands it the
  raw `git diff` output via `/api/patch`.
- **Diffs**: `<PatchDiff patch={...} options={{diffStyle, theme, lineDiffType}}>`.
  Comments are passed as `lineAnnotations` and rendered via `renderAnnotation`.
  The gutter "+" affordance (`enableGutterUtility` + `onGutterUtilityClick`) starts
  a new comment on a line/side.
- **File tree**: `useFileTree({ paths, gitStatus, search })` + `<FileTree>`.
  Selecting a file scrolls its diff card into view (`data-file` attribute).
- **Commit-by-commit**: the toolbar toggles `viewMode` between `full` and
  `commits`. In `commits` mode, `/api/commit?sha=` supplies the commit message
  and that commit's file list; the tree and diffs narrow to those files and
  patches are fetched with `commits=<sha>`. `CommitHeader` is sticky with
  Prev/Next nav. Commits are ordered oldest-first for navigation.
  Two synthetic pseudo-commits — `Staged` (`:staged:`, `git diff --cached`) and
  `Working tree` (`:worktree:`, `git diff` + untracked) — are appended as the
  final steps when uncommitted changes exist; the full view's range likewise
  extends from the merge-base to the working tree, and untracked files carry a
  `"?"` status.
- **File order**: the diff list and the tree share the same order via
  `fileOrder.ts`, which replicates the tree's path-store natural sort
  (directories first, plain `<` on lowercased segments with numeric tokens — not
  `localeCompare`), so a file deep in a folder appears before the next sibling.
- **Reviewed tracking**: in full mode a flat `Set<path>`
  (`revue:reviewed:<repo>:<branch>`); in commit mode the reviewed set is tied to
  the commit SHA (`revue:reviewed-commits:…`, `{ [sha]: path[] }`). The toolbar
  shows progress for the active scope.
- **Collapse**: each file header has a chevron (`renderHeaderPrefix`) to
  collapse/expand independently of *Viewed*. Effective collapse is a per-file
  override that otherwise follows the reviewed state; toggling *Viewed* resets
  the override so viewing collapses and un-viewing expands.
- **In-diff search**: `search.ts` scans the cached patch text of active files
  for matches (file/side/line); navigation scrolls to the file and highlights
  the line via the diff's `selectedLines`.
- **State**: all user state (comments, reviewed, theme, layout, view mode) lives
  in localStorage. Comments are keyed by `revue:comments:<repoPath>:<branch>`.
- **Themes**: pierre-light / pierre-dark. `theme.ts` calls `resolveTheme()` to
  get the Shiki theme object, then derives app-chrome CSS variables (set on
  `<html>`) and `themeToTreeStyles()` for the file tree — so chrome, tree, and
  diffs always match.

## Conventions

- Frontend: React function components + hooks, TypeScript strict mode.
- Backend stays stateless and dependency-free — all user state in localStorage.
- Git operations shell out to the `git` CLI and parse output in Go.
- Diff rendering and syntax highlighting are owned by `@pierre/diffs` on the
  client; do **not** reintroduce server-side highlighting/parsing.
- `ui/dist` is a build artifact (gitignored). `go build` requires it to exist;
  run `make ui` first. A tracked `ui/dist/.gitkeep` keeps the `go:embed` happy.
- Use `stg` (Stacked Git) for patch management instead of git commits.
- No Co-Authored-By lines in commits/patches; include `Signed-off-by`.
- API paths are validated against traversal attacks (no `..`, no absolute paths,
  SHA format check on commit params).
```
