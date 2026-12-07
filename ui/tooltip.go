package ui

import (
	"gioui.org/layout"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/widget"
)

// TooltipView wraps a child view with a hover tooltip.
type TooltipView struct {
	tip   *widget.Tooltip // the hover state when there is no frame clock
	child View
	site  uintptr // where the view was made; keys its hover state
}

// Tooltip wraps a view with a hover tooltip.
//
//	ui.Tooltip("Save changes",
//	    ui.Icon(ui.IconDownload),
//	)
func Tooltip(text string, child View) *TooltipView {
	return &TooltipView{
		tip:   widget.NewTooltip(text),
		child: child,
		site:  callSite(2),
	}
}

// --- Modifier bridge ---

func (t *TooltipView) Padding(dp unit.Dp) *Styled { return Style(t).Padding(dp) }

func (t *TooltipView) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	// The hover state is kept across frames by call site, so a tooltip made
	// anew in every build still shows.
	tip := tooltipStates.get(gtx, t.site)
	if tip == nil {
		tip = t.tip
	}
	tip.Text = t.tip.Text
	tip.WithChild(func(gtx layout.Context) layout.Dimensions {
		return t.child.layout(gtx, th)
	})
	return tip.Layout(gtx, th)
}
