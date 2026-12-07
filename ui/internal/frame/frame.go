// Package frame lets ui/uitest run ui's frames the way ui.Run does. ui
// fills in its functions when it is initialised; only ui and the packages
// under it can import this one.
package frame

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"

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

// ErrHeldByParent is returned by Acquire when the owner is a subtest of
// the test that holds the lock: the parent releases it only after its
// subtests end, so waiting would never end.
var ErrHeldByParent = errors.New("frame: the lock is held by the owner's parent test")

// A test is an owner with a name, such as a testing.TB. Subtests are
// named after their parent: "TestA/sub".
type test interface{ Name() string }

// warnAfter is how long Acquire waits before saying who holds the lock;
// warnOut is where it says so. Tests change both.
var (
	warnAfter           = 10 * time.Second
	warnOut   io.Writer = os.Stderr
)

// describe names an owner for the long-wait message.
func describe(owner any) string {
	if t, ok := owner.(test); ok {
		return "test " + t.Name()
	}
	return fmt.Sprintf("%T", owner)
}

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
// It returns ErrHeld if owner already holds it, and ErrHeldByParent if
// owner is a subtest of the test that holds it. A wait longer than a few
// seconds is reported on stderr with the holder's name, since the usual
// cause is a test that can never release it.
func Acquire(owner any) error {
	lock.mu.Lock()
	defer lock.mu.Unlock()
	if lock.owner != nil && lock.owner == owner {
		return ErrHeld
	}
	if h, ok := lock.owner.(test); ok {
		if o, ok := owner.(test); ok && strings.HasPrefix(o.Name(), h.Name()+"/") {
			return ErrHeldByParent
		}
	}
	if lock.owner != nil {
		waiting := true
		defer func() { waiting = false }()
		warn := time.AfterFunc(warnAfter, func() {
			lock.mu.Lock()
			defer lock.mu.Unlock()
			if waiting && lock.owner != nil {
				fmt.Fprintf(warnOut, "immygo: waiting %v for ui's frame lock, held by %s. "+
					"A test that holds a ui/uitest App cannot call ui.CheckView, and a test "+
					"that calls t.Parallel() after uitest.New keeps the lock while it is paused.\n",
					warnAfter, describe(lock.owner))
			}
		})
		defer warn.Stop()
	}
	for lock.owner != nil {
		lock.cond.Wait()
	}
	lock.owner = owner
	return nil
}

// Holder returns the lock's owner, or nil.
func Holder() any {
	lock.mu.Lock()
	defer lock.mu.Unlock()
	return lock.owner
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
