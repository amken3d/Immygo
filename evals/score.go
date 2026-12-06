//go:build ignore

// Score checks one agent-written app for one eval task and prints a TSV
// line:
//
//	task  arm  run  build  vet  ui  check
//
// with 1 for pass and 0 for fail. A failing step fails every step after it.
//
//	go run evals/score.go <app dir> <task dir> <arm> <run>
//
// The app dir must be a Go module that already requires ImmyGo (run.sh
// sets that up). The task dir holds the task's check_test.go, which is
// copied into the app and run with go test.
package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func main() {
	if len(os.Args) != 5 {
		fmt.Fprintln(os.Stderr, "usage: go run evals/score.go <app dir> <task dir> <arm> <run>")
		os.Exit(2)
	}
	app, taskDir, arm, run := os.Args[1], os.Args[2], os.Args[3], os.Args[4]
	task := filepath.Base(taskDir)
	logf, err := os.Create(filepath.Join(app, ".score.log"))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer logf.Close()

	goCmd := func(args ...string) bool {
		cmd := exec.Command("go", args...)
		cmd.Dir = app
		cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=-mod=mod")
		var out bytes.Buffer
		cmd.Stdout, cmd.Stderr = &out, &out
		done := make(chan error, 1)
		if err := cmd.Start(); err != nil {
			fmt.Fprintf(logf, "$ go %s\n%v\n", strings.Join(args, " "), err)
			return false
		}
		go func() { done <- cmd.Wait() }()
		select {
		case err = <-done:
		case <-time.After(10 * time.Minute):
			cmd.Process.Kill()
			err = fmt.Errorf("timed out")
		}
		fmt.Fprintf(logf, "$ go %s\n%s", strings.Join(args, " "), out.Bytes())
		if err != nil {
			fmt.Fprintf(logf, "-> %v\n", err)
		}
		return err == nil
	}

	results := make([]bool, 4) // build, vet, ui, check
	steps := []func() bool{
		func() bool { return goCmd("mod", "tidy") && goCmd("build", "./...") },
		func() bool { return goCmd("vet", "./...") },
		func() bool { return usesUI(app, logf) },
		func() bool { return copyCheck(app, taskDir, logf) && goCmd("test", "-count=1", "./...") },
	}
	for i, step := range steps {
		if !step() {
			break
		}
		results[i] = true
	}
	cols := []string{task, arm, run}
	for _, ok := range results {
		if ok {
			cols = append(cols, "1")
		} else {
			cols = append(cols, "0")
		}
	}
	fmt.Println(strings.Join(cols, "\t"))
}

// usesUI reports whether the app is written with the declarative ui
// package: it imports it and calls ui.Run.
func usesUI(app string, logf *os.File) bool {
	src := appSource(app)
	ok := strings.Contains(src, `"github.com/amken3d/immygo/ui"`) && strings.Contains(src, "ui.Run(")
	if !ok {
		fmt.Fprintln(logf, "ui: the app does not import github.com/amken3d/immygo/ui and call ui.Run(")
	}
	return ok
}

// appSource returns the app's non-test Go files, concatenated.
func appSource(app string) string {
	files, _ := filepath.Glob(filepath.Join(app, "*.go"))
	var b strings.Builder
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, _ := os.ReadFile(f)
		b.Write(data)
		b.WriteByte('\n')
	}
	return b.String()
}

var buildIgnore = regexp.MustCompile(`(?m)^//go:build ignore\n\n?`)

// copyCheck puts the task's check into the app as eval_check_test.go,
// without the build tag that keeps it out of ImmyGo's own builds.
func copyCheck(app, taskDir string, logf *os.File) bool {
	data, err := os.ReadFile(filepath.Join(taskDir, "check_test.go"))
	if err == nil {
		err = os.WriteFile(filepath.Join(app, "eval_check_test.go"), buildIgnore.ReplaceAll(data, nil), 0o644)
	}
	if err != nil {
		fmt.Fprintln(logf, "check:", err)
		return false
	}
	return true
}
