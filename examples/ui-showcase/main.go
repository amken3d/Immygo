// Command ui-showcase demonstrates the full ImmyGo declarative ui package:
// every widget, theme switching and the node canvas, without a single Gio
// import. The app itself lives in the showcase package.
package main

import (
	"github.com/amken3d/immygo/examples/ui-showcase/showcase"
	"github.com/amken3d/immygo/ui"
)

func main() {
	build, themeRef := showcase.New()
	ui.Run(showcase.Title, build, ui.Size(960, 720), ui.WithThemeRef(themeRef))
}
