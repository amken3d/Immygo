package mcp

import (
	"strings"
	"testing"

	"github.com/amken3d/immygo/ai"
)

func TestFilterCatalogType(t *testing.T) {
	got := filterCatalog(ai.WidgetCatalog(), "slider")
	for _, want := range []string{"### type SliderView", "func Slider("} {
		if !strings.Contains(got, want) {
			t.Errorf("filter \"slider\" lacks %q", want)
		}
	}
	if strings.Contains(got, "### type TextView") || strings.Contains(got, "func Text(") {
		t.Error("filter \"slider\" includes the TextView section")
	}
}
