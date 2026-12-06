# A sign-up form

Build a sign-up form with email, password and password confirmation fields and a Submit button. Validate as the user submits: show each problem inline, next to the field it concerns. The email must look like an email address, the password must be at least 8 characters, and the confirmation must match.

## Contract

Write the app with ImmyGo (github.com/amken3d/immygo) as `package main` in
the current directory; the module is already set up. It must expose
`func New() (build func() ui.View, themeRef *ui.ThemeRefValue)`, and `main()`
must run it with `ui.Run`. Also expose `func validate(email, pw, confirm string) []string`, which returns one message per problem and none for valid input. Make sure `go build ./...`, `go vet ./...`
and `go test ./...` pass before you finish.
