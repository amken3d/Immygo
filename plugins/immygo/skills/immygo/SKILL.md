---
name: immygo
description: Write, change or debug a Go GUI app with ImmyGo (github.com/amken3d/immygo), the declarative UI framework on Gio, for desktop and the browser. Use when code imports github.com/amken3d/immygo, when asked for a Go desktop, GUI or WebAssembly UI app, or when asked in a Go project for a lightweight desktop UI with no browser inside (an alternative to Electron or Tauri).
license: MIT
---

# ImmyGo

ImmyGo builds native and WebAssembly GUIs in plain Go. Most apps use only
the declarative `ui` package; it sits on Gio, which you rarely touch.

## Mental model

- A **build function** `func() ui.View` returns the whole screen as a tree of
  views (`ui.VStack`, `ui.HStack`, `ui.Text`, `ui.Button`, ...). It runs
  every frame, so it must be cheap and free of side effects.
- `ui.Run(title, build, options...)` opens the window and calls build. It
  **draws only when something changes**: input, an animation, `State.Set`,
  `ui.Post` or `ui.Invalidate()`. An idle app draws nothing.
- Data lives in `ui.State[T]` (`ui.NewState`, `Get`, `Set`, `Update`) or in
  widgets that keep their own value (`Input`, `Toggle`, `Slider`, ...).
- The theme comes through a `*ui.ThemeRefValue` (`ui.NewThemeRef`), so it
  can change while the app runs.

```go
package main

import (
	"fmt"

	"github.com/amken3d/immygo/ui"
)

func main() {
	count := ui.NewState(0)
	ui.Run("Counter", func() ui.View {
		return ui.VStack(
			ui.Text(fmt.Sprintf("Clicked %d times", count.Get())).Title(),
			ui.Button("Click").OnClick(func() { count.Update(func(n int) int { return n + 1 }) }),
		).Spacing(ui.SpaceMd).Padding(ui.SpaceLg)
	})
}
```

## Rules

<!-- rules:start -->
1. **Write UI with the declarative `ui` package.** Drop to Gio only inside a
   `ui.ViewFunc` when nothing in `ui` fits.

```go
custom := ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	return layout.Dimensions{Size: gtx.Constraints.Min} // raw Gio here
})
```

2. **Create stateful widgets once, outside the build function.** Inputs,
   toggles, sliders, checkboxes, radio groups, dropdowns, date pickers,
   tab bars, lists, data grids, trees, accordions, context menus, drawers,
   dialogs, snackbars and the navigator keep state inside them; made in
   build they reset every frame.

```go
name := ui.Input().Placeholder("Name") // once
ui.Run("App", func() ui.View { return ui.VStack(name) })
```

3. **Never change a `State` inside the build function.** It asks for another
   frame, so the window never goes idle. Change state in event handlers or
   goroutines; derive values in build without storing them.

```go
items := ui.NewState([]string{"a", "b"})
ui.Run("App", func() ui.View { return ui.Text(fmt.Sprint(len(items.Get()), " items")) })
```

4. **Change data from goroutines and timers with `ui.Post` or a
   `ui.State`**, never by writing a plain variable that build reads: nothing
   would ask for a frame, and views are not goroutine-safe.

```go
var last string // read by build
go func() { ui.Post(func() { last = time.Now().Format(time.TimeOnly) }) }()
```

5. **A view that animates by itself calls `ui.Invalidate()`** in build for
   as long as it moves; stop calling it and the app goes idle.

```go
paused := ui.Toggle(false)
ui.Run("Clock", func() ui.View {
	if !paused.Value() {
		ui.Invalidate() // keep drawing while running
	}
	return ui.VStack(ui.Text(time.Now().Format(time.StampMilli)), paused)
})
```

6. **A child of `ui.Flex` gets exactly its share** of the stack's length, so
   equal weights give equal sizes. To keep a child content-sized, leave it
   out of `Flex` and put a `ui.Spacer()` beside it.

