# A to-do list

Build a to-do list app. The user types a title and adds an item; each item can be marked done and removed. Show how many items are still open.

## Contract

Write the app with ImmyGo (github.com/amken3d/immygo) as `package main` in
the current directory; the module is already set up. It must expose
`func New() (build func() ui.View, themeRef *ui.ThemeRefValue)`, and `main()`
must run it with `ui.Run`. Also expose `func addItem(title string)`, which adds an item as if the user had typed it, for use after `New()` has been called. Make sure `go build ./...`, `go vet ./...`
and `go test ./...` pass before you finish.
