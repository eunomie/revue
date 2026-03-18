# Revue — Design Specification

A local code review web application for reviewing changes before opening a Pull Request.

## Overview

Revue runs against a git directory (clone or worktree) and presents a diff view of changes between the current branch tip and a base branch. It provides a GitHub-like review interface locally, allowing the user to browse diffs, leave comments, mark files as reviewed, and export comments as markdown.

## Stack

- **Backend:** Go, using `go-app` framework for serving the WASM frontend
- **Frontend:** Go compiled to WASM via `go-app`, running in the browser
- **Git interaction:** Shell out to `git` CLI, parse output in Go
- **Storage:** Browser localStorage (backend is stateless)

## CLI

```
revue [path] [flags]
```

Run against a git directory. If `path` is omitted, uses the current working directory. The path can point to a clone or a worktree.

**Flags:**

| Flag | Default | Description |
|---|---|---|
| `--base <branch>` | Auto-detected | Base branch for the diff. Auto-detection walks `main`, `master`, `develop`. |
| `--port <port>` | `8080` | Port for the web server |

**Base branch auto-detection:** Checks for `main`, then `master`, then `develop` as remote default branches. Falls back to error if none found. `--base` flag overrides.

## Architecture

### Hybrid Loading Strategy

1. **Eager load on startup:** Commit list, file tree with per-file stats (additions/deletions/status)
2. **Lazy load on demand:** Individual file diffs (when a file is expanded) and full file contents (when requested)

### Backend

Go HTTP server serving the WASM app and a JSON API.

**Endpoints:**

| Endpoint | Response | Trigger |
|---|---|---|
| `GET /api/summary` | Commit list, file tree with stats (additions/deletions/status per file), base ref, head ref | Initial page load |
| `GET /api/diff?file=<path>&commits=<sha1,sha2,...>` | Parsed diff hunks for a file, optionally filtered to specific commits (comma-separated SHAs) | File expanded in UI |
| `GET /api/file?path=<path>&ref=<ref>` | Full file content at a given ref (base or head) | "Full file" / "Base" / "Head" view requested |

The backend shells out to `git diff`, `git log`, and `git show`, then parses the output into Go structs that are serialized as JSON.

### Frontend

Go-app WASM application. Handles all UI rendering, user interactions, and state management. Communicates with the backend via `fetch` calls to the JSON API.

## UI Layout

### Three-Panel with Collapsible Sidebar

```
┌──────────────────────────────────────────────────┐
│  Toolbar: branch info │ diff mode │ theme │ export│
├────────────┬─────────────────────────────────────┤
│  Sidebar   │                                     │
│            │  Main Diff Area                     │
│  File Tree │                                     │
│  (filter)  │  [File header: name, stats, actions]│
│  (checks)  │  [Diff hunks with line numbers]     │
│            │  [Inline comments]                  │
│ ────────── │  [Resolved comment icons]           │
│  Commits   │                                     │
│  (checks)  │  [Next file...]                     │
│            │                                     │
└────────────┴─────────────────────────────────────┘
```

**Collapsible sidebar:** The sidebar can be collapsed to a thin icon strip (file tree icon, commits icon, settings icon). This maximizes horizontal space for side-by-side diff mode. Toggle via a button or keyboard shortcut.

### Toolbar

- Branch info: current branch → base branch
- Diff mode toggle: Unified / Side-by-side
- Theme toggle: light/dark
- Export button: generates markdown

## File Tree

Located in the sidebar. Displays changed files in a directory tree structure.

**Per-file display:**
- Status badge: `M` (modified), `A` (added), `D` (deleted), `R` (renamed)
- Filename
- Addition/deletion stats (`+N -N`)
- Reviewed checkmark (if marked reviewed)
- Comment count badge (if file has comments)

**Checkboxes:**
- Each file has a checkbox controlling its visibility in the diff area
- Each directory has a tri-state checkbox:
  - Checked: all children visible
  - Unchecked: all children hidden
  - Indeterminate: some children visible, some hidden
- Clicking a directory checkbox toggles all its children recursively

**Filter bar:** Text input at the top of the file tree. Filters by file path substring match.

**Click behavior:** Clicking a file name (not the checkbox) scrolls to that file's diff in the main area.

## Commit List

Located in the sidebar, below the file tree.

- All commits between base and HEAD, newest first
- Each entry: short SHA, first line of commit message, author
- Each commit has a checkbox for selection
- "Select all" / "Deselect all" toggle
- **No commits selected:** show full combined diff (all commits)
- **One or more selected:** show combined diff of only those commits
- Selecting commits updates the file tree to show only files changed in those commits

## Diff Views

Three modes, toggled from the toolbar:

### Unified Diff (default)

Classic interleaved diff. Removals and additions shown sequentially. Dual line numbers (base line number, head line number) in the gutter.

### Side-by-Side Diff

Base version on the left, head version on the right. Lines aligned. Empty placeholder lines where one side has additions/deletions the other doesn't.

### Full File with Diff Highlights

The complete file content is displayed (head version). Changed lines are highlighted with diff colors (green for additions, red for inline deletions). Unchanged blocks between hunks are collapsed with an "expand N lines" control.

## File Actions

Each file header in the diff area provides:

