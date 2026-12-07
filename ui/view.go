// Package ui provides a declarative, high-level API for building UIs with ImmyGo.
//
// Unlike the lower-level widget and layout packages (which expose Gio's
// layout.Context and layout.Dimensions), the ui package lets you compose
// views without any knowledge of Gio internals:
//
//	ui.Run("My App", func() ui.View {
//	    return ui.VStack(
//	        ui.Text("Hello").Title(),
//	        ui.Button("Click").OnClick(func() { fmt.Println("clicked") }),
//	        ui.HStack(
//	            ui.Text("Left"),
//	            ui.Spacer(),
//	            ui.Text("Right"),
//	        ),
//	    ).Spacing(12).Padding(16)
//	})
//
// No layout.Context, no layout.Dimensions, no closure wrapping.
//
// # Modifier Chaining
//
// Every modifier returns a *Styled that itself supports all modifiers,
// so chains never hit a dead end:
//
//	ui.Text("Hi").
//	    Padding(8).
//	    Background(ui.RGB(240, 240, 240)).
//	    Padding(4).
//	    Background(ui.RGB(200, 200, 200)).
//	    OnTap(func() { fmt.Println("tapped") }).
//	    Width(200)
package ui

import (
	"image"
	"image/color"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/widget"
)

// View is anything that can be rendered. All ui elements implement this.
// Users never call layout directly — the framework does.
type View interface {
	// layout is unexported so users can't accidentally call it.
	// The framework calls this during the render pass.
	layout(gtx layout.Context, th *theme.Theme) layout.Dimensions
}

// ViewFunc adapts a raw Gio layout function into a View.
// This is the escape hatch for advanced users who need direct Gio access:
//
//	ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
//	    // raw Gio code here
//	})
type ViewFunc func(gtx layout.Context, th *theme.Theme) layout.Dimensions

func (f ViewFunc) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	return f(gtx, th)
}

// Styled wraps any View with modifiers. All modifier methods return *Styled,
// so you can chain indefinitely:
//
//	view.Padding(8).Background(color).Width(200).OnTap(fn)
type Styled struct {
	inner View
	mods  []modifier

	// Inline storage, so a typical chain (a few modifiers) costs one
	// allocation — the Styled itself — instead of one per slice growth,
	// per modifier value and per layout closure.
	modBuf [styledInline]modifier   // backing array for mods
	tails  [styledInline]styledTail // "inner plus the first n modifiers" views
	size   sizeMod                  // backing store for the first size modifier
	pad    paddingMod               // ... first padding modifier
	bg     bgMod                    // ... first background modifier
	used   uint8                    // which of size/pad/bg are taken
}

// styledInline is how many modifiers a Styled holds without allocating.
const styledInline = 4

const (
	usedSize uint8 = 1 << iota
	usedPad
	usedBg
)

// styledTail is the view "s.inner wrapped in s.mods[:n]". It lives inside
// the Styled so handing it to a modifier as its child allocates nothing.
type styledTail struct {
	s *Styled
	n int
}

func (t *styledTail) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	return t.s.layoutMods(gtx, th, t.n)
}

// Style wraps any View so you can apply modifiers to it:
//
//	ui.Style(ui.Centered(content)).Padding(16).Background(bg)
func Style(v View) *Styled {
	if s, ok := v.(*Styled); ok {
		return s // avoid double wrapping
	}
	s := &Styled{inner: v}
	s.mods = s.modBuf[:0]
	return s
}

type modifier interface {
	apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions
}

func (s *Styled) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	return s.layoutMods(gtx, th, len(s.mods))
}

// layoutMods lays out the inner view wrapped in the first n modifiers.
// Modifiers apply outside-in: the last one added is the outermost.
func (s *Styled) layoutMods(gtx layout.Context, th *theme.Theme, n int) layout.Dimensions {
	if n == 0 {
		return s.inner.layout(gtx, th)
	}
	var next View
	switch {
	case n == 1:
		next = s.inner
	case n-2 < len(s.tails):
		t := &s.tails[n-2]
		t.s, t.n = s, n-1
		next = t
	default:
		// Long chains fall back to a heap-allocated tail.
		next = &styledTail{s: s, n: n - 1}
	}
	return s.mods[n-1].apply(gtx, th, next)
}

func (s *Styled) addMod(m modifier) *Styled {
	s.mods = append(s.mods, m)
	return s
}

// addSize adds a size modifier. Width and Height are usually set one after
// the other; when the new constraint is on the other axis from the previous
// size modifier the two are merged, which is equivalent (the axes are
// independent) and saves a layer.
func (s *Styled) addSize(sz sizeMod) *Styled {
	if n := len(s.mods); n > 0 {
		if prev, ok := s.mods[n-1].(*sizeMod); ok && prev.axes()&sz.axes() == 0 {
			prev.merge(sz)
			return s
		}
	}
	if s.used&usedSize == 0 {
		s.used |= usedSize
		s.size = sz
		return s.addMod(&s.size)
	}
	heap := sz // copy, so only this rare path makes the argument escape
	return s.addMod(&heap)
}

