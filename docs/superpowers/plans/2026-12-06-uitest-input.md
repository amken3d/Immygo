# uitest (input and clock) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** A public `ui/uitest` package that drives ImmyGo views from `go test` by label (click, type, keys, scroll, drag, hover, right-click) on a test-controlled clock, plus the widget changes it needs.

**Architecture:** Widgets describe themselves through Gio semantic ops (role, selected, disabled, label) and animate on `gtx.Now`. `ui`'s frame body becomes one function shared by `Run` and `uitest` through `ui/internal/frame`. `uitest` feeds input through a Gio `input.Router` and finds targets in the router's semantic tree.

**Tech Stack:** Go 1.26, Gio v0.10.3 (`gioui.org/io/input`, `io/semantic`, `io/key`, `io/pointer`).

**Spec:** `docs/superpowers/specs/2026-12-06-uitest-input-design.md`

## Global Constraints

- No new module dependencies.
- `cmd/immygo` keeps building with `CGO_ENABLED=0` and imports none of `ui`, `ui/uitest`, `widget`, `gioui.org/app`.
- Additions only: no change a user can see or click in a running app.
- Sizes and positions in `uitest` are dp at one pixel per dp (`unit.Metric{PxPerDp: 1, PxPerSp: 1}`); default window 800×600.
- Failure text format: `uitest: no "Sav" on screen; found "Save" (Button), "Name" (Editor), "Dark mode" (Switch, on)`.
- Settling limit: 100 frames, failing with `uitest: the UI did not settle: something changes State on every frame`.
- `Advance` steps 16 ms frames while the router reports a wakeup, else jumps.
- Ruling (spec clarification): `Click` needs a control (click gesture); `Type` and `Clear` need an Editor; `RightClick`, `Hover`, `Scroll` and `Drag` act on any matched node, so canvas node titles and `ContextMenu` targets work.
- After changing `ui`'s exported API: `go generate ./skills`.
- Commits: plain messages, no `Co-Authored-By` lines. Do not push or open PRs without the user's OK.
- Every task ends green on: `go build ./... && go vet ./... && go test -short ./...`.

## Review Focus

1. A view hidden with `Visible(false)` or a closed Dialog: its text must not be found (`Has` false, `Click` fails "no ... on screen").
2. A target scrolled out of the window or partly clipped: not found when wholly outside; acted on at the centre of its visible part otherwise.
3. An action on a disabled control: fails with `uitest: "Name" is disabled`, instead of doing nothing silently.
4. A second `uitest.New` in the same test: fails with `uitest: one App per test` instead of deadlocking on the lock.
5. `Type` into an Input that already has text, after a click put the caret mid-text: the text is appended at the end.

---

## Branches

Work on `uitest` (rename `uitest-design`). After Task 4, cut `uitest-widgets` from it, add a commit deleting `docs/superpowers/`, and ask the user before pushing PR 1. After PR 1 merges, rebase `uitest` onto master; before PR 2 add the same deletion commit.

---

### Task 1: Clock-taking animator methods

**Files:**
- Modify: `style/style.go` (Animator, FloatAnimator, ColorAnimator)
- Test: `style/style_test.go` (create)

**Interfaces:**
- Produces:
  - `func (a *Animator) TransitionToAt(now time.Time, current, target StyleProps)`, `CurrentAt(now time.Time) (StyleProps, bool)`, `ActiveAt(now time.Time) bool`
  - `func (fa *FloatAnimator) SetTargetAt(now time.Time, target float32)`, `ValueAt(now time.Time) float32`, `ActiveAt(now time.Time) bool`
  - `func (ca *ColorAnimator) SetTargetAt(now time.Time, target color.NRGBA)`, `ValueAt(now time.Time) color.NRGBA`, `ActiveAt(now time.Time) bool`
  - Existing methods unchanged in signature; each calls its `At` variant with `time.Now()`.

