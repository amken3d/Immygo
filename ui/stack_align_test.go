package ui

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

	"github.com/amken3d/immygo/theme"
)

// probe is a fixed-size view that hit tests can find.
type probe struct{ size image.Point }

func (p *probe) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	defer clip.Rect{Max: p.size}.Push(gtx.Ops).Pop()
	event.Op(gtx.Ops, p)
	return layout.Dimensions{Size: p.size}
}

// hits lays v out in an area of the given size and reports whether a press
// at pt lands on target.
func hits(t *testing.T, v View, area image.Point, target *probe, pt f32.Point) bool {
	t.Helper()
	var r input.Router
	ops := new(op.Ops)
	gtx := layout.Context{Ops: ops, Source: r.Source(), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: area}}
	v.layout(gtx, theme.FluentLight())
	filter := pointer.Filter{Target: target, Kinds: pointer.Press}
	for {
		if _, ok := r.Event(filter); !ok {
			break
		}
	}
	r.Frame(ops)
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: pt})
	for {
		e, ok := r.Event(filter)
		if !ok {
			return false
		}
		if pe, ok := e.(pointer.Event); ok && pe.Kind == pointer.Press {
			return true
		}
	}
}

func wide(w, h int) View {
	return ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(w, h)}
	})
}

// VStack(...).Center() and .End() place narrower children across the stack's width.
func TestVStackCrossAlignment(t *testing.T) {
	area := image.Pt(400, 300)
	for _, c := range []struct {
		name      string
		align     func(*vstackView) *vstackView
		hit, miss f32.Point
	}{
		{"start", func(v *vstackView) *vstackView { return v }, f32.Pt(50, 10), f32.Pt(200, 10)},
		{"center", (*vstackView).Center, f32.Pt(200, 10), f32.Pt(50, 10)},
		{"end", (*vstackView).End, f32.Pt(350, 10), f32.Pt(200, 10)},
	} {
		p := &probe{size: image.Pt(100, 20)}
		v := c.align(VStack(p, wide(400, 20)))
		if !hits(t, v, area, p, c.hit) {
			t.Errorf("%s: press at %v missed the child", c.name, c.hit)
		}
		if hits(t, c.align(VStack(p, wide(400, 20))), area, p, c.miss) {
			t.Errorf("%s: press at %v hit the child", c.name, c.miss)
		}
	}
}

// HStack(...).Center() and .End() place shorter children across the stack's height.
func TestHStackCrossAlignment(t *testing.T) {
	area := image.Pt(400, 300)
	for _, c := range []struct {
		name      string
		align     func(*hstackView) *hstackView
		hit, miss f32.Point
	}{
		{"start", func(h *hstackView) *hstackView { return h }, f32.Pt(10, 10), f32.Pt(10, 50)},
		{"center", (*hstackView).Center, f32.Pt(10, 50), f32.Pt(10, 10)},
		{"end", (*hstackView).End, f32.Pt(10, 90), f32.Pt(10, 50)},
	} {
		p := &probe{size: image.Pt(20, 20)}
		if !hits(t, c.align(HStack(p, wide(20, 100))), area, p, c.hit) {
			t.Errorf("%s: press at %v missed the child", c.name, c.hit)
		}
		if hits(t, c.align(HStack(p, wide(20, 100))), area, p, c.miss) {
			t.Errorf("%s: press at %v hit the child", c.name, c.miss)
		}
	}
}
