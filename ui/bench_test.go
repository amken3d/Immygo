package ui

import (
	"image"
	"image/color"
	"strconv"
	"testing"
	"time"

	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/unit"

	"github.com/amken3d/immygo/theme"
)

// These benchmarks measure the Go-side cost of one frame — building the
// view tree and laying it out into an op list — without a window or GPU.
// They mirror the uibench scenes: "churn" is a grid of small coloured text
// cells whose content changes every frame, "dashboard" is a typical
// card/stat/table screen.
//
//	go test ./ui -run '^$' -bench . -benchmem
//	go test ./ui -run '^$' -bench Churn -cpuprofile cpu.out -memprofile mem.out

const (
	benchRows = 30
	benchCols = 40 // 30 x 40 = 1,200 cells
)

func benchContext(ops *op.Ops, now time.Time) layout.Context {
	ops.Reset()
	return layout.Context{
		Ops:         ops,
		Now:         now,
		Metric:      unit.Metric{PxPerDp: 1, PxPerSp: 1},
		Constraints: layout.Exact(image.Pt(1600, 900)),
	}
}

var benchPalette = [...]color.NRGBA{
	{R: 0x1E, G: 0x88, B: 0xE5, A: 0xFF},
	{R: 0x43, G: 0xA0, B: 0x47, A: 0xFF},
	{R: 0xFB, G: 0x8C, B: 0x00, A: 0xFF},
	{R: 0xE5, G: 0x39, B: 0x35, A: 0xFF},
	{R: 0x8E, G: 0x24, B: 0xAA, A: 0xFF},
}

// Two-digit labels, pre-rendered so the benchmark measures the framework
// rather than strconv.
var benchLabels = func() [100]string {
	var l [100]string
	for i := range l {
		l[i] = strconv.Itoa(i + 100)[1:]
	}
	return l
}()

// churnTree builds the 1,200-cell grid for the given frame number. Every
// cell's text and colours depend on the frame, as in the uibench scene.
func churnTree(frame int) View {
	white := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	rows := make([]View, benchRows)
	for r := 0; r < benchRows; r++ {
		cells := make([]View, benchCols)
		for c := 0; c < benchCols; c++ {
			n := r*benchCols + c + frame
			cells[c] = Text(benchLabels[n%100]).Small().Color(white).
				Width(28).Height(18).
				Background(benchPalette[n%len(benchPalette)])
		}
		rows[r] = HStack(cells...).Spacing(2)
	}
	return VStack(rows...).Spacing(2)
}

// dashboardTree builds a representative dashboard: header, stat cards,
// progress rows and a 40-row table of text.
func dashboardTree(frame int) View {
	stat := func(label string, v int) View {
		return Card(VStack(
			Text(label).Caption(),
			Text(strconv.Itoa(v)).Headline(),
			Text("vs last week").Small(),
		).Spacing(4)).Width(220)
	}
	stats := HStack(
		stat("Requests", 12000+frame),
		stat("Errors", 37+frame%5),
		stat("Latency ms", 180+frame%20),
		stat("Users", 940+frame%7),
	).Spacing(16)

	bars := make([]View, 8)
	for i := range bars {
		bars[i] = HStack(
			Text("Service "+benchLabels[i]).Width(120),
			Flex(1, Progress(float32((frame+i*13)%100)/100)),
			Text(benchLabels[(frame+i*13)%100]+"%").Width(48),
		).Spacing(12)
	}

	table := make([]View, 40)
	for r := range table {
		table[r] = HStack(
			Text("job-"+benchLabels[r]).Width(160),
			Text("worker-"+benchLabels[(r*7)%100]).Width(160),
			Text(benchLabels[(frame+r)%100]+" ms").Width(100),
			Text("ok").Small().Color(benchPalette[1]).Width(60),
		).Spacing(8).Padding(4)
	}

	return VStack(
		HStack(Text("Operations").Title(), Spacer(), Button("Refresh"), Button("Export").Outline()).Spacing(8),
		stats,
		Card(VStack(bars...).Spacing(8)),
		Card(VStack(table...).Spacing(0)),
	).Spacing(16).Padding(24)
}

func benchScene(b *testing.B, tree func(frame int) View) {
	th := theme.FluentLight()
	var ops op.Ops
	now := time.Now()
	// Warm the text shaper cache so steady-state frames are measured.
	for i := 0; i < 100; i++ {
		tree(i).layout(benchContext(&ops, now), th)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		now = now.Add(16 * time.Millisecond)
		tree(i).layout(benchContext(&ops, now), th)
	}
}

// BenchmarkChurnFrame is one full frame of the churn scene: build + layout.
func BenchmarkChurnFrame(b *testing.B) { benchScene(b, churnTree) }

// BenchmarkChurnBuild is only the tree construction half of a churn frame.
func BenchmarkChurnBuild(b *testing.B) {
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = churnTree(i)
	}
}

// BenchmarkChurnLayout lays out an already-built churn tree, isolating the
// layout half of a frame.
func BenchmarkChurnLayout(b *testing.B) {
	tree := churnTree(0)
	benchScene(b, func(int) View { return tree })
}

// BenchmarkChurnFrameManyStrings is the churn scene with far more distinct
// strings than Gio's text caches hold (1,000 entries each): every cell shows
// a different 4-digit number that changes each frame. It measures the cost
// of falling off those caches, where each label is re-shaped and its glyph
// outlines rebuilt every frame.
func BenchmarkChurnFrameManyStrings(b *testing.B) {
	white := color.NRGBA{R: 0xFF, G: 0xFF, B: 0xFF, A: 0xFF}
	var labels [10000]string
	for i := range labels {
		labels[i] = strconv.Itoa(i + 10000)[1:]
	}
	benchScene(b, func(frame int) View {
		rows := make([]View, benchRows)
		for r := 0; r < benchRows; r++ {
			cells := make([]View, benchCols)
			for c := 0; c < benchCols; c++ {
				n := r*benchCols + c
				cells[c] = Text(labels[(n*7+frame*1201)%len(labels)]).Small().Color(white).
					Width(28).Height(18).
					Background(benchPalette[n%len(benchPalette)])
			}
			rows[r] = HStack(cells...).Spacing(2)
		}
		return VStack(rows...).Spacing(2)
	})
}

// BenchmarkDashboardFrame is one full frame of the dashboard scene.
func BenchmarkDashboardFrame(b *testing.B) { benchScene(b, dashboardTree) }
