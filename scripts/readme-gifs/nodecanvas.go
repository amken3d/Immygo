package main

import (
	"fmt"
	"time"

	"gioui.org/f32"

	"github.com/amken3d/immygo/theme"
	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/widget"
)

// nodeCanvasScene is a small flow graph on the node canvas, with the node
// palette and port legend from examples/node-canvas.
func nodeCanvasScene() (func() ui.View, func() *theme.Theme, func(*recorder)) {
	catalog := widget.NewCatalog().
		Register(widget.NodeDef{
			Type: "http.GET", Title: "HTTP Request",
			Inputs:  []widget.Port{{Name: "url", Type: "string"}},
			Outputs: []widget.Port{{Name: "body", Type: "bytes"}, {Name: "status", Type: "int"}},
		}).
		Register(widget.NodeDef{
			Type: "json.parse", Title: "Parse JSON",
			Inputs:  []widget.Port{{Name: "input", Type: "bytes"}},
			Outputs: []widget.Port{{Name: "object", Type: "json"}},
		}).
		Register(widget.NodeDef{
			Type: "log", Title: "Log",
			Inputs: []widget.Port{{Name: "msg"}},
		}).
		Register(widget.NodeDef{
			Type: "db.put", Title: "Store DB",
			Inputs:  []widget.Port{{Name: "data", Type: "json"}},
			Outputs: []widget.Port{{Name: "ok", Type: "bool"}},
		}).
		Register(widget.NodeDef{
			Type: "audio.volume", Title: "Volume",
			Outputs: []widget.Port{{Name: "level", Type: "int"}},
			MakeBody: func() widget.NodeBody {
				slider := ui.Slider(0, 100, 30)
				return ui.NodeBody(func() ui.View {
					return ui.VStack(
						ui.Text(fmt.Sprintf("Level: %.0f", slider.Value())).Small(),
						slider,
					).Spacing(ui.SpaceXS)
				})
			},
		}).
		Register(widget.NodeDef{
			Type: "ui.theme", Title: "Notify",
			Inputs:  []widget.Port{{Name: "trigger", Type: "bool"}},
			Outputs: []widget.Port{{Name: "sent", Type: "bool"}},
			MakeBody: func() widget.NodeBody {
				toggle := ui.Toggle(false)
				return ui.NodeBody(func() ui.View {
					label := "Muted"
					if toggle.Value() {
						label = "On"
					}
					return ui.HStack(ui.Text(label).Small(), ui.Spacer(), toggle)
				})
			},
		}).
		RegisterPortColor("string", ui.RGB(0x4C, 0xAF, 0x50)).
		RegisterPortColor("int", ui.RGB(0xFF, 0x98, 0x00)).
		RegisterPortColor("bytes", ui.RGB(0x9C, 0x27, 0xB0)).
		RegisterPortColor("json", ui.RGB(0xE9, 0x1E, 0x63)).
		RegisterPortColor("bool", ui.RGB(0x00, 0xBC, 0xD4))

	graph := &widget.Graph{}
	add := func(typ string, x, y float32) widget.NodeID {
		n, _ := catalog.NewNode(typ, x, y)
		graph.Nodes = append(graph.Nodes, n)
		return n.ID
	}
	httpID := add("http.GET", 20, 90)
	parseID := add("json.parse", 230, 40)
	logID := add("log", 230, 250)
	add("db.put", 440, 70)
	add("ui.theme", 650, 150)
	add("audio.volume", 20, 290)
	graph.Edges = []widget.Edge{
		{From: httpID, FromPort: 0, To: parseID, ToPort: 0},
		{From: httpID, FromPort: 1, To: logID, ToPort: 0},
	}

	canvas := ui.Canvas(graph).WithCatalog(catalog)
	palette := ui.NodePalette(catalog, func(typ string) {
		if n, ok := catalog.NewNode(typ, 300, 380); ok {
			graph.Nodes = append(graph.Nodes, n)
		}
	})
	legend := ui.PortLegend(catalog)
	th := theme.FluentDark()

	build := func() ui.View {
		sidebar := ui.VStack(
			palette,
			ui.Divider(),
			legend,
		).Spacing(ui.SpaceSm).Padding(ui.SpaceSm).Width(170)
		return ui.HStack(sidebar, ui.Flex(1, canvas)).Spacing(0)
	}

	script := func(r *recorder) {
		ms := func(n int) time.Duration { return time.Duration(n) * time.Millisecond }
		// Screen positions in dp. The canvas starts right of the 170dp
		// sidebar; nodes are 180dp wide, a node's first port row is 43dp
		// below its top, and inputs sit on its left edge, outputs on its
		// right.
		node := func(x, y float32) f32.Point { return at(170+x, y) }
		in := func(x, y float32) f32.Point { return node(x, y+43) }
		out := func(x, y float32) f32.Point { return node(x+180, y+43) }

		r.cursor = at(640, 400)
		r.wait(ms(600))

		// Move the Log node; its wire follows.
		r.moveTo(node(230+50, 250+16), ms(600))
		r.drag(node(230+80, 330+16), ms(700))
		r.wait(ms(250))

		// Wire Parse JSON's object output to Store DB's data input.
		r.moveTo(out(230, 40), ms(600))
		r.drag(in(440, 70), ms(600))
		r.wait(ms(250))

		// Wire Store DB's ok output to Notify's trigger.
		r.moveTo(out(440, 70), ms(500))
		r.drag(in(650, 150), ms(600))
		r.wait(ms(250))

		// Flip the toggle inside the Notify node.
		r.click(node(650+146, 150+73), ms(550))
		r.wait(ms(300))

		// Drag the slider inside the Volume node from 30 towards 100.
		r.moveTo(node(20+61, 290+95), ms(700))
		r.drag(node(20+145, 290+95), ms(700))
		r.wait(ms(800))
	}
	return build, func() *theme.Theme { return th }, script
}
