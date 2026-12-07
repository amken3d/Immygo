package widget

import (
	"fmt"
	"image"
	"image/color"
	"sort"

	"gioui.org/io/semantic"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	giowidget "gioui.org/widget"

	"github.com/amken3d/immygo/theme"
)

// SortDirection indicates the sort order.
type SortDirection int

const (
	SortNone SortDirection = iota
	SortAsc
	SortDesc
)

// Column defines a data grid column.
type Column struct {
	Header   string
	Width    unit.Dp // 0 = auto/equal share
	MinWidth unit.Dp
	Sortable bool
}

// DataGrid is a sortable, scrollable data table.
type DataGrid struct {
	Columns      []Column
	Rows         [][]string
	OnSort       func(col int, dir SortDirection)
	OnRowSelect  func(index int)
	SelectedRow  int
	SortColumn   int
	SortDir      SortDirection
	RowHeight    unit.Dp
	HeaderHeight unit.Dp
	Striped      bool

	// Empty renders below the header when there are no rows. If nil,
	// a default "No rows" placeholder is shown.
	Empty layout.Widget

	headerClicks []giowidget.Clickable
	// rowClicks holds click/hover state only for rows that are currently
	// laid out, so its size follows the viewport, not len(Rows).
	rowClicks map[int]*rowClick
	rowFrame  uint32 // layout generation, for pruning rowClicks
	list      giowidget.List
}

// rowClick is the gesture state of one laid-out row.
type rowClick struct {
	giowidget.Clickable
	frame uint32 // last layout generation that used this row
}

// WithEmpty sets a custom widget to render when the grid has no rows.
func (dg *DataGrid) WithEmpty(w layout.Widget) *DataGrid {
	dg.Empty = w
	return dg
}

// NewDataGrid creates a data grid with columns.
func NewDataGrid(columns ...Column) *DataGrid {
	dg := &DataGrid{
		Columns:      columns,
		SelectedRow:  -1,
		SortColumn:   -1,
		RowHeight:    36,
		HeaderHeight: 40,
		Striped:      true,
	}
	dg.headerClicks = make([]giowidget.Clickable, len(columns))
	dg.list.Axis = layout.Vertical
	return dg
}

// WithRows sets the data rows.
func (dg *DataGrid) WithRows(rows [][]string) *DataGrid {
	dg.Rows = rows
	return dg
}

// AddRow adds a single row.
func (dg *DataGrid) AddRow(cells ...string) *DataGrid {
	dg.Rows = append(dg.Rows, cells)
	return dg
}

// WithOnSort sets the sort callback.
func (dg *DataGrid) WithOnSort(fn func(col int, dir SortDirection)) *DataGrid {
	dg.OnSort = fn
	return dg
}

// WithOnRowSelect sets the row selection callback.
func (dg *DataGrid) WithOnRowSelect(fn func(int)) *DataGrid {
	dg.OnRowSelect = fn
	return dg
}

// WithStriped enables or disables alternating row colors.
func (dg *DataGrid) WithStriped(b bool) *DataGrid {
	dg.Striped = b
	return dg
}

// WithRowHeight sets the row height.
func (dg *DataGrid) WithRowHeight(h unit.Dp) *DataGrid {
	dg.RowHeight = h
	return dg
}

// ScrollToRow scrolls so that row i is the first visible row. Out-of-range
// values are clamped. It may be called before the grid is first laid out.
//
// When calling it from outside an event handler in a ui.Run app, use
// ui.DataGridView.ScrollToRow (which also requests a redraw) or follow it
// with ui.Invalidate.
func (dg *DataGrid) ScrollToRow(i int) {
	if i >= len(dg.Rows) {
		i = len(dg.Rows) - 1
	}
	if i < 0 {
		i = 0
	}
	dg.list.Position.First = i
	dg.list.Position.Offset = 0
	dg.list.Position.BeforeEnd = true
}

// ScrollPosition returns the first visible row and the pixel offset into
// it. Two equal positions show the same rows.
func (dg *DataGrid) ScrollPosition() (pos [2]int) {
	return [2]int{dg.list.Position.First, dg.list.Position.Offset}
}

// FirstVisibleRow returns the index of the first row in the viewport, as
// of the last layout (or the last ScrollToRow).
func (dg *DataGrid) FirstVisibleRow() int {
	return dg.list.Position.First
}

