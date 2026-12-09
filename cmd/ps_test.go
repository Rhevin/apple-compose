package cmd

import (
	"path/filepath"
	"testing"
)

func TestResolveProjectName_Fallbacks(t *testing.T) {
	t.Cleanup(func() { composeFiles, projectName = nil, "" })

	composeFiles = []string{"/missing.yml"} // folder "/" normalizes to ""
	if name, err := resolveProjectName(); err == nil {
		t.Fatalf("expected error for empty name, got %q", name)
	}

	t.Setenv("COMPOSE_PROJECT_NAME", "fromenv")
	if name, err := resolveProjectName(); err != nil || name != "fromenv" {
		t.Fatalf("got %q, %v; want fromenv", name, err)
	}

	t.Setenv("COMPOSE_PROJECT_NAME", "")
	composeFiles = []string{filepath.Join(t.TempDir(), "My App", "missing.yml")}
	if name, err := resolveProjectName(); err != nil || name != "myapp" {
		t.Fatalf("got %q, %v; want myapp", name, err)
	}
}
