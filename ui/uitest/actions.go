package uitest

import (
	"image"
	"time"

	"gioui.org/f32"
	"gioui.org/io/event"
	"gioui.org/io/key"
	"gioui.org/io/pointer"
)

// need is what an action needs its target to be.
type need int

const (
	anyNode need = iota // something on screen
	control             // a button, checkbox, switch, editor, ...
	editor              // a text input
)

// target finds the one match for label and checks that an action can act
// on it, failing the test otherwise.
func (a *App) target(label string, n need) match {
	a.tb.Helper()
	m := a.find(label)
	switch {
	case m.node.Disabled:
		a.tb.Fatalf("uitest: %q is disabled", label)
	case n == editor && m.node.Role != RoleEditor:
		a.tb.Fatalf("uitest: %q is not a text input", label)
	case n == control && !m.control:
		a.tb.Fatalf("uitest: %q is not clickable", label)
	}
	return m
}

// send queues events and runs a frame, so each reaches the handlers the
// last frame registered, as in a window.
func (a *App) send(events ...event.Event) {
	a.router.Queue(events...)
	a.frame()
}

func (a *App) pointer(kind pointer.Kind, at f32.Point, buttons pointer.Buttons) pointer.Event {
	return pointer.Event{
		Kind:     kind,
		Source:   pointer.Mouse,
		Position: at,
		Buttons:  buttons,
		Time:     a.now.Sub(a.cfg.start) + time.Duration(a.clicks)*clickGap,
	}
}

// clickGap separates the pointer times of successive clicks, so Gio does
// not take two Clicks for a double click. It moves only the time events
// carry, not the frame clock.
const clickGap = time.Second

func fpt(p image.Point) f32.Point { return f32.Pt(float32(p.X), float32(p.Y)) }

// click presses and releases button at p.
func (a *App) click(p image.Point, button pointer.Buttons) {
	a.clicks++
	at := fpt(p)
	a.send(a.pointer(pointer.Move, at, 0))
	a.send(a.pointer(pointer.Press, at, button))
	a.send(a.pointer(pointer.Release, at, 0))
}

// Click clicks the control labelled label with the primary button.
func (a *App) Click(label string) {
	a.tb.Helper()
	m := a.target(label, control)
	a.click(m.point, pointer.ButtonPrimary)
	a.settle()
}

// RightClick clicks what is labelled label with the secondary button, as
// a context menu expects.
func (a *App) RightClick(label string) {
	a.tb.Helper()
	m := a.target(label, anyNode)
	a.click(m.point, pointer.ButtonSecondary)
	a.settle()
}

// Hover moves the pointer over what is labelled label and leaves it there.
func (a *App) Hover(label string) {
	a.tb.Helper()
	m := a.target(label, anyNode)
	a.send(a.pointer(pointer.Move, fpt(m.point), 0))
	a.settle()
}

// ClickAt clicks the primary button at x, y in the window, in dp, for
// things with no label.
func (a *App) ClickAt(x, y int) {
	a.tb.Helper()
	a.settle()
	a.click(image.Pt(x, y), pointer.ButtonPrimary)
	a.settle()
}

// Scroll scrolls whatever scrolls under what is labelled label by dx, dy
// dp; positive dy scrolls down, showing what is below.
func (a *App) Scroll(label string, dx, dy int) {
	a.tb.Helper()
	m := a.target(label, anyNode)
	at := fpt(m.point)
	a.send(a.pointer(pointer.Move, at, 0))
	e := a.pointer(pointer.Scroll, at, 0)
	e.Scroll = f32.Pt(float32(dx), float32(dy))
	a.send(e)
	a.settle()
}

// dragSteps is how many moves Drag makes between press and release.
const dragSteps = 4

// Drag presses the primary button on what is labelled label, moves the
// pointer by dx, dy dp in steps, and releases it.
func (a *App) Drag(label string, dx, dy int) {
	a.tb.Helper()
	m := a.target(label, anyNode)
	from := fpt(m.point)
	a.send(a.pointer(pointer.Move, from, 0))
	a.send(a.pointer(pointer.Press, from, pointer.ButtonPrimary))
	for i := 1; i <= dragSteps; i++ {
		f := float32(i) / dragSteps
		at := from.Add(f32.Pt(float32(dx)*f, float32(dy)*f))
		// A move with the button held: the router makes it a drag.
		a.send(a.pointer(pointer.Move, at, pointer.ButtonPrimary))
	}
	a.send(a.pointer(pointer.Release, from.Add(f32.Pt(float32(dx), float32(dy))), 0))
	a.settle()
}

// key presses and releases one key.
func (a *App) key(name key.Name, mods key.Modifiers) {
	a.send(key.Event{Name: name, Modifiers: mods, State: key.Press})
	a.send(key.Event{Name: name, Modifiers: mods, State: key.Release})
}

// Press presses and releases a key, with modifiers held, in the widget
// that has the keyboard focus (the last input clicked or typed into).
// Key names are gioui.org/io/key's: key.NameReturn, key.NameTab,
// key.NameEscape, key.NameDownArrow, ...
func (a *App) Press(name key.Name, mods ...key.Modifiers) {
	a.tb.Helper()
	a.settle()
	var m key.Modifiers
	for _, x := range mods {
		m |= x
	}
	a.key(name, m)
	a.settle()
}

// focusEnd clicks the text input labelled label and puts the caret at
// the end of its text.
func (a *App) focusEnd(label string) {
	a.tb.Helper()
	m := a.target(label, editor)
	a.click(m.point, pointer.ButtonPrimary)
	a.settle()
	a.key(key.NameEnd, key.ModShortcut)
	a.settle()
}

// Type types text at the end of what the text input labelled label
// holds, wherever its caret was.
func (a *App) Type(label, text string) {
	a.tb.Helper()
	a.focusEnd(label)
	caret := a.router.EditorState().Selection.Range
	a.send(key.EditEvent{Range: key.Range{Start: caret.End, End: caret.End}, Text: text})
	a.settle()
}

// Clear deletes all the text in the text input labelled label.
func (a *App) Clear(label string) {
	a.tb.Helper()
	a.focusEnd(label)
	a.key("A", key.ModShortcut)
	a.key(key.NameDeleteBackward, 0)
	a.settle()
}
