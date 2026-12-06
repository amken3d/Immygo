package widget

import (
	"math"

	"gioui.org/f32"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// StrokePolyline builds the outline of a line of the given width drawn
// through pts and returns it as a fillable path:
//
//	spec := widget.StrokePolyline(gtx.Ops, pts, 1.5)
//	paint.FillShape(gtx.Ops, col, clip.Outline{Path: spec}.Op())
//
// It is meant for lines that change every frame, such as charts and
// oscilloscope traces. It emits one quad per segment and a bevel at each
// corner, straight into ops, and allocates nothing. clip.Stroke goes through
// Gio's general-purpose stroker, which handles curves, round joins and
// dashes but costs far more per point.
//
// Joins are bevelled and ends are butt-capped. Consecutive duplicate points
// are skipped. Fewer than two distinct points give an empty path.
func StrokePolyline(ops *op.Ops, pts []f32.Point, width float32) clip.PathSpec {
	var p clip.Path
	p.Begin(ops)
	hw := width / 2
	if hw <= 0 || len(pts) < 2 {
		return p.End()
	}

	// Every sub-path below is wound the same way, so under the non-zero
	// fill rule their union is filled no matter how they overlap.
	var (
		prev     = pts[0]
		prevN    f32.Point // unit normal of the previous segment
		havePrev bool
	)
	for _, cur := range pts[1:] {
		d := cur.Sub(prev)
		l := float32(math.Hypot(float64(d.X), float64(d.Y)))
		if l == 0 {
			continue
		}
		n := f32.Pt(-d.Y/l, d.X/l)
		o := n.Mul(hw)

		// Segment body.
		p.MoveTo(prev.Add(o))
		p.LineTo(prev.Sub(o))
		p.LineTo(cur.Sub(o))
		p.LineTo(cur.Add(o))
		p.Close()

		// Bevel on the outside of the corner at prev. Skipped for
		// near-straight joins, where the gap is far below a pixel.
		if havePrev {
			cross := prevN.X*n.Y - prevN.Y*n.X
			if cross > 0.05 || cross < -0.05 {
				a, b := prevN.Mul(hw), o
				// The vertex order keeps the triangle wound the same way
				// as the segment quads; the opposite order would cancel
				// them out where they overlap and leave holes.
				if cross > 0 {
					// The gap opens on the side away from the normals.
					p.MoveTo(prev)
					p.LineTo(prev.Sub(a))
					p.LineTo(prev.Sub(b))
				} else {
					p.MoveTo(prev)
					p.LineTo(prev.Add(b))
					p.LineTo(prev.Add(a))
				}
				p.Close()
			}
		}
		prev, prevN, havePrev = cur, n, true
	}
	return p.End()
}
