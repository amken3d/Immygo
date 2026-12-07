package ui

import (
	"bytes"
	"image"
	"strings"
	"sync/atomic"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui/internal/frame"
)

// CheckView lays out the view that build returns for a number of frames,
// with the IMMYGO_DEBUG checks switched on, and returns the warnings they
// print: a stateful widget (an Input, Toggle, Slider, Dropdown, DataGrid,
// Dialog and the like; not Navigator or Confirm) created inside build, or
// build changing a State on every frame. It needs no window or GPU, so it
// belongs in a test:
//
//	func TestNoWarnings(t *testing.T) {
//		build, ref := New()
//		if w := ui.CheckView(ref.Get(), image.Pt(800, 600), 0, build); len(w) > 0 {
//			t.Fatal(w)
//		}
//	}
//
// size is in pixels at one pixel per dp. frames below 31 (including 0) is
// raised to 31, because the State check needs 30 frames in a row.
//
// CheckView uses package-wide frame state while it runs. Calls from
// parallel tests wait for each other (and for ui/uitest Apps); do not call
// it while Run is drawing, or from a test that holds a uitest App.
func CheckView(th *theme.Theme, size image.Point, frames int, build func() View) []string {
	if frames < buildWarnFrames+1 {
		frames = buildWarnFrames + 1
	}
	owner := new(byte)
	frame.Acquire(owner) // a fresh owner never gets ErrHeld
	defer frame.Release(owner)
	var buf bytes.Buffer
	defer startChecks(&buf)()

	var ops op.Ops
	for i := 0; i < frames; i++ {
		ops.Reset()
		gtx := layout.Context{
			Ops:         &ops,
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(size),
			Now:         time.Now(),
		}
		beginBuild()
		v := build()
		endBuild()
		Layout(gtx, th, v)
		debugCheckLifecycle()
	}
	return splitWarnings(buf.String())
}

// checkingView is true while CheckView runs. It switches the checks on
// like IMMYGO_DEBUG does, but atomically: goroutines the app started may be
// calling State.Set, which reads it.
var checkingView atomic.Bool

// debugChecksOn reports whether the IMMYGO_DEBUG checks run.
func debugChecksOn() bool { return debugEnabled || checkingView.Load() }

// resetDebugChecks clears the detectors' counters, so each CheckView starts
// as a fresh app would.
func resetDebugChecks() {
	statefulCtorThisFrame.Store(0)
	statefulLifecycleFrame.Store(0)
	statefulLifecycleWarned.Store(false)
	buildWarn.mu.Lock()
	buildWarn.hit, buildWarn.site, buildWarn.streak, buildWarn.reported = false, "", 0, nil
	buildWarn.mu.Unlock()
}

// splitWarnings cuts the detectors' output into one string per warning;
// each starts with "[IMMYGO_DEBUG]".
func splitWarnings(out string) []string {
	var ws []string
	for _, part := range strings.Split(out, "[IMMYGO_DEBUG]") {
		if part = strings.TrimSpace(part); part != "" {
			ws = append(ws, "[IMMYGO_DEBUG] "+part)
		}
	}
	return ws
}
