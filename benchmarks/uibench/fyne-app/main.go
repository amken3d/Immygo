// uibench — Fyne side. The same four scenes as immygo-app/main.go, written
// the way Fyne's documentation writes an app: containers and layouts,
// canvas objects changed and then refreshed, widget.Table for the grid,
// container.AppTabs for the tabs, and fyne.Animation for work done on
// every frame.
package main

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strconv"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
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
	surface = hex(0xffffff)
	stripe  = hex(0xf9f9f9)
	border  = hex(0xe0e0e0)
	ink     = hex(0x1b1b1f)
	white   = hex(0xffffff)
)

// signal is a deterministic synthetic signal in [-1, 1]; same formula as
// the other apps.
func signal(i int, t uint64) float32 {
	ft := float64(t)
	return float32(math.Sin(ft*0.05*(float64(i)+1))*0.6 + math.Sin(ft*0.013*(float64(i)+3))*0.4)
}

// lightTheme is Fyne's default theme held to its light variant, as the
// Slint app holds Slint to its light colour scheme, so text stays dark on a
// dark desktop.
type lightTheme struct{ fyne.Theme }

func (t lightTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	return t.Theme.Color(n, theme.VariantLight)
}

type bench struct {
	// mu guards tel and the scene state: the animation tick and the phase
	// timer both touch them.
	mu         sync.Mutex
	tel        *telemetry
	manual     bool
	tick       uint64
	idleSecond int
	shown      int // the scene on screen
	selected   int // the tab chosen by hand in BENCH_MANUAL mode

	chart [charts][samples]float32
	head  int

	rows      [][]string
	scrollRow int
	rowStride float32 // a table row's height plus the padding between rows

	cells   [churnCols * churnRows]uint16
	changed []int // cells changed since they were last drawn
	lcg     uint32

	tabs      *container.AppTabs
	anim      *fyne.Animation
	animating bool
	lines     [charts]*lineChart
	values    [readouts]*canvas.Text
	table     *widget.Table
	cellRects [churnCols * churnRows]*canvas.Rectangle
	cellTexts [churnCols * churnRows]*canvas.Text
	idleClock *widget.Label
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
			b.changed = append(b.changed, ix)
		}
	}
}

// lineChart is a custom widget: one canvas.Line per pair of samples,
// placed by its renderer. Fyne has no polyline or chart widget.
type lineChart struct {
	widget.BaseWidget
	b *bench
	i int
}

func newLineChart(b *bench, i int) *lineChart {
	c := &lineChart{b: b, i: i}
	c.ExtendBaseWidget(c)
	return c
}

func (c *lineChart) CreateRenderer() fyne.WidgetRenderer {
	r := &chartRenderer{c: c, lines: make([]*canvas.Line, samples-1), objs: make([]fyne.CanvasObject, samples-1)}
	for k := range r.lines {
		l := canvas.NewLine(palette[c.i%8])
		l.StrokeWidth = 1.5
		r.lines[k], r.objs[k] = l, l
	}
	return r
}

type chartRenderer struct {
	c     *lineChart
	lines []*canvas.Line
	objs  []fyne.CanvasObject
	size  fyne.Size
}

func (r *chartRenderer) Layout(s fyne.Size)           { r.size = s; r.place() }
func (r *chartRenderer) MinSize() fyne.Size           { return fyne.NewSize(10, 150) }
func (r *chartRenderer) Objects() []fyne.CanvasObject { return r.objs }
func (r *chartRenderer) Destroy()                     {}

// Refresh moves every segment to the newest samples and refreshes it.
func (r *chartRenderer) Refresh() {
	r.place()
	for _, l := range r.lines {
		l.Refresh()
	}
}

func (r *chartRenderer) place() {
	b, i := r.c.b, r.c.i
	w, h := r.size.Width, r.size.Height
	pt := func(k int) fyne.Position {
		v := b.chart[i][(b.head+k)%samples] // oldest first
		return fyne.NewPos(w*float32(k)/float32(samples-1), h*(0.5-0.45*v))
	}
	prev := pt(0)
	for k, l := range r.lines {
		next := pt(k + 1)
		l.Position1, l.Position2 = prev, next
		prev = next
	}
}

func caption(s string) *canvas.Text {
	t := canvas.NewText(s, ink)
	t.TextSize = 12
	return t
}

