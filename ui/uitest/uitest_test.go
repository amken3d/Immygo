package uitest

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/amken3d/immygo/ui"
)

func inWindow(b image.Rectangle) bool {
	return b.In(image.Rect(0, 0, 800, 600)) && !b.Empty()
}

func TestFindByText(t *testing.T) {
	save := ui.Button("Save")
	app := New(t, func() ui.View { return save })
	n := app.Find("Save")
	if n.Role != RoleButton || n.Label != "Save" || !inWindow(n.Bounds) {
		t.Errorf("Find(Save) = %+v, want a Button inside the window", n)
	}
}

func TestFindReportsState(t *testing.T) {
	cb, off := ui.Checkbox("Agree", true), ui.Button("X").Disabled()
	app := New(t, func() ui.View { return ui.VStack(cb, off) })
	if n := app.Find("Agree"); n.Role != RoleCheckBox || !n.Selected {
		t.Errorf("Find(Agree) = %+v, want a selected CheckBox", n)
	}
	if n := app.Find("X"); !n.Disabled {
		t.Errorf("Find(X) = %+v, want disabled", n)
	}
}

func TestFindPlainText(t *testing.T) {
	app := New(t, func() ui.View { return ui.Text("Hello") })
	if n := app.Find("Hello"); n.Role != RoleOther {
		t.Errorf("Find(Hello).Role = %v, want Other", n.Role)
	}
}

// Text in no control: its node starts where the text starts.
func TestTextNodeStartsAtTheText(t *testing.T) {
	app := New(t, func() ui.View { return ui.VStack(ui.Text("A"), ui.Text("Hello")) })
	a, h := app.Find("A").Bounds, app.Find("Hello").Bounds
	if h.Min.X != 0 || h.Min.Y <= a.Min.Y || h.Min.Y > 60 {
		t.Errorf("Hello starts at %v, A at %v; want Hello at x=0 just below A", h.Min, a.Min)
	}
}

func TestFindNoneListsScreen(t *testing.T) {
	save := ui.Button("Save")
	errs := runFake(func(tb testing.TB) {
		New(tb, func() ui.View { return save }).Find("Sav")
	})
	if len(errs) != 1 || !strings.HasPrefix(errs[0], `uitest: no "Sav" on screen; found "Save" (Button)`) {
		t.Errorf("errors %q", errs)
	}
}

func TestFindAmbiguous(t *testing.T) {
	a, b := ui.Button("Go"), ui.Button("Go")
	errs := runFake(func(tb testing.TB) {
		New(tb, func() ui.View { return ui.VStack(a, b) }).Find("Go")
	})
	// The message says how to act on one of them.
	if len(errs) != 1 || !strings.Contains(errs[0], "2 matches") || !strings.Contains(errs[0], "FindAll") {
		t.Errorf("errors %q", errs)
	}
}

// An Input's placeholder is drawn inside it: one match, the editor.
func TestPlaceholderIsOneMatch(t *testing.T) {
	in := ui.Input().Placeholder("Name")
	app := New(t, func() ui.View { return in })
	if n := app.Find("Name"); n.Role != RoleEditor {
		t.Errorf("Find(Name).Role = %v, want Editor", n.Role)
	}
}

func TestHiddenNotFound(t *testing.T) {
	dlg := ui.Dialog("Title")
	app := New(t, func() ui.View { return ui.VStack(ui.Visible(false, ui.Text("x")), dlg) })
	if app.Has("x") {
		t.Error("found text in Visible(false)")
	}
	if app.Has("Title") {
		t.Error("found the title of a dialog that is not shown")
	}
}

func TestOffscreenNotFound(t *testing.T) {
	app := New(t, func() ui.View { return ui.Translate(0, 2000, ui.Text("far")) })
	if app.Has("far") {
		t.Error("found text outside the window")
	}
}

func TestSettleLimit(t *testing.T) {
	s := ui.NewState(0)
	errs := runFake(func(tb testing.TB) {
		New(tb, func() ui.View { s.Set(s.Get() + 1); return ui.Empty() }, AllowWarnings())
	})
	if len(errs) == 0 || errs[0] != "uitest: the UI did not settle: something changes State on every frame" {
		t.Errorf("errors %q", errs)
	}
}

func TestAdvanceDrivesAnimation(t *testing.T) {
	dlg := ui.Dialog("Delete?").Content(ui.Text("Really?"))
	builds := 0
	app := New(t, func() ui.View { builds++; return dlg }, Start(time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)))
	dlg.Show()
	t0 := app.Now()
	app.Advance(300 * time.Millisecond)
	if !app.Has("Delete?") {
		t.Error("the dialog is not on screen after its fade-in")
	}
	if got := app.Now().Sub(t0); got != 300*time.Millisecond {
		t.Errorf("Now moved %v, want 300ms", got)
	}
	builds = 0
	app.Advance(10 * time.Second)
	if builds >= 10 {
		t.Errorf("Advance with nothing animating ran %d frames", builds)
	}
}

