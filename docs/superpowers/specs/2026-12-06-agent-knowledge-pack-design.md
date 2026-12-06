# ImmyGo agent knowledge pack: design

Date: 2026-12-06. Status: approved in conversation; written spec awaiting review.

## Goal

Coding agents (Claude Code, Cursor, Codex and others) that are asked to build an
app with ImmyGo write correct, idiomatic code the first time, and agents asked
for a Go desktop GUI can find ImmyGo and start with it.

This is sub-project 1 of 4. The others, each with its own spec later:

2. **Headless core**: a public package that renders any view offscreen and
   records a view tree (widget, text, role, bounds).
3. **Eyes**: `immygo snap` and an MCP tool that return a screenshot and the
   layout tree as text, so an agent can see what it built.
4. **Hands**: a `uitest` package for scripted UI tests (click and type by
   label, assert on text and state).

Nothing in this spec depends on 2–4; the eval is designed so they can add
scores later.

## Audience and success

- Audience: developers who use coding agents to build ImmyGo apps. Agents
  operating *inside* ImmyGo apps are out of scope.
- Works with any agent; Claude Code gets the most packaged experience
  (a plugin).
- Success:
  - **Right first time:** on the eval tasks, code written with the pack
    compiles, uses the `ui` API, lays out, and triggers no `IMMYGO_DEBUG`
    warnings more often than without it.
  - **Agents pick ImmyGo:** immygo.app serves `llms.txt` and
    `llms-full.txt`; the README tells agents and people how to start.

## Problems this fixes

- `immygo new` scaffolds the low-level API (`app.New(...).WithLayout(func(gtx
  layout.Context, th *theme.Theme) ...)`, `widget.H1(...).Layout(gtx, th)`),
  not the declarative `ui` package the README leads with.
- The MCP widget catalogue and the code-generation prompts come from
  `ai/prompts.go` (342 hand-written lines) that nothing checks against the
  real API.
- ImmyGo's idioms and the behaviour changes of v0.1.7 (redraw on demand,
  fixed-width text fields, flex children filling their share) are spread over
  the docs and the CHANGELOG, where an agent rarely looks.

## Design

### 1. Repository layout (immygo repo)

```
.claude-plugin/
  marketplace.json       the repo is its own marketplace; one plugin, "immygo", source "./"
  plugin.json            name, description, version = the ImmyGo release
.mcp.json                the plugin's MCP server (see 2.5)
AGENTS.md                short guide for agents working ON this repo (build, test, conventions)
skills/
  embed.go               package skills; //go:embed immygo → var FS embed.FS
  skills_test.go         compiles every Go block in skills/immygo (see 3)
  immygo/
    SKILL.md
    reference/api.md     generated (see 1.2)
    reference/recipes.md
    reference/pitfalls.md
internal/apiindex/       the generator; `go generate ./skills` runs it
```

`skills.FS` is the single source of ImmyGo knowledge for every tool in this
repo: the MCP server, the code-generation prompts, `immygo new`,
`immygo agent init` and `immygo docs`.

#### 1.1 SKILL.md

Front matter: `name: immygo`; a description that triggers on building, editing
or debugging a Go GUI / desktop app with ImmyGo.

Body, short (target under 250 lines):

- **Mental model.** A build function returns a `ui.View`; `ui.Run` draws a
  frame only when something changes; state lives in `ui.State`; themes come
  through a `ThemeRef`.
- **The rules** (each with a two-line example):
  1. Write UI with the declarative `ui` package; drop to Gio only inside
     `ui.ViewFunc` when nothing in `ui` fits.
  2. Create stateful widgets (inputs, toggles, sliders, grids) once, outside
     the build function.
  3. Never change a `State` inside the build function.
  4. Change data from goroutines and timers with `ui.Post(...)` or a
     `ui.State`, never by writing a plain variable the build function reads.
  5. A view that animates by itself calls `ui.Invalidate()` while it runs.
  6. A child of `ui.Flex` gets exactly its share; use `ui.Spacer()` to keep a
     child content-sized.
  7. Text fields are 200dp wide unless given `.Width()` or a `ui.Flex` share.
  8. Draw live lines with `ui.Polyline`, not `clip.Stroke` in a `ViewFunc`.
  9. Take colours and type from the theme, not literals.
  10. Expose `New() (build func() ui.View, theme *ui.ThemeRefValue)` so the view
      can be laid out in a test.
