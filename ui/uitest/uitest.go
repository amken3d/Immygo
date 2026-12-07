// Package uitest drives ImmyGo views from go test, with no display and no
// GPU: build a view, act on it the way a person would, move time forward,
// and check what it shows and what the app did.
//
//	func TestSave(t *testing.T) {
//		saved := ""
//		name := ui.Input().Placeholder("Name")
//		save := ui.Button("Save").OnClick(func() { saved = name.Value() })
//		app := uitest.New(t, func() ui.View { return ui.VStack(name, save) })
//		app.Type("Name", "Ada")
//		app.Click("Save")
//		if saved != "Ada" {
//			t.Fatalf("saved %q", saved)
//		}
//	}
//
// Widgets are found by the text a person sees: a button's or checkbox's
// text, an Input's placeholder, or a Label given to a Toggle, Slider,
// Input or tappable view. Labels match exactly.
//
// Each action runs frames until the app is idle. Time moves only when the
// test calls Advance, so animations (a dialog's fade-in, a snackbar's
// timeout) finish when the test says, however fast the machine is.
//
// IMMYGO_DEBUG checks run during the test; a warning, such as a stateful
// widget created inside the build function, fails the test unless the
// AllowWarnings option is given.
//
// ui keeps its frame state in package variables, so one App runs at a
// time: tests that use uitest (or ui.CheckView) wait for each other, even
// when marked parallel. A test may create one App, and a subtest cannot
// create one while its parent has one. Call t.Parallel before New, and do
// not call ui.CheckView in a test that has an App: either waits for a lock
// that is never released (after 10 s a message on stderr names its
// holder).
package uitest

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"image"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/ui/internal/frame"
)

// settleLimit is how many frames an action may take to become idle.
const settleLimit = 100

// frameStep is the frame interval Advance uses while something animates.
const frameStep = 16 * time.Millisecond

// An Option configures New.
type Option func(*config)

type config struct {
	size          image.Point
	theme         *theme.Theme
	start         time.Time
	allowWarnings bool
}

// Size sets the window size, in dp (one pixel per dp). The default is
// 800×600.
func Size(w, h int) Option { return func(c *config) { c.size = image.Pt(w, h) } }

// Theme sets the theme. The default is theme.FluentLight().
func Theme(th *theme.Theme) Option { return func(c *config) { c.theme = th } }

// Start sets the frame clock's start. The default is the time New is
// called; a fixed start makes dates (a date picker's "today") repeatable.
func Start(t0 time.Time) Option { return func(c *config) { c.start = t0 } }

// AllowWarnings stops IMMYGO_DEBUG warnings from failing the test.
func AllowWarnings() Option { return func(c *config) { c.allowWarnings = true } }

// App is a view under test. Make one with New.
type App struct {
	tb     testing.TB
	build  func() ui.View
	cfg    config
	now    time.Time
	router input.Router
	ops    op.Ops
	clicks int // clicks so far; spaces their pointer times apart
}

// New lays out the view that build returns, the way ui.Run would, and
// returns it ready for actions. Create stateful widgets outside build, as
// in an app. The App ends with the test.
func New(tb testing.TB, build func() ui.View, opts ...Option) *App {
	tb.Helper()
	cfg := config{size: image.Pt(800, 600), theme: theme.FluentLight()}
	for _, o := range opts {
		o(&cfg)
	}
	if cfg.start.IsZero() {
		cfg.start = time.Now()
	}
	switch err := frame.Acquire(tb); err {
	case nil:
	case frame.ErrHeldByParent:
		parent := "its parent"
		if h, ok := frame.Holder().(interface{ Name() string }); ok {
			parent = h.Name()
		}
		tb.Fatalf("uitest: test %s already has an App; its subtest %s cannot create another", parent, tb.Name())
	default:
		tb.Fatalf("uitest: one App per test")
	}
	frame.Reset()
	var warnings bytes.Buffer
	stop := frame.Checks(&warnings)
	tb.Cleanup(func() {
		stop()
		if !cfg.allowWarnings {
			for _, w := range splitWarnings(warnings.String()) {
				tb.Errorf("uitest: %s", w)
			}
		}
		frame.Reset()
		frame.Release(tb)
	})
	a := &App{tb: tb, build: build, cfg: cfg, now: cfg.start}
	a.frame()
	a.settle()
	return a
}

// Now returns the frame clock's time.
func (a *App) Now() time.Time { return a.now }

// Frame runs exactly one frame at the current time, without settling.
func (a *App) Frame() { a.frame() }

// Advance moves the frame clock forward by d, running frames as an app
// would while something animates, then runs frames until the app is idle.
func (a *App) Advance(d time.Duration) {
	a.tb.Helper()
	if d < 0 {
		a.tb.Fatalf("uitest: Advance needs a duration >= 0")
	}
	// Show changes made since the last frame (a dialog's Show, a State
	// set by the test) at the current time first, as a window would: the
	// animations they start then begin now, not at the target.
	a.settle()
	target := a.now.Add(d)
	for a.now.Before(target) {
		wake, ok := a.router.WakeupTime()
		if !ok || wake.After(target) {
			break
		}
		next := a.now.Add(frameStep)
		if wake.After(next) {
			next = wake
		}
		if next.After(target) {
			next = target
		}
		a.now = next
		a.frame()
	}
	a.now = target
	a.frame()
	a.settle()
}

// frame runs one frame and reports whether the app asked for another.
func (a *App) frame() bool {
	a.ops.Reset()
	gtx := layout.Context{
		Ops:         &a.ops,
		Now:         a.now,
		Source:      a.router.Source(),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(a.cfg.size),
	}
	again := frame.Step(gtx, a.cfg.theme, a.build)
	a.router.Frame(&a.ops)
	return again
}

// settle runs frames at the current time until the app is idle.
func (a *App) settle() {
	a.tb.Helper()
	for i := 0; i < settleLimit; i++ {
		if !a.frame() {
			return
		}
	}
	a.tb.Fatalf("uitest: the UI did not settle: something changes State on every frame")
}

// splitWarnings cuts IMMYGO_DEBUG output into one string per warning.
func splitWarnings(out string) []string {
	var ws []string
	for _, part := range strings.Split(out, "[IMMYGO_DEBUG]") {
		if part = strings.TrimSpace(part); part != "" {
			ws = append(ws, "[IMMYGO_DEBUG] "+part)
		}
	}
	return ws
}
