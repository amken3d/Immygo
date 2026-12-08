// uibench — Shirei side. The same four scenes as immygo-app/main.go,
// written the way Shirei's tutorial and demos write an app: an
// immediate-mode frame function of Containers and Attrs, TabStrip and
// TabItem, VirtualListViewExt for the grid. Shirei has no vector drawing
// API, so each chart is stroked into an image (with golang.org/x/image/
// vector, which Shirei already uses) and shown with ImageViewAt, as
// Shirei's color-picker demo shows generated images.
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

	"golang.org/x/image/vector"

	. "go.hasen.dev/shirei"
	"go.hasen.dev/shirei/app"
	. "go.hasen.dev/shirei/widgets"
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

	// A chart's size in logical points: a quarter of the 1280-point window
	// less the padding, gaps and card borders around it.
	chartW, chartH = 279, 150
	colW           = 208 // a grid column
)

var hexPalette = [8]uint32{0x0078d4, 0x107c10, 0xd83b01, 0x5c2d91, 0x008272, 0xb4009e, 0x8e562e, 0x4a5459}

// The colours of ImmyGo's Fluent light theme, so the apps look alike.
// Shirei takes colours as HSLA.
var (
	palette    [8]Vec4
	background = hsla(0xf3f3f3)
	surface    = hsla(0xffffff)
	stripe     = hsla(0xf9f9f9)
	border     = hsla(0xe0e0e0)
	ink        = hsla(0x1b1b1f)
	white      = hsla(0xffffff)
)

func init() {
	for i, h := range hexPalette {
		palette[i] = hsla(h)
	}
}

// hsla converts 0xRRGGBB to Shirei's hue (0-360), saturation and
// lightness (0-100) and alpha (0-1).
func hsla(v uint32) Vec4 {
	r, g, b := float64(v>>16&0xff)/255, float64(v>>8&0xff)/255, float64(v&0xff)/255
	hi, lo := math.Max(r, math.Max(g, b)), math.Min(r, math.Min(g, b))
	l := (hi + lo) / 2
	var h, s float64
	if d := hi - lo; d > 0 {
		s = d / (1 - math.Abs(2*l-1))
		switch hi {
		case r:
			h = math.Mod((g-b)/d, 6)
		case g:
			h = (b-r)/d + 2
		default:
			h = (r-g)/d + 4
		}
		h *= 60
		if h < 0 {
			h += 360
		}
	}
	return Vec4{float32(h), float32(s * 100), float32(l * 100), 1}
}

// signal is a deterministic synthetic signal in [-1, 1]; same formula as
// the other apps.
func signal(i int, t uint64) float32 {
	ft := float64(t)
	return float32(math.Sin(ft*0.05*(float64(i)+1))*0.6 + math.Sin(ft*0.013*(float64(i)+3))*0.4)
}

// chartImage strokes one chart into an image. It alternates between two
// buffers: Shirei notices a new image only when its backing store changes.
type chartImage struct {
	buf  [2]*image.RGBA
	flip int
	ras  vector.Rasterizer
	ink  *image.Uniform
}

type bench struct {
	// mu guards tel and the scene state: the frame-start hook, the frame
	// function and the phase timer all touch them.
	mu         sync.Mutex
	tel        *telemetry
	manual     bool
	tick       uint64
	phase      int
	idleSecond int
	selected   int // the tab chosen by hand in BENCH_MANUAL mode

	chart  [charts][samples]float32
	head   int
	images [charts]chartImage
	ids    [charts]ImageId

	rows      [][]string
	scrollRow int

	cells [churnCols * churnRows]uint16
	lcg   uint32
}