- [ ] **Step 1: Write the failing tests**
  - `TestFloatAnimatorAt`: `NewFloatAnimator(200ms, 0)`; `SetTargetAt(t0, 1)`; `ValueAt(t0) == 0`; `0 < ValueAt(t0+100ms) < 1`; `ValueAt(t0+200ms) == 1`; `ActiveAt(t0+100ms)` true, `ActiveAt(t0+200ms)` false.
  - `TestFloatAnimatorRetargetMidway`: retarget at t0+100ms to 0 starts from `ValueAt(t0+100ms)`.
  - `TestColorAnimatorAt` and `TestAnimatorAt`: same shape, end values equal the target.
  - `TestOldMethodsStillAnimate`: `SetTarget(1)` then `Value()` reaches 1 after `time.Sleep(Duration+10ms)` (one wall-clock test, kept short with a 20 ms duration).
- [ ] **Step 2: Run** `go test ./style/` — Expected: FAIL, `SetTargetAt` undefined.
- [ ] **Step 3: Implement** the `At` methods (move the bodies, replacing `time.Now()`/`time.Since(x)` with `now`/`now.Sub(x)`); old methods delegate.
- [ ] **Step 4: Run** `go test ./style/` — Expected: PASS.
- [ ] **Step 5: Commit** `git commit -m "style: animators take the frame time (SetTargetAt, ValueAt, ActiveAt)"`

---

### Task 2: Widgets animate on gtx.Now

**Files:**
- Modify: `widget/accordion.go button.go contextmenu.go datepicker.go dialog.go drawer.go dropdown.go navigator.go radio.go snackbar.go textfield.go toggle.go treeview.go` (every animator call; `snackbar.go` `showTime`; `datepicker.go` "today" at line ~229)
- Modify: `ui/gallery_test.go` (`TestGalleryOverlaysCoverTheWindow`)
- Test: `widget/clock_test.go`, `ui/clock_test.go` (create)

**Interfaces:**
- Consumes: Task 1's `At` methods.
- Produces: no new API. Rule: an animation started outside `Layout` (`Show`, `Open`, `Push`) records only the target; the next `Layout` starts it with `gtx.Now`.

- [ ] **Step 1: Write the failing tests**
  - `TestWidgetsDoNotReadTheWallClock` (`widget/clock_test.go`): parse every non-test `.go` file in `widget` with `go/parser`; fail on any `time.Now` or `time.Since` selector expression, naming file:line.
  - `TestUIReadsTheWallClockOnlyWhereClocksStart` (`ui/clock_test.go`): same over `ui`, allowing `app.go` and `check.go` only.
  - Change `TestGalleryOverlaysCoverTheWindow` to drop `time.Sleep`: lay each overlay out at `t0`, then at `t0+300ms` (via `galleryLayout(..., now)`), and expect the same sizes as now (dialog and alert: the window; drawer and snackbar: 0×0).
  - `TestSnackbarDismissesOnFrameClock` (`widget/clock_test.go`, package `widget`): `s := NewSnackbar(); s.Show("x")` (3 s duration); `Layout` at t0 → `len(s.entries) == 1`; `Layout` at t0+2s → still 1; `Layout` at t0+4s and t0+4.5s (past the 200 ms slide-out) → 0. No sleeping.
- [ ] **Step 2: Run** `go test ./widget/ ./ui/ -run 'Clock|Overlays|Snackbar'` — Expected: FAIL listing the files above.
- [ ] **Step 3: Implement**: pass `gtx.Now` to `SetTargetAt/ValueAt/ActiveAt/TransitionToAt/CurrentAt`; for animations started outside `Layout`, store the target and a `pending` flag and call `SetTargetAt(gtx.Now, ...)` at the top of `Layout`; snackbar entries stamp `showTime` on their first `Layout`; date picker uses `gtx.Now` for "today". The constructor's default `viewMonth` (datepicker.go:46) may keep `time.Now()` only if the guard allows it — it does not, so set it on first `Layout` when unset.
- [ ] **Step 4: Run** `go test -short ./...` — Expected: PASS.
- [ ] **Step 5: Commit** `git commit -m "Widgets animate on the frame clock (gtx.Now), so tests can move time"`

---

### Task 3: Widgets report role, state and text bounds

