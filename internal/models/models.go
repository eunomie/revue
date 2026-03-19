package models

// FileStat represents a changed file in the summary.
type FileStat struct {
	Path      string `json:"path"`
	Status    string `json:"status"` // "M", "A", "D", "R"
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

// Token represents a syntax-highlighted portion of a line.
type Token struct {
	Type  string `json:"type,omitempty"` // CSS class (empty = plain text)
	Value string `json:"value"`
}

// Line represents a single line in a diff hunk.
type Line struct {
	Type       string  `json:"type"`                 // "context", "add", "del"
	Content    string  `json:"content"`
	Tokens     []Token `json:"tokens,omitempty"`      // syntax-highlighted tokens
	WordTokens []Token `json:"wordTokens,omitempty"`  // word-level diff tokens
	OldNum     int     `json:"oldNum,omitempty"`      // line number in base
	NewNum     int     `json:"newNum,omitempty"`      // line number in head
}

// Hunk represents a diff hunk.
type Hunk struct {
	Header string `json:"header"` // @@ line
	Lines  []Line `json:"lines"`
}

// DiffFile represents the parsed diff for a single file.
type DiffFile struct {
	Path    string `json:"path"`
	Status  string `json:"status"`
	OldPath string `json:"oldPath,omitempty"`
	Binary  bool   `json:"binary,omitempty"`
	Hunks   []Hunk `json:"hunks"`
}

// FileContent represents the full content of a file at a ref.
type FileContent struct {
	Path    string `json:"path"`
	Ref     string `json:"ref"`
	Content string `json:"content"`
}

// Comment represents a review comment stored in localStorage.
type Comment struct {
	ID          string `json:"id"`
	FilePath    string `json:"filePath"`
	CommitSHA   string `json:"commitSHA"`
	StartLine   int    `json:"startLine"`
	EndLine     int    `json:"endLine"`
	LineSnippet string `json:"lineSnippet"`
	Body        string `json:"body"`
	Resolved    bool   `json:"resolved"`
	CreatedAt   int64  `json:"createdAt"`
	UpdatedAt   int64  `json:"updatedAt"`
}
