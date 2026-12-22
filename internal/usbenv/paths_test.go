package usbenv

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEnsureLayoutStaysUnderRoot(t *testing.T) {
	root := t.TempDir()
	layout, err := EnsureLayout(root)
	if err != nil {
		t.Fatal(err)
	}
	if layout.Root != root {
		t.Fatalf("root = %q, want %q", layout.Root, root)
	}
	for _, path := range []string{layout.DataDir, layout.Database, layout.VaultDir, layout.WebDir, layout.TempDir, layout.ReposDir, layout.Snapshots} {
		rel, err := filepath.Rel(root, path)
		if err != nil {
			t.Fatal(err)
		}
		if rel == ".." || len(rel) >= 3 && rel[:3] == ".."+string(os.PathSeparator) {
			t.Fatalf("path escaped root: %s", path)
		}
	}
	if info, err := os.Stat(layout.DataDir); err != nil || !info.IsDir() {
		t.Fatalf("portable data directory missing: %v", err)
	}
}

func TestResolveRootExplicit(t *testing.T) {
	root := t.TempDir()
	got, err := ResolveRoot(root)
	if err != nil {
		t.Fatal(err)
	}
	if got != root {
		t.Fatalf("ResolveRoot() = %q, want %q", got, root)
	}
}
