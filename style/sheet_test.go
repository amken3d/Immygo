package style

import (
	"image/color"
	"testing"
	"time"
)

func TestStyleSheetResolve(t *testing.T) {
	red, blue, green, grey := color.NRGBA{R: 255, A: 255}, color.NRGBA{B: 255, A: 255}, color.NRGBA{G: 255, A: 255}, color.NRGBA{R: 128, G: 128, B: 128, A: 255}
	base := DefaultProps()
	base.Background, base.CornerRadius = red, 4
	ss := &StyleSheet{
		Base:     base,
		Hovered:  &StyleProps{Background: blue},
		Pressed:  &StyleProps{Background: green, Elevation: 2},
		Focused:  &StyleProps{Border: blue, BorderWidth: 2},
		Selected: &StyleProps{Foreground: blue, ScaleX: 1.1, ScaleY: 1.2},
		Disabled: &StyleProps{Background: grey, Opacity: 0.4},
	}
	if got := ss.Resolve(StateNormal); got != base {
		t.Errorf("normal: %+v, want the base", got)
	}
	if got := ss.Resolve(StateActive); got != base {
		t.Errorf("a state with no override: %+v, want the base", got)
	}
	got := ss.Resolve(StateHovered | StatePressed)
	if got.Background != green || got.Elevation != 2 || got.CornerRadius != 4 || got.Opacity != 1 {
		t.Errorf("hovered and pressed: %+v; pressed wins, unset fields keep the base", got)
	}
	got = ss.Resolve(StateFocused | StateSelected)
	if got.Border != blue || got.BorderWidth != 2 || got.Foreground != blue || got.ScaleX != 1.1 || got.ScaleY != 1.2 || got.Background != red {
		t.Errorf("focused and selected: %+v", got)
	}
	got = ss.Resolve(StatePressed | StateDisabled)
	if got.Background != grey || got.Opacity != 0.4 || got.Elevation != 2 {
		t.Errorf("pressed and disabled: %+v; disabled is applied last", got)
	}
	if p := DefaultProps(); p.Opacity != 1 || p.ScaleX != 1 || p.ScaleY != 1 {
		t.Errorf("DefaultProps %+v, want opacity and scale 1", p)
	}
}

// The methods without a time run on the wall clock.
func TestWallClockAnimators(t *testing.T) {
	a := NewAnimator(20 * time.Millisecond)
	if p, active := a.Current(); active || p != (StyleProps{}) {
		t.Errorf("before any transition: %+v, %v", p, active)
	}
	to := StyleProps{Opacity: 1}
	a.TransitionTo(StyleProps{}, to)
	if !a.Active() {
		t.Error("not active after TransitionTo")
	}
	blue := color.NRGBA{B: 255, A: 255}
	ca := NewColorAnimator(20*time.Millisecond, color.NRGBA{})
	ca.SetTarget(blue)
	if !ca.Active() {
		t.Error("color: not active after SetTarget")
	}
	time.Sleep(30 * time.Millisecond)
	if p, active := a.Current(); active || p != to || a.Active() {
		t.Errorf("after the duration: %+v, %v", p, active)
	}
	if c := ca.Value(); c != blue || ca.Active() {
		t.Errorf("color after the duration: %v, active %v", c, ca.Active())
	}
}
