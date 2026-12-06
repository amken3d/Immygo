package ui

import (
	"sync"
	"testing"
)

// resetRedraw puts the package's redraw state back to that of a program
// that has not opened a window yet.
func resetRedraw(t *testing.T) {
	t.Helper()
	redraw.window.Store(nil)
	redraw.pending.Store(false)
	redraw.inFrame.Store(false)
	t.Cleanup(func() {
		redraw.pending.Store(false)
		redraw.inFrame.Store(false)
	})
}

func TestSchedulerIdleAfterExplainedFrame(t *testing.T) {
	resetRedraw(t)
	var f frameScheduler

	Invalidate() // e.g. State.Set before the frame
	f.begin()
	if f.finish(false) {
		t.Fatal("a frame that only answered a request asked for another")
	}
}

func TestSchedulerSettlesOnceAfterUnexplainedFrame(t *testing.T) {
	resetRedraw(t)
	var f frameScheduler

	// A frame nobody asked for: Gio delivered input or a widget timer
	// fired. Handlers may have changed state after build() read it.
	f.begin()
	if !f.finish(false) {
		t.Fatal("no settle frame after an unexplained frame")
	}
	// The settle frame itself must not schedule another, or an app
	// would never go idle.
	f.begin()
	if f.finish(false) {
		t.Fatal("the settle frame scheduled yet another frame")
	}
}

func TestSchedulerPointerInputGetsSettleFrame(t *testing.T) {
	resetRedraw(t)
	var f frameScheduler

	Invalidate()
	f.begin()
	if !f.finish(true) {
		t.Fatal("a frame that delivered a pointer button event got no settle frame")
	}
}

func TestSchedulerInvalidateDuringFrame(t *testing.T) {
	resetRedraw(t)
	var f frameScheduler

	Invalidate()
	f.begin()
	s := NewState(0)
	s.Set(1) // a handler changing state mid-frame
	if !f.finish(false) {
		t.Fatal("State.Set during a frame did not request another frame")
	}
	f.begin()
	if f.finish(false) {
		t.Fatal("the request was not consumed by the following frame")
	}
}

func TestSchedulerContinuous(t *testing.T) {
	resetRedraw(t)
	f := frameScheduler{continuous: true}
	for i := 0; i < 3; i++ {
		Invalidate()
		f.begin()
		if !f.finish(false) {
			t.Fatalf("frame %d: ContinuousRedraw did not request the next frame", i)
		}
	}
}

func TestSchedulerRequestBeforeWindowIsKept(t *testing.T) {
	resetRedraw(t)
	Invalidate() // from OnInit or a goroutine, before Run opens the window
	if !redraw.pending.Load() {
		t.Fatal("a request made before the window exists was dropped")
	}
	var f frameScheduler
	f.begin()
	if redraw.pending.Load() {
		t.Fatal("the first frame did not consume the request")
	}
}

// Whatever moment a goroutine calls Invalidate, either the frame in
// progress asks for another one or the request is still pending for the
// next frame. Run with -race.
func TestSchedulerNeverLosesConcurrentRequests(t *testing.T) {
	resetRedraw(t)
	var f frameScheduler
	for i := 0; i < 2000; i++ {
		f.begin()
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			Invalidate()
		}()
		again := f.finish(false)
		wg.Wait()
		if !again && !redraw.pending.Load() {
			t.Fatalf("iteration %d: request lost", i)
		}
		// Settle whatever is outstanding before the next round.
		f.begin()
		f.finish(false)
		redraw.pending.Store(false)
	}
}

func TestStateUpdateUnlocksWhenFnPanics(t *testing.T) {
	resetRedraw(t)
	s := NewState(1)
	func() {
		defer func() { _ = recover() }()
		s.Update(func(int) int { panic("boom") })
	}()
	s.Set(2) // deadlocks if Update left the mutex locked
	if got := s.Get(); got != 2 {
		t.Fatalf("Get() = %d, want 2", got)
	}
}
