package widget

import (
	"reflect"
	"testing"
)

func saveCatalog() *Catalog {
	return NewCatalog().
		Register(NodeDef{Type: "src", Title: "Source", Outputs: []Port{{Name: "out", Type: "num"}}}).
		Register(NodeDef{Type: "sink", Title: "Sink", Inputs: []Port{{Name: "in", Type: "num"}}})
}

func TestGraphSaveLoad(t *testing.T) {
	g := &Graph{
		Nodes: []Node{
			{ID: "a", Type: "src", Title: "My source", X: 10, Y: 20, Outputs: []Port{{Name: "out", Type: "num"}}},
			{ID: "b", Type: "sink", X: 200, Y: 20, Inputs: []Port{{Name: "in", Type: "num"}}},
			{ID: "c", Type: "mystery", X: 0, Y: 0},
		},
		Edges: []Edge{{From: "a", FromPort: 0, To: "b", ToPort: 0}, {From: "a", To: "c"}},
	}
	data, err := MarshalGraph(g)
	if err != nil {
		t.Fatal(err)
	}
	got, missing, err := UnmarshalGraph(data, saveCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(missing, []string{"mystery"}) {
		t.Errorf("missing types %v, want [mystery]", missing)
	}
	if len(got.Nodes) != 2 || got.Nodes[0].Title != "My source" || got.Nodes[1].Title != "Sink" {
		t.Fatalf("nodes %+v; want the saved title kept and the catalog's used when none was saved", got.Nodes)
	}
	if got.Nodes[1].X != 200 || len(got.Nodes[0].Outputs) != 1 || len(got.Nodes[1].Inputs) != 1 {
		t.Errorf("positions or ports were not restored: %+v", got.Nodes)
	}
	// The edge to the node whose type is unknown is dropped.
	if !reflect.DeepEqual(got.Edges, []Edge{{From: "a", FromPort: 0, To: "b", ToPort: 0}}) {
		t.Errorf("edges %+v", got.Edges)
	}
}

func TestGraphLoadRejects(t *testing.T) {
	if _, _, err := UnmarshalGraph([]byte("{not json"), saveCatalog()); err == nil {
		t.Error("bad JSON loaded without an error")
	}
	// An edge to a port the node does not have is dropped.
	data := []byte(`{"nodes":[{"id":"a","type":"src"},{"id":"b","type":"sink"}],
		"edges":[{"from":"a","fromPort":5,"to":"b","toPort":0}]}`)
	g, _, err := UnmarshalGraph(data, saveCatalog())
	if err != nil {
		t.Fatal(err)
	}
	if len(g.Edges) != 0 {
		t.Errorf("kept an edge to a port that does not exist: %+v", g.Edges)
	}
	if data, err := MarshalGraph(nil); err != nil || len(data) == 0 {
		t.Errorf("MarshalGraph(nil) = %q, %v", data, err)
	}
}
