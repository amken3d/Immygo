package uitest

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"gioui.org/io/key"

	"github.com/amken3d/immygo/ui"
)

func TestClick(t *testing.T) {
	n := 0
	app := New(t, func() ui.View { return ui.Button("Save").OnClick(func() { n++ }) })
	app.Click("Save")
	if n != 1 {
		t.Errorf("OnClick ran %d times, want 1", n)
	}
}

func TestClickUpdatesState(t *testing.T) {
	count := ui.NewState(0)
	app := New(t, func() ui.View {
		return ui.VStack(
			ui.Text(fmt.Sprint(count.Get())),
			ui.Button("+1").OnClick(func() { count.Update(func(n int) int { return n + 1 }) }),
		)
	})
	app.Click("+1")
	if !app.Has("1") {
		t.Errorf("after one click the screen shows %s", app.screen())
	}
}

func TestClickNotClickable(t *testing.T) {
	errs := runFake(func(tb testing.TB) {
		New(tb, func() ui.View { return ui.Text("plain") }).Click("plain")
	})
	if len(errs) != 1 || errs[0] != `uitest: "plain" is not clickable` {
		t.Errorf("errors %q", errs)
	}
}

func TestClickDisabled(t *testing.T) {
	n := 0
	errs := runFake(func(tb testing.TB) {
		New(tb, func() ui.View { return ui.Button("Name").OnClick(func() { n++ }).Disabled() }).Click("Name")
	})
	if len(errs) != 1 || errs[0] != `uitest: "Name" is disabled` {
		t.Errorf("errors %q", errs)
	}
	if n != 0 {
		t.Error("a disabled button's OnClick ran")
	}
}

func TestTypeAndSubmit(t *testing.T) {
	got := ""
	name := ui.Input().Placeholder("Name").OnSubmit(func(s string) { got = s })
	app := New(t, func() ui.View { return name })
	app.Type("Name", "Ada")
	app.Press(key.NameReturn)
	if got != "Ada" {
		t.Errorf("submitted %q, want Ada", got)
	}
}

func TestTypeAppendsAtEnd(t *testing.T) {
	name := ui.Input().Placeholder("Name")
	name.SetValue("Ad")
	app := New(t, func() ui.View { return name })
	app.Type("Name", "a")
	if v := name.Value(); v != "Ada" {
		t.Errorf("value %q, want Ada", v)
	}
}

func TestTypeNotAnInput(t *testing.T) {
	errs := runFake(func(tb testing.TB) {
		New(tb, func() ui.View { return ui.Button("Go") }).Type("Go", "x")
	})
	if len(errs) != 1 || errs[0] != `uitest: "Go" is not a text input` {
		t.Errorf("errors %q", errs)
	}
}

func TestClear(t *testing.T) {
	name := ui.Input().Placeholder("Name")
	name.SetValue("x")
	app := New(t, func() ui.View { return name })
	app.Clear("Name")
	if v := name.Value(); v != "" {
		t.Errorf("value %q after Clear", v)
	}
}

func TestToggleByLabel(t *testing.T) {
	var on bool
	dark := ui.Toggle(false).Label("Dark mode").OnChange(func(v bool) { on = v })
	app := New(t, func() ui.View { return dark })
	app.Click("Dark mode")
	if !on || !app.Find("Dark mode").Selected {
		t.Errorf("after a click: OnChange %v, node %v", on, app.Find("Dark mode"))
	}
}

func TestRightClickOpensContextMenu(t *testing.T) {
	copied := false
	menu := ui.ContextMenu(ui.Text("row"), ui.MenuEntry("Copy", func() { copied = true }))
	app := New(t, func() ui.View { return menu })
	app.RightClick("row")
	app.Click("Copy")
	if !copied {
		t.Error("the menu entry did not run")
	}
}

func TestHoverShowsTooltip(t *testing.T) {
	tip := ui.Tooltip("tip", ui.Text("hover"))
	// The tip is drawn above its view: leave room for it in the window.
	app := New(t, func() ui.View { return ui.VStack(ui.FixedSpacer(0, 50), tip) })
	app.Hover("hover")
	app.Advance(time.Second)
	if !app.Has("tip") {
		t.Errorf("no tooltip after hovering; screen: %s", app.screen())
	}
}

func TestScroll(t *testing.T) {
	rows := make([]ui.View, 50)
	for i := range rows {
		rows[i] = ui.Text(fmt.Sprintf("Row %d", i))
	}
	list := ui.ScrollList(rows...).Height(100)
	app := New(t, func() ui.View { return list })
	if app.Has("Row 40") {
		t.Fatal("Row 40 is on screen before scrolling")
	}
	app.Scroll("Row 0", 0, 600) // rows are 15 dp: Row 40 at the top
	if !app.Has("Row 40") {
		t.Errorf("Row 40 is not on screen after scrolling; screen: %s", app.screen())
	}
}

func TestDragSlider(t *testing.T) {
	vol := ui.Slider(0, 100, 0).Label("Volume")
	app := New(t, func() ui.View { return vol.Width(200) })
	// Drag starts at the slider's centre (50) and moves a quarter of its
	// width to the left.
	app.Drag("Volume", -50, 0)
	if v := vol.Value(); v < 20 || v > 30 {
		t.Errorf("value %v after dragging from the centre to a quarter, want about 25", v)
	}
}

func TestClickAt(t *testing.T) {
	n := 0
	app := New(t, func() ui.View { return ui.Style(ui.FixedSpacer(50, 50)).OnTap(func() { n++ }) })
	app.ClickAt(10, 10)
	if n != 1 {
		t.Errorf("OnTap ran %d times, want 1", n)
	}
}

// Type's click lands mid-text when the text is long; it still appends.
func TestTypeAppendsAfterLongText(t *testing.T) {
	long := strings.Repeat("x", 150)
	name := ui.Input().Placeholder("Name")
	name.SetValue(long)
	// In a VStack the input has its own height, so its centre is on the
	// text line, mid-text.
	app := New(t, func() ui.View { return ui.VStack(name) })
	app.Type("Name", "!")
	if v := name.Value(); v != long+"!" {
		t.Errorf("value ends %q, want the text then !", v[max(0, len(v)-5):])
	}
}

// Two Clicks are two separate clicks, not a double click (which would
// select a word in an editor).
func TestClicksAreNotADoubleClick(t *testing.T) {
	name := ui.Input().Placeholder("Name")
	name.SetValue("hello world")
	app := New(t, func() ui.View { return ui.VStack(name) })
	app.Click("Name")
	app.Click("Name")
	if sel := app.router.EditorState().Selection.Range; sel.Start != sel.End {
		t.Errorf("two clicks selected %v", sel)
	}
}

// A control half scrolled out of view is clicked in the part that shows:
// its centre is outside the scroll area, where a click would miss it.
func TestClickHalfScrolledControl(t *testing.T) {
	clicked := false
	app := New(t, func() ui.View {
		return ui.VStack(
			ui.Scroll(ui.VStack(ui.FixedSpacer(0, 90), ui.Button("half").OnClick(func() { clicked = true }))).Height(100),
			ui.Text("below"),
		)
	})
	if b := app.Find("half").Bounds; b.Max.Y > 100 || b.Min.Y < 90 {
		t.Fatalf("visible part %v, want it within the scroll area, from y 90 to 100", b)
	}
	app.Click("half")
	if !clicked {
		t.Error("the click missed the visible part of the button")
	}
}