- **Workflow.** Run with `IMMYGO_DEBUG=1` and fix every warning;
  `IMMYGO_FRAMESTATS=1` should print 0 frames per second when idle; the
  layout test pattern (`ui.Layout` on an `op.Ops`, no window or GPU);
  `go vet`.
- **Looking things up.** `reference/api.md` for the index, `go doc
  github.com/amken3d/immygo/ui <Name>` for detail, `reference/recipes.md`
  and `reference/pitfalls.md`.

The exact rule list is checked against the code while writing the plan;
any rule the code does not support is dropped, not softened.

#### 1.2 Generated API index

`internal/apiindex` reads the `ui` package with `go/doc` and writes
`skills/immygo/reference/api.md`: for each exported type, function and
method, its signature and the first sentence of its doc comment, grouped as
`go doc` groups them. Deterministic output (sorted; no timestamps).

- `//go:generate go run ../internal/apiindex -o immygo/reference/api.md` in
  `skills/embed.go`.
- A test regenerates the index in memory and fails if it differs from the
  committed file, with a message naming `go generate ./skills`.

Only the `ui` package is indexed in this sub-project. `widget`, `layout` and
`theme` are reached through `ui`; adding them later is one flag.

#### 1.3 Recipes and pitfalls

- `recipes.md`: one complete, compiling program each for a form with
  validation, a list and a data grid, live data from a goroutine, a dialog,
  page navigation, theme switching. Each under ~60 lines.
- `pitfalls.md`: each v0.1.7 behaviour change and each `IMMYGO_DEBUG` warning
  as *symptom → cause → fix*, with code.

### 2. Delivery

#### 2.1 `immygo new`

- The default template becomes a declarative `ui` app: a `New()` function per
  rule 10, `main` calling `ui.Run`, and a layout test (`main_test.go`).
- It also writes `AGENTS.md`, `CLAUDE.md` (one line: `@AGENTS.md`) and
  `.mcp.json` (2.5).
