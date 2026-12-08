<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="assets/logo/wordmark-dark.svg">
    <img src="assets/logo/wordmark-light.svg" alt="ImmyGo" height="56">
  </picture>
</p>

# ImmyGo

[![Go Reference](https://pkg.go.dev/badge/github.com/amken3d/immygo.svg)](https://pkg.go.dev/github.com/amken3d/immygo)
[![test](https://github.com/amken3d/immygo/actions/workflows/test.yml/badge.svg)](https://github.com/amken3d/immygo/actions/workflows/test.yml)
[![codecov](https://codecov.io/gh/amken3d/immygo/graph/badge.svg)](https://codecov.io/gh/amken3d/immygo)

ImmyGo is a high-level UI library for Go, built on [Gio](https://gioui.org). You describe the screen as plain Go values; ImmyGo draws it on the GPU and redraws only when something changes. An app ships as one small native binary with no browser inside.

It adds to Gio a declarative API, a widget set, themes, redraw on demand and view tests that run in `go test`. You can drop to Gio anywhere.

**Where it fits.** ImmyGo is a native toolkit, in the same family as [Gio](https://gioui.org), [Fyne](https://fyne.io), [go-gui](https://go-gui.com) and [Shirei](https://github.com/hasenj/go-shirei). It is not a web-view shell like Electron, Tauri or Wails: it cannot wrap a web app, and if you want HTML, CSS and the npm ecosystem, those are the right tools. It is for people who would write the app in Go anyway and want a window without a browser behind it.

<p align="center">
  <img src="assets/hero.gif" alt="The ImmyGo showcase: dragging a slider, flipping a toggle, filling in a form, opening the data grid, then switching from Fluent Light to Fluent Dark and Catppuccin Mocha" width="900">
</p>

<p align="center">
  <a href="https://immygo.app/#showcase"><strong>▶ Try the showcase in your browser</strong></a>
  &nbsp;·&nbsp; <a href="https://immygo.app">immygo.app</a>
</p>

## Why ImmyGo

- **Fast builds.** Rebuilding an app after a change takes about 2 seconds. A first build from an empty cache takes about 25 seconds. No code generation, no separate UI toolchain: `go build`.
- **GPU rendering.** Every shape, shadow and glyph is drawn on the GPU through Gio (Vulkan, Metal, Direct3D, OpenGL ES, WebGL). A 100,000-row grid, 1,200 live cells and eight streaming charts each hold 60 fps.
- **Idle means idle.** A frame is drawn only when state changes. A window with nothing happening uses about 0.2% of one CPU core.
- **Tested without a window.** `ui.CheckView` lays a view out inside `go test` and returns the warnings `IMMYGO_DEBUG` would print: a stateful widget recreated every frame, or a `State` changed on every frame. `ui.Layout` gives sizes to check. No display or GPU is needed, so the tests run in CI and in a coding agent's sandbox. See [Testing](docs/testing.md).
- **Small and self-contained.** One native binary of about 13 MB, no runtime to install, first frame in under 100 ms. Runs on Linux, macOS and Windows. The same program also compiles to WebAssembly and runs in a browser tab, drawn to a canvas: good for demos and internal tools, but it is not a web page.

Build times were measured on a 4-core cloud VM; the other figures come from the [benchmark](docs/performance.md) below.

## Quick start

```bash
go get github.com/amken3d/immygo
```

```go
package main

import (
    "fmt"

    "github.com/amken3d/immygo/ui"
)

func main() {
    count := ui.NewState(0)

    ui.Run("Hello", func() ui.View {
        return ui.Centered(
            ui.VStack(
                ui.Text(fmt.Sprintf("Count: %d", count.Get())).Title(),
                ui.Button("+1").OnClick(func() {
                    count.Update(func(n int) int { return n + 1 })
                }),
            ).Spacing(12),
        )
    })
}
```

```bash
go run .
```

System packages:

- **Linux (Debian/Ubuntu):** `sudo apt install libwayland-dev libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libx11-xcb-dev libvulkan-dev`
- **macOS:** `xcode-select --install`
- **Windows:** none

## Using ImmyGo with AI coding agents

ImmyGo ships a knowledge pack for coding agents: the rules that keep an
ImmyGo app correct, recipes, pitfalls and an API index generated from the
source. Every Go example in it is compiled by the tests.

**Claude Code.** Install the plugin (the skill plus the ImmyGo MCP server):

```
/plugin marketplace add amken3d/immygo
/plugin install immygo@immygo
```

**Any agent.** In your module's root, write `AGENTS.md` (the rules and how
to run and test the app), a `CLAUDE.md` that imports it, and a `.mcp.json`
for the MCP server. Existing files are never overwritten. `immygo docs`
prints the full guide for agents that can run commands:

```bash
go install github.com/amken3d/immygo/cmd/immygo@latest
immygo agent init
immygo docs              # the skill; also: immygo docs api | recipes | pitfalls
```

`immygo new myapp` writes the same files into a new project, with a test
that lays the view out without a window. An agent that runs `go test` sees
the same warnings you would, without opening the app; see
[Testing](docs/testing.md).

The MCP server has two tools, the `ui` API index and a docs search. It
answers from what is built into it, reads no files or settings, and makes
no network calls. The one in `.mcp.json` runs through `go run`, so its
first start downloads ImmyGo from the Go module proxy and builds it. With
the CLI installed, point it at the binary instead:

```json
{ "mcpServers": { "immygo": { "command": "immygo", "args": ["mcp"] } } }
```

The guide is also on the web for agents that read URLs: https://immygo.app/llms.txt and https://immygo.app/llms-full.txt.

## ImmyGo, GPUI, Slint, Tauri and Electron

This table does not yet include the closest comparisons, other Go toolkits: Gio itself, Fyne, go-gui and Shirei. They are next.

We wrote the same four-scene app in ImmyGo and in four other frameworks: [GPUI](https://www.gpui.rs) (Rust, behind the Zed editor), [Slint](https://slint.dev) (Rust and the .slint language), [Tauri](https://tauri.app) (Rust with the system's web view) and [Electron](https://www.electronjs.org) (JavaScript with a bundled Chromium). Then we ran them all on one machine with the same script.

| | ImmyGo | GPUI | Slint | Tauri | Electron |
|---|---:|---:|---:|---:|---:|
| Startup to first frame | **145 ms** | 230 ms | 524 ms | 1059 ms | 581 ms |
| Memory while animating (PSS) | 129 MB | **90 MB** | 91 MB | 236 MB | 304 MB |
| Processes | **1** | **1** | **1** | 3 | 7 |
| CPU per frame: 8 live line charts | 5.2 ms | 3.8 ms | **3.0 ms** | 8.4 ms | 4.9 ms |
| CPU per frame: scrolling 100,000 rows | 2.2 ms | **1.8 ms** | 1.9 ms | 8.0 ms | 3.7 ms |
| 120 of 1,200 cells changing every frame | 59.6 fps, 14.4 ms CPU | **59.7 fps, 8.1 ms CPU** | 50.9 fps, 17.8 ms CPU | 40.3 fps, 27.1 ms CPU | 57.8 fps, 19.7 ms CPU |
| Idle: one label changing each second | **0.2% of a core** | 0.6% | **0.2%** | 1.1% | 1.8% |
| Size on disk | 13.7 MB | 27.6 MB | 22.5 MB | **7.1 MB**, plus the system's WebKitGTK | 274 MB |

ImmyGo starts first and, with Slint, uses the least CPU when idle. In the churn scene it keeps 59.6 fps, with GPUI at 59.7; Electron drops to 57.8, Slint to 50.9 and Tauri to 40.3. GPUI and Slint use less memory and less CPU per frame, and Electron draws the dashboard with less CPU than ImmyGo. Tauri is the smallest on disk because it uses the system's WebKitGTK; Electron is twenty times ImmyGo's size. GPUI's text is also crisper on standard-density displays, because it uses subpixel antialiasing.

Intel i5-12600KF, Linux, X11, 60 Hz, 2026-12-07, medians of three runs; multi-process apps are summed over all their processes, and memory is PSS, so shared pages count once. Every metric is in the [unedited report](benchmarks/uibench/reference-results/2026-12-07-i5-12600KF.md); reproduce it with [`benchmarks/uibench`](benchmarks/uibench/), and see [docs/performance.md](docs/performance.md) for conditions and caveats. Recordings of all five apps are on [immygo.app](https://immygo.app/#cmp-h).

<p align="center">
  <img src="assets/uibench-side-by-side.gif" alt="The benchmark app in ImmyGo (left) and GPUI (right), running the same scripted scenes: a dashboard of eight live traces, a scrolling data grid, 1,200 cells changing every frame, and an idle screen" width="800">
  <br><sub>Left: ImmyGo (Go). Right: GPUI (Rust). Each app recorded on its own; 3 seconds of each scene, at real speed. Recorded by <a href="benchmarks/uibench/record.sh"><code>benchmarks/uibench/record.sh</code></a>.</sub>
</p>

## What you get

- **25+ widgets:** buttons, inputs, toggles, sliders, dropdowns, date picker, data grid, tree, tabs, dialogs, drawers, snackbars, context menus, 32 icons.
- **Layout:** `VStack`, `HStack`, `ZStack`, `Grid`, `Flex`, `Scroll`, responsive breakpoints, page navigation with transitions.
- **State:** `ui.NewState`, `ui.Computed`, and `ui.Post` for handing results from goroutines to the UI.
- **Ten themes:** Fluent, Material 3, Catppuccin, Nord and Solarized, each light and dark, switchable at runtime, with a font scale.
- **Node canvas:** a flow-graph editor with pan, zoom, typed ports and live widgets inside nodes.
- **Charts:** `ui.Polyline` for lines that change every frame.
- **Escape hatch:** drop to raw Gio anywhere with `ui.ViewFunc`, or use the lower-level `widget` and `layout` packages directly.

<table>
  <tr>
    <td width="50%"><img src="assets/themes.gif" alt="The showcase's controls page switching between Fluent Dark, Catppuccin Mocha, Nord Dark, Nord Light and Fluent Light"></td>
    <td width="50%"><img src="assets/node-canvas.gif" alt="The node canvas: moving a node, wiring Parse JSON to Store DB and Store DB to Notify, then using a toggle and a slider inside nodes"></td>
  </tr>
  <tr>
    <td align="center">Themes switch at runtime</td>
    <td align="center">Node canvas with typed ports and widgets inside nodes</td>
  </tr>
</table>

## AI tooling

ImmyGo ships a CLI that can scaffold and edit apps from a description, using a local model (Yzma, Ollama) or the Anthropic API.

```bash
immygo new myapp --ai "a todo list with add and delete"   # scaffold from a description
immygo dev --ai ./myapp/                                   # live reload plus an AI assistant
immygo mcp                                                 # API reference and docs search for agents
```

For agents that write ImmyGo code, see [Using ImmyGo with AI coding agents](#using-immygo-with-ai-coding-agents).

See the [AI guide](docs/ai.md).

## Examples

```bash
cd examples/ui-showcase && go run .
```

| Example | What it shows |
|---|---|
| `examples/ui-hello` | Counter in 32 lines |
| `examples/ui-form` | Sign-up form with a dark mode toggle |
| `examples/ui-showcase` | Every widget, theme picker, node canvas |
| `examples/todoapp` | CRUD app mixing declarative views and raw Gio |
| `examples/node-canvas` | Flow editor with palette, save and load |
| `examples/signal` | Live waveform with sliders and ten themes; idle when paused |
| `examples/live-data` | Four live traces over a 100,000-row grid |
| `examples/hello`, `examples/dashboard` | The lower-level API |

<p align="center">
  <img src="assets/live-data.gif" alt="examples/live-data: four live traces above a 100,000-row data grid that is scrolled with the mouse wheel and jumped to row 50,000, the end and the top" width="640">
</p>

Apart from the benchmark recording, the GIFs in this README are recorded offscreen by [`scripts/readme-gifs`](scripts/readme-gifs/main.go), which drives the views with scripted input; `go run ./scripts/readme-gifs` regenerates them (needs ffmpeg).

## Built with ImmyGo

ImmyGo can be used to build dashboards, apps and screens for devices.

[Pingo](https://github.com/amken3d/Pingo), a pin planner for Raspberry Pi
Pico, Teensy and ESP32 boards with conflict detection and an AI assistant,
is written with ImmyGo's `ui` package:

<p align="center">
  <img src="assets/pingo.webp" alt="Pingo: an ESP32 DevKitC's pin header with each pin's functions, the SPI peripheral's pins listed, GPIO18 assigned to SPI3 SCK, and an inspector showing GPIO12's functions and caveats" width="900">
</p>

In bmxos, a pick-and-place machine's macro editor is ImmyGo's node canvas:

<table>
  <tr>
    <td width="58%"><img src="assets/bmxos/macro-editor.webp" alt="The pick-and-place machine's macro editor: a palette of machine nodes, and a macro that homes only if needed, asks whether the board is clear, then runs the job-start block"></td>
    <td width="42%"><img src="assets/bmxos/panel-vision.webp" alt="The machine's touch panel: the top camera on a board, a fiducial picked, and its offset in millimetres"></td>
  </tr>
  <tr>
    <td align="center">The macro editor: ImmyGo's node canvas, in the browser as WebAssembly</td>
    <td align="center">A touch panel, drawn with Gio (the toolkit under ImmyGo), not ImmyGo widgets</td>
  </tr>
</table>

The bmxos screens are rendered in software from the shipping code, with sample data.

## Documentation

- [Getting started](docs/getting-started.md)
- [Widgets](docs/widgets.md)
- [Layouts](docs/layouts.md)
- [Theming](docs/theming.md)
- [Testing](docs/testing.md)
- [Node canvas](docs/canvas.md)
- [AI integration](docs/ai.md)
- [Performance and the framework comparison](docs/performance.md)

## License

MIT

## Development notes

This project was built with significant AI assistance (primarily Claude Code by Anthropic) for code generation, documentation, and scaffolding.
ImmyGo itself is designed to be AI-first, so this is consistent with the project's own philosophy rather than something to hide.
