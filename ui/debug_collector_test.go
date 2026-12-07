package ui

import (
	"image"
	"io"
	"os"
	"strings"
	"testing"

	"gioui.org/layout"
)

func TestDebugCollectorBuildsTheTree(t *testing.T) {
	dc := &DebugCollector{}
	gtx := layout.Context{Constraints: layout.Constraints{Max: image.Pt(800, 600)}}
	dc.enter("VStack", gtx)
	dc.enter("Button", gtx)
	dc.leave(layout.Dimensions{Size: image.Pt(80, 30)})
	dc.leave(layout.Dimensions{Size: image.Pt(800, 30)})
	dc.leave(layout.Dimensions{}) // one too many: ignored
	if dc.root == nil || dc.root.Type != "VStack" || len(dc.root.Children) != 1 ||
		dc.root.Children[0].Type != "Button" || dc.root.Children[0].ResultW != 80 || dc.root.MaxW != 800 {
		t.Fatalf("tree %+v", dc.root)
	}

	r, w, _ := os.Pipe()
	old := os.Stderr
	os.Stderr = w
	dc.FlushFrame() // frame 1 is printed
	dc.enter("Text", gtx)
	dc.leave(layout.Dimensions{})
	dc.FlushFrame() // frame 2 is not
	os.Stderr = old
	w.Close()
	out, _ := io.ReadAll(r)
	if !strings.Contains(string(out), "Frame 1 layout tree") || !strings.Contains(string(out), `"type": "Button"`) || strings.Contains(string(out), "Frame 2") {
		t.Errorf("printed %q", out)
	}
	if dc.root != nil {
		t.Error("FlushFrame kept the tree")
	}
}
