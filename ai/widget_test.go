package ai

import (
	"image"
	"strings"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

// bubbleWidth lays a bubble out in an 800-dp-wide space and returns its width.
func bubbleWidth(role Role, text string, max unit.Dp) int {
	gtx := layout.Context{
		Ops:         new(op.Ops),
		Now:         time.Now(),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: image.Pt(800, 600)},
	}
	b := &ChatBubble{Message: Message{Role: role, Content: text}, MaxWidth: max}
	return b.Layout(gtx, theme.FluentLight()).Size.X
}

// A long message wraps at three quarters of the space, or at MaxWidth.
func TestChatBubbleWraps(t *testing.T) {
	long := strings.Repeat("a message long enough to wrap ", 10)
	for _, c := range []struct {
		role   Role
		max    unit.Dp
		lo, hi int
	}{
		{RoleUser, 0, 500, 600},
		{RoleAssistant, 0, 500, 600},
		{RoleUser, 200, 150, 200},
	} {
		if w := bubbleWidth(c.role, long, c.max); w < c.lo || w > c.hi {
			t.Errorf("%s, MaxWidth %v: %d wide, want %d..%d", c.role, c.max, w, c.lo, c.hi)
		}
	}
	if w := bubbleWidth(RoleUser, "hi", 0); w > 80 {
		t.Errorf("a short message is %d wide; a bubble fits its text", w)
	}
}
