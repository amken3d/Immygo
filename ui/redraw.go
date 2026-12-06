package ui

import (
	"fmt"
	"image"
	"os"
	"sync/atomic"
	"time"

	"gioui.org/app"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
)

// redraw coordinates on-demand frames for the window opened by Run.
//
// Run draws a frame only when something asks for one: user input, a
// widget animation, State.Set / ThemeRef.Set, or an explicit Invalidate.
var redraw struct {
	window atomic.Pointer[app.Window]
	// pending is set by Invalidate and cleared when a frame starts, so
	// "pending" always means "a frame must start after this request".
	pending atomic.Bool
	// inFrame is true from the start of a frame until the loop's
	// end-of-frame check of pending.
	inFrame atomic.Bool
	kicking atomic.Bool
	// frames counts frames drawn, for IMMYGO_FRAMESTATS.
	frames atomic.Int64
}

// startFrameStats prints the number of frames drawn each second to stderr
// when IMMYGO_FRAMESTATS=1. An idle app should report 0.
func startFrameStats() {
	if os.Getenv("IMMYGO_FRAMESTATS") != "1" {
		return
	}
	go func() {
		var last int64
		for range time.Tick(time.Second) {
			n := redraw.frames.Load()
			fmt.Fprintf(os.Stderr, "[immygo] frames/s=%d\n", n-last)
			last = n
		}
	}()
}

// Invalidate requests a new frame. It is safe to call from any goroutine
// and before the window exists.
//
// State.Set, State.Update, ThemeRefValue.Set and Post call it for you.
// Call it yourself when the build function animates on its own (call it
// from build() for as long as the animation runs), or after changing data
// that you guard with your own lock. To hand a goroutine's result to the
// build function, use Post, which also runs the change on the UI goroutine
// so the build function never reads it half-written:
//
//	go func() {
//	    rows := loadRows()
//	    ui.Post(func() { tableRows = rows }) // plain variable read by build()
//	}()
func Invalidate() {
	redraw.pending.Store(true)
	if redraw.inFrame.Load() {
		// The frame loop checks pending after clearing inFrame, so it
		// is guaranteed to see this request.
		return
	}
	w := redraw.window.Load()
	if w == nil {
		return
	}
	w.Invalidate()
	// Insurance: if a platform backend coalesces this Invalidate with a
	// frame that has already read the app's state, the request would be
	// lost. Retry until a frame has started after this request. (On X11
	// this was never observed to be needed.)
	if redraw.kicking.CompareAndSwap(false, true) {
		go kickRedraw(w)
	}
}

// invalidater is the part of *app.Window that kickRedraw uses.
type invalidater interface{ Invalidate() }

// kickGiveUp is how long kickRedraw keeps retrying while no frame starts.
// A hidden or minimized window draws no frames, and retrying until it is
// shown again would wake the process for nothing; the request stays
// pending, and the frame drawn when the window reappears consumes it.
var kickGiveUp = time.Second

func kickRedraw(w invalidater) {
	delay := 2 * time.Millisecond
	var waited time.Duration
	for {
		time.Sleep(delay)
		waited += delay
		if !redraw.pending.Load() || waited >= kickGiveUp {
			redraw.kicking.Store(false)
			// A request may have arrived between the load and the store.
			if !redraw.pending.Load() || waited >= kickGiveUp || !redraw.kicking.CompareAndSwap(false, true) {
				return
			}
		}
		w.Invalidate()
		if delay < 64*time.Millisecond {
			delay *= 2
		}
	}
}

// ContinuousRedraw makes Run draw a frame on every display refresh, as
// ImmyGo did before redraw-on-demand. Use it for apps that change plain
// variables from goroutines or timers and cannot call Invalidate, or for
// content that animates every frame.
//
//	ui.Run("App", build, ui.ContinuousRedraw())
func ContinuousRedraw() Option {
	return func(c *appConfig) { c.continuous = true }
}

// frameScheduler decides, at the end of each frame, whether Run needs to
// draw another one.
type frameScheduler struct {
	continuous bool
	// selfScheduled marks the next frame as a settle frame this
	// scheduler asked for.
	selfScheduled bool
	explained     bool
	pointerTag    struct{ _ byte }
}

// begin marks the start of a frame and runs the functions queued by Post,
// before build() reads the app's state.
func (f *frameScheduler) begin() {
	redraw.inFrame.Store(true)
	redraw.frames.Add(1)
	requested := runPosted()
	f.explained = requested || f.selfScheduled
	f.selfScheduled = false
}

// end runs after the view tree is laid out and requests the next frame
// when one is needed.
//
// Event handlers run during layout, after build() has already read the
// app's state, so a frame that delivered input can show stale values.
// Such frames are followed by one settle frame.
func (f *frameScheduler) end(gtx layout.Context) {
	if f.finish(f.observePointer(gtx)) {
		gtx.Execute(op.InvalidateCmd{})
	}
}

// finish closes the frame and reports whether another one is needed.
// pointerActive tells whether a pointer button event reached the window.
func (f *frameScheduler) finish(pointerActive bool) bool {
	redraw.inFrame.Store(false)
	switch {
	case f.continuous:
		return true
	case redraw.pending.Load():
		// State changed during this frame.
		return true
	case pointerActive || !f.explained:
		// Input may have run a handler, or the frame was triggered by
		// something this scheduler cannot see (keys, hover, a widget
		// timer). Draw once more so the screen reflects the result.
		f.selfScheduled = true
		return true
	}
	return false
}

// observePointer reports whether a pointer button event reached the
// window this frame. The observing area passes events through, so
// widgets underneath still receive them.
func (f *frameScheduler) observePointer(gtx layout.Context) bool {
	active := false
	for {
		_, ok := gtx.Event(pointer.Filter{
			Target: &f.pointerTag,
			Kinds:  pointer.Press | pointer.Release | pointer.Drag | pointer.Cancel,
		})
		if !ok {
			break
		}
		active = true
	}
	pass := pointer.PassOp{}.Push(gtx.Ops)
	area := clip.Rect(image.Rectangle{Max: gtx.Constraints.Max}).Push(gtx.Ops)
	event.Op(gtx.Ops, &f.pointerTag)
	area.Pop()
	pass.Pop()
	return active
}