// VisibleRows returns the index of the first row in the viewport and the
// number of rows laid out in it, as of the last layout. count is 0 before
// the first layout.
func (dg *DataGrid) VisibleRows() (first, count int) {
	return dg.list.Position.First, dg.list.Position.Count
}

// rowClickFor returns the gesture state for a laid-out row, creating it on
// first use and marking it as used in this layout.
func (dg *DataGrid) rowClickFor(row int) *rowClick {
	rc := dg.rowClicks[row]
	if rc == nil {
		if dg.rowClicks == nil {
			dg.rowClicks = make(map[int]*rowClick)
		}
		rc = new(rowClick)
		dg.rowClicks[row] = rc
	}
	rc.frame = dg.rowFrame
	return rc
}

// SortBy sorts rows by column index using built-in string sort.
func (dg *DataGrid) SortBy(col int, dir SortDirection) {
	if col < 0 || col >= len(dg.Columns) {
		return
	}
	dg.SortColumn = col
	dg.SortDir = dir
	sort.SliceStable(dg.Rows, func(i, j int) bool {
		if col >= len(dg.Rows[i]) || col >= len(dg.Rows[j]) {
			return false
		}
		if dir == SortDesc {
			return dg.Rows[i][col] > dg.Rows[j][col]
		}
		return dg.Rows[i][col] < dg.Rows[j][col]
	})
}

