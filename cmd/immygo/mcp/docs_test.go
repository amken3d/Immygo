package mcp

import (
	"strings"
	"testing"
)

// Installed with go install, or run from a Docker image, the CLI has no
// source tree nearby; search still finds the skill and the docs pages,
// which are embedded in the binary.
func TestSearchDocsWithoutSourceTree(t *testing.T) {
	t.Chdir(t.TempDir())

	res := handleSearchDocs([]byte(`{"query":"virtual framebuffer"}`))
	if res.IsError || len(res.Content) == 0 {
		t.Fatalf("search failed: %+v", res)
	}
	if !strings.Contains(res.Content[0].Text, "--- testing.md ---") {
		t.Errorf("docs/testing.md missing from the result:\n%.300s", res.Content[0].Text)
	}

	res = handleSearchDocs([]byte(`{"query":"Flex"}`))
	if !strings.Contains(res.Content[0].Text, "SKILL.md") {
		t.Errorf("result does not come from the skill:\n%.300s", res.Content[0].Text)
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
