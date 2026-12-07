package layout

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

// sized is a widget of a size computed from its constraints, named label
// in the semantic tree, so a test can see where it was drawn.
func sized(label string, size func(layout.Constraints) image.Point) Widget {
	return func(gtx Context) Dimensions {
		s := size(gtx.Constraints)
		defer clip.Rect{Max: s}.Push(gtx.Ops).Pop()
		semantic.LabelOp(label).Add(gtx.Ops)
		return Dimensions{Size: s}
	}
}

// box is w×h whatever its constraints.
func box(label string, w, h int) Widget {
	return sized(label, func(layout.Constraints) image.Point { return image.Pt(w, h) })
}

// filler takes all the space it may.
func filler(label string) Widget {
	return sized(label, func(cs layout.Constraints) image.Point { return cs.Max })
}

// placement lays w out with constraints cs, runs between (if any) and lays
// it out again, and returns its size and where each named widget is.
func placement(w Widget, cs layout.Constraints, between func(*input.Router)) (Dimensions, map[string]image.Rectangle) {
	var r input.Router
	var ops op.Ops
	var dims Dimensions
	frame := func() {
		ops.Reset()
		dims = w(Context{Ops: &ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: cs})
		r.Frame(&ops)
	}
	frame()
	if between != nil {
		between(&r)
		frame()
	}
	at := map[string]image.Rectangle{}
	for _, n := range r.AppendSemantics(nil) {
		if n.Desc.Label != "" {
			at[n.Desc.Label] = n.Desc.Bounds
		}
	}
	return dims, at
}

func rect(x, y, w, h int) image.Rectangle { return image.Rect(x, y, x+w, y+h) }

func TestCenter(t *testing.T) {
	var rec recorder
	rec.size = image.Pt(100, 50)
	dims, at := placement(func(gtx Context) Dimensions {
		return Center{}.Layout(gtx, func(gtx Context) Dimensions {
			rec.layout(gtx)
			return box("c", 100, 50)(gtx)
		})
	}, layout.Exact(image.Pt(400, 300)), nil)
	if dims.Size != image.Pt(400, 300) || at["c"] != rect(150, 125, 100, 50) {
		t.Errorf("size %v, child at %v; want 400×300 with the child in the middle", dims.Size, at["c"])
	}
	if rec.got.Min != (image.Point{}) {
		t.Errorf("child's minimum %v, want none, so it keeps its own size", rec.got.Min)
	}
	_, at = placement(func(gtx Context) Dimensions { return Center{}.Layout(gtx, box("big", 500, 400)) }, layout.Exact(image.Pt(400, 300)), nil)
	if at["big"].Min != (image.Point{}) {
		t.Errorf("a child larger than the space starts at %v, want its corner", at["big"].Min)
	}
}

