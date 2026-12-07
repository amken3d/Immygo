package ui

import (
	"gioui.org/layout"

	"github.com/amken3d/immygo/theme"
)

// Views that cover the window (a drawer, a snackbar, a dialog) are drawn
// after the rest of the frame, against the whole area the frame was given,
// wherever they are laid out in the view tree. Laid out in place they would measure
// "the window" from the space their parent gives them: at the end of a
// VStack below a full page, that is the empty space under the page, and
// they would be drawn off-screen.
var overlays struct {
	active bool                       // a frame root is collecting overlays
	draw   []func(gtx layout.Context) // queued for the end of the frame
}

// layoutRoot lays out v as the root of a frame, then draws the overlays
// queued while doing so, in order, on top. An overlay queued while the
// overlays are drawn (a dialog inside a drawer) is drawn after them. Inside
// another root (Layout called by a view) it only lays v out: the outer root
// draws the overlays, over the whole window.
func layoutRoot(gtx layout.Context, th *theme.Theme, v View) layout.Dimensions {
	if overlays.active {
		return v.layout(gtx, th)
	}
	overlays.active, overlays.draw = true, nil
	defer func() {
		overlays.active, overlays.draw = false, nil
		frameEpoch.Add(1)
	}()
	dims := v.layout(gtx, th)
	for i := 0; i < len(overlays.draw); i++ {
		overlays.draw[i](gtx)
	}
	return dims
}

// hideOverlays drops the overlays queued since mark, the length of the
// queue before a view was laid out into a recording that is thrown away.
func hideOverlays(mark int) {
	if mark < len(overlays.draw) {
		overlays.draw = overlays.draw[:mark]
	}
}

// overlay queues draw for the end of the frame and reports true, or
// reports false when the view is not inside a frame root, in which case
// the caller draws in place.
func overlay(draw func(gtx layout.Context)) bool {
	if !overlays.active {
		return false
	}
	overlays.draw = append(overlays.draw, draw)
	return true
}
