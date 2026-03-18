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
