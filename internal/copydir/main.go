// Command copydir replaces one directory with a copy of another:
// copydir SRC DST removes DST and copies every file under SRC into it.
// go generate ./skills uses it to keep plugins/immygo/skills/immygo, the
// skill submitted to Claude's plugin directory, the same as skills/immygo.
package main

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: copydir SRC DST")
		os.Exit(2)
	}
	if err := copyDir(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, "copydir:", err)
		os.Exit(1)
	}
}

func copyDir(src, dst string) error {
	if _, err := os.Stat(src); err != nil {
		return err
	}
	if err := os.RemoveAll(dst); err != nil {
		return err
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, b, 0o644)
	})
}