var listKey = new(int)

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
	for i := range b.images {
		h := hexPalette[i%8]
		b.images[i].ink = image.NewUniform(color.RGBA{R: uint8(h >> 16), G: uint8(h >> 8), B: uint8(h), A: 0xff})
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
		b.drawCharts()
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

// drawCharts strokes every chart's 600 samples into its next buffer, 1.5
// points wide, one quad per segment, and registers it with UseImage.
func (b *bench) drawCharts() {
	scale := ActiveUI().Host.WindowScale
	if scale <= 0 {
		scale = 1
	}
	w, h := int(chartW*scale+0.5), int(chartH*scale+0.5)
	half := 0.75 * scale
	for i := range b.images {
		c := &b.images[i]
		img := c.buf[c.flip]
		if img == nil || img.Bounds().Dx() != w || img.Bounds().Dy() != h {
			img = image.NewRGBA(image.Rect(0, 0, w, h))
			c.buf[c.flip] = img
		}
		c.flip ^= 1
		for p := range img.Pix {
			img.Pix[p] = 0xff // the card's white
		}
		c.ras.Reset(w, h)
		pt := func(k int) (float32, float32) {
			v := b.chart[i][(b.head+k)%samples] // oldest first
			return float32(w) * float32(k) / float32(samples-1), float32(h) * (0.5 - 0.45*v)
		}
		x0, y0 := pt(0)
		for k := 1; k < samples; k++ {
			x1, y1 := pt(k)
			dx, dy := x1-x0, y1-y0
			if n := float32(math.Hypot(float64(dx), float64(dy))); n > 0 {
				nx, ny := -dy/n*half, dx/n*half
				c.ras.MoveTo(x0+nx, y0+ny)
				c.ras.LineTo(x1+nx, y1+ny)
				c.ras.LineTo(x1-nx, y1-ny)
				c.ras.LineTo(x0-nx, y0-ny)
				c.ras.ClosePath()
			}
			x0, y0 = x1, y1
		}
		c.ras.Draw(img, img.Bounds(), c.ink, image.Point{})
		b.ids[i] = UseImage("chart"+strconv.Itoa(i), img)
	}
}

func text(s string, size float32, c Vec4) { Label(s, FontSize(size), TextColorVec(c)) }

// card puts content on a white rounded rectangle with a border and 12
// point padding, as wide as its share of the row.
func card(content func()) {
	Container(Attrs(Grow(1), Pad(12), Gap(4), Corners(8), BorderWidth(1), BorderColorVec(border), BackgroundVec(surface)), content)
}

func (b *bench) dashboard() {
	Container(Attrs(Expand, Pad(12), Gap(12)), func() {
		for from := 0; from < charts; from += 4 {
			Container(Attrs(Row, Expand, Gap(12)), func() {
				for i := from; i < from+4; i++ {
					card(func() {
						text(fmt.Sprintf("Channel %d", i+1), 12, ink)
						if b.ids[i] != 0 {
							ImageViewAt(b.ids[i], Vec2{chartW, chartH})
						} else {
							Element(Attrs(FixSize(chartW, chartH)))
						}
					})
				}
			})
		}
		for from := 0; from < readouts; from += 8 {
			Container(Attrs(Row, Expand, Gap(12)), func() {
				for k := from; k < from+8; k++ {
					card(func() {
						text(fmt.Sprintf("R%02d", k+1), 12, ink)
						text(fmt.Sprintf("%.3f", signal(k%charts, b.tick+uint64(k))*1000), 16, ink)
					})
				}
			})
		}
	})
}

var columns = [6]string{"ID", "Axis", "Position", "Velocity", "Current", "Status"}

// gridRow lays out six columns of text on a background.
func gridRow(bg Vec4, cell func(c int) string, weight TextStyleFn) {
	Container(Attrs(Row, FixHeight(rowHeight), CrossMid, BackgroundVec(bg)), func() {
		for c := range columns {
			Container(Attrs(FixWidth(colW), Pad2(0, 8), Clip), func() {
				Label(cell(c), FontSize(13), TextColorVec(ink), weight)
			})
		}
	})
}

func (b *bench) grid() {
	Container(Attrs(Expand, Grow(1)), func() {
		gridRow(stripe, func(c int) string { return columns[c] }, FontWeight(WeightSemibold))
		// Re-posted every frame before the list is built, so it is taken
		// this frame, as Shirei's vlist-pin demo pins a row.
		VirtualListView_ScrollToIndex(listKey, b.scrollRow)
		VirtualListViewExt(listKey, VirtualListAttrs{
			ItemCount:  len(b.rows),
			ItemKey:    func(i int) any { return i },
			ItemHeight: func(int, f32) f32 { return rowHeight },
			ItemView: func(r int, _ f32) {
				bg := surface
				if r%2 == 1 {
					bg = stripe
				}
				gridRow(bg, func(c int) string { return b.rows[r][c] }, FontWeight(WeightNormal))
			},
		})
	})
}

type f32 = float32

func (b *bench) churn() {
	Container(Attrs(Pad(12), Gap(2)), func() {
		for r := range churnRows {
			Container(Attrs(Row, Gap(2)), func() {
				for c := range churnCols {
					v := b.cells[r*churnCols+c]
					Container(Attrs(FixSize(28, 18), Center, BackgroundVec(palette[v%8])), func() {
						text(strconv.Itoa(int(v)), 10, white)
					})
				}
			})
		}
	})
}

func (b *bench) idle(now time.Time) {
	Container(Attrs(Pad(12), Gap(12)), func() {
		text("Idle", 24, ink)
		text(fmt.Sprintf("Seconds in phase: %d", b.tel.secondsInPhase(now)), 14, ink)
		for i := range 12 {
			text(fmt.Sprintf("Static status line %d", i+1), 14, ink)
		}
	})
}

// frameStart runs once per frame, before the frame function's passes (it
// can run more than once a frame to settle layout): the frame is timed and
// the scene stepped here.
func (b *bench) frameStart() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.manual {
		b.phase = b.selected
	} else {
		b.tel.frame(time.Now())
		if b.tel.finished {
			b.tel.write()
			os.Exit(0)
		}
		b.phase = b.tel.phase
	}
	if b.phase != idlePhase {
		b.step(b.phase)
	}
}

func (b *bench) frame() {
	b.mu.Lock()
	defer b.mu.Unlock()
	phase := b.phase
	ModAttrs(Viewport, BackgroundVec(background))
	TabStrip(func() {
		for i, p := range phases {
			if TabItem(p, p, i == phase, nil) && b.manual {
				b.selected = i
			}
		}
	}, nil)
	Container(Attrs(Expand, Grow(1), Clip, NoAnimate), func() {
		switch phase {
		case 0:
			b.dashboard()
		case 1:
			b.grid()
		case 2:
			b.churn()
		default:
			b.idle(time.Now())
		}
	})
	if phase != idlePhase || b.manual {
		// Shirei draws a frame only when one is requested; an animated
		// scene asks for the next.
		RequestNextFrame()
	}
}

// timer ends phases when no frames are being drawn and asks for one frame
// each time the idle clock ticks, as the other apps' 100 ms timers do.
// RequestNextFrame is safe from any goroutine.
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
			RequestNextFrame()
		}
	}
}

func main() {
	b := newBench()
	app.SetupWindow("uibench — Shirei", 1280, 800)
	RegisterFrameStart(b.frameStart)
	go b.timer()
	app.Run(b.frame)
}
