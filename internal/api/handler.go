package api

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/eunomie/revue/internal/git"
)

var shaRe = regexp.MustCompile(`^[0-9a-fA-F]{4,40}$`)

func isValidFilePath(p string) bool {
	return !filepath.IsAbs(p) && !strings.Contains(p, "..")
}

type Handler struct {
	repoDir string
	base    string
}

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

// parseCommits extracts and validates the optional comma-separated commits param.
func parseCommits(r *http.Request) ([]string, bool) {
	raw := r.URL.Query().Get("commits")
	if raw == "" {
		return nil, true
	}
	shas := strings.Split(raw, ",")
	for _, sha := range shas {
		if !shaRe.MatchString(sha) && !git.IsPseudo(sha) {
			return nil, false
		}
	}
	return shas, true
}

// HandleSummary returns commits, file stats, and refs for the initial load.
func (h *Handler) HandleSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := git.BuildSummary(r.Context(), h.repoDir, h.base)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, summary)
}

// HandleCommit returns the full message and per-file stats for a single commit.
// Query param: sha (required).
func (h *Handler) HandleCommit(w http.ResponseWriter, r *http.Request) {
	sha := r.URL.Query().Get("sha")
	if !shaRe.MatchString(sha) && !git.IsPseudo(sha) {
		writeError(w, "valid sha parameter is required", http.StatusBadRequest)
		return
	}
	detail, err := git.GetCommitDetail(r.Context(), h.repoDir, sha)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, detail)
}

// HandlePatch returns the raw unified diff (git patch) for a file as text/plain.
// The frontend's @pierre/diffs PatchDiff component parses and highlights it.
// Query params: file (required), commits (optional, comma-separated SHAs).
func (h *Handler) HandlePatch(w http.ResponseWriter, r *http.Request) {
	filePath := r.URL.Query().Get("file")
	if filePath == "" {
		writeError(w, "file parameter is required", http.StatusBadRequest)
		return
	}
	if !isValidFilePath(filePath) {
		writeError(w, "invalid file path", http.StatusBadRequest)
		return
	}
	commits, ok := parseCommits(r)
	if !ok {
		writeError(w, "invalid commit SHA", http.StatusBadRequest)
		return
	}
	patch, err := git.RawPatch(r.Context(), h.repoDir, h.base, filePath, commits)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(patch))
}

// HandleFileRaw returns raw file bytes (for images and other binary content).
// Query params: path (required), ref (required).
func (h *Handler) HandleFileRaw(w http.ResponseWriter, r *http.Request) {
	filePath := r.URL.Query().Get("path")
	ref := r.URL.Query().Get("ref")
	if filePath == "" || ref == "" {
		writeError(w, "path and ref parameters are required", http.StatusBadRequest)
		return
	}
	if !isValidFilePath(filePath) {
		writeError(w, "invalid file path", http.StatusBadRequest)
		return
	}

	content, err := git.GetFileContentRaw(r.Context(), h.repoDir, filePath, ref)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", http.DetectContentType(content))
	w.Write(content)
}
