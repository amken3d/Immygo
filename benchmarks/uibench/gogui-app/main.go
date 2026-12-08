// uibench — go-gui side. The same four scenes as immygo-app/main.go,
// written the way go-gui's examples write an app: a view function that
// returns a fresh tree every frame (go-gui is immediate mode), Row and
// Column containers, TabControl, VirtualList for the grid and DrawCanvas
// for the charts.
package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/go-gui-org/go-gui/gui"
	"github.com/go-gui-org/go-gui/gui/backend"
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
	rowHeight     = 28
)

var (
	palette = [8]gui.Color{
		gui.Hex(0x0078d4), gui.Hex(0x107c10), gui.Hex(0xd83b01), gui.Hex(0x5c2d91),
		gui.Hex(0x008272), gui.Hex(0xb4009e), gui.Hex(0x8e562e), gui.Hex(0x4a5459),
	}
	// The colours of ImmyGo's Fluent light theme, so the apps look alike.
	background = gui.Hex(0xf3f3f3)
	surface    = gui.Hex(0xffffff)
	stripe     = gui.Hex(0xf9f9f9)
	border     = gui.Hex(0xe0e0e0)
	ink        = gui.Hex(0x1b1b1f)
	white      = gui.Hex(0xffffff)
)

// signal is a deterministic synthetic signal in [-1, 1]; same formula as
// the other apps.
func signal(i int, t uint64) float32 {
	ft := float64(t)
	return float32(math.Sin(ft*0.05*(float64(i)+1))*0.6 + math.Sin(ft*0.013*(float64(i)+3))*0.4)
}

type bench struct {
	// mu guards tel and the scene state: the view and the phase timer
	// both touch them.
	mu         sync.Mutex
	tel        *telemetry
	manual     bool
	tick       uint64
	idleSecond int
	selected   string // the tab chosen by hand in BENCH_MANUAL mode
	frameSeen  uint64 // the go-gui frame the view last ran in
	phase      int    // the scene shown in that frame

	chart [charts][samples]float32
	head  int
	pts   [charts][]float32 // the polyline buffers, reused every frame

	rows      [][]string
	scrollRow int

	cells [churnCols * churnRows]uint16
	lcg   uint32
}

func newBench() *bench {
	b := &bench{tel: newTelemetry(), manual: os.Getenv("BENCH_MANUAL") != "", lcg: 12345, selected: phases[0]}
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
	for i := range b.pts {
		b.pts[i] = make([]float32, 2*samples)
	}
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
		b.scrollRow = (b.scrollRow + 2) % scrollWrap
	case 2:
		for range churnPerFrame {
			b.lcg = b.lcg*1664525 + 1013904223
			ix := int(b.lcg>>8) % len(b.cells)
			b.cells[ix] = uint16((b.lcg >> 16) % 1000)
		}
	}
}

func style(size float32, c gui.Color) gui.TextStyle {
	s := gui.CurrentTheme().TextStyleBody
	s.Size, s.Color = size, c
	return s
}

// card puts content on a white rounded rectangle with a border and 12 px
// padding, as wide as its share of the row.
func card(content ...gui.View) gui.View {
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFit, Color: surface, ColorBorder: border, SizeBorder: gui.BorderPx(1),
		Radius: gui.RadiusPx(8), Padding: gui.PadAll(12), Spacing: gui.SpacingPx(4), Content: content,
	})
}

func row(content ...gui.View) gui.View {
	return gui.Row(gui.ContainerCfg{Sizing: gui.FillFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(12), Content: content})
}

// chart is a DrawCanvas whose Version changes every frame, so go-gui runs
// OnDraw again; the line is one dc.Polyline, as in go-gui's draw_canvas
// example.
func (b *bench) chartView(i int) gui.View {
	return gui.DrawCanvas(gui.DrawCanvasCfg{
		ID: "chart" + strconv.Itoa(i), Sizing: gui.FillFixed, Height: 150, Version: b.tick,
		OnDraw: func(dc *gui.DrawContext) {
			pts := b.pts[i]
			for k := range samples {
				v := b.chart[i][(b.head+k)%samples] // oldest first
				pts[2*k] = dc.Width * float32(k) / float32(samples-1)
				pts[2*k+1] = dc.Height * (0.5 - 0.45*v)
			}
			dc.Polyline(pts, palette[i%8], 1.5)
		},
	})
}