func TestPadding(t *testing.T) {
	p := Padding{Top: 10, Right: 20, Bottom: 30, Left: 40}
	dims, at := placement(func(gtx Context) Dimensions {
		return p.Layout(gtx, func(gtx Context) Dimensions {
			d := box("p", 100, 50)(gtx)
			d.Baseline = 5
			return d
		})
	}, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if at["p"] != rect(40, 10, 100, 50) || dims.Size != image.Pt(160, 90) || dims.Baseline != 35 {
		t.Errorf("child at %v, size %v, baseline %d; want (40,10), 160×90, 35", at["p"], dims.Size, dims.Baseline)
	}
	// An exact size shrinks by the padding; padding larger than the space leaves none.
	var rec recorder
	placement(func(gtx Context) Dimensions { return p.Layout(gtx, rec.layout) }, layout.Exact(image.Pt(400, 300)), nil)
	if rec.got != layout.Exact(image.Pt(340, 260)) {
		t.Errorf("padded child's constraints %v, want exactly 340×260", rec.got)
	}
	placement(func(gtx Context) Dimensions { return Uniform(300).Layout(gtx, rec.layout) }, layout.Exact(image.Pt(400, 300)), nil)
	if rec.got != (layout.Constraints{}) {
		t.Errorf("over-padded child's constraints %v, want none", rec.got)
	}
	if Uniform(3) != (Padding{3, 3, 3, 3}) || Symmetric(5, 7) != (Padding{Top: 7, Right: 5, Bottom: 7, Left: 5}) {
		t.Error("Uniform or Symmetric set the wrong sides")
	}
}

func TestExpandedAndClip(t *testing.T) {
	var rec recorder
	rec.size = image.Pt(10, 10)
	placement(NewExpanded(rec.layout).Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if rec.got.Min != image.Pt(400, 300) {
		t.Errorf("Expanded child's minimum %v, want all the space", rec.got.Min)
	}
	dims, at := placement(func(gtx Context) Dimensions { return ClipRRect{Radius: 8}.Layout(gtx, box("r", 60, 40)) }, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if dims.Size != image.Pt(60, 40) || at["r"] != rect(0, 0, 60, 40) {
		t.Errorf("ClipRRect: size %v, child at %v", dims.Size, at["r"])
	}
}

func TestDockPanel(t *testing.T) {
	wide := func(label string, h int) Widget {
		return sized(label, func(cs layout.Constraints) image.Point { return image.Pt(cs.Max.X, h) })
	}
	tall := func(label string, w int) Widget {
		return sized(label, func(cs layout.Constraints) image.Point { return image.Pt(w, cs.Max.Y) })
	}
	d := NewDockPanel().
		Child(DockTop, wide("top", 40)).
		Child(DockBottom, wide("bottom", 30)).
		Child(DockLeft, tall("left", 50)).
		Child(DockRight, tall("right", 60)).
		Child(DockFill, filler("fill"))
	dims, at := placement(d.Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	want := map[string]image.Rectangle{
		"top":    rect(0, 0, 400, 40),
		"bottom": rect(0, 270, 400, 30),
		"left":   rect(0, 40, 50, 230),
		"right":  rect(340, 40, 60, 230),
		"fill":   rect(50, 40, 290, 230),
	}
	for k, w := range want {
		if at[k] != w {
			t.Errorf("%s at %v, want %v", k, at[k], w)
		}
	}
	if dims.Size != image.Pt(400, 300) {
		t.Errorf("size %v", dims.Size)
	}
}

func TestWrapPanel(t *testing.T) {
	w := NewWrapPanel().Child(box("a", 150, 20)).Children(box("b", 150, 30), box("c", 150, 20))
	dims, at := placement(w.Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if at["a"] != rect(0, 0, 150, 20) || at["b"] != rect(158, 0, 150, 30) || at["c"] != rect(0, 38, 150, 20) {
		t.Errorf("a %v, b %v, c %v; want c wrapped below the taller of a and b", at["a"], at["b"], at["c"])
	}
	if dims.Size != image.Pt(400, 58) {
		t.Errorf("size %v, want the width and both rows", dims.Size)
	}
	_, at = placement(NewWrapPanel().Child(box("huge", 500, 10)).Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if at["huge"].Min != (image.Point{}) {
		t.Errorf("a child wider than the panel is at %v; it starts the first row", at["huge"].Min)
	}
}

func TestStackChild(t *testing.T) {
	_, at := placement(NewHStack().WithSpacing(4).Child(box("a", 30, 10)).Child(box("b", 30, 10)).Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if at["b"].Min != image.Pt(34, 0) {
		t.Errorf("HStack: b at %v, want after a and 4 dp", at["b"].Min)
	}
	_, at = placement(NewVStack().WithSpacing(2).Child(box("a", 30, 10)).Child(box("b", 30, 10)).Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if at["b"].Min != image.Pt(0, 12) {
		t.Errorf("VStack: b at %v, want below a and 2 dp", at["b"].Min)
	}
}

func TestScrollViewChildren(t *testing.T) {
	area := layout.Exact(image.Pt(300, 300))
	sv := NewScrollView()
	children := func(gtx Context) Dimensions {
		return sv.LayoutChildren(gtx, box("a", 100, 200), box("b", 100, 200), box("c", 100, 200))
	}
	_, at := placement(children, area, nil)
	if at["a"] != rect(0, 0, 100, 200) || at["b"] != rect(0, 200, 100, 200) {
		t.Errorf("a %v, b %v; want them one below the other", at["a"], at["b"])
	}
	// Scrolling 150 dp down moves them up.
	sv = NewScrollView()
	_, at = placement(children, area, func(r *input.Router) {
		r.Queue(pointer.Event{Kind: pointer.Scroll, Source: pointer.Mouse, Position: f32.Pt(50, 50), Scroll: f32.Pt(0, 150)})
	})
	if at["b"].Min != image.Pt(0, 50) {
		t.Errorf("after scrolling 150: b at %v, want (0,50)", at["b"].Min)
	}
	for _, h := range []*ScrollView{NewHScrollView(), NewScrollView().WithAxis(layout.Horizontal)} {
		_, at = placement(func(gtx Context) Dimensions {
			return h.LayoutChildren(gtx, box("a", 200, 50), box("b", 200, 50))
		}, area, nil)
		if at["b"].Min != image.Pt(200, 0) {
			t.Errorf("horizontal: b at %v, want beside a", at["b"].Min)
		}
	}
}

// ScrollView.Layout gives its child unlimited room along the axis.
func TestScrollViewLayout(t *testing.T) {
	const unlimited = 1<<31 - 1
	for _, c := range []struct {
		sv   *ScrollView
		want image.Point
	}{
		{NewScrollView(), image.Pt(300, unlimited)},
		{NewHScrollView(), image.Pt(unlimited, 300)},
	} {
		var rec recorder
		rec.size = image.Pt(50, 50)
		placement(func(gtx Context) Dimensions { return c.sv.Layout(gtx, rec.layout) }, layout.Exact(image.Pt(300, 300)), nil)
		if rec.got.Max != c.want {
			t.Errorf("axis %v: child's maximum %v, want %v", c.sv.Axis, rec.got.Max, c.want)
		}
		if c.sv.Axis == layout.Vertical && rec.got.Min.Y != 0 || c.sv.Axis == layout.Horizontal && rec.got.Min.X != 0 {
			t.Errorf("axis %v: child's minimum %v along the axis, want 0", c.sv.Axis, rec.got.Min)
		}
	}
}

func TestGridSpans(t *testing.T) {
	g := NewGridPanel(GridFixed(100), GridFixed(100)).
		WithRows(GridFixed(40), GridFixed(30)).
		WithColSpacing(10).
		WithRowSpacing(5).
		Cells(
			Cell(0, 0, filler("wide")).WithSpan(0, 2), // a span below 1 is 1
			Cell(1, 1, filler("past")).WithSpan(1, 5), // a span past the last column stops there
			Cell(0, 7, filler("outside")),
		)
	dims, at := placement(g.Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil)
	if at["wide"] != rect(0, 0, 210, 40) || at["past"] != rect(110, 45, 100, 30) {
		t.Errorf("wide %v, past %v", at["wide"], at["past"])
	}
	if _, ok := at["outside"]; ok {
		t.Error("a cell in a column the grid lacks was drawn")
	}
	if dims.Size != image.Pt(210, 75) {
		t.Errorf("size %v", dims.Size)
	}
	if d, _ := placement(NewGridPanel(GridFixed(10)).Layout, layout.Constraints{Max: image.Pt(400, 300)}, nil); d.Size != (image.Point{}) {
		t.Errorf("an empty grid is %v", d.Size)
	}
}
