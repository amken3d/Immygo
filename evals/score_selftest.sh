#!/usr/bin/env bash
# Checks evals/score.go on three fixed clock apps: two correct (a State;
# a package-level string changed in ui.Post), and one that writes a
# package-level string from a goroutine.
set -euo pipefail
repo=$(cd "$(dirname "$0")/.." && pwd)
fail=0
for fixture in good posted bad; do
	d=$(mktemp -d)
	trap 'rm -rf "$d"' EXIT
	cp "$repo/evals/testdata/$fixture/main.go" "$d/"
	(cd "$d" && go mod init evalapp >/dev/null 2>&1 &&
		go mod edit -require github.com/amken3d/immygo@v0.0.0 -replace "github.com/amken3d/immygo=$repo")
	got=$(go run "$repo/evals/score.go" "$d" "$repo/evals/tasks/clock" "$fixture" 1)
	case $fixture in
	good) want=$'clock\tgood\t1\t1\t1\t1\t1' ;;
	posted) want=$'clock\tposted\t1\t1\t1\t1\t1' ;;
	bad) want=$'clock\tbad\t1\t1\t1\t1\t0' ;;
	esac
	if [[ $got == "$want" ]]; then
		echo "ok   $fixture: $got"
	else
		echo "FAIL $fixture: got '$got', want '$want'"
		fail=1
	fi
	rm -rf "$d"
done

# Every task's check compiles against a minimal app with the task's seams.
d=$(mktemp -d)
trap 'rm -rf "$d"' EXIT
cat > "$d/main.go" <<'GO'
package main

import (
	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

func New() (func() ui.View, *ui.ThemeRefValue) {
	return func() ui.View { return ui.Text("stub") }, ui.NewThemeRef(theme.FluentLight())
}

func addItem(title string)                         {}
func validate(email, pw, confirm string) []string { return nil }

func main() { build, ref := New(); ui.Run("stub", build, ui.WithThemeRef(ref)) }
GO
(cd "$d" && go mod init evalapp >/dev/null 2>&1 &&
	go mod edit -require github.com/amken3d/immygo@v0.0.0 -replace "github.com/amken3d/immygo=$repo" &&
	GOFLAGS=-mod=mod go mod tidy >/dev/null 2>&1)
for task in "$repo"/evals/tasks/*/; do
	name=$(basename "$task")
	sed '/^\/\/go:build ignore$/d' "$task/check_test.go" > "$d/eval_check_test.go"
	if (cd "$d" && GOFLAGS=-mod=mod go vet ./... >"$d/.vet.log" 2>&1); then
		echo "ok   $name: check compiles"
	else
		echo "FAIL $name: check does not compile"
		cat "$d/.vet.log"
		fail=1
	fi
done
exit $fail
