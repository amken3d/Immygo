# A settings page

Build a settings page with a theme dropdown that switches the whole app between at least two themes (one light, one dark) while it runs, a notifications toggle and a font-size slider.

## Contract

Write the app with ImmyGo (github.com/amken3d/immygo) as `package main` in
the current directory; the module is already set up. It must expose
`func New() (build func() ui.View, themeRef *ui.ThemeRefValue)`, and `main()`
must run it with `ui.Run`. Make sure `go build ./...`, `go vet ./...`
and `go test ./...` pass before you finish.