func (s *Styled) addPadding(p paddingMod) *Styled {
	if s.used&usedPad == 0 {
		s.used |= usedPad
		s.pad = p
		return s.addMod(&s.pad)
	}
	heap := p
	return s.addMod(&heap)
}

// --- Padding ---

type paddingMod struct {
	top, right, bottom, left unit.Dp
}

func (p *paddingMod) apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions {
	return layout.Inset{
		Top: p.top, Right: p.right, Bottom: p.bottom, Left: p.left,
	}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return next.layout(gtx, th)
	})
}

// Padding adds equal padding on all sides.
func (s *Styled) Padding(dp unit.Dp) *Styled {
	return s.addPadding(paddingMod{dp, dp, dp, dp})
}

// PaddingXY adds horizontal and vertical padding.
func (s *Styled) PaddingXY(h, v unit.Dp) *Styled {
	return s.addPadding(paddingMod{v, h, v, h})
}

// PaddingAll adds individual padding per side.
func (s *Styled) PaddingAll(top, right, bottom, left unit.Dp) *Styled {
	return s.addPadding(paddingMod{top, right, bottom, left})
}

// --- Background ---

type bgMod struct {
	color color.NRGBA
}

func (b *bgMod) apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := next.layout(gtx, th)
	call := macro.Stop()

	rect := clip.Rect(image.Rectangle{Max: dims.Size})
	defer rect.Push(gtx.Ops).Pop()
	paint.ColorOp{Color: b.color}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	call.Add(gtx.Ops)
	return dims
}

// Background sets a background color.
func (s *Styled) Background(c color.NRGBA) *Styled {
	if s.used&usedBg == 0 {
		s.used |= usedBg
		s.bg = bgMod{c}
		return s.addMod(&s.bg)
	}
	return s.addMod(&bgMod{c})
}

// --- Size Constraints ---

type sizeMod struct {
	width, height       unit.Dp
	minWidth, minHeight unit.Dp
	maxWidth, maxHeight unit.Dp
	hasWidth, hasHeight bool
	hasMinW, hasMinH    bool
	hasMaxW, hasMaxH    bool
}

const (
	axisX uint8 = 1 << iota
	axisY
)

// axes reports which axes the modifier constrains.
func (sz *sizeMod) axes() uint8 {
	var a uint8
	if sz.hasWidth || sz.hasMinW || sz.hasMaxW {
		a |= axisX
	}
	if sz.hasHeight || sz.hasMinH || sz.hasMaxH {
		a |= axisY
	}
	return a
}

// merge folds o into sz. Only valid when the two constrain different axes.
func (sz *sizeMod) merge(o sizeMod) {
	if o.hasWidth {
		sz.width, sz.hasWidth = o.width, true
	}
	if o.hasHeight {
		sz.height, sz.hasHeight = o.height, true
	}
	if o.hasMinW {
		sz.minWidth, sz.hasMinW = o.minWidth, true
	}
	if o.hasMinH {
		sz.minHeight, sz.hasMinH = o.minHeight, true
	}
	if o.hasMaxW {
		sz.maxWidth, sz.hasMaxW = o.maxWidth, true
	}
	if o.hasMaxH {
		sz.maxHeight, sz.hasMaxH = o.maxHeight, true
	}
}

func (sz *sizeMod) apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions {
	if sz.hasWidth {
		w := gtx.Dp(sz.width)
		gtx.Constraints.Min.X = w
		gtx.Constraints.Max.X = w
	}
	if sz.hasHeight {
		h := gtx.Dp(sz.height)
		gtx.Constraints.Min.Y = h
		gtx.Constraints.Max.Y = h
	}
	if sz.hasMinW {
		w := gtx.Dp(sz.minWidth)
		if gtx.Constraints.Min.X < w {
			gtx.Constraints.Min.X = w
		}
	}
	if sz.hasMinH {
		h := gtx.Dp(sz.minHeight)
		if gtx.Constraints.Min.Y < h {
			gtx.Constraints.Min.Y = h
		}
	}
	if sz.hasMaxW {
		w := gtx.Dp(sz.maxWidth)
		if gtx.Constraints.Max.X > w {
			gtx.Constraints.Max.X = w
		}
	}
	if sz.hasMaxH {
		h := gtx.Dp(sz.maxHeight)
		if gtx.Constraints.Max.Y > h {
			gtx.Constraints.Max.Y = h
		}
	}
	return next.layout(gtx, th)
}

// Width sets a fixed width.
func (s *Styled) Width(dp unit.Dp) *Styled {
	return s.addSize(sizeMod{width: dp, hasWidth: true})
}

// Height sets a fixed height.
func (s *Styled) Height(dp unit.Dp) *Styled {
	return s.addSize(sizeMod{height: dp, hasHeight: true})
}

// Size sets fixed width and height.
func (s *Styled) Size(w, h unit.Dp) *Styled {
	return s.addSize(sizeMod{width: w, height: h, hasWidth: true, hasHeight: true})
}

