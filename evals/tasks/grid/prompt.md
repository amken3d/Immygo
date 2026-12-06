# A data grid

Build an app that shows 1,000 generated orders (id, customer, amount, status) in a table whose columns the user can sort by clicking their headers, with a count of the rows above it.

## Contract

Write the app with ImmyGo (github.com/amken3d/immygo) as `package main` in
the current directory; the module is already set up. It must expose
`func New() (build func() ui.View, themeRef *ui.ThemeRefValue)`, and `main()`
must run it with `ui.Run`. Make sure `go build ./...`, `go vet ./...`
and `go test ./...` pass before you finish.
