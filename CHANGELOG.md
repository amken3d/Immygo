# Changelog

All notable changes to ImmyGo are listed here. Versions follow the git tags.

## Unreleased

### Changed

- The README's opening no longer calls ImmyGo "an alternative to Electron
  and Tauri". It says what ImmyGo is, a high-level UI library for Go built
  on Gio, for native desktop apps where you'd otherwise reach for Electron
  or Tauri; that it can't wrap an existing web app; and that the
  WebAssembly build draws to a canvas and is not a web page. The plugin,
  MCP Registry and Context7 descriptions say the same.

### Added

- `plugins/immygo`: the ImmyGo skill as a plugin on its own, Markdown
  only, for Claude's plugin directory. `go generate ./skills` keeps it
  the same as `skills/immygo`. The plugin at the repository root, with
  the MCP server, is unchanged.
- `benchmarks/uibench` runs the benchmark app in raw Gio (the version
  ImmyGo builds on), Fyne, go-gui and Shirei too, so ImmyGo can be measured
  against the Go toolkits as well as against GPUI, Slint, Tauri and
  Electron. `run.sh`, `compare.py` and `record.sh` include all four; the
  README says how each app is written and where they differ.
- The README and `docs/performance.md` compare ImmyGo with all eight
  toolkits, from a run of all nine on 2026-12-08
  (`benchmarks/uibench/reference-results/2026-12-08-i5-12600KF.md`).
- `docs/performance.md` also gives the five Go toolkits' figures from a
  Wayland session
  (`benchmarks/uibench/reference-results/2026-12-08-i5-12600KF-wayland.md`),
  and the README's Shirei footnote says its GPU path on Wayland used more
  CPU in the grid and churn scenes than its software path on X11.

## v0.2.0 (2026-12-07)

### Behaviour changes

- **Widgets animate on `gtx.Now`, not the wall clock.** A program that
  lays widgets out with a `layout.Context` it builds itself must set
  `Now`, or animations stay at their start: a dialog, dropdown or drawer
  never opens. `ui.Layout` fills in the wall clock when `Now` is zero;
  `widget` users calling `Layout` directly do not get that. An animation
  or timer started outside a frame (a dialog's `Show`, a snackbar's
  `Show`) now starts at the next frame, so a snackbar's timeout counts
  from when it is first drawn. Migration: set `Now: time.Now()` (or the
  frame time) in contexts you build.
- **`ui.Visible(false, v)` no longer draws `v`.** It kept `v`'s space, as
  documented, but also drew it and let it take clicks. Now only the space
  is kept. Migration: code that relied on a "hidden" view staying visible
  should drop the `Visible` wrapper.
- **`ui.Translate(x, y, v)` now moves `v`.** It did nothing before. `v` is
  drawn, and takes input, moved by `x` and `y`; the space it takes in its
  parent does not change. Migration: remove `Translate` calls that were
  written with no visible effect in mind.
- **The MCP server no longer has `immygo_generate_code`.** `immygo mcp`
  now answers only from what is built into it (`immygo_widget_catalog` and
  `immygo_search_docs`) and makes no network calls. The tool picked an AI
  provider by itself, and could send a prompt to Anthropic just because
  `ANTHROPIC_API_KEY` was set. Inside a coding agent the agent writes the
  code anyway. *Migration:* to have a model write a new app, use
  `immygo new myapp --ai "..."`, which works as before; in Go code, use
  `ai.GenerateCode`.
- **Buttons with the same label are separate buttons.** `ui.Button` kept
  one widget per label, so in a list of rows each with a "Delete" button,
  every button ran the last row's handler. A button made once keeps its
  own state; one made in the build function keeps it per place in the
  code, and per repetition when made in a loop, as `OnTap` does.
  *Migration:* none unless code relied on two buttons with
  one label sharing a handler; give each its own `OnClick`.
- **Shown dialogs take no room.** A dialog, like a drawer and a snackbar,
  is now drawn over the whole window after the rest of the frame, wherever
  it is laid out in the view tree, and its view reports a size of zero; a shown
  dialog used to report the size of the space it was given. *Migration:*
  none for dialogs placed as the docs show; code that measured a shown
  dialog's view should measure the window instead.
- **The `mcp` AI provider no longer calls `immygo_generate_code` by
  default.** With no `--mcp-tool` (or `IMMYGO_MCP_TOOL`), it asks the
  server for its tools and calls the only one, or `immygo_generate_code`
  if the server still offers it; a server with several tools gets an
  error that lists them. The old default named a tool that no server
  ImmyGo ships provides, so the call failed. *Migration:* if your server
  has several tools, name the one to call with `--mcp-tool`.
- **`ui.GridAuto` is now the function its documentation shows.**
  `ui.Grid(...).Rows(ui.GridStar(1), ui.GridAuto())` did not compile:
  `ui.GridAuto` was the `layout.GridAuto` size-mode constant, which no `ui`
  call accepts. It is now `layout.GridAutoLength`, which returns an
  auto-sized `GridLength`. *Migration:* code that used `ui.GridAuto` as a
  `layout.GridSizeMode` value should use `layout.GridAuto`.

