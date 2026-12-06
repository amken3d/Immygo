package main

import (
	"time"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentLight())
	now := ui.NewState(time.Now())
	go func() {
		for t := range time.Tick(time.Second) {
			now.Set(t)
		}
	}()
	build = func() ui.View {
		return ui.Centered(ui.Text(now.Get().Format(time.TimeOnly)).Display())
	}
	return build, themeRef
}

func main() {
	build, themeRef := New()
	ui.Run("Clock", build, ui.WithThemeRef(themeRef))
}
