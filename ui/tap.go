package ui

import (
	"runtime"
	"time"

	"gioui.org/layout"
	giowidget "gioui.org/widget"
)

// Tap gesture state has to outlive the view it belongs to: views are
// normally rebuilt every frame, and a gesture handler that changes identity
// each frame never sees its own events. tapStates keeps one Clickable per
// OnTap call site (and per repetition of that call site within a frame, for
// taps created in loops) and hands the same one back on the next frame.
var tapStates struct {
	frameTime time.Time
	frame     uint64
	counts    map[uintptr]int
	entries   map[tapKey]*tapEntry
}

type tapKey struct {
	pc uintptr // call site of OnTap
	n  int     // how many taps from this call site were laid out before it this frame
}

type tapEntry struct {
	click giowidget.Clickable
	frame uint64 // last frame this entry was laid out
}

// tapState returns the persistent Clickable for the tap created at pc.
func tapState(gtx layout.Context, pc uintptr) *giowidget.Clickable {
	if gtx.Now.IsZero() {
		// No frame clock (a bare layout.Context in a test): nothing to
		// key persistence on.
		return new(giowidget.Clickable)
	}
	ts := &tapStates
	if ts.entries == nil {
		ts.counts = make(map[uintptr]int)
		ts.entries = make(map[tapKey]*tapEntry)
	}
	if !gtx.Now.Equal(ts.frameTime) {
		// First tap of a new frame: restart numbering and drop state for
		// taps that were not laid out in the previous frame.
		for k, e := range ts.entries {
			if e.frame != ts.frame {
				delete(ts.entries, k)
			}
		}
		ts.frameTime = gtx.Now
		ts.frame++
		clear(ts.counts)
	}
	key := tapKey{pc: pc, n: ts.counts[pc]}
	ts.counts[pc]++
	e := ts.entries[key]
	if e == nil {
		e = new(tapEntry)
		ts.entries[key] = e
	}
	e.frame = ts.frame
	return &e.click
}

// tapCallSite identifies the code that called a view's OnTap method.
// skip is the number of frames between tapCallSite and that caller.
func tapCallSite(skip int) uintptr {
	var pcs [1]uintptr
	runtime.Callers(skip+1, pcs[:])
	return pcs[0]
}