### Added

- `benchmarks/uibench/record.sh` records all five benchmark apps (ImmyGo,
  GPUI, Slint, Tauri and Electron), each as its own MP4 with a poster;
  `FRAMEWORKS` picks a subset. The ImmyGo and GPUI side-by-side for the
  README is still made when both are recorded.
- `ui/uitest` drives views from `go test` with no display or GPU: find
  widgets by the text a person sees, click, type, press keys, scroll,
  drag, hover and right-click, and move time with `Advance`. The skill has
  a page on it (`immygo docs testing`) and its API index
  (`immygo docs uitest`). `ui.CheckView` calls from parallel tests now wait
  for each other instead of racing.
- Widgets report their role (button, checkbox, radio button, switch,
  editor), whether they are selected or disabled, and their label to Gio's
  semantic tree, which accessibility services read. New `Label` methods on
  `Toggle`, `Slider`, `Input` and `Styled` name widgets that have no text
  of their own; an `Input` without one uses its placeholder. A label is
  not drawn.
- `style` animators have variants that take the frame time
  (`SetTargetAt`, `ValueAt`, `ActiveAt`, `TransitionToAt`, `CurrentAt`).
  ImmyGo's widgets now animate on the frame time (`gtx.Now`) instead of
  the wall clock, so a test can move time forward without sleeping. In
  `ui.Run` nothing changes on screen (see Behaviour changes for programs
  that lay widgets out themselves).
- A container image of the MCP server (`Dockerfile`) and its MCP Registry
  entry (`server.json`). From the next release, each release tag pushes
  the image to `ghcr.io/amken3d/immygo` and lists the server in the
  official MCP Registry as `io.github.amken3d/immygo`, so MCP clients
  and directories can find it. Run it with
  `docker run -i --rm ghcr.io/amken3d/immygo:<version>`.
- `ui/gallery_test.go` lays out every `ui` view in light and dark themes and
  in a small and a large window, checks sizes, overlays and blank views,
  and runs `ui.CheckView` on each.
- `benchmarks/uibench` also runs the benchmark app in Slint, Tauri and
  Electron, with the same scenes and telemetry as the ImmyGo and GPUI
  apps. Tauri and Electron share one web front end (`web-app/`), and
  their CPU and memory are summed over all of the app's processes. Every
  app now reports PSS as well as RSS. `run.sh` builds and runs any set of
  them (`FRAMEWORKS="immygo slint" ./run.sh`).

### Changed

- ImmyGo is described as a lightweight alternative to Electron and Tauri in
  the README, the plugin and marketplace manifests and the GitHub
  description. The skill's description also matches requests for a desktop
  UI with no browser inside, and its front matter names the licence (MIT),
  as `gh skill` recommends.
- `immygo_search_docs` searches the docs pages wherever the CLI runs: they
  are embedded in the binary (the new `docs` package), so search no longer
  depends on finding the source tree.

### Fixed

- `ai.ChatPanel` no longer has a data race between drawing and the reply
  arriving: it read whether a reply was pending without the lock the
  reply's goroutine writes it under.
- `ui.Scroll`, `ui.ScrollH` and `ui.ScrollList` written inside the build
  function now scroll, and `ui.Tooltip` and `ui.WithTooltip` show: they
  made a new scroll position or hover state every frame, so only views
  made once outside build worked (and `WithTooltip` never did). Made in
  build, they keep their state per place in the code, and per item in a
  `ScrollList`, as `OnTap` does; made once, they keep their own, as before.
- Dialogs, drawers and snackbars placed after a page in a `VStack`, as the
  docs show, are on screen. They measured the window from the space their
  parent gave them, so below a page that filled the window they were drawn
  off-screen.
- `ai.Engine.CompleteStream` no longer keeps a prompt that got no answer
  (an error, or an engine that was not loaded) in the history; `Complete`
  already dropped it. The prompt and its reply are added together when the
  reply has arrived.

## v0.1.8 (2026-12-06)

### Added

- A Testing page (`docs/testing.md`): checking views with `ui.CheckView`
  and `ui.Layout` inside `go test`, with no display or GPU, in CI and in a
  coding agent's sandbox.
- `ui.CheckView` lays a view out for a number of frames with the
  `IMMYGO_DEBUG` checks on and returns their warnings, so a test can assert
  that a view creates no stateful widgets in its build function and does not
  change a `State` while building. Needs no window or GPU.
- A knowledge pack for AI coding agents in `skills/`: the ImmyGo skill
  (`skills/immygo/SKILL.md`: ten rules, workflow, lookup), recipes, pitfalls,
  and an index of the `ui` API generated from the source
  (`go generate ./skills`). Tests fail when the index is stale, and every Go
  block in the skill is compiled and vetted.
