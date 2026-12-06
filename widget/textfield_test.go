package widget

import (
	"image"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

func TestTextFieldWidth(t *testing.T) {
	const def = 200
	cons := func(minX, maxX int) layout.Constraints {
		return layout.Constraints{Min: image.Pt(minX, 0), Max: image.Pt(maxX, 1000)}
	}
	tests := []struct {
		name       string
		c          layout.Constraints
		singleLine bool
		want       int
	}{
		{"no minimum: default width", cons(0, 800), true, def},
		{"narrow container caps the default", cons(0, 120), true, 120},
		{"MinWidth below the default does not shrink it", cons(100, 800), true, def},
		{"MinWidth above the default widens it", cons(300, 800), true, 300},
		{"exact width (Width, flex share)", cons(150, 150), true, 150},
		{"exact width wider than default", cons(500, 500), true, 500},
		{"unbounded (horizontal scroll)", cons(0, 1<<24), true, def},
		{"multi-line takes the width on offer", cons(0, 800), false, 800},
		{"multi-line in a horizontal scroll", cons(0, 1<<24), false, def},
	}
	for _, tt := range tests {
		if got := textFieldWidth(tt.c, def, tt.singleLine); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

// A field's width does not depend on its placeholder or its text.
func TestTextFieldLayoutWidthIsStable(t *testing.T) {
	th := theme.FluentLight()
	var ops op.Ops
	lay := func(tf *TextField, minX int) int {
		ops.Reset()
		gtx := layout.Context{
			Ops:         &ops,
			Now:         time.Now(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Constraints{Min: image.Pt(minX, 0), Max: image.Pt(800, 600)},
		}
		return tf.Layout(gtx, th).Size.X
	}
	want := int(DefaultTextFieldWidth)

	long := NewTextField().WithPlaceholder("Enter your full email address here please, it is long")
	if got := lay(long, 0); got != want {
		t.Errorf("long placeholder: width %d, want %d", got, want)
	}
	typed := NewTextField()
	typed.SetText("a fairly long line of text that is wider than the field itself")
	if got := lay(typed, 0); got != want {
		t.Errorf("long text: width %d, want %d", got, want)
	}
	if got := lay(NewTextField(), 100); got != want {
		t.Errorf("MinWidth(100): width %d, want %d", got, want)
	}
}
