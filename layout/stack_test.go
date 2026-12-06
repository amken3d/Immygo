package layout

import (
	"image"
	"testing"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/unit"
)

// recorder is a fixed-size child that records the constraints it got.
type recorder struct {
	size image.Point
	got  layout.Constraints
}

func (r *recorder) layout(gtx Context) Dimensions {
	r.got = gtx.Constraints
	defer clip.Rect{Max: r.size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, r)
	return Dimensions{Size: r.size}
}

func fixed(w, h int) Widget {
	return func(Context) Dimensions { return Dimensions{Size: image.Pt(w, h)} }
}

// run lays w out with exact constraints (as a window or a filled area
// gives) and reports whether a press at pt lands on target.
func run(w Widget, area image.Point, target *recorder, pt f32.Point) bool {
	var r input.Router
	ops := new(op.Ops)
	w(Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Exact(area)})
	f := pointer.Filter{Target: target, Kinds: pointer.Press}
	for {
		if _, ok := r.Event(f); !ok {
			break
		}
	}
	r.Frame(ops)
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pt})
	for {
		e, ok := r.Event(f)
		if !ok {
			return false
		}
		if pe, ok := e.(pointer.Event); ok && pe.Kind == pointer.Press {
			return true
		}
	}
}

// A stack never forces a child to fill the stack's whole length, even
// when the stack itself was given an exact size.
func TestStackChildrenAreNotStretchedAlongTheAxis(t *testing.T) {
	area := image.Pt(400, 300)
	a := &recorder{size: image.Pt(50, 20)}
	run(NewVStack().Children(a.layout, fixed(50, 20)).Layout, area, a, f32.Pt(0, 0))
	if a.got.Min.Y != 0 {
		t.Errorf("VStack child Min.Y = %d, want 0", a.got.Min.Y)
	}
	b := &recorder{size: image.Pt(20, 50)}
	run(NewHStack().Children(b.layout, fixed(20, 50)).Layout, area, b, f32.Pt(0, 0))
	if b.got.Min.X != 0 {
		t.Errorf("HStack child Min.X = %d, want 0", b.got.Min.X)
	}
	// The second child sits right below (beside) the first, not after a
	// full-length first child.
	c := &recorder{size: image.Pt(50, 20)}
	if !run(NewVStack().WithSpacing(0).Children(fixed(50, 20), c.layout).Layout, area, c, f32.Pt(10, 30)) {
		t.Error("VStack: second child is not directly below the first")
	}
}

func TestStackAlignment(t *testing.T) {
	area := image.Pt(400, 300)
	for _, c := range []struct {
		name      string
		align     Alignment
		hit, miss f32.Point
	}{
		{"center", AlignCenter, f32.Pt(200, 10), f32.Pt(50, 10)},
		{"end", AlignEnd, f32.Pt(390, 10), f32.Pt(200, 10)},
	} {
		p := &recorder{size: image.Pt(100, 20)}
		v := NewVStack().WithAlignment(c.align).Children(p.layout, fixed(400, 20))
		if !run(v.Layout, area, p, c.hit) {
			t.Errorf("VStack %s: press at %v missed", c.name, c.hit)
		}
		if run(v.Layout, area, p, c.miss) {
			t.Errorf("VStack %s: press at %v hit", c.name, c.miss)
		}
		q := &recorder{size: image.Pt(20, 100)}
		h := NewHStack().WithAlignment(c.align).Children(q.layout, fixed(20, 300))
		if hp := (f32.Point{X: c.hit.Y, Y: c.hit.X * 300 / 400}); !run(h.Layout, area, q, hp) {
			t.Errorf("HStack %s: press at %v missed", c.name, hp)
		}
	}
	// Stretch gives every child the stack's full width.
	s := &recorder{size: image.Pt(400, 20)}
	run(NewVStack().WithAlignment(AlignStretch).Children(s.layout).Layout, area, s, f32.Pt(0, 0))
	if s.got.Min.X != 400 {
		t.Errorf("VStack stretch: child Min.X = %d, want 400", s.got.Min.X)
	}
}
