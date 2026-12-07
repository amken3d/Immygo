package style

import (
	"image/color"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func TestFloatAnimatorAt(t *testing.T) {
	fa := NewFloatAnimator(200*time.Millisecond, 0)
	fa.SetTargetAt(t0, 1)
	if v := fa.ValueAt(t0); v != 0 {
		t.Errorf("ValueAt(start) = %v, want 0", v)
	}
	if v := fa.ValueAt(t0.Add(100 * time.Millisecond)); v <= 0 || v >= 1 {
		t.Errorf("ValueAt(halfway) = %v, want between 0 and 1", v)
	}
	if !fa.ActiveAt(t0.Add(100 * time.Millisecond)) {
		t.Error("not active halfway")
	}
	if v := fa.ValueAt(t0.Add(200 * time.Millisecond)); v != 1 {
		t.Errorf("ValueAt(end) = %v, want 1", v)
	}
	if fa.ActiveAt(t0.Add(200 * time.Millisecond)) {
		t.Error("still active at the end")
	}
}

func TestFloatAnimatorRetargetMidway(t *testing.T) {
	fa := NewFloatAnimator(200*time.Millisecond, 0)
	fa.SetTargetAt(t0, 1)
	mid := t0.Add(100 * time.Millisecond)
	want := fa.ValueAt(mid)
	fa.SetTargetAt(mid, 0)
	if v := fa.ValueAt(mid); v != want {
		t.Errorf("after retargeting, ValueAt = %v, want it to start from %v", v, want)
	}
	if v := fa.ValueAt(mid.Add(200 * time.Millisecond)); v != 0 {
		t.Errorf("ValueAt(end) = %v, want 0", v)
	}
}

// A frame time before the animation started (frames can carry equal or,
// across sources, slightly older timestamps) reads as its start.
func TestFloatAnimatorBeforeStart(t *testing.T) {
	fa := NewFloatAnimator(200*time.Millisecond, 0)
	fa.SetTargetAt(t0, 1)
	if v := fa.ValueAt(t0.Add(-time.Second)); v != 0 {
		t.Errorf("ValueAt(before start) = %v, want 0", v)
	}
}

func TestColorAnimatorAt(t *testing.T) {
	red, blue := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}
	ca := NewColorAnimator(200*time.Millisecond, red)
	ca.SetTargetAt(t0, blue)
	if c := ca.ValueAt(t0); c != red {
		t.Errorf("ValueAt(start) = %v, want %v", c, red)
	}
	if c := ca.ValueAt(t0.Add(100 * time.Millisecond)); c == red || c == blue {
		t.Errorf("ValueAt(halfway) = %v, want a blend", c)
	}
	if !ca.ActiveAt(t0.Add(100 * time.Millisecond)) {
		t.Error("not active halfway")
	}
	if c := ca.ValueAt(t0.Add(200 * time.Millisecond)); c != blue {
		t.Errorf("ValueAt(end) = %v, want %v", c, blue)
	}
	if ca.ActiveAt(t0.Add(200 * time.Millisecond)) {
		t.Error("still active at the end")
	}
}

func TestAnimatorAt(t *testing.T) {
	from := StyleProps{Opacity: 0}
	to := StyleProps{Opacity: 1}
	a := NewAnimator(200 * time.Millisecond)
	a.TransitionToAt(t0, from, to)
	if p, active := a.CurrentAt(t0.Add(100 * time.Millisecond)); !active || p.Opacity <= 0 || p.Opacity >= 1 {
		t.Errorf("CurrentAt(halfway) = %v, %v; want a blend, active", p.Opacity, active)
	}
	if !a.ActiveAt(t0.Add(100 * time.Millisecond)) {
		t.Error("not active halfway")
	}
	if p, active := a.CurrentAt(t0.Add(200 * time.Millisecond)); active || p.Opacity != 1 {
		t.Errorf("CurrentAt(end) = %v, %v; want 1, inactive", p.Opacity, active)
	}
	if a.ActiveAt(t0.Add(200 * time.Millisecond)) {
		t.Error("still active at the end")
	}
}

// The methods without a time still run on the wall clock.
func TestOldMethodsStillAnimate(t *testing.T) {
	fa := NewFloatAnimator(20*time.Millisecond, 0)
	fa.SetTarget(1)
	if !fa.Active() {
		t.Fatal("not active after SetTarget")
	}
	time.Sleep(30 * time.Millisecond)
	if v := fa.Value(); v != 1 || fa.Active() {
		t.Errorf("after the duration: Value = %v, Active = %v; want 1, false", v, fa.Active())
	}
}
