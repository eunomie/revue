package git

import (
	"context"
	"testing"
)

func TestRun_GitVersion(t *testing.T) {
	out, err := Run(context.Background(), ".", "version")
	if err != nil {
		t.Fatalf("expected no error, got: %v", err)
	}
	if len(out) == 0 {
		t.Fatal("expected output from git version")
	}
}

func TestRun_InvalidRepo(t *testing.T) {
	_, err := Run(context.Background(), "/nonexistent-path-xyz", "status")
	if err == nil {
		t.Fatal("expected error for invalid repo path")
	}
}
