package ui

import (
	"image"
	"testing"

	"gioui.org/layout"
)

func TestPolylineSize(t *testing.T) {
	const defW, defH = 300, 120
	tests := []struct {
		name string
		c    layout.Constraints
		want image.Point
	}{
		{"tall column: default height, not the column's", layout.Constraints{Max: image.Pt(800, 2000)}, image.Pt(800, defH)},
		{"short column: default height too", layout.Constraints{Max: image.Pt(800, 400)}, image.Pt(800, defH)},
		{"less room than the default", layout.Constraints{Max: image.Pt(800, 80)}, image.Pt(800, 80)},
		{".Height(150)", layout.Exact(image.Pt(800, 150)), image.Pt(800, 150)},
		{"flex share of a column", layout.Constraints{Min: image.Pt(0, 260), Max: image.Pt(800, 260)}, image.Pt(800, 260)},
		{"horizontal scroll (unbounded width)", layout.Constraints{Max: image.Pt(1<<24, 400)}, image.Pt(defW, defH)},
	}
	for _, tt := range tests {
		if got := polylineSize(tt.c, defW, defH); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
