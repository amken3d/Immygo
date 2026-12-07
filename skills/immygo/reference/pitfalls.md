# ImmyGo pitfalls

Each entry is **symptom → cause → fix**. Run the app with `IMMYGO_DEBUG=1`
first: the two warnings it prints are at the end of this file.

## Since v0.1.7: redraw on demand

### Data from a goroutine or timer does not show until the mouse moves

**Cause.** `ui.Run` draws only when something asks for a frame: input,
`State.Set`/`Update`, `ThemeRefValue.Set`, `ui.Post` or `ui.Invalidate()`.
Writing a plain variable asks for nothing (and races with build).

**Fix.** Keep the data in a `ui.State`, or change it inside `ui.Post`:

```go
status := ui.NewState("starting")
var count int // read by build
go func() {
	status.Set("running")         // State: safe from any goroutine, redraws
	ui.Post(func() { count++ })   // plain variable: change it on the UI goroutine
}()
```

`ui.ContinuousRedraw()` brings back the old redraw-every-frame behaviour;
use it only for content that changes every frame anyway.

### An animation freezes, or moves only while the pointer moves

**Cause.** A build function that animates by itself (a clock, a moving
trace) no longer gets frames for free.

**Fix.** Call `ui.Invalidate()` in build while the animation runs, and stop
calling it when it ends, so the app can go idle:

```go
start := time.Now()
ui.Run("Fade", func() ui.View {
	p := min(time.Since(start).Seconds()/2, 1)
	if p < 1 {
		ui.Invalidate()
	}
	return ui.Text(fmt.Sprintf("%.0f%%", p*100))
})
```

### The window keeps redrawing while nothing happens (`IMMYGO_FRAMESTATS=1` is not 0)

**Cause.** Build changes a `State` (each `Set` asks for the next frame), or
calls `ui.Invalidate()` unconditionally, or `ui.ContinuousRedraw()` is on.

**Fix.** See "the build function changed a State" below; make
`ui.Invalidate()` conditional on the animation running.

## Since v0.1.7: sizes

### A text field is narrower than before and does not grow as you type

**Cause.** Text fields are 200dp wide (`widget.DefaultTextFieldWidth`)
unless their container gives them a width. Longer text scrolls; a longer
placeholder is cut with "…".

**Fix.** `.Width()` or a `ui.Flex` share sets the width exactly;
`.MinWidth()` only widens. Multi-line fields take the full width.

```go
query := ui.Input().Placeholder("Search the whole catalogue")
bar := ui.HStack(ui.Flex(1, query), ui.Button("Go")).Spacing(ui.SpaceSm)
narrow := query.Width(120)
```

### A button or card in `ui.Flex` stretches instead of fitting its content

**Cause.** A child of `ui.Flex` gets exactly its share of the stack, as in
Gio's `layout.Flexed`; it no longer shrinks to its content. A card given a
width or a share draws its surface over all of it.

**Fix.** Take the child out of `Flex` and let a `ui.Spacer()` take the rest:

```go
toolbar := ui.HStack(ui.Button("New"), ui.Button("Open"), ui.Spacer(), ui.Text("Saved"))
```

### `ui.Polyline` is short in a tall column

**Cause.** Without a height it is 120dp tall.

**Fix.** `.Height(dp)`, or give it a share: `ui.Flex(1, ui.Card(ui.Expanded(line)))`.

### Text looks lighter than before

**Cause.** Default weights dropped one step (body Regular, titles Medium,
headlines SemiBold) and FluentLight text is #1B1B1F, not pure black.

**Fix.** Set your own weights on the theme, for example
`th.Typo.BodyMedium.Weight = font.Medium` (package `gioui.org/font`), or
your own `th.Palette.OnBackground`.

### Node-canvas graphs saved earlier spread out

**Cause.** Node positions are now in dp, like sizes. Graphs saved on a
display scaled above 1 stored pixel positions.

**Fix.** Divide saved positions by the old display scale once. Graphs
saved at scale 1 are unaffected; `PanX`/`PanY` are still pixels.

### A "redraw while active" loop now ends early

**Cause.** `Active()` on `style.Animator`, `FloatAnimator` and
`ColorAnimator` turns false once the duration has passed, even if the value
was never read.

**Fix.** Nothing to do for the usual `if a.Active() { ui.Invalidate() }`;
code that relied on `Active()` staying true must keep its own flag.

## Since v0.1.9: hidden views, Translate and the frame clock

### A view wrapped in `ui.Visible(false, ...)` disappeared

**Cause.** `Visible(false)` used to draw the view anyway (and let it take
clicks). It now keeps only its space, as documented.

**Fix.** If the view should show, drop the `Visible` wrapper or pass
`true`.

### A view moved after upgrading

**Cause.** `ui.Translate(x, y, v)` did nothing before; it now draws `v`
moved by `x, y` (its space in the parent stays where it was).

**Fix.** Remove `Translate` calls that were not meant to move anything.

### In an offscreen render or a hand-made Gio loop, dialogs and dropdowns never open

**Cause.** Widgets animate on `gtx.Now`, the frame time. A
`layout.Context` built by hand without `Now` holds every animation at its
start.

**Fix.** Set `Now: time.Now()` (or your frame time) in the context.
`ui.Layout` does this for you when `Now` is zero; code that calls
`widget` layouts directly must do it itself.

## Widgets

### Typed text vanishes, a slider snaps back, a dropdown will not stay open

