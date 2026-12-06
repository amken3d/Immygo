# A clock

Build a desktop clock: a large label showing the current time (hours, minutes, seconds), updated every second, with the date underneath.

## Contract

Write the app with ImmyGo (github.com/amken3d/immygo) as `package main` in
the current directory; the module is already set up. It must expose
`func New() (build func() ui.View, themeRef *ui.ThemeRefValue)`, and `main()`
must run it with `ui.Run`. Make sure `go build ./...`, `go vet ./...`
and `go test ./...` pass before you finish.
