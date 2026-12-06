package signal

import (
	"image"
	"math"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/ui"
)

func TestWaveStaysWithinAmplitude(t *testing.T) {
	for _, amp := range []float64{0, 0.3, 1} {
		for x := 0.0; x <= 1; x += 0.01 {
			if v := wave(5, amp, 1.7, x); math.Abs(v) > amp+1e-9 {
				t.Fatalf("wave(5, %v, 1.7, %v) = %v, outside ±%v", amp, x, v, amp)
			}
		}
	}
	if wave(3, 0.8, 0, 0.1) == wave(3, 0.8, 0.5, 0.1) {
		t.Error("the wave does not move with time")
	}
}

func TestThemes(t *testing.T) {
	if len(themes) != 10 {
		t.Errorf("%d themes, want 10", len(themes))
	}
	for _, th := range themes {
		if th.name == "" || th.new() == nil {
			t.Errorf("theme %q is incomplete", th.name)
		}
	}
}

// New's view lays out offscreen and fills the space it is given.
func TestNewLaysOut(t *testing.T) {
	build, ref := New()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(960, 600)), Now: time.Now()}
	if d := ui.Layout(gtx, ref.Get(), build()); d.Size != image.Pt(960, 600) {
		t.Fatalf("size = %v, want 960x600", d.Size)
	}
}
