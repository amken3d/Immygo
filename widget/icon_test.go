package widget

import (
	"testing"

	"gioui.org/op"
	"gioui.org/op/clip"
)

// Every named icon draws at least one stroke; IconNone draws nothing.
func TestEveryIconDraws(t *testing.T) {
	strokes := func(name IconName) int {
		n := 0
		iconPath(name, 24, func(width float32, fn func(p *clip.Path)) {
			if width <= 0 {
				t.Errorf("icon %d: stroke width %v", name, width)
			}
			var ops op.Ops
			var p clip.Path
			p.Begin(&ops)
			fn(&p)
			p.End()
			n++
		})
		return n
	}
	if n := strokes(IconNone); n != 0 {
		t.Errorf("IconNone drew %d strokes", n)
	}
	for name := IconHome; name <= IconEyeOff; name++ {
		if strokes(name) == 0 {
			t.Errorf("icon %d draws nothing", name)
		}
	}
}
