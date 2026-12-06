// Package nodecanvas is the node-canvas example's app, as a package so that
// other programs (the immygo.app demo bundle) can run it. main.go runs it.
package nodecanvas

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/amken3d/immygo/ui"
	"github.com/amken3d/immygo/widget"
)

const savePath = "graph.json"

// Main runs the example. It blocks until the window closes.
func Main() {
	// Catalog: register the node types used in the demo. MakeBody
	// closures run when a new instance is added — each instance gets
	// its own widget state.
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
			Inputs: []widget.Port{{Name: "msg"}}, // any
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
				slider := ui.Slider(0, 100, 50)
				return ui.NodeBody(func() ui.View {
					return ui.VStack(
						ui.Text(fmt.Sprintf("Level: %.0f", slider.Value())).Small(),
						slider,
					).Spacing(ui.SpaceXS)
				})
			},
		}).
		Register(widget.NodeDef{
			Type: "ui.theme", Title: "Theme",
			Inputs:  []widget.Port{{Name: "trigger", Type: "bool"}},
			Outputs: []widget.Port{{Name: "applied", Type: "bool"}},
			MakeBody: func() widget.NodeBody {
				toggle := ui.Toggle(false)
				return ui.NodeBody(func() ui.View {
					label := "Light"
					if toggle.Value() {
						label = "Dark"
					}
					return ui.VStack(
						ui.HStack(
							ui.Text(label).Small(),
							ui.Spacer(),
							toggle,
						),
					).Spacing(ui.SpaceXS)
				})
			},
		}).
		// Per-type colors for ports + wires.
		RegisterPortColor("string", ui.RGB(0x4C, 0xAF, 0x50)). // green
		RegisterPortColor("int", ui.RGB(0xFF, 0x98, 0x00)).    // orange
		RegisterPortColor("bytes", ui.RGB(0x9C, 0x27, 0xB0)).  // purple
		RegisterPortColor("json", ui.RGB(0xE9, 0x1E, 0x63)).   // pink
		RegisterPortColor("bool", ui.RGB(0x00, 0xBC, 0xD4))    // cyan

	// Seed graph: build a starter flow by instantiating from the catalog.
	graph := &widget.Graph{}
	add := func(typ string, x, y float32) widget.NodeID {
		n, _ := catalog.NewNode(typ, x, y)
		graph.Nodes = append(graph.Nodes, n)
		return n.ID
	}
	httpID := add("http.GET", 240, 100)
	parseID := add("json.parse", 520, 60)
	logID := add("log", 520, 240)
	storeID := add("db.put", 820, 100)
	graph.Edges = []widget.Edge{
		{From: httpID, FromPort: 0, To: parseID, ToPort: 0},
		{From: httpID, FromPort: 1, To: logID, ToPort: 0},
		{From: parseID, FromPort: 0, To: storeID, ToPort: 0},
	}

	canvas := ui.Canvas(graph).WithCatalog(catalog)
	palette := ui.NodePalette(catalog, func(typ string) {
		n, ok := catalog.NewNode(typ, 80, 80)
		if !ok {
			return
		}
		graph.Nodes = append(graph.Nodes, n)
	})
	legend := ui.PortLegend(catalog)

	// JSON editor state.
	editorOpen := ui.NewState(false)
	jsonInput := ui.Input().MultiLine().Placeholder("Graph JSON…")
	editorStatus := ui.NewState("")

	refreshJSON := func() {
		data, err := widget.MarshalGraph(graph)
		if err != nil {
			editorStatus.Set("marshal error: " + err.Error())
			return
		}
		jsonInput.SetValue(string(data))
		editorStatus.Set("")
	}

	editBtn := ui.Button("Edit JSON").Outline().OnClick(func() {
		if !editorOpen.Get() {
			refreshJSON()
		}
		editorOpen.Set(!editorOpen.Get())
	})

	applyBtn := ui.Button("Apply").OnClick(func() {
		loaded, missing, err := widget.UnmarshalGraph([]byte(jsonInput.Value()), catalog)
		if err != nil {
			editorStatus.Set("parse error: " + err.Error())
			return
		}
		graph.Nodes = loaded.Nodes
		graph.Edges = loaded.Edges
		canvas.Reset()
		if len(missing) > 0 {
			editorStatus.Set(fmt.Sprintf("applied — skipped unregistered: %v", missing))
		} else {
			editorStatus.Set(fmt.Sprintf("applied: %d nodes / %d edges", len(graph.Nodes), len(graph.Edges)))
		}
	})

	revertBtn := ui.Button("Revert").Outline().OnClick(func() {
		refreshJSON()
		editorStatus.Set("reverted to current graph")
	})

	closeBtn := ui.Button("Close").TextButton().OnClick(func() {
		editorOpen.Set(false)
	})

	// storageStatus reports the last Save or Load under their buttons.
	storageStatus := ui.NewState("")

	saveBtn := ui.Button("Save").Outline().OnClick(func() {
		data, err := widget.MarshalGraph(graph)
		if err != nil {
			log.Printf("save: %v", err)
			storageStatus.Set("save: " + err.Error())
			return
		}
		if err := os.WriteFile(savePath, data, 0o644); err != nil {
			log.Printf("save: %v", err)
			storageStatus.Set(storageMessage("save", err, runtime.GOOS))
			return
		}
		msg := fmt.Sprintf("saved %d nodes / %d edges to %s", len(graph.Nodes), len(graph.Edges), savePath)
		log.Print(msg)
		storageStatus.Set(msg)
	})

	loadBtn := ui.Button("Load").Outline().OnClick(func() {
		data, err := os.ReadFile(savePath)
		if err != nil {
			log.Printf("load: %v", err)
			storageStatus.Set(storageMessage("load", err, runtime.GOOS))
			return
		}
		loaded, missing, err := widget.UnmarshalGraph(data, catalog)
		if err != nil {
			log.Printf("load: %v", err)
			storageStatus.Set("load: " + err.Error())
			return
		}
		graph.Nodes = loaded.Nodes
		graph.Edges = loaded.Edges
		canvas.Reset()
		msg := fmt.Sprintf("loaded %d nodes / %d edges from %s", len(graph.Nodes), len(graph.Edges), savePath)
		if len(missing) > 0 {
			msg = fmt.Sprintf("loaded — skipped unregistered types: %v", missing)
		}
		log.Print(msg)
		storageStatus.Set(msg)
	})

	ui.Run("ImmyGo Node Canvas", func() ui.View {
		sidebar := ui.VStack(
			ui.HStack(saveBtn, loadBtn).Spacing(ui.SpaceSm),
			ui.Text(storageStatus.Get()).Small(),
			editBtn,
			ui.Divider(),
			palette,
			ui.Divider(),
			legend,
		).Spacing(ui.SpaceMd).Padding(ui.SpaceSm).Width(180)

		body := []ui.View{sidebar, ui.Flex(1, canvas)}
		if editorOpen.Get() {
			editor := ui.VStack(
				ui.HStack(
					ui.Text("Graph JSON").Subtitle(),
					ui.Spacer(),
					closeBtn,
				).Center(),
				ui.Flex(1, jsonInput),
				ui.HStack(applyBtn, revertBtn).Spacing(ui.SpaceSm),
				ui.Text(editorStatus.Get()).Small(),
			).Spacing(ui.SpaceSm).Padding(ui.SpaceMd).Width(360)
			body = append(body, editor)
		}
		return ui.HStack(body...).Spacing(0)
	}, ui.Size(1200, 640))
}
