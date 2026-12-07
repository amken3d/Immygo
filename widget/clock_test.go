package widget

import (
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

// Widgets animate on the frame time (gtx.Now), never the wall clock, so a
// test can move time forward without sleeping.
func TestWidgetsDoNotReadTheWallClock(t *testing.T) {
	for _, hit := range wallClockReads(t, ".", nil) {
		t.Error(hit)
	}
}

func snackbarFrame(s *Snackbar, now time.Time) {
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Now:         now,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image800x600),
	}
	s.Layout(gtx, theme.FluentLight())
}

func TestSnackbarDismissesOnFrameClock(t *testing.T) {
	t0 := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	s := NewSnackbar()
	s.Show("x") // 3 seconds
	snackbarFrame(s, t0)
	snackbarFrame(s, t0.Add(2*time.Second))
	if n := len(s.entries); n != 1 {
		t.Fatalf("2s into a 3s snackbar: %d entries, want 1", n)
	}
	snackbarFrame(s, t0.Add(4*time.Second))         // timed out: slides out
	snackbarFrame(s, t0.Add(4500*time.Millisecond)) // slide-out done
	if n := len(s.entries); n != 0 {
		t.Errorf("after the timeout and slide-out: %d entries, want 0", n)
	}
}
