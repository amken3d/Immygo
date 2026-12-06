// Command apiindex writes the markdown API index of a Go package:
//
//	apiindex -import github.com/amken3d/immygo/ui -o api.md ../ui
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/amken3d/immygo/internal/apiindex"
)

func main() {
	out := flag.String("o", "", "output file (default: stdout)")
	importPath := flag.String("import", "", "the package's import path")
	flag.Parse()
	if flag.NArg() != 1 || *importPath == "" {
		fmt.Fprintln(os.Stderr, "usage: apiindex -import <import path> [-o file] <package dir>")
		os.Exit(2)
	}
	b, err := apiindex.Render(flag.Arg(0), *importPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if *out == "" {
		os.Stdout.Write(b)
		return
	}
	if err := os.WriteFile(*out, b, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
