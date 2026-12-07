package widget

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"image"
	"path/filepath"
	"strings"
	"testing"
)

var image800x600 = image.Pt(800, 600)

// wallClockReads lists, as file:line messages, every call in the non-test
// Go files of dir that reads the wall clock: time.Now, time.Since, or a
// style animator method that has a frame-time variant, called on a field
// whose name contains "anim" (SetTarget, TransitionTo, Value, Active,
// Current). Files named in allow are skipped.
func wallClockReads(t *testing.T, dir string, allow map[string]bool) []string {
	t.Helper()
	files, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	var hits []string
	untimed := map[string]bool{"SetTarget": true, "TransitionTo": true, "Value": true, "Active": true, "Current": true}
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") || allow[filepath.Base(f)] {
			continue
		}
		file, err := parser.ParseFile(fset, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pos := fset.Position(call.Pos())
			if pkg, ok := sel.X.(*ast.Ident); ok && pkg.Name == "time" && (sel.Sel.Name == "Now" || sel.Sel.Name == "Since") {
				hits = append(hits, fmt.Sprintf("%s:%d: time.%s", filepath.Base(pos.Filename), pos.Line, sel.Sel.Name))
			}
			if untimed[sel.Sel.Name] && strings.Contains(strings.ToLower(exprString(sel.X)), "anim") {
				hits = append(hits, fmt.Sprintf("%s:%d: %s.%s without the frame time", filepath.Base(pos.Filename), pos.Line, exprString(sel.X), sel.Sel.Name))
			}
			return true
		})
	}
	return hits
}

func exprString(e ast.Expr) string {
	switch e := e.(type) {
	case *ast.Ident:
		return e.Name
	case *ast.SelectorExpr:
		return exprString(e.X) + "." + e.Sel.Name
	case *ast.IndexExpr:
		return exprString(e.X) + "[]"
	case *ast.ParenExpr:
		return exprString(e.X)
	case *ast.StarExpr:
		return exprString(e.X)
	}
	return ""
}
