package immygo_test

import (
	"encoding/json"
	"os"
	"reflect"
	"regexp"
	"slices"
	"strings"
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

// docs/ai.md shows the MCP server's .mcp.json entry; it pins the current
// release too.
func TestDocsPinCurrentRelease(t *testing.T) {
	data, err := os.ReadFile("docs/ai.md")
	if err != nil {
		t.Fatal(err)
	}
	pins := regexp.MustCompile(`cmd/immygo@v[0-9.]+`).FindAllString(string(data), -1)
	if len(pins) == 0 {
		t.Fatal("docs/ai.md pins no release of cmd/immygo")
	}
	for _, p := range pins {
		if p != "cmd/immygo@v"+immygo.Version {
			t.Errorf("docs/ai.md pins %s, want cmd/immygo@v%s", p, immygo.Version)
		}
	}
}

// server.json is the MCP Registry entry. It names the Docker image of this
// release, and the image's label must carry the same server name, or the
// registry refuses it.
func TestRegistryEntryMatchesRelease(t *testing.T) {
	var entry struct {
		Name     string `json:"name"`
		Version  string `json:"version"`
		Packages []struct {
			RegistryType string `json:"registryType"`
			Identifier   string `json:"identifier"`
			Transport    struct {
				Type string `json:"type"`
			} `json:"transport"`
		} `json:"packages"`
	}
	readJSON(t, "server.json", &entry)
	if entry.Name != "io.github.amken3d/immygo" {
		t.Errorf("name = %q", entry.Name)
	}
	if entry.Version != immygo.Version {
		t.Errorf("version = %q, want %q (immygo.Version)", entry.Version, immygo.Version)
	}
	if len(entry.Packages) != 1 {
		t.Fatalf("%d packages, want 1", len(entry.Packages))
	}
	p := entry.Packages[0]
	if want := "ghcr.io/amken3d/immygo:" + immygo.Version; p.RegistryType != "oci" || p.Identifier != want || p.Transport.Type != "stdio" {
		t.Errorf("package = %+v, want oci %s over stdio", p, want)
	}

	dockerfile, err := os.ReadFile("Dockerfile")
	if err != nil {
		t.Fatal(err)
	}
	if label := `LABEL io.modelcontextprotocol.server.name="` + entry.Name + `"`; !strings.Contains(string(dockerfile), label) {
		t.Errorf("Dockerfile lacks %s", label)
	}
}
