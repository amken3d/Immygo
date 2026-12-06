package mcp

import (
	"strings"
	"testing"
)

// Installed with go install, the CLI has no docs/ directory nearby; search
// still finds the skill embedded in the binary.
func TestSearchDocsWithoutDocsDir(t *testing.T) {
	old := docsDirFunc
	docsDirFunc = func() string { return "" }
	t.Cleanup(func() { docsDirFunc = old })

	res := handleSearchDocs([]byte(`{"query":"Flex"}`))
	if res.IsError || len(res.Content) == 0 {
		t.Fatalf("search failed: %+v", res)
	}
	text := res.Content[0].Text
	if !strings.Contains(text, "Flex") || !strings.Contains(text, "SKILL.md") {
		t.Errorf("result does not come from the skill:\n%.300s", text)
	}
}

func TestSearchDocsIncludesSkillAndDocs(t *testing.T) {
	res := handleSearchDocs([]byte(`{"query":"ui.Post"}`))
	if res.IsError || len(res.Content) == 0 {
		t.Fatalf("search failed: %+v", res)
	}
	if !strings.Contains(res.Content[0].Text, "pitfalls.md") {
		t.Error("skill files missing from the search")
	}
}
