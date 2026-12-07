package widget

import (
	"gioui.org/io/semantic"
	"gioui.org/layout"
)

// describe tells Gio's semantic tree what a control is: its class
// (semantic.Button, CheckBox, RadioButton, Switch), whether it is selected
// (checked, on, or the current tab, item or row) and whether it is
// disabled. Call it first inside a Clickable.Layout callback, so it
// describes the clickable's area. Accessibility services and
// ui/uitest read it.
func describe(gtx layout.Context, class semantic.ClassOp, selected, disabled bool) {
	class.Add(gtx.Ops)
	semantic.SelectedOp(selected).Add(gtx.Ops)
	semantic.EnabledOp(!disabled).Add(gtx.Ops)
}
