package widget

import (
	"testing"

	"gioui.org/f32"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"

	"github.com/amken3d/immygo/theme"
)

// canvasRig shows a canvas with a source node (one output) and a sink
// node (one input), at zoom 1 with no pan, so screen and world agree.
func canvasRig(t *testing.T, g *Graph) (*rig, *Canvas) {
	c := NewCanvas(g)
	return newRig(t, func(gtx layout.Context, th *theme.Theme) layout.Dimensions { return c.Layout(gtx, th) }), c
}

func twoNodes() *Graph {
	return &Graph{Nodes: []Node{
		{ID: "a", Type: "src", Title: "A", X: 40, Y: 40, Outputs: []Port{{Name: "out", Type: "num"}}},
		{ID: "b", Type: "sink", Title: "B", X: 400, Y: 200, Inputs: []Port{{Name: "in", Type: "num"}}},
	}}
}

func outPort(n Node) f32.Point {
	return f32.Pt(n.X+float32(canvasNodeWidth), n.Y+float32(canvasHeaderH)+float32(canvasPortRowH)/2)
}

func inPort(n Node) f32.Point {
	return f32.Pt(n.X, n.Y+float32(canvasHeaderH)+float32(canvasPortRowH)/2)
}

func header(n Node) f32.Point { return f32.Pt(n.X+20, n.Y+float32(canvasHeaderH)/2) }

func TestCanvasWireByDrag(t *testing.T) {
	g := twoNodes()
	r, _ := canvasRig(t, g)
	r.drag(outPort(g.Nodes[0]), inPort(g.Nodes[1]), pointer.ButtonPrimary, 0)
	if len(g.Edges) != 1 || g.Edges[0] != (Edge{From: "a", FromPort: 0, To: "b", ToPort: 0}) {
		t.Fatalf("edges %+v, want a.out → b.in", g.Edges)
	}
	// Dragging the same wire again does not add a duplicate.
	r.drag(outPort(g.Nodes[0]), inPort(g.Nodes[1]), pointer.ButtonPrimary, 0)
	if len(g.Edges) != 1 {
		t.Errorf("edges %+v after drawing the same wire twice", g.Edges)
	}
}

func TestCanvasWireDroppedOnNothing(t *testing.T) {
	g := twoNodes()
	r, _ := canvasRig(t, g)
	r.drag(outPort(g.Nodes[0]), f32.Pt(300, 500), pointer.ButtonPrimary, 0)
	if len(g.Edges) != 0 {
		t.Errorf("a wire dropped on empty canvas made edges %+v", g.Edges)
	}
}

func TestCanvasWireRejectsMismatchedTypes(t *testing.T) {
	g := twoNodes()
	g.Nodes[1].Inputs[0].Type = "text"
	r, c := canvasRig(t, g)
	c.Catalog = NewCatalog()
	r.drag(outPort(g.Nodes[0]), inPort(g.Nodes[1]), pointer.ButtonPrimary, 0)
	if len(g.Edges) != 0 {
		t.Errorf("a num output was wired to a text input: %+v", g.Edges)
	}
}

func TestCanvasWireSelectAndDelete(t *testing.T) {
	g := twoNodes()
	g.Edges = []Edge{{From: "a", To: "b"}}
	r, c := canvasRig(t, g)
	// The wire is symmetric, so it passes through the midpoint of its ends.
	mid := outPort(g.Nodes[0]).Add(inPort(g.Nodes[1])).Mul(0.5)
	r.ptr(pointer.Move, mid, 0, 0)
	r.click(mid, pointer.ButtonPrimary)
	if c.SelectedEdge != 0 {
		t.Fatalf("clicking the wire selected edge %d", c.SelectedEdge)
	}
	r.click(mid, pointer.ButtonSecondary)
	if len(g.Edges) != 0 {
		t.Errorf("right-clicking the wire left edges %+v", g.Edges)
	}
}

func TestCanvasDeleteSelectedNode(t *testing.T) {
	g := twoNodes()
	g.Edges = []Edge{{From: "a", To: "b"}}
	r, c := canvasRig(t, g)
	r.click(header(g.Nodes[0]), pointer.ButtonPrimary)
	if !c.IsSelected("a") {
		t.Fatal("clicking a node's header did not select it")
	}
	r.key(key.NameDeleteBackward)
	if len(g.Nodes) != 1 || g.Nodes[0].ID != "b" || len(g.Edges) != 0 {
		t.Errorf("after Delete: nodes %+v, edges %+v", g.Nodes, g.Edges)
	}
}

func TestCanvasPanAndZoom(t *testing.T) {
	g := twoNodes()
	r, c := canvasRig(t, g)
	r.drag(f32.Pt(300, 500), f32.Pt(350, 520), pointer.ButtonPrimary, 0)
	if c.PanX != 50 || c.PanY != 20 {
		t.Errorf("dragging empty canvas panned to %v,%v, want 50,20", c.PanX, c.PanY)
	}
	r.send(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(300, 300), Scroll: f32.Pt(0, -10)})
	if c.Zoom <= 1 {
		t.Errorf("scrolling up zoomed to %v, want > 1", c.Zoom)
	}
	r.key("G")
	if !c.SnapToGrid {
		t.Error("G did not turn on snapping")
	}
	r.frame() // draws the grid
	// Reset clears the selection and keeps the viewport.
	c.Select("a")
	zoom := c.Zoom
	c.Reset()
	if c.IsSelected("a") || c.Zoom != zoom {
		t.Errorf("after Reset: a selected %v, zoom %v (was %v)", c.IsSelected("a"), c.Zoom, zoom)
	}
}

func TestCanvasMarqueeSelects(t *testing.T) {
	g := twoNodes()
	r, c := canvasRig(t, g)
	r.drag(f32.Pt(10, 10), f32.Pt(700, 500), pointer.ButtonPrimary, key.ModShift)
	if !c.IsSelected("a") || !c.IsSelected("b") {
		t.Errorf("a shift-drag around both nodes: a %v, b %v", c.IsSelected("a"), c.IsSelected("b"))
	}
}
