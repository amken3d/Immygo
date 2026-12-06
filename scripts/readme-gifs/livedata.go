package main

import (
	"time"

	"github.com/amken3d/immygo/examples/live-data/livedata"
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

// liveDataScene records examples/live-data: scrolling the grid and jumping
// to row 50,000, the end and the top.
func liveDataScene() (func() ui.View, func() *theme.Theme, func(*recorder)) {
	build, th := livedata.New()

	script := func(r *recorder) {
		ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
		// The bottom bar's buttons sit 24dp above the window's bottom edge.
		bar := float32(r.cfg.size.Y) - 32
		r.cursor = at(520, 330)
		r.wait(ms(600))
		r.moveTo(at(470, 340), ms(300))
		r.scroll(2500, ms(1100))
		r.click(at(811, bar), ms(500)) // Row 50,000
		r.wait(ms(300))
		r.moveTo(at(470, 360), ms(400))
		r.scroll(2000, ms(800))
		r.click(at(904, bar), ms(500)) // End
		r.wait(ms(300))
		r.click(at(470, 410), ms(450)) // select a row
		r.wait(ms(300))
		r.click(at(709, bar), ms(500)) // Top
		r.wait(ms(500))
	}
	return build, func() *theme.Theme { return th }, script
}
