package ui

import (
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/widget"
)

// ToggleView wraps a Toggle.
type ToggleView struct {
	toggle *widget.Toggle
}

// Toggle creates a toggle switch.
//
//	darkMode := ui.Toggle(false).OnChange(func(on bool) {
//	    fmt.Println("dark mode:", on)
//	})
//
// To read the value: darkMode.Value()
func Toggle(value bool) *ToggleView {
	markStatefulCtor()
	return &ToggleView{toggle: widget.NewToggle(value)}
}

// OnChange sets the change handler.
func (t *ToggleView) OnChange(fn func(bool)) *ToggleView {
	t.toggle.WithOnChange(fn)
	return t
}

// Value returns the current toggle state.
func (t *ToggleView) Value() bool {
	return t.toggle.Value
}

// SetValue sets the toggle state.
func (t *ToggleView) SetValue(on bool) {
	if t.toggle.Value != on {
		t.toggle.Value = on
		Invalidate()
	}
}

// Slim selects the dense variant: 28x14dp, 10dp knob. Use for inline
// placement in card headers or canvas node title bars.
func (t *ToggleView) Slim() *ToggleView {
	t.toggle.Variant = widget.ToggleSlim
	return t
}

// Label names the toggle for accessibility services and ui/uitest, which
// find it by this text. It is not drawn: put a Text beside the toggle for
// people to read.
//
//	ui.HStack(ui.Text("Dark mode"), ui.Toggle(false).Label("Dark mode"))
func (t *ToggleView) Label(text string) *ToggleView {
	t.toggle.Label = text
	return t
}

// --- Modifier bridge ---

func (t *ToggleView) Padding(dp unit.Dp) *Styled       { return Style(t).Padding(dp) }
func (t *ToggleView) Background(c color.NRGBA) *Styled { return Style(t).Background(c) }

func (t *ToggleView) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	debugEnter("Toggle", gtx)
	dims := t.toggle.Layout(gtx, th)
	debugLeave(dims)
	return dims
}
