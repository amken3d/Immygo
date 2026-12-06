---
name: immygo
description: Write, change or debug a Go GUI app with ImmyGo (github.com/amken3d/immygo), the declarative UI framework on Gio. Use when code imports github.com/amken3d/immygo, or when asked for a Go desktop or WebAssembly GUI.
---

# ImmyGo

## Rules

<!-- rules:start -->
1. Write UI with the declarative `ui` package.
2. Create stateful widgets once, outside the build function.
3. Never change a `State` inside the build function.
4. Change data from goroutines and timers with `ui.Post` or a `ui.State`.
5. A view that animates by itself calls `ui.Invalidate()` while it runs.
6. A child of `ui.Flex` gets exactly its share.
7. Text fields are 200dp wide unless given a width.
8. Draw live lines with `ui.Polyline`.
9. Take colours and type from the theme.
10. Expose `New()` so the view can be checked in a test.
<!-- rules:end -->
