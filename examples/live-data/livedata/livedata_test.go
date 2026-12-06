package livedata

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/ui"
)

func TestCommas(t *testing.T) {
	for n, want := range map[int]string{0: "0", 999: "999", 1000: "1,000", 100000: "100,000", 1234567: "1,234,567"} {
		if got := commas(n); got != want {
			t.Errorf("commas(%d) = %q, want %q", n, got, want)
		}
	}
}

// New's view lays out offscreen without ui.Run and fills the space it is given.
func TestNewLaysOut(t *testing.T) {
	build, th := New()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(960, 540)), Now: time.Now()}
	if d := ui.Layout(gtx, th, build()); d.Size != image.Pt(960, 540) {
		t.Fatalf("size = %v, want 960x540", d.Size)
	}
}
