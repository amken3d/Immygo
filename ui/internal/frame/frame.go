// Package frame lets ui/uitest run ui's frames the way ui.Run does. ui
// fills in its functions when it is initialised; only ui and the packages
// under it can import this one.
package frame

import (
	"errors"
	"io"
	"sync"

	"gioui.org/layout"

	"github.com/amken3d/immygo/theme"
)

// Step runs one frame: Post'ed functions, the build function (a
// func() ui.View), layout and the debug checks. It reports whether another
// frame is needed. Reset starts a fresh scheduler for it.
var Step func(gtx layout.Context, th *theme.Theme, build any) (again bool)

// Reset puts ui's package-level frame state back to that of a program that
// has not drawn a frame: the redraw scheduler, the Post queue, tap state
// and the debug-check detectors.
var Reset func()

// Checks turns the IMMYGO_DEBUG checks on and sends their warnings to out,
// until stop is called.
var Checks func(out io.Writer) (stop func())

// ErrHeld is returned by Acquire when the owner already holds the lock.
var ErrHeld = errors.New("frame: the owner already holds the lock")

// The lock serialises users of ui's package-level frame state: uitest
// Apps and CheckView. It records its owner, so a second Acquire by the
// same owner fails instead of deadlocking.
var lock struct {
	mu    sync.Mutex
	cond  *sync.Cond
	owner any
}

func init() { lock.cond = sync.NewCond(&lock.mu) }

// Acquire takes the lock for owner, waiting while someone else holds it.
// It returns ErrHeld if owner already holds it.
func Acquire(owner any) error {
	lock.mu.Lock()
	defer lock.mu.Unlock()
	if lock.owner != nil && lock.owner == owner {
		return ErrHeld
	}
	for lock.owner != nil {
		lock.cond.Wait()
	}
	lock.owner = owner
	return nil
}

// Release gives the lock up if owner holds it.
func Release(owner any) {
	lock.mu.Lock()
	defer lock.mu.Unlock()
	if lock.owner == owner {
		lock.owner = nil
		lock.cond.Broadcast()
	}
}
