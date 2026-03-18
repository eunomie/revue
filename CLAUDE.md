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
- Use `stg` (Stacked Git) for patch management instead of git commits
