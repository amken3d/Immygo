package skills

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/amken3d/immygo/internal/apiindex"
)

func TestAPIIndexCurrent(t *testing.T) {
	for _, idx := range []struct{ dir, path, file string }{
		{"../ui", "github.com/amken3d/immygo/ui", "immygo/reference/api.md"},
		{"../ui/uitest", "github.com/amken3d/immygo/ui/uitest", "immygo/reference/uitest.md"},
	} {
		want, err := apiindex.Render(idx.dir, idx.path)
		if err != nil {
			t.Fatal(err)
		}
		got, err := FS.ReadFile(idx.file)
		if err != nil {
			t.Fatalf("%s: %v (run go generate ./skills)", idx.file, err)
		}
		if string(got) != string(want) {
			t.Errorf("skills/%s is stale: run go generate ./skills", idx.file)
		}
	}
}

func TestAPIIndexCoversCore(t *testing.T) {
	api, err := Doc("api")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"func Run(", "func Flex(", "func Post(", "type ThemeRefValue", "func CheckView(", ") Spacing("} {
		if !strings.Contains(api, s) {
			t.Errorf("api index lacks %q", s)
		}
	}
}

func TestDocTopics(t *testing.T) {
	for _, topic := range append([]string{""}, Topics...) {
		if d, err := Doc(topic); err != nil || d == "" {
			t.Errorf("Doc(%q) = %d bytes, %v", topic, len(d), err)
		}
	}
	if _, err := Doc("nope"); err == nil || !strings.Contains(err.Error(), "want one of skill, api, recipes, pitfalls, testing, uitest") {
		t.Errorf("Doc(\"nope\") error = %v", err)
	}
}

func TestRules(t *testing.T) {
	if r := Rules(); !strings.Contains(r, "1.") {
		t.Errorf("Rules() = %q, want the numbered rules from SKILL.md", r)
	}
}

// A Go block in the skill's markdown.
type snippet struct {
	file string // relative to skills/, e.g. immygo/reference/recipes.md
	line int    // line of the first code line
	code string
}

