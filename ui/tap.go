package ui

import (
	"runtime"
	"sync/atomic"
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
//
// Only views made for the frame being laid out use a store (see
// madeThisFrame). A view made once and kept keeps its state itself, so two
// views from one helper, or a view hidden for a while, never share or lose
// state through their position in the frame.
type siteStore[T any] struct {
	lastFrame tapFrame // the frame the counts below belong to
	frame     uint64
	counts    map[scopedSite]int
	entries   map[tapKey]*siteEntry[T]
}

// frameEpoch counts the frames a root (Run, Layout, CheckView) has laid
// out. Views record it when they are made: one made in the build function,
// or by another view while it is laid out, carries the count of the frame
// being laid out.
var frameEpoch atomic.Uint64

// madeNow returns the mark a view records when it is made.
func madeNow() uint64 { return frameEpoch.Load() }

// madeThisFrame reports whether a view marked made was made for the frame
// being laid out, rather than made earlier and kept.
func madeThisFrame(made uint64) bool { return made == frameEpoch.Load() }

// siteScope narrows call-site keys to one item of a ScrollList, which lays
// out only the items on screen: numbered across the whole list, the views
// in an item would take another item's state as items scroll out of view.
type siteScope struct {
	list *giowidget.List
	item int
}

// scope is the item being laid out, if any.
var scope siteScope

type scopedSite struct {
	scope siteScope
	pc    uintptr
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
	site scopedSite // call site that created the view, and the list item it is in
	n    int        // how many views from this call site were laid out before it this frame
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
		ts.counts = make(map[scopedSite]int)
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
	site := scopedSite{scope: scope, pc: pc}
	key := tapKey{site: site, n: ts.counts[site]}
	ts.counts[site]++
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
