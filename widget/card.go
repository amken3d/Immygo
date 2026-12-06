package widget

import (
	"image"

	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

// Card is a surface container with elevation and rounded corners,
// inspired by Avalonia's Border with shadow. Features a hover-lift
// animation that raises the card when the mouse enters.
type Card struct {
	CornerRadius unit.Dp
	Elevation    int
	Padding      unit.Dp
	Hoverable    bool
	child        layout.Widget
}

// NewCard creates a card with default Fluent Design appearance.
//
// CornerRadius and Padding default to theme tokens (th.Corner.MD,
// th.Space.LG) when left at zero. Use WithCornerRadius / WithPadding
// to override.
func NewCard() *Card {
	return &Card{
		Elevation: 1,
		Hoverable: true,
	}
}

// WithCornerRadius sets the corner radius.
func (c *Card) WithCornerRadius(r unit.Dp) *Card {
	c.CornerRadius = r
	return c
}

// WithElevation sets the shadow elevation.
func (c *Card) WithElevation(e int) *Card {
	c.Elevation = e
	return c
}

// WithPadding sets the inner padding.
func (c *Card) WithPadding(p unit.Dp) *Card {
	c.Padding = p
	return c
}

// WithHoverable enables or disables the hover-lift effect.
func (c *Card) WithHoverable(h bool) *Card {
	c.Hoverable = h
	return c
}

// Child sets the card content.
func (c *Card) Child(w layout.Widget) *Card {
	c.child = w
	return c
}

// Layout renders the card.
func (c *Card) Layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	cornerR := c.CornerRadius
	if cornerR == 0 {
		cornerR = th.Corner.MD
	}
	pad := c.Padding
	if pad == 0 {
		pad = th.Space.LG
	}
	radius := gtx.Dp(cornerR)
	currentElev := c.Elevation
	// The card is at least as large as its minimum constraints: a card
	// given a fixed width, or a share of a row, fills it rather than
	// drawing its surface only as wide as its content. (layout.Stack lays
	// out Stacked children without a minimum, so it has to be applied to
	// the content's size here for the surface below to pick it up.)
	minSize := gtx.Constraints.Min

	return layout.Stack{}.Layout(gtx,
		// Shadow + background
		layout.Expanded(func(gtx layout.Context) layout.Dimensions {
			size := gtx.Constraints.Min

			// Shadow
			drawShadow(gtx, size, radius, currentElev)

			// Surface fill
			fillRect(gtx, th.Palette.Surface, size, radius)

			// Border
			strokeRect(gtx, th.Palette.OutlineVariant, size, radius, 0.5)

			return layout.Dimensions{Size: size}
		}),
		// Content
		layout.Stacked(func(gtx layout.Context) layout.Dimensions {
			inset := layout.UniformInset(pad)
			var dims layout.Dimensions
			if c.child != nil {
				dims = inset.Layout(gtx, c.child)
			} else {
				padding := gtx.Dp(pad)
				dims = layout.Dimensions{Size: image.Point{X: padding * 2, Y: padding * 2}}
			}
			dims.Size.X = max(dims.Size.X, minSize.X)
			dims.Size.Y = max(dims.Size.Y, minSize.Y)
			return dims
		}),
	)
}

// Divider draws a horizontal line separator.
type Divider struct {
	Thickness unit.Dp
}

// NewDivider creates a divider.
func NewDivider() *Divider {
	return &Divider{Thickness: 1}
}

// Layout renders the divider.
func (d *Divider) Layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	thick := gtx.Dp(d.Thickness)
	size := image.Point{X: gtx.Constraints.Max.X, Y: thick}
	fillRect(gtx, th.Palette.OutlineVariant, size, 0)
	return layout.Dimensions{Size: size}
}
