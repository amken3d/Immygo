// Package style provides CSS-like styling with pseudo-class support for ImmyGo widgets.
// It allows widgets to respond to interactive states like hover, pressed, focused,
// and disabled with smooth visual transitions.
package style

import (
	"image/color"
	"time"

	"gioui.org/unit"
)

// State represents the interactive state of a widget.
type State int

const (
	StateNormal  State = 0
	StateHovered State = 1 << iota
	StatePressed
	StateFocused
	StateDisabled
	StateSelected
	StateActive
)

// Has returns true if the state includes the given flag.
func (s State) Has(flag State) bool {
	return s&flag != 0
}

// StyleProps holds visual properties that can be interpolated between states.
type StyleProps struct {
	Background   color.NRGBA
	Foreground   color.NRGBA
	Border       color.NRGBA
	BorderWidth  unit.Dp
	CornerRadius unit.Dp
	Elevation    int
	Opacity      float32
	ScaleX       float32
	ScaleY       float32
}

// DefaultProps returns sensible default style props.
func DefaultProps() StyleProps {
	return StyleProps{
		Opacity: 1.0,
		ScaleX:  1.0,
		ScaleY:  1.0,
	}
}

// StyleSheet maps states to their visual properties.
// This is the core of the CSS-like pseudo-class system.
type StyleSheet struct {
	Base     StyleProps
	Hovered  *StyleProps
	Pressed  *StyleProps
	Focused  *StyleProps
	Disabled *StyleProps
	Selected *StyleProps
}

// Resolve returns the effective StyleProps for a given State,
// merging base properties with any state overrides.
func (ss *StyleSheet) Resolve(state State) StyleProps {
	props := ss.Base

	if state.Has(StateHovered) && ss.Hovered != nil {
		props = mergeProps(props, *ss.Hovered)
	}
	if state.Has(StatePressed) && ss.Pressed != nil {
		props = mergeProps(props, *ss.Pressed)
	}
	if state.Has(StateFocused) && ss.Focused != nil {
		props = mergeProps(props, *ss.Focused)
	}
	if state.Has(StateSelected) && ss.Selected != nil {
		props = mergeProps(props, *ss.Selected)
	}
	if state.Has(StateDisabled) && ss.Disabled != nil {
		props = mergeProps(props, *ss.Disabled)
	}
	return props
}

func mergeProps(base, override StyleProps) StyleProps {
	if override.Background != (color.NRGBA{}) {
		base.Background = override.Background
	}
	if override.Foreground != (color.NRGBA{}) {
		base.Foreground = override.Foreground
	}
	if override.Border != (color.NRGBA{}) {
		base.Border = override.Border
	}
	if override.BorderWidth != 0 {
		base.BorderWidth = override.BorderWidth
	}
	if override.CornerRadius != 0 {
		base.CornerRadius = override.CornerRadius
	}
	if override.Elevation != 0 {
		base.Elevation = override.Elevation
	}
	if override.Opacity != 0 {
		base.Opacity = override.Opacity
	}
	if override.ScaleX != 0 {
		base.ScaleX = override.ScaleX
	}
	if override.ScaleY != 0 {
		base.ScaleY = override.ScaleY
	}
	return base
}

// Animator smoothly transitions style props between states over time.
type Animator struct {
	Duration time.Duration
	from     StyleProps
	to       StyleProps
	start    time.Time
	active   bool
}

// NewAnimator creates an animator with the given duration.
func NewAnimator(duration time.Duration) *Animator {
	return &Animator{Duration: duration}
}

// TransitionTo starts an animation toward new props, at the wall-clock
// time. Widgets call TransitionToAt with the frame time instead.
func (a *Animator) TransitionTo(current, target StyleProps) {
	a.TransitionToAt(time.Now(), current, target)
}

// TransitionToAt starts an animation toward new props at time now.
func (a *Animator) TransitionToAt(now time.Time, current, target StyleProps) {
	a.from = current
	a.to = target
	a.start = now
	a.active = true
}

// Current returns the current interpolated props, at the wall-clock time.
// The second return value is true if the animation is still in progress.
func (a *Animator) Current() (StyleProps, bool) { return a.CurrentAt(time.Now()) }

// CurrentAt returns the interpolated props at time now. The second return
// value is true if the animation is still in progress.
func (a *Animator) CurrentAt(now time.Time) (StyleProps, bool) {
	if !a.active {
		return a.to, false
	}
	t, done := progress(now, a.start, a.Duration)
	if done {
		a.active = false
		return a.to, false
	}
	return lerpProps(a.from, a.to, t), true
}

// Active returns whether the animator is currently transitioning.
// It turns false once the duration has elapsed, whether or not Current
// was called, so "invalidate while Active" loops always terminate.
func (a *Animator) Active() bool { return a.ActiveAt(time.Now()) }

// ActiveAt reports whether the animator is transitioning at time now.
func (a *Animator) ActiveAt(now time.Time) bool {
	if a.active && now.Sub(a.start) >= a.Duration {
		a.active = false
	}
	return a.active
}

// FloatAnimator smoothly transitions a single float value with easing.
// Useful for toggle positions, progress, opacity, etc.
//
// The methods without a time read the wall clock. ImmyGo's widgets call
// the At variants with the frame time (gtx.Now), so tests can move time.
type FloatAnimator struct {
	Duration time.Duration
	from     float32
	to       float32
	start    time.Time
	active   bool
	current  float32
}

