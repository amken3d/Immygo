package agentfiles

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestFilesRender(t *testing.T) {
	files, err := Files("0.1.7")
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for name := range files {
		names = append(names, name)
	}
	if len(files) != 3 || files["AGENTS.md"] == nil || files["CLAUDE.md"] == nil || files[".mcp.json"] == nil {
		t.Fatalf("files = %v, want AGENTS.md, CLAUDE.md, .mcp.json", names)
	}
	agents := string(files["AGENTS.md"])
	for _, want := range []string{"0.1.7", "Change data from goroutines and timers with `ui.Post`", "immygo docs"} {
		if !strings.Contains(agents, want) {
			t.Errorf("AGENTS.md lacks %q", want)
		}
	}
	if strings.Contains(agents, "{{") {
		t.Error("AGENTS.md has an unrendered template action")
	}
	if got := string(files["CLAUDE.md"]); got != "@AGENTS.md\n" {
		t.Errorf("CLAUDE.md = %q", got)
	}
	var mcp struct {
		MCPServers map[string]struct {
			Command string   `json:"command"`
			Args    []string `json:"args"`
		} `json:"mcpServers"`
	}
	if err := json.Unmarshal(files[".mcp.json"], &mcp); err != nil {
		t.Fatalf(".mcp.json: %v", err)
	}
	s := mcp.MCPServers["immygo"]
	if s.Command != "go" || !reflect.DeepEqual(s.Args, []string{"run", "github.com/amken3d/immygo/cmd/immygo@v0.1.7", "mcp"}) {
		t.Errorf(".mcp.json immygo server = %+v", s)
	}
}

func TestWriteNeverOverwrites(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "CLAUDE.md"), []byte("mine"), 0o644); err != nil {
		t.Fatal(err)
	}
	files, err := Files("0.1.7")
	if err != nil {
		t.Fatal(err)
	}
	written, skipped, err := Write(dir, files)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(written, []string{".mcp.json", "AGENTS.md"}) || !reflect.DeepEqual(skipped, []string{"CLAUDE.md"}) {
		t.Errorf("written %v, skipped %v", written, skipped)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "CLAUDE.md")); string(b) != "mine" {
		t.Errorf("CLAUDE.md changed to %q", b)
	}
}
