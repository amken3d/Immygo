package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/input"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

func resetTaps(t *testing.T) {
	t.Helper()
	tapStates.lastFrame = tapFrame{}
	tapStates.frame = 0
	tapStates.counts = nil
	tapStates.entries = nil
}

// tapFrameCtx returns a context for one frame as Run would start it:
// the frame counter advances, and the clock reads now.
func tapFrameCtx(now time.Time) layout.Context {
	redraw.frames.Add(1)
	return layout.Context{Now: now}
}

func TestTapStatePersistsAcrossFrames(t *testing.T) {
	resetTaps(t)
	t0 := time.Now()
	a := tapState(tapFrameCtx(t0), 1)
	b := tapState(tapFrameCtx(t0.Add(16*time.Millisecond)), 1)
	if a != b {
		t.Fatal("a tap's state changed between frames")
	}
}

// Two frames can carry the same timestamp. The second must still be seen
// as a new frame, or its taps are numbered on from the first frame's and
// all lose their state.
func TestTapStateSurvivesFramesWithEqualTimestamps(t *testing.T) {
	resetTaps(t)
	now := time.Now()
	a := tapState(tapFrameCtx(now), 1)
	b := tapState(tapFrameCtx(now), 1)
	if a != b {
		t.Fatal("tap state was lost in a frame with the same timestamp as the previous one")
	}
}

// Outside Run (no frame counter) the clock still separates frames.
func TestTapStateWithoutRunUsesClock(t *testing.T) {
	resetTaps(t)
	t0 := time.Now()
	a := tapState(layout.Context{Now: t0}, 1)
	b := tapState(layout.Context{Now: t0.Add(time.Millisecond)}, 1)
	if a != b {
		t.Fatal("a tap's state changed between frames")
	}
}

func TestTapStateRepeatedCallSite(t *testing.T) {
	resetTaps(t)
	t0 := time.Now()
	gtx := tapFrameCtx(t0)
	a1, a2 := tapState(gtx, 1), tapState(gtx, 1) // e.g. rows built in a loop
	if a1 == a2 {
		t.Fatal("two taps from one call site in one frame share state")
	}
	gtx = tapFrameCtx(t0.Add(16 * time.Millisecond))
	b1, b2 := tapState(gtx, 1), tapState(gtx, 1)
	if a1 != b1 || a2 != b2 {
		t.Fatal("taps from a repeated call site did not keep their state in order")
	}
}

func TestTapStateDropsTapsNotLaidOut(t *testing.T) {
	resetTaps(t)
	t0 := time.Now()
	gtx := tapFrameCtx(t0)
	tapState(gtx, 1)
	tapState(gtx, 2)
	tapState(tapFrameCtx(t0.Add(16*time.Millisecond)), 1) // tap 2 is gone
	tapState(tapFrameCtx(t0.Add(32*time.Millisecond)), 1)
	if n := len(tapStates.entries); n != 1 {
		t.Fatalf("%d tap states kept, want 1", n)
	}
}

func TestTapStateWithoutClock(t *testing.T) {
	resetTaps(t)
	if tapState(layout.Context{}, 1) == tapState(layout.Context{}, 1) {
		t.Fatal("without a frame clock each call should get fresh state")
	}
}

func onTapSite(fn func()) uintptr {
	box := ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		return layout.Dimensions{Size: image.Pt(50, 50)}
	})
	s := Style(box).OnTap(fn)
	return s.mods[len(s.mods)-1].(*tapMod).site
}

func TestOnTapCallSites(t *testing.T) {
	var sites []uintptr
	for i := 0; i < 2; i++ {
		sites = append(sites, onTapSite(nil))
	}
	other := Style(Spacer()).OnTap(nil).mods[0].(*tapMod).site
	if sites[0] != sites[1] {
		t.Error("the same OnTap call site gave different keys")
	}
	if other == sites[0] {
		t.Error("different OnTap call sites gave the same key")
	}
}

// A click is a press in one frame and a release in a later one. The view
// tree, OnTap included, is rebuilt for every frame, and every frame here
// carries the same timestamp.
func TestOnTapClickAcrossRebuiltFrames(t *testing.T) {
	resetTaps(t)
	resetRedraw(t)
	th := theme.FluentLight()
	var r input.Router
	ops := new(op.Ops)
	now := time.Now()
	clicks := 0

	build := func() View {
		return Style(ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
			return layout.Dimensions{Size: image.Pt(100, 40)}
		})).OnTap(func() { clicks++ })
	}
	frame := func() {
		ops.Reset()
		redraw.frames.Add(1) // what sched.begin does under Run
		gtx := layout.Context{
			Ops:         ops,
			Now:         now,
			Source:      r.Source(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Exact(image.Pt(400, 300)),
		}
		gtx.Constraints.Min = image.Point{}
		build().layout(gtx, th)
		r.Frame(ops)
	}

	frame()
	r.Queue(pointer.Event{Kind: pointer.Press, Source: pointer.Mouse, Buttons: pointer.ButtonPrimary, Position: f32.Pt(20, 20)})
	frame()
	r.Queue(pointer.Event{Kind: pointer.Release, Source: pointer.Mouse, Position: f32.Pt(20, 20)})
	frame()
	if clicks != 1 {
		t.Fatalf("OnTap fired %d times, want 1", clicks)
	}
}
