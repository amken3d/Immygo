package ui

import (
	"image"
	"testing"
	"time"

	"gioui.org/io/input"
	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/widget"
)

// semanticNodes lays v out with an input.Router and returns every node of
// the semantic tree.
func semanticNodes(t *testing.T, v View, size image.Point) []input.SemanticNode {
	t.Helper()
	var r input.Router
	var ops op.Ops
	for i := 0; i < 2; i++ { // the second frame sees the first one's state
		ops.Reset()
		gtx := layout.Context{
			Ops:         &ops,
			Now:         time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC),
			Source:      r.Source(),
			Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
			Constraints: layout.Constraints{Max: size},
		}
		Layout(gtx, theme.FluentLight(), v)
		r.Frame(&ops)
	}
	return r.AppendSemantics(nil) // every node, parents before children
}

// control returns the node a person would act on to reach the text label:
// the nearest node at or above the label's node with a click gesture or
// the Editor class.
func control(t *testing.T, nodes []input.SemanticNode, label string) input.SemanticNode {
	t.Helper()
	byID := map[input.SemanticID]input.SemanticNode{}
	for _, n := range nodes {
		byID[n.ID] = n
	}
	for _, n := range nodes {
		if n.Desc.Label != label {
			continue
		}
		for c, ok := n, true; ok; c, ok = byID[c.ParentID] {
			if c.Desc.Gestures&input.ClickGesture != 0 || c.Desc.Class == semantic.Editor {
				return c
			}
		}
		t.Fatalf("%q has no control around it", label)
	}
	t.Fatalf("no %q in the semantic tree", label)
	return input.SemanticNode{}
}

// byClass returns the nodes of class c.
func byClass(nodes []input.SemanticNode, c semantic.ClassOp) []input.SemanticNode {
	var out []input.SemanticNode
	for _, n := range nodes {
		if n.Desc.Class == c {
			out = append(out, n)
		}
	}
	return out
}

func TestWidgetSemantics(t *testing.T) {
	root := widget.NewTreeNode("Root")
	cases := []struct {
		name     string
		view     func() View
		label    string
		class    semantic.ClassOp
		selected bool
		disabled bool
	}{
		{"button", func() View { return Button("Save") }, "Save", semantic.Button, false, false},
		{"disabled button", func() View { return Button("Off").Disabled() }, "Off", semantic.Button, false, true},
		{"checked checkbox", func() View { return Checkbox("Agree", true) }, "Agree", semantic.CheckBox, true, false},
		{"unchecked checkbox", func() View { return Checkbox("No", false) }, "No", semantic.CheckBox, false, false},
		{"chosen radio", func() View { return RadioGroup("A", "B").Selected(1) }, "B", semantic.RadioButton, true, false},
		{"other radio", func() View { return RadioGroup("A", "B").Selected(1) }, "A", semantic.RadioButton, false, false},
		{"current tab", func() View { return TabBar("T1", "T2").SetSelected(1) }, "T2", semantic.Button, true, false},
		{"other tab", func() View { return TabBar("T1", "T2").SetSelected(1) }, "T1", semantic.Button, false, false},
		{"current nav item", func() View { return SideNav(NavItem("Home", "home"), NavItem("Settings", "settings")).Height(200) }, "Home", semantic.Button, true, false},
		{"other nav item", func() View { return SideNav(NavItem("Home", "home"), NavItem("Settings", "settings")).Height(200) }, "Settings", semantic.Button, false, false},
		{"list row", func() View { return ListView().Items("one", "two").Height(200) }, "one", semantic.Button, false, false},
		{"tree row", func() View { return Tree(root).Height(100) }, "Root", semantic.Button, false, false},
		{"grid row", func() View { return DataGrid(Col("Name")).Rows([][]string{{"Ada"}}).Height(200) }, "Ada", semantic.Button, false, false},
		{"dropdown", func() View { return Dropdown("One", "Two").Placeholder("Pick") }, "Pick", semantic.Button, false, false},
		{"disabled dropdown", func() View { return Dropdown("One").Placeholder("Nope").Disabled() }, "Nope", semantic.Button, false, true},
		{"accordion header", func() View { return Accordion().Section("Details", Text("body")) }, "Details", semantic.Button, false, false},
		{"clickable badge", func() View { return Badge("new").OnClick(func() {}) }, "new", semantic.Button, false, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := control(t, semanticNodes(t, c.view(), image.Pt(800, 600)), c.label)
			if n.Desc.Class != c.class || n.Desc.Selected != c.selected || n.Desc.Disabled != c.disabled {
				t.Errorf("class %v, selected %v, disabled %v; want %v, %v, %v",
					n.Desc.Class, n.Desc.Selected, n.Desc.Disabled, c.class, c.selected, c.disabled)
			}
		})
	}
}

func TestToggleSemantics(t *testing.T) {
	for _, on := range []bool{true, false} {
		sw := byClass(semanticNodes(t, Toggle(on), image.Pt(800, 600)), semantic.Switch)
		if len(sw) != 1 || sw[0].Desc.Selected != on {
			t.Errorf("Toggle(%v): %d switches, want 1 with selected %v", on, len(sw), on)
		}
	}
}

// An Input is an editor area, holding Gio's own editor node, that says
// whether the Input is disabled.
func TestInputSemantics(t *testing.T) {
	for _, disabled := range []bool{true, false} {
		in := Input().Placeholder("Name")
		if disabled {
			in = in.Disabled()
		}
		ed := byClass(semanticNodes(t, in, image.Pt(800, 600)), semantic.Editor)
		if len(ed) != 2 || ed[1].ParentID != ed[0].ID {
			t.Fatalf("%d editor nodes, want an outer one holding Gio's", len(ed))
		}
		if ed[0].Desc.Disabled != disabled {
			t.Errorf("Input disabled=%v reports disabled=%v", disabled, ed[0].Desc.Disabled)
		}
	}
}