- A Claude Code plugin: the repository is its own marketplace
  (`/plugin marketplace add amken3d/immygo`, `/plugin install immygo@immygo`),
  with the skill and the ImmyGo MCP server.
- `immygo agent init` writes `AGENTS.md`, `CLAUDE.md` (`@AGENTS.md`) and
  `.mcp.json` into the current module; it never overwrites a file.
- `immygo docs [api|recipes|pitfalls]` prints the skill.
- `AGENTS.md` at the repository root for agents working on ImmyGo itself.

### Behaviour changes

- **`immygo new` writes a different project.** The template is a declarative
  `ui` app with a `New()` function and a `main_test.go` that checks it with
  `ui.CheckView`; `go.mod` requires Go 1.26 and the current ImmyGo release
  (it pinned v0.1.1 and Gio v0.9.0); `AGENTS.md`, `CLAUDE.md` and
  `.mcp.json` are written too. Project names must start with a letter and
  use only letters, digits, `-` and `_`.
  *Migration:* nothing for existing projects. Scripts that pass names with
  dots or spaces must rename.
- **AI catalogue and prompt.** `ai.WidgetCatalog()` and the MCP tool
  `immygo_widget_catalog` return the index generated from the `ui` source
  instead of the hand-written catalogue. `ai.ImmyGoSystemPrompt()` (used by
  `immygo new --ai`, `immygo dev --ai` and `immygo_generate_code`) is built
  from the skill's rules and a compact form of that index, about 10 KB.
  *Migration:* code that parses either string must follow the new format
  (markdown: `## Functions`, `### type X`, one `` - `func ...` `` line each).
- **Local models get an 8192-token context.** Yzma's default context grows
  from 4096 to 8192 tokens and Ollama requests set `num_ctx` 8192, so the
  prompt and a reply fit. This uses more memory for the model's cache.
  *Migration:* pass a context size to `ai.NewYzmaProvider` to keep 4096.

### Changed

- `immygo_search_docs` also searches the skill, and works without a `docs/`
  directory (as after `go install`).
- `immygo version` prints the release (`immygo.Version`, now checked against
  this CHANGELOG); it printed 0.1.1.
- The README's GPUI comparison shows the two benchmark apps side by side
  (`assets/uibench-side-by-side.gif`, made by `benchmarks/uibench/record.sh`);
  the live-data GIF moves to the Examples section.

## v0.1.7 (2026-12-06)

This release changes how and when ImmyGo draws. Most apps need no changes,
but read **Behaviour changes** before upgrading: apps that update plain
variables from goroutines, and layouts that relied on text fields or cards
sizing to their content, can look different.

### Requirements

- Go 1.26 or later (required by yzma and golang.org/x/image); tested on
  Go 1.26 and 1.27. Gio is v0.10.3, yzma v1.35.0, golang.org/x/image v0.48.0.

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
- `examples/live-data`: four live traces over a 100,000-row data grid.
- `examples/signal` (Signal studio): a live waveform shaped with sliders, in
  any of the ten built-in themes; paused, it draws nothing.
- `benchmarks/uibench/record.sh`: records the ImmyGo and GPUI benchmark apps
  and puts the two recordings side by side.
- A new logo in `assets/logo/` (mark, 16 px mark, one-colour mark, and
  wordmarks for dark and light backgrounds), generated by `scripts/logo`.

### Changed

- The gallery examples are packages with a `Main()` function, so other
  programs can run them; each example's `main.go` just calls it.
- node-canvas says when saving or loading isn't available in the browser,
  instead of failing silently.
- The dashboard example's stat cards sit in four equal columns, and its
  network figure no longer goes below zero.
- Dependencies updated: yzma v1.35.0, golang.org/x/image v0.48.0 and their
  indirect dependencies. A test workflow builds, vets and tests ImmyGo on
  Go 1.26 and on the latest Go release.

### Removed

- `website/`: the site now lives in its own repository.
- The workflow that deployed the old site over FTP.

### Performance

- Shapes that keep their size (card surfaces, borders, shadows, icons,
  checkmarks, chevrons) are recorded once and reused across frames, so Gio
  reuses their geometry.
- Fewer allocations per frame in modifiers, stacks and buttons.
- DataGrid keeps click state only for the rows in view, not for every row.

### Fixed

- `ui.VStack(...).Center()` and `.End()`, and the same on `HStack`, now align
  children across the stack; they used to do nothing. A stack is also at
  least as wide (VStack) or tall (HStack) as its minimum constraint.
- `layout.VStack` and `layout.HStack` no longer pass their own minimum size
  on along the stack's axis, which made a child fill the whole stack and
  pushed the rest out of view (the dashboard example's overview).
  `WithAlignment(AlignCenter)`, `AlignEnd` and `AlignStretch` now take
  effect; `AlignStart`, the default, behaves as before across the axis.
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
