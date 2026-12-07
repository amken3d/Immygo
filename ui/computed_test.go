package ui

import "testing"

func TestComputedFollowsItsSource(t *testing.T) {
	s := NewState(2)
	calls := 0
	sq := Computed(s, func(n int) int { calls++; return n * n })
	if sq.Get() != 4 || sq.Get() != 4 {
		t.Fatal("wrong value")
	}
	if calls != 1 {
		t.Errorf("computed %d times for an unchanged source, want 1", calls)
	}
	s.Set(3)
	if sq.Get() != 9 || calls != 2 {
		t.Errorf("after a change: %d, computed %d times", sq.Get(), calls)
	}
}