// card puts content on a white rounded rectangle with a border and 12 px
// padding.
func card(content fyne.CanvasObject) fyne.CanvasObject {
	bg := canvas.NewRectangle(surface)
	bg.CornerRadius = 8
	bg.StrokeColor, bg.StrokeWidth = border, 1
	return container.NewStack(bg, container.New(layout.NewCustomPaddedLayout(12, 12, 12, 12), content))
}

func (b *bench) dashboard() fyne.CanvasObject {
	chartRow := func(from int) fyne.CanvasObject {
		row := container.New(layout.NewGridLayoutWithColumns(4))
		for i := from; i < from+4; i++ {
			b.lines[i] = newLineChart(b, i)
			row.Add(card(container.New(layout.NewCustomPaddedVBoxLayout(4), caption(fmt.Sprintf("Channel %d", i+1)), b.lines[i])))
		}
		return row
	}
	readoutRow := func(from int) fyne.CanvasObject {
		row := container.New(layout.NewGridLayoutWithColumns(8))
		for k := from; k < from+8; k++ {
			v := canvas.NewText("", ink)
			v.TextSize = 16
			b.values[k] = v
			row.Add(card(container.New(layout.NewCustomPaddedVBoxLayout(2), caption(fmt.Sprintf("R%02d", k+1)), v)))
		}
		return row
	}
	body := container.New(layout.NewCustomPaddedVBoxLayout(12), chartRow(0), chartRow(4), readoutRow(0), readoutRow(8))
	b.updateDashboard()
	return container.New(layout.NewCustomPaddedLayout(12, 12, 12, 12), body)
}

func (b *bench) updateDashboard() {
	for k, v := range b.values {
		v.Text = fmt.Sprintf("%.3f", signal(k%charts, b.tick+uint64(k))*1000)
		v.Refresh()
	}
	for _, c := range b.lines {
		if c != nil {
			c.Refresh()
		}
	}
}

var columns = [6]string{"ID", "Axis", "Position", "Velocity", "Current", "Status"}

// tableCell is a cell's background, for the stripes, and its text.
func tableCell() fyne.CanvasObject {
	return container.NewStack(canvas.NewRectangle(surface), widget.NewLabel("Velocity 000.00"))
}

func (b *bench) grid() fyne.CanvasObject {
	t := widget.NewTableWithHeaders(
		func() (int, int) { return len(b.rows), len(columns) },
		tableCell,
		func(id widget.TableCellID, o fyne.CanvasObject) {
			c := o.(*fyne.Container)
			bg := c.Objects[0].(*canvas.Rectangle)
			if id.Row%2 == 1 {
				bg.FillColor = stripe
			} else {
				bg.FillColor = surface
			}
			bg.Refresh()
			c.Objects[1].(*widget.Label).SetText(b.rows[id.Row][id.Col])
		})
	t.ShowHeaderColumn = false
	t.CreateHeader = func() fyne.CanvasObject {
		l := widget.NewLabel("")
		l.TextStyle.Bold = true
		return l
	}
	t.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) { o.(*widget.Label).SetText(columns[id.Col]) }
	// Six equal columns across the window.
	pad := theme.Padding()
	for c := range columns {
		t.SetColumnWidth(c, (1280-24)/float32(len(columns))-pad)
	}
	b.rowStride = tableCell().MinSize().Height + pad
	b.table = t
	return container.New(layout.NewCustomPaddedLayout(0, 0, 12, 12), t)
}

func (b *bench) churn() fyne.CanvasObject {
	const cw, ch, gap, pad = 28, 18, 2, 12
	objs := make([]fyne.CanvasObject, 0, 2*len(b.cells))
	for ix := range b.cells {
		r, c := ix/churnCols, ix%churnCols
		pos := fyne.NewPos(pad+float32(c*(cw+gap)), pad+float32(r*(ch+gap)))
		size := fyne.NewSize(cw, ch)
		rect := canvas.NewRectangle(palette[b.cells[ix]%8])
		rect.Move(pos)
		rect.Resize(size)
		txt := canvas.NewText(strconv.Itoa(int(b.cells[ix])), white)
		txt.TextSize = 10
		txt.Alignment = fyne.TextAlignCenter
		txt.Move(pos)
		txt.Resize(size)
		b.cellRects[ix], b.cellTexts[ix] = rect, txt
		objs = append(objs, rect, txt)
	}
	return container.NewWithoutLayout(objs...)
}

