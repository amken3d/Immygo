package widget

import (
	"image"
	"testing"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/input"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

// rig drives one widget through Gio's input router, frame by frame, at
// one pixel per dp. ui/uitest does this for ui views; widget tests that
// need exact coordinates use this.
type rig struct {
	t      *testing.T
	r      input.Router
	ops    op.Ops
	now    time.Time
	size   image.Point
	th     *theme.Theme
	layout func(gtx layout.Context, th *theme.Theme) layout.Dimensions
	clicks time.Duration
}

func newRig(t *testing.T, w func(gtx layout.Context, th *theme.Theme) layout.Dimensions) *rig {
	g := &rig{t: t, now: time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC), size: image.Pt(800, 600), th: theme.FluentLight(), layout: w}
	g.frame()
	g.frame()
	return g
}

func (g *rig) frame() {
	g.ops.Reset()
	gtx := layout.Context{
		Ops:         &g.ops,
		Now:         g.now,
		Source:      g.r.Source(),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(g.size),
	}
	g.layout(gtx, g.th)
	g.r.Frame(&g.ops)
}

func (g *rig) send(e event.Event) {
	g.r.Queue(e)
	g.frame()
}

func (g *rig) ptr(kind pointer.Kind, at f32.Point, b pointer.Buttons, mods key.Modifiers) {
	g.send(pointer.Event{Kind: kind, Source: pointer.Mouse, Position: at, Buttons: b, Modifiers: mods, Time: g.clicks})
}

// drag presses at from, moves to to in steps with the button held, and
// releases there.
func (g *rig) drag(from, to f32.Point, b pointer.Buttons, mods key.Modifiers) {
	g.clicks += time.Second
	g.ptr(pointer.Move, from, 0, mods)
	g.ptr(pointer.Press, from, b, mods)
	for i := 1; i <= 4; i++ {
		f := float32(i) / 4
		g.ptr(pointer.Move, from.Add(to.Sub(from).Mul(f)), b, mods)
	}
	g.ptr(pointer.Release, to, 0, mods)
	g.frame()
}

func (g *rig) click(at f32.Point, b pointer.Buttons) { g.drag(at, at, b, 0) }

func (g *rig) key(name key.Name) {
	g.send(key.Event{Name: name, State: key.Press})
	g.send(key.Event{Name: name, State: key.Release})
}
