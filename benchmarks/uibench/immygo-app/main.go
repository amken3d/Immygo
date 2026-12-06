// uibench — ImmyGo side. Mirrors gpui-app/src/main.rs scene for scene.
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

	"gioui.org/f32"
	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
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

var palette = [8]color.NRGBA{
	ui.Hex("0078d4"), ui.Hex("107c10"), ui.Hex("d83b01"), ui.Hex("5c2d91"),
	ui.Hex("008272"), ui.Hex("b4009e"), ui.Hex("8e562e"), ui.Hex("4a5459"),
}

// signal is a deterministic synthetic signal in [-1, 1]; same formula as
// the Rust app.
func signal(i int, t uint64) float32 {
	ft := float64(t)
	return float32(math.Sin(ft*0.05*(float64(i)+1))*0.6 + math.Sin(ft*0.013*(float64(i)+3))*0.4)
}

type bench struct {
	// mu guards tel: build() and the phase timer both touch it.
	mu     sync.Mutex
	tel    *telemetry
	manual bool
	tick   uint64

	// A/B switches, see README.
	continuous bool // BENCH_CONTINUOUS: redraw every refresh (old ui.Run behaviour)
	gridSlice  bool // BENCH_GRID_SLICE: scroll by re-slicing rows (old workaround)
	gioStroke  bool // BENCH_GIO_STROKE: draw charts with clip.Stroke, not ui.Polyline
	idleSecond int

	chart [charts][samples]float32
	head  int

	rows      [][]string
	scrollRow int

	cells [churnCols * churnRows]uint16
	lcg   uint32

	// Stateful widgets: built once, outside the build closure.
	tabs *ui.TabBarView
	grid *ui.DataGridView
}

func newBench() *bench {
	b := &bench{tel: newTelemetry(), manual: os.Getenv("BENCH_MANUAL") != "", lcg: 12345,
		continuous: os.Getenv("BENCH_CONTINUOUS") != "", gridSlice: os.Getenv("BENCH_GRID_SLICE") != "",
		gioStroke: os.Getenv("BENCH_GIO_STROKE") != ""}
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
	b.tabs = ui.TabBar(phases...)
	b.grid = ui.DataGrid(
		ui.Col("ID"), ui.Col("Axis"), ui.Col("Position"),
		ui.Col("Velocity"), ui.Col("Current"), ui.Col("Status"),
	).Striped(true).Rows(b.rows)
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
		// Scroll two rows per frame, as the GPUI app does with
		// scroll_to_item_strict. BENCH_GRID_SLICE keeps the old workaround
		// (sliding the row slice) for comparison.
		b.scrollRow = (b.scrollRow + 2) % scrollWrap
		if b.gridSlice {
			b.grid.Rows(b.rows[b.scrollRow:])
		} else {
			b.grid.ScrollToRow(b.scrollRow)
		}
	case 2:
		for range churnPerFrame {
			b.lcg = b.lcg*1664525 + 1013904223
			ix := int(b.lcg>>8) % len(b.cells)
			b.cells[ix] = uint16((b.lcg >> 16) % 1000)
		}
	}
}

func (b *bench) chartView(i int) ui.View {
	if !b.gioStroke {
		return ui.Polyline(samples, func(k int) (x, y float32) {
			v := b.chart[i][(b.head+k)%samples] // oldest first
			return float32(k) / float32(samples-1), 0.5 - 0.45*v
		}).Color(palette[i%8]).StrokeWidth(1.5).Height(150)
	}
	// BENCH_GIO_STROKE: the earlier version, stroking with Gio's clip.Stroke.
	return ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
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
		paint.FillShape(gtx.Ops, palette[i%8],
			clip.Stroke{Path: p.End(), Width: float32(gtx.Dp(1.5))}.Op())
		return layout.Dimensions{Size: image.Pt(int(w), int(h))}
	})
}

func (b *bench) dashboard() ui.View {
	chartRow := func(from, to int) ui.View {
		cards := make([]ui.View, 0, to-from)
		for i := from; i < to; i++ {
			cards = append(cards, ui.Flex(1, ui.Card(ui.VStack(
				ui.Text(fmt.Sprintf("Channel %d", i+1)).Caption(),
				b.chartView(i),
			).Spacing(4))))
		}
		return ui.HStack(cards...).Spacing(12)
	}
	readoutRow := func(from, to int) ui.View {
		cards := make([]ui.View, 0, to-from)
		for k := from; k < to; k++ {
			cards = append(cards, ui.Flex(1, ui.Card(ui.VStack(
				ui.Text(fmt.Sprintf("R%02d", k+1)).Caption(),
				ui.Text(fmt.Sprintf("%.3f", signal(k%charts, b.tick+uint64(k))*1000)).Subtitle(),
			).Spacing(2))))
		}
		return ui.HStack(cards...).Spacing(12)
	}
	return ui.VStack(
		chartRow(0, 4), chartRow(4, 8),
		readoutRow(0, 8), readoutRow(8, readouts),
	).Spacing(12).Padding(12)
}

func (b *bench) churn() ui.View {
	white := ui.RGB(255, 255, 255)
	rows := make([]ui.View, churnRows)
	for r := range rows {
		cells := make([]ui.View, churnCols)
		for c := range cells {
			v := b.cells[r*churnCols+c]
			cells[c] = ui.Text(strconv.Itoa(int(v))).Small().Color(white).
				Width(28).Height(18).Background(palette[v%8])
		}
		rows[r] = ui.HStack(cells...).Spacing(2)
	}
	return ui.VStack(rows...).Spacing(2).Padding(12)
}

func (b *bench) idle(now time.Time) ui.View {
	lines := []ui.View{
		ui.Text("Idle").Title(),
		ui.Text(fmt.Sprintf("Seconds in phase: %d", b.tel.secondsInPhase(now))),
	}
	for i := range 12 {
		lines = append(lines, ui.Text(fmt.Sprintf("Static status line %d", i+1)))
	}
	return ui.VStack(lines...).Spacing(12).Padding(12)
}

// timer mirrors the GPUI app's 100 ms timer: it ends phases when no frames
// are being drawn and asks for one frame each time the idle clock ticks.
func (b *bench) timer() {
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
			ui.Invalidate()
		}
	}
}

func (b *bench) build() ui.View {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	var phase int
	if b.manual {
		phase = b.tabs.Selected()
	} else {
		b.tel.frame(now)
		if b.tel.finished {
			b.tel.write()
			os.Exit(0)
		}
		phase = b.tel.phase
		b.tabs.SetSelected(phase)
	}
	if phase != idlePhase {
		b.step(phase)
		// ui.Run redraws on demand; an animated scene asks for its next
		// frame, like GPUI's request_animation_frame.
		ui.Invalidate()
	}

	var body ui.View
	switch phase {
	case 0:
		body = b.dashboard()
	case 1:
		body = b.grid
	case 2:
		body = b.churn()
	default:
		body = b.idle(now)
	}
	return ui.VStack(b.tabs, ui.Flex(1, body)).Spacing(0)
}

func main() {
	b := newBench()
	opts := []ui.Option{ui.Size(1280, 800)}
	if b.continuous {
		opts = append(opts, ui.ContinuousRedraw())
	}
	go b.timer()
	ui.Run("uibench — ImmyGo", b.build, opts...)
}