```go
row := ui.HStack(ui.Flex(1, ui.Card(ui.Text("left"))), ui.Flex(1, ui.Card(ui.Text("right"))))
bar := ui.HStack(ui.Text("Title"), ui.Spacer(), ui.Button("Save"))
```

7. **Text fields are 200dp wide** unless given `.Width()` or a `ui.Flex`
   share; `.MinWidth()` only widens them. Longer text scrolls.

```go
email := ui.Input().Placeholder("Email")
row := ui.HStack(ui.Text("Email"), ui.Flex(1, email)) // fills the row
```

8. **Draw live lines with `ui.Polyline`**, not `clip.Stroke` in a
   `ViewFunc`. Points are in unit coordinates; it is 120dp tall unless given
   a height.

```go
samples := []float32{0.1, 0.5, 0.3, 0.8}
chart := ui.Polyline(len(samples), func(i int) (x, y float32) { return float32(i) / 3, 1 - samples[i] }).Height(150)
```

9. **Take colours and type from the theme, not literals:** text styles
   (`.Title()`, `.Caption()`), spacing tokens (`ui.SpaceSm` ... `ui.SpaceXL`)
   and palette colours through `ui.Themed`.

```go
warn := ui.Themed(func(th *theme.Theme) ui.View { return ui.Text("Disk almost full").Color(th.Palette.Error) })
```

10. **Expose `New() (build func() ui.View, themeRef *ui.ThemeRefValue)`** with
    the stateful widgets made inside it, and have `main` call `ui.Run`, so a
    test can lay the view out without a window.

```go
func New() (build func() ui.View, themeRef *ui.ThemeRefValue) {
	themeRef = ui.NewThemeRef(theme.FluentLight())
	name := ui.Input().Placeholder("Name")
	build = func() ui.View { return ui.VStack(ui.Text("Hello").Title(), name).Padding(ui.SpaceLg) }
	return build, themeRef
}
```
<!-- rules:end -->

`main` is then `build, ref := New(); ui.Run("App", build, ui.WithThemeRef(ref))`.

## Workflow

1. Run with `IMMYGO_DEBUG=1 go run .` and fix every `[IMMYGO_DEBUG]
   WARNING` (see `reference/pitfalls.md`).
2. `IMMYGO_FRAMESTATS=1 go run .` prints frames per second: an idle window
   must print 0. If it does not, something breaks rule 3, 4 or 5.
3. Test the view without a window or GPU. `ui.CheckView` lays it out for a
   few frames with the debug checks on and returns their warnings;
   `ui.Layout` lays it out once on your own `op.Ops`:

```go no-compile
package main // main_test.go, next to New()

import (
	"image"
	"testing"

	"github.com/amken3d/immygo/ui"
)

func TestNoDebugWarnings(t *testing.T) {
	build, ref := New()
	if w := ui.CheckView(ref.Get(), image.Pt(800, 600), 0, build); len(w) > 0 {
		t.Fatal(w)
	}
}
```

4. `go vet ./...` and `go test ./...`. For the browser,
   `GOOS=js GOARCH=wasm go build`.

## Looking things up

- `reference/api.md`: every function, type and method in `ui`, one line each
  with its signature. Search it before guessing a name.
- `go doc github.com/amken3d/immygo/ui <Name>` for the full documentation.
- `reference/recipes.md`: complete programs for a form with validation, a
  list and data grid, live data from a goroutine, a dialog, page navigation
  and theme switching.
- `reference/pitfalls.md`: symptoms, causes and fixes, including every
  behaviour change since v0.1.7 and every `IMMYGO_DEBUG` warning.
- `reference/testing.md`: testing what an app does with `ui/uitest`: find
  widgets by their text, click, type, press keys, move time.
- `reference/uitest.md`: every function, type and method in `ui/uitest`.
- Without this skill installed: `immygo docs [api|recipes|pitfalls|testing|uitest]`
  prints the same files.
