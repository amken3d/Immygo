package widget

import (
	"image"
	"image/color"
	"math"
	"sync"
	"time"

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

// fillRect draws a filled rounded rectangle.
func fillRect(gtx layout.Context, col color.NRGBA, size image.Point, radius int) {
	if col.A == 0 {
		return
	}
	defer RoundedRectOp(size, radius).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// strokeRect draws a stroked rounded rectangle border.
func strokeRect(gtx layout.Context, col color.NRGBA, size image.Point, radius int, width float32) {
	if col.A == 0 || width <= 0 {
		return
	}
	defer shapes.get(shapeKey{kind: shapeBorder, w: size.X, h: size.Y, r: radius, stroke: quantizeStroke(width)}).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: col}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// RoundedRectOp returns the clip for a rounded rectangle of the given size
// with its top-left corner at the origin.
//
// Unlike clip.UniformRRect(...).Op(gtx.Ops), which writes a fresh path into
// the frame every time, the path comes from a cache that lives across
// frames. Gio recognises a path it has seen before and reuses the geometry
// it already built and uploaded for it, so a shape that does not change
// size costs almost nothing to draw again.
func RoundedRectOp(size image.Point, radius int) clip.Op {
	if radius == 0 {
		return clip.Rect(image.Rectangle{Max: size}).Op()
	}
	return shapes.get(shapeKey{kind: shapeFill, w: size.X, h: size.Y, r: radius})
}

// RoundedRectStrokeOp is RoundedRectOp for the outline of the rectangle,
// stroked at the given width.
func RoundedRectStrokeOp(size image.Point, radius int, width float32) clip.Op {
	return shapes.get(shapeKey{kind: shapeStroke, w: size.X, h: size.Y, r: radius, stroke: quantizeStroke(width)})
}

// quantizeStroke rounds a stroke width to a quarter pixel. Animated widths
// (a focus ring thickening) would otherwise add a cache entry for every
// frame of the animation; a quarter pixel is not visible.
func quantizeStroke(w float32) float32 {
	return float32(math.Round(float64(w)*4)) / 4
}

type shapeKind uint8

const (
	shapeFill      shapeKind = iota // filled clip.UniformRRect
	shapeStroke                     // stroked clip.UniformRRect
	shapeBorder                     // stroked roundedRectPath (widget borders)
	shapeCheck                      // checkbox tick scaled to w x h
	shapeChevronUp                  // dropdown chevron; stroke holds px per dp
	shapeChevronDown
)

type shapeKey struct {
	kind    shapeKind
	w, h, r int
	stroke  float32
}

// clipCache holds recently used clip paths, each recorded in its own
// long-lived op list so that Gio recognises it from frame to frame. It
// keeps two generations: when the current one fills up it becomes the old
// one, and whatever was not used since is dropped. Keys that change every
// frame (an animated resize) therefore cannot grow it without bound.
//
// A generation starts at clipCacheGeneration entries. A screen that draws
// more distinct shapes than that in every frame would turn generations
// over within a single frame and rebuild every shape every frame, so when
// two turnovers come closer together than clipCacheBurst (well under one
// frame at 60 Hz) the generation size doubles, up to clipCacheMaxGeneration.
// An animated resize turns generations over only every few frames and
// leaves the size alone.
type clipCache[K comparable] struct {
	mu       sync.Mutex
	cur, old map[K]clip.Op
	build    func(K) clip.Op

	limit    int       // current generation size; 0 means clipCacheGeneration
	turnover time.Time // when cur last became old
	now      func() time.Time
}

const (
	clipCacheGeneration    = 512
	clipCacheMaxGeneration = 16384
	clipCacheBurst         = 8 * time.Millisecond
)

func (c *clipCache[K]) get(k K) clip.Op {
	c.mu.Lock()
	defer c.mu.Unlock()
	if op, ok := c.cur[k]; ok {
		return op
	}
	op, ok := c.old[k]
	if !ok {
		op = c.build(k)
	}
	if c.limit == 0 {
		c.limit = clipCacheGeneration
	}
	if c.cur == nil {
		c.cur = make(map[K]clip.Op, c.limit)
	} else if len(c.cur) >= c.limit {
		now := time.Now
		if c.now != nil {
			now = c.now
		}
		t := now()
		if !c.turnover.IsZero() && t.Sub(c.turnover) < clipCacheBurst && c.limit < clipCacheMaxGeneration {
			c.limit *= 2
		} else {
			c.old, c.cur = c.cur, make(map[K]clip.Op, c.limit)
		}
		c.turnover = t
	}
	c.cur[k] = op
	return op
}

var shapes = clipCache[shapeKey]{build: buildShape}

func buildShape(k shapeKey) clip.Op {
	ops := new(op.Ops) // owned by the returned clip.Op's path
	size := image.Pt(k.w, k.h)
	switch k.kind {
	case shapeFill:
		return clip.Outline{Path: clip.UniformRRect(image.Rectangle{Max: size}, k.r).Path(ops)}.Op()
	case shapeStroke:
		return clip.Stroke{Path: clip.UniformRRect(image.Rectangle{Max: size}, k.r).Path(ops), Width: k.stroke}.Op()
	case shapeBorder:
		var p clip.Path
		p.Begin(ops)
		roundedRectPath(&p, float32(k.w), float32(k.h), float32(k.r))
		return clip.Stroke{Path: p.End(), Width: k.stroke}.Op()
	case shapeCheck:
		var p clip.Path
		p.Begin(ops)
		sx, sy := float32(k.w)/20.0, float32(k.h)/20.0
		p.MoveTo(f32.Pt(5*sx, 10*sy))
		p.LineTo(f32.Pt(8.5*sx, 13.5*sy))
		p.LineTo(f32.Pt(15*sx, 6.5*sy))
		return clip.Stroke{Path: p.End(), Width: 2.0 * sx}.Op()
	default: // chevrons, drawn on a 12dp grid; k.stroke carries px per dp
		var p clip.Path
		p.Begin(ops)
		s := k.stroke
		if k.kind == shapeChevronUp {
			p.MoveTo(f32.Pt(0, 8*s))
			p.LineTo(f32.Pt(6*s, 2*s))
			p.LineTo(f32.Pt(12*s, 8*s))
		} else {
			p.MoveTo(f32.Pt(0, 4*s))
			p.LineTo(f32.Pt(6*s, 10*s))
			p.LineTo(f32.Pt(12*s, 4*s))
		}
		return clip.Stroke{Path: p.End(), Width: 1.5 * s}.Op()
	}
}

// roundedRectPath appends a rounded rectangle to a clip path.
func roundedRectPath(p *clip.Path, w, h, r float32) {
	if r > w/2 {
		r = w / 2
	}
	if r > h/2 {
		r = h / 2
	}

	// The straight sides are skipped when they have no length (a circle,
	// or a pill's short sides): the stroker gives a zero-length segment an
	// arbitrary direction and draws a spur from it.
	side := func(to f32.Point) {
		if d := to.Sub(p.Pos()); d.X*d.X+d.Y*d.Y > 1e-4 {
			p.LineTo(to)
		}
	}
	p.MoveTo(f32.Pt(r, 0))
	side(f32.Pt(w-r, 0))
	arcTo(p, w-r, r, r, -math.Pi/2, 0)
	side(f32.Pt(w, h-r))
	arcTo(p, w-r, h-r, r, 0, math.Pi/2)
	side(f32.Pt(r, h))
	arcTo(p, r, h-r, r, math.Pi/2, math.Pi)
	side(f32.Pt(0, r))
	arcTo(p, r, r, r, math.Pi, 3*math.Pi/2)
	p.Close()
}

// arcTo draws a circular arc approximated with cubic bezier curves.
func arcTo(p *clip.Path, cx, cy, r, startAngle, endAngle float32) {
	steps := 1
	angleRange := endAngle - startAngle
	if angleRange > math.Pi/2 {
		steps = int(math.Ceil(float64(angleRange) / (math.Pi / 2)))
	}

	stepAngle := angleRange / float32(steps)
	for i := 0; i < steps; i++ {
		a1 := startAngle + float32(i)*stepAngle
		a2 := a1 + stepAngle
		arcBezier(p, cx, cy, r, a1, a2)
	}
}

func arcBezier(p *clip.Path, cx, cy, r, a1, a2 float32) {
	c1, c2, end := arcBezierPoints(cx, cy, r, a1, a2)
	p.CubeTo(c1, c2, end)
}

// arcBezierPoints returns the control points and end point of the cubic
// Bézier that approximates the arc of radius r around (cx, cy) from angle
// a1 to a2 (at most a quarter turn). The handles have length
// r·4/3·tan(θ/4) for an arc of θ radians, the standard approximation:
// a quarter circle is off by under 0.03%.
func arcBezierPoints(cx, cy, r, a1, a2 float32) (c1, c2, end f32.Point) {
	cos1 := float32(math.Cos(float64(a1)))
	sin1 := float32(math.Sin(float64(a1)))
	cos2 := float32(math.Cos(float64(a2)))
	sin2 := float32(math.Sin(float64(a2)))

	d := r * 4.0 / 3.0 * float32(math.Tan(float64(a2-a1)/4))

	return f32.Pt(cx+r*cos1-d*sin1, cy+r*sin1+d*cos1),
		f32.Pt(cx+r*cos2+d*sin2, cy+r*sin2-d*cos2),
		f32.Pt(cx+r*cos2, cy+r*sin2)
}

// drawShadow renders multi-layer elevation shadows that mimic Material/Fluent
// depth cues. Uses 3 layered fills with increasing spread and decreasing opacity
// for a natural drop shadow appearance.
func drawShadow(gtx layout.Context, size image.Point, radius int, elevation int) {
	if elevation <= 0 {
		return
	}

	type shadowLayer struct {
		spread  int
		offsetY int
		alpha   uint8
	}

	// Each elevation level adds more pronounced shadow layers.
	// Layer 1: ambient (large, faint)
	// Layer 2: key light (medium, moderate)
	// Layer 3: contact (small, strongest)
	layers := []shadowLayer{
		{spread: elevation * 3, offsetY: elevation, alpha: clampUint8(10+elevation*5, 40)},
		{spread: elevation * 2, offsetY: elevation, alpha: clampUint8(15+elevation*8, 60)},
		{spread: elevation, offsetY: elevation / 2, alpha: clampUint8(20+elevation*12, 80)},
	}

	for _, layer := range layers {
		shadowCol := color.NRGBA{A: layer.alpha}
		shadowSize := image.Point{
			X: size.X + layer.spread*2,
			Y: size.Y + layer.spread*2,
		}
		off := op.Offset(image.Pt(-layer.spread, -layer.spread+layer.offsetY)).Push(gtx.Ops)
		fillRect(gtx, shadowCol, shadowSize, radius+layer.spread/2)
		off.Pop()
	}
}

// drawGlowRing draws a colored glow ring around a rectangle. Used for
// focus indicators and active state highlights.
func drawGlowRing(gtx layout.Context, size image.Point, radius int, col color.NRGBA, ringWidth int, spread int) {
	if col.A == 0 {
		return
	}
	for i := spread; i >= 0; i-- {
		alpha := uint8(float32(col.A) * (1.0 - float32(i)/float32(spread+1)))
		ringCol := color.NRGBA{R: col.R, G: col.G, B: col.B, A: alpha}
		expandedSize := image.Point{
			X: size.X + (i+ringWidth)*2,
			Y: size.Y + (i+ringWidth)*2,
		}
		off := op.Offset(image.Pt(-(i + ringWidth), -(i + ringWidth))).Push(gtx.Ops)
		strokeRect(gtx, ringCol, expandedSize, radius+i+ringWidth, float32(ringWidth))
		off.Pop()
	}
}

// drawGradientVertical fills a rectangle with a vertical gradient from colorA (top) to colorB (bottom).
func drawGradientVertical(gtx layout.Context, size image.Point, radius int, colorA, colorB color.NRGBA) {
	steps := 16
	if size.Y < steps {
		steps = size.Y
	}
	if steps < 1 {
		steps = 1
	}

	rr := clip.UniformRRect(image.Rectangle{Max: size}, radius)
	defer rr.Push(gtx.Ops).Pop()

	stripH := size.Y / steps
	remainder := size.Y - stripH*steps

	y := 0
	for i := 0; i < steps; i++ {
		t := float32(i) / float32(steps-1)
		col := lerpColorNRGBA(colorA, colorB, t)

		h := stripH
		if i == steps-1 {
			h += remainder
		}

		strip := image.Point{X: size.X, Y: h}
		off := op.Offset(image.Pt(0, y)).Push(gtx.Ops)
		rect := clip.Rect(image.Rectangle{Max: strip})
		defer rect.Push(gtx.Ops).Pop()
		paint.ColorOp{Color: col}.Add(gtx.Ops)
		paint.PaintOp{}.Add(gtx.Ops)
		off.Pop()

		y += h
	}
}

// drawRipple draws a circular ripple highlight at the given center point.
// progress should be 0.0 to 1.0 representing the ripple expansion.
func drawRipple(gtx layout.Context, center image.Point, maxRadius int, progress float32, col color.NRGBA) {
	if progress <= 0 || col.A == 0 {
		return
	}

	currentRadius := int(float32(maxRadius) * progress)
	if currentRadius < 1 {
		return
	}

	alpha := uint8(float32(col.A) * (1.0 - progress*0.6))
	rippleCol := color.NRGBA{R: col.R, G: col.G, B: col.B, A: alpha}

	rippleSize := image.Point{X: currentRadius * 2, Y: currentRadius * 2}
	off := op.Offset(image.Pt(center.X-currentRadius, center.Y-currentRadius)).Push(gtx.Ops)
	fillRect(gtx, rippleCol, rippleSize, currentRadius)
	off.Pop()
}

func lerpColorNRGBA(a, b color.NRGBA, t float32) color.NRGBA {
	return color.NRGBA{
		R: uint8(float32(a.R)*(1-t) + float32(b.R)*t),
		G: uint8(float32(a.G)*(1-t) + float32(b.G)*t),
		B: uint8(float32(a.B)*(1-t) + float32(b.B)*t),
		A: uint8(float32(a.A)*(1-t) + float32(b.A)*t),
	}
}

// dpToPx converts dp to pixels.
func dpToPx(gtx layout.Context, dp unit.Dp) int {
	return gtx.Dp(dp)
}

// colorMaterial records a paint color on the given ops and returns it as a CallOp.
// IMPORTANT: must use the frame's gtx.Ops, not a separate buffer — Gio requires
// CallOps to reference the same ops tree for event routing to work.
func colorMaterial(ops *op.Ops, c color.NRGBA) op.CallOp {
	m := op.Record(ops)
	paint.ColorOp{Color: c}.Add(ops)
	return m.Stop()
}

func clampUint8(val, max int) uint8 {
	if val > max {
		return uint8(max)
	}
	return uint8(val)
}

// layoutEmptyState renders an empty-state placeholder. If custom is provided,
// it's used; otherwise a centered, muted fallback message is drawn so data
// widgets don't render as empty rectangles.
//
// The returned dimensions match the placeholder's natural height — we don't
// use layout.Center for vertical centering because it returns the parent's
// Max constraint, which inside a scroll viewport is 1e6 and would push
// downstream siblings off-screen.
func layoutEmptyState(gtx layout.Context, th *theme.Theme, custom layout.Widget, fallback string) layout.Dimensions {
	inset := layout.UniformInset(th.Space.XL)
	content := custom
	if content == nil {
		content = func(gtx layout.Context) layout.Dimensions {
			col := theme.WithAlpha(th.Palette.OnSurface, 120)
			return NewLabel(fallback).WithStyle(LabelBodySmall).WithColor(col).Layout(gtx, th)
		}
	}
	return inset.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		// Horizontal centering via SpaceSides; vertical sizing is natural.
		return layout.Flex{Axis: layout.Horizontal, Spacing: layout.SpaceSides}.Layout(gtx,
			layout.Rigid(content),
		)
	})
}
