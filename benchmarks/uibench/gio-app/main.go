// uibench — raw Gio side. The same four scenes as immygo-app/main.go,
// written directly against Gio (the version ImmyGo builds on), the way
// Gio's own examples write an app: an event loop, layout.Flex and
// layout.List, material widgets, clip and paint for the shapes.
package main

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"
	"sync"
	"time"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/text"
	"gioui.org/unit"
	"gioui.org/widget"
	"gioui.org/widget/material"
)

const (
	charts        = 8
	samples       = 600
	readouts      = 16
	rowCount      = 100_000
	scrollWrap    = 99_000
	churnCols     = 40
	churnRows     = 30
	churnPerFrame = 120
)

func hex(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

var (
	palette = [8]color.NRGBA{
		hex(0x0078d4), hex(0x107c10), hex(0xd83b01), hex(0x5c2d91),
		hex(0x008272), hex(0xb4009e), hex(0x8e562e), hex(0x4a5459),
	}
	// The colours of ImmyGo's Fluent light theme, so the apps look alike.
	background = hex(0xf3f3f3)
	surface    = hex(0xffffff)
	stripe     = hex(0xf9f9f9)
	border     = hex(0xe0e0e0)
	ink        = hex(0x1b1b1f)
	primary    = hex(0x0078d4)
	white      = hex(0xffffff)
)

// signal is a deterministic synthetic signal in [-1, 1]; same formula as
// the other apps.
func signal(i int, t uint64) float32 {
	ft := float64(t)
	return float32(math.Sin(ft*0.05*(float64(i)+1))*0.6 + math.Sin(ft*0.013*(float64(i)+3))*0.4)
}

type bench struct {
	// mu guards tel and the scene state: the frame loop and the phase
	// timer both touch them.
	mu         sync.Mutex
	tel        *telemetry
	manual     bool
	tick       uint64
	idleSecond int
	selected   int // the tab shown in BENCH_MANUAL mode

	chart [charts][samples]float32
	head  int

	rows      [][]string
	scrollRow int

	cells [churnCols * churnRows]uint16
	lcg   uint32

	th   *material.Theme
	tabs [4]widget.Clickable
	list widget.List
}

func newBench() *bench {
	b := &bench{tel: newTelemetry(), manual: os.Getenv("BENCH_MANUAL") != "", lcg: 12345}
	b.rows = make([][]string, rowCount)
	for r := range b.rows {
		status := "OK"
		if r%5 == 0 {
			status = "FAULT"
		}
		b.rows[r] = []string{
			strconv.Itoa(r),
			fmt.Sprintf("axis-%d", r%7),
			fmt.Sprintf("%.3f", float64(r)*0.125),
			fmt.Sprintf("%.2f", float64(r%997)*0.5),
			fmt.Sprintf("%.1f A", float64(r%53)*0.1),
			status,
		}
	}
	for i := range b.cells {
		b.cells[i] = uint16(i % 1000)
	}
	b.th = material.NewTheme()
	// The Go fonts, as ImmyGo's themes and Gio's examples use.
	b.th.Shaper = text.NewShaper(text.WithCollection(gofont.Collection()))
	b.th.Palette = material.Palette{Bg: background, Fg: ink, ContrastBg: primary, ContrastFg: white}
	b.list.Axis = layout.Vertical
	return b
}

func (b *bench) step(phase int) {
	b.tick++
	switch phase {
	case 0:
		for i := range b.chart {
			b.chart[i][b.head] = signal(i, b.tick)
		}
		b.head = (b.head + 1) % samples
	case 1:
		// Scroll two rows per frame by setting the list's position, Gio's
		// documented way to scroll a layout.List from code.
		b.scrollRow = (b.scrollRow + 2) % scrollWrap
		b.list.Position = layout.Position{First: b.scrollRow}
	case 2:
		for range churnPerFrame {
			b.lcg = b.lcg*1664525 + 1013904223
			ix := int(b.lcg>>8) % len(b.cells)
			b.cells[ix] = uint16((b.lcg >> 16) % 1000)
		}
	}
}

func fill(gtx layout.Context, c color.NRGBA, size image.Point, radius int) {
	defer clip.UniformRRect(image.Rectangle{Max: size}, radius).Push(gtx.Ops).Pop()
	paint.ColorOp{Color: c}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
}

// card draws w on a white rounded rectangle with a border and 12 dp padding.
func card(gtx layout.Context, w layout.Widget) layout.Dimensions {
	return widget.Border{Color: border, CornerRadius: unit.Dp(8), Width: unit.Dp(1)}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			return layout.Background{}.Layout(gtx,
				func(gtx layout.Context) layout.Dimensions {
					fill(gtx, surface, gtx.Constraints.Min, gtx.Dp(8))
					return layout.Dimensions{Size: gtx.Constraints.Min}
				},
				func(gtx layout.Context) layout.Dimensions {
					return layout.UniformInset(unit.Dp(12)).Layout(gtx, w)
				})
		})
}

