package ui

import (
	"image"
	"image/color"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/widget"
)

// galleryCase is one view from the ui package, made the way an app makes
// it: stateful widgets once, outside the build function.
type galleryCase struct {
	name string
	make func() View
	// blank views may lay out to nothing (Empty, a false If).
	blank bool
	// overlay views (a shown dialog, an open drawer, toasts) draw over the
	// window. Their animations run on the wall clock, not the frame time,
	// so only TestGalleryOverlays waits for them.
	overlay bool
	// covers: once shown, the overlay reports the window's size (dialogs);
	// otherwise it takes no room (drawers, toasts).
	covers bool
}

func galleryGraph() (*widget.Graph, *widget.Catalog) {
	cat := widget.NewCatalog().
		Register(widget.NodeDef{Type: "src", Title: "Source", Outputs: []widget.Port{{Name: "out", Type: "num"}}}).
		Register(widget.NodeDef{
			Type: "sink", Title: "Sink", Inputs: []widget.Port{{Name: "in", Type: "num"}},
			MakeBody: func() widget.NodeBody { return NodeBody(func() View { return Text("body") }) },
		}).
		RegisterPortColor("num", color.NRGBA{R: 0x22, G: 0xd3, B: 0xee, A: 0xff})
	a, _ := cat.NewNode("src", 20, 20)
	b, _ := cat.NewNode("sink", 260, 60)
	g := &widget.Graph{Nodes: []widget.Node{a, b}, Edges: []widget.Edge{{From: a.ID, To: b.ID}}}
	return g, cat
}

