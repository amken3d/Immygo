package ui_test

import (
	"fmt"
	"image"
	"testing"
	"time"

	"gioui.org/io/key"
	"gioui.org/layout"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/ui/uitest"
	"github.com/amken3d/immygo/widget"
)

// Interaction tests: each drives a widget through ui/uitest the way a
// person would and checks what the app received or what the screen shows.

var day = time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)

func TestInteractInput(t *testing.T) {
	var changed, submitted string
	name := ui.Input().Placeholder("Name").
		OnChange(func(s string) { changed = s }).
		OnSubmit(func(s string) { submitted = s })
	app := uitest.New(t, func() ui.View { return ui.VStack(name, ui.Text("Hello, "+name.Value())) })
	app.Type("Name", "Ada")
	if changed != "Ada" || !app.Has("Hello, Ada") {
		t.Errorf("OnChange got %q; screen has greeting: %v", changed, app.Has("Hello, Ada"))
	}
	app.Press(key.NameReturn)
	if submitted != "Ada" {
		t.Errorf("OnSubmit got %q", submitted)
	}
	app.Clear("Name")
	if name.Value() != "" || changed != "" {
		t.Errorf("after Clear: value %q, OnChange %q", name.Value(), changed)
	}
}

func TestInteractCheckboxToggleRadio(t *testing.T) {
	var agreed, dark bool
	picked := -1
	agree := ui.Checkbox("Agree", false).OnChange(func(v bool) { agreed = v })
	mode := ui.Toggle(false).Label("Dark mode").OnChange(func(v bool) { dark = v })
	size := ui.RadioGroup("Small", "Large").OnChange(func(i int) { picked = i })
	app := uitest.New(t, func() ui.View { return ui.VStack(agree, mode, size) })

	app.Click("Agree")
	app.Click("Dark mode")
	app.Click("Large")
	if !agreed || !dark || picked != 1 {
		t.Errorf("callbacks: agree %v, dark %v, picked %d", agreed, dark, picked)
	}
	if !app.Find("Agree").Selected || !app.Find("Dark mode").Selected || !app.Find("Large").Selected || app.Find("Small").Selected {
		t.Error("the screen does not show the new state")
	}
	app.Click("Agree")
	if agreed || app.Find("Agree").Selected {
		t.Error("a second click did not uncheck the checkbox")
	}
}

func TestInteractDropdown(t *testing.T) {
	got := ""
	dd := ui.Dropdown("Red", "Green", "Blue").Placeholder("Colour").OnSelect(func(_ int, s string) { got = s })
	app := uitest.New(t, func() ui.View { return ui.VStack(dd) })
	if app.Has("Green") {
		t.Fatal("options are on screen before the dropdown opens")
	}
	app.Click("Colour")
	app.Advance(time.Second) // the list opens with an animation
	app.Click("Green")
	app.Advance(time.Second)
	if got != "Green" || dd.SelectedText() != "Green" {
		t.Errorf("OnSelect got %q, SelectedText %q", got, dd.SelectedText())
	}
	if app.Has("Blue") {
		t.Error("the dropdown is still open after choosing")
	}
}

func TestInteractDatePicker(t *testing.T) {
	var got time.Time
	dp := ui.DatePicker(time.Time{}).Placeholder("Date").OnChange(func(d time.Time) { got = d })
	app := uitest.New(t, func() ui.View { return ui.VStack(dp) }, uitest.Start(day))
	app.Click("Date")
	app.Advance(time.Second) // the calendar opens with an animation
	app.Click("10")
	if got.Year() != 2026 || got.Month() != time.December || got.Day() != 10 {
		t.Errorf("OnChange got %v, want 2026-12-10", got)
	}
}