// row lays out n cards side by side, equal widths, 12 dp apart.
func row(gtx layout.Context, n int, item func(k int) layout.Widget) layout.Dimensions {
	children := make([]layout.FlexChild, 0, 2*n-1)
	for k := range n {
		if k > 0 {
			children = append(children, layout.Rigid(layout.Spacer{Width: unit.Dp(12)}.Layout))
		}
		w := item(k)
		children = append(children, layout.Flexed(1, func(gtx layout.Context) layout.Dimensions { return card(gtx, w) }))
	}
	return layout.Flex{}.Layout(gtx, children...)
}

// chart strokes the samples as one path with clip.Stroke, Gio's general
// stroker: what a Gio app draws a line chart with.
func (b *bench) chartWidget(i int) layout.Widget {
	return func(gtx layout.Context) layout.Dimensions {
		w, h := float32(gtx.Constraints.Max.X), float32(gtx.Dp(150))
		var p clip.Path
		p.Begin(gtx.Ops)
		for k := range samples {
			v := b.chart[i][(b.head+k)%samples] // oldest first
			pt := f32.Pt(w*float32(k)/float32(samples-1), h*(0.5-0.45*v))
			if k == 0 {
				p.MoveTo(pt)
			} else {
				p.LineTo(pt)
			}
		}
		paint.FillShape(gtx.Ops, palette[i%8], clip.Stroke{Path: p.End(), Width: float32(gtx.Dp(1.5))}.Op())
		return layout.Dimensions{Size: image.Pt(int(w), int(h))}
	}
}

func (b *bench) dashboard(gtx layout.Context) layout.Dimensions {
	chartRow := func(from int) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 4, func(k int) layout.Widget {
				i := from + k
				return func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(material.Caption(b.th, fmt.Sprintf("Channel %d", i+1)).Layout),
						layout.Rigid(layout.Spacer{Height: unit.Dp(4)}.Layout),
						layout.Rigid(b.chartWidget(i)),
					)
				}
			})
		}
	}
	readoutRow := func(from int) layout.Widget {
		return func(gtx layout.Context) layout.Dimensions {
			return row(gtx, 8, func(j int) layout.Widget {
				k := from + j
				return func(gtx layout.Context) layout.Dimensions {
					return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
						layout.Rigid(material.Caption(b.th, fmt.Sprintf("R%02d", k+1)).Layout),
						layout.Rigid(layout.Spacer{Height: unit.Dp(2)}.Layout),
						layout.Rigid(material.Subtitle1(b.th, fmt.Sprintf("%.3f", signal(k%charts, b.tick+uint64(k))*1000)).Layout),
					)
				}
			})
		}
	}
	gap := layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout)
	return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(chartRow(0)), gap, layout.Rigid(chartRow(4)), gap,
			layout.Rigid(readoutRow(0)), gap, layout.Rigid(readoutRow(8)),
		)
	})
}

var columns = [6]string{"ID", "Axis", "Position", "Velocity", "Current", "Status"}

// gridRow lays out six equal columns of text on a background.
func (b *bench) gridRow(gtx layout.Context, bg color.NRGBA, cell func(c int) string, weight font.Weight) layout.Dimensions {
	return layout.Background{}.Layout(gtx,
		func(gtx layout.Context) layout.Dimensions {
			fill(gtx, bg, gtx.Constraints.Min, 0)
			return layout.Dimensions{Size: gtx.Constraints.Min}
		},
		func(gtx layout.Context) layout.Dimensions {
			var children [6]layout.FlexChild
			for c := range children {
				children[c] = layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
					return layout.Inset{Top: unit.Dp(6), Bottom: unit.Dp(6), Left: unit.Dp(8), Right: unit.Dp(8)}.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
						l := material.Body2(b.th, cell(c))
						l.Font.Weight = weight
						l.MaxLines = 1
						return l.Layout(gtx)
					})
				})
			}
			return layout.Flex{}.Layout(gtx, children[:]...)
		})
}

func (b *bench) grid(gtx layout.Context) layout.Dimensions {
	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			return b.gridRow(gtx, stripe, func(c int) string { return columns[c] }, font.SemiBold)
		}),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			return material.List(b.th, &b.list).Layout(gtx, len(b.rows), func(gtx layout.Context, r int) layout.Dimensions {
				bg := surface
				if r%2 == 1 {
					bg = stripe
				}
				return b.gridRow(gtx, bg, func(c int) string { return b.rows[r][c] }, font.Normal)
			})
		}),
	)
}