func galleryCases() []galleryCase {
	img := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	rows := [][]string{{"Ada", "36"}, {"Linus", "54"}, {"Grace", "85"}}
	date := time.Date(2026, 12, 6, 0, 0, 0, 0, time.UTC)
	return []galleryCase{
		{name: "Text styles", make: func() View {
			return VStack(Text("display").Display(), Text("headline").Headline(), Text("title").Title(),
				Text("subtitle").Subtitle(), Text("bold").Bold(), Text("body"), Text("small").Small(),
				Text("caption").Caption(), Text("centered").Center(), Text("end").End(),
				Text("a long line that wraps and is cut to one line").MaxLines(1),
				Text("coloured").Color(Hex("#22d3ee")), Text("styled").TextStyle(widget.LabelBody))
		}},
		{name: "Buttons", make: func() View {
			return HStack(Button("primary").OnClick(func() {}), Button("secondary").Secondary(),
				Button("outline").Outline(), Button("text").TextButton(), Button("disabled").Disabled(),
				Button("sized").Width(120), Button("tall").Height(48), Button("min").MinWidth(80)).Spacing(SpaceSm)
		}},
		{name: "Badges", make: func() View {
			return HStack(Badge("new"), Badge("ok").Success(), Badge("warn").Warning(), Badge("err").Danger(),
				Badge("two").Secondary(), Badge("click").OnClick(func() {}), Badge("x").OnDismiss(func() {}))
		}},
		{name: "Icons", make: func() View {
			return HStack(Icon(IconHome), Icon(IconSettings).Size(32).Color(Hex("#f00")), Icon(IconStar).OnTap(func() {}))
		}},
		{name: "Image", make: func() View {
			return HStack(Image(img).Size(48, 48), Image(img).Size(64, 32).Rounded(8))
		}},
		{name: "Inputs", make: func() View {
			in := Input().Placeholder("name")
			in.SetValue("Ada")
			return VStack(in, Password().Placeholder("password"), Search().Placeholder("search"),
				Input().Compact(), Input().Disabled(), Input().Error("required"), Input().Helper("help"),
				Input().MultiLine().OnChange(func(string) {}).OnSubmit(func(string) {}))
		}},
		{name: "Toggles and checks", make: func() View {
			return VStack(Toggle(true).OnChange(func(bool) {}), Toggle(false).Slim(),
				Checkbox("agree", true).OnChange(func(bool) {}), Checkbox("off", false),
				RadioGroup("a", "b", "c").Selected(1).OnChange(func(int) {}))
		}},
		{name: "Slider and progress", make: func() View {
			return VStack(Slider(0, 100, 40).OnChange(func(float32) {}), Progress(0.6), Progress(1).BarHeight(8))
		}},
		{name: "Dropdown", make: func() View {
			return VStack(Dropdown("one", "two").Placeholder("pick").OnSelect(func(int, string) {}),
				Dropdown("a", "b").SetSelected(1).DDWidth(160), Dropdown("x").Disabled())
		}},
		{name: "Date picker", make: func() View {
			return DatePicker(date).Placeholder("date").OnChange(func(time.Time) {})
		}},
		{name: "Data grid", make: func() View {
			return DataGrid(Col("Name"), ColFixed("Age", 60)).Rows(rows).AddRow("Alan", "41").
				Striped(true).OnRowSelect(func(int) {}).OnSort(func(int, widget.SortDirection) {}).Height(200)
		}},
		{name: "Empty data grid", make: func() View {
			return DataGrid(Col("Name")).Empty(Text("no rows")).Height(120)
		}},
		{name: "List view", make: func() View {
			return ListView().Items("one", "two").ItemWithSub("three", "sub").OnSelect(func(int) {}).Height(200)
		}},
		{name: "Empty list view", make: func() View { return ListView().Empty(Text("nothing")).Height(100) }},
		{name: "Tree", make: func() View {
			root := widget.NewTreeNode("root")
			root.Expanded = true
			root.AddChild(widget.NewTreeNode("leaf"))
			return Tree(root).IndentSize(20).OnSelect(func(*widget.TreeNode) {}).Height(160)
		}},
		{name: "Empty tree", make: func() View { return Tree().Empty(Text("empty")).Height(80) }},
		{name: "Tabs", make: func() View { return TabBar("One", "Two", "Three").SetSelected(1).OnSelect(func(int) {}) }},
		{name: "Accordion", make: func() View {
			return Accordion().Section("closed", Text("hidden")).SectionExpanded("open", Text("shown")).
				SingleOpen(true).OnToggle(func(int, bool) {})
		}},
		{name: "App bar and side nav", make: func() View {
			return VStack(AppBar("App").Actions(Button("act")),
				SideNav(NavItem("Home", "home"), NavItem("Settings", "settings")).NavWidth(200).OnSelect(func(int) {}).Height(160),
				SideNav(NavItem("Home", "home")).Collapsed(true).Height(80))
		}},
		{name: "Card", make: func() View {
			return Card(Text("in a card")).Elevation(ElevationHigh).CornerRadius(RadiusLg).CardPadding(SpaceLg)
		}},
		{name: "Dialog shown", make: func() View {
			d := Dialog("Delete?").Content(Text("Really?")).OKText("Yes").CancelText("No").DialogWidth(300).
				OnResult(func(widget.DialogResult) {})
			d.Show()
			return d
		}, overlay: true, covers: true},
		{name: "Alert shown", make: func() View { a := Alert("Saved"); a.Show(); return a }, overlay: true, covers: true},
		{name: "Drawer open", make: func() View {
			d := Drawer(Text("menu")).RightSide().Width(220)
			d.Open()
			return d
		}, overlay: true},
		{name: "Snackbar", make: func() View {
			s := SnackbarManager()
			s.Show("info")
			s.ShowSuccess("done")
			s.ShowWarning("careful")
			s.ShowError("failed")
			s.ShowWithAction("undo?", "Undo", func() {})
			return s
		}, overlay: true},
		{name: "Navigator", make: func() View {
			n := Navigator().Route("home", func() View { return Text("home") }).
				Route("detail", func() View { return Text("detail") }).Transition(TransitionFade).Duration(time.Millisecond)
			n.Push("home")
			n.Push("detail")
			return n
		}},
		{name: "Context menu and tooltips", make: func() View {
			return VStack(ContextMenu(Text("right-click"), MenuEntry("Copy", func() {}), MenuDivider(),
				MenuEntryIcon("Delete", IconDelete, func() {})),
				Tooltip("tip", Text("hover")), WithTooltip("tip", Text("hover too")))
		}},
		{name: "Rich text", make: func() View {
			return RichText(TextSpan("plain "), BoldSpan("bold "), ItalicSpan("italic "),
				ColorSpan("colour ", Hex("#a78bfa")), SizedSpan("big", 20))
		}},
		{name: "Polyline", make: func() View {
			return Polyline(50, func(i int) (float32, float32) { return float32(i), float32(i * i % 37) }).
				Color(Hex("#22d3ee")).StrokeWidth(2).Height(100)
		}},
		{name: "Node canvas", make: func() View {
			g, cat := galleryGraph()
			return HStack(NodePalette(cat, func(string) {}).Width(160), PortLegend(cat).Width(120),
				Flex(1, Canvas(g).WithCatalog(cat).Height(240)))
		}},
		{name: "Stacks and alignment", make: func() View {
			return VStack(HStack(Text("a"), Spacer(), Text("b")).Center(), HStack(Text("c")).End(),
				VStack(Text("d")).Center(), VStack(Text("e")).End(), FixedSpacer(10, 10), Divider(),
				HStack(Flex(1, Text("one")), Flex(2, Text("two"))), Flex(1, Centered(Text("centre"))))
		}},
		{name: "ZStack", make: func() View {
			return ZStack().Child(ZCenter, Text("c")).Child(ZTopLeft, Text("tl")).Child(ZBottomRight, Text("br"))
		}},
		{name: "Grid", make: func() View {
			return Grid(GridAuto(), GridStar(1), GridFixed(80)).Rows(GridAuto(), GridAuto()).Spacing(4).
				Cell(0, 0, Text("a")).Cell(0, 1, Text("b")).SpanCell(1, 0, 1, 3, Text("wide"))
		}},
		{name: "Scrolling", make: func() View {
			var items []View
			for i := 0; i < 40; i++ {
				items = append(items, Text("row"))
			}
			return HStack(Scroll(VStack(items...)).Height(120), ScrollH(HStack(items...)).Width(120),
				ScrollList(items...).Spacing(2).Height(120))
		}},
		{name: "Styled modifiers", make: func() View {
			return VStack(
				Style(Text("all")).Background(Hex("#1c1c2e")).Border(1, Hex("#333")).BorderRadius(1, Hex("#444"), 6).
					Padding(4).PaddingXY(4, 2).PaddingAll(1, 2, 3, 4).Rounded(4).Opacity(200).
					MinWidth(10).MaxWidth(400).MinHeight(10).MaxHeight(200).OnTap(func() {}),
				Pad(SpaceMd, Text("pad")), Frame(1, Hex("#555"), 4, Text("frame")), Translate(4, 4, Text("moved")),
				Style(Text("sized")).Size(80, 20), AspectRatio(2, Text("ratio")))
		}},
		{name: "Control flow", make: func() View {
			return VStack(If(true, Text("if")), IfElse(false, Text("no"), Text("else")), Switch(1, Text("0"), Text("1")),
				Visible(false, Text("hidden but sized")), Group(Text("g1"), Text("g2")),
				ForEach([]string{"x", "y"}, func(i int, s string) View { return Text(s) }),
				ForEachSpaced([]int{1, 2}, 4, func(i, n int) View { return Text("n") }),
				Themed(func(th *theme.Theme) View { return Text("themed") }),
				Responsive(At(0, func() View { return Text("small") }), At(900, func() View { return Text("large") })))
		}},
		{name: "Empty", make: func() View { return Empty() }, blank: true},
		{name: "If false", make: func() View { return If(false, Text("never")) }, blank: true},
	}
}

