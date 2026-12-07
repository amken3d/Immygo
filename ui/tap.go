package ui

import (
	"runtime"
	"time"

	"gioui.org/layout"
	giowidget "gioui.org/widget"

	"github.com/amken3d/immygo/widget"
)

// Some view state has to outlive the view it belongs to: views are
// normally rebuilt every frame, and a gesture handler, scroll position or
// hover state that changes identity each frame never sees its own events.
// A siteStore keeps one T per call site (and per repetition of that call
// site within a frame, for views created in loops or helpers) and hands the
// same one back on the next frame. Entries not laid out in a frame are
// dropped at the start of the next.
type siteStore[T any] struct {
	lastFrame tapFrame // the frame the counts below belong to
	frame     uint64
	counts    map[uintptr]int
	entries   map[tapKey]*siteEntry[T]
}

// tapFrame identifies a frame. Under Run, drawn counts frames and changes
// on every one; elsewhere (a custom Gio loop, a benchmark) it stays put
// and the frame clock tells frames apart. Using the clock alone is not
// enough: two frames can carry the same timestamp, and the second would
// then be numbered on from the first and lose every view's state.
type tapFrame struct {
	drawn int64
	now   time.Time
}

func (a tapFrame) same(b tapFrame) bool {
	return a.drawn == b.drawn && a.now.Equal(b.now)
}

type tapKey struct {
	pc uintptr // call site that created the view
	n  int     // how many views from this call site were laid out before it this frame
}

type siteEntry[T any] struct {
	state T
	frame uint64 // last frame this entry was laid out
}

// get returns the persistent state for the view created at pc, or nil when
// gtx has no frame clock (a bare layout.Context in a test): there is
// nothing to key persistence on.
func (ts *siteStore[T]) get(gtx layout.Context, pc uintptr) *T {
	if gtx.Now.IsZero() {
		return nil
	}
	if ts.entries == nil {
		ts.counts = make(map[uintptr]int)
		ts.entries = make(map[tapKey]*siteEntry[T])
	}
	cur := tapFrame{drawn: redraw.frames.Load(), now: gtx.Now}
	if !cur.same(ts.lastFrame) {
		// First view of a new frame: restart numbering and drop state for
		// views that were not laid out in the previous frame.
		for k, e := range ts.entries {
			if e.frame != ts.frame {
				delete(ts.entries, k)
			}
		}
		ts.lastFrame = cur
		ts.frame++
		clear(ts.counts)
	}
	key := tapKey{pc: pc, n: ts.counts[pc]}
	ts.counts[pc]++
	e := ts.entries[key]
	if e == nil {
		e = new(siteEntry[T])
		ts.entries[key] = e
	}
	e.frame = ts.frame
	return &e.state
}

// reset forgets every entry, as for a program that has not drawn a frame.
func (ts *siteStore[T]) reset() { *ts = siteStore[T]{} }

var (
	tapStates     siteStore[giowidget.Clickable]
	scrollStates  siteStore[giowidget.List]
	tooltipStates siteStore[widget.Tooltip]
)

// tapState returns the persistent Clickable for the tap created at pc.
func tapState(gtx layout.Context, pc uintptr) *giowidget.Clickable {
	if c := tapStates.get(gtx, pc); c != nil {
		return c
	}
	return new(giowidget.Clickable)
}

// callSite returns the pc of the code that called a ui constructor; skip
// is the number of frames between callSite and that code.
func callSite(skip int) uintptr {
	var pcs [1]uintptr
	runtime.Callers(skip+1, pcs[:])
	return pcs[0]
}

// tapCallSite identifies the code that called a view's OnTap method.
// skip is the number of frames between tapCallSite and that caller.
func tapCallSite(skip int) uintptr { return callSite(skip + 1) }