// skillSnippets returns every ```go block under immygo/, and how many
// were marked ```go no-compile.
func skillSnippets(t *testing.T) (blocks []snippet, skipped int) {
	t.Helper()
	err := fs.WalkDir(FS, "immygo", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		data, err := FS.ReadFile(path)
		if err != nil {
			return err
		}
		var cur *snippet
		var body []string
		for i, line := range strings.Split(string(data), "\n") {
			switch {
			case cur == nil && strings.HasPrefix(line, "```go no-compile"):
				skipped++
				cur = &snippet{} // consumed but not collected
			case cur == nil && line == "```go":
				cur = &snippet{file: path, line: i + 2}
				body = nil
			case cur != nil && line == "```":
				if cur.file != "" {
					cur.code = strings.Join(body, "\n")
					blocks = append(blocks, *cur)
				}
				cur = nil
			case cur != nil:
				body = append(body, line)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return blocks, skipped
}

const snippetHeader = `package main

import (
	"fmt"
	"image/color"
	"time"

	"gioui.org/layout"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

var _ = fmt.Sprint
var _ = time.Second
var _ color.NRGBA
var _ *theme.Theme
var _ ui.View
var _ layout.Context

func main() {}
`

// wrap turns a block into a Go file, and returns how many lines come
// before the block's first line in that file. A block that starts with
// "package" is a file already; one that starts with "func " or "type " is
// placed at the top level; anything else becomes the body of a function.
func wrap(code string) (src string, offset int) {
	trimmed := strings.TrimSpace(code)
	headerLines := strings.Count(snippetHeader, "\n")
	switch {
	case strings.HasPrefix(trimmed, "package "):
		return code, 0
	case strings.HasPrefix(trimmed, "func ") || strings.HasPrefix(trimmed, "type "):
		return snippetHeader + code + "\n", headerLines
	default:
		// Mark the block's own top-level variables used, so a two-line
		// example need not end in "_ = x".
		var uses strings.Builder
		for _, m := range declared.FindAllStringSubmatch(code, -1) {
			if f := strings.Fields(m[1]); len(f) > 0 && (f[0] == "for" || f[0] == "if" || f[0] == "switch") {
				continue // "for i, x :=", "if v, ok :=": scoped to a block
			}
			for _, name := range strings.Split(m[1]+m[2], ",") {
				if name = strings.TrimSpace(name); name != "_" && name != "" {
					uses.WriteString("_ = " + name + "\n")
				}
			}
		}
		return snippetHeader + "func snippet() {\n" + code + "\n" + uses.String() + "}\n", headerLines + 1
	}
}

// declared matches "x := ..." / "x, y := ..." and "var x ..." at the start
// of a line.
var declared = regexp.MustCompile(`(?m)^(?:([\w, ]+?) :=|var (\w+))`)

// Every Go block in the skill compiles and passes go vet for GOOS=js, so
// an agent never copies an example that does not build.
func TestSnippetsTypeCheck(t *testing.T) {
	if testing.Short() {
		t.Skip("runs go vet on every snippet")
	}
	blocks, skipped := skillSnippets(t)
	if skipped > 3 {
		t.Errorf("%d blocks are marked go no-compile; at most 3 may be", skipped)
	}
	if len(blocks) == 0 {
		t.Fatal("no Go blocks found in the skill")
	}
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		t.Fatal(err)
	}
	gosum, err := os.ReadFile(filepath.Join(root, "go.sum"))
	if err != nil {
		t.Fatal(err)
	}
	// The snippets' module requires everything ImmyGo requires, so the
	// build list is complete without network access.
	_, requires, _ := strings.Cut(string(gomod), "\nrequire")
	dir := t.TempDir()
	mod := "module snippets\n\ngo 1.26.0\n\nrequire github.com/amken3d/immygo v0.0.0\n\nreplace github.com/amken3d/immygo => " + root + "\n\nrequire" + requires
	write := func(name, data string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", mod)
	write("go.sum", string(gosum))
	offsets := make([]int, len(blocks))
	for i, b := range blocks {
		src, off := wrap(b.code)
		offsets[i] = off
		write(fmt.Sprintf("b%d/main.go", i), src)
	}

	cmd := exec.Command("go", "vet", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOOS=js", "GOARCH=wasm", "GOFLAGS=-mod=mod", "GOWORK=off")
	out, err := cmd.CombinedOutput()
	if err == nil {
		return
	}
	// Map "b3/main.go:12:5: msg" back to "recipes.md:<line>: msg".
	re := regexp.MustCompile(`b(\d+)/main\.go:(\d+)(?::\d+)?: (.*)`)
	found := false
	for _, line := range strings.Split(string(out), "\n") {
		m := re.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		i, _ := strconv.Atoi(m[1])
		n, _ := strconv.Atoi(m[2])
		b := blocks[i]
		t.Errorf("%s:%d: %s", b.file, b.line+n-1-offsets[i], m[3])
		found = true
	}
	if !found {
		t.Fatalf("go vet failed:\n%s", out)
	}
}

// SKILL.md stays short, is found by its front matter, and states exactly
// ten rules.
func TestSkillShape(t *testing.T) {
	s, err := Doc("skill")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(s, "\n"); n >= 250 {
		t.Errorf("SKILL.md has %d lines; keep it under 250", n)
	}
	front, _, ok := strings.Cut(strings.TrimPrefix(s, "---\n"), "\n---\n")
	if !strings.HasPrefix(s, "---\n") || !ok {
		t.Fatal("SKILL.md has no front matter")
	}
	if !strings.Contains(front, "\nname: immygo\n") && !strings.HasPrefix(front, "name: immygo\n") {
		t.Error("front matter lacks name: immygo")
	}
	if !strings.Contains(front, "description: ") {
		t.Error("front matter lacks a description")
	}
	// Rule 10's signature names the result themeRef: a result named theme
	// would shadow package theme inside New.
	if strings.Contains(Rules(), " theme *ui.ThemeRefValue") {
		t.Error("rule 10 does not give New's signature with the result named themeRef")
	}
	// IMMYGO_DEBUG catches Input and the other form widgets made in build;
	// only Navigator and Confirm go unreported.
	pitfalls, _ := Doc("pitfalls")
	if strings.Contains(pitfalls, "silently") && strings.Contains(pitfalls, "`Input`, `Toggle`") {
		t.Error("pitfalls.md says Input and Toggle made in build go unreported; IMMYGO_DEBUG reports them")
	}
	rules := regexp.MustCompile(`(?m)^\d+\. \*\*`).FindAllString(Rules(), -1)
	if len(rules) != 10 {
		t.Errorf("found %d rules (lines like \"1. **Rule.**\"), want 10", len(rules))
	}
}
