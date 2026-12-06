# Testing

An ImmyGo view can be checked inside `go test`, with no window, no display
and no GPU. The same tests run on your machine, in CI and in a coding
agent's sandbox, so mistakes show up before anyone opens the app.

Two functions do the work:

- **`ui.CheckView`** lays a view out for enough frames that every
  `IMMYGO_DEBUG` check can fire, and returns the warnings it would print.
- **`ui.Layout`** lays a view out once into a `layout.Context` you make,
  and returns its size.

## What the checks catch

`ui.CheckView` reports the two mistakes that break an ImmyGo app without
breaking the build:

- **A stateful widget made inside the build function.** An `Input`,
  `Toggle`, `Slider`, `Dropdown`, `DataGrid`, `Dialog` and the like keep
  state inside them. Made in build, a fresh one replaces them every frame:
  typed text vanishes and sliders snap back. (`Navigator` and `Confirm`
  reset the same way but are not reported.)
- **Build changing a `State` on every frame.** Each change asks for another
  frame, so the window redraws forever and never goes idle.

`ui.Layout` checks sizes: that the view fills the window, or that a column
is as wide as you meant.

## The tests `immygo new` writes

A project made with `immygo new` has a `New()` function that returns the
build function and the theme, and a `main_test.go` that checks both:

```go
package main

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/ui"
)

// The view builds without IMMYGO_DEBUG warnings: no stateful widget made
// inside the build function, no State changed while building.
func TestNoDebugWarnings(t *testing.T) {
	build, themeRef := New()
	if w := ui.CheckView(themeRef.Get(), image.Pt(800, 600), 0, build); len(w) > 0 {
		t.Fatal(w)
	}
}

// The view lays out offscreen, with no window or GPU, and fills the window.
func TestLayoutFillsWindow(t *testing.T) {
	build, themeRef := New()
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(800, 600)),
		Now:         time.Now(),
	}
	if d := ui.Layout(gtx, themeRef.Get(), build()); d.Size != image.Pt(800, 600) {
		t.Fatalf("size = %v, want 800x600", d.Size)
	}
}
```

For an existing app, move the code that `main` passes to `ui.Run` into a
`New()` like this, and copy the file.

Sizes are in pixels at one pixel per dp. `CheckView` with `0` frames runs
the 31 frames its checks need. It changes package-wide debug state while it
runs, so do not call it from parallel tests (`t.Parallel`).

## What they do not check

These tests see warnings and sizes, not pixels: colours, fonts and how the
view looks are not checked. A later release adds screenshots for that
(`immygo snap`).

## Running them in CI

`go test ./...` is all it takes. No display server, virtual framebuffer or
GPU is needed. On Linux the build itself still needs Gio's development
packages, the same ones as for building the app (they include Mesa's EGL
and GLES libraries):

```bash
sudo apt-get install -y libwayland-dev libx11-dev libx11-xcb-dev \
  libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev \
  libxcursor-dev libvulkan-dev
```

ImmyGo's own CI runs its tests this way on GitHub Actions.

## With a coding agent

`immygo new` and `immygo agent init` write an `AGENTS.md` whose run-and-test
commands include `go test ./...`, so an agent that runs them sees these
warnings itself. See [AI](ai.md) and the README's section on coding agents.
