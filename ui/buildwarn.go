package ui

import (
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

// The build-state detector (IMMYGO_DEBUG=1) warns when the build function
// changes a State frame after frame. Every change requests another frame,
// so the window never goes idle and the app silently redraws continuously.
// An explicit Invalidate from build() is not counted: that is how a build
// function that animates by itself keeps frames coming, on purpose.
var buildWarn struct {
	inBuild atomic.Bool // true while Run is calling the build function

	mu       sync.Mutex
	hit      bool   // a State changed during this frame's build
	site     string // where, outside package ui
	streak   int    // consecutive frames with a hit
	reported map[string]bool
}

// buildWarnFrames is how many consecutive frames must change a State from
// inside build before the detector warns. A single frame can be legitimate
// (state derived once on startup); a long run is a redraw loop.
const buildWarnFrames = 30

// buildWarnOut is where warnings go; tests replace it.
var buildWarnOut io.Writer = os.Stderr

// beginBuild and endBuild bracket the call to the build function.
func beginBuild() { buildWarn.inBuild.Store(true) }

func endBuild() {
	buildWarn.inBuild.Store(false)
	if !debugChecksOn() {
		return
	}
	buildWarn.mu.Lock()
	defer buildWarn.mu.Unlock()
	if !buildWarn.hit {
		buildWarn.streak = 0
		return
	}
	buildWarn.hit = false
	buildWarn.streak++
	if buildWarn.streak != buildWarnFrames || buildWarn.reported[buildWarn.site] {
		return
	}
	if buildWarn.reported == nil {
		buildWarn.reported = make(map[string]bool)
	}
	buildWarn.reported[buildWarn.site] = true
	fmt.Fprintf(buildWarnOut,
		"\n[IMMYGO_DEBUG] WARNING: the build function changed a State on %d frames in a row\n"+
			"(last at %s). State.Set and State.Update ask for another frame, so the\n"+
			"window redraws continuously instead of only when something changes.\n"+
			"Change state in event handlers or goroutines, or derive the value in\n"+
			"build() without storing it in a State. If build() animates on purpose,\n"+
			"call ui.Invalidate() instead; this check ignores it.\n\n",
		buildWarnFrames, buildWarn.site)
}

// noteStateChange records a State change made while build() runs. It is
// only called in debug mode, so the cost of walking the stack does not
// matter.
func noteStateChange() {
	if !buildWarn.inBuild.Load() {
		return
	}
	site := callerOutsideUI()
	buildWarn.mu.Lock()
	buildWarn.hit = true
	buildWarn.site = site
	buildWarn.mu.Unlock()
}

// callerOutsideUI returns file:line of the innermost caller that is not
// part of package ui (tests count as outside).
func callerOutsideUI() string {
	var pcs [32]uintptr
	n := runtime.Callers(3, pcs[:])
	frames := runtime.CallersFrames(pcs[:n])
	for {
		f, more := frames.Next()
		inUI := strings.HasPrefix(f.Function, "github.com/amken3d/immygo/ui.") &&
			!strings.HasSuffix(f.File, "_test.go")
		if !inUI {
			return fmt.Sprintf("%s:%d", f.File, f.Line)
		}
		if !more {
			return "unknown location"
		}
	}
}