- Generated `AGENTS.md`: what the project is, how to run and test it, the
  rules from SKILL.md, and where the full reference is (`immygo docs`,
  https://immygo.app/llms-full.txt). It is rendered from `skills.FS`, so it
  matches the ImmyGo version that created it.
- `immygo new --ai "<description>"` keeps working; its prompt is built from
  the skill (2.4).

#### 2.2 `immygo agent init`

Writes the same `AGENTS.md`, `CLAUDE.md` and `.mcp.json` into the current Go
module. Never overwrites: an existing file is left alone and reported, and
`CLAUDE.md` that exists but lacks `@AGENTS.md` gets a printed suggestion, not
an edit.

#### 2.3 `immygo docs`

`immygo docs` prints SKILL.md; `immygo docs api|recipes|pitfalls` prints that
reference. For agents without MCP or plugins.

#### 2.4 MCP server and code generation

- `immygo_widget_catalog` returns the generated index (filtered by name as
  now).
- `immygo_search_docs` searches the skill's files as well as `docs/`.
- `immygo_generate_code` and `immygo new --ai` build their system prompt from
  SKILL.md and the index.
- `ai.WidgetCatalog()` and the hand-written catalogue in `ai/prompts.go` are
  removed or reduced to reading `skills.FS`. Anything else in `ai/prompts.go`
  that apps use stays, unchanged.

#### 2.5 MCP configuration

`.mcp.json` (the plugin's, and the one `immygo new` writes) runs:

```
go run github.com/amken3d/immygo/cmd/immygo@<version> mcp
```

with `<version>` the ImmyGo release. It needs only Go: `cmd/immygo` builds
without cgo, so no GUI libraries are needed, and the server always matches
the version it describes. The first start downloads and builds (seconds to a
minute); later starts use Go's cache. A test checks that the version in
`.claude-plugin/plugin.json` and in `.mcp.json` agree; the release checklist
gains "bump both".

#### 2.6 Claude Code plugin

```
/plugin marketplace add amken3d/immygo
/plugin install immygo@immygo
```

installs the skill and the MCP server. The manifest fields are checked
against the current Claude Code plugin documentation while writing the plan.

#### 2.7 immygo.app (Immygo-Website repo)

Generated at build time from the pinned ImmyGo module, like the docs:

- `/llms.txt`: what ImmyGo is (two sentences), install, and links to the docs
  pages and to `llms-full.txt`, in the llms.txt format.
- `/llms-full.txt`: SKILL.md, the API index, recipes, pitfalls and the docs,
  concatenated with headings.

Both are served as `text/plain; charset=utf-8`, precompressed like the rest of
the site. A test checks they exist in `dist/`, start with the expected
heading, and contain the pinned version.

#### 2.8 README

A section "Using ImmyGo with AI coding agents": the plugin commands,
`immygo agent init`, `immygo docs`, and the llms.txt URLs.

### 3. Correctness checks

- **Snippets compile.** `skills_test.go` extracts every fenced `go` block from
  `skills/immygo/**/*.md`. A block that starts with `package` is compiled as
  a file; any other block is wrapped in a function body inside a file with
  the standard imports (`ui`, `theme`, `time`, `fmt`) and compiled. A block
  fenced as `go no-compile` is skipped, and the test fails if more than three
  blocks are skipped. Compilation runs `go vet` on a temporary module that
  replaces `github.com/amken3d/immygo` with the repo, so it type-checks
  against the current code. Errors name the file and line of the block.
- **Index is current** (1.2) and **versions agree** (2.5).
- **Scaffold works.** A test runs the `immygo new` template generation into a
  temp dir and runs `go vet` and `go test` there (the layout test), against
  the repo via `replace`.
- **`agent init` never overwrites** (table test over existing-file cases).

These run in the existing `test.yml` workflow. They type-check and lay out
only, so they need no display.

### 4. Eval (run by hand, before releases)

```
evals/
  README.md          how to run, what is scored, cost
  run.sh             runs every task with and without the pack; prints a table
  tasks/<name>/
    prompt.md        the request given to the agent
    check_test.go    the task's checks, run against the agent's output
```

- **Tasks (6):** todo list; form with validation; clock ticking every second
  (tests `Post` / `State`); two equal columns (tests `Flex`); a 1,000-row
  grid; a themed settings page.
- Every prompt asks for a `New()` per rule 10, so checks can lay the view out.
- **Runner:** for each task and each mode, a fresh temp module (replace →
  this repo), then `claude -p "<prompt>"` with a turn limit. "With pack":
  `immygo agent init` run first. "Without": a bare module.
- **Scores per run:** compiles; `go vet` clean; uses the `ui` API (imports
  `ui`, calls `ui.Run`); `check_test.go` passes (it lays out the view with
  `IMMYGO_DEBUG=1`, captures the warnings and asserts there are none, plus
  task-specific asserts such as "the two columns have equal width").
- **Repeats:** each task runs three times per mode, because agent runs vary.
- **Output:** a table per task and mode showing passes out of three, and
  totals. Results are not stored in the repo.
- Cost and time are documented in `evals/README.md`; the runner refuses to
  start without `--yes` so nobody runs it by accident.

### 5. Out of scope

- Headless rendering, screenshots, a view tree, UI test helpers (sub-projects
  2–4).
- Agents inside ImmyGo apps.
- Editor-specific rule files beyond `AGENTS.md` / `CLAUDE.md` (for example
  `.cursor/rules`); `AGENTS.md` is read by most agents.
- Indexing packages other than `ui`.

## Risks

- **The rules go stale.** Mitigated by compiled snippets and the generated
  index; the rule text itself is reviewed whenever the CHANGELOG has a
  "Behaviour changes" section.
- **`go run ...@version` on first start** is slow and needs network. The
  README also documents `go install` and an `.mcp.json` that runs the
  installed `immygo mcp`.
- **The eval is noisy** (agent runs vary). Three runs per task and mode
  (section 4) show trends, not proof; a difference of one run in three is
  noise.
