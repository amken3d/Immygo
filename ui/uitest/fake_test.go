package uitest

import (
	"fmt"
	"runtime"
	"sync"
	"testing"
)

// fakeTB is a testing.TB that records failures instead of failing the
// real test. Fatalf stops the fake test's goroutine, as testing's does.
type fakeTB struct {
	testing.TB // unimplemented methods panic
	mu         sync.Mutex
	errs       []string
	cleanups   []func()
}

func (f *fakeTB) Helper()             {}
func (f *fakeTB) Name() string        { return "fake" }
func (f *fakeTB) Logf(string, ...any) {}
func (f *fakeTB) Cleanup(fn func())   { f.mu.Lock(); f.cleanups = append(f.cleanups, fn); f.mu.Unlock() }
func (f *fakeTB) Errorf(format string, args ...any) {
	f.mu.Lock()
	f.errs = append(f.errs, fmt.Sprintf(format, args...))
	f.mu.Unlock()
}
func (f *fakeTB) Fatalf(format string, args ...any) {
	f.Errorf(format, args...)
	runtime.Goexit()
}

// runFake runs body as a test with a fakeTB, then its cleanups, and
// returns the failures it reported.
func runFake(body func(tb testing.TB)) []string {
	f := &fakeTB{}
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer func() {
			for i := len(f.cleanups) - 1; i >= 0; i-- {
				f.cleanups[i]()
			}
		}()
		body(f)
	}()
	<-done
	return f.errs
}
