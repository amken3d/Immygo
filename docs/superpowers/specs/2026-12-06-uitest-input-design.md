# uitest: driving ImmyGo views from go test (input and clock)

Status: approved in conversation on 2026-12-06, written for review.
Phase 3 of the coverage plan. Screenshots and golden images are a second,
separate spec that plugs into the same `uitest.App`.

## Goal

A public package, `github.com/amken3d/immygo/ui/uitest`, that lets a Go test
build a `ui` view, act on it the way a person would (click, type, press keys,
scroll, drag, hover, right-click), move time forward, and check what the view
shows and what the app did. It runs inside `go test` with no display and no
GPU, on every OS that builds ImmyGo.

Who it is for: ImmyGo's own tests (most untested library code is input
handling), app developers, and AI coding agents working on ImmyGo apps.

Success:

- A test finds widgets by the text a person sees, not by coordinates.
- Results do not depend on machine speed: time only moves when the test
  says so.
- A failing lookup tells the reader what is on screen.
- With the interaction tests this phase adds, `ui` and `widget` each reach
  80% statement coverage, measured as CI measures it
  (`go test -coverpkg=./... ./...`).

Not in scope: screenshots and image comparison (the second spec),
end-to-end runs of a whole app window, more than one window, claims about
platform screen-reader support, and running uitest tests in parallel with
each other.

## What exists today

A probe of Gio's semantic tree (`input.Router.AppendSemantics`) for a
stack of widgets showed:

- Button, Checkbox, RadioGroup options, TabBar tabs, Dropdown and
  `Styled.OnTap` already produce a node with a click gesture and correct
  bounds, with their visible text as a child label node.
- Every node's class is `Unknown` except the Input's `Editor`. No node
  reports checked/selected or disabled state.
- Toggle and Slider have no label. An Input's placeholder is a sibling
  label, not the Input's label.
- A text's label node reports bounds that run past the text to the edge of
  the space it was given.
- About 40 animator call sites in `widget` read `time.Now()` through the
  `style` animators; the snackbar timer and the date picker's "today" also
  read the wall clock. Tests cannot move them forward.
- `ui` keeps package-level frame state: the redraw scheduler, the `Post`
  queue, tap state and the debug-check detectors.

## Part 1: widgets describe themselves (package `widget`, `ui`)

### Roles and state

Each interactive widget adds Gio semantic ops (`gioui.org/io/semantic`)
inside its own click area:

| Widget | Class | Selected | Enabled |
|---|---|---|---|
| Button, Badge with OnClick | Button | | false when disabled |
| TabBar tab, SideNav item, ListView row, TreeView row, DataGrid row, Dropdown option, Accordion header, ContextMenu entry | Button | the current/selected one | false when disabled |
| Checkbox | CheckBox | checked | |
| RadioGroup option | RadioButton | the chosen option | |
| Toggle | Switch | on | |
| Input, Password, Search | Editor | | false when disabled |
| Dropdown (closed) | Button | | false when disabled |

### Labels

- New method `Label(text string)` on `ToggleView`, `SliderView`,
  `InputView` and `Styled`. It sets the semantic label of the widget's
  control. It does not draw anything.
- An Input with no `Label` uses its placeholder as its label.
- `Styled.Label` labels the clickable area of `OnTap`, for icon buttons:
  `ui.Icon(ui.IconStar).OnTap(fav).Label("Favourite")`.
- `widget.Label` lays its text out inside a clip area of the text's own
  size, so a text's semantic node has the text's bounds.

These are additions. Nothing a user sees or clicks changes. `go generate
./skills` updates the API index; the CHANGELOG gets "Added" entries.

## Part 2: animations on the frame clock (package `style`, `widget`)

- `style.FloatAnimator` and `style.ColorAnimator` gain `SetTargetAt(now
  time.Time, v)`, `ValueAt(now) v` and `ActiveAt(now) bool`.
  `style.Animator` gains `TransitionToAt(now, current, target)`,
  `CurrentAt(now)` and `ActiveAt(now)`. The existing methods stay and call
  the new ones with `time.Now()`.
- Every ImmyGo widget calls the `At` variants with `gtx.Now`. In a running
  app Gio sets `gtx.Now` to the frame time, so animations look the same;
  all animations in one frame now read the same instant.
- An animation started outside layout (`Dialog.Show`, `Snackbar.Show`,
  `Drawer.Open` from an event handler or `Post`) starts at the first frame
  that lays the widget out, using that frame's `gtx.Now`.
- The snackbar's auto-dismiss timer and the date picker's "today" use
  `gtx.Now`.
- A test in `widget` fails if any non-test file in `widget` calls
  `time.Now` or `time.Since`, and the same for `ui` except where a clock
  starts: `Run`'s frame loop and `CheckView`. Comments do not count.

## Part 3: the uitest package

### API