- **Collapse/Expand:** Toggle the file's diff visibility
- **Mark as Reviewed:** Toggles reviewed state. Reviewed files auto-collapse. Shows a checkmark in the file tree.
- **Full file:** Show the full file with diff highlights
- **Base:** Show the full file at the base ref
- **Head:** Show the full file at the head ref

## Comment System

### Data Model

```go
type Comment struct {
    ID          string // UUID
    FilePath    string // e.g. "src/auth.go"
    CommitSHA   string // SHA of the commit that introduced the change
    StartLine   int    // first line of the selection in the diff
    EndLine     int    // last line (same as StartLine for single-line)
    LineSnippet string // content of the line(s) for matching
    Body        string // comment text
    Resolved    bool   // resolved comments collapse to an icon
    CreatedAt   int64  // unix timestamp
    UpdatedAt   int64  // unix timestamp
}
```

### Workflow

1. User selects one or more diff lines → "Add comment" button appears
2. Inline text area opens below the selection
3. User writes and saves → stored in localStorage
4. Comment appears inline in the diff, anchored to those lines
5. Can be edited, deleted, or marked as resolved

### Comment Matching on Reload

Comments are matched by `CommitSHA + FilePath + StartLine + LineSnippet`.

- If the commit is still in the range and the line content matches → comment displays inline
- If the line content has changed (new commit modified it) → comment moves to "Outdated comments" section

### Resolved Comments

- **Active (inline):** Displayed as a small icon (speech bubble with checkmark) in the line gutter. Click or hover to expand and see the full comment.
- **Outdated section:** Same icon treatment. Expandable on click.
- Resolved status is independent of outdated status — a comment can be both resolved and outdated.

### Outdated Comments Section

A collapsible section (e.g., at the top of the diff area or per-file) showing comments that no longer match the current code. Each shows the original file path, line, and diff context it was written on.

## Markdown Export

Single markdown file with active, unresolved comments grouped by file.

```markdown
# Code Review — feature/auth → main

## src/auth.go

### Lines 14-17 (commit abc1234)

```go
+    token := r.Header.Get("Authorization")
+    if token == "" {
+      return ErrUnauthorized
+    }
```

> Should we also check if the token format is valid here?

## src/routes.go

### Line 8 (commit def5678)

```go
+    router.Use(auth.Middleware())
```

> Consider adding rate limiting before auth middleware.
```

Resolved comments are excluded from the export.

## Themes

Two themes using CSS custom properties (`--bg-editor`, `--bg-sidebar`, `--text-code`, `--color-add`, `--color-del`, etc.) switched by a `data-theme` attribute on the root element.

### Solarized Light

| Role | Color |
|---|---|
| Editor background | `#fdf6e3` |
| Sidebar background | `#eee8d5` |
| Panel/header background | `#e8e1cb` |
| Primary text | `#657b83` |
| Secondary text | `#93a1a1` |
| Emphasis text | `#586e75` |
| Additions | `#859900` |
| Deletions | `#dc322f` |
| Links/refs | `#268bd2` |
| Addition background | `rgba(133,153,0,0.08)` |
| Deletion background | `rgba(220,50,47,0.08)` |

### Darcula (Dark)

| Role | Color |
|---|---|
| Editor background | `#2b2b2b` |
| Sidebar background | `#313335` |
| Panel/header background | `#3c3f41` |
| Primary text | `#a9b7c6` |
| Secondary text | `#666666` |
| Emphasis text | `#a9b7c6` |
| Additions | `#6a8759` |
| Deletions | `#cc7832` |
| Links/refs | `#6897bb` |
| Addition background | `rgba(42,82,42,0.3)` |
| Deletion background | `rgba(120,40,40,0.3)` |

### Theme Selection Logic

1. **First load:** Check `prefers-color-scheme` media query. Light → Solarized Light, dark → Darcula.
2. **Manual override:** User toggles via toolbar button. Preference saved to localStorage.
3. **Subsequent loads:** Use localStorage preference if set, otherwise follow system.
4. **Live updates:** Listen for `prefers-color-scheme` changes via `matchMedia`. Apply automatically unless user has manually overridden.

## Local Storage Schema

All state stored in browser localStorage. Backend remains stateless.

| Key | Type | Description |
|---|---|---|
| `revue:<repo>:<branch>:reviewed` | `map[string]bool` | File path → reviewed state |
| `revue:<repo>:<branch>:collapsed` | `map[string]bool` | File path → collapsed state |
| `revue:<repo>:<branch>:comments` | `[]Comment` | Array of comment objects |
| `revue:theme` | `string` | `"light"` or `"dark"` (absent = follow system) |

`<repo>` is the absolute path of the git repository. `<branch>` is the current branch name. This ensures state is scoped per-repository per-branch.

## Future Work (v2)

### Difftastic Integration

Support [difftastic](https://github.com/Wilfred/difftastic) as an alternative diff engine for semantic, language-aware diffs. Activated via a `--difftastic` flag (requires `difft` binary on PATH).

**Design consideration:** The diff parsing layer should be implemented behind an interface so that swapping the diff engine (git diff vs difftastic) does not affect the rest of the application. Difftastic output is structurally different (side-by-side with syntax-aware highlighting), so this will require both a new parser and adapted rendering in the frontend.
