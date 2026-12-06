package ai

import (
	"strings"
	"testing"

	"github.com/amken3d/immygo/skills"
)

func TestWidgetCatalogIsGenerated(t *testing.T) {
	api, err := skills.Doc("api")
	if err != nil {
		t.Fatal(err)
	}
	if WidgetCatalog() != api {
		t.Fatal("WidgetCatalog() is not the generated index (skills/immygo/reference/api.md)")
	}
}

func TestSystemPromptHasRules(t *testing.T) {
	p := ImmyGoSystemPrompt()
	for _, want := range []string{
		"Create stateful widgets once, outside the build function", // a rule
		"ui.Post",
		"func VStack(children ...View)", // a constructor signature
		"Spacing",                       // a builder method name
	} {
		if !strings.Contains(p, want) {
			t.Errorf("system prompt lacks %q", want)
		}
	}
}

// Local models (Yzma, Ollama) run with an 8192-token context and up to 2048
// tokens of output, so the prompt stays near 3k tokens; the full index is
// in immygo_widget_catalog and `immygo docs api`.
func TestSystemPromptFitsLocalModels(t *testing.T) {
	if n := len(ImmyGoSystemPrompt()); n > 12*1024 {
		t.Errorf("system prompt is %d bytes; keep it under 12 KiB", n)
	}
	if y := NewYzmaProvider("", "", 0, 0, 0); y.contextSize < 8192 {
		t.Errorf("Yzma's default context is %d tokens; the prompt needs 8192", y.contextSize)
	}
}
