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

// HandleSummary returns commits, file tree, refs.
func (h *Handler) HandleSummary(w http.ResponseWriter, r *http.Request) {
	summary, err := git.BuildSummary(r.Context(), h.repoDir, h.base)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, summary)
}

// HandleDiff returns parsed diff for a file. Query params: file (required), commits (optional, comma-separated SHAs).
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
	for _, sha := range commitSHAs {
		if !shaRe.MatchString(sha) {
			writeError(w, "invalid commit SHA", http.StatusBadRequest)
			return
		}
	}
	if !isValidFilePath(filePath) {
		writeError(w, "invalid file path", http.StatusBadRequest)
		return
	}
	diff, err := git.GetFileDiff(r.Context(), h.repoDir, h.base, filePath, commitSHAs)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, diff)
}

// HandleFile returns full file content. Query params: path (required), ref (required).
func (h *Handler) HandleFile(w http.ResponseWriter, r *http.Request) {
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
	content, err := git.GetFileContent(r.Context(), h.repoDir, filePath, ref)
	if err != nil {
		writeError(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, content)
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

	contentType := http.DetectContentType(content)
	w.Header().Set("Content-Type", contentType)
	w.Write(content)
}
