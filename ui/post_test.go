package ui

import (
	"bytes"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func resetPosted(t *testing.T) {
	t.Helper()
	posted.mu.Lock()
	posted.fns = nil
	posted.mu.Unlock()
}

func TestPostRunsAtFrameStartInOrder(t *testing.T) {
	resetRedraw(t)
	resetPosted(t)
	var got []int
	for i := 1; i <= 3; i++ {
		Post(func() { got = append(got, i) })
	}
	if len(got) != 0 {
		t.Fatal("Post ran its function immediately")
	}
	var f frameScheduler
	f.begin() // build() would run after this
	if len(got) != 3 || got[0] != 1 || got[1] != 2 || got[2] != 3 {
		t.Fatalf("posted functions ran as %v, want [1 2 3]", got)
	}
	if !f.explained {
		t.Fatal("the frame that ran posted functions was not counted as requested")
	}
}

// A posted function that changes State asks for a redraw, but it runs
// before build(), so the frame it runs in already shows the change: no
// second frame is needed.
func TestPostStateChangeCostsNoExtraFrame(t *testing.T) {
	resetRedraw(t)
	resetPosted(t)
	s := NewState(0)
	Post(func() { s.Set(1) })
	var f frameScheduler
	f.begin()
	if s.Get() != 1 {
		t.Fatal("posted function did not run")
	}
	if f.finish(false) {
		t.Fatal("a State change made by a posted function scheduled an extra frame")
	}
}

// Whenever a goroutine posts, the function either runs in the frame that is
// starting or the next frame is requested for it. Run with -race.
func TestPostConcurrentNeverLost(t *testing.T) {
	resetRedraw(t)
	resetPosted(t)
	var f frameScheduler
	for i := 0; i < 2000; i++ {
		var ran atomic.Bool
		var wg sync.WaitGroup
		wg.Add(1)
		go func() {
			defer wg.Done()
			Post(func() { ran.Store(true) })
		}()
		f.begin()
		again := f.finish(false)
		wg.Wait()
		if !ran.Load() && !again && !redraw.pending.Load() {
			t.Fatalf("iteration %d: posted function neither ran nor got a frame", i)
		}
		f.begin() // the follow-up frame runs it
		if !ran.Load() {
			t.Fatalf("iteration %d: posted function did not run in the follow-up frame", i)
		}
		f.finish(false)
		redraw.pending.Store(false)
	}
}

// A function that posts itself again cannot keep a frame from starting;
// the remainder runs next frame.
func TestPostSelfRepostingIsBounded(t *testing.T) {
	resetRedraw(t)
	resetPosted(t)
	runs := 0
	var again func()
	again = func() { runs++; Post(again) }
	Post(again)
	var f frameScheduler
	f.begin()
	if runs != maxPostRounds+1 {
		t.Fatalf("ran %d times in one frame, want %d", runs, maxPostRounds+1)
	}
	if !f.finish(false) {
		t.Fatal("work left in the queue did not request another frame")
	}
	resetPosted(t)
}

type countingWindow struct{ n atomic.Int32 }

func (w *countingWindow) Invalidate() { w.n.Add(1) }

// While no frame starts (a minimized window), the retry loop gives up
// instead of waking the process forever. The request stays pending.
func TestKickRedrawGivesUp(t *testing.T) {
	resetRedraw(t)
	old := kickGiveUp
	kickGiveUp = 100 * time.Millisecond
	t.Cleanup(func() { kickGiveUp = old })

	redraw.pending.Store(true)
	redraw.kicking.Store(true)
	var w countingWindow
	done := make(chan struct{})
	go func() { kickRedraw(&w); close(done) }()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("kickRedraw kept retrying while no frame started")
	}
	if redraw.kicking.Load() {
		t.Fatal("kicking flag left set; later requests could not retry")
	}
	if !redraw.pending.Load() {
		t.Fatal("giving up dropped the pending request")
	}
	if w.n.Load() == 0 {
		t.Fatal("kickRedraw never retried")
	}
}

func TestKickRedrawStopsWhenFrameStarts(t *testing.T) {
	resetRedraw(t)
	redraw.pending.Store(true)
	redraw.kicking.Store(true)
	var w countingWindow
	done := make(chan struct{})
	go func() { kickRedraw(&w); close(done) }()
	time.Sleep(5 * time.Millisecond)
	redraw.pending.Store(false) // a frame started
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("kickRedraw did not stop after a frame started")
	}
}

func withBuildWarn(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	oldOut, oldDebug := buildWarnOut, debugEnabled
	buildWarnOut, debugEnabled = &buf, true
	buildWarn.mu.Lock()
	buildWarn.hit, buildWarn.streak, buildWarn.reported = false, 0, nil
	buildWarn.mu.Unlock()
	t.Cleanup(func() { buildWarnOut, debugEnabled = oldOut, oldDebug })
	return &buf
}

func TestBuildWarnOnRedrawLoop(t *testing.T) {
	resetRedraw(t)
	buf := withBuildWarn(t)
	count := NewState(0)
	build := func() { count.Set(count.Get() + 1) } // state changed in build()
	for i := 0; i < 2*buildWarnFrames; i++ {
		beginBuild()
		build()
		endBuild()
	}
	out := buf.String()
	if !strings.Contains(out, "changed a State") || !strings.Contains(out, "post_test.go") {
		t.Fatalf("no warning naming the call site; got %q", out)
	}
	if strings.Count(out, "WARNING") != 1 {
		t.Fatalf("warned %d times, want once", strings.Count(out, "WARNING"))
	}
}

func TestBuildWarnIgnoresOccasionalAndOutsideCalls(t *testing.T) {
	resetRedraw(t)
	buf := withBuildWarn(t)
	s := NewState(0)
	for i := 0; i < 3*buildWarnFrames; i++ {
		beginBuild()
		if i%10 == 0 {
			s.Set(i) // now and then, e.g. deriving state once
		}
		endBuild()
		s.Set(i) // outside build: an event handler or goroutine
	}
	if buf.Len() != 0 {
		t.Fatalf("unexpected warning: %q", buf.String())
	}
}

// Calling Invalidate from build() is the documented way to animate from
// the build function; it must not trigger the warning.
func TestBuildWarnIgnoresExplicitInvalidate(t *testing.T) {
	resetRedraw(t)
	buf := withBuildWarn(t)
	for i := 0; i < 2*buildWarnFrames; i++ {
		beginBuild()
		Invalidate()
		endBuild()
	}
	if buf.Len() != 0 {
		t.Fatalf("unexpected warning: %q", buf.String())
	}
}
