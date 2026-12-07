package ui

import (
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/widget"
)

// ButtonView renders a clickable button.
type ButtonView struct {
	label    string
	variant  widget.ButtonVariant
	disabled bool
	onClick  func()
	site     uintptr        // where the view was made; keys its click state
	own      *widget.Button // the button of a view made once, or with no frame clock
	made     uint64         // see madeThisFrame
}

// buttonSlot is a button's persistent widget. In Gio's immediate-mode
// model the Clickable must survive across frames to see clicks, but the
// build function makes a new ButtonView every frame, so the widget is kept
// by call site (see siteStore), and each repetition in a loop has its own.
// A ButtonView made once and kept keeps its own.
type buttonSlot struct{ btn *widget.Button }

var buttonStates siteStore[buttonSlot]

// Button creates a primary button.
//
//	ui.Button("Click Me").OnClick(func() { fmt.Println("clicked") })
//	ui.Button("Cancel").Secondary()
//	ui.Button("Delete").Outline()
func Button(label string) *ButtonView {
	return &ButtonView{label: label, variant: widget.ButtonPrimary, site: callSite(2), made: madeNow()}
}

// OnClick sets the click handler.
func (b *ButtonView) OnClick(fn func()) *ButtonView {
	b.onClick = fn
	return b
}

// Secondary sets the button to secondary style.
func (b *ButtonView) Secondary() *ButtonView {
	b.variant = widget.ButtonSecondary
	return b
}

// Outline sets the button to outline style.
func (b *ButtonView) Outline() *ButtonView {
	b.variant = widget.ButtonOutline
	return b
}

// TextButton sets the button to text-only style.
func (b *ButtonView) TextButton() *ButtonView {
	b.variant = widget.ButtonText
	return b
}

// Disabled disables the button.
func (b *ButtonView) Disabled() *ButtonView {
	b.disabled = true
	return b
}

// widget returns the button's persistent widget, configured for this frame.
func (b *ButtonView) widget(gtx layout.Context) *widget.Button {
	var btn *widget.Button
	var slot *buttonSlot
	if madeThisFrame(b.made) {
		slot = buttonStates.get(gtx, b.site)
	}
	if slot != nil {
		if slot.btn == nil {
			slot.btn = widget.NewButton(b.label)
		}
		btn = slot.btn
	} else {
		if b.own == nil {
			b.own = widget.NewButton(b.label)
		}
		btn = b.own
	}
	btn.Text = b.label
	btn.Variant = b.variant
	btn.Disabled = b.disabled
	btn.OnClick = b.onClick
	return btn
}

// --- Modifier bridge ---

func (b *ButtonView) Padding(dp unit.Dp) *Styled       { return Style(b).Padding(dp) }
func (b *ButtonView) Background(c color.NRGBA) *Styled { return Style(b).Background(c) }
func (b *ButtonView) Width(dp unit.Dp) *Styled         { return Style(b).Width(dp) }
func (b *ButtonView) Height(dp unit.Dp) *Styled        { return Style(b).Height(dp) }
func (b *ButtonView) MinWidth(dp unit.Dp) *Styled      { return Style(b).MinWidth(dp) }

func (b *ButtonView) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	debugEnter("Button", gtx)
	dims := b.widget(gtx).Layout(gtx, th)
	debugLeave(dims)
	return dims
}
