package ui

import (
	"image"
	"testing"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

func TestLayoutDrawsViewWithoutRun(t *testing.T) {
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(400, 300)},
	}
	th := theme.FluentLight()

	label := NewState("Hi")
	view := func() View {
		return VStack(Text(label.Get()), Button("Add").Width(120)).Spacing(8)
	}
	dims := Layout(gtx, th, view())
	if dims.Size.X < 120 || dims.Size.Y <= 0 {
		t.Fatalf("Layout returned %v, want at least 120px wide and some height", dims.Size)
	}
	if dims.Size.X > 400 || dims.Size.Y > 300 {
		t.Fatalf("Layout returned %v, outside the 400x300 constraints", dims.Size)
	}

	// A State change shows up the next time the caller lays out.
	label.Set("A label much wider than the button below it")
	ops.Reset()
	wider := Layout(gtx, th, view())
	if wider.Size.X <= dims.Size.X {
		t.Fatalf("after the State change the view is %dpx wide, was %dpx; want wider", wider.Size.X, dims.Size.X)
	}

	if got := Layout(gtx, th, nil); got != (layout.Dimensions{}) {
		t.Fatalf("Layout(nil) = %v, want zero dimensions", got)
	}
}
