# Revue

**Review your code locally, before you open a PR.**

Revue is a lightweight web application that gives you a GitHub-like diff review interface for your local git branches. Run it against any repository or worktree, browse changes, leave comments, and export them as markdown — all before pushing.

![Unified diff view with Darcula theme](screenshots/unified-dark.png)

## Why?

You're about to open a pull request. You want to read through every change one more time, catch that stale TODO, spot the debug print you forgot to remove. But `git diff` in the terminal is hard to navigate, and pushing just to use GitHub's UI feels wrong.

Revue gives you that review UI locally. Mark files as reviewed, leave comments for yourself, filter by commit — then export your notes as markdown or just fix things before anyone else sees them.

## Features

- **Unified and side-by-side diff views** — toggle between them from the toolbar or with `u`/`s` keys
- **Syntax highlighting** — language-aware colorization powered by [Chroma](https://github.com/alecthomas/chroma)
- **Word-level diff highlighting** — see exactly which characters changed within a line
- **File tree with checkboxes** — filter which files to review, with tri-state directory checkboxes and file type icons
- **Commit filtering** — select specific commits to narrow the diff
- **Review tracking** — mark files as reviewed with a progress bar; state persists across sessions
- **Inline comments** — click any diff line to add a comment with markdown support; resolve, edit, or delete them
- **Markdown export** — export all active comments with their code context
- **Search** — search across all diffs with highlighted matches (`/` to open)
- **Keyboard shortcuts** — `e`/`E` expand/collapse all, `u`/`s` switch views, `?` for help
- **Solarized Light + Darcula themes** — follows your system preference, with manual toggle
- **Adjustable code font size** — S/M/L toggle in the toolbar
- **Sticky file headers** — current file header stays pinned while scrolling
- **Binary file support** — images displayed side-by-side, other binary files detected gracefully
- **Docker support** — run in a container with mounted repos
- **Stateless backend** — all review state lives in your browser

<details>
<summary>More screenshots</summary>

### Solarized Light theme
![Unified diff view with Solarized Light theme](screenshots/unified-light.png)

### Side-by-side view
![Side-by-side diff view](screenshots/sidebyside-dark.png)

### Inline comments
![Adding a comment on a diff line](screenshots/comment-form.png)

</details>

## Install

### From source

```bash
git clone https://github.com/eunomie/revue.git
cd revue
make install
```

This builds the WASM frontend and installs the `revue` binary to your `$GOPATH/bin`.

### Docker

```bash
docker build -t revue .
```

## Usage

### Local

```bash
# Review current branch against auto-detected base (main/master/develop)
revue

# Specify the base branch
revue --base main

# Review a specific directory
revue /path/to/repo --base main

# Review the last 5 commits
revue --base HEAD~5

# Custom port
revue --port 9090
```

Then open [http://localhost:8080](http://localhost:8080).

### Docker

The working directory inside the container is `/src`.

When using worktrees, the `.git` file inside a worktree contains an absolute path to the main repository's `.git` directory. You must mount the main repo at the **same absolute path** so git can resolve it.

```bash
# Simple: review a repository
docker run --rm -p 8080:8080 \
  -v /path/to/my-repo:/src \
  revue --base main

# Worktree: mount the main repo at its real path + the worktree as /src
docker run --rm -p 8080:8080 \
  -v /path/to/my-repo:/path/to/my-repo \
  -v /path/to/worktrees/my-feature:/src \
  revue --base main
```

### Keyboard shortcuts

| Key | Action |
|-----|--------|
| `e` / `Shift+E` | Expand / Collapse all files |
| `u` / `s` | Unified / Side-by-side mode |
| `/` | Search within diffs |
| `?` | Show help overlay |
| `Esc` | Close overlays |

## How it works

Revue is a single Go binary that serves a WebAssembly frontend built with [go-app](https://github.com/maxence-charriere/go-app).

- **Backend** — Shells out to `git` to compute diffs, list commits, and read files. Uses [Chroma](https://github.com/alecthomas/chroma) for syntax highlighting and an LCS algorithm for word-level diffs. Exposes a JSON API. Completely stateless.
- **Frontend** — Go compiled to WASM, running in your browser. Handles rendering, interactions, and persists review state (comments, reviewed files) in localStorage. Comments support markdown via [goldmark](https://github.com/yuin/goldmark).

```
Browser (WASM)                    Go Backend
┌────────────────────────┐         ┌──────────────────────┐
│ File tree + filters    │  fetch  │ GET /api/summary     │
│ Diff renderers         │ ◄─────► │ GET /api/diff?file=  │
│ Syntax highlighting    │         │ GET /api/file?path=  │
│ Comments (localStorage)│         │                      │
│ Theme management       │         │   git + chroma       │
└────────────────────────┘         └──────────────────────┘
```

## Development

```bash
# Build (WASM + server)
make build

# Run
./revue --base HEAD~5

# Test
go test ./...
```

## License

MIT
