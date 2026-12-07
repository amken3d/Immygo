package frame

import (
	"bytes"
	"strings"
	"sync"
	"testing"
	"time"
)

type named string

func (n named) Name() string { return string(n) }

// syncBuffer is a bytes.Buffer safe for the warning goroutine.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}
func (s *syncBuffer) String() string { s.mu.Lock(); defer s.mu.Unlock(); return s.b.String() }

// A long wait says who holds the lock, so a hang can be diagnosed.
func TestLongWaitSaysWhoHoldsTheLock(t *testing.T) {
	var out syncBuffer
	oldOut, oldAfter := warnOut, warnAfter
	warnOut, warnAfter = &out, 20*time.Millisecond
	defer func() { warnOut, warnAfter = oldOut, oldAfter }()

	holder := named("TestHolder")
	if err := Acquire(holder); err != nil {
		t.Fatal(err)
	}
	got := make(chan struct{})
	waiter := new(int)
	go func() { Acquire(waiter); close(got) }()
	time.Sleep(200 * time.Millisecond)
	if !strings.Contains(out.String(), "held by test TestHolder") {
		t.Errorf("after a long wait the output is %q", out.String())
	}
	Release(holder)
	<-got
	Release(waiter)
}

func TestSubtestOfTheHolderIsRefused(t *testing.T) {
	holder := named("TestA")
	if err := Acquire(holder); err != nil {
		t.Fatal(err)
	}
	defer Release(holder)
	if err := Acquire(named("TestA/sub")); err != ErrHeldByParent {
		t.Errorf("a subtest's Acquire: %v, want ErrHeldByParent", err)
	}
	// TestAB is not a subtest of TestA.
	done := make(chan error, 1)
	go func() { done <- Acquire(named("TestAB")) }()
	select {
	case err := <-done:
		t.Fatalf("TestAB did not wait: %v", err)
	case <-time.After(50 * time.Millisecond):
	}
	Release(holder)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	Release(named("TestAB"))
}
