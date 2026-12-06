package main

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
)

const (
	liveRows    = 100_000
	liveSamples = 600
)

var liveColors = []string{"0078d4", "107c10", "d83b01", "8764b8"}

// liveSignal is a deterministic test signal in [-1, 1].
func liveSignal(ch int, t float64) float32 {
	return float32(math.Sin(t*0.05*float64(ch+1))*0.6 + math.Sin(t*0.013*float64(ch+3))*0.4)
}

// liveDataScene is a telemetry dashboard: four traces scrolling at 60
// samples a second over a grid of 100,000 rows.
func liveDataScene() (func() ui.View, func() *theme.Theme, func(*recorder)) {
	rows := make([][]string, liveRows)
	for r := range rows {
		status := "OK"
		switch {
		case r%17 == 0:
			status = "FAULT"
		case r%5 == 0:
			status = "WARN"
		}
		rows[r] = []string{
			commas(r),
			fmt.Sprintf("axis-%d", r%7),
			fmt.Sprintf("%.3f mm", float64(r)*0.125),
			fmt.Sprintf("%.2f mm/s", float64(r%997)*0.5),
			fmt.Sprintf("%.1f A", float64(r%53)*0.1),
			status,
		}
	}
	grid := ui.DataGrid(
		ui.Col("ID"), ui.Col("Axis"), ui.Col("Position"),
		ui.Col("Velocity"), ui.Col("Current"), ui.Col("Status"),
	).Striped(true).Rows(rows)

	top := ui.Button("Top").Outline().OnClick(func() { grid.ScrollToRow(0) })
	mid := ui.Button("Row 50,000").Outline().OnClick(func() { grid.ScrollToRow(50_000) })
	end := ui.Button("End").Outline().OnClick(func() { grid.ScrollToRow(liveRows - 1) })

	start := time.Now()
	th := theme.FluentLight()

	chart := func(ch int, t float64) ui.View {
		return ui.Card(ui.VStack(
			ui.Text(fmt.Sprintf("Channel %d", ch+1)).Caption(),
			ui.Polyline(liveSamples, func(k int) (x, y float32) {
				v := liveSignal(ch, t-float64(liveSamples-1-k))
				return float32(k) / float32(liveSamples-1), 0.5 - 0.45*v
			}).Color(ui.Hex(liveColors[ch])).StrokeWidth(1.5).Height(64),
		).Spacing(4))
	}

	build := func() ui.View {
		t := time.Since(start).Seconds() * 60 // samples
		charts := make([]ui.View, len(liveColors))
		for ch := range charts {
			charts[ch] = ui.Flex(1, chart(ch, t))
		}
		first, n := grid.VisibleRows()
		status := fmt.Sprintf("Rows %s–%s of %s", commas(first+1), commas(min(first+n, liveRows)), commas(liveRows))
		return ui.VStack(
			ui.HStack(
				ui.Text("Live telemetry").Title(),
				ui.Spacer(),
				ui.Badge(commas(liveRows)+" rows"),
				ui.Badge(fmt.Sprintf("%d × %d samples", len(liveColors), liveSamples)).Secondary(),
			).Spacing(8).Center(),
			ui.HStack(charts...).Spacing(12),
			ui.Flex(1, grid),
			ui.HStack(ui.Text(status).Small(), ui.Spacer(), top, mid, end).Spacing(8).Center(),
		).Spacing(12).Padding(16)
	}

	script := func(r *recorder) {
		ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
		// The bottom bar's buttons sit 24dp above the window's bottom edge.
		bar := float32(r.cfg.size.Y) - 32
		r.cursor = at(520, 330)
		r.wait(ms(600))
		r.moveTo(at(470, 340), ms(300))
		r.scroll(2500, ms(1100))
		r.click(at(811, bar), ms(500)) // Row 50,000
		r.wait(ms(300))
		r.moveTo(at(470, 360), ms(400))
		r.scroll(2000, ms(800))
		r.click(at(904, bar), ms(500)) // End
		r.wait(ms(300))
		r.click(at(470, 410), ms(450)) // select a row
		r.wait(ms(300))
		r.click(at(709, bar), ms(500)) // Top
		r.wait(ms(500))
	}
	return build, func() *theme.Theme { return th }, script
}

// commas formats n with thousands separators.
func commas(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
