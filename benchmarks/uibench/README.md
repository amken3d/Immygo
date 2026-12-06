# uibench: ImmyGo vs GPUI

The same four-scene app written twice, with the same built-in telemetry, so the
two frameworks can be compared on your own hardware.

| | ImmyGo | GPUI |
|---|---|---|
| Source | `immygo-app/` | `gpui-app/` |
| Built against | this checkout of ImmyGo (Gio v0.10.3) | `zed-industries/zed@bbe8099` (main on 2026-12-04) |

## Run

    ./run.sh                 # build both, 3 alternating runs each, prints results/report.md
    RUNS=5 BENCH_SECS=20 ./run.sh
    ./run.sh --skip-build    # reuse bin/
    BENCH_MANUAL=1 ./bin/uibench-immygo   # click the tabs yourself, no telemetry

Needs Go 1.26+, rustup (Zed pins Rust 1.100.0; `gpui-app/rust-toolchain.toml` makes rustup fetch it), Python 3, `bc`, and the usual Linux GUI
headers (Debian/Ubuntu: `libwayland-dev libxkbcommon-dev libxkbcommon-x11-dev
libegl1-mesa-dev libgles2-mesa-dev libvulkan-dev libx11-xcb-dev libxcursor-dev
libxfixes-dev libfontconfig-dev libfreetype-dev libasound2-dev libssl-dev
libzstd-dev cmake clang`). The first GPUI build clones the Zed repository and
compiles several hundred crates.

A run from our own machine is kept in `reference-results/`.

## Scenes

A scripted driver walks the tabs in order. Each scene runs `BENCH_SECS` seconds
(default 12); the first `BENCH_WARMUP` seconds (default 2) are not measured.
Work is stepped once per frame from fixed seeds, so both apps do the same thing.

1. **dashboard**: 8 line charts of 600 samples each, redrawn as stroked paths
   every frame, plus 16 numeric readouts whose text changes every frame.
2. **grid**: 100,000 rows x 6 columns, virtualized, scrolling two rows per frame.
3. **churn**: 1,200 small coloured cells with a number each; 120 of them change
   value and colour per frame.
4. **idle**: a static screen where one label changes once per second. This
   shows what each framework costs when almost nothing is happening.

## Metrics

Both apps measure the same way and write the same JSON (`results/<fw>-<n>.json`).

- **Frame interval**: time between successive root builds (ImmyGo `build()`,
  GPUI root `render()`): mean, p50, p95, p99, max, and a count of frames slower
  than 1.5x the median.
- **CPU per frame / CPU load**: process CPU time from `getrusage` (all threads,
  so render and GC threads are included) divided by frames and by wall time.
- **RSS** at the end of each scene and **peak RSS** (`VmHWM`).
- **Startup**: launch (timestamp taken by `run.sh`) to the first root build.
- **Binary size** and **build time** from `run.sh`.
- ImmyGo only: GC count, total GC pause, heap and total allocation.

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

- Both frameworks present with vsync, so on a machine that keeps up, frame
  intervals sit at the display refresh period for both. The differences then
  show up in CPU per frame, p99/max and slow-frame counts.
- GPU time is not measured, only CPU time and frame pacing.
- Frame intervals are taken at the start of the build/render call, which is
  where each framework begins a frame, not at presentation.

## Where the two apps are not identical

- **Redraw policy.** Both frameworks now redraw only when asked. In the three
  animated scenes the ImmyGo app calls `ui.Invalidate()` on every build and the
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
- **Look.** ImmyGo uses its Fluent light theme and widgets (TabBar, Card,
  DataGrid). GPUI has no widget set, so the equivalents are plain styled divs.
  Fonts and exact pixel sizes differ slightly.