func (b *bench) dashboard() gui.View {
	chartRow := func(from int) gui.View {
		cards := make([]gui.View, 0, 4)
		for i := from; i < from+4; i++ {
			cards = append(cards, card(gui.Label(fmt.Sprintf("Channel %d", i+1), style(12, ink)), b.chartView(i)))
		}
		return row(cards...)
	}
	readoutRow := func(from int) gui.View {
		cards := make([]gui.View, 0, 8)
		for k := from; k < from+8; k++ {
			cards = append(cards, card(
				gui.Label(fmt.Sprintf("R%02d", k+1), style(12, ink)),
				gui.Label(fmt.Sprintf("%.3f", signal(k%charts, b.tick+uint64(k))*1000), style(16, ink)),
			))
		}
		return row(cards...)
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.PadAll(12), Spacing: gui.SpacingPx(12),
		Content: []gui.View{chartRow(0), chartRow(4), readoutRow(0), readoutRow(8)},
	})
}

var columns = [6]string{"ID", "Axis", "Position", "Velocity", "Current", "Status"}

// gridRow lays out six equal columns of text on a background.
func gridRow(bg gui.Color, cell func(c int) string, s gui.TextStyle) gui.View {
	cells := make([]gui.View, len(columns))
	for c := range cells {
		cells[c] = gui.Row(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.NewPadding(6, 8, 6, 8), Clip: true,
			Content: []gui.View{gui.Label(cell(c), s)}})
	}
	return gui.Row(gui.ContainerCfg{Sizing: gui.FillFixed, Height: rowHeight, Color: bg, Padding: gui.NoPadding,
		Spacing: gui.SpacingPx(0), Content: cells})
}

func (b *bench) grid() gui.View {
	body := style(13, ink)
	head := body.Bold()
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: []gui.View{
			gridRow(stripe, func(c int) string { return columns[c] }, head),
			gui.VirtualList(gui.VirtualListCfg{
				ID: "grid", ItemCount: len(b.rows), Sizing: gui.FillFill,
				ItemHeight: func(int, float32) float32 { return rowHeight },
				ItemView: func(r int, _ float32) gui.View {
					bg := surface
					if r%2 == 1 {
						bg = stripe
					}
					return gridRow(bg, func(c int) string { return b.rows[r][c] }, body)
				},
			}),
		},
	})
}

func (b *bench) churn() gui.View {
	s := style(10, white)
	rows := make([]gui.View, churnRows)
	for r := range rows {
		cells := make([]gui.View, churnCols)
		for c := range cells {
			v := b.cells[r*churnCols+c]
			cells[c] = gui.Row(gui.ContainerCfg{
				Sizing: gui.FixedFixed, Width: 28, Height: 18, Color: palette[v%8], Padding: gui.NoPadding,
				Radius: gui.NoRadius, SizeBorder: gui.NoBorder,
				HAlign: gui.HAlignCenter, VAlign: gui.VAlignMiddle,
				Content: []gui.View{gui.Label(strconv.Itoa(int(v)), s)},
			})
		}
		rows[r] = gui.Row(gui.ContainerCfg{Sizing: gui.FitFit, Padding: gui.NoPadding, Spacing: gui.SpacingPx(2), Content: cells})
	}
	return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.PadAll(12), Spacing: gui.SpacingPx(2), Content: rows})
}

