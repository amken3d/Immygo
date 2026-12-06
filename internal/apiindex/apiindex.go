// Package apiindex renders a compact markdown index of a Go package's API:
// one line per constant group, function and method, with its signature and
// the first sentence of its doc comment. The skill's reference/api.md is
// generated with it (go generate ./skills).
//
// Besides exported types it lists unexported types that the exported API
// returns, such as ui.VStack's builder, with their exported methods: an
// agent needs those methods (.Spacing, .Center) even though go doc hides
// them.
package apiindex

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/doc"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Render returns the index of the package in dir, whose import path is
// importPath. Test files are ignored. The output depends only on the source.
func Render(dir, importPath string) ([]byte, error) {
	fset := token.NewFileSet()
	names, err := filepath.Glob(filepath.Join(dir, "*.go"))
	if err != nil {
		return nil, err
	}
	sort.Strings(names)
	var files []*ast.File
	for _, name := range names {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		src, err := os.ReadFile(name)
		if err != nil {
			return nil, err
		}
		f, err := parser.ParseFile(fset, name, src, parser.ParseComments)
		if err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("apiindex: no Go files in %s", dir)
	}
	pkg, err := doc.NewFromFiles(fset, files, importPath, doc.AllDecls)
	if err != nil {
		return nil, err
	}
	r := renderer{fset: fset, pkg: pkg}
	return r.render(importPath), nil
}

type renderer struct {
	fset *token.FileSet
	pkg  *doc.Package
	buf  bytes.Buffer
}

func (r *renderer) render(importPath string) []byte {
	fmt.Fprintf(&r.buf, "# ImmyGo %s API index\n\n", r.pkg.Name)
	fmt.Fprintf(&r.buf, "Generated from %s by go generate ./skills. Do not edit. Details: go doc %s <Name>\n", importPath, importPath)

	var values []string
	for _, kind := range []struct {
		word string
		vs   []*doc.Value
	}{{"const", r.pkg.Consts}, {"var", r.pkg.Vars}} {
		for _, v := range kind.vs {
			if line := r.value(kind.word, v); line != "" {
				values = append(values, line)
			}
		}
	}
	types := r.includedTypes()
	for _, t := range types {
		for _, v := range t.Consts {
			if line := r.value("const", v); line != "" {
				values = append(values, line)
			}
		}
		for _, v := range t.Vars {
			if line := r.value("var", v); line != "" {
				values = append(values, line)
			}
		}
	}
	sort.Slice(values, func(i, j int) bool { return valueKey(values[i]) < valueKey(values[j]) })
	r.section("Constants and variables", values)

	var funcs []string
	for _, f := range r.pkg.Funcs {
		if ast.IsExported(f.Name) {
			funcs = append(funcs, r.funcLine(f))
		}
	}
	r.section("Functions", funcs)

	if len(types) > 0 {
		r.buf.WriteString("\n## Types\n")
		for _, t := range types {
			fmt.Fprintf(&r.buf, "\n### type %s\n\n", t.Name)
			if ast.IsExported(t.Name) {
				if s := r.pkg.Synopsis(t.Doc); s != "" {
					fmt.Fprintf(&r.buf, "%s\n\n", s)
				}
			} else {
				r.buf.WriteString("Unexported; reached through the API above.\n\n")
			}
			for _, f := range t.Funcs {
				if ast.IsExported(f.Name) {
					fmt.Fprintf(&r.buf, "%s\n", r.funcLine(f))
				}
			}
			for _, m := range t.Methods {
				if ast.IsExported(m.Name) {
					fmt.Fprintf(&r.buf, "%s\n", r.funcLine(m))
				}
			}
		}
	}
	return r.buf.Bytes()
}

func (r *renderer) section(title string, lines []string) {
	if len(lines) == 0 {
		return
	}
	fmt.Fprintf(&r.buf, "\n## %s\n\n", title)
	for _, l := range lines {
		fmt.Fprintf(&r.buf, "%s\n", l)
	}
}

