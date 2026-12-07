# Working on ImmyGo

ImmyGo is a declarative Go UI framework built on [Gio](https://gioui.org). This
file is for agents and people changing ImmyGo itself. To *use* ImmyGo in an
app, read the skill in `skills/immygo/` (or run `immygo docs`).

## Layout

- `ui/`: the declarative API most apps use (`ui.Run`, views, `ui.State`).
- `widget/`, `layout/`, `theme/`, `style/`: the lower-level building blocks.
- `ai/`: AI providers and prompts. `cmd/immygo/`: the CLI (`new`, `dev`, `mcp`).
- `skills/`: the agent knowledge pack, embedded in the CLI.
- `examples/`: runnable apps; each has a layout test.

## Build and test

Linux needs Gio's headers:

```bash
sudo apt-get install -y libwayland-dev libx11-dev libx11-xcb-dev \
  libxkbcommon-x11-dev libgles2-mesa-dev libegl1-mesa-dev libffi-dev \
  libxcursor-dev libvulkan-dev
```

```bash
go build ./...
go vet ./...
go test -short ./...   # the quick loop
go test -race ./...    # everything, with the race detector, as CI runs it
                       # (Go 1.26 and the latest Go)
GOOS=js GOARCH=wasm go build ./examples/...
```

`cmd/immygo` must keep building with `CGO_ENABLED=0`: it must not import
`ui`, `widget` or `gioui.org/app`.

## The skill

- After changing the `ui` package's exported API, run `go generate ./skills`;
  a test fails while `skills/immygo/reference/api.md` is stale.
- `plugins/immygo` is the skill alone, as submitted to Claude's plugin
  directory: `go generate ./skills` copies `skills/immygo` into it, and a
  test fails while the copy differs. Keep that folder to Markdown, JSON
  and images, with no MCP server, hook or command in its `plugin.json`.
- Every Go block in `skills/immygo/**/*.md` is type-checked by a test. Mark a
  block that cannot compile on its own as `go no-compile` (at most three).

## Releasing

1. Move the CHANGELOG's `## Unreleased` entries under `## vX.Y.Z (date)`.
2. Set `Version` in `immygo.go` to `X.Y.Z`.
3. Set the same version in `.claude-plugin/plugin.json` (`version` and the
   MCP server's `cmd/immygo@vX.Y.Z`), in `.claude-plugin/marketplace.json`,
   in `plugins/immygo/.claude-plugin/plugin.json`,
   in the `.mcp.json` example in `docs/ai.md` and in `server.json`
   (`version` and the image tag). Tests fail until the CHANGELOG,
   `immygo.Version`, the manifests, `docs/ai.md` and `server.json` agree.
4. Once that is merged, tag master: `git tag -a vX.Y.Z -m "ImmyGo vX.Y.Z"`,
   then push the tag. The tag's `mcp-image` workflow pushes the MCP
   server's image to `ghcr.io/amken3d/immygo` and publishes `server.json`
   to the MCP Registry; check that it passed.
5. Create the GitHub Release from the tag, with the CHANGELOG's section as
   its notes:
   `gh release create vX.Y.Z --verify-tag --title vX.Y.Z --notes-file notes.md --latest`.
   Go and the plugin need only the tag, but without a Release the
   repository page keeps showing the previous version as Latest.

## Conventions

- Commits: plain messages, no `Co-Authored-By` lines.
- Behaviour changes get a "Behaviour changes" CHANGELOG entry with a
  migration note, and the skill's pitfalls are updated to match.