**Files:**
- Modify: `widget/label.go` (clip the text's semantic area to its size), `widget/button.go`, `widget/toggle.go` (Toggle, Checkbox), `widget/radio.go`, `widget/list.go` (ListView rows, TabBar), `widget/nav.go`, `widget/treeview.go`, `widget/datagrid.go` (rows), `widget/dropdown.go` (header, options), `widget/accordion.go`, `widget/contextmenu.go`, `widget/badge.go`, `widget/textfield.go` (enabled)
- Test: `ui/semantics_test.go` (create, `package ui`)

**Interfaces:**
- Produces (test helper, unexported, reused in Task 4): `func semanticNodes(t *testing.T, v View, size image.Point) []input.SemanticNode` — lays `v` out once with an `input.Router`, returns the flattened tree.
- Semantic ops are added inside each control's clickable area (inside the `Clickable.Layout` callback): `semantic.Button|CheckBox|RadioButton|Switch`, `semantic.SelectedOp`, `semantic.EnabledOp`.

- [ ] **Step 1: Write the failing test** `TestWidgetSemantics`, table-driven; for each case find the node with the click gesture (or Editor class) whose descendant label is the text, and assert class, selected, disabled:
  - `Button("Save")` → Button, not selected, enabled; `Button("Off").Disabled()` → disabled.
  - `Checkbox("Agree", true)` → CheckBox, selected; `Checkbox("No", false)` → not selected.
  - `RadioGroup("A","B").Selected(1)` → "B" RadioButton selected, "A" not.
  - `Toggle(true)` → Switch, selected (find by class, it has no label yet).
  - `TabBar("T1","T2").SetSelected(1)` → "T2" Button selected.
  - SideNav, ListView, Tree, DataGrid row, Dropdown open option, Accordion header, ContextMenu entry, Badge with OnClick → Button; current item selected.
  - `Input().Disabled()` → Editor, disabled.
  - `TestTextBounds`: `VStack(Text("Hello"))` in 800×600: the "Hello" node's bounds width < 200 and height < 40.
- [ ] **Step 2: Run** `go test ./ui/ -run 'Semantics|TextBounds'` — Expected: FAIL (classes Unknown, bounds 800 wide).
- [ ] **Step 3: Implement** the ops per the spec's table; in `widget/label.go` record the label with `op.Record`, then push `clip.Rect` of the measured size, replay, pop.
- [ ] **Step 4: Run** `go test -short ./...` — Expected: PASS (gallery tests still green).
- [ ] **Step 5: Commit** `git commit -m "Widgets report their role, state and text bounds to Gio's semantic tree"`

---

### Task 4: Label methods

**Files:**
- Modify: `widget/toggle.go`, `widget/slider.go`, `widget/textfield.go` (a `Label string` field each, emitted as `semantic.LabelOp` in the control's area; TextField falls back to `Placeholder`)
- Modify: `ui/toggle.go`, `ui/slider.go`, `ui/input.go`, `ui/view.go` (`tapMod` gets a label)
- Modify: `skills/immygo/reference/api.md` (generated), `CHANGELOG.md`
- Test: `ui/semantics_test.go`

**Interfaces:**
- Produces: `func (t *ToggleView) Label(text string) *ToggleView`, `func (s *SliderView) Label(text string) *SliderView`, `func (i *InputView) Label(text string) *InputView`, `func (s *Styled) Label(text string) *Styled` (labels the area of the `OnTap` in the same `Styled`; with no `OnTap`, it labels the styled view's area).

- [ ] **Step 1: Write the failing test** `TestLabels`: `Toggle(false).Label("Dark mode")` → a Switch node labelled "Dark mode"; `Slider(0,10,3).Label("Volume")` → labelled; `Input().Placeholder("Name")` → Editor node labelled "Name"; `Input().Placeholder("p").Label("Email")` → "Email"; `Icon(IconStar).OnTap(f).Label("Favourite")` → Button-gesture node labelled "Favourite". Plus `TestLabelDrawsNothing`: `Toggle(false)` and `Toggle(false).Label("x")` give the same dimensions.
- [ ] **Step 2: Run** `go test ./ui/ -run 'TestLabel'` — Expected: FAIL, `Label` undefined.
- [ ] **Step 3: Implement**; then `go generate ./skills`; CHANGELOG `### Added`: "Widgets report their role (button, checkbox, radio button, switch, editor), whether they are selected or disabled, and their label to Gio's semantic tree. New `Label` methods on `Toggle`, `Slider`, `Input` and `Styled` name widgets that have no text of their own; an `Input` without one uses its placeholder." and "`style` animators have clock-taking variants (`SetTargetAt`, `ValueAt`, `ActiveAt`, `TransitionToAt`, `CurrentAt`); ImmyGo's widgets animate on the frame time."
- [ ] **Step 4: Run** `go build ./... && go vet ./... && go test ./... && GOOS=js GOARCH=wasm go build ./examples/... && (cd cmd/immygo && CGO_ENABLED=0 go build .)` — Expected: all pass.
- [ ] **Step 5: Commit** `git commit -m "Label methods for Toggle, Slider, Input and Styled"`. Then cut `uitest-widgets` (see Branches) and ask the user about PR 1.

---

### Task 5: One frame step for Run, CheckView and uitest

**Files:**
- Create: `ui/internal/frame/frame.go`, `ui/frame.go`
- Modify: `ui/app.go` (Run's `FrameEvent` case), `ui/check.go`
- Test: `ui/frame_test.go` (create)

**Interfaces:**
- Produces (`ui/internal/frame`, importable only from `ui/...`):
  - `func Acquire(owner any) error` / `func Release(owner any)` — package lock with owner; `Acquire` returns `ErrHeld` when `owner` already holds it, otherwise blocks until free.
  - `var Step func(gtx layout.Context, th *theme.Theme, build any) (again bool)` — `build` is a `func() ui.View`; set by `ui` in `init`.
  - `var Reset func()` — resets redraw, `Post` queue, tap state and debug detectors; set by `ui`.
  - `var Checks func(out io.Writer) (stop func())` — turns the debug checks on, writing warnings to `out`; set by `ui`.
- Produces (`ui`, unexported): `func frameStep(gtx layout.Context, th *theme.Theme, build func() View, sched *frameScheduler) (again bool)`: `sched.begin()`, paint `th.Palette.Background`, `beginBuild`, `build()`, `endBuild`, lay out, `debugFlushFrame`, `debugCheckLifecycle`, `return sched.finish(sched.observePointer(gtx))`. `Run` calls it and executes `op.InvalidateCmd{}` when it returns true. `frame.Step` keeps one `frameScheduler` per `Acquire`.
- `CheckView` calls `frame.Acquire`/`Release` around its loop and uses `frame.Checks`.

- [ ] **Step 1: Write the failing tests**
  - `TestFrameStepRunsPostBeforeBuild`: `Post` sets a var; `frameStep`'s build sees it.
  - `TestFrameStepAsksAgainAfterStateSet`: a `ViewFunc` that calls `s.Set(1)` during layout on the first frame only (as an event handler would) → that frame's `again` is true; after one more frame (the settle frame), `again` is false.
  - `TestFrameStepPaintsBackground`: ops contain a paint (check `gtx.Ops` non-empty with an empty view).
  - `TestCheckViewWaitsForLock`: hold `frame.Acquire(x)`; `CheckView` in a goroutine has not returned after 50 ms; after `Release`, it returns.
  - `TestAcquireTwiceBySameOwner`: second `Acquire(x)` returns `ErrHeld`.
- [ ] **Step 2: Run** `go test ./ui/... -run 'FrameStep|Lock|Acquire'` — Expected: FAIL, undefined.
- [ ] **Step 3: Implement** as above; existing `redraw_test.go` and `check_test.go` must pass unchanged.
- [ ] **Step 4: Run** `go test -short ./...` — Expected: PASS.
- [ ] **Step 5: Commit** `git commit -m "ui: one frame step shared by Run and CheckView"`

---

### Task 6: uitest core — New, frames, time, finding

**Files:**
- Create: `ui/uitest/uitest.go` (package doc, `New`, options, `App`, `Frame`, `Advance`, `Now`, settle), `ui/uitest/find.go` (`Node`, `Role`, `Find`, `FindAll`, `Has`, listing)
- Test: `ui/uitest/uitest_test.go`, `ui/uitest/fake_test.go` (a `testing.TB` that records `Errorf`/`Fatalf` and runs the body in a goroutine so `Fatalf`'s `runtime.Goexit` is contained: `func runFake(f func(tb testing.TB)) (errs []string)`)

**Interfaces:**
- Consumes: Task 5's `frame.Acquire/Release/Step/Reset/Checks`; Task 3/4's semantic tree.
- Produces: the spec's `New`, `Option`, `Size`, `Theme`, `Start`, `AllowWarnings`, `App.Frame`, `App.Advance`, `App.Now`, `App.Find`, `App.FindAll`, `App.Has`, `Node`, `Role` (+ `String`: "Button", "CheckBox", "Editor", "RadioButton", "Switch", "Other"); unexported `func (a *App) target(label string, need need) Node` used by Task 7, where `need` is `anyNode | control | editor`; unexported `func (a *App) settle()`.
- `New` order: `frame.Acquire(tb)` (on `ErrHeld`: `Fatalf("uitest: one App per test")`), `frame.Reset()`, `frame.Checks(&buf)`, one frame, `tb.Cleanup`: stop checks, report each warning with `Errorf` unless `AllowWarnings`, `frame.Reset()`, `frame.Release(tb)`.
- Node bounds are intersected with the window; a node with an empty intersection is not on screen. Listing order: tree order; entry format `"Save" (Button)`, with `, on` when selected and `, disabled` when disabled.

- [ ] **Step 1: Write the failing tests**
  - `TestFindByText`: `Button("Save")` → `Find("Save")` Role Button, bounds inside 800×600.
  - `TestFindReportsState`: `Checkbox("Agree", true)` → Role CheckBox, Selected; `Button("X").Disabled()` → Disabled.
  - `TestFindPlainText`: `Text("Hello")` → RoleOther.
  - `TestFindNoneListsScreen`: `runFake` + `Find("Sav")` → one error starting `uitest: no "Sav" on screen; found "Save" (Button)`.
  - `TestFindAmbiguous`: two `Button("Go")` → error mentions `2 matches`.
  - `TestHiddenNotFound` (Review 1): `Visible(false, Text("x"))` and a not-shown `Dialog("Title")` → `Has` false.
  - `TestOffscreenNotFound` (Review 2): `Translate(0, 2000, Text("far"))` → `Has("far")` false.
  - `TestSettleLimit`: a build that calls `s.Set(s.Get()+1)` every build → error `uitest: the UI did not settle: something changes State on every frame`.
  - `TestAdvanceDrivesAnimation`: a shown `Dialog` → `Advance(300ms)`: `Has` the dialog title; `Now()` moved 300 ms; `Advance(10*time.Second)` with nothing animating runs fewer than 10 frames (count via `redraw` is internal — count builds in the build func).
  - `TestAdvanceNegative`: `Advance(-1)` → error `uitest: Advance needs a duration >= 0`.
  - `TestWarningsFailTheTest`: build creates `Input()` inside build → one error containing `[IMMYGO_DEBUG]`; with `AllowWarnings()` → none.
  - `TestOneAppPerTest` (Review 4): second `New` in the same fake → error `uitest: one App per test`, no deadlock (test times out otherwise).
  - `TestParallelTestsWait`: two `t.Run` subtests with `t.Parallel()` each `New` + `Find("Save")`; both pass under `-race`.
- [ ] **Step 2: Run** `go test ./ui/uitest/` — Expected: FAIL, package has no Go files / undefined.
- [ ] **Step 3: Implement.** Frame: `ops.Reset()`, `gtx := layout.Context{Ops, Now: a.now, Source: r.Source(), Metric: 1/1, Constraints: layout.Exact(size)}`, `again := frame.Step(gtx, th, build)`, `r.Frame(&ops)`. Settle: frames until `again` is false, max 100. Advance: while `r.WakeupTime()` reports a wakeup at or before the target, step `now` by 16 ms (not past the target) and frame; then set `now` to the target and settle.
- [ ] **Step 4: Run** `go test -race ./ui/uitest/` — Expected: PASS.
- [ ] **Step 5: Commit** `git commit -m "uitest: New, frames on a test clock, Find by label"`

---

### Task 7: uitest actions

**Files:**
- Create: `ui/uitest/actions.go`
- Test: `ui/uitest/actions_test.go`

**Interfaces:**
- Consumes: Task 6's `target`, `settle`.
- Produces: `Click`, `RightClick`, `Hover`, `Type`, `Clear`, `Press`, `Scroll`, `Drag`, `ClickAt` with the spec's signatures.
- Pointer events: `pointer.Event{Source: pointer.Mouse, Position: centre}`; Click = Press(ButtonPrimary)+Release, a frame between each; RightClick uses `ButtonSecondary`; Hover = `pointer.Move`; Scroll = `pointer.Scroll` with `Scroll: f32.Pt(dx, dy)`; Drag = Press, 4 `pointer.Drag` steps to `centre+(dx,dy)`, Release.
- Keys: `Press(name, mods...)` queues `key.Event{Name, Modifiers: OR of mods, State: key.Press}` then `key.Release`.
- Type: `Click` the editor, move the caret to the end (`key.Event` End with `key.ModShortcut`), then `key.EditEvent{Range: caret..caret, Text: text}` using `r.EditorState()`. Clear: `key.EditEvent` replacing the whole text with "".
- Disabled target (Review 3): any action fails `uitest: "<label>" is disabled`. `Click` on a non-control: `uitest: "<label>" is not clickable`. `Type`/`Clear` on a non-editor: `uitest: "<label>" is not a text input`.

- [ ] **Step 1: Write the failing tests**
  - `TestClick`: `Button("Save").OnClick(func(){n++})` → `Click("Save")`; n == 1.
  - `TestClickUpdatesState`: counter State shown as text; `Click("+1")`; `Has("1")`.
  - `TestClickNotClickable`, `TestClickDisabled` (Review 3): exact error texts.
  - `TestTypeAndSubmit`: `Input().Placeholder("Name").OnSubmit(f)` → `Type("Name","Ada")`, `Press(key.NameReturn)`; f got "Ada".
  - `TestTypeAppendsAtEnd` (Review 5): input with `SetValue("Ad")` → `Type("Name","a")` → `Value() == "Ada"`.
  - `TestClear`: value "x" → `Clear("Name")` → "".
  - `TestToggleByLabel`: `Toggle(false).Label("Dark mode").OnChange(f)` → `Click("Dark mode")`; `Find` Selected.
  - `TestRightClickOpensContextMenu`: `ContextMenu(Text("row"), MenuEntry("Copy", f))` → `RightClick("row")`, `Click("Copy")`; f called.
  - `TestHoverShowsTooltip`: `Tooltip("tip", Text("hover"))` → `Hover("hover")`, `Advance(1*time.Second)`; `Has("tip")`.
  - `TestScroll`: `ScrollList(` 50 texts `"Row i"` `).Height(100)` → `Has("Row 40")` false; `Scroll("Row 0", 0, 2000)`; `Has("Row 40")` true.
  - `TestDragSlider`: `Slider(0,100,0).Label("Volume")` 200 wide → `Drag("Volume", 100, 0)`; value between 40 and 60.
  - `TestClickAt`: `Style(box).OnTap(f)` at (0,0) 50×50 → `ClickAt(10,10)`; f called.
- [ ] **Step 2: Run** `go test ./ui/uitest/ -run 'Click|Type|Clear|Toggle|Right|Hover|Scroll|Drag'` — Expected: FAIL, undefined.
- [ ] **Step 3: Implement** per Interfaces.
- [ ] **Step 4: Run** `go test -race ./ui/uitest/` — Expected: PASS.
- [ ] **Step 5: Commit** `git commit -m "uitest: click, type, keys, scroll, drag, hover, right-click"`

---

### Task 8: Interaction tests across the widgets

**Files:**
- Create: `ui/interact_test.go` (`package ui_test`)
- Modify: widgets only where a test finds a bug (each fix gets its failing test first, and a CHANGELOG line if users could see it)

**Interfaces:**
- Consumes: the public `uitest` API.

- [ ] **Step 1: Write the tests**, one per spec bullet: `TestInteractInput`, `TestInteractCheckboxToggleRadio`, `TestInteractDropdown`, `TestInteractDatePicker` (with `uitest.Start(2026-12-06)`: pick the 10th, OnChange gets 2026-12-10), `TestInteractDataGridSortAndSelect`, `TestInteractListTreeTabsSideNav`, `TestInteractScrollList`, `TestInteractSlider`, `TestInteractCanvasDrag` (drag node "Source" by 40,0: its `Node.X` grows by 40), `TestInteractContextMenu`, `TestInteractTooltip`, `TestInteractDialog` (OK → `DialogResult` OK; Cancel → Cancel), `TestInteractDrawerAndSnackbar` (`Advance` past open/auto-dismiss), `TestInteractNavigator` (push then back), `TestInteractAccordion`. Each asserts a callback value or what is on screen, not just that it ran.
- [ ] **Step 2: Run** `go test ./ui/ -run TestInteract` — Expected: PASS, or a failure that is a real bug (fix test-first as above).
- [ ] **Step 3: Measure** `go test -coverpkg=./... -coverprofile=/tmp/c.out ./... && go tool cover -func=/tmp/c.out` grouped by package (as in the Codecov config, excluding `examples/`, `scripts/`, `benchmarks/`, `ai/yzma.go`). Expected: `ui` ≥ 80% and `widget` ≥ 80%. If either is short, add `TestInteract*` cases for the largest uncovered functions in that package until it is not.
- [ ] **Step 4: Run** `go test -short ./...` — Expected: PASS.
- [ ] **Step 5: Commit** `git commit -m "Interaction tests for every widget, through uitest"`

---

### Task 9: Docs, skill and API index

**Files:**
- Create: `skills/immygo/reference/testing.md` (hand-written), `skills/immygo/reference/uitest.md` (generated)
- Modify: `skills/embed.go` (second `go:generate` line: `-import github.com/amken3d/immygo/ui/uitest -o immygo/reference/uitest.md ../ui/uitest`; `Topics` += `"testing", "uitest"`; `Doc` cases), `skills/skills_test.go` (`TestAPIIndexCurrent` checks both files; `TestDocTopics` error text), `skills/immygo/SKILL.md` (reference list), `skills/immygo/reference/pitfalls.md`, `cmd/immygo/agentcmd.go` (topic list in help, if listed), `docs/testing.md` (new section "Testing interactions with uitest"), `CHANGELOG.md`
- Test: `skills/skills_test.go`

- [ ] **Step 1: Write the failing test** changes: `TestAPIIndexCurrent` also compares `immygo/reference/uitest.md` with `apiindex.Render("../ui/uitest", ".../ui/uitest")`; `TestDocTopics` expects `want one of skill, api, recipes, pitfalls, testing, uitest`.
- [ ] **Step 2: Run** `go test ./skills/` — Expected: FAIL (file missing, topics).
- [ ] **Step 3: Write** `testing.md`: a complete example test (`uitest.New`, `Click`, `Type`, `Press`, `Advance`, `Find`), how labels are matched, `.Label` for Toggle/Slider/icon buttons, settling and `Advance`, warnings and `AllowWarnings`, no parallelism. Pitfalls entries: "uitest can't find my Toggle" → add `.Label`; "uitest fails with [IMMYGO_DEBUG]" → create stateful widgets outside build; "my animation never finishes in a test" → `Advance`; "uitest tests run one at a time". `docs/testing.md` section with the same example. CHANGELOG `### Added`: "`ui/uitest` drives views from `go test` with no display or GPU: find widgets by the text a person sees, click, type, press keys, scroll, drag, hover and right-click, and move time with `Advance`." Run `go generate ./skills`.
- [ ] **Step 4: Run** `go test ./skills/` (not `-short`: the snippet type-check must run) and the full Global Constraints command — Expected: PASS.
- [ ] **Step 5: Commit** `git commit -m "Docs and skill: testing interactions with uitest"`. Add the `docs/superpowers/` deletion commit (see Branches) and ask the user about PR 2.
