# uibench: ImmyGo vs Gio, Fyne, GPUI, Slint, Tauri and Electron

The same four-scene app written for each framework, with the same built-in
telemetry, so the frameworks can be compared on your own hardware.

| | Source | Built against |
|---|---|---|
| ImmyGo | `immygo-app/` | this checkout of ImmyGo (Gio v0.10.3) |
| Gio | `gio-app/` | Gio v0.10.3, the version ImmyGo builds on |
| Fyne | `fyne-app/` | Fyne v2.8.4 (GLFW, OpenGL) |
| GPUI | `gpui-app/` | `zed-industries/zed@bbe8099` (main on 2026-12-04) |
| Slint | `slint-app/` | Slint 1.19 (winit, FemtoVG renderer) |
| Tauri | `tauri-app/` + `web-app/` | Tauri 2 on the system's WebKitGTK 4.1 |
| Electron | `electron-app/` + `web-app/` | Electron 45.6.1 |

Tauri and Electron share one front end, `web-app/`: plain HTML, CSS and
JavaScript, no framework, written to touch the DOM as little as each scene
allows.

## Run

    ./run.sh                 # build all seven, 3 runs each taking turns, prints results/report.md
    RUNS=5 BENCH_SECS=20 ./run.sh
    FRAMEWORKS="immygo slint" ./run.sh    # a subset
    ./run.sh --skip-build    # reuse bin/
    BENCH_MANUAL=1 ./bin/uibench-immygo   # click the tabs yourself, no telemetry

Needs Go 1.26+ (the Fyne app also needs the OpenGL and X11 headers:
`libgl1-mesa-dev xorg-dev`), rustup (Zed pins Rust 1.100.0; the Rust apps'
`rust-toolchain.toml` makes rustup fetch it), Node.js 22+ for Electron,
WebKitGTK 4.1 and GTK 3 for Tauri (`libwebkit2gtk-4.1-dev
libsoup-3.0-dev`), Python 3, `bc`, and the usual Linux GUI
headers (Debian/Ubuntu: `libwayland-dev libxkbcommon-dev libxkbcommon-x11-dev
libegl1-mesa-dev libgles2-mesa-dev libvulkan-dev libx11-xcb-dev libxcursor-dev
libxfixes-dev libfontconfig-dev libfreetype-dev libasound2-dev libssl-dev
libzstd-dev cmake clang`). The first GPUI build clones the Zed repository and
compiles several hundred crates.

Runs from our own machine are kept in `reference-results/`; the newest has
all the frameworks measured at the time. Compare figures only within one report: the same
machine gives different absolute numbers on different days.

## Scenes

A scripted driver walks the tabs in order. Each scene runs `BENCH_SECS` seconds
(default 12); the first `BENCH_WARMUP` seconds (default 2) are not measured.
Work is stepped once per frame from fixed seeds, so every app does the same thing.

1. **dashboard**: 8 line charts of 600 samples each, redrawn as stroked paths
   every frame, plus 16 numeric readouts whose text changes every frame.
2. **grid**: 100,000 rows x 6 columns, virtualized, scrolling two rows per frame.
3. **churn**: 1,200 small coloured cells with a number each; 120 of them change
   value and colour per frame.
4. **idle**: a static screen where one label changes once per second. This
   shows what each framework costs when almost nothing is happening.

## Metrics

Every app measures the same way and writes the same JSON (`results/<fw>-<n>.json`).

- **Frame interval**: time between successive frames, taken where each
  framework starts one: ImmyGo's `build()`, the Gio app's `app.FrameEvent`,
  the tick of the Fyne app's `fyne.Animation` (Fyne ticks animations just
  before it paints), GPUI's root `render()`, Slint's
  rendering notifier before it renders, and `requestAnimationFrame` in the
  web front end. Mean, p50, p95, p99, max, and a count of frames slower
  than 1.5x the median.
- **CPU per frame / CPU load**: CPU time (user + system, all threads) divided
  by frames and by wall time. ImmyGo, Gio, Fyne, GPUI and Slint are one process and read
  `getrusage`. Tauri and Electron are several processes (the app, and
  WebKitGTK's web process or Chromium's GPU and renderer processes), so their
  hosts add up the CPU time of the app's whole process tree from `/proc`.
- **RSS and PSS** at the end of each scene, summed over the process tree for
  Tauri and Electron. RSS counts a shared library page once in every process
  that maps it, so for several processes it overstates; PSS shares each such
  page out among the processes, so it adds up correctly. Read PSS when
  comparing a single-process app with a multi-process one.
- **Peak RSS**: `VmHWM` for the single-process apps; for Tauri and Electron
  the highest summed RSS seen, sampled every 250 ms.
- **Startup**: launch (timestamp taken by `run.sh`) to the first frame.
- **Size on disk** (the stripped binary; Electron's whole packaged app
  directory) and **build time** from `run.sh`. Tauri's size leaves out
  WebKitGTK, which it loads from the system.
- The Go apps only (ImmyGo, Gio, Fyne): GC count, total GC pause, heap and
  total allocation.