func TestInteractDataGridSortAndSelect(t *testing.T) {
	sorted, selected := -1, -1
	var dir widget.SortDirection
	grid := ui.DataGrid(ui.Col("Name"), ui.Col("Age")).
		Rows([][]string{{"Cy", "30"}, {"Ada", "36"}, {"Bo", "25"}}).
		OnSort(func(col int, d widget.SortDirection) { sorted, dir = col, d }).
		OnRowSelect(func(i int) { selected = i })
	app := uitest.New(t, func() ui.View { return grid.Height(300) })
	app.Click("Name")
	if sorted != 0 || dir == widget.SortNone {
		t.Errorf("OnSort got column %d, direction %v", sorted, dir)
	}
	app.Click("Ada")
	if !app.Find("Ada").Selected || selected < 0 || grid.SelectedRow() != selected {
		t.Errorf("after clicking Ada: selected %d, SelectedRow %d, node %v", selected, grid.SelectedRow(), app.Find("Ada"))
	}
}

func TestInteractListTreeTabsSideNav(t *testing.T) {
	list := ui.ListView().Items("one", "two").Height(80)
	var tabbed, navved int
	tabs := ui.TabBar("T1", "T2").OnSelect(func(i int) { tabbed = i })
	nav := ui.SideNav(ui.NavItem("Home", "h"), ui.NavItem("Settings", "s")).OnSelect(func(i int) { navved = i })
	leaf := ui.TreeNode("leaf")
	var picked *widget.TreeNode
	tree := ui.Tree(ui.TreeNode("root").WithChildren(leaf)).OnSelect(func(n *widget.TreeNode) { picked = n })
	app := uitest.New(t, func() ui.View {
		return ui.VStack(list, tabs, ui.HStack(nav.Height(120), tree.Height(120)))
	})

	app.Click("two")
	if !app.Find("two").Selected || app.Find("one").Selected {
		t.Error("list: the clicked row is not the selected one")
	}
	app.Click("T2")
	if tabbed != 1 || !app.Find("T2").Selected {
		t.Errorf("tabs: OnSelect %d", tabbed)
	}
	app.Click("Settings")
	if navved != 1 || !app.Find("Settings").Selected {
		t.Errorf("side nav: OnSelect %d", navved)
	}
	if app.Has("leaf") {
		t.Fatal("tree: a collapsed node's child is on screen")
	}
	app.Click("root")
	app.Click("leaf")
	if picked != leaf || !app.Find("leaf").Selected {
		t.Errorf("tree: OnSelect got %v", picked)
	}
}

func TestInteractScrollList(t *testing.T) {
	rows := make([]ui.View, 40)
	for i := range rows {
		rows[i] = ui.Button(fmt.Sprintf("Item %d", i))
	}
	list := ui.ScrollList(rows...).Height(150)
	app := uitest.New(t, func() ui.View { return list })
	if app.Has("Item 30") {
		t.Fatal("Item 30 is on screen before scrolling")
	}
	app.Scroll("Item 0", 0, 3000)
	app.Click("Item 39") // the last one is reachable and clickable
	if app.Has("Item 0") {
		t.Error("Item 0 is still on screen after scrolling to the end")
	}
}

func TestInteractSlider(t *testing.T) {
	var got float32
	vol := ui.Slider(0, 10, 5).Label("Volume").OnChange(func(v float32) { got = v })
	app := uitest.New(t, func() ui.View { return ui.VStack(vol.Width(300)) })
	app.Drag("Volume", 150, 0)
	if vol.Value() < 9.5 || got != vol.Value() {
		t.Errorf("after dragging to the end: value %v, OnChange %v", vol.Value(), got)
	}
}

func TestInteractCanvasDrag(t *testing.T) {
	g := &widget.Graph{Nodes: []widget.Node{
		{ID: "src", Title: "Source", X: 40, Y: 40, Outputs: []widget.Port{{Name: "out"}}},
		{ID: "sink", Title: "Sink", X: 300, Y: 40, Inputs: []widget.Port{{Name: "in"}}},
	}}
	canvas := ui.Canvas(g)
	app := uitest.New(t, func() ui.View { return canvas })
	// Pressing a node raises it (moves it to the end of Nodes): find it by ID.
	x := func() float32 {
		for _, n := range g.Nodes {
			if n.ID == "src" {
				return n.X
			}
		}
		t.Fatal("node src is gone")
		return 0
	}
	x0 := x()
	app.Drag("Source", 40, 0)
	if dx := x() - x0; dx < 39 || dx > 41 {
		t.Errorf("Source moved %v, want 40", dx)
	}
	if sel := canvas.Selected(); len(sel) != 1 || sel[0] != "src" {
		t.Errorf("selected %v after dragging Source, want [src]", sel)
	}
}

