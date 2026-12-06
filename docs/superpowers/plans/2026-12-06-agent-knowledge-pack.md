# Agent Knowledge Pack Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Coding agents writing ImmyGo apps get accurate, current ImmyGo knowledge (a skill, a generated API index, recipes, pitfalls) through every entry point — `immygo new`, `immygo agent init`, `immygo docs`, the MCP server, a Claude Code plugin and immygo.app's llms.txt — and an eval shows whether it helps.

**Architecture:** A new `skills` package embeds `skills/immygo/` (SKILL.md and references) and `skills/templates/` (files written into users' projects); every tool reads that one FS. The API index is generated from the `ui` package by `internal/apiindex` and checked for staleness in a test; every Go block in the skill is type-checked in a test. A new `ui.CheckView` runs a view through frames with the `IMMYGO_DEBUG` detectors so tests and the eval can assert "no warnings".

**Tech Stack:** Go 1.26 (`go/doc`, `go/parser`, `embed`, `text/template`), Claude Code plugin manifests, `claude plugin eval`; Astro site (Node) for llms.txt.

**Spec:** `docs/superpowers/specs/2026-12-06-agent-knowledge-pack-design.md`

## Global Constraints

- Go minimum stays `go 1.26.0`; CI tests on `1.26.x` and `stable` — generated files must be identical under both.
- `cmd/immygo` must keep building with `CGO_ENABLED=0` (it must not import `ui`, `widget` or `gioui.org/app`); `skills` imports only the standard library.
- Public API changes are additive only: `ai.WidgetCatalog`, `ai.ImmyGoSystemPrompt`, `ai.CodeGenPrompt`, `ai.ScaffoldPrompt` keep their signatures.
- Version: `immygo.Version` is the single source; it is `"0.1.7"` until the next release, and `.claude-plugin/plugin.json`, the marketplace entry and both `.mcp.json` pins must equal it.
- MCP command (spec 2.5): `go run github.com/amken3d/immygo/cmd/immygo@v<Version> mcp`. The plugin declares it under `mcpServers` in `.claude-plugin/plugin.json`; there is no `.mcp.json` at the repo root (see Planning decisions). Projects created by `immygo new` / `immygo agent init` get a `.mcp.json`.
- Plugin and marketplace name: `immygo` (not reserved); install id `immygo@immygo`.
- No `Co-Authored-By` trailer in any commit. No push, PR or tag without asking the user.
- SKILL.md under 250 lines; recipes each under ~60 lines; at most three `go no-compile` blocks in the whole skill.
- Snippets are type-checked with `GOOS=js GOARCH=wasm go vet` (needs no cgo or display); scaffold tests run natively and are skipped under `-short`.

## Planning decisions

Decisions made while planning, beyond or against the spec's letter; each is the executor's to keep unless a task proves it wrong:

1. **`ui.CheckView` is added (Task 2).** Spec §4 has the eval capture `IMMYGO_DEBUG` warnings, but the detectors run only inside `ui.Run`'s frame loop; `ui.Layout` never triggers them. A public helper is the smallest seam, and the skill's workflow and the scaffold's test use it too.
2. **`immygo.Version`, the CLI version and the scaffold's `go.mod` are fixed (Task 1, Task 6).** They say 0.1.1 / gioui v0.9.0 / go 1.24; spec §3's "scaffold works" test cannot pass with them.
3. **Plugin MCP server lives in `plugin.json`, not a root `.mcp.json`** (spec §1, §2.5 named `.mcp.json`). Claude Code also reads a root `.mcp.json` as project config, so everyone opening the immygo repo would be prompted to start the server.
4. **The eval uses its own runner, not `claude plugin eval`.** `plugin eval` has no command/exit-code grader ("There are no custom-code graders"), so it cannot score compiles / vet / tests truthfully. The runner uses `claude -p`; the with-pack arm is `immygo agent init` plus `--plugin-dir <repo>` (the skill and MCP server), the without arm neither.
5. **Task-specific eval checks are limited to what a test can see today**: `ui.CheckView` warnings, the view filling its size, functions the prompt asks the agent to expose, and source patterns. Spec §4's "the two columns have equal width" needs the view tree of sub-project 2 and is deferred to it.
6. **llms.txt (Task 11) waits for a release** that contains `skills/` and the site pinned to it.

## Review Focus

1. `immygo agent init` run where files already exist (including a `CLAUDE.md` with the user's own content, and a `.mcp.json` with other servers): nothing is modified; each skipped file is reported; a CLAUDE.md lacking `@AGENTS.md` gets a printed one-line suggestion. — Task 7 table test.
2. `immygo agent init` outside a Go module: exits non-zero with "no go.mod here; run it in your module's root" and writes nothing. — Task 7.
3. Generated API index differing between Go 1.26 and the latest Go (go/doc or go/printer formatting): the index renders signatures with `go/printer` using fixed config and no Go-version-dependent content; the staleness test runs on both CI Go versions. — Task 3.
4. `immygo mcp` started by `go run …@version` from the module cache, where `docs/` lookup by `runtime.Caller` may fail: `immygo_search_docs` still searches the embedded skill and returns results. — Task 5 test with the docs dir absent.
5. `immygo new` with a project name that is not a valid module path element (spaces, uppercase, leading digit, `my app`): the module path is derived as today (`filepath.Base`), and an invalid one fails with a clear error before any file is written. — Task 6 test.

---

### Task 1: One version source

**Files:**
- Modify: `immygo.go:55` (`const Version = "0.1.1"` → `"0.1.7"`)
- Modify: `cmd/immygo/main.go:21` (drop local `version`; print `immygo.Version`)
- Create: `version_test.go` (package `immygo`)
- Create: `AGENTS.md` (contributors' guide for agents working on this repo)

**Interfaces:**
- Produces: `immygo.Version` (string, no `v`), the only version constant; later tasks compare against it.

- [ ] **Step 1: Write the failing test** `TestVersionMatchesChangelog` in `version_test.go`: read `CHANGELOG.md`, find the first line matching `^## v(\d+\.\d+\.\d+) ` and assert it equals `Version`; failure message: `immygo.Version is %q but CHANGELOG's latest release is %q; bump immygo.go`.
- [ ] **Step 2: Run** `go test -run TestVersionMatchesChangelog .` — Expected: FAIL (`"0.1.1"` vs `"0.1.7"`).
- [ ] **Step 3: Implement**: set `Version = "0.1.7"`; in `cmd/immygo/main.go` remove `const version` and print `immygo.Version` for `immygo version` (output `immygo 0.1.7`).
- [ ] **Step 4: Write `AGENTS.md`** (≤60 lines): what the repo is; `go build ./...`, `go vet ./...`, `go test ./...` (and `-short` for the quick loop); the Gio apt packages from `.github/workflows/test.yml`; `go generate ./skills` after changing the `ui` API; the skill lives in `skills/immygo/` and every Go block must compile; **Releasing**: bump `immygo.Version`, CHANGELOG heading, `.claude-plugin/plugin.json`, marketplace entry and `.mcp.json` pins (tests fail until all agree), tag `vX.Y.Z`.
- [ ] **Step 5: Run** `go test -run TestVersionMatchesChangelog . && go run ./cmd/immygo version` — Expected: PASS, `immygo 0.1.7`.
- [ ] **Step 6: Commit** — `git add immygo.go version_test.go cmd/immygo/main.go AGENTS.md && git commit -m "One version source: immygo.Version, checked against the CHANGELOG; AGENTS.md for contributors"`

### Task 2: `ui.CheckView`

**Files:**
- Create: `ui/check.go`, `ui/check_test.go`
- Modify: `ui/lifecycle.go:48` (write warnings to the same writer as buildwarn, `buildWarnOut`, instead of `os.Stderr`)

**Interfaces:**
- Produces: `func CheckView(th *theme.Theme, size image.Point, frames int, build func() View) []string` — lays out `build()` `frames` times at `size` px — `frames` below `buildWarnFrames+1` (31) is raised to 31, since the build-state warning needs 30 frames in a row; pass 0 for "enough" — with `PxPerDp: 1`, with the debug detectors on, and returns each warning's text (trimmed, one entry per warning). Restores the previous debug state and warning writer. Doc comment: not safe to call from parallel tests.
- Consumes: existing `beginBuild`, `endBuild`, `debugCheckLifecycle`, `debugEnabled`, `buildWarnOut`, the lifecycle counters.

- [ ] **Step 1: Write failing tests** in `ui/check_test.go`:
  - `TestCheckViewClean`: a `VStack(Text("hi"), Button("ok", nil))` → `len(CheckView(...)) == 0`.
  - `TestCheckViewStatefulInBuild`: build creates `DataGrid(Col("a"))` each call (the lifecycle detector counts only `DataGrid`, `Tree`, `Accordion`, `ContextMenu` and `SnackbarManager`) → exactly one warning containing `stateful widget`.
  - `TestCheckViewStateSetInBuild`: build calls `s.Set(s.Get()+1)` on a `NewState(0)` → one warning containing `changed a State`.
  - `TestCheckViewRepeatable`: calling the stateful-in-build case twice warns both times (counters reset per call).
  - `TestCheckViewRestoresDebug`: `debugEnabled` and `buildWarnOut` equal their prior values afterwards.
- [ ] **Step 2: Run** `go test -run TestCheckView ./ui` — Expected: FAIL (`undefined: CheckView`).
- [ ] **Step 3: Implement** `CheckView` in `ui/check.go`: swap in a buffer writer and `debugEnabled = true`, reset the lifecycle counters (`statefulLifecycleFrame`, `statefulCtorThisFrame`, `statefulLifecycleWarned`) and `buildWarn` (`streak`, `hit`, `reported`), then per frame `beginBuild(); v := build(); endBuild(); Layout(gtx, th, v); debugCheckLifecycle()` on a fresh `op.Ops`, then split the buffer into warnings (each starts with `[IMMYGO_DEBUG]`). Change `lifecycle.go` to `fmt.Fprintf(buildWarnOut, …)`.
- [ ] **Step 4: Run** `go test ./ui` — Expected: PASS (all ui tests, not just the new ones).
- [ ] **Step 5: Commit** — `git add ui/check.go ui/check_test.go ui/lifecycle.go && git commit -m "ui.CheckView: lay a view out for a few frames and return IMMYGO_DEBUG warnings"`; add a CHANGELOG `### Added` line under `## Unreleased` in the same commit.

### Task 3: `skills` package and the generated API index

**Files:**
- Create: `internal/apiindex/apiindex.go`, `internal/apiindex/apiindex_test.go`, `internal/apiindex/cmd/apiindex/main.go`
- Create: `skills/embed.go`, `skills/skills_test.go` (index part), `skills/immygo/reference/api.md` (generated)

**Interfaces:**
- Produces:
  - `apiindex.Render(dir, importPath string) ([]byte, error)` — markdown index of the package in `dir`.
  - `skills.FS embed.FS` (embeds `immygo` and `templates`).
  - `skills.Topics = []string{"skill", "api", "recipes", "pitfalls"}`.
  - `skills.Doc(topic string) (string, error)` — `"skill"` or `""` → `immygo/SKILL.md`; others → `immygo/reference/<topic>.md`; unknown → error `unknown topic %q (want one of skill, api, recipes, pitfalls)`.
  - `skills.Rules() string` — the text between `<!-- rules:start -->` and `<!-- rules:end -->` in SKILL.md (used by Tasks 5 and 6).
- Index format (exact): line 1 `# ImmyGo ui API index`; a note line `Generated from github.com/amken3d/immygo/ui by go generate ./skills. Do not edit. Details: go doc github.com/amken3d/immygo/ui <Name>`; `## Constants and variables` (one line per decl: names only); `## Functions` (``- `func Name(...) ...` — first sentence``); `## Types` with `### type Name` per type, then its constructors and methods as `- ` lines in `go doc` order. Sorted as `go/doc` sorts; no timestamps; signatures printed with `go/printer` (`printer.Config{Mode: printer.UseSpaces, Tabwidth: 8}`), bodies stripped.

- [ ] **Step 1: Write failing tests** in `internal/apiindex/apiindex_test.go`: `TestRenderTestdata` on a tiny package in `internal/apiindex/testdata/p` (one const, one func, one type with a constructor and a method) compared with a golden `testdata/p.md`; `TestRenderDeterministic` (two renders byte-equal).
- [ ] **Step 2: Run** `go test ./internal/apiindex` — Expected: FAIL (`undefined: Render`).
- [ ] **Step 3: Implement** `Render` (go/parser `ParseDir` excluding `_test.go`, `doc.New` with `doc.Mode(0)`, first sentence via `(*doc.Package).Synopsis`) and `cmd/apiindex` (`-o file`, positional package dir; import path flag `-import`).
- [ ] **Step 4: Run** `go test ./internal/apiindex` — Expected: PASS.
- [ ] **Step 5: Write failing tests** in `skills/skills_test.go`: `TestAPIIndexCurrent` (render `../ui` in memory; compare with `immygo/reference/api.md`; failure says `api.md is stale: run go generate ./skills`); `TestAPIIndexCoversCore` (contains `func Run(`, `func Flex(`, `func Post(`, `type ThemeRefValue`, `func CheckView(`); `TestDocTopics` (each topic loads; `Doc("nope")` errors).
- [ ] **Step 6: Run** `go test ./skills` — Expected: FAIL (no package / no files).
- [ ] **Step 7: Implement** `skills/embed.go` with `//go:generate go run ../internal/apiindex/cmd/apiindex -import github.com/amken3d/immygo/ui -o immygo/reference/api.md ../ui`, `//go:embed immygo templates`, `Doc`, `Rules`. Create placeholder-free minimal `immygo/SKILL.md` (front matter + rules markers with the ten rules' headings only — Task 4 fills it), empty-but-valid `recipes.md`/`pitfalls.md` headings, and `templates/.keep`; run `go generate ./skills`.
- [ ] **Step 8: Run** `go test ./skills ./internal/apiindex && CGO_ENABLED=0 go build ./skills` — Expected: PASS.
- [ ] **Step 9: Commit** — `git add internal/apiindex skills && git commit -m "skills package; API index generated from the ui package and checked for staleness"`

### Task 4: The skill's content, every snippet type-checked

**Files:**
- Modify: `skills/immygo/SKILL.md`, `skills/immygo/reference/recipes.md`, `skills/immygo/reference/pitfalls.md`
- Modify: `skills/skills_test.go` (snippet test)

**Interfaces:**
- Consumes: `ui.CheckView` (Task 2) — named in SKILL.md's workflow section and used in one recipe's test snippet.
- Produces: SKILL.md with `name: immygo` front matter, the rules between the markers (Task 3), content per spec §1.1; recipes per §1.3 (form with validation, list and data grid, live data from a goroutine with `ui.Post`/`State`, dialog, page navigation, theme switching); pitfalls per §1.3 (each v0.1.7 behaviour change and each `IMMYGO_DEBUG` warning as symptom → cause → fix).

- [ ] **Step 1: Write the failing test** `TestSnippetsTypeCheck` in `skills/skills_test.go`: walk `skills/immygo/**/*.md`; extract fenced blocks whose info string is exactly `go` (skip `go no-compile`, fail if more than 3 are skipped); a block starting with `package` is written as its own file; any other block is wrapped as `package main` + imports (`fmt`, `time`, `image/color`, `github.com/amken3d/immygo/ui`, `github.com/amken3d/immygo/theme`) + `var _ = fmt.Sprint; var _ = time.Second; var _ color.NRGBA; var _ *theme.Theme` + `func snippet() { <block> }`. Each block goes in its own directory of one temp module whose `go.mod` has `require github.com/amken3d/immygo v0.0.0` and `replace github.com/amken3d/immygo => <repo root>` (copy the repo's `go.sum`). Run `GOOS=js GOARCH=wasm go vet ./...` once; map each error's directory back to `file.md:line` and report those. Also `TestSkillShape`: SKILL.md < 250 lines; front matter has `name: immygo` and a `description:`; rules block has exactly 10 numbered rules.
- [ ] **Step 2: Run** `go test -run 'TestSnippetsTypeCheck|TestSkillShape' ./skills` — Expected: FAIL (rules count 0 / no blocks).
- [ ] **Step 3: Write the content.** Check every rule against the code before writing it (spec §1.1: a rule the code does not support is dropped, not softened); rule 10's signature is `New() (build func() ui.View, theme *ui.ThemeRefValue)` as in `examples/signal/signal`.
- [ ] **Step 4: Run** `go test ./skills` — Expected: PASS; then break one snippet on purpose (rename a function) and confirm the failure names `recipes.md:<line>`; revert.
- [ ] **Step 5: Commit** — `git add skills && git commit -m "ImmyGo skill: rules, workflow, recipes and pitfalls; every Go block type-checked"`

### Task 5: MCP server and prompts read the pack

**Files:**
- Modify: `ai/prompts.go` (`WidgetCatalog` returns `skills.Doc("api")`; `ImmyGoSystemPrompt` = role line + `skills.Rules()` + index; delete the hand-written catalogue text)
- Modify: `cmd/immygo/mcp/catalog.go` (`filterCatalog`: a `## ` or `### ` heading starts a section; keep a section whose heading contains the term; keep any line containing it)
- Modify: `cmd/immygo/mcp/docs.go` (search `skills.FS` markdown as well as `docs/`; when no docs dir is found, still search the skill)
- Create/Modify tests: `ai/prompts_test.go`, `cmd/immygo/mcp/catalog_test.go`, `cmd/immygo/mcp/docs_test.go`

**Interfaces:**
- Consumes: `skills.Doc`, `skills.Rules`, `skills.FS` (Task 3).

- [ ] **Step 1: Write failing tests**: `TestWidgetCatalogIsGenerated` (`ai.WidgetCatalog()` equals `skills.Doc("api")`); `TestSystemPromptHasRules` (contains `skills.Rules()` and `ui.Post`); `TestFilterCatalogType` (filter `slider` returns the `### type SliderView` heading line and the `func Slider(` line, and nothing from `### type TextView`); `TestSearchDocsWithoutDocsDir` (search `Flex` with docs dir lookup forced empty → non-empty result from the skill).
- [ ] **Step 2: Run** `go test ./ai ./cmd/immygo/...` — Expected: FAIL.
- [ ] **Step 3: Implement** as listed under Files. For `TestSearchDocsWithoutDocsDir`, make the docs dir a package variable the test can blank.
- [ ] **Step 4: Run** `go test ./ai ./cmd/immygo/... && CGO_ENABLED=0 go build ./cmd/immygo` — Expected: PASS.
- [ ] **Step 5: Commit** — `git commit -am "MCP catalogue, docs search and code-generation prompts read the generated pack"`

### Task 6: `immygo new` scaffolds a declarative app with agent files

**Files:**
- Create: `skills/templates/main.go.tmpl`, `skills/templates/main_test.go.tmpl`, `skills/templates/AGENTS.md.tmpl`, `skills/templates/CLAUDE.md`, `skills/templates/mcp.json.tmpl`
- Create: `cmd/immygo/agentfiles/agentfiles.go`, `cmd/immygo/agentfiles/agentfiles_test.go`
- Modify: `cmd/immygo/scaffold/scaffold.go` (template from `skills`; `go.mod` = `module <name>` / `go 1.26` / `require github.com/amken3d/immygo v<Version>`; writes agent files; validates the name first)
- Create: `cmd/immygo/scaffold/scaffold_test.go`

**Interfaces:**
- Produces:
  - `agentfiles.Files(version string) (map[string][]byte, error)` — keys `AGENTS.md`, `CLAUDE.md`, `.mcp.json`. `AGENTS.md.tmpl` gets `{{.Version}}` and `{{.Rules}}` (`skills.Rules()`); `CLAUDE.md` is exactly `@AGENTS.md\n`; `.mcp.json` runs the MCP command from Global Constraints.
  - `agentfiles.Write(dir string, files map[string][]byte) (written, skipped []string, err error)` — creates each file only if absent (`os.OpenFile` with `O_CREATE|O_EXCL`), never modifies; returns names sorted.
  - `scaffold.Files(name string) (map[string][]byte, error)` — everything `immygo new` writes except agent files, so the test can render without running `go mod tidy`.
- Consumes: `skills.FS`, `skills.Rules` (Task 3), `immygo.Version` (Task 1).
- Template app: package `main`, `func New() (build func() ui.View, theme *ui.ThemeRefValue)`, `main()` calls `ui.Run(<title>, build, ui.WithThemeRef(theme))`; a counter in a `ui.State`; `main_test.go` asserts `ui.CheckView(...)` returns no warnings and `ui.Layout` fills 800×600.

- [ ] **Step 1: Write failing tests**: `TestFilesRender` (agentfiles: three keys; AGENTS.md contains the version and rule 4's text; `.mcp.json` parses as JSON and its args contain `cmd/immygo@v0.1.7`); `TestWriteNeverOverwrites` (pre-existing `CLAUDE.md` with `mine` → unchanged, listed in skipped); `TestScaffoldNames` (table: `myapp` ok; `my app`, `9app`, `` → error mentioning the name, no directory created); `TestScaffoldBuildsAndPasses` (skip if `testing.Short()`; render into `t.TempDir()`, add `replace github.com/amken3d/immygo => <repo>`, run `go mod tidy`, `go vet ./...`, `go test ./...` there; all exit 0).
- [ ] **Step 2: Run** `go test ./cmd/immygo/...` — Expected: FAIL.
- [ ] **Step 3: Implement** per Interfaces; delete `defaultTemplate`. `--ai` path unchanged except it still writes agent files.
- [ ] **Step 4: Run** `go test ./cmd/immygo/... && CGO_ENABLED=0 go build ./cmd/immygo` — Expected: PASS.
- [ ] **Step 5: Commit** — `git add skills/templates cmd/immygo && git commit -m "immygo new: declarative ui template with a layout test, current versions, and AGENTS.md/CLAUDE.md/.mcp.json"`

### Task 7: `immygo agent init` and `immygo docs`

**Files:**
- Modify: `cmd/immygo/main.go` (cases `agent` with sub-command `init`, and `docs [topic]`; usage text)
- Create: `cmd/immygo/agentcmd.go`, `cmd/immygo/agentcmd_test.go`

**Interfaces:**
- Produces: `runAgentInit(dir string, out io.Writer) error`, `runDocs(topic string, out io.Writer) error`.
- Consumes: `agentfiles.Files/Write` (Task 6), `skills.Doc` (Task 3), `immygo.Version`.

- [ ] **Step 1: Write failing tests** (table in `agentcmd_test.go`): empty module dir → writes 3 files, output lists them; dir with own `CLAUDE.md` (no `@AGENTS.md`) → CLAUDE.md byte-identical, output contains `add a line "@AGENTS.md" to CLAUDE.md`; dir with `.mcp.json` holding another server → unchanged, reported skipped; dir without `go.mod` → error `no go.mod here; run it in your module's root`, nothing written; `runDocs("api")` output starts with `# ImmyGo ui API index`; `runDocs("x")` errors with the topics list.
- [ ] **Step 2: Run** `go test ./cmd/immygo` — Expected: FAIL.
- [ ] **Step 3: Implement**; `main` exits 1 with the error on failure.
- [ ] **Step 4: Run** `go test ./cmd/immygo/... && go run ./cmd/immygo docs | head -3` — Expected: PASS; SKILL.md front matter printed.
- [ ] **Step 5: Commit** — `git commit -am "immygo agent init and immygo docs"` (include new files).

### Task 8: Claude Code plugin and marketplace

**Files:**
- Create: `.claude-plugin/plugin.json`, `.claude-plugin/marketplace.json`
- Create: `plugin_test.go` (package `immygo`)

**Interfaces:**
- Consumes: `immygo.Version`; the MCP command (Global Constraints); `skills/templates/mcp.json.tmpl` (Task 6).
- `plugin.json` fields: `name: "immygo"`, `displayName: "ImmyGo"`, `version: "0.1.7"`, `description: "Build Go desktop and web GUIs with ImmyGo: the ImmyGo skill and the immygo MCP server."`, `author: {"name": "Amken USA"}`, `homepage: "https://immygo.app"`, `repository: "https://github.com/amken3d/immygo"`, `license: "MIT"`, `keywords: ["go", "gui", "gio", "immygo"]`, `mcpServers: {"immygo": {"command": "go", "args": ["run", "github.com/amken3d/immygo/cmd/immygo@v0.1.7", "mcp"]}}`. The skill is found at its default path `skills/immygo/SKILL.md`.
- `marketplace.json`: `name: "immygo"`, `owner: {"name": "Amken USA"}`, `description: "ImmyGo's Claude Code plugin"`, `plugins: [{"name": "immygo", "source": "./", "description": <same as plugin.json>, "version": "0.1.7"}]`.

- [ ] **Step 1: Write the failing test** `TestPluginVersionsAgree` in `plugin_test.go`: `plugin.json` `version` == `Version`; the marketplace entry named `immygo` has `version` == `Version` and `source` `./`; `plugin.json` `mcpServers.immygo.args` contains `github.com/amken3d/immygo/cmd/immygo@v`+`Version`; `agentfiles.Files(Version)`'s `.mcp.json` has the same `command` and `args` as `plugin.json`'s server (one MCP command everywhere).
- [ ] **Step 2: Run** `go test -run TestPluginVersionsAgree .` — Expected: FAIL (files missing).
- [ ] **Step 3: Write both manifests** per Interfaces.
- [ ] **Step 4: Run** `go test -run TestPluginVersionsAgree . && claude plugin validate . --strict` — Expected: PASS; validate exits 0 with no warnings (it checks both manifests, the skill's front matter and the MCP entry).
- [ ] **Step 5: Try it** (manual, local): `claude plugin marketplace add ./` then `claude plugin install immygo@immygo`, start `claude` in a scratch module and confirm `/immygo:immygo` is listed and `immygo` MCP tools appear (first start builds via `go run`); then `claude plugin uninstall immygo@immygo` and `claude plugin marketplace remove immygo`. Note the result in the commit message.
- [ ] **Step 6: Commit** — `git add .claude-plugin plugin_test.go && git commit -m "Claude Code plugin: the repo is its own marketplace (skill + MCP server)"`

### Task 9: Docs: README, docs/ai.md, CHANGELOG

**Files:**
- Modify: `README.md` (section `## Using ImmyGo with AI coding agents`, after "Getting started"), `docs/ai.md` (MCP section: tools now read the generated pack; `immygo agent init`, `immygo docs`), `CHANGELOG.md` (`## Unreleased` → `### Added`/`### Changed` lines for everything above)

- [ ] **Step 1: Write** the README section: the two `/plugin` commands; `immygo agent init`; `immygo docs`; `https://immygo.app/llms.txt` and `/llms-full.txt` (marked "from the next release"); `go install github.com/amken3d/immygo/cmd/immygo@latest` and an `.mcp.json` running the installed `immygo mcp` (spec risk: slow first `go run`).
- [ ] **Step 2: Run** `go test ./...` — Expected: PASS. Then check every command in the new README section by running it once (`immygo agent init` in a temp module, `immygo docs api | head`); the `/plugin` lines were tried in Task 8.
- [ ] **Step 3: Commit** — `git commit -am "Docs: using ImmyGo with AI coding agents"`

### Task 10: Eval

**Files:**
- Create: `evals/README.md`, `evals/run.sh`, `evals/score.go` (package `main`, `//go:build ignore`), and for each task `evals/tasks/<name>/prompt.md` and `evals/tasks/<name>/check_test.go`
- Tasks (`<name>`): `todo`, `form`, `clock`, `columns`, `grid`, `settings`

**Interfaces:**
- Consumes: `ui.CheckView` (Task 2), `immygo agent init` (Task 7), the plugin (Task 8).
- Every `prompt.md` ends with the same contract paragraph: the app is `package main` in the current directory; it exposes `func New() (build func() ui.View, theme *ui.ThemeRefValue)`; `main()` runs it with `ui.Run`; plus the task's own exposed function, if any (below).
- Task prompts and their checks (all checks also assert `len(ui.CheckView(theme.Get(), image.Pt(960, 600), 0, build)) == 0` and that `ui.Layout` returns 960×600):

| Task | Prompt asks for | Exposed seam | Extra checks |
|---|---|---|---|
| todo | add/remove/complete items, count of open items | `func addItem(title string)` | after `addItem("milk")` ×2, `CheckView` still clean |
| form | sign-up form: email, password, confirm, submit; inline validation | `func validate(email, pw, confirm string) []string` | `validate("a@b.c","x1234567","x1234567")` empty; mismatched confirm → 1 message; bad email → 1 message |
| clock | a clock label updated every second | — | source uses `ui.Post(` or `NewState` (`ui.State`); source has no package-level `var` of type `string` or `time.Time` read by the build func (regex `var \w+ (string|time\.Time)`) |
| columns | two equal-width columns side by side, each a card | — | source contains `ui.Flex(` twice with the same weight |
| grid | a 1,000-row data grid with sortable columns | — | source contains `ui.DataGrid(` |
| settings | a settings page whose theme dropdown switches between at least two themes | — | source uses `ThemeRef` (`.Set(`) |

- `run.sh` usage: `evals/run.sh --yes [--runs N] [--task NAME] [--model M] [--budget USD]` (defaults: 3 runs, all tasks, the CLI's default model, `--budget 1.00` per agent run). Without `--yes` it prints the cost note from README and exits 1. It refuses to start if `claude plugin list` shows `immygo` enabled ("disable the immygo plugin first; it would leak into the without-pack arm").
- Per task × arm (`with`, `without`) × run: `d=$(mktemp -d)`; `go mod init evalapp`; `go mod edit -require github.com/amken3d/immygo@v0.0.0 -replace github.com/amken3d/immygo=<repo>`; with-arm only: `go run <repo>/cmd/immygo agent init`; then in `$d`: `timeout 900 claude -p "$(cat prompt.md)" --permission-mode acceptEdits --allowedTools "Bash(go:*)" Read Write Edit --max-budget-usd <budget> --output-format json` (+ `--plugin-dir <repo>` for with) > `$d/.transcript.json`; then the scorer.
- `score.go` (`go run evals/score.go <dir> <task-dir>`): runs `go mod tidy`, `go build ./...`, `go vet ./...`; checks `ui` use (imports `github.com/amken3d/immygo/ui`, calls `ui.Run(`); copies the task's `check_test.go` in and runs `go test ./...`. Prints one TSV line: `task arm run build vet ui check` with `1`/`0`; a failing step marks later steps `0`.
- `run.sh` collects the lines and prints a table: per task and arm, passes out of N for each column, and totals; keeps `$d` only with `--keep`.

- [ ] **Step 1: Write the failing self-test.** `score.go` is a script, so test it on fixtures: `evals/testdata/good/` (a correct `clock` app using `ui.Post`) and `evals/testdata/bad/` (a clock writing a package-level string from a goroutine). Add `evals/score_selftest.sh` that runs the scorer on both and asserts `clock good 1 1 1 1` / `… 1 1 1 0`.
- [ ] **Step 2: Run** `bash evals/score_selftest.sh` — Expected: FAIL (no scorer).
- [ ] **Step 3: Implement** `score.go`, the six `prompt.md`/`check_test.go` pairs and `run.sh`; `evals/README.md` explains what each column means, the arms, the cost (≈ 6 tasks × 2 arms × 3 runs = 36 agent runs, each capped by `--budget`), and that one run in three is noise.
- [ ] **Step 4: Run** `bash evals/score_selftest.sh && bash -n evals/run.sh && evals/run.sh; echo $?` — Expected: self-test PASS; `run.sh` without `--yes` prints the cost note and exits 1.
- [ ] **Step 5: Smoke run, with the user's OK** (costs money): `evals/run.sh --yes --runs 1 --task clock`; the table prints two rows (with, without). Record the table in the commit message. Do not run the full eval without asking.
- [ ] **Step 6: Commit** — `git add evals && git commit -m "Agent eval: six tasks, with and without the pack, scored on build/vet/ui/checks"`

### Task 11: immygo.app serves llms.txt and llms-full.txt (Immygo-Website repo) — after the release

Gated: needs an ImmyGo release that contains `skills/` and the site pinned to it (tagging and pinning are the user's call). Until then this task is not started.

**Files (Immygo-Website):**
- Create: `scripts/llms.mjs` (`export async function llms(moduleDir, version, docs): Promise<{ index: string, full: string }>`), `scripts/llms.test.ts`
- Modify: `scripts/assets.mjs` (write `public/llms.txt`, `public/llms-full.txt`; gitignore both), `tests/e2e/pages.spec.ts` (both URLs 200, `text/plain`)

- [ ] **Step 1: Write failing tests**: `llms.test.ts` — `index` starts with `# ImmyGo`, has a `> ` summary line, links every docs page and `/llms-full.txt`, names the version; `full` contains SKILL.md's first heading, `# ImmyGo ui API index`, every docs page title, and the version. e2e: `/llms.txt` and `/llms-full.txt` return 200 with `content-type` starting `text/plain`.
- [ ] **Step 2: Run** `npx vitest run scripts/llms.test.ts` — Expected: FAIL.
- [ ] **Step 3: Implement** in llms.txt format (H1, blockquote summary, `## Docs` link list, `## Optional` with llms-full).
- [ ] **Step 4: Run** `make site && make test` — Expected: PASS; `dist/llms-full.txt.br` exists (precompress covers `.txt`).
- [ ] **Step 5: Commit** (website repo) — `git commit -m "llms.txt and llms-full.txt from the pinned ImmyGo"`
