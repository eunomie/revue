package models

// FileStat represents a changed file in the summary.
type FileStat struct {
	Path      string `json:"path"`
	Status    string `json:"status"` // "M", "A", "D", "R", "?" (untracked)
	Additions int    `json:"additions"`
	Deletions int    `json:"deletions"`
	OldPath   string `json:"oldPath,omitempty"` // for renames
}

// Commit represents a single git commit.
type Commit struct {
	SHA     string `json:"sha"`
	Short   string `json:"short"`
	Subject string `json:"subject"`
	Author  string `json:"author"`
}

// CommitDetail is the full information for a single commit, used by the
// commit-by-commit review mode.
type CommitDetail struct {
	SHA     string     `json:"sha"`
	Short   string     `json:"short"`
	Subject string     `json:"subject"`
	Body    string     `json:"body"`
	Author  string     `json:"author"`
	Date    string     `json:"date"` // ISO 8601
	Files   []FileStat `json:"files"`
}

// Summary is the eager-loaded initial data.
type Summary struct {
	RepoPath string     `json:"repoPath"`
	Branch   string     `json:"branch"`
	Base     string     `json:"base"`
	HeadSHA  string     `json:"headSHA"`
	BaseSHA  string     `json:"baseSHA"`
	Commits  []Commit   `json:"commits"`
	Files    []FileStat `json:"files"`
}

// FileContent represents the full content of a file at a ref.
type FileContent struct {
	Path    string `json:"path"`
	Ref     string `json:"ref"`
	Content string `json:"content"`
}
