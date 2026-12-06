package widget

import (
	"image"
	"image/color"
	"math"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/gpu/headless"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
)

// fakeClock is a frame clock for clipCache tests.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func countingCache(clock *fakeClock, builds *int) *clipCache[int] {
	return &clipCache[int]{
		build: func(int) clip.Op { *builds++; return clip.Op{} },
		now:   clock.now,
	}
}

// A screen that draws more distinct shapes per frame than one generation
// holds must not rebuild them every frame.
func TestClipCacheGrowsForLargeFrames(t *testing.T) {
	clock := &fakeClock{t: time.Now()}
	builds := 0
	c := countingCache(clock, &builds)
	const perFrame = 3000
	for frame := 0; frame < 5; frame++ {
		builds = 0
		for k := 0; k < perFrame; k++ {
			c.get(k)
		}
		clock.t = clock.t.Add(16 * time.Millisecond)
		if frame >= 2 && builds != 0 {
			t.Fatalf("frame %d rebuilt %d of %d shapes", frame, builds, perFrame)
		}
	}
	if c.limit > clipCacheMaxGeneration {
		t.Fatalf("generation grew to %d, past the cap %d", c.limit, clipCacheMaxGeneration)
	}
}

// Keys that change every frame (an animated resize) turn generations over
// every few frames and must not make the cache grow.
func TestClipCacheBoundedUnderChurn(t *testing.T) {
	clock := &fakeClock{t: time.Now()}
	builds := 0
	c := countingCache(clock, &builds)
	key := 0
	for frame := 0; frame < 2000; frame++ {
		for i := 0; i < 50; i++ {
			c.get(key)
			key++
		}
		clock.t = clock.t.Add(16 * time.Millisecond)
	}
	if c.limit != clipCacheGeneration {
		t.Fatalf("generation grew to %d under churn", c.limit)
	}
	if n := len(c.cur) + len(c.old); n > 2*clipCacheGeneration {
		t.Fatalf("cache holds %d entries, want at most %d", n, 2*clipCacheGeneration)
	}
}

func TestQuantizeStroke(t *testing.T) {
	seen := map[float32]bool{}
	for i := 0; i <= 100; i++ { // a 1px -> 2px focus animation
		seen[quantizeStroke(1+float32(i)/100)] = true
	}
	if len(seen) > 5 {
		t.Fatalf("animated stroke produced %d cache keys, want at most 5", len(seen))
	}
	if quantizeStroke(1.5) != 1.5 || quantizeStroke(1) != 1 {
		t.Fatal("common widths must be kept exactly")
	}
}

// Points along each arc segment must lie on the circle. With handles too
// long, rounded corners bulge outwards and a full-radius "circle" (a radio
// button) is drawn as a square.
func TestArcBezierStaysOnCircle(t *testing.T) {
	const r = 10
	for _, seg := range [][2]float64{{0, math.Pi / 2}, {math.Pi, 3 * math.Pi / 2}, {0, math.Pi / 6}} {
		a1, a2 := float32(seg[0]), float32(seg[1])
		start := f32.Pt(r*float32(math.Cos(seg[0])), r*float32(math.Sin(seg[0])))
		c1, c2, end := arcBezierPoints(0, 0, r, a1, a2)
		for _, tt := range []float32{0.25, 0.5, 0.75} {
			p := cubic(start, c1, c2, end, tt)
			dist := math.Hypot(float64(p.X), float64(p.Y))
			if math.Abs(dist-r)/r > 0.001 {
				t.Errorf("arc %.2f..%.2f at t=%.2f is %.4f from the centre, want %v", seg[0], seg[1], tt, dist, r)
			}
		}
	}
}

func cubic(p0, p1, p2, p3 f32.Point, t float32) f32.Point {
	u := 1 - t
	return p0.Mul(u * u * u).Add(p1.Mul(3 * u * u * t)).Add(p2.Mul(3 * u * t * t)).Add(p3.Mul(t * t * t))
}

// A stroked circle (radius = half the size) must not draw outside the
// circle. Zero-length straight sides in its path used to give the stroke a
// spur at the left.
func TestStrokedCircleHasNoSpur(t *testing.T) {
	const size, pad = 24, 8
	win, err := headless.NewWindow(size+2*pad, size+2*pad)
	if err != nil {
		t.Skipf("no headless GPU: %v", err)
	}
	defer win.Release()

	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(size+2*pad, size+2*pad))}
	paint.Fill(gtx.Ops, color.NRGBA{A: 0xFF})
	off := op.Offset(image.Pt(pad, pad)).Push(gtx.Ops)
	strokeRect(gtx, color.NRGBA{R: 0xFF, A: 0xFF}, image.Pt(size, size), size/2, 1.5)
	off.Pop()
	if err := win.Frame(&ops); err != nil {
		t.Fatal(err)
	}
	img := image.NewRGBA(image.Rect(0, 0, size+2*pad, size+2*pad))
	if err := win.Screenshot(img); err != nil {
		t.Fatal(err)
	}

	c := float64(pad + size/2)
	for y := range size + 2*pad {
		for x := range size + 2*pad {
			d := math.Hypot(float64(x)+0.5-c, float64(y)+0.5-c)
			if d > size/2+2.5 && img.RGBAAt(x, y).R > 0x20 {
				t.Errorf("ink at (%d,%d), %.1fpx from the centre of a %dpx circle", x, y, d, size)
			}
		}
	}
}
