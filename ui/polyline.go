package ui

import (
	"image"
	"image/color"
	"sync"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/widget"
)

// PolylineView draws a line through a series of points.
type PolylineView struct {
	n      int
	at     func(i int) (x, y float32)
	color  color.NRGBA
	stroke unit.Dp
}

// Polyline draws a line through n points. at returns point i in unit
// coordinates: x runs 0 (left) to 1 (right), y runs 0 (top) to 1 (bottom) of
// the view's box. The view fills the available width and is 120dp tall
// unless given a height: .Height(), or a share of a column with ui.Flex.
//
// It is built for data that changes every frame — charts, sparklines,
// scope traces — and is cheap to redraw:
//
//	ui.Polyline(len(samples), func(i int) (x, y float32) {
//	    return float32(i) / float32(len(samples)-1), 0.5 - 0.45*samples[i]
//	}).Color(ui.Hex("0078d4")).StrokeWidth(1.5).Height(150)
//
// The line uses the theme's primary colour and a 1.5dp stroke by default.
func Polyline(n int, at func(i int) (x, y float32)) *PolylineView {
	return &PolylineView{n: n, at: at, stroke: 1.5}
}

// Color sets the line colour.
func (p *PolylineView) Color(c color.NRGBA) *PolylineView { p.color = c; return p }

// StrokeWidth sets the line width.
func (p *PolylineView) StrokeWidth(dp unit.Dp) *PolylineView { p.stroke = dp; return p }

// --- Modifier bridge ---

func (p *PolylineView) Padding(dp unit.Dp) *Styled       { return Style(p).Padding(dp) }
func (p *PolylineView) Background(c color.NRGBA) *Styled { return Style(p).Background(c) }
func (p *PolylineView) Width(dp unit.Dp) *Styled         { return Style(p).Width(dp) }
func (p *PolylineView) Height(dp unit.Dp) *Styled        { return Style(p).Height(dp) }

// polylineDefaultHeight is the height of a polyline that is not given one
// (its minimum height is zero). It does not depend on the space available,
// so a chart does not change size with the window or push its siblings
// out of a short column.
const polylineDefaultHeight unit.Dp = 120

// polylineDefaultWidth is the width of a polyline with unbounded width
// (inside a horizontal scroll), where filling the width is not possible.
const polylineDefaultWidth unit.Dp = 300

var polylinePoints = sync.Pool{New: func() any { return new([]f32.Point) }}

func (p *PolylineView) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	debugEnter("Polyline", gtx)
	size := polylineSize(gtx.Constraints, gtx.Dp(polylineDefaultWidth), gtx.Dp(polylineDefaultHeight))

	if p.n >= 2 && p.at != nil {
		bufp := polylinePoints.Get().(*[]f32.Point)
		pts := (*bufp)[:0]
		w, h := float32(size.X), float32(size.Y)
		for i := 0; i < p.n; i++ {
			x, y := p.at(i)
			pts = append(pts, f32.Pt(x*w, y*h))
		}
		col := p.color
		if col == (color.NRGBA{}) {
			col = th.Palette.Primary
		}
		// Keep the line inside the view's box.
		area := clip.Rect(image.Rectangle{Max: size}).Push(gtx.Ops)
		// The width is converted without rounding to whole pixels: a
		// 1.5dp line is 1.5px wide at scale 1, not 2px.
		spec := widget.StrokePolyline(gtx.Ops, pts, gtx.Metric.PxPerDp*float32(p.stroke))
		paint.FillShape(gtx.Ops, col, clip.Outline{Path: spec}.Op())
		area.Pop()
		*bufp = pts
		polylinePoints.Put(bufp)
	}

	dims := layout.Dimensions{Size: size}
	debugLeave(dims)
	return dims
}

// polylineSize is the size of a polyline laid out with constraints c: the
// full width (defW when that is unbounded), and the minimum height when
// one is set, otherwise defH, limited to the space available.
func polylineSize(c layout.Constraints, defW, defH int) image.Point {
	size := c.Max
	if size.X >= 1<<16 {
		size.X = defW
	}
	if c.Min.Y == 0 {
		size.Y = defH
	}
	return c.Constrain(size)
}
