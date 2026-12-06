package main

import (
	"time"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

var label string // written by a goroutine, read by build: never redraws

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentLight())
	go func() {
		for t := range time.Tick(time.Second) {
			label = t.Format(time.TimeOnly)
		}
	}()
	build = func() ui.View { return ui.Centered(ui.Text(label).Display()) }
	return build, themeRef
}

func main() {
	build, themeRef := New()
	ui.Run("Clock", build, ui.WithThemeRef(themeRef))
}
