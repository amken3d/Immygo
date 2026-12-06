// Command live-data is a telemetry dashboard: four traces scrolling at 60
// samples a second above a data grid of 100,000 rows that scrolls and
// jumps to any row without slowing down.
package main

import "github.com/amken3d/immygo/examples/live-data/livedata"

func main() { livedata.Main() }
