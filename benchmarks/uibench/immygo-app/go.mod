module github.com/amken3d/immygo/benchmarks/uibench/immygo-app

go 1.26.0

require (
	gioui.org v0.10.3
	github.com/amken3d/immygo v0.0.0
)

require (
	gioui.org/shader v1.0.9 // indirect
	github.com/ebitengine/purego v0.11.3 // indirect
	github.com/go-text/typesetting v0.3.5 // indirect
	github.com/godbus/dbus/v5 v5.2.4 // indirect
	github.com/hybridgroup/yzma v1.35.0 // indirect
	github.com/jupiterrider/ffi v0.8.0 // indirect
	golang.org/x/exp/shiny v0.0.0-20261204235906-32bfc6760be1 // indirect
	golang.org/x/image v0.48.0 // indirect
	golang.org/x/net v0.63.0 // indirect
	golang.org/x/sys v0.50.0 // indirect
	golang.org/x/text v0.44.0 // indirect
)

// Benchmark the checked-out framework, not a published version.
replace github.com/amken3d/immygo => ../../..
