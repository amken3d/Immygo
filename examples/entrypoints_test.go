package examples_test

import (
	"testing"

	dashboard "github.com/amken3d/immygo/examples/dashboard/dashboard"
	lowhello "github.com/amken3d/immygo/examples/hello/hello"
	livedata "github.com/amken3d/immygo/examples/live-data/livedata"
	nodecanvas "github.com/amken3d/immygo/examples/node-canvas/nodecanvas"
	"github.com/amken3d/immygo/examples/signal/signal"
	todo "github.com/amken3d/immygo/examples/todoapp/todo"
	form "github.com/amken3d/immygo/examples/ui-form/form"
	hello "github.com/amken3d/immygo/examples/ui-hello/hello"
	showcase "github.com/amken3d/immygo/examples/ui-showcase/showcase"
)

// The website's demo bundle imports these; each must stay a plain func().
func TestEntryPoints(t *testing.T) {
	for name, main := range map[string]func(){
		"dashboard": dashboard.Main, "hello": lowhello.Main, "live-data": livedata.Main, "node-canvas": nodecanvas.Main, "signal": signal.Main,
		"todoapp": todo.Main, "ui-form": form.Main, "ui-hello": hello.Main, "ui-showcase": showcase.Main,
	} {
		if main == nil {
			t.Errorf("%s: Main is nil", name)
		}
	}
}
