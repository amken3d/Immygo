# Performance

How ImmyGo spends CPU, how it compares with other Go, Rust and web toolkits, and how to keep your own app fast.

## How ImmyGo renders

- **On the GPU.** ImmyGo draws through [Gio](https://gioui.org), which renders every shape and glyph as vector paths on the GPU (Vulkan, Metal, Direct3D, OpenGL ES or WebGL, depending on the platform).
- **On demand.** `ui.Run` draws a frame only when something changes: input, a widget animation, `State.Set` / `State.Update`, a theme switch, or `ui.Invalidate()`. An idle window draws nothing.
- **With reuse.** Shapes that do not change between frames (card surfaces, borders, shadows, icons) are recorded once and reused, so the GPU geometry for them is built once.

## How ImmyGo compares

The same four-scene app was written with ImmyGo and with eight other toolkits. Four are in Go: [Gio](https://gioui.org) used directly (the toolkit ImmyGo is built on), [Fyne](https://fyne.io), [go-gui](https://go-gui.com) and [Shirei](https://github.com/hasenj/go-shirei). The others are [GPUI](https://www.gpui.rs) and [Slint](https://slint.dev), plus one plain HTML, CSS and JavaScript front end run in [Tauri](https://tauri.app) and in [Electron](https://www.electronjs.org). Each uses its toolkit the way the toolkit's own docs and examples do, with identical built-in telemetry. The [uibench README](../benchmarks/uibench/README.md) says how each app is written and where they differ.

| Scene | What it does |
|---|---|
| dashboard | 8 line charts of 600 samples, redrawn every frame, plus 16 numeric readouts that change every frame |
| grid | 100,000 rows × 6 columns, virtualized, scrolling two rows per frame |
| churn | 1,200 small coloured cells with a number each; 120 change value and colour per frame |
| idle | a static screen where one label changes once per second |

### Results

All nine were run three times each on 2026-12-08. Medians are shown.

| Metric | ImmyGo | Gio | Fyne | go-gui | Shirei |
|---|---:|---:|---:|---:|---:|
| Startup to first frame | 76 ms | 78 ms | 367 ms | 114 ms | 54 ms |
| Memory while animating (PSS) | 129 MB | 135 MB | 160 MB | 124 MB | 98 MB |
| Size on disk | 13.7 MB | 9.9 MB | 23.3 MB | 24.4 MB | 9.5 MB |
| **dashboard:** CPU per frame | 3.78 ms | 8.37 ms | 56.8 ms (19.9 fps) | 1.75 ms | 14.1 ms |
| **grid:** CPU per frame | 1.63 ms | 1.91 ms | 14.5 ms | 2.36 ms | 3.70 ms |
| **churn:** CPU per frame | 9.53 ms | 14.1 ms | 12.8 ms | 11.3 ms | 5.69 ms |
| **idle:** CPU load (one core) | 0.2% | 0.2% | 1.0% | 0.2% | 2.5% |

| Metric | ImmyGo | GPUI | Slint | Tauri | Electron |
|---|---:|---:|---:|---:|---:|
| Startup to first frame | 76 ms | 134 ms | 138 ms | 800 ms | 215 ms |
| Processes | 1 | 1 | 1 | 3 | 7 |
| Memory while animating (PSS) | 129 MB | 78 MB | 88 MB | 233 MB | 309 MB |
| Size on disk | 13.7 MB | 27.6 MB | 22.5 MB | 7.1 MB + WebKitGTK | 274 MB |
| **dashboard:** CPU per frame | 3.78 ms | 2.35 ms | 2.23 ms | 5.39 ms | 3.07 ms |
| **grid:** CPU per frame | 1.63 ms | 1.09 ms | 1.43 ms | 5.11 ms | 2.60 ms |
| **churn:** CPU per frame | 9.53 ms | 4.24 ms | 9.56 ms | 15.3 ms | 11.6 ms |
| **idle:** CPU load (one core) | 0.2% | 0.4% | 0.1% | 0.7% | 1.6% |

Every app held 60 fps in every animated scene, except Fyne in the dashboard (19.9 fps). Shirei ran at 62.5 fps, because it is not tied to the display's refresh. The [unedited report](../benchmarks/uibench/reference-results/2026-12-08-i5-12600KF.md) has every metric, including frame-interval percentiles and slow frames for each scene.

### Setup

- Intel Core i5-12600KF, AMD Radeon RX 6600 (Mesa 25.3), Linux 6.17, X11 session, 60 Hz display.
- Versions:
  - ImmyGo, and Gio used directly, with Gio v0.10.3 and Go 1.26.2.
  - Fyne v2.8.4, go-gui v0.101.0, Shirei v0.10.0.
  - GPUI from `zed-industries/zed@bbe8099` (Rust 1.100.0, as pinned by `gpui-app/rust-toolchain.toml`).
  - Slint 1.19 (FemtoVG renderer), Tauri 2.13 on WebKitGTK 2.52, Electron 45.6.1.
- Each scene ran 12 seconds; the first 2 were not measured.
- CPU is process CPU time from `getrusage` (all threads), divided by frames or by wall time. GPU time is not measured.
- Tauri and Electron run several processes, and their CPU and memory are summed over all of them. Memory is PSS (proportional set size), which shares each shared page out among the processes that map it, so it adds up fairly; summed RSS would count shared libraries once per process.
- The web front end draws charts on a `<canvas>`, virtualizes the grid itself and rewrites only the cells that change. A web framework would add work on top.
- How the toolkits differ in this run:
  - **Shirei** renders in software on X11 and with OpenGL ES on Wayland; the Wayland figures are [below](#on-wayland). It has no vector drawing, so the app strokes its charts into images on the CPU. After any frame whose output changed it draws one more, which is why its idle scene shows two frames a second.
  - **go-gui** fell back to its CPU renderer on this machine until the app set `EGL_PLATFORM=x11`. It also builds a frame's view twice when the view asks for the next frame, so the app asks from a queued command instead.
  - **Fyne** has no polyline. Each chart is 599 `canvas.Line` objects, all refreshed every frame, which is what holds its dashboard to 20 fps.
- The benchmark is in [`benchmarks/uibench`](../benchmarks/uibench/): all nine apps and the runner script. Run `./run.sh` there to reproduce the figures on your own hardware.

### Reading the numbers

- **ImmyGo against Gio.** This shows what ImmyGo's layer costs. The same app written directly in Gio used more CPU per frame in all three animated scenes (2.2× in the dashboard, 1.5× in churn, 1.2× in the grid) and about the same memory. ImmyGo's `ui.Polyline` avoids Gio's general stroker, and ImmyGo caches shapes and text that a plain Gio app rebuilds every frame. Gio's binary is 3.8 MB smaller.
- **Against the other Go toolkits.**
  - go-gui drew the dashboard with the least CPU of all nine. ImmyGo used less in the grid and churn scenes, and both idle at 0.2%.
  - Shirei started fastest, was the smallest on disk, and used the least churn CPU of the Go toolkits, while drawing in software. It used the least memory in the dashboard, but its memory grew to 167 MB in churn and 193 MB in idle, more than ImmyGo's 141 MB. Its charts cost CPU because they are drawn on it, and it idles at 2.5%, against 0.2% for ImmyGo.
  - Fyne used more CPU than ImmyGo in every scene and started in 367 ms.
- **Where GPUI and Slint are ahead:** memory, and CPU per animated frame, except in churn, where Slint and ImmyGo were level. GPUI used 1.5× to 2.2× less CPU per frame than ImmyGo: it batches drawing into far fewer GPU calls, where Gio issues one per shape and per text label. GPUI also uses subpixel text antialiasing, so its text looks crisper on standard-density displays; Gio's text is greyscale-antialiased.
- **Against Tauri and Electron:** ImmyGo started fastest and used about half their memory. It used less CPU in every scene except the dashboard, where Electron used less.
- **What it means in practice:** on this machine every toolkit but Fyne kept 60 fps in every scene. The per-frame gap matters most for screens that redraw hundreds of shapes every frame; for ordinary apps, which redraw on input, the idle and startup figures matter more.
- **Compare figures only within one run.** The same apps measured on 2026-12-07 ([report](../benchmarks/uibench/reference-results/2026-12-07-i5-12600KF.md)) used more CPU and started more slowly than on 2026-12-08: ImmyGo's churn took 14.4 ms then and 9.5 ms now, and Slint's churn ran at 50.9 fps then and 60 now.

### On Wayland

The tables above are from an X11 session. The five Go toolkits were also run three times each from a Wayland session (GNOME 46) on the same machine and the same day. ImmyGo, Gio, go-gui and Shirei connected to Wayland directly; Fyne's default build supports only X11, so it ran through XWayland. All five drew on the GPU, checked while they ran. CPU per frame, X11 → Wayland:

| Scene | ImmyGo | Gio | Fyne (XWayland) | go-gui | Shirei |
|---|---:|---:|---:|---:|---:|
| dashboard | 3.78 → 3.40 ms | 8.37 → 7.94 ms | 56.8 → 53.1 ms | 1.75 → 1.32 ms | 14.1 → 12.2 ms |
| grid | 1.63 → 1.36 ms | 1.91 → 1.54 ms | 14.5 → 12.9 ms | 2.36 → 1.84 ms | 3.70 → 7.44 ms |
| churn | 9.53 → 7.90 ms | 14.1 → 12.3 ms | 12.8 → 11.0 ms | 11.3 → 10.2 ms | 5.69 → 14.3 ms |
| idle: CPU load (one core) | 0.2% → 0.3% | 0.2% → 0.3% | 1.0% → 2.1% | 0.2% → 0.4% | 2.5% → 2.3% |
| Startup to first frame | 76 → 84 ms | 78 → 83 ms | 367 → 347 ms | 114 → 179 ms | 54 → 77 ms |
| Memory while animating (PSS) | 129 → 134 MB | 135 → 140 MB | 160 → 157 MB | 124 → 153 MB | 98 → 202 MB |

- ImmyGo, Gio, Fyne and go-gui used 5% to 24% less CPU per animated frame on Wayland, and kept the same order: go-gui drew the dashboard with the least CPU, and ImmyGo used the least in the grid and churn scenes.
- Shirei draws in software on X11 and with OpenGL ES on Wayland. On Wayland it kept to the display's 60 Hz and drew the charts with a little less CPU, but the grid took twice the CPU, churn 2.5 times, and its memory doubled; over the run it allocated 5.6 GB, against 1.05 GB on X11. The three runs agreed within 1%. The app is the same on both, so this is how Shirei v0.10.0's Wayland renderer behaved on this machine, not a measure of its X11 path.
- The [unedited Wayland report](../benchmarks/uibench/reference-results/2026-12-08-i5-12600KF-wayland.md) has every metric.

### Build time

Build times depend on what each toolchain has cached, so the 2026-12-08 run reports them without a verdict. An earlier run of ImmyGo and GPUI alone, on 2026-12-05 ([report](../benchmarks/uibench/reference-results/2026-12-05-i5-12600KF.md)), shows the difference the caches make:

| | ImmyGo | GPUI |
|---|---:|---:|
| Release build of the benchmark app, as reported by the benchmark script | 1–6 s | 74–110 s |

These are the three runs on the benchmark machine in which the benchmark was built in a fresh directory, with dependency sources already downloaded: ImmyGo took 6 s, 1 s and 1 s; GPUI took 74 s, 88 s and 110 s.

This is not a cold-against-cold comparison, and it reflects how the two toolchains behave rather than a tuned measurement. Go keeps compiled packages in a machine-wide cache, so a fresh checkout reuses the framework it has already compiled. Cargo compiles dependencies per project, so a fresh checkout compiles GPUI again. ImmyGo's build from a truly empty cache is in the table below.

Measured separately for ImmyGo on a 4-core cloud VM:

| Build | Time |
|---|---:|
| First build from an empty Go build cache (`examples/ui-hello`) | 24 s |
| Rebuild after editing the app (`examples/ui-showcase`) | 1.6 s |
| Rebuild after editing the framework's `ui` package | 2.2 s |

The 2026-12-05 run measured lower CPU and startup figures for both ImmyGo and GPUI than the 2026-12-07 run did, so compare figures only within one run.

## Keeping your app fast

- **Check what you draw.** Run with `IMMYGO_FRAMESTATS=1` to print frames drawn per second. An idle app should print `0`.
- **Tell ImmyGo when background work finishes.** Change shared data through `ui.State`, or hand a goroutine's result to the UI with `ui.Post(func() { ... })`, which redraws once it has run.
- **Keep `State` changes out of the build function.** Each one asks for another frame, so the window redraws continuously. `IMMYGO_DEBUG=1` warns when this happens frame after frame.
- **Give large grids a height.** `ui.DataGrid` lays out only the rows in view, but inside a scroll container it sees unlimited space and lays out every row. Use `.Height(...)` or `ui.Flex(1, grid)`.
- **Use `ui.Polyline` for live lines.** Stroking a path yourself with Gio's `clip.Stroke` inside a `ui.ViewFunc` runs a general-purpose stroker on the CPU every frame. On the dashboard scene, switching the charts to `ui.Polyline` and caching the card shapes cut CPU per frame from 8.7 ms to 3.9 ms.
- **Keep text variety bounded on busy screens.** Gio caches text layout and glyph paths for about 1,000 distinct strings. A screen that shows more than that many different strings every frame re-shapes text continuously.

## Benchmarks in this repository

```bash
go test ./ui -run '^$' -bench . -benchmem       # build + layout of a frame, no window
go test ./widget -run '^$' -bench . -benchmem   # data grid and polyline
```

These measure ImmyGo's own build-and-layout work. They do not include Gio's rendering, which is the larger share of a frame.
