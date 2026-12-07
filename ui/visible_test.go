package ui

import (
	"image"
	"testing"
)

// Visible(false) keeps the view's space but draws nothing: no text, no
// click area.
func TestVisibleFalseDrawsNothing(t *testing.T) {
	for _, n := range semanticNodes(t, Visible(false, Button("hidden")), image.Pt(800, 600)) {
		if n.Desc.Label == "hidden" || n.Desc.Gestures != 0 {
			t.Fatalf("Visible(false) put %+v in the window", n.Desc)
		}
	}
	shown := Layout(stepCtxFor(image.Pt(800, 600)), lightTheme(), VStack(Visible(true, Text("x")), Text("below")))
	hidden := Layout(stepCtxFor(image.Pt(800, 600)), lightTheme(), VStack(Visible(false, Text("x")), Text("below")))
	if shown.Size != hidden.Size {
		t.Errorf("Visible(false) is %v, Visible(true) %v: the space changed", hidden.Size, shown.Size)
	}
}

// Translate moves a view without changing the space it takes.
func TestTranslateMovesTheView(t *testing.T) {
	nodes := semanticNodes(t, Translate(10, 20, Button("moved")), image.Pt(800, 600))
	n := control(t, nodes, "moved")
	plain := control(t, semanticNodes(t, Button("moved"), image.Pt(800, 600)), "moved")
	if got, want := n.Desc.Bounds.Min, plain.Desc.Bounds.Min.Add(image.Pt(10, 20)); got != want {
		t.Errorf("translated button at %v, want %v", got, want)
	}
	a := Layout(stepCtxFor(image.Pt(800, 600)), lightTheme(), Button("moved"))
	b := Layout(stepCtxFor(image.Pt(800, 600)), lightTheme(), Translate(10, 20, Button("moved")))
	if a.Size != b.Size {
		t.Errorf("Translate changed the size: %v, want %v", b.Size, a.Size)
	}
}
