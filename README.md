# Revue

**Review your code locally, before you open a PR.**

Revue is a lightweight web application that gives you a beautiful, GitHub-like diff
review interface for your local git branches. Run it against any repository or
worktree, browse changes in a fast file tree, leave inline comments, and export
them as markdown — all before pushing.

The UI is powered by [`@pierre/diffs`](https://diffs.com) and
[`@pierre/trees`](https://trees.software) — the same rendering libraries behind
[diffshub.com](https://diffshub.com).

![Unified diff view](screenshots/unified-light.png)

## Why?

You're about to open a pull request. You want to read through every change one
more time, catch that stale TODO, spot the debug print you forgot to remove. But
`git diff` in the terminal is hard to navigate, and pushing just to use GitHub's
UI feels wrong.

Revue gives you that review UI locally. Browse the file tree, leave comments for
yourself, then export your notes as markdown or just fix things before anyone
else sees them.

## Features

- **Gorgeous diffs** — diff rendering and Shiki-powered syntax highlighting by
  `@pierre/diffs`, with word-level intra-line highlighting
- **Unified and side-by-side** — toggle the layout from the toolbar
- **Fast file tree** — `@pierre/trees` with git-status badges, file-type icons,
  and fuzzy search; click a file to jump to its diff
- **Commit-by-commit review** — toggle between the full diff and stepping
  through commits one at a time. Each commit shows a formatted, sticky message
  header with Prev/Next navigation, and the tree + diffs narrow to just that
  commit's changes. Staged and working-tree changes (including untracked files)
  appear as synthetic final steps, so you can review everything — committed and
  uncommitted — without leaving revue.
- **Diff stats** — total files and additions/deletions shown in the header, and
  per commit in commit-by-commit mode
- **Inline comments** — hover the gutter and click **+** to comment on any line;
  full Markdown support; edit, delete, and resolve
- **Reviewed-file tracking** — mark files as *Viewed* (persisted); reviewed
  files collapse and the toolbar shows your progress. A per-file chevron
  collapses or expands any file independently
- **In-diff search** — search across all diffs with a match count and
  next/previous navigation that jumps to and highlights matches
- **Markdown export** — export your whole review as a Markdown document
- **Themed end-to-end** — light & dark (pierre-light / pierre-dark); the file
  tree and app chrome derive their colors from the active diff theme
- **Sticky file headers** — the current file header stays pinned while scrolling
- **Self-contained binary** — the frontend is embedded; one binary, no assets to ship
- **Stateless backend** — all review state lives in your browser's localStorage
- **Docker support** — run in a container with mounted repos

<details>
<summary>More screenshots</summary>

### Commit-by-commit
![Commit-by-commit review with a sticky commit message](screenshots/commit-by-commit.png)

### Dark theme
![Unified diff view, dark theme](screenshots/unified-dark.png)

### Side-by-side view
![Side-by-side diff view](screenshots/sidebyside-dark.png)

### Inline comments
![A comment on a diff line](screenshots/comment-form.png)

</details>

## Install

### From source

Requires Go 1.26+ and Node.js 20+.

```bash
git clone https://github.com/eunomie/revue.git
cd revue
make install
```

This builds the frontend (`ui/dist`) and installs the self-contained `revue`
binary to your `$GOPATH/bin`.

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

When using worktrees, the `.git` file inside a worktree contains an absolute path
to the main repository's `.git` directory. Mount the main repo at the **same
absolute path** so git can resolve it.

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

## How it works

Revue is a single Go binary that embeds and serves a React + TypeScript SPA.

- **Backend** — a thin, stateless, **dependency-free** Go server. It shells out
  to `git` to compute summaries (commits, file stats) and raw `git diff` patches,
  and serves the embedded frontend.
- **Frontend** — React 19 + Vite. `@pierre/diffs` parses the raw patch and does
  syntax highlighting client-side; `@pierre/trees` renders the file tree.
  Comments and preferences persist in localStorage.

```
Browser (React + Pierre libs)        Go Backend
┌─────────────────────────────┐       ┌────────────────────────┐
│ @pierre/trees file tree     │ fetch │ GET /api/summary       │
│ @pierre/diffs PatchDiff     │ ◄───► │ GET /api/commit?sha=   │
│ Shiki highlighting          │       │ GET /api/patch?file=   │
│ Comments + reviewed state   │       │ GET /api/file-raw?path=│
│ (localStorage)              │       │                        │
│ Theme / search / commits    │       │   git CLI              │
└─────────────────────────────┘       └────────────────────────┘
```

## Development

```bash
# Build everything (frontend → ui/dist, then the embedding binary)
make build

# Frontend dev loop with hot reload:
./revue --base main   # terminal 1: API on :8080
make dev              # terminal 2: Vite on :5173 (proxies /api → :8080)

# Tests
go test ./...
cd ui && npm run typecheck
```

## License

MIT