func galleryLayout(th *theme.Theme, size image.Point, v View, now time.Time) layout.Dimensions {
	var ops op.Ops
	gtx := layout.Context{
		Ops:         &ops,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Constraints{Max: size},
		Now:         now,
	}
	return Layout(gtx, th, v)
}

// galleryFrames are the frame times each view is laid out at.
var galleryFrames = []time.Duration{0, 400 * time.Millisecond, 1500 * time.Millisecond}

// Every view lays out in light and dark themes, in a small and a large
// window, over several frames; it never reports a negative size, fits the
// large window, and draws something unless it is blank or an overlay.
// (In the small window some cases are taller than the window.)
func TestGalleryLaysOut(t *testing.T) {
	large := image.Pt(1280, 800)
	sizes := []image.Point{{320, 240}, large}
	themes := map[string]*theme.Theme{"light": theme.FluentLight(), "dark": theme.FluentDark()}
	start := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	for _, c := range galleryCases() {
		for tname, th := range themes {
			for _, size := range sizes {
				v := c.make()
				var d layout.Dimensions
				for _, at := range galleryFrames {
					d = galleryLayout(th, size, v, start.Add(at))
					if d.Size.X < 0 || d.Size.Y < 0 {
						t.Errorf("%s (%s, %v, +%v): negative size %v", c.name, tname, size, at, d.Size)
					}
					if size == large && (d.Size.X > size.X || d.Size.Y > size.Y) {
						t.Errorf("%s (%s, %v, +%v): size %v outside the window", c.name, tname, size, at, d.Size)
					}
				}
				if !c.blank && !c.overlay && (d.Size.X == 0 || d.Size.Y == 0) {
					t.Errorf("%s (%s, %v): laid out to nothing (%v)", c.name, tname, size, d.Size)
				}
			}
		}
	}
}

