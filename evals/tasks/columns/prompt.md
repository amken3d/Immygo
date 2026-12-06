# Two columns

Build a window with two columns side by side, each a card filling half of the width: the left one lists three recent files, the right one shows details of the first file.

## Contract

Write the app with ImmyGo (github.com/amken3d/immygo) as `package main` in
the current directory; the module is already set up. It must expose
`func New() (build func() ui.View, themeRef *ui.ThemeRefValue)`, and `main()`
must run it with `ui.Run`. Make sure `go build ./...`, `go vet ./...`
and `go test ./...` pass before you finish.