// NewFloatAnimator creates a float animator.
func NewFloatAnimator(duration time.Duration, initial float32) *FloatAnimator {
	return &FloatAnimator{
		Duration: duration,
		current:  initial,
		to:       initial,
	}
}

// SetTarget starts animating toward a new value, at the wall-clock time.
func (fa *FloatAnimator) SetTarget(target float32) { fa.SetTargetAt(time.Now(), target) }

// SetTargetAt starts animating toward a new value at time now, from the
// value at that time.
func (fa *FloatAnimator) SetTargetAt(now time.Time, target float32) {
	if fa.to == target {
		return
	}
	fa.from = fa.ValueAt(now)
	fa.to = target
	fa.start = now
	fa.active = true
}

// Value returns the current interpolated value, at the wall-clock time.
func (fa *FloatAnimator) Value() float32 { return fa.ValueAt(time.Now()) }

// ValueAt returns the interpolated value at time now.
func (fa *FloatAnimator) ValueAt(now time.Time) float32 {
	if !fa.active {
		return fa.to
	}
	t, done := progress(now, fa.start, fa.Duration)
	if done {
		fa.active = false
		fa.current = fa.to
		return fa.to
	}
	fa.current = fa.from*(1-t) + fa.to*t
	return fa.current
}

// Active returns whether the animation is in progress. It turns false
// once the duration has elapsed, whether or not Value was called, so
// "invalidate while Active" loops always terminate.
func (fa *FloatAnimator) Active() bool { return fa.ActiveAt(time.Now()) }

// ActiveAt reports whether the animation is in progress at time now.
func (fa *FloatAnimator) ActiveAt(now time.Time) bool {
	if fa.active && now.Sub(fa.start) >= fa.Duration {
		fa.active = false
		fa.current = fa.to
	}
	return fa.active
}

// ColorAnimator smoothly transitions between colors.
type ColorAnimator struct {
	Duration time.Duration
	from     color.NRGBA
	to       color.NRGBA
	start    time.Time
	active   bool
}

// NewColorAnimator creates a color animator.
func NewColorAnimator(duration time.Duration, initial color.NRGBA) *ColorAnimator {
	return &ColorAnimator{
		Duration: duration,
		to:       initial,
	}
}

// SetTarget starts animating toward a new color, at the wall-clock time.
func (ca *ColorAnimator) SetTarget(target color.NRGBA) { ca.SetTargetAt(time.Now(), target) }

// SetTargetAt starts animating toward a new color at time now, from the
// color at that time.
func (ca *ColorAnimator) SetTargetAt(now time.Time, target color.NRGBA) {
	if ca.to == target {
		return
	}
	ca.from = ca.ValueAt(now)
	ca.to = target
	ca.start = now
	ca.active = true
}

// Value returns the current interpolated color, at the wall-clock time.
func (ca *ColorAnimator) Value() color.NRGBA { return ca.ValueAt(time.Now()) }

// ValueAt returns the interpolated color at time now.
func (ca *ColorAnimator) ValueAt(now time.Time) color.NRGBA {
	if !ca.active {
		return ca.to
	}
	t, done := progress(now, ca.start, ca.Duration)
	if done {
		ca.active = false
		return ca.to
	}
	return lerpColor(ca.from, ca.to, t)
}

// Active returns whether the animation is in progress. It turns false
// once the duration has elapsed, whether or not Value was called, so
// "invalidate while Active" loops always terminate.
func (ca *ColorAnimator) Active() bool { return ca.ActiveAt(time.Now()) }

// ActiveAt reports whether the animation is in progress at time now.
func (ca *ColorAnimator) ActiveAt(now time.Time) bool {
	if ca.active && now.Sub(ca.start) >= ca.Duration {
		ca.active = false
	}
	return ca.active
}

// progress returns how far an animation that started at start and lasts d
// has got at time now, eased out (cubic), and whether it has finished. A
// time before the start reads as the start.
func progress(now, start time.Time, d time.Duration) (t float32, done bool) {
	elapsed := now.Sub(start)
	if elapsed >= d {
		return 1, true
	}
	if elapsed < 0 {
		elapsed = 0
	}
	t = float32(elapsed) / float32(d)
	return 1 - (1-t)*(1-t)*(1-t), false
}

func lerpProps(a, b StyleProps, t float32) StyleProps {
	return StyleProps{
		Background:   lerpColor(a.Background, b.Background, t),
		Foreground:   lerpColor(a.Foreground, b.Foreground, t),
		Border:       lerpColor(a.Border, b.Border, t),
		BorderWidth:  unit.Dp(lerpFloat(float32(a.BorderWidth), float32(b.BorderWidth), t)),
		CornerRadius: unit.Dp(lerpFloat(float32(a.CornerRadius), float32(b.CornerRadius), t)),
		Opacity:      lerpFloat(a.Opacity, b.Opacity, t),
		ScaleX:       lerpFloat(a.ScaleX, b.ScaleX, t),
		ScaleY:       lerpFloat(a.ScaleY, b.ScaleY, t),
	}
}

func lerpColor(a, b color.NRGBA, t float32) color.NRGBA {
	return color.NRGBA{
		R: uint8(lerpFloat(float32(a.R), float32(b.R), t)),
		G: uint8(lerpFloat(float32(a.G), float32(b.G), t)),
		B: uint8(lerpFloat(float32(a.B), float32(b.B), t)),
		A: uint8(lerpFloat(float32(a.A), float32(b.A), t)),
	}
}

func lerpFloat(a, b, t float32) float32 {
	return a*(1-t) + b*t
}