```go
package uitest

func New(t testing.TB, build func() ui.View, opts ...Option) *App

type Option
func Size(w, h int) Option          // window size in dp, one pixel per dp; default 800×600
func Theme(th *theme.Theme) Option  // default theme.FluentLight()
func Start(t0 time.Time) Option     // frame clock start; default time.Now() at New
func AllowWarnings() Option         // do not fail on IMMYGO_DEBUG warnings

type App struct{ /* unexported */ }

// Finding. label is matched exactly against semantic labels: visible text,
// a widget's Label, or an Input's placeholder.
func (a *App) Find(label string) Node      // fails the test unless exactly one match
func (a *App) FindAll(label string) []Node
func (a *App) Has(label string) bool

// Acting. Each finds its target like Find, acts at the centre of its
// bounds, then settles (see below).
func (a *App) Click(label string)
func (a *App) RightClick(label string)
func (a *App) Hover(label string)
func (a *App) Type(label, text string)     // focus the editor, append text at the end
func (a *App) Clear(label string)          // focus the editor, delete all its text
func (a *App) Press(name key.Name, mods ...key.Modifiers) // to the focused widget
func (a *App) Scroll(label string, dx, dy int) // scroll whatever scrolls under label, in dp
func (a *App) Drag(label string, dx, dy int)   // press, move in steps, release, in dp
func (a *App) ClickAt(x, y int)            // for anything without a label, in dp

// Time and frames.
func (a *App) Advance(d time.Duration)
func (a *App) Frame()                      // exactly one frame, no settling
func (a *App) Now() time.Time

type Node struct {
	Label    string
	Role     Role
	Selected bool            // checked, on, or the current tab/item/row (Gio's term;
	                         // shown as "Checked" in the first sketch)
	Disabled bool
	Bounds   image.Rectangle // in dp
}

type Role int
const (
	RoleOther Role = iota
	RoleButton
	RoleCheckBox
	RoleEditor
	RoleRadioButton
	RoleSwitch
)
func (r Role) String() string
```

Key names come from `gioui.org/io/key` (`key.NameReturn`, `key.NameTab`,
`key.NameEscape`, the arrows, ...).

### Matching

- A label matches a semantic node whose label equals it exactly.
- The node a match resolves to is the nearest ancestor-or-self that is a
  control: it has a click gesture or the Editor class. Its role, state and
  bounds are the `Node`'s; `Node.Label` is the matched text.
- A text with no control around it resolves to its own node, role
  `RoleOther`. `Find` and `Has` work on it; `Click` and the other pointer
  actions fail with "not clickable".
- `Find` and every action fail the test (`t.Helper`, `t.Fatalf`) when there
  is no match or more than one, listing what is on screen:
  `uitest: no "Sav" on screen; found "Save" (Button), "Name" (Editor),
  "Dark mode" (Switch, on)`.

### Frames

- `Run`'s frame body moves into one unexported function in `ui`: start the
  frame (count it, run `Post`ed functions), build, paint the theme
  background, lay out, run the debug checks, end the frame. `Run` and
  `uitest` both call it; `uitest` reaches it through a package under
  `ui/internal/` that `ui` fills in at init.
- Input goes through a Gio `input.Router`, as in a window.
- Settling: after each action `uitest` runs frames at the current clock
  until no redraw is pending, the `Post` queue is empty and no settle frame
  is due. If that takes more than 100 frames the test fails with
  "uitest: the UI did not settle: something changes State on every frame".
- `Advance(d)` moves the clock to `Now()+d`. While the router reports a
  wakeup (an animation asked for a frame) it steps in 16 ms frames;
  otherwise it jumps to the end. Then it settles.
- Debug checks run as under `IMMYGO_DEBUG`. Each warning fails the test
  with `t.Errorf` when the test ends, unless `AllowWarnings` is given.

### Shared state

`ui`'s frame state is package-level. `New` takes a lock that lives in the
internal package and releases it in `t.Cleanup`, after resetting that state.
`CheckView` takes the same lock. Parallel tests that use `uitest` or
`CheckView` wait for each other instead of racing. The package doc says so.

## Testing

- `uitest`'s own tests: each action, matching (none, one, several,
  not clickable), the failure listing, settling and the 100-frame limit,
  `Advance` stepping and jumping, warnings failing a test and
  `AllowWarnings`, the lock.
- Part 1 tests in `ui`: the semantic tree of each widget has the role,
  state, label and bounds in the table.
- Part 2 tests in `style`: the `At` methods against fixed times; the old
  methods still animate. The `time.Now` guard test.
- Interaction tests in `ui`, as an external test package (`package ui_test`
  importing `ui/uitest`): typing and submitting in an Input; Checkbox,
  Toggle and RadioGroup; choosing in a Dropdown; picking a date; sorting and
  selecting in a DataGrid; selecting in ListView, TreeView, TabBar and
  SideNav; scrolling a ScrollList; dragging a Slider and a canvas node;
  opening a ContextMenu; hovering a Tooltip; Dialog OK and Cancel; Drawer
  and Snackbar timing with `Advance`; Navigator push and back; Accordion.
- Coverage: `ui` ≥ 80% and `widget` ≥ 80% with `-coverpkg=./...`.

## Docs

- Skill: a reference page "Testing interactions" (`skills/immygo/reference/`)
  and pitfalls (label your Toggles and Sliders; create stateful widgets
  outside build or the test fails; time only moves with `Advance`; uitest
  tests do not run in parallel). Its Go blocks are type-checked like the
  others.
- `docs/testing.md`: a section on `uitest`.
- The API index also covers `ui/uitest` (a second `go:generate` line in
  `skills/embed.go`, output `skills/immygo/reference/uitest.md`).
- CHANGELOG "Added": `uitest`, the `Label` methods, the `style` `At`
  methods, widgets reporting roles and state.

## Delivery

Two PRs:

1. Parts 1 and 2: roles, state and labels; animations on the frame clock;
   their tests; CHANGELOG; API index.
2. Part 3: `uitest`, the shared frame step, the interaction tests, docs.

Each passes `go build ./...`, `go vet ./...`, `go test ./...`, the wasm
build of the examples, and keeps `cmd/immygo` building with
`CGO_ENABLED=0` (it imports none of this).

## Risks

- Gio's semantic tree is built from clip areas. A widget whose click area
  is not a clip area of its own needs one added; the Part 1 tests catch it.
- Gio's `Editor` routes `key.EditEvent` by focus and caret; `Type` must
  move the caret to the end first. The Input tests pin this.
- Moving `Run`'s frame body must not change frame scheduling; the existing
  redraw tests run against the shared function.
