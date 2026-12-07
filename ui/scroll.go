package ui

import (
	"image"
	"image/color"

	"gioui.org/layout"
	"gioui.org/unit"
	giowidget "gioui.org/widget"

	"github.com/amken3d/immygo/theme"
)

// ScrollView wraps content in a scrollable container.
type scrollView struct {
	child View
	axis  layout.Axis
	list  giowidget.List // the position of a view made once, or with no frame clock
	site  uintptr        // where the view was made; keys its scroll position
	made  uint64         // see madeThisFrame
}

// scrollState returns the list that keeps the scroll position of the view
// made at site: a view made anew in every build keeps its position by call
// site; one made once (made is from an earlier frame), and any view when
// there is no frame clock, keeps it in own.
func scrollState(gtx layout.Context, site uintptr, made uint64, own *giowidget.List, axis layout.Axis) *giowidget.List {
	l := own
	if madeThisFrame(made) {
		if kept := scrollStates.get(gtx, site); kept != nil {
			l = kept
		}
	}
	l.Axis = axis
	return l
}

// Scroll creates a vertical scrollable container.
//
//	ui.Scroll(
//	    ui.VStack(
//	        ui.Text("Line 1"),
//	        ui.Text("Line 2"),
//	        // ... many items
//	    ),
//	)
func Scroll(child View) *scrollView {
	return &scrollView{child: child, axis: layout.Vertical, site: callSite(2), made: madeNow()}
}

// ScrollH creates a horizontal scrollable container.
func ScrollH(child View) *scrollView {
	return &scrollView{child: child, axis: layout.Horizontal, site: callSite(2), made: madeNow()}
}

// --- Modifier bridge ---

func (s *scrollView) Padding(dp unit.Dp) *Styled       { return Style(s).Padding(dp) }
func (s *scrollView) Background(c color.NRGBA) *Styled { return Style(s).Background(c) }
func (s *scrollView) Width(dp unit.Dp) *Styled         { return Style(s).Width(dp) }
func (s *scrollView) Height(dp unit.Dp) *Styled        { return Style(s).Height(dp) }

func (s *scrollView) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	// Use a single-element list to get scrolling behavior.
	return scrollState(gtx, s.site, s.made, &s.list, s.axis).Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
		// Allow the child to use its natural size on the scroll axis.
		if s.axis == layout.Vertical {
			gtx.Constraints.Max.Y = 1e6 // effectively unlimited
			gtx.Constraints.Min.Y = 0
		} else {
			gtx.Constraints.Max.X = 1e6
			gtx.Constraints.Min.X = 0
		}
		return s.child.layout(gtx, th)
	})
}

// ScrollPersistent creates a vertical scrollable container using the provided
// list widget. The list must be stored at package level (or otherwise persist
// across frames) so that scroll position is retained.
//
//	var myList widget.List
//	func init() { myList.Axis = layout.Vertical }
//	// in build func:
//	ui.ScrollPersistent(&myList, content)
func ScrollPersistent(list *giowidget.List, child View) ViewFunc {
	return func(gtx layout.Context, th *theme.Theme) layout.Dimensions {
		return list.Layout(gtx, 1, func(gtx layout.Context, _ int) layout.Dimensions {
			if list.Axis == layout.Vertical {
				gtx.Constraints.Max.Y = 1e6
				gtx.Constraints.Min.Y = 0
			} else {
				gtx.Constraints.Max.X = 1e6
				gtx.Constraints.Min.X = 0
			}
			return child.layout(gtx, th)
		})
	}
}

// ScrollList creates a scrollable list from a slice of views.
// Unlike Scroll(VStack(...)), this uses Gio's list widget for
// efficient rendering of many items (only visible items are laid out).
//
//	ui.ScrollList(items...)
func ScrollList(children ...View) *scrollListView {
	return &scrollListView{children: children, site: callSite(2), made: madeNow()}
}

type scrollListView struct {
	children []View
	spacing  unit.Dp
	list     giowidget.List // the position of a view made once, or with no frame clock
	site     uintptr        // where the view was made; keys its scroll position
	made     uint64         // see madeThisFrame
}

// Spacing sets the gap between items.
func (s *scrollListView) Spacing(dp unit.Dp) *scrollListView {
	s.spacing = dp
	return s
}

// --- Modifier bridge ---

func (s *scrollListView) Padding(dp unit.Dp) *Styled       { return Style(s).Padding(dp) }
func (s *scrollListView) Background(c color.NRGBA) *Styled { return Style(s).Background(c) }
func (s *scrollListView) Width(dp unit.Dp) *Styled         { return Style(s).Width(dp) }
func (s *scrollListView) Height(dp unit.Dp) *Styled        { return Style(s).Height(dp) }

func (s *scrollListView) layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	space := gtx.Dp(s.spacing)
	l := scrollState(gtx, s.site, s.made, &s.list, layout.Vertical)
	return l.Layout(gtx, len(s.children), func(gtx layout.Context, index int) layout.Dimensions {
		// Views made in an item keep their state per item: only the items
		// on screen are laid out, so numbering them across the list would
		// hand one item's state to another as the list scrolls.
		outer := scope
		scope = siteScope{list: l, item: index}
		dims := s.children[index].layout(gtx, th)
		scope = outer
		if space > 0 && index < len(s.children)-1 {
			dims.Size.Y += space
		}
		return layout.Dimensions{
			Size:     image.Point{X: dims.Size.X, Y: dims.Size.Y},
			Baseline: dims.Baseline,
		}
	})
}