func (b *bench) churn(gtx layout.Context) layout.Dimensions {
	cw, ch, gap := gtx.Dp(28), gtx.Dp(18), gtx.Dp(2)
	pad := gtx.Dp(12)
	for r := range churnRows {
		for c := range churnCols {
			v := b.cells[r*churnCols+c]
			off := image.Pt(pad+c*(cw+gap), pad+r*(ch+gap))
			t := op.Offset(off).Push(gtx.Ops)
			cgtx := gtx
			cgtx.Constraints = layout.Exact(image.Pt(cw, ch))
			fill(cgtx, palette[v%8], cgtx.Constraints.Min, 0)
			layout.Center.Layout(cgtx, func(gtx layout.Context) layout.Dimensions {
				l := material.Label(b.th, b.th.TextSize*0.75, strconv.Itoa(int(v)))
				l.Color = white
				l.Alignment = text.Middle
				l.MaxLines = 1
				return l.Layout(gtx)
			})
			t.Pop()
		}
	}
	return layout.Dimensions{Size: gtx.Constraints.Max}
}

func (b *bench) idle(gtx layout.Context, now time.Time) layout.Dimensions {
	lines := []layout.FlexChild{
		layout.Rigid(material.H5(b.th, "Idle").Layout),
		layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
		layout.Rigid(material.Body1(b.th, fmt.Sprintf("Seconds in phase: %d", b.tel.secondsInPhase(now))).Layout),
	}
	for i := range 12 {
		lines = append(lines,
			layout.Rigid(layout.Spacer{Height: unit.Dp(12)}.Layout),
			layout.Rigid(material.Body1(b.th, fmt.Sprintf("Static status line %d", i+1)).Layout))
	}
	return layout.UniformInset(unit.Dp(12)).Layout(gtx, func(gtx layout.Context) layout.Dimensions {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx, lines...)
	})
}

// tabBar draws the four scene names; the current one is highlighted.
func (b *bench) tabBar(gtx layout.Context, phase int) layout.Dimensions {
	var children [4]layout.FlexChild
	for i := range children {
		children[i] = layout.Rigid(func(gtx layout.Context) layout.Dimensions {
			btn := material.Button(b.th, &b.tabs[i], phases[i])
			btn.CornerRadius = 0
			if i == phase {
				btn.Background, btn.Color = primary, white
			} else {
				btn.Background, btn.Color = surface, ink
			}
			return btn.Layout(gtx)
		})
	}
	return layout.Flex{}.Layout(gtx, children[:]...)
}

// timer ends phases when no frames are being drawn and asks for one frame
// each time the idle clock ticks, as the other apps' 100 ms timers do.
func (b *bench) timer(w *app.Window) {
	for range time.Tick(100 * time.Millisecond) {
		if b.manual {
			continue
		}
		now := time.Now()
		b.mu.Lock()
		before := b.tel.phase
		b.tel.advance(now)
		if b.tel.finished {
			b.tel.write()
			os.Exit(0)
		}
		redraw := b.tel.phase != before
		if !redraw && b.tel.phase == idlePhase {
			if s := b.tel.secondsInPhase(now); s != b.idleSecond {
				b.idleSecond = s
				redraw = true
			}
		}
		b.mu.Unlock()
		if redraw {
			w.Invalidate()
		}
	}
}

// frame lays out one frame and reports whether the scene wants the next one.
func (b *bench) frame(gtx layout.Context) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := gtx.Now
	var phase int
	if b.manual {
		for i := range b.tabs {
			if b.tabs[i].Clicked(gtx) {
				b.selected = i
			}
		}
		phase = b.selected
	} else {
		b.tel.frame(now)
		if b.tel.finished {
			b.tel.write()
			os.Exit(0)
		}
		phase = b.tel.phase
	}
	if phase != idlePhase {
		b.step(phase)
	}

	paint.Fill(gtx.Ops, background)
	layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(func(gtx layout.Context) layout.Dimensions { return b.tabBar(gtx, phase) }),
		layout.Flexed(1, func(gtx layout.Context) layout.Dimensions {
			switch phase {
			case 0:
				return b.dashboard(gtx)
			case 1:
				return b.grid(gtx)
			case 2:
				return b.churn(gtx)
			default:
				return b.idle(gtx, now)
			}
		}),
	)
	return phase != idlePhase
}

func main() {
	b := newBench()
	go func() {
		w := new(app.Window)
		w.Option(app.Title("uibench — Gio"), app.Size(unit.Dp(1280), unit.Dp(800)))
		go b.timer(w)
		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				if e.Err != nil {
					fmt.Fprintln(os.Stderr, e.Err)
					os.Exit(1)
				}
				os.Exit(0)
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				// Gio redraws on demand: an animated scene asks for its
				// next frame, like ImmyGo's ui.Invalidate.
				if b.frame(gtx) {
					gtx.Execute(op.InvalidateCmd{})
				}
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}
