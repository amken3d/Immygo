// Command node-canvas demonstrates ImmyGo's flow-graph Canvas widget.
//
// Phase 6: node-type registry + palette sidebar.
//
// Controls:
//   - Mouse wheel: zoom in/out around the cursor (0.2x – 4x).
//   - Left-drag a node header: move the node.
//   - Left-drag a node body without widgets: also moves the node.
//   - Click a node body with widgets (Volume, Theme): select only;
//     the inner widget gets the click. Drag from the header to move.
//   - Left-drag empty canvas: pan the viewport.
//   - Click empty canvas: clear selection.
//   - Shift-click a node: toggle it in the selection (multi-select).
//   - Drag a selected node: moves all selected nodes together.
//   - Shift-drag empty canvas: marquee-select intersecting nodes
//     (additive — adds to existing selection).
//   - Left-drag a port: pull a wire; drop on a compatible port to connect.
//   - Hover over a wire: it lightens and thickens slightly.
//   - Left-click a wire: select it (renders thicker still).
//   - Right-click a wire: delete it immediately.
//   - Delete / Backspace: remove the selected node (and its edges) or
//     the selected wire.
//   - G key: toggle snap-to-grid (live grid dots + drag quantization).
//   - Click a button in the left sidebar: spawn a new node of that type
//     at viewport center.
//   - Save / Load buttons: persist the graph to graph.json in the cwd
//     and restore it. Bodies are rebuilt via the catalog on load.
//   - Typed ports: each port carries a Type ("string", "int", "bytes",
//     "json", "bool", or "" for any). Wires only connect ports with
//     matching types (or one being "any"). Type colors render on
//     port circles and wires.
//   - Port legend: lower sidebar shows a swatch per registered port type.
//   - Edit JSON button: opens an in-app editor pre-populated with the
//     current graph as JSON. Apply parses and replaces the graph;
//     Revert reloads from the current graph; Close hides the panel.
package main

import "github.com/amken3d/immygo/examples/node-canvas/nodecanvas"

func main() { nodecanvas.Main() }