func TestInteractContextMenu(t *testing.T) {
	var did string
	menu := ui.ContextMenu(ui.Text("file.txt"),
		ui.MenuEntry("Rename", func() { did = "rename" }),
		ui.MenuEntry("Delete", func() { did = "delete" }))
	app := uitest.New(t, func() ui.View { return ui.VStack(menu) })
	if app.Has("Delete") {
		t.Fatal("the menu is open before a right-click")
	}
	app.RightClick("file.txt")
	app.Click("Delete")
	if did != "delete" || app.Has("Rename") {
		t.Errorf("ran %q; menu still open: %v", did, app.Has("Rename"))
	}
}

func TestInteractTooltip(t *testing.T) {
	tip := ui.Tooltip("Saves the file", ui.Button("Save"))
	app := uitest.New(t, func() ui.View { return ui.VStack(ui.FixedSpacer(0, 60), tip) })
	if app.Has("Saves the file") {
		t.Fatal("tooltip shown before hovering")
	}
	app.Hover("Save")
	if !app.Has("Saves the file") {
		t.Error("no tooltip while hovering")
	}
}

func TestInteractDialog(t *testing.T) {
	var results []widget.DialogResult
	dlg := ui.Dialog("Delete file?").Content(ui.Text("It cannot be undone.")).
		OnResult(func(r widget.DialogResult) { results = append(results, r) })
	app := uitest.New(t, func() ui.View { return ui.VStack(ui.Text("main"), dlg) })
	dlg.Show()
	app.Advance(300 * time.Millisecond)
	app.Click("OK")
	app.Advance(300 * time.Millisecond)
	if app.Has("Delete file?") {
		t.Error("the dialog is still shown after OK")
	}
	dlg.Show()
	app.Advance(300 * time.Millisecond)
	app.Click("Cancel")
	if len(results) != 2 || results[0] != widget.DialogOK || results[1] != widget.DialogCancel {
		t.Errorf("results %v, want [OK Cancel]", results)
	}
}

// The drawer and the snackbar each get an App of their own: both lay out
// to the space they are given, so in one VStack the drawer would push the
// snackbar out of the window.
func TestInteractDrawerAndSnackbar(t *testing.T) {
	t.Run("drawer", func(t *testing.T) {
		drawer := ui.Drawer(ui.Button("Inbox"))
		app := uitest.New(t, func() ui.View {
			return ui.VStack(ui.Button("Menu").OnClick(drawer.Toggle), drawer)
		})
		if app.Has("Inbox") {
			t.Fatal("the closed drawer's content is on screen")
		}
		app.Click("Menu")
		app.Advance(time.Second)
		if !drawer.IsOpen() || !app.Has("Inbox") {
			t.Fatalf("drawer: open %v, Inbox on screen %v", drawer.IsOpen(), app.Has("Inbox"))
		}
	})
	t.Run("snackbar", func(t *testing.T) {
		snack := ui.SnackbarManager()
		app := uitest.New(t, func() ui.View { return ui.VStack(ui.Text("main"), snack) })
		snack.Show("Saved")
		app.Advance(500 * time.Millisecond)
		if !app.Has("Saved") {
			t.Fatal("no snackbar after Show")
		}
		app.Advance(10 * time.Second)
		if app.Has("Saved") {
			t.Error("the snackbar did not dismiss itself")
		}
	})
}

