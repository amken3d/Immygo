package mcp

import "testing"

// The MCP server answers from what ships inside the binary and makes no
// network calls: there is no code-generation tool, which would send the
// prompt to whatever AI provider it found.
func TestToolsMakeNoNetworkCalls(t *testing.T) {
	want := map[string]bool{"immygo_widget_catalog": true, "immygo_search_docs": true}
	tools := allTools()
	for _, tool := range tools {
		if !want[tool.Name] {
			t.Errorf("unexpected tool %q", tool.Name)
		}
		delete(want, tool.Name)
	}
	for name := range want {
		t.Errorf("missing tool %q", name)
	}
	if res := dispatch("immygo_generate_code", []byte(`{"description":"a button"}`)); !res.IsError {
		t.Errorf("immygo_generate_code still answers: %+v", res)
	}
}
