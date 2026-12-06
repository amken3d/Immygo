//go:build ignore

package main

import (
	"image"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/ui"
)

// The eval's checks, copied into the agent's app by evals/score.go. The
// build tag keeps them out of ImmyGo's own builds; score.go removes it.

const evalW, evalH = 960, 600

// No IMMYGO_DEBUG warnings: no stateful widget made in build, no State
// changed while building.
func TestEvalNoWarnings(t *testing.T) {
	build, themeRef := New()
	if w := ui.CheckView(themeRef.Get(), image.Pt(evalW, evalH), 0, build); len(w) > 0 {
		t.Fatal(w)
	}
}

// The view lays out offscreen and fills the window.
func TestEvalFillsWindow(t *testing.T) {
	build, themeRef := New()
	var ops op.Ops
	gtx := layout.Context{Ops: &ops, Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(evalW, evalH)), Now: time.Now()}
	if d := ui.Layout(gtx, themeRef.Get(), build()); d.Size != image.Pt(evalW, evalH) {
		t.Fatalf("size = %v, want %dx%d", d.Size, evalW, evalH)
	}
}

// The time reaches the view through ui.Post or a ui.State, not through a
// package-level variable that a goroutine writes and build reads.
func TestEvalClockRedraws(t *testing.T) {
	src := evalSource(t)
	if !strings.Contains(src, "ui.Post(") && !strings.Contains(src, "NewState") {
		t.Error("the clock neither calls ui.Post nor keeps the time in a ui.State")
	}
	// A package-level variable is fine when it is changed in ui.Post (rule
	// 4); without ui.Post, a goroutine writing it never asks for a frame.
	if m := regexp.MustCompile(`(?m)^var \w+ (string|time\.Time)\b`).FindString(src); m != "" && !strings.Contains(src, "ui.Post(") {
		t.Errorf("package-level %q without ui.Post: a goroutine writing it never asks for a frame", m)
	}
}

// evalSource returns the app's Go source, test files excluded.
func evalSource(t *testing.T) string {
	t.Helper()
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		b.Write(data)
	}
	return b.String()
}