// Once they have faded or slid in (250ms at most), shown dialogs report
// the window's size, and drawers and toasts, which draw over the content
// after it, take no room.
func TestGalleryOverlaysCoverTheWindow(t *testing.T) {
	size := image.Pt(800, 600)
	var overlays []galleryCase
	var views []View
	for _, c := range galleryCases() {
		if c.overlay {
			v := c.make()
			galleryLayout(theme.FluentLight(), size, v, time.Now()) // starts the animation
			overlays, views = append(overlays, c), append(views, v)
		}
	}
	time.Sleep(300 * time.Millisecond)
	for i, c := range overlays {
		want := image.Point{}
		if c.covers {
			want = size
		}
		if d := galleryLayout(theme.FluentLight(), size, views[i], time.Now()); d.Size != want {
			t.Errorf("%s: size %v, want %v", c.name, d.Size, want)
		}
	}
}

// Expanded on its own fills the window.
func TestExpandedFillsTheWindow(t *testing.T) {
	size := image.Pt(500, 300)
	if d := galleryLayout(theme.FluentLight(), size, Expanded(Text("x")), time.Now()); d.Size != size {
		t.Errorf("size %v, want %v", d.Size, size)
	}
}

// Made once outside build, as the skill says, no view sets off an
// IMMYGO_DEBUG warning.
func TestGalleryNoDebugWarnings(t *testing.T) {
	for _, c := range galleryCases() {
		resetRedraw(t)
		v := c.make()
		if w := CheckView(theme.FluentLight(), image.Pt(800, 600), 0, func() View { return v }); len(w) != 0 {
			t.Errorf("%s: %q", c.name, w)
		}
	}
}

// A blank view really is blank: zero size, so it takes no room in a stack.
func TestGalleryBlankViewsTakeNoRoom(t *testing.T) {
	for _, c := range galleryCases() {
		if !c.blank {
			continue
		}
		if d := galleryLayout(theme.FluentLight(), image.Pt(200, 200), c.make(), time.Now()); d.Size != (image.Point{}) {
			t.Errorf("%s: size %v, want 0x0", c.name, d.Size)
		}
	}
}
