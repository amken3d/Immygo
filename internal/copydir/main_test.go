package main

import (
	"os"
	"path/filepath"
	"testing"
)

// copyDir makes DST hold exactly SRC's files: a file only in the old DST
// is gone, nested files are copied, and a missing SRC leaves DST alone.
func TestCopyDir(t *testing.T) {
	root := t.TempDir()
	src, dst := filepath.Join(root, "src"), filepath.Join(root, "dst")
	write := func(path, s string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(src, "a.md"), "a")
	write(filepath.Join(src, "ref", "b.md"), "b")
	write(filepath.Join(dst, "stale.md"), "old")

	if err := copyDir(src, dst); err != nil {
		t.Fatal(err)
	}
	for path, want := range map[string]string{"a.md": "a", "ref/b.md": "b"} {
		got, err := os.ReadFile(filepath.Join(dst, path))
		if err != nil || string(got) != want {
			t.Errorf("%s = %q, %v; want %q", path, got, err, want)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "stale.md")); !os.IsNotExist(err) {
		t.Errorf("stale.md survived: %v", err)
	}

	if err := copyDir(filepath.Join(root, "missing"), dst); err == nil {
		t.Error("copying a missing directory succeeded")
	}
	if _, err := os.Stat(filepath.Join(dst, "a.md")); err != nil {
		t.Errorf("a missing source removed the destination: %v", err)
	}
}
