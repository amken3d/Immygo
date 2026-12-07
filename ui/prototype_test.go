package ui

import (
	"errors"
	"image"
	"io"
	"os"
	"strings"
	"testing"
)

// A response in the shape the prototype prompt asks for, using every
// supported type and variant.
const protoResponse = "Here you go.\nTREE:\n" + `{"type": "VStack", "props": {"spacing": 8}, "children": [
  {"type": "Text", "props": {"text": "Title", "style": "title"}},
  {"type": "Text", "props": {"text": "Headline", "style": "headline"}},
  {"type": "Text", "props": {"text": "Caption", "style": "caption"}},
  {"type": "Text", "props": {"text": "Small", "style": "small"}},
  {"type": "Text", "props": {"text": "Bold", "style": "bold"}},
  {"type": "Text", "props": {"text": "Display", "style": "display"}},
  {"type": "HStack", "props": {"spacing": 4}, "children": [
    {"type": "Button", "props": {"label": "Primary"}},
    {"type": "Button", "props": {"label": "Secondary", "variant": "secondary"}},
    {"type": "Button", "props": {"label": "Outline", "variant": "outline"}},
    {"type": "Button", "props": {"label": "Plain", "variant": "text"}}
  ]},
  {"type": "Input", "props": {"placeholder": "Email"}},
  {"type": "Input", "props": {"placeholder": "Password", "type": "password"}},
  {"type": "Input", "props": {"placeholder": "Search", "type": "search"}},
  {"type": "Card", "props": {"elevation": 2}, "children": [{"type": "Text", "props": {"text": "In a card"}}]},
  {"type": "Spacer"},
  {"type": "Divider"},
  {"type": "Toggle", "props": {"value": true}},
  {"type": "Checkbox", "props": {"label": "Remember me", "value": true}},
  {"type": "Progress", "props": {"value": 0.5}},
  {"type": "Carousel"}
]}` + "\nSOURCE:\n```go\nui.VStack()\n```\n"

func TestPrototypeParsesTheResponse(t *testing.T) {
	view, source := parsePrototypeResponse(protoResponse)
	if view == nil {
		t.Fatal("no view from a well-formed response")
	}
	if source != "ui.VStack()\n" {
		t.Errorf("source %q", source)
	}
	labels := map[string]bool{}
	for _, n := range semanticNodes(t, view, image.Pt(800, 1200)) {
		labels[n.Desc.Label] = true
	}
	for _, want := range []string{"Title", "Display", "Primary", "Plain", "Email", "Password", "Search", "In a card", "Remember me", "[unsupported: Carousel]"} {
		if !labels[want] {
			t.Errorf("%q is not in the built view", want)
		}
	}
}

func TestPrototypeSkipsBadJSON(t *testing.T) {
	view, _ := parsePrototypeResponse(`first {not json} then {"type": "Text", "props": {"text": "ok"}}`)
	if view == nil {
		t.Fatal("the valid object after an invalid one was not used")
	}
	if view, source := parsePrototypeResponse("no tree here"); view != nil || source != "" {
		t.Errorf("a response with no tree gave %v, %q", view, source)
	}
	if got := idx2code("```go\nunterminated", 0); got != "" {
		t.Errorf("an unterminated code block gave %q", got)
	}
}

// stdout runs f and returns what it printed.
func stdout(t *testing.T, f func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	old := os.Stdout
	os.Stdout = w
	f()
	os.Stdout = old
	w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}

// A prototype shows a placeholder, then the generated view or the error.
// (Generation itself needs an AI provider; these set its result.)
func TestPrototypeShowsItsState(t *testing.T) {
	labels := func(p *PrototypeView) string {
		var all []string
		for _, n := range semanticNodes(t, p, image.Pt(400, 300)) {
			if n.Desc.Label != "" {
				all = append(all, n.Desc.Label)
			}
		}
		return strings.Join(all, "|")
	}
	p := Prototype("a form")
	p.once.Do(func() {}) // no AI call
	if got := labels(p); got != "Generating UI..." {
		t.Errorf("before generation: %q", got)
	}
	if out := stdout(t, p.Eject); !strings.Contains(out, "not yet generated") {
		t.Errorf("Eject before generation printed %q", out)
	}
	p.err = errors.New("no provider")
	if got := labels(p); got != "Generation failed: no provider" {
		t.Errorf("after an error: %q", got)
	}
	if out := stdout(t, p.Eject); !strings.Contains(out, "no provider") {
		t.Errorf("Eject after an error printed %q", out)
	}
	p.view, p.source = parsePrototypeResponse(`{"type": "Text", "props": {"text": "Made"}}` + "\n```go\nui.Text(\"Made\")\n```")
	p.err = nil
	if got := labels(p); got != "Made" {
		t.Errorf("after generation: %q", got)
	}
	if out := stdout(t, p.Eject); !strings.Contains(out, `ui.Text("Made")`) {
		t.Errorf("Eject printed %q", out)
	}
}
