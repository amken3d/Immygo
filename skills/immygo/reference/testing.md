# Testing interactions

`github.com/amken3d/immygo/ui/uitest` drives a view from `go test` the way
a person would: it finds widgets by the text they show, clicks, types,
presses keys, scrolls, drags, hovers and right-clicks, and moves time
forward. It needs no window, display or GPU, so the same tests run on a
laptop, in CI and in an agent's sandbox. Every function is listed in
`uitest.md`.

`ui.CheckView` (see `pitfalls.md`) only checks that a view builds without
`IMMYGO_DEBUG` warnings. Use `uitest` to check what the app does.

## A complete test

```go
package app

import (
	"testing"

	"gioui.org/io/key"

	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/ui/uitest"
)

func TestSaveName(t *testing.T) {
	// Stateful widgets are made once, outside build, as in the app.
	name := ui.Input().Placeholder("Name")
	dark := ui.Toggle(false).Label("Dark mode")
	saved := ""

	app := uitest.New(t, func() ui.View {
		return ui.VStack(
			name,
			dark,
			ui.Button("Save").OnClick(func() { saved = name.Value() }),
			ui.Text("Hello, "+name.Value()),
		)
	})

	app.Type("Name", "Ada")    // the Input, found by its placeholder
	app.Press(key.NameReturn)  // to the focused Input
	app.Click("Dark mode")     // the Toggle, found by its Label
	app.Click("Save")

	if saved != "Ada" {
		t.Errorf("saved %q, want Ada", saved)
	}
	if !app.Has("Hello, Ada") {
		t.Error("the greeting did not update")
	}
	if !app.Find("Dark mode").Selected {
		t.Error("the toggle is not on")
	}
}
```

## Finding widgets

Every action and `Find`, `FindAll` and `Has` take a label, matched exactly.
A label is the text a person sees:

- a `Button`'s, `Checkbox`'s, radio option's, tab's or list row's text;
- any `Text`;
- an `Input`'s placeholder, or its `Label`.

A control labelled like a caption beside it (`ui.HStack(ui.Text("Dark mode"),
toggle.Label("Dark mode"))`) is found as the control. Widgets with no text
of their own need a `Label`, which is not drawn; on a `Style`d control it
names the one control inside:

```go
volume := ui.Slider(0, 100, 50).Label("Volume")
star := ui.Icon(ui.IconStar).OnTap(func() {}).Label("Favourite")
```

`Find` returns a `uitest.Node`: `Label`, `Role` (`RoleButton`,
`RoleCheckBox`, `RoleEditor`, `RoleRadioButton`, `RoleSwitch` or
`RoleOther` for plain text), `Selected` (checked, on, or the current tab,
item or row), `Disabled` and `Bounds` in dp.

When there is no match, or more than one, the test fails and lists what
is on screen:

```text
uitest: no "Sav" on screen; found "Save" (Button), "Name" (Editor), "Dark mode" (Switch, on)
```

Only what a person could see counts: a view inside `ui.Visible(false, ...)`,
a dialog that is not shown, and anything outside the window or scrolled out
of a scroll area are not found.

## Acting

| Call | Does |
|---|---|
| `Click(label)` | presses and releases the primary button on a control |
| `RightClick(label)` | the same with the secondary button (context menus) |
| `Hover(label)` | moves the pointer over it and leaves it there |
| `Type(label, text)` | clicks an input and appends `text` at its end |
| `Clear(label)` | deletes all the text in an input |
| `Press(key.Name, mods...)` | a key, to the focused widget |
| `Scroll(label, dx, dy)` | scrolls what is under it; `dy > 0` shows what is below |
| `Drag(label, dx, dy)` | presses at its centre, moves by `dx, dy`, releases |
| `ClickAt(x, y)` | clicks a point in the window, for things with no label |

`Click` fails on plain text ("is not clickable"), `Type` and `Clear` on
anything but an input ("is not a text input"), and every action on a
disabled widget ("is disabled").

## Time

Time moves only when the test calls `Advance`. Animations (a dialog fading
in or out, a dropdown or date picker opening, a drawer sliding, a snackbar
timing out) finish when the test says so, however fast or slow the machine
is. Advance after opening something and after closing it:

```go
package app

import (
	"testing"
	"time"

	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/ui/uitest"
	"github.com/amken3d/immygo/widget"
)

func TestDeleteAsks(t *testing.T) {
	var got widget.DialogResult
	dlg := ui.Dialog("Delete file?").OnResult(func(r widget.DialogResult) { got = r })
	app := uitest.New(t, func() ui.View { return ui.VStack(ui.Text("files"), dlg) })

	dlg.Show()
	app.Advance(300 * time.Millisecond) // the fade-in
	app.Click("OK")
	if got != widget.DialogOK {
		t.Errorf("result %v, want OK", got)
	}
}
```

`uitest.Start(t0)` fixes the clock's start, for anything that shows today's
date. `Now` returns the clock; `Frame` runs exactly one frame.

## Frames and warnings

Each action, and each lookup, first runs frames until the app is idle, so
changes made by handlers, by `Post` and by the test itself (`dlg.Show()`,
`s.Set(5)`) are on screen when the test looks. If something changes a
`State` on every frame, the test fails with "the UI did not settle".

`IMMYGO_DEBUG` checks run during the test; a warning fails it. Pass
`uitest.AllowWarnings()` to accept them.

## One app at a time

`ui` keeps its frame state in package variables, so one `App` runs at a
time and a test may create only one; a subtest cannot create one while its
parent has one. Call `t.Parallel()` before `uitest.New`, not after, and do
not call `ui.CheckView` in a test that has an App: either would wait for a
lock that is never released (after 10 s a message on stderr says so). Tests that use `uitest` (or
`ui.CheckView`) wait for each other, even with `t.Parallel()`. Build views
other than stateful widgets inside the build function: a `ui.Button` is
shared by every button with the same label, so one made outside build in
two parallel tests is shared between them.

## What it does not check

Pixels: colours, fonts and how things look. There is no double click, and
one window per test.
