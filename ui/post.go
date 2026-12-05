package ui

import "sync"

// posted holds the functions queued by Post, in call order.
var posted struct {
	mu  sync.Mutex
	fns []func()
}

// Post runs fn on the UI goroutine at the start of the next frame, before
// the build function, and requests that frame. It is safe to call from any
// goroutine, and it is how background code should touch views and widgets:
// their methods (SetValue, ScrollToRow, Show, Push, ...) are not safe to
// call while the window is laying them out.
//
//	go func() {
//	    for line := range lines {
//	        ui.Post(func() {
//	            logLines = append(logLines, line)
//	            grid.ScrollToRow(len(logLines) - 1)
//	        })
//	    }
//	}()
//
// Functions run in the order they were posted. Inside an event handler or
// the build function you are already on the UI goroutine and do not need
// Post. Post only has an effect in apps started with Run or RunWith.
func Post(fn func()) {
	if fn == nil {
		return
	}
	posted.mu.Lock()
	posted.fns = append(posted.fns, fn)
	posted.mu.Unlock()
	Invalidate()
}

// maxPostRounds bounds how often runPosted goes back for functions posted
// while it ran, so a function that keeps posting itself cannot stall a
// frame; what is left runs in the next frame.
const maxPostRounds = 8

// runPosted runs the queued functions and consumes pending redraw
// requests, reporting whether there were any. The caller has set inFrame,
// so Invalidate calls made by the functions (through State.Set, say) only
// mark a request pending and do not cost an extra frame.
//
// A Post queues its function before it calls Invalidate. So when the swap
// below consumes that Invalidate, the function is already in the queue and
// the emptiness check after the swap finds it. A Post whose Invalidate
// comes after the swap leaves its request pending, and the frame scheduler
// draws another frame for it.
func runPosted() (requested bool) {
	for round := 0; ; round++ {
		posted.mu.Lock()
		fns := posted.fns
		posted.fns = nil
		posted.mu.Unlock()
		for i, fn := range fns {
			fns[i] = nil
			fn()
		}

		if redraw.pending.Swap(false) {
			requested = true
		}

		posted.mu.Lock()
		empty := len(posted.fns) == 0
		posted.mu.Unlock()
		if empty {
			return requested
		}
		if round == maxPostRounds {
			redraw.pending.Store(true) // run the rest next frame
			return requested
		}
	}
}