## Profiling the ImmyGo app

    BENCH_PPROF=/tmp/ub ./bin/uibench-immygo
    go tool pprof -top -cum bin/uibench-immygo /tmp/ub-churn.cpu
    go tool pprof -sample_index=alloc_objects -top -base /tmp/ub-grid.allocs \
        bin/uibench-immygo /tmp/ub-churn.allocs

This writes a CPU profile for the measured part of each scene
(`<prefix>-<scene>.cpu`) and a cumulative allocation profile at each scene's
end. Build without `-ldflags="-s -w"` if you want symbol names in `pprof`
listings beyond function names. Do not use numbers from a profiled run in the
comparison; profiling adds CPU.

## How to read the numbers

- Every framework presents with vsync, so on a machine that keeps up, frame
  intervals sit at the display refresh period for all of them. The differences then
  show up in CPU per frame, p99/max and slow-frame counts.
- GPU time is not measured, only CPU time and frame pacing.
- WebKitGTK rounds the page's clock (`performance.now()`) to whole
  milliseconds, so Tauri's frame intervals are coarse: a frame on time
  reads as 16 or 17 ms.
- Frame intervals are taken at the start of the build/render call, which is
  where each framework begins a frame, not at presentation.

## Where the apps are not identical

- **Redraw policy.** The ImmyGo and GPUI apps redraw only when asked (for
  Gio and Fyne, see below). In the three animated scenes the ImmyGo app calls `ui.Invalidate()` on every build and the
  GPUI app calls `request_animation_frame()`. In the idle scene both use a
  100 ms timer that asks for one frame when the displayed second changes
  (`ui.Invalidate()` / `cx.notify()`). `BENCH_CONTINUOUS=1` makes the ImmyGo
  app redraw on every refresh, as ImmyGo did before redraw-on-demand.
- **Grid scrolling.** Both apps scroll two rows per frame: ImmyGo with
  `grid.ScrollToRow`, GPUI with `scroll_to_item_strict` on a `uniform_list`.
  `BENCH_GRID_SLICE=1` restores the earlier ImmyGo workaround of sliding the
  row slice (`grid.Rows(rows[off:])`).
- **Charts.** ImmyGo draws each line with `ui.Polyline`; GPUI draws through
  `canvas` and `PathBuilder`. `BENCH_GIO_STROKE=1` restores the earlier ImmyGo
  version, a `ui.ViewFunc` stroking the path with Gio's `clip.Stroke`.
- **Slint.** Charts are `Path` elements whose SVG command strings are rebuilt
  every frame; the grid is a `ListView` over a model of 100,000 rows,
  scrolled by setting its `content-y`; churn updates 120 rows of a model
  bound to 1,200 rectangles. The app forces Slint's light colour scheme so its
  text stays dark on a dark desktop.
- **Tauri and Electron.** The web front end draws the charts on `<canvas>`,
  virtualizes the grid itself (only rows that scroll into view are
  rewritten) and rewrites only the 120 churn cells that change. A web
  framework would add work on top of this; the numbers show what the
  browser engine costs, not what a typical web app costs.
- **Gio.** The app is written against Gio directly, as Gio's examples write
  one: an event loop, `layout.Flex`, `layout.List` and material widgets,
  rebuilt every frame with nothing cached. It asks for the next frame with
  `op.InvalidateCmd` in the animated scenes and calls `Window.Invalidate`
  from the 100 ms timer in idle. Charts are stroked with Gio's general
  stroker, `clip.Stroke`, which is what ImmyGo's `BENCH_GIO_STROKE=1` also
  uses; ImmyGo's default, `ui.Polyline`, is ImmyGo's own and has no Gio
  equivalent. So ImmyGo with `BENCH_GIO_STROKE=1` against Gio isolates
  what ImmyGo's layer costs. The grid is a `layout.List` scrolled by
  setting its `Position`; the churn cells are drawn at fixed positions.
- **Fyne.** The app follows Fyne's documentation: containers and layouts,
  canvas objects changed and then refreshed, `container.AppTabs`,
  `widget.Table` with a header row for the grid, scrolled two rows per frame
  with `ScrollToOffset`. Work done every frame runs in a `fyne.Animation`
  that repeats forever; it is stopped in the idle scene, where the 100 ms
  timer changes the clock label through `fyne.Do` and that change is the
  frame counted. Fyne has no polyline or chart widget, so each chart is a
  custom widget of 599 `canvas.Line` segments, moved and refreshed every
  frame. Churn changes and refreshes only the 120 cells changed each frame.
  Fyne's loop runs on a 60 Hz ticker, so it does not draw faster than
  60 fps even without vsync. The app holds Fyne's theme to its light
  variant, as the Slint app does.
- **Look.** ImmyGo uses its Fluent light theme and widgets (TabBar, Card,
  DataGrid). The others draw plain styled boxes in the same colours and
  sizes; Fyne's table rows are taller, from its label padding. Fonts and exact pixel sizes differ slightly.
- `record.sh` records each app on its own (`FRAMEWORKS` picks which), as
  an MP4 with a poster, plus the ImmyGo and GPUI side-by-side for the
  README. The website shows these recordings.
