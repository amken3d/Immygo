# Agent eval

Does the knowledge pack (the ImmyGo skill, `AGENTS.md` and the MCP server)
help a coding agent write correct ImmyGo apps? This eval gives Claude Code
six small app tasks, once with the pack and once without, and scores what
it writes.

It is run by hand before releases. It costs money: read "Cost" first.

```bash
evals/run.sh --yes                       # all tasks, 3 runs each
evals/run.sh --yes --runs 1 --task clock # a smoke run: 2 agent runs
bash evals/score_selftest.sh             # free: checks the scorer itself
```

Options: `--runs N` (default 3), `--task NAME`, `--model M` (default: the
CLI's), `--budget USD` (cap per agent run, default 1.00), `--keep` (keep each
app's directory, with the agent's transcript and the scorer's log).

## The arms

- **with**: the app directory gets `immygo agent init` (AGENTS.md, CLAUDE.md,
  .mcp.json) and the session loads this repository as a plugin
  (`--plugin-dir`): the skill and the MCP server.
- **without**: nothing but the prompt.

Both arms build against a copy of this checkout with the pack's files
emptied, so the without arm cannot find the skill by reading ImmyGo's
source. Both run with `--setting-sources project,local`, so your own
plugins, hooks and settings stay out; `run.sh` also refuses to start while
the immygo plugin is enabled. The MCP server is the release that
`plugin.json` pins, so between releases it is older than the skill.

## The tasks

Each `tasks/<name>/prompt.md` ends with the same contract: `package main`,
`func New() (build func() ui.View, themeRef *ui.ThemeRefValue)`, `main` calling
`ui.Run`, and the task's own function when it has one.

| Task | Asks for | Checks beyond the common ones |
|---|---|---|
| todo | add, complete and remove items | `addItem` twice keeps the view free of warnings |
| form | sign-up form with inline validation | `validate` returns 0, 1 and 1 messages for three inputs |
| clock | a label updated every second | uses `ui.Post` or a `ui.State`; no package-level string or time written by a goroutine |
| columns | two equal-width cards side by side | two `ui.Flex` children with the same weight |
| grid | 1,000 sortable rows | uses `ui.DataGrid` |
| settings | theme dropdown, toggle, slider | switches the theme through `NewThemeRef` and `Set` |

The common checks: `ui.CheckView` reports no `IMMYGO_DEBUG` warning, and
`ui.Layout` fills a 960×600 window.

## The columns

For each task and arm, how many runs out of N passed each step. A step that
fails fails every step after it.

- **build**: `go mod tidy` and `go build ./...` succeed.
- **vet**: `go vet ./...` is clean (the agent's own tests must compile).
- **ui**: the app imports the declarative `ui` package and calls `ui.Run`.
- **check**: the task's `check_test.go`, copied in, passes together with the
  agent's own tests.

Read the table as a direction, not a measurement: with three runs, one run
is noise. Look for a gap between the arms that repeats across tasks.

## Cost

6 tasks × 2 arms × 3 runs = 36 agent runs, each stopped at `--budget`
(default $1.00), so at most $36; a run that finishes early costs less. Each
run also has 15 minutes. `run.sh` without `--yes` prints the worst case and
exits.