func TestAdvanceNegative(t *testing.T) {
	errs := runFake(func(tb testing.TB) {
		New(tb, func() ui.View { return ui.Empty() }).Advance(-1)
	})
	if len(errs) != 1 || errs[0] != "uitest: Advance needs a duration >= 0" {
		t.Errorf("errors %q", errs)
	}
}

func TestWarningsFailTheTest(t *testing.T) {
	run := func(opts ...Option) []string {
		return runFake(func(tb testing.TB) {
			app := New(tb, func() ui.View { return ui.Input() }, opts...) // a stateful widget made in build
			for i := 0; i < 3; i++ {
				app.Frame()
			}
		})
	}
	if errs := run(); len(errs) != 1 || !strings.Contains(errs[0], "[IMMYGO_DEBUG]") {
		t.Errorf("errors %q, want one IMMYGO_DEBUG warning", errs)
	}
	if errs := run(AllowWarnings()); len(errs) != 0 {
		t.Errorf("with AllowWarnings: errors %q", errs)
	}
}

func TestOneAppPerTest(t *testing.T) {
	done := make(chan []string)
	go func() {
		done <- runFake(func(tb testing.TB) {
			New(tb, func() ui.View { return ui.Empty() })
			New(tb, func() ui.View { return ui.Empty() })
		})
	}()
	select {
	case errs := <-done:
		if len(errs) != 1 || errs[0] != "uitest: one App per test" {
			t.Errorf("errors %q", errs)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a second New in one test deadlocked")
	}
}

func TestParallelTestsWait(t *testing.T) {
	for _, name := range []string{"a", "b"} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			// Views built inside build run under the App's lock. (Button
			// shares one widget per label across the program, so building
			// it before New in parallel tests would race.)
			app := New(t, func() ui.View { return ui.Button("Save") })
			app.Find("Save")
		})
	}
}

// A change the test makes between actions shows when the test looks.
func TestFindSeesChangesMadeByTheTest(t *testing.T) {
	s := ui.NewState("before")
	app := New(t, func() ui.View { return ui.Text(s.Get()) })
	s.Set("after")
	if !app.Has("after") {
		t.Errorf("screen shows %s after the test set the State", app.screen())
	}
}

// A control scrolled out of a scroll area is not on screen, even though
// the window has room where it would be.
func TestScrolledOutNotFound(t *testing.T) {
	app := New(t, func() ui.View {
		return ui.VStack(
			ui.Scroll(ui.VStack(ui.FixedSpacer(0, 300), ui.Button("deep"))).Height(100),
			ui.Text("after"),
		)
	})
	if app.Has("deep") {
		t.Errorf("found a button scrolled out of its scroll area; screen: %s", app.screen())
	}
}

// A subtest cannot make an App while its parent holds one: the parent's
// App is released only after its subtests end, so waiting would hang.
func TestSubtestCannotCreateASecondApp(t *testing.T) {
	New(t, func() ui.View { return ui.Empty() })
	done := make(chan []string, 1)
	go func() {
		done <- runFakeNamed(t.Name()+"/sub", func(tb testing.TB) { New(tb, func() ui.View { return ui.Empty() }) })
	}()
	select {
	case errs := <-done:
		want := "uitest: test " + t.Name() + " already has an App; its subtest " + t.Name() + "/sub cannot create another"
		if len(errs) != 1 || errs[0] != want {
			t.Errorf("errors %q, want %q", errs, want)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("a subtest's New hung while its parent held an App")
	}
}

// A control labelled like the caption beside it (as ToggleView.Label's doc
// shows) is the match: a person acts on the control.
func TestCaptionedControlIsTheMatch(t *testing.T) {
	dark := ui.Toggle(false).Label("Dark mode")
	vol := ui.Slider(0, 10, 0).Label("Volume")
	app := New(t, func() ui.View {
		return ui.VStack(
			ui.HStack(ui.Text("Dark mode"), dark),
			ui.HStack(ui.Text("Volume"), vol.Width(200)),
		)
	})
	app.Click("Dark mode")
	if !dark.Value() || app.Find("Dark mode").Role != RoleSwitch {
		t.Errorf("toggle on %v, Find %v", dark.Value(), app.Find("Dark mode"))
	}
	app.Drag("Volume", 100, 0)
	if vol.Value() < 9 {
		t.Errorf("slider at %v after dragging it to the end", vol.Value())
	}
}

// Style(control).Label names the control inside it.
func TestStyledLabelNamesTheControlInside(t *testing.T) {
	closed := false
	app := New(t, func() ui.View {
		return ui.Style(ui.Button("×").OnClick(func() { closed = true })).Label("Close")
	})
	if n := app.Find("Close"); n.Role != RoleButton {
		t.Errorf("Find(Close) = %v, want the Button", n)
	}
	app.Click("Close")
	if !closed {
		t.Error("Click(Close) did not click the button")
	}
}

// A label around several controls names none of them.
func TestStyledLabelAroundTwoControlsIsText(t *testing.T) {
	app := New(t, func() ui.View {
		return ui.Style(ui.HStack(ui.Button("A"), ui.Button("B"))).Label("Pair")
	})
	if n := app.Find("Pair"); n.Role != RoleOther {
		t.Errorf("Find(Pair) = %v, want plain (Other)", n)
	}
}
