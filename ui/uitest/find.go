package uitest

import (
	"fmt"
	"image"
	"strings"

	"gioui.org/io/input"
	"gioui.org/io/semantic"
)

// Role is what kind of control a Node is.
type Role int

// The roles a Node can have: the kind of control, or RoleOther for text in
// no control and for controls of other kinds (a Slider).
const (
	RoleOther Role = iota
	RoleButton
	RoleCheckBox
	RoleEditor
	RoleRadioButton
	RoleSwitch
)

// String returns the role's name, as failure messages show it: "Button",
// "CheckBox", "Editor", "RadioButton", "Switch" or "Other".
func (r Role) String() string {
	switch r {
	case RoleButton:
		return "Button"
	case RoleCheckBox:
		return "CheckBox"
	case RoleEditor:
		return "Editor"
	case RoleRadioButton:
		return "RadioButton"
	case RoleSwitch:
		return "Switch"
	}
	return "Other"
}

func roleOf(c semantic.ClassOp) Role {
	switch c {
	case semantic.Button:
		return RoleButton
	case semantic.CheckBox:
		return RoleCheckBox
	case semantic.Editor:
		return RoleEditor
	case semantic.RadioButton:
		return RoleRadioButton
	case semantic.Switch:
		return RoleSwitch
	}
	return RoleOther
}

// Node is something on screen that a label leads to: the control around
// the labelled text (a button, checkbox, editor, ...) or, for text in no
// control, the text itself.
type Node struct {
	Label string
	Role  Role
	// Selected is true for a checked CheckBox or RadioButton, a Switch
	// that is on, and the current tab, item or row.
	Selected bool
	Disabled bool
	// Bounds is the part of the node that shows in the window, in dp:
	// cut by the scroll areas and controls around it. For text in no
	// control it starts where the text starts but spans the space the
	// text was given; in a Scroll that runs to the end of the content, so
	// text scrolled past the top can still count as on screen. Check
	// controls, or text in a ScrollList, when scrolling matters.
	Bounds image.Rectangle
}

func (n Node) String() string {
	s := fmt.Sprintf("%q (%v", n.Label, n.Role)
	if n.Selected {
		s += ", on"
	}
	if n.Disabled {
		s += ", disabled"
	}
	return s + ")"
}

// match is a label found on screen: the Node, whether it is a control,
// and the point an action aims at.
type match struct {
	node    Node
	control bool
	id      input.SemanticID
	point   image.Point
}

// textInset is how far inside a bare text's top-left corner actions aim:
// within its first line, whatever its size.
const textInset = 4

// matches returns the labels on screen, in tree order, one per control
// (an Input's placeholder and its editor are one match). With label "",
// it returns every label.
func (a *App) matches(label string) []match {
	nodes := a.router.AppendSemantics(nil)
	byID := make(map[input.SemanticID]input.SemanticNode, len(nodes))
	for _, n := range nodes {
		byID[n.ID] = n
	}
	window := image.Rectangle{Max: a.cfg.size}
	var out []match
	seen := map[input.SemanticID]bool{}
	for _, n := range nodes {
		if n.Desc.Label == "" || (label != "" && n.Desc.Label != label) {
			continue
		}
		// The control is the nearest node at or above the label that says
		// what it is (button, checkbox, editor, ...). A click gesture alone
		// does not make one: scroll and drag areas take presses too. A
		// labelled area that takes input itself (a Slider) is its own
		// control.
		at, control := n, n.Desc.Gestures != 0
		for c, ok := n, true; ok; c, ok = byID[c.ParentID] {
			if c.Desc.Class != semantic.Unknown {
				at, control = c, true
				break
			}
		}
		// A label put around a control (Style(control).Label) names the
		// one control inside it.
		if !control {
			if c, ok := soleControlIn(n.ID, nodes, byID); ok {
				at, control = c, true
			}
		}
		if seen[at.ID] {
			continue
		}
		// What shows of a node is what every area around it lets through:
		// a scroll area or a clipped box hides the rest, and Gio's bounds
		// are not cut by them.
		bounds := at.Desc.Bounds.Intersect(window)
		for p, ok := byID[at.ParentID]; ok; p, ok = byID[p.ParentID] {
			bounds = bounds.Intersect(p.Desc.Bounds)
		}
		if bounds.Empty() {
			continue // hidden: outside the window or clipped away
		}
		point := bounds.Min.Add(image.Pt(textInset, textInset))
		if control {
			point = bounds.Min.Add(bounds.Max).Div(2)
		}
		if !point.In(window) {
			continue
		}
		seen[at.ID] = true
		out = append(out, match{
			node: Node{
				Label:    n.Desc.Label,
				Role:     roleOf(at.Desc.Class),
				Selected: at.Desc.Selected,
				Disabled: at.Desc.Disabled,
				Bounds:   bounds,
			},
			control: control,
			id:      at.ID,
			point:   point,
		})
	}
	// A caption beside a control with the same label (a Text next to a
	// labelled Toggle) is not something to act on: the control is the
	// match.
	if label != "" {
		var controls []match
		for _, m := range out {
			if m.control {
				controls = append(controls, m)
			}
		}
		if len(controls) > 0 {
			return controls
		}
	}
	return out
}

// soleControlIn returns the node's one descendant that is a control (has
// a semantic class), if it has exactly one.
func soleControlIn(id input.SemanticID, nodes []input.SemanticNode, byID map[input.SemanticID]input.SemanticNode) (input.SemanticNode, bool) {
	var found input.SemanticNode
	n := 0
	for _, c := range nodes {
		if c.ID == id || c.Desc.Class == semantic.Unknown {
			continue
		}
		for p, ok := byID[c.ParentID]; ok; p, ok = byID[p.ParentID] {
			if p.ID == id {
				found = c
				n++
				break
			}
		}
	}
	return found, n == 1
}

// screen lists what is on screen, for failure messages.
func (a *App) screen() string {
	all := a.matches("")
	if len(all) == 0 {
		return "nothing"
	}
	parts := make([]string, len(all))
	for i, m := range all {
		parts[i] = m.node.String()
	}
	return strings.Join(parts, ", ")
}

// find returns the one match for label, failing the test otherwise.
func (a *App) find(label string) match {
	a.tb.Helper()
	a.settle()
	ms := a.matches(label)
	switch len(ms) {
	case 1:
		return ms[0]
	case 0:
		a.tb.Fatalf("uitest: no %q on screen; found %s", label, a.screen())
	default:
		parts := make([]string, len(ms))
		for i, m := range ms {
			parts[i] = fmt.Sprintf("%v at %v", m.node, m.node.Bounds.Min)
		}
		a.tb.Fatalf("uitest: %d matches for %q on screen: %s; to act on one, take its Bounds from FindAll and use ClickAt",
			len(ms), label, strings.Join(parts, ", "))
	}
	return match{}
}

// Find returns the one Node on screen with this label, failing the test
// if there is none or more than one. Like every lookup, it first runs
// the frames that changes made since the last action ask for, so it sees
// them; it does not move time.
func (a *App) Find(label string) Node {
	a.tb.Helper()
	return a.find(label).node
}

// FindAll returns every Node on screen with this label.
func (a *App) FindAll(label string) []Node {
	a.tb.Helper()
	a.settle()
	ms := a.matches(label)
	out := make([]Node, len(ms))
	for i, m := range ms {
		out[i] = m.node
	}
	return out
}

// Has reports whether a Node with this label is on screen.
func (a *App) Has(label string) bool {
	a.tb.Helper()
	a.settle()
	return len(a.matches(label)) > 0
}
