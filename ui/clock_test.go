package ui

import "testing"

// Views animate on the frame time. Only the places where a clock starts
// (Run's frame loop, CheckView) read the wall clock.
func TestUIReadsTheWallClockOnlyWhereClocksStart(t *testing.T) {
	for _, hit := range wallClockReads(t, ".", map[string]bool{"app.go": true, "check.go": true, "embed.go": true}) {
		t.Error(hit)
	}
}