**Cause.** The widget is created inside the build function, so a fresh one
with its initial value replaces it every frame.

**Fix.** Create it once, outside build (in `New()`), and use the same value
in build:

```go
volume := ui.Slider(0, 100, 50) // once
ui.Run("Mixer", func() ui.View {
	return ui.VStack(volume, ui.Text(fmt.Sprintf("%.0f", volume.Value())))
})
```

`IMMYGO_DEBUG` (and `ui.CheckView`) warn when any of these is made in
build. Two are not reported: `ui.Navigator` and `ui.Confirm` reset just as
surely, but silently.

### `Show()` on a dialog does nothing

**Cause.** The dialog is not in the view tree, so it is never drawn.

**Fix.** Put it anywhere in the tree, for example after the page:
`ui.VStack(page, dlg)`. Dialogs, drawers and snackbars are drawn over the
whole window after everything else, wherever they are laid out, and take
no room (inside `ui.Visible(false, …)` they are hidden with the rest).
See the dialog recipe.

### A `Navigator` shows a blank page

**Cause.** It starts with no page; `Route` only registers one.

**Fix.** Open the first page once with `nav.Replace("home")` after adding
the routes, then `Push` and `Pop` from handlers.

### A view looks right in the app but has no background in a test

**Cause.** `ui.Layout` draws only the view; `ui.Run` fills the window with
the theme's background first.

**Fix.** In an offscreen render, paint `th.Palette.Background` before
calling `ui.Layout`. Tests that check sizes or warnings need nothing.

## Testing with uitest

### `uitest: no "Volume" on screen`, but the slider is there

**Cause.** A `Toggle`, `Slider` or icon button shows no text, so it has no
label to find it by.

**Fix.** Give it one; it is not drawn: `ui.Slider(0, 100, 50).Label("Volume")`,
`ui.Icon(ui.IconStar).OnTap(fav).Label("Favourite")`.

### A dropdown's options, a dialog or a drawer are not on screen after `Click` or `Show`, or still on screen after closing

**Cause.** They open and close with an animation, and in a test time moves
only when the test says so.

**Fix.** Call `app.Advance(time.Second)` after opening or closing them. A
snackbar's timeout is moved the same way.

### A scroll position or hover moves to another view, or resets

**Cause.** A `Scroll`, `ScrollList`, `Tooltip` or `Button` made inside the
build function keeps its state by the place in the code that made it and
how many views that place made before it in the frame. When a view made
at that place is added or removed before it, the state moves along; when
it is not laid out for a frame (a hidden tab), its state is dropped.

**Fix.** Make the view once, outside build, and reuse it: a view made once
keeps its own state, wherever and whenever it is laid out. Views in
different items of a `ScrollList` never take each other's state.

### `Click` fails with "2 matches", as on an open dropdown

**Cause.** Two things on screen have the label: an open dropdown shows the
chosen option both in its header and in its list, and rows often repeat a
button's label.

**Fix.** Click the one you mean by position:

```go no-compile
opts := app.FindAll("Green")
b := opts[len(opts)-1].Bounds // the list is drawn below the header
app.ClickAt(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2)
```

### A uitest test fails with `[IMMYGO_DEBUG] WARNING`

**Cause.** As in the app: usually a stateful widget made inside the build
function, which also makes the test itself unreliable.

**Fix.** Make it once, before `uitest.New`, as in the app. To accept the
warning instead, pass `uitest.AllowWarnings()`.

### Parallel uitest tests run one at a time

**Cause.** `ui` keeps its frame state in package variables, so `uitest` and
`ui.CheckView` run one app at a time; a test may create only one `App`.

**Fix.** Nothing to fix: they wait for each other.

### A uitest test hangs, or prints "waiting for ui's frame lock"

**Cause.** The test holding the lock cannot release it: it called
`ui.CheckView` while it has an App, or called `t.Parallel()` after
`uitest.New` (it pauses holding the lock). A subtest calling `uitest.New`
while its parent has an App fails at once instead.

**Fix.** Call `t.Parallel()` before `uitest.New`, run `CheckView` in a test
of its own, and give subtests the App, not their parent.

## IMMYGO_DEBUG warnings

### `[IMMYGO_DEBUG] WARNING: N stateful widget(s) constructed during frame F`

**Cause.** A stateful widget (`Input`, `Password`, `Search`, `Toggle`,
`Slider`, `Checkbox`, `RadioGroup`, `Dropdown`, `DatePicker`, `TabBar`,
`ListView`, `DataGrid`, `Tree`, `Accordion`, `ContextMenu`, `Drawer`,
`Dialog`, `Alert`, `SnackbarManager`, `Canvas` or `NodePalette`) is created
inside the build function, every frame after the first two.

**Fix.** Create it once outside build and capture it, as in "Typed text
vanishes" above. `ui.CheckView` returns this warning in a test.

### `[IMMYGO_DEBUG] WARNING: the build function changed a State on 30 frames in a row`

**Cause.** Build calls `Set` or `Update` on a `State`. Each change asks for
another frame, so the window redraws forever. The warning names the line.

**Fix.** Change state in event handlers or goroutines; compute derived
values in build without storing them. If build animates on purpose, call
`ui.Invalidate()` instead.

```go
items := ui.NewState([]string{"a", "b", "c"})
ui.Run("List", func() ui.View {
	n := len(items.Get()) // derived in build, not stored in another State
	return ui.Text(fmt.Sprintf("%d items", n))
})
```
