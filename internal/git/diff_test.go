package git

import (
	"testing"
)

func TestParseDiff(t *testing.T) {
	// Note: blank context lines in git diff are represented as a single space " "
	raw := "diff --git a/file.go b/file.go\n" +
		"index abc1234..def5678 100644\n" +
		"--- a/file.go\n" +
		"+++ b/file.go\n" +
		"@@ -1,3 +1,5 @@\n" +
		" package main\n" +
		" \n" +
		"-func old() {}\n" +
		"+func new() {\n" +
		"+    return\n" +
		"+}\n"
	files := ParseDiff(raw)
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	f := files[0]
	if f.Path != "file.go" {
		t.Errorf("expected path file.go, got %s", f.Path)
	}
	if len(f.Hunks) != 1 {
		t.Fatalf("expected 1 hunk, got %d", len(f.Hunks))
	}
	h := f.Hunks[0]

	// Count line types
	adds, dels, ctx := 0, 0, 0
	for _, l := range h.Lines {
		switch l.Type {
		case "add":
			adds++
		case "del":
			dels++
		case "context":
			ctx++
		}
	}
	if adds != 3 {
		t.Errorf("expected 3 additions, got %d", adds)
	}
	if dels != 1 {
		t.Errorf("expected 1 deletion, got %d", dels)
	}
	if ctx != 2 {
		t.Errorf("expected 2 context lines, got %d", ctx)
	}
}

func TestParseDiff_NewFile(t *testing.T) {
	raw := `diff --git a/new.go b/new.go
new file mode 100644
index 0000000..abc1234
--- /dev/null
+++ b/new.go
@@ -0,0 +1,3 @@
+package main
+
+func New() {}
`
	files := ParseDiff(raw)
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Status != "A" {
		t.Errorf("expected status A, got %s", files[0].Status)
	}
}

func TestParseDiff_DeletedFile(t *testing.T) {
	raw := `diff --git a/old.go b/old.go
deleted file mode 100644
index abc1234..0000000
--- a/old.go
+++ /dev/null
@@ -1,2 +0,0 @@
-package main
-
`
	files := ParseDiff(raw)
	if len(files) != 1 {
		t.Fatalf("expected 1 file, got %d", len(files))
	}
	if files[0].Status != "D" {
		t.Errorf("expected status D, got %s", files[0].Status)
	}
}

func TestParseDiff_MultipleFiles(t *testing.T) {
	raw := `diff --git a/a.go b/a.go
index abc..def 100644
--- a/a.go
+++ b/a.go
@@ -1,1 +1,2 @@
 package main
+// a
diff --git a/b.go b/b.go
index abc..def 100644
--- a/b.go
+++ b/b.go
@@ -1,1 +1,2 @@
 package main
+// b
`
	files := ParseDiff(raw)
	if len(files) != 2 {
		t.Fatalf("expected 2 files, got %d", len(files))
	}
}
