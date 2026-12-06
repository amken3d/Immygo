# Changelog

All notable changes to ImmyGo are listed here. Versions follow the git tags.

## Unreleased

This release changes how and when ImmyGo draws. Most apps need no changes,
but read **Behaviour changes** before upgrading: apps that update plain
variables from goroutines, and layouts that relied on text fields or cards
sizing to their content, can look different.

### Requirements

- Go 1.26 or later (required by yzma v1.30.0). Gio is now v0.10.3.

### Behaviour changes

- **Redraw on demand.** `ui.Run` now draws a frame only when something
  changes: input, a widget animation, `State.Set` / `State.Update`,
  `ThemeRefValue.Set`, `ui.Post` or `ui.Invalidate()`. An idle window draws
  nothing; before, every app redrew at the display's refresh rate.
  *Migration:* a goroutine or timer that changes a plain variable read by
  the build function no longer shows up on its own. Hand the change over
  with `ui.Post(func() { ... })`, or keep the data in a `ui.State`. A build
  function that animates by itself should call `ui.Invalidate()` while the
  animation runs. To get the old behaviour, pass `ui.ContinuousRedraw()` to
  `ui.Run`.
- **Text fields keep a fixed width.** A text field is 200dp wide
  (`widget.DefaultTextFieldWidth`) unless its container gives it a width,
  instead of being as wide as its placeholder and growing as you type.
  Longer text scrolls; a longer placeholder is truncated with "…".
  `.Width()` and `ui.Flex` set the width exactly; `.MinWidth()` only widens
  the field. Multi-line fields take the full width available.
  *Migration:* give fields that should be wider or narrower a `.Width()`,
  or `ui.Flex` to fill a row.
- **Flex children and cards fill their space.** A child of `ui.Flex` now
  gets exactly its share along the stack's axis (as in Gio's
  `layout.Flexed`) instead of shrinking to its content, so equal weights
  give equal sizes. A card given a fixed width or a flex share draws its
  surface over all of it.
  *Migration:* if a flex child should stay content-sized, take it out of
  `ui.Flex` and use a `ui.Spacer()` to absorb the remaining space.
- **Lighter default typography.** Body text is Regular instead of Medium,
  titles and labels Medium instead of SemiBold, headlines SemiBold instead
  of Bold. FluentLight draws text in soft black (#1B1B1F) instead of pure
  black. Both read cleaner with Gio's greyscale antialiasing.
  *Migration:* set your own `theme.Typography` or palette colours to keep
  the previous look.
- **Node canvas units on high-DPI displays.** Node positions are now in dp,
  like node sizes, so a graph lays out the same at every display scale.
  Before, positions were in pixels while sizes were in dp, so nodes
  overlapped at scales above 1. Graphs saved by an earlier version on a
  display with a scale above 1 now draw with their nodes further apart;
  graphs saved at scale 1 are unaffected. `PanX` / `PanY` are still in
  screen pixels.
- **`ui.Polyline` without a height is 120dp tall.** It used to take all the
  height available in short columns.
- **Animators.** `Active()` on `style.Animator`, `FloatAnimator` and
  `ColorAnimator` now turns false once the duration has passed, even if the
  value was never read, so "redraw while active" loops always end.

### Added

- `ui.Post(fn)`: runs a function on the UI goroutine at the start of the
  next frame and redraws. Use it to change plain variables or call view and
  widget methods from goroutines; those methods are not goroutine-safe.
- `ui.Invalidate()` and `ui.ContinuousRedraw()`.
- `ui.Layout(gtx, theme, view)`: lays out a view in your own Gio event
  loop or offscreen, without `ui.Run`.
- `IMMYGO_FRAMESTATS=1` prints frames drawn per second; an idle app prints 0.
- `IMMYGO_DEBUG=1` warns when the build function changes a `State` frame
  after frame, which keeps the window redrawing.
- `ui.Polyline` and `widget.StrokePolyline`: a cheap line through many
  points, for charts and traces that change every frame.
- DataGrid: `ScrollToRow`, `FirstVisibleRow` and `VisibleRows` on
  `widget.DataGrid` and `ui.DataGridView`, plus `widget.DataGrid.ScrollPosition`.
- `widget.RoundedRectOp` and `widget.RoundedRectStrokeOp`: rounded
  rectangle clips cached across frames.
- `widget.DefaultTextFieldWidth`.
- `benchmarks/uibench`: the same app in ImmyGo and GPUI with shared
  telemetry, and `go test -bench` frame benchmarks in `ui` and `widget`.
- `scripts/readme-gifs`: records the README's GIFs offscreen from
  scripted input.

### Performance

- Shapes that keep their size (card surfaces, borders, shadows, icons,
  checkmarks, chevrons) are recorded once and reused across frames, so Gio
  reuses their geometry.
- Fewer allocations per frame in modifiers, stacks and buttons.
- DataGrid keeps click state only for the rows in view, not for every row.

### Fixed

- `OnTap` on a view built inside the build function now registers taps: its
  gesture state used to be recreated every frame.
- Dialogs are centred again; the window's constraints stretched the dialog
  card and pinned it to the top-left.
- `IMMYGO_DEBUG` layout output now includes minimum and maximum heights;
  duplicate JSON tags dropped them.
- The dropdown arrow is sized in dp, so it is no longer half size on
  high-DPI displays.
- A 1.5dp polyline is drawn 1.5dp wide; it was rounded to 2px.
- The yzma provider's fallback prompt printed C string pointers instead of
  the messages.
- Radio buttons are drawn round, and rounded corners no longer bulge
  outwards: the curves approximating each corner had handles twice as long
  as they should be, so a full-radius outline came out as a square.
- Outlined circles and pills (unconnected node-canvas ports, among others)
  no longer have a short spur on one side.