// value renders a const or var declaration as its exported names.
func (r *renderer) value(word string, v *doc.Value) string {
	var names []string
	for _, n := range v.Names {
		if ast.IsExported(n) {
			names = append(names, n)
		}
	}
	if len(names) == 0 {
		return ""
	}
	text := v.Doc
	if text == "" && len(v.Decl.Specs) > 0 { // a comment inside a ( ... ) group
		if spec, ok := v.Decl.Specs[0].(*ast.ValueSpec); ok && spec.Doc != nil {
			text = spec.Doc.Text()
		}
	}
	return withDoc(fmt.Sprintf("- `%s %s`", word, strings.Join(names, ", ")), r.pkg.Synopsis(text))
}

// valueKey sorts value lines by their first name, then by kind.
func valueKey(line string) string {
	f := strings.Fields(strings.Trim(line, "- `"))
	if len(f) < 2 {
		return line
	}
	return strings.TrimSuffix(f[1], ",") + " " + f[0]
}

func (r *renderer) funcLine(f *doc.Func) string {
	decl := *f.Decl
	decl.Doc, decl.Body = nil, nil
	var b bytes.Buffer
	cfg := printer.Config{Mode: printer.UseSpaces, Tabwidth: 8}
	if err := cfg.Fprint(&b, r.fset, &decl); err != nil {
		b.Reset()
		b.WriteString("func " + f.Name)
	}
	sig := strings.Join(strings.Fields(b.String()), " ")
	return withDoc("- `"+sig+"`", r.pkg.Synopsis(f.Doc))
}

func withDoc(line, synopsis string) string {
	if synopsis == "" {
		return line
	}
	return line + " — " + synopsis
}

// includedTypes returns the exported types, plus unexported types reachable
// as results of exported functions and methods, sorted by name. Only types
// with something exported to list are kept.
func (r *renderer) includedTypes() []*doc.Type {
	byName := map[string]*doc.Type{}
	for _, t := range r.pkg.Types {
		byName[t.Name] = t
	}
	keep := map[string]bool{}
	var queue []string
	add := func(name string) {
		if _, ok := byName[name]; ok && !keep[name] {
			keep[name] = true
			queue = append(queue, name)
		}
	}
	for _, t := range r.pkg.Types {
		if ast.IsExported(t.Name) {
			add(t.Name)
		}
		for _, f := range t.Funcs { // constructors are attached to their result type
			if ast.IsExported(f.Name) {
				add(t.Name)
			}
		}
	}
	for _, f := range r.pkg.Funcs {
		if ast.IsExported(f.Name) {
			for _, n := range resultTypes(f.Decl) {
				add(n)
			}
		}
	}
	for len(queue) > 0 {
		t := byName[queue[0]]
		queue = queue[1:]
		for _, list := range [][]*doc.Func{t.Funcs, t.Methods} {
			for _, f := range list {
				if ast.IsExported(f.Name) {
					for _, n := range resultTypes(f.Decl) {
						add(n)
					}
				}
			}
		}
	}
	var out []*doc.Type
	for _, t := range r.pkg.Types {
		if keep[t.Name] && (ast.IsExported(t.Name) || hasExported(t)) {
			out = append(out, t)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

func hasExported(t *doc.Type) bool {
	for _, list := range [][]*doc.Func{t.Funcs, t.Methods} {
		for _, f := range list {
			if ast.IsExported(f.Name) {
				return true
			}
		}
	}
	return false
}

// resultTypes names the package-local types a function returns.
func resultTypes(decl *ast.FuncDecl) []string {
	if decl.Type.Results == nil {
		return nil
	}
	var names []string
	for _, field := range decl.Type.Results.List {
		e := field.Type
		for {
			switch x := e.(type) {
			case *ast.StarExpr:
				e = x.X
				continue
			case *ast.IndexExpr: // generic instantiation
				e = x.X
				continue
			case *ast.IndexListExpr:
				e = x.X
				continue
			}
			break
		}
		if id, ok := e.(*ast.Ident); ok {
			names = append(names, id.Name)
		}
	}
	return names
}
