package widget

import (
	"image"
	"strconv"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

func gridContext(ops *op.Ops) layout.Context {
	ops.Reset()
	return layout.Context{
		Ops:         ops,
		Now:         time.Now(),
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(1200, 760)), // header 40 + 20 rows of 36
	}
}

func testGrid(rows int) *DataGrid {
	dg := NewDataGrid(
		Column{Header: "ID"}, Column{Header: "Name"}, Column{Header: "Email"},
		Column{Header: "Role"}, Column{Header: "Status"}, Column{Header: "Score"},
	)
	data := make([][]string, rows)
	for i := range data {
		n := strconv.Itoa(i)
		data[i] = []string{n, "User " + n, "user" + n + "@example.com", "Member", "Active", strconv.Itoa(i % 100)}
	}
	return dg.WithRows(data)
}

func TestDataGridScrollToRow(t *testing.T) {
	th := theme.FluentLight()
	var ops op.Ops
	dg := testGrid(10000)

	dg.Layout(gridContext(&ops), th)
	if first, count := dg.VisibleRows(); first != 0 || count != 20 {
		t.Fatalf("initial VisibleRows = (%d, %d), want (0, 20)", first, count)
	}

	dg.ScrollToRow(5000)
	if got := dg.FirstVisibleRow(); got != 5000 {
		t.Fatalf("FirstVisibleRow right after ScrollToRow = %d, want 5000", got)
	}
	dg.Layout(gridContext(&ops), th)
	if first, count := dg.VisibleRows(); first != 5000 || count != 20 {
		t.Fatalf("VisibleRows after ScrollToRow(5000) = (%d, %d), want (5000, 20)", first, count)
	}

	// Out-of-range targets are clamped; the list then shows the last page.
	dg.ScrollToRow(1 << 30)
	dg.Layout(gridContext(&ops), th)
	if first, count := dg.VisibleRows(); first+count != 10000 {
		t.Fatalf("VisibleRows after scrolling past the end = (%d, %d), want the last rows", first, count)
	}
	dg.ScrollToRow(-5)
	dg.Layout(gridContext(&ops), th)
	if got := dg.FirstVisibleRow(); got != 0 {
		t.Fatalf("FirstVisibleRow after ScrollToRow(-5) = %d, want 0", got)
	}
}

// Click state must follow the viewport, not the row count.
func TestDataGridRowStateIsViewportSized(t *testing.T) {
	th := theme.FluentLight()
	var ops op.Ops
	dg := testGrid(100000)

	for _, row := range []int{0, 40000, 99990, 7} {
		dg.ScrollToRow(row)
		dg.Layout(gridContext(&ops), th)
		_, count := dg.VisibleRows()
		// The list may lay out a row or two beyond the viewport edge.
		if got := len(dg.rowClicks); got < count || got > count+2 {
			t.Fatalf("after ScrollToRow(%d): %d row states for %d visible rows", row, got, count)
		}
	}
}

// BenchmarkDataGridScroll lays out a 10,000-row grid, moving one row per
// frame, as the uibench grid scene does.
func BenchmarkDataGridScroll(b *testing.B) {
	th := theme.FluentLight()
	var ops op.Ops
	dg := testGrid(10000)
	for i := 0; i < 200; i++ { // warm the text cache
		dg.list.Position.First = i
		dg.Layout(gridContext(&ops), th)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dg.list.Position.First = i % 9000
		dg.list.Position.Offset = 0
		dg.Layout(gridContext(&ops), th)
	}
}

// BenchmarkDataGridFirstLayout is the cost of the first frame of a large
// grid, where per-row state used to be created for every row.
func BenchmarkDataGridFirstLayout(b *testing.B) {
	th := theme.FluentLight()
	var ops op.Ops
	data := testGrid(100000).Rows
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		dg := NewDataGrid(Column{Header: "ID"}, Column{Header: "Name"}, Column{Header: "Email"},
			Column{Header: "Role"}, Column{Header: "Status"}, Column{Header: "Score"}).WithRows(data)
		dg.Layout(gridContext(&ops), th)
	}
}
