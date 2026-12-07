package ui

import (
	"image"
	"io"

	"gioui.org/layout"
	"gioui.org/op/clip"
	"gioui.org/op/paint"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui/internal/frame"
)

// frameStep runs one frame of an app: it starts the frame (running Post'ed
// functions), paints the theme's background, builds and lays out the view
// tree, runs the debug checks, and reports whether another frame is
// needed. Run and ui/uitest both draw through it.
//
// th is called after the frame has started, so a theme change made by a
// Post'ed function shows in this frame.
func frameStep(gtx layout.Context, th func() *theme.Theme, build func() View, sched *frameScheduler) (again bool) {
	// Start the frame before reading any app state, the theme included:
	// begin consumes pending redraw requests, so a change made after it is
	// guaranteed another frame.
	sched.begin()
	t := th()

	rect := clip.Rect(image.Rectangle{Max: gtx.Constraints.Max})
	bg := rect.Push(gtx.Ops)
	paint.ColorOp{Color: t.Palette.Background}.Add(gtx.Ops)
	paint.PaintOp{}.Add(gtx.Ops)
	bg.Pop()

	beginBuild()
	view := build()
	endBuild()
	if view != nil {
		layoutRoot(gtx, t, view)
	}

	debugFlushFrame()
	debugCheckLifecycle()
	return sched.finish(sched.observePointer(gtx))
}

// testSched is the frame scheduler for frames run through frame.Step.
var testSched = new(frameScheduler)

func init() {
	frame.Step = func(gtx layout.Context, th *theme.Theme, build any) bool {
		return frameStep(gtx, func() *theme.Theme { return th }, build.(func() View), testSched)
	}
	frame.Reset = resetFrameState
	frame.Checks = startChecks
}

// resetFrameState puts the package's frame state back to that of a
// program that has not drawn a frame.
func resetFrameState() {
	scope = siteScope{}
	overlays.active, overlays.draw = false, nil
	redraw.window.Store(nil)
	redraw.pending.Store(false)
	redraw.inFrame.Store(false)
	posted.mu.Lock()
	posted.fns = nil
	posted.mu.Unlock()
	tapStates.reset()
	scrollStates.reset()
	tooltipStates.reset()
	buttonStates.reset()
	resetDebugChecks()
	testSched = new(frameScheduler)
}

// startChecks turns the debug checks on, writing their warnings to out,
// until stop is called.
func startChecks(out io.Writer) (stop func()) {
	oldOut := buildWarnOut
	buildWarnOut = out
	checkingView.Store(true)
	resetDebugChecks()
	return func() {
		checkingView.Store(false)
		buildWarnOut = oldOut
		resetDebugChecks()
	}
}