func TestInteractNavigator(t *testing.T) {
	var nav *ui.NavigatorView
	nav = ui.Navigator().
		Route("home", func() ui.View { return ui.Button("Open settings").OnClick(func() { nav.Push("settings") }) }).
		Route("settings", func() ui.View { return ui.Button("Back").OnClick(nav.Pop) })
	nav.Push("home")
	app := uitest.New(t, func() ui.View { return nav })
	app.Click("Open settings")
	app.Advance(time.Second)
	if nav.Current() != "settings" || !app.Has("Back") || app.Has("Open settings") {
		t.Fatalf("after push: current %q", nav.Current())
	}
	app.Click("Back")
	app.Advance(time.Second)
	if nav.Current() != "home" || !app.Has("Open settings") {
		t.Errorf("after back: current %q", nav.Current())
	}
}

func TestInteractAccordion(t *testing.T) {
	var toggled []string
	acc := ui.Accordion().Section("Details", ui.Text("the details")).
		OnToggle(func(i int, open bool) { toggled = append(toggled, fmt.Sprint(i, open)) })
	app := uitest.New(t, func() ui.View { return ui.VStack(acc) })
	if app.Has("the details") {
		t.Fatal("a closed section's content is on screen")
	}
	app.Click("Details")
	app.Advance(time.Second)
	if !app.Has("the details") {
		t.Error("the section did not open")
	}
	app.Click("Details")
	app.Advance(time.Second)
	if app.Has("the details") || len(toggled) != 2 || toggled[0] != "0 true" || toggled[1] != "0 false" {
		t.Errorf("toggles %v; content on screen %v", toggled, app.Has("the details"))
	}
}

// Values set from code (not by a person) show on the next frame.
func TestInteractSetters(t *testing.T) {
	agree := ui.Checkbox("Agree", false)
	dark := ui.Toggle(false).Label("Dark mode")
	vol := ui.Slider(0, 10, 0).Label("Volume")
	prog := ui.Progress(0)
	size := ui.RadioGroup("Small", "Large")
	dd := ui.Dropdown("Old").Placeholder("Pick")
	rows := make([][]string, 100)
	for i := range rows {
		rows[i] = []string{fmt.Sprintf("row %d", i)}
	}
	grid := ui.DataGrid(ui.Col("Name")).Rows(rows)
	app := uitest.New(t, func() ui.View {
		return ui.VStack(agree, dark, vol.Width(200), prog, size, dd, grid.Height(150))
	})

	agree.SetValue(true)
	dark.SetValue(true)
	vol.SetValue(7)
	prog.SetValue(0.5)
	if !app.Find("Agree").Selected || !app.Find("Dark mode").Selected || vol.Value() != 7 {
		t.Error("SetValue did not show")
	}
	app.Click("Large")
	if size.SelectedText() != "Large" {
		t.Errorf("SelectedText %q", size.SelectedText())
	}
	dd.SetItems([]string{"New"})
	app.Click("Pick")
	app.Advance(time.Second)
	if !app.Has("New") || app.Has("Old") {
		t.Error("SetItems did not replace the options")
	}
	grid.ScrollToRow(80)
	if !app.Has("row 80") || app.Has("row 0") {
		t.Error("ScrollToRow did not bring row 80 into view")
	}
}

// Overlays closed from code disappear.
func TestInteractCloseFromCode(t *testing.T) {
	t.Run("dialog", func(t *testing.T) {
		dlg := ui.Dialog("Sure?")
		app := uitest.New(t, func() ui.View { return dlg })
		dlg.Show()
		app.Advance(time.Second)
		dlg.Hide()
		app.Advance(time.Second)
		if app.Has("Sure?") || dlg.Visible() {
			t.Error("the dialog is still shown after Hide")
		}
	})
	t.Run("drawer", func(t *testing.T) {
		drawer := ui.Drawer(ui.Text("Inbox"))
		app := uitest.New(t, func() ui.View { return drawer })
		drawer.Open()
		app.Advance(time.Second)
		drawer.Close()
		app.Advance(time.Second)
		if app.Has("Inbox") || drawer.IsOpen() {
			t.Error("the drawer is still open after Close")
		}
	})
}