func (b *bench) idle(now time.Time) gui.View {
	s := style(14, ink)
	lines := []gui.View{
		gui.Label("Idle", style(24, ink)),
		gui.Label(fmt.Sprintf("Seconds in phase: %d", b.tel.secondsInPhase(now)), s),
	}
	for i := range 12 {
		lines = append(lines, gui.Label(fmt.Sprintf("Static status line %d", i+1), s))
	}
	return gui.Column(gui.ContainerCfg{Sizing: gui.FillFill, Padding: gui.PadAll(12), Spacing: gui.SpacingPx(12), Content: lines})
}

// timer ends phases when no frames are being drawn and asks for one frame
// each time the idle clock ticks, as the other apps' 100 ms timers do.
// InvalidateLayout is safe from any goroutine.
func (b *bench) timer(w *gui.Window) {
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
			w.InvalidateLayout()
		}
	}
}

// view builds the tree. go-gui runs it at the start of a frame, and can
// run it a second time in the same frame (FrameFn's second pass), so the
// frame is timed and the scene stepped only on the first call of each
// frame, keyed on w.FrameCount.
func (b *bench) view(w *gui.Window) gui.View {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	if fc := w.FrameCount(); fc != b.frameSeen {
		b.frameSeen = fc
		if b.manual {
			for i, p := range phases {
				if p == b.selected {
					b.phase = i
				}
			}
		} else {
			b.tel.frame(now)
			if b.tel.finished {
				b.tel.write()
				os.Exit(0)
			}
			b.phase = b.tel.phase
		}
		if b.phase != idlePhase {
			b.step(b.phase)
			// go-gui's loop sleeps until something asks for a frame; an
			// animated scene asks for the next one. Calling
			// InvalidateLayout here, during the view, would make this
			// same frame run the view a second time; a queued command
			// runs at the start of the next frame instead. The grid
			// scrolls there too, two rows per frame, with ScrollToIndex
			// (it puts the row at the top, and invalidates the layout
			// itself), as go-gui's virtual_list example scrolls.
			phase, row := b.phase, b.scrollRow
			w.QueueCommand(func(w *gui.Window) {
				if phase == 1 {
					w.ScrollToIndex("grid", row)
				}
				w.InvalidateLayout()
			})
		}
	}
	phase := b.phase

	var body gui.View
	switch phase {
	case 0:
		body = b.dashboard()
	case 1:
		body = b.grid()
	case 2:
		body = b.churn()
	default:
		body = b.idle(now)
	}
	// Only the selected tab gets content; the others are not built.
	items := make([]gui.TabItemCfg, len(phases))
	for i, p := range phases {
		var content []gui.View
		if i == phase {
			content = []gui.View{body}
		}
		items[i] = gui.NewTabItem(p, p, content)
	}
	return gui.Column(gui.ContainerCfg{
		Sizing: gui.FillFill, Color: background, Padding: gui.NoPadding, Spacing: gui.SpacingPx(0),
		Content: []gui.View{gui.TabControl(gui.TabControlCfg{
			Selected: phases[phase], Items: items, Padding: gui.NoPadding, PaddingContent: gui.NoPadding,
			OnSelect: func(id string, _ gui.EventCtx) {
				b.mu.Lock()
				b.selected = id
				b.mu.Unlock()
			},
		})},
	})
}

func main() {
	// On X11, go-gui asks EGL for its default display and, if that fails,
	// falls back to its CPU renderer without trying the X11 platform
	// display. On some Mesa setups (ours: Radeon RX 6600, Mesa 25.3) only
	// the X11 platform reaches the GPU, so ask Mesa for it.
	if os.Getenv("WAYLAND_DISPLAY") == "" && os.Getenv("EGL_PLATFORM") == "" {
		os.Setenv("EGL_PLATFORM", "x11")
	}
	b := newBench()
	gui.SetTheme(gui.ThemeLight)
	w := gui.NewWindow(gui.WindowCfg{
		State: b, Title: "uibench — go-gui", Width: 1280, Height: 800, BgColor: background,
		OnInit: func(w *gui.Window) {
			w.SetView(b.view)
			go b.timer(w)
		},
	})
	backend.Run(w)
}
