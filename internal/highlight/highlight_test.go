package highlight

import "testing"

func TestTokenize_Go(t *testing.T) {
	tokens := Tokenize("main.go", "func main() {")
	if len(tokens) == 0 {
		t.Fatal("expected tokens")
	}
	// "func" should be a keyword
	if tokens[0].Type != "syn-kw" || tokens[0].Value != "func" {
		t.Errorf("expected keyword 'func', got type=%q value=%q", tokens[0].Type, tokens[0].Value)
	}
}

func TestTokenize_Unknown(t *testing.T) {
	tokens := Tokenize("unknown.xyz", "hello world")
	if len(tokens) == 0 {
		t.Fatal("expected at least one token")
	}
}

func TestWordDiff(t *testing.T) {
	old, new := WordDiff("hello world", "hello brave world")
	// "hello" and "world" should be common; "brave" should be marked as added
	hasAdd := false
	for _, tok := range new {
		if tok.Type == "word-add" && tok.Value == "brave" {
			hasAdd = true
		}
	}
	if !hasAdd {
		t.Errorf("expected 'brave' to be marked as word-add, got: %+v", new)
	}

	// "hello" should be unchanged in old
	if old[0].Type != "" || old[0].Value != "hello" {
		t.Errorf("expected unchanged 'hello' in old, got: %+v", old[0])
	}
}
