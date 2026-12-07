# ImmyGo skill for Claude Code

[ImmyGo](https://immygo.app) is a lightweight alternative to Electron and
Tauri: GPU-rendered desktop apps in one small native binary with no browser
inside, and the same app on the web as WebAssembly. It is written in Go, with
a declarative UI API built on [Gio](https://gioui.org).

This plugin is the ImmyGo skill. It teaches Claude the `ui` package's API,
the patterns ImmyGo apps use, the mistakes that compile but break an app,
and how to check a view inside `go test` with no display or GPU. It is
Markdown only: it runs nothing, reads nothing and makes no network calls.

The skill's files are a copy of
[`skills/immygo`](https://github.com/amken3d/immygo/tree/master/skills/immygo)
in the ImmyGo repository, made for each ImmyGo release.

ImmyGo also has an MCP server, with an index of the `ui` API and a docs
search. [docs/ai.md](https://github.com/amken3d/immygo/blob/master/docs/ai.md)
describes it and the plugin in the ImmyGo repository that includes it.

MIT licence; see [LICENSE](LICENSE).
