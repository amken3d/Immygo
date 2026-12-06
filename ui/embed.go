package ui

import (
	"gioui.org/layout"

	"github.com/amken3d/immygo/theme"
)

// Layout lays out v with theme th into gtx. It is for programs that run
// their own Gio event loop, or render offscreen, instead of calling Run:
// embedding ImmyGo views in an existing Gio window, or recording the
// README's GIFs (see scripts/readme-gifs).
//
//	for {
//	    switch e := w.Event().(type) {
//	    case app.FrameEvent:
//	        gtx := app.NewContext(&ops, e)
//	        ui.Layout(gtx, th, build())
//	        e.Frame(gtx.Ops)
//	    }
//	}
//
// Layout draws only the view: fill the background yourself if you need
// one. Run's frame scheduling does not apply, so the loop decides when to
// draw: State changes show up the next time it does. Without Run,
// Invalidate does nothing and functions passed to Post never run.
func Layout(gtx layout.Context, th *theme.Theme, v View) layout.Dimensions {
	if v == nil {
		return layout.Dimensions{}
	}
	return v.layout(gtx, th)
}
