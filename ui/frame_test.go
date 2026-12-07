package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui/internal/frame"
)

func stepCtx(ops *op.Ops) layout.Context {
	ops.Reset()
	return layout.Context{
		Ops:         ops,
		Now:         time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(400, 300)),
	}
}

func lightTheme() *theme.Theme { return theme.FluentLight() }

// stepCtxFor is a context for one layout at size, with its own ops.
func stepCtxFor(size image.Point) layout.Context {
	gtx := stepCtx(new(op.Ops))
	gtx.Constraints = layout.Constraints{Max: size}
	return gtx
}

func TestFrameStepRunsPostBeforeBuild(t *testing.T) {
	resetRedraw(t)
	var ops op.Ops
	var sched frameScheduler
	x, saw := 0, 0
	Post(func() { x = 1 })
	frameStep(stepCtx(&ops), lightTheme, func() View { saw = x; return Empty() }, &sched)
	if saw != 1 {
		t.Fatal("build ran before the posted function")
	}
}

func TestFrameStepAsksAgainAfterStateSet(t *testing.T) {
	resetRedraw(t)
	var ops op.Ops
	var sched frameScheduler
	s := NewState(0)
	set := true
	build := func() View {
		return ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
			if set { // as an event handler would, during layout
				set = false
				s.Set(1)
			}
			return layout.Dimensions{Size: image.Pt(10, 10)}
		})
	}
	if !frameStep(stepCtx(&ops), lightTheme, build, &sched) {
		t.Fatal("a frame that changed State did not ask for another")
	}
	// The frame that shows the change was asked for and changes nothing:
	// it ends the run. (A frame nobody asked for gets one settle frame.)
	if frameStep(stepCtx(&ops), lightTheme, build, &sched) {
		t.Fatal("the frame showing the change asked for another")
	}
}

// The theme is read after Post'ed functions run, so a theme switched from
// Post shows (and paints the background) in the same frame.
func TestFrameStepReadsThemeAfterPost(t *testing.T) {
	resetRedraw(t)
	var ops op.Ops
	var sched frameScheduler
	light, dark := theme.FluentLight(), theme.FluentDark()
	cur := light
	var used *theme.Theme
	Post(func() { cur = dark })
	frameStep(stepCtx(&ops), func() *theme.Theme { return cur }, func() View {
		return Themed(func(th *theme.Theme) View { used = th; return Empty() })
	}, &sched)
	if used != dark {
		t.Fatal("the frame used the theme from before the posted function")
	}
}

func TestCheckViewWaitsForLock(t *testing.T) {
	owner := new(int)
	if err := frame.Acquire(owner); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		CheckView(theme.FluentLight(), image.Pt(100, 100), 0, func() View { return Empty() })
		close(done)
	}()
	select {
	case <-done:
		t.Fatal("CheckView ran while another holder had the lock")
	case <-time.After(50 * time.Millisecond):
	}
	frame.Release(owner)
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("CheckView did not run after the lock was released")
	}
}

func TestAcquireTwiceBySameOwner(t *testing.T) {
	owner := new(int)
	if err := frame.Acquire(owner); err != nil {
		t.Fatal(err)
	}
	defer frame.Release(owner)
	if err := frame.Acquire(owner); err != frame.ErrHeld {
		t.Fatalf("second Acquire by the same owner: %v, want ErrHeld", err)
	}
}