// Scroll containers and tooltips are usually written inline in the build
// function, which makes a new view every frame; they must still keep their
// scroll position and hover state.
func TestInteractScrollBuiltInBuild(t *testing.T) {
	// Buttons, not text: uitest measures text by the space it was given,
	// which in a Scroll runs to the end of the content.
	rows := func() []ui.View {
		out := make([]ui.View, 50)
		for i := range out {
			out[i] = ui.Button(fmt.Sprintf("Row %d", i))
		}
		return out
	}
	cases := map[string]func() ui.View{
		"Scroll":     func() ui.View { return ui.Scroll(ui.VStack(rows()...)).Height(100) },
		"ScrollList": func() ui.View { return ui.ScrollList(rows()...).Height(100) },
	}
	for name, build := range cases {
		t.Run(name, func(t *testing.T) {
			app := uitest.New(t, build)
			app.Scroll("Row 0", 0, 600)
			later := false
			for i := 10; i < 50 && !later; i++ {
				later = app.Has(fmt.Sprintf("Row %d", i))
			}
			if app.Has("Row 0") || !later {
				t.Errorf("did not scroll: Row 0 on screen %v, a row past 10 %v", app.Has("Row 0"), later)
			}
		})
	}
}

// Two lists made at the same place in the code (here, one helper) keep
// separate positions.
func TestInteractScrollListsFromOneHelper(t *testing.T) {
	list := func(prefix string) ui.View {
		rows := make([]ui.View, 50)
		for i := range rows {
			rows[i] = ui.Text(fmt.Sprintf("%s %d", prefix, i))
		}
		return ui.ScrollList(rows...).Height(100).Width(100)
	}
	app := uitest.New(t, func() ui.View { return ui.HStack(list("A"), list("B")) })
	app.Scroll("A 0", 0, 600)
	if !app.Has("A 40") || !app.Has("B 0") {
		t.Errorf("scrolling A moved the wrong list")
	}
}

func TestInteractTooltipBuiltInBuild(t *testing.T) {
	cases := map[string]func() ui.View{
		"Tooltip":     func() ui.View { return ui.Tooltip("tip", ui.Text("hover")) },
		"WithTooltip": func() ui.View { return ui.WithTooltip("tip", ui.Text("hover")) },
	}
	for name, tip := range cases {
		t.Run(name, func(t *testing.T) {
			// The tip is drawn above its view: leave room for it in the window.
			app := uitest.New(t, func() ui.View { return ui.VStack(ui.FixedSpacer(0, 50), tip()) })
			app.Hover("hover")
			app.Advance(time.Second)
			if !app.Has("tip") {
				t.Errorf("no tooltip after hovering")
			}
		})
	}
}

// Buttons with the same label are separate buttons: each "Delete" in a
// list runs its own row's handler.
func TestInteractButtonsWithOneLabel(t *testing.T) {
	deleted := -1
	app := uitest.New(t, func() ui.View {
		var rows []ui.View
		for i := range 3 {
			rows = append(rows, ui.HStack(ui.Text(fmt.Sprintf("file %d", i)),
				ui.Button("Delete").OnClick(func() { deleted = i })))
		}
		return ui.VStack(rows...)
	})
	buttons := app.FindAll("Delete")
	if len(buttons) != 3 {
		t.Fatalf("%d Delete buttons on screen, want 3", len(buttons))
	}
	b := buttons[1].Bounds
	app.ClickAt(b.Min.X+b.Dx()/2, b.Min.Y+b.Dy()/2)
	if deleted != 1 {
		t.Errorf("the second Delete button deleted row %d, want 1", deleted)
	}
}

// Overlays sit at the end of a VStack below a page that fills the window,
// as the docs show them; they still cover the window, not the space left
// under the page.
func TestInteractOverlaysAfterAFullPage(t *testing.T) {
	snack := ui.SnackbarManager()
	drawer := ui.Drawer(ui.Text("Menu"))
	dlg := ui.Dialog("Delete it?")
	app := uitest.New(t, func() ui.View {
		return ui.VStack(ui.FixedSpacer(0, 600), drawer, snack, dlg)
	})
	snack.Show("Saved")
	app.Advance(time.Second)
	if !app.Has("Saved") {
		t.Error("the snackbar is not on screen")
	} else if n := app.Find("Saved"); n.Bounds.Max.Y > 600 || n.Bounds.Min.Y < 400 {
		t.Errorf("snackbar at %v, want it near the bottom of the 800×600 window", n.Bounds)
	}
	drawer.Open()
	app.Advance(time.Second)
	if !app.Has("Menu") {
		t.Error("the open drawer is not on screen")
	}
	drawer.Close()
	app.Advance(time.Second)
	dlg.Show()
	app.Advance(time.Second)
	if !app.Has("Delete it?") {
		t.Error("the shown dialog is not on screen")
	}
}

