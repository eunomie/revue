# Revue

**Review your code locally, before you open a PR.**

Revue is a lightweight web application that gives you a GitHub-like diff review interface for your local git branches. Run it against any repository or worktree, browse changes, leave comments, and export them as markdown — all before pushing.

![Unified diff view with Darcula theme](screenshots/unified-dark.png)

## Why?

You're about to open a pull request. You want to read through every change one more time, catch that stale TODO, spot the debug print you forgot to remove. But `git diff` in the terminal is hard to navigate, and pushing just to use GitHub's UI feels wrong.

Revue gives you that review UI locally. Mark files as reviewed, leave comments for yourself, filter by commit — then export your notes as markdown or just fix things before anyone else sees them.

## Features

- **Unified and side-by-side diff views** — toggle between them from the toolbar
- **File tree with checkboxes** — filter which files to review, with tri-state directory checkboxes
- **Commit filtering** — select specific commits to narrow the diff
- **Review tracking** — mark files as reviewed; state persists across sessions via localStorage
- **Inline comments** — click any diff line to add a comment; resolve, edit, or delete them
- **Markdown export** — export all active comments with their code context
- **Solarized Light + Darcula themes** — follows your system preference, with manual toggle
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
go install github.com/eunomie/revue@latest
```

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

```bash
# Mount your repo and review a worktree
docker run --rm -p 8080:8080 \
  -v ./my-repo:/src/my-repo \
  revue my-repo --base main

# Mount multiple paths (e.g. for worktrees that reference the main clone)
docker run --rm -p 8080:8080 \
  -v ./dagger:/src/dagger \
  -v ./dagger-worktrees/my-feature:/src/dagger-worktrees/my-feature \
  revue dagger-worktrees/my-feature
```

## How it works

Revue is a single Go binary that serves a WebAssembly frontend built with [go-app](https://github.com/maxence-charriere/go-app).

- **Backend** — Shells out to `git` to compute diffs, list commits, and read files. Exposes a JSON API. Completely stateless.
- **Frontend** — Go compiled to WASM, running in your browser. Handles rendering, interactions, and persists review state (comments, reviewed files) in localStorage.

```
Browser (WASM)                    Go Backend
┌────────────────────────┐         ┌──────────────────────┐
│ File tree + filters    │  fetch  │ GET /api/summary     │
│ Diff renderers         │ ◄─────► │ GET /api/diff?file=  │
│ Comments (localStorage)│         │ GET /api/file?path=  │
│ Theme management       │         │                      │
└────────────────────────┘         │   git diff / log     │
                                   └──────────────────────┘
```

## Development

```bash
# Build
go build -o revue .
GOARCH=wasm GOOS=js go build -o web/app.wasm .

# Run
./revue --base HEAD~5

# Test
go test ./...
```

## License

MIT