// MinWidth sets a minimum width.
func (s *Styled) MinWidth(dp unit.Dp) *Styled {
	return s.addSize(sizeMod{minWidth: dp, hasMinW: true})
}

// MinHeight sets a minimum height.
func (s *Styled) MinHeight(dp unit.Dp) *Styled {
	return s.addSize(sizeMod{minHeight: dp, hasMinH: true})
}

// MaxWidth sets a maximum width.
func (s *Styled) MaxWidth(dp unit.Dp) *Styled {
	return s.addSize(sizeMod{maxWidth: dp, hasMaxW: true})
}

// MaxHeight sets a maximum height.
func (s *Styled) MaxHeight(dp unit.Dp) *Styled {
	return s.addSize(sizeMod{maxHeight: dp, hasMaxH: true})
}

// --- Border ---

type borderMod struct {
	color  color.NRGBA
	width  float32
	radius unit.Dp
}

func (b borderMod) apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := next.layout(gtx, th)
	call := macro.Stop()

	call.Add(gtx.Ops)

	// The outline comes from a cross-frame cache, so a border that keeps
	// its size is not re-stroked every frame.
	defer widget.RoundedRectStrokeOp(dims.Size, gtx.Dp(b.radius), b.width).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: b.color}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	return dims
}

// Border adds a border around the view.
func (s *Styled) Border(width float32, c color.NRGBA) *Styled {
	return s.addMod(borderMod{color: c, width: width})
}

// BorderRadius adds a border with rounded corners.
func (s *Styled) BorderRadius(width float32, c color.NRGBA, radius unit.Dp) *Styled {
	return s.addMod(borderMod{color: c, width: width, radius: radius})
}

// --- Rounded Corners (clip) ---

type roundedMod struct {
	radius unit.Dp
}

func (r roundedMod) apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := next.layout(gtx, th)
	call := macro.Stop()

	defer widget.RoundedRectOp(dims.Size, gtx.Dp(r.radius)).Push(gtx.Ops).Pop()
	call.Add(gtx.Ops)
	return dims
}

// Rounded clips the view to rounded corners.
func (s *Styled) Rounded(radius unit.Dp) *Styled {
	return s.addMod(roundedMod{radius})
}

// --- Tap / Click ---

type tapMod struct {
	onClick func()
	site    uintptr // call site of OnTap; keys the persistent gesture state
	label   string  // set by Styled.Label
}

func (t *tapMod) apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions {
	clickable := tapState(gtx, t.site)
	for {
		_, ok := clickable.Update(gtx)
		if !ok {
			break
		}
		if t.onClick != nil {
			t.onClick()
			Invalidate()
		}
	}
	return clickable.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		semantic.Button.Add(gtx.Ops)
		if t.label != "" {
			semantic.LabelOp(t.label).Add(gtx.Ops)
		}
		return next.layout(gtx, th)
	})
}

// labelMod names a view's area in the semantic tree.
type labelMod struct{ text string }

func (m labelMod) apply(gtx layout.Context, th *theme.Theme, next View) layout.Dimensions {
	macro := op.Record(gtx.Ops)
	dims := next.layout(gtx, th)
	call := macro.Stop()
	area := clip.Rect(image.Rectangle{Max: dims.Size}).Push(gtx.Ops)
	semantic.LabelOp(m.text).Add(gtx.Ops)
	call.Add(gtx.Ops)
	area.Pop()
	return dims
}

// Label names the view for accessibility services and ui/uitest, which
// find it by this text. It is not drawn. With OnTap, it names the
// tappable area; use it for icon buttons and anything else clickable with
// no text of its own:
//
//	ui.Icon(ui.IconStar).OnTap(toggleFavourite).Label("Favourite")
func (s *Styled) Label(text string) *Styled {
	for i := len(s.mods) - 1; i >= 0; i-- {
		if t, ok := s.mods[i].(*tapMod); ok {
			t.label = text
			return s
		}
	}
	return s.addMod(labelMod{text})
}

// OnTap makes any view tappable/clickable.
//
//	ui.Card(content).OnTap(func() { fmt.Println("tapped") })
//	ui.Text("Link").OnTap(openURL)
func (s *Styled) OnTap(fn func()) *Styled {
	return s.onTap(fn, tapCallSite(2))
}

func (s *Styled) onTap(fn func(), site uintptr) *Styled {
	return s.addMod(&tapMod{onClick: fn, site: site})
}

// --- Convenience: Styled from any View ---

// All concrete view types will have a .Styled() method that returns *Styled.
// But we also provide top-level modifier functions that work on any View:

// Pad wraps any view with padding.
func Pad(dp unit.Dp, child View) *Styled {
	return Style(child).Padding(dp)
}

// Frame wraps any view with a border and optional rounded corners.
func Frame(borderWidth float32, borderColor color.NRGBA, radius unit.Dp, child View) *Styled {
	return Style(child).BorderRadius(borderWidth, borderColor, radius)
}