// Layout renders the data grid.
func (dg *DataGrid) Layout(gtx layout.Context, th *theme.Theme) layout.Dimensions {
	totalWidth := gtx.Constraints.Max.X
	colWidths := dg.resolveColumnWidths(gtx, totalWidth)

	// Start a new layout generation; rows laid out below mark their click
	// state with it, and state for rows that scrolled away is dropped.
	dg.rowFrame++
	defer func() {
		for row, rc := range dg.rowClicks {
			if rc.frame != dg.rowFrame {
				delete(dg.rowClicks, row)
			}
		}
	}()

	headerH := gtx.Dp(dg.HeaderHeight)
	rowH := gtx.Dp(dg.RowHeight)

	headerWidget := func(gtx layout.Context) layout.Dimensions {
		size := image.Pt(totalWidth, headerH)

		// Header background
		fillRect(gtx, th.Palette.SurfaceVariant, size, 0)

		x := 0
		for i, col := range dg.Columns {
			w := colWidths[i]
			off := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)

			cellSize := image.Pt(w, headerH)

			// Sort indicator
			headerText := col.Header
			if dg.SortColumn == i {
				if dg.SortDir == SortAsc {
					headerText += " ▲"
				} else if dg.SortDir == SortDesc {
					headerText += " ▼"
				}
			}

			// Header click for sorting
			if col.Sortable {
				if dg.headerClicks[i].Clicked(gtx) {
					gtx.Execute(op.InvalidateCmd{})
					newDir := SortAsc
					if dg.SortColumn == i && dg.SortDir == SortAsc {
						newDir = SortDesc
					}
					dg.SortColumn = i
					dg.SortDir = newDir
					dg.SortBy(i, newDir)
					if dg.OnSort != nil {
						dg.OnSort(i, newDir)
					}
				}
			}

			// Header text; a sortable column's is drawn inside its
			// clickable, so it names the control in the semantic tree.
			drawHeader := func(gtx layout.Context) {
				textOff := op.Offset(image.Pt(gtx.Dp(8), (headerH-gtx.Dp(14))/2)).Push(gtx.Ops)
				NewLabel(headerText).WithStyle(LabelTitle).Layout(gtx, th)
				textOff.Pop()
			}
			if col.Sortable {
				clickArea := clip.Rect(image.Rectangle{Max: cellSize}).Push(gtx.Ops)
				dg.headerClicks[i].Layout(gtx, func(gtx layout.Context) layout.Dimensions {
					describe(gtx, semantic.Button, false, false)
					drawHeader(gtx)
					return layout.Dimensions{Size: cellSize}
				})
				clickArea.Pop()
			} else {
				drawHeader(gtx)
			}

			// Column separator
			sepX := w - 1
			sepOff := op.Offset(image.Pt(sepX, gtx.Dp(4))).Push(gtx.Ops)
			sepSize := image.Pt(1, headerH-gtx.Dp(8))
			paint.FillShape(gtx.Ops, th.Palette.Outline, clip.Rect(image.Rectangle{Max: sepSize}).Op())
			sepOff.Pop()

			off.Pop()
			x += w
		}

		// Bottom border
		borderOff := op.Offset(image.Pt(0, headerH-1)).Push(gtx.Ops)
		paint.FillShape(gtx.Ops, th.Palette.Outline, clip.Rect(image.Rectangle{Max: image.Pt(totalWidth, 1)}).Op())
		borderOff.Pop()

		return layout.Dimensions{Size: size}
	}

	rowsWidget := func(gtx layout.Context) layout.Dimensions {
		return dg.list.Layout(gtx, len(dg.Rows), func(gtx layout.Context, rowIdx int) layout.Dimensions {
			if rowIdx >= len(dg.Rows) {
				return layout.Dimensions{}
			}

			row := dg.Rows[rowIdx]
			size := image.Pt(totalWidth, rowH)
			click := dg.rowClickFor(rowIdx)

			// Click. Handled before drawing so the selection and hover
			// state used below are this frame's.
			if click.Clicked(gtx) {
				gtx.Execute(op.InvalidateCmd{})
				dg.SelectedRow = rowIdx
				if dg.OnRowSelect != nil {
					dg.OnRowSelect(rowIdx)
				}
			}

			// The row is drawn inside its clickable, so its cells lie in
			// the row's click area in the semantic tree.
			return click.Layout(gtx, func(gtx layout.Context) layout.Dimensions {
				describe(gtx, semantic.Button, rowIdx == dg.SelectedRow, false)
				// Row background
				var bg color.NRGBA
				if rowIdx == dg.SelectedRow {
					bg = theme.WithAlpha(th.Palette.Primary, 30)
				} else if dg.Striped && rowIdx%2 == 1 {
					bg = th.Palette.SurfaceVariant
				} else {
					bg = th.Palette.Surface
				}

				// Hover
				if click.Hovered() && rowIdx != dg.SelectedRow {
					bg = theme.WithAlpha(th.Palette.Primary, 15)
				}

				fillRect(gtx, bg, size, 0)

				// Cells
				x := 0
				for i := range dg.Columns {
					w := colWidths[i]
					off := op.Offset(image.Pt(x, 0)).Push(gtx.Ops)

					cellText := ""
					if i < len(row) {
						cellText = row[i]
					}

					textOff := op.Offset(image.Pt(gtx.Dp(8), (rowH-gtx.Dp(14))/2)).Push(gtx.Ops)
					lbl := NewLabel(cellText)
					lbl.Layout(gtx, th)
					textOff.Pop()

					off.Pop()
					x += w
				}

				// Row border
				borderOff := op.Offset(image.Pt(0, rowH-1)).Push(gtx.Ops)
				paint.FillShape(gtx.Ops, th.Palette.OutlineVariant, clip.Rect(image.Rectangle{Max: image.Pt(totalWidth, 1)}).Op())
				borderOff.Pop()

				return layout.Dimensions{Size: size}
			})
		})
	}

	// When empty, lay the placeholder out as a Rigid so it takes natural
	// height. Flexed(1) would claim all remaining vertical space — inside
	// an unbounded scroll viewport (Max.Y = 1e6) that pushes downstream
	// siblings off the canvas.
	if len(dg.Rows) == 0 {
		return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
			layout.Rigid(headerWidget),
			layout.Rigid(func(gtx layout.Context) layout.Dimensions {
				return layoutEmptyState(gtx, th, dg.Empty, "No rows")
			}),
		)
	}

	return layout.Flex{Axis: layout.Vertical}.Layout(gtx,
		layout.Rigid(headerWidget),
		layout.Flexed(1, rowsWidget),
	)
}

func (dg *DataGrid) resolveColumnWidths(gtx layout.Context, totalWidth int) []int {
	widths := make([]int, len(dg.Columns))
	fixedTotal := 0
	autoCount := 0

	for i, col := range dg.Columns {
		if col.Width > 0 {
			widths[i] = gtx.Dp(col.Width)
			fixedTotal += widths[i]
		} else {
			autoCount++
		}
	}

	remaining := totalWidth - fixedTotal
	if autoCount > 0 && remaining > 0 {
		share := remaining / autoCount
		for i, col := range dg.Columns {
			if col.Width == 0 {
				widths[i] = share
				if col.MinWidth > 0 {
					min := gtx.Dp(col.MinWidth)
					if widths[i] < min {
						widths[i] = min
					}
				}
			}
		}
	}

	return widths
}

// Ensure the unused import doesn't cause issues
var _ = fmt.Sprintf
