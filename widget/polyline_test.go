package widget

import (
	"math"
	"testing"

	"gioui.org/f32"
	"gioui.org/op"
)

func TestStrokePolylineDegenerate(t *testing.T) {
	var ops op.Ops
	cases := map[string][]f32.Point{
		"nil":        nil,
		"one point":  {f32.Pt(1, 1)},
		"duplicates": {f32.Pt(1, 1), f32.Pt(1, 1), f32.Pt(1, 1)},
	}
	for name, pts := range cases {
		ops.Reset()
		StrokePolyline(&ops, pts, 2) // must not panic
		_ = name
	}
	ops.Reset()
	StrokePolyline(&ops, []f32.Point{f32.Pt(0, 0), f32.Pt(10, 0)}, 0) // zero width
}

// BenchmarkStrokePolyline is the Go-side cost of one 600-point chart line.
func BenchmarkStrokePolyline(b *testing.B) {
	pts := make([]f32.Point, 600)
	for i := range pts {
		pts[i] = f32.Pt(float32(i)*0.5, 75+60*float32(math.Sin(float64(i)*0.05)))
	}
	var ops op.Ops
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		ops.Reset()
		StrokePolyline(&ops, pts, 1.5)
	}
}