// Regressions found in review of the call-site state.

// Two pages made once by one helper keep their own scroll positions when
// the app switches between them.
func TestInteractPagesFromOneHelperKeepTheirPositions(t *testing.T) {
	page := func(p string) ui.View {
		rows := make([]ui.View, 40)
		for i := range rows {
			rows[i] = ui.Button(fmt.Sprintf("%s %d", p, i))
		}
		return ui.Scroll(ui.VStack(rows...)).Height(200)
	}
	pa, pb := page("A"), page("B")
	tab := ui.NewState(0)
	app := uitest.New(t, func() ui.View {
		if tab.Get() == 0 {
			return pa
		}
		return pb
	})
	app.Scroll("A 0", 0, 600)
	tab.Set(1)
	if !app.Has("B 0") {
		t.Error("page B opened scrolled, with page A's position")
	}
	tab.Set(0)
	if app.Has("A 0") {
		t.Error("page A lost its position while hidden")
	}
}

// In a ScrollList that lays out only the rows on screen, rows built in
// build keep their own state as rows above them leave the screen.
func TestInteractLazyRowsKeepTheirState(t *testing.T) {
	app := uitest.New(t, func() ui.View {
		rows := make([]ui.View, 10)
		for i := range rows {
			cells := make([]ui.View, 20)
			for j := range cells {
				cells[j] = ui.Button(fmt.Sprintf("r%d c%d", i, j)).Width(100)
			}
			rows[i] = ui.ScrollH(ui.HStack(cells...)).Height(50)
		}
		return ui.ScrollList(rows...).Height(120)
	})
	app.Scroll("r1 c0", 400, 0) // row 1 sideways
	if app.Has("r1 c0") {
		t.Fatal("row 1 did not scroll sideways")
	}
	app.Scroll("r2 c0", 0, 60) // row 0 leaves the screen
	if app.Has("r0 c0") {
		t.Fatal("row 0 is still on screen")
	}
	if app.Has("r1 c0") || !app.Has("r2 c0") {
		t.Errorf("row 1 lost its sideways position, or row 2 took it: r1 c0 shown %v, r2 c0 shown %v",
			app.Has("r1 c0"), app.Has("r2 c0"))
	}
}

// A shown dialog inside Visible(false) is not drawn, like the rest of it.
func TestInteractDialogInInvisible(t *testing.T) {
	dlg := ui.Dialog("Hidden dialog")
	app := uitest.New(t, func() ui.View { return ui.VStack(ui.Text("page"), ui.Visible(false, dlg)) })
	dlg.Show()
	app.Advance(time.Second)
	if app.Has("Hidden dialog") {
		t.Error("a dialog inside Visible(false) is on screen")
	}
}

// A dialog laid out with ui.Layout inside a view still covers the window.
func TestInteractDialogInNestedLayout(t *testing.T) {
	dlg := ui.Dialog("Nested dialog")
	region := ui.ViewFunc(func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		gtx.Constraints.Max = image.Pt(200, 200)
		return ui.Layout(gtx, th, ui.VStack(ui.Text("region"), dlg))
	})
	app := uitest.New(t, func() ui.View { return region })
	dlg.Show()
	app.Advance(time.Second)
	if !app.Has("Nested dialog") {
		t.Fatal("the dialog is not on screen")
	}
	if b := app.Find("Nested dialog").Bounds; b.Max.X < 300 {
		t.Errorf("dialog title at %v: centred in the 200×200 region, not the window", b)
	}
}
