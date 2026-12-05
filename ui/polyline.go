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
// the view's box. The view fills the available width; give it a height with
// .Height().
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

// polylineDefaultHeight is used when the view is given neither a height
// nor a bounded space to fill (for example inside a scroll container).
const polylineDefaultHeight unit.Dp = 120

var polylinePoints = sync.Pool{New: func() any { return new([]f32.Point) }}

func (p *PolylineView) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	debugEnter("Polyline", gtx)
	size := gtx.Constraints.Max
	if def := gtx.Dp(polylineDefaultHeight); gtx.Constraints.Min.Y == 0 && size.Y > 4*def {
		// No height was asked for and the space is effectively unbounded.
		size.Y = def
	}
	size = gtx.Constraints.Constrain(size)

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
