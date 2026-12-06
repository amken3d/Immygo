package main

import (
	"image"
	"time"

	"gioui.org/f32"

	"github.com/amken3d/immygo/examples/ui-showcase/showcase"
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

func pt(x, y int) image.Point { return image.Pt(x, y) }

// at is a point in dp.
func at(x, y float32) f32.Point { return f32.Pt(x, y) }

func showcaseApp() (func() ui.View, func() *theme.Theme) {
	build, ref := showcase.New()
	return build, ref.Get
}

// Positions in the showcase window, in dp.
var (
	tabForms    = at(121, 89)
	tabData     = at(249, 89)
	themePicker = at(608, 33)
	volumeKnob  = at(480, 369)
	notifyTgl   = at(913, 451)
	agreeBox    = at(34, 487)
	nameField   = at(150, 291)
	emailField  = at(150, 359)
)

// Theme picker entries, in showcase order.
const (
	fluentLight = iota
	fluentDark
	materialLight
	materialDark
	catppuccinLatte
	catppuccinMocha
	nordLight
	nordDark
)

// pickTheme opens the theme picker and chooses entry i.
func pickTheme(r *recorder, i int) {
	r.click(themePicker, 550*time.Millisecond)
	r.wait(250 * time.Millisecond)
	r.click(at(608, 69+36*float32(i)), 450*time.Millisecond)
}

// heroScene tours the showcase: controls, a form, the data grid, and two
// theme switches.
func heroScene() (func() ui.View, func() *theme.Theme, func(*recorder)) {
	build, th := showcaseApp()
	return build, th, func(r *recorder) {
		ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
		r.cursor = at(620, 300)
		r.wait(ms(300))

		r.moveTo(volumeKnob, ms(400))
		r.drag(at(770, 369), ms(600))
		r.click(notifyTgl, ms(400))
		r.click(agreeBox, ms(450))
		r.wait(ms(200))

		r.click(tabForms, ms(450))
		r.wait(ms(200))
		r.click(nameField, ms(400))
		r.typeText("Ada Lovelace", 0, ms(45))
		r.click(emailField, ms(350))
		r.typeText("ada@lovelace.dev", 0, ms(40))
		r.wait(ms(150))

		r.click(tabData, ms(500))
		r.wait(ms(400))

		pickTheme(r, fluentDark)
		r.wait(ms(800))
		pickTheme(r, catppuccinMocha)
		r.wait(ms(1000))
	}
}

// themesScene switches the showcase's Controls page between themes.
func themesScene() (func() ui.View, func() *theme.Theme, func(*recorder)) {
	build, th := showcaseApp()
	return build, th, func(r *recorder) {
		ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
		r.cursor = at(700, 260)
		r.wait(ms(500))
		pickTheme(r, fluentDark)
		r.wait(ms(700))
		pickTheme(r, catppuccinMocha)
		r.wait(ms(300))
		r.click(notifyTgl, ms(500))
		r.wait(ms(500))
		pickTheme(r, nordDark)
		r.wait(ms(300))
		r.click(notifyTgl, ms(500))
		r.wait(ms(400))
		pickTheme(r, nordLight)
		r.wait(ms(700))
		pickTheme(r, fluentLight) // back to the first frame, for a clean loop
		r.wait(ms(400))
	}
}