// updateChurn changes only the cells changed since the last frame, 120 a
// frame, and refreshes those.
func (b *bench) updateChurn() {
	for _, ix := range b.changed {
		v := b.cells[ix]
		b.cellRects[ix].FillColor = palette[v%8]
		b.cellRects[ix].Refresh()
		b.cellTexts[ix].Text = strconv.Itoa(int(v))
		b.cellTexts[ix].Refresh()
	}
	b.changed = b.changed[:0]
}

func (b *bench) idle() fyne.CanvasObject {
	title := canvas.NewText("Idle", ink)
	title.TextSize = 24
	b.idleClock = widget.NewLabel("Seconds in phase: 0")
	box := container.New(layout.NewCustomPaddedVBoxLayout(0), title, b.idleClock)
	for i := range 12 {
		box.Add(widget.NewLabel(fmt.Sprintf("Static status line %d", i+1)))
	}
	return container.New(layout.NewCustomPaddedLayout(12, 12, 12, 12), box)
}

// update draws the current scene's state into its canvas objects.
func (b *bench) update(phase int, now time.Time) {
	switch phase {
	case 0:
		b.updateDashboard()
	case 1:
		b.table.ScrollToOffset(fyne.NewPos(0, float32(b.scrollRow)*b.rowStride))
	case 2:
		b.updateChurn()
	default:
		b.idleClock.SetText(fmt.Sprintf("Seconds in phase: %d", b.tel.secondsInPhase(now)))
	}
}

// show puts a scene on screen and runs the per-frame animation only while
// the scene is animated. Called on Fyne's main goroutine.
func (b *bench) show(phase int) {
	if phase != b.shown {
		b.shown = phase
		b.tabs.SelectIndex(phase)
	}
	if animate := phase != idlePhase; animate != b.animating {
		b.animating = animate
		if animate {
			b.anim.Start()
		} else {
			b.anim.Stop()
		}
	}
}

// onFrame runs once per frame while the animation runs: Fyne ticks
// animations immediately before it paints.
func (b *bench) onFrame(float32) {
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	phase := b.selected
	if !b.manual {
		b.tel.frame(now)
		if b.tel.finished {
			b.tel.write()
			os.Exit(0)
		}
		phase = b.tel.phase
	}
	b.show(phase)
	if phase != idlePhase {
		b.step(phase)
	}
	b.update(phase, now)
}

// timer ends phases when no frames are being drawn and changes the idle
// label once a second, as the other apps' 100 ms timers do. The idle
// scene's frames are the ones these label changes cause, so they are
// counted here.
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
		phase := b.tel.phase
		redraw := phase != before
		if phase == idlePhase {
			if s := b.tel.secondsInPhase(now); s != b.idleSecond || redraw {
				b.idleSecond = s
				b.tel.frame(now)
				redraw = true
			}
		}
		b.mu.Unlock()
		if redraw {
			fyne.Do(func() {
				b.mu.Lock()
				defer b.mu.Unlock()
				b.show(phase)
				if phase == idlePhase {
					b.update(phase, now)
				}
			})
		}
	}
}

func main() {
	b := newBench()
	a := app.New()
	a.Settings().SetTheme(lightTheme{theme.DefaultTheme()})
	w := a.NewWindow("uibench — Fyne")

	b.tabs = container.NewAppTabs(
		container.NewTabItem(phases[0], b.dashboard()),
		container.NewTabItem(phases[1], b.grid()),
		container.NewTabItem(phases[2], b.churn()),
		container.NewTabItem(phases[3], b.idle()),
	)
	b.tabs.OnSelected = func(*container.TabItem) {
		if b.manual {
			b.mu.Lock()
			b.selected = b.tabs.SelectedIndex()
			b.mu.Unlock()
		}
	}
	b.anim = fyne.NewAnimation(time.Second, b.onFrame)
	b.anim.RepeatCount = fyne.AnimationRepeatForever
	b.anim.Curve = fyne.AnimationLinear

	w.SetContent(b.tabs)
	w.Resize(fyne.NewSize(1280, 800))
	a.Lifecycle().SetOnStarted(func() {
		b.animating = true
		b.anim.Start()
	})
	go b.timer()
	w.ShowAndRun()
}
