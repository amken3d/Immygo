package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/amken3d/immygo"
	"github.com/amken3d/immygo/cmd/immygo/agentfiles"
	"github.com/amken3d/immygo/skills"
)

// runAgentInit writes AGENTS.md, CLAUDE.md and .mcp.json into the Go
// module in dir. It never changes a file that exists: it says what to add
// by hand instead.
func runAgentInit(dir string, out io.Writer) error {
	if _, err := os.Stat(filepath.Join(dir, "go.mod")); err != nil {
		return fmt.Errorf("no go.mod here; run it in your module's root")
	}
	files, err := agentfiles.Files(immygo.Version)
	if err != nil {
		return err
	}
	written, skipped, err := agentfiles.Write(dir, files)
	for _, name := range written {
		fmt.Fprintf(out, "wrote %s\n", name)
	}
	if err != nil {
		return err
	}
	for _, name := range skipped {
		existing, _ := os.ReadFile(filepath.Join(dir, name))
		switch name {
		case "CLAUDE.md":
			if strings.Contains(string(existing), "@AGENTS.md") {
				fmt.Fprintln(out, "kept CLAUDE.md (it already imports AGENTS.md)")
			} else {
				fmt.Fprintln(out, `kept CLAUDE.md: add a line "@AGENTS.md" to CLAUDE.md so Claude Code reads the ImmyGo guide`)
			}
		case ".mcp.json":
			var cfg struct {
				MCPServers map[string]json.RawMessage `json:"mcpServers"`
			}
			if json.Unmarshal(existing, &cfg) == nil && cfg.MCPServers["immygo"] != nil {
				fmt.Fprintln(out, `kept .mcp.json (it already has the "immygo" server)`)
			} else {
				fmt.Fprintf(out, "kept .mcp.json (it exists): add this server under \"mcpServers\":\n  \"immygo\": {\"command\": \"go\", \"args\": [\"run\", \"github.com/amken3d/immygo/cmd/immygo@v%s\", \"mcp\"]}\n", immygo.Version)
			}
		default:
			fmt.Fprintf(out, "kept %s (it exists); `immygo docs` prints the ImmyGo guide\n", name)
		}
	}
	return nil
}

// runDocs prints part of the ImmyGo skill: SKILL.md, or a reference.
func runDocs(topic string, out io.Writer) error {
	doc, err := skills.Doc(topic)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, doc)
	return err
}
