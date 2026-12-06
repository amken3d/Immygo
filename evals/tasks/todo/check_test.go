//go:build ignore

package main

import (
	"image"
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

// Adding items keeps the view free of warnings.
func TestEvalAddItems(t *testing.T) {
	build, themeRef := New()
	addItem("milk")
	addItem("milk")
	if w := ui.CheckView(themeRef.Get(), image.Pt(evalW, evalH), 0, build); len(w) > 0 {
		t.Fatal(w)
	}
}
