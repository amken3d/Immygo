package immygo_test

import (
	"encoding/json"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/amken3d/immygo"
	"github.com/amken3d/immygo/cmd/immygo/agentfiles"
)

type mcpServer struct {
	Command string   `json:"command"`
	Args    []string `json:"args"`
}

func readJSON(t *testing.T, path string, v any) {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
}

// The plugin, its marketplace entry and the .mcp.json that new projects get
// all name the release in immygo.Version, and start the same MCP server.
func TestPluginVersionsAgree(t *testing.T) {
	var plugin struct {
		Name       string               `json:"name"`
		Version    string               `json:"version"`
		MCPServers map[string]mcpServer `json:"mcpServers"`
	}
	readJSON(t, ".claude-plugin/plugin.json", &plugin)
	if plugin.Name != "immygo" || plugin.Version != immygo.Version {
		t.Errorf("plugin.json: name %q version %q, want immygo %s", plugin.Name, plugin.Version, immygo.Version)
	}
	server := plugin.MCPServers["immygo"]
	if !slices.Contains(server.Args, "github.com/amken3d/immygo/cmd/immygo@v"+immygo.Version) {
		t.Errorf("plugin.json MCP args %q do not pin v%s", server.Args, immygo.Version)
	}

	var market struct {
		Plugins []struct {
			Name, Source, Version string
		} `json:"plugins"`
	}
	readJSON(t, ".claude-plugin/marketplace.json", &market)
	found := false
	for _, p := range market.Plugins {
		if p.Name == "immygo" {
			found = true
			if p.Version != immygo.Version || p.Source != "./" {
				t.Errorf("marketplace entry: version %q source %q, want %s and ./", p.Version, p.Source, immygo.Version)
			}
		}
	}
	if !found {
		t.Error("marketplace.json has no immygo plugin")
	}

	files, err := agentfiles.Files(immygo.Version)
	if err != nil {
		t.Fatal(err)
	}
	var project struct {
		MCPServers map[string]mcpServer `json:"mcpServers"`
	}
	if err := json.Unmarshal(files[".mcp.json"], &project); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(project.MCPServers["immygo"], server) {
		t.Errorf("new projects' .mcp.json runs %+v, the plugin runs %+v", project.MCPServers["immygo"], server)
	}
}
