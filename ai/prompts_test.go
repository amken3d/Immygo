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
	if !strings.Contains(p, skills.Rules()) {
		t.Error("system prompt lacks the skill's rules")
	}
	if !strings.Contains(p, "ui.Post") {
		t.Error("system prompt does not mention ui.Post")
	}
	if !strings.Contains(p, "func CheckView(") {
		t.Error("system prompt lacks the API index")
	}
}
