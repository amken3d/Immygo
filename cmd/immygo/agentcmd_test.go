package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAgentInit(t *testing.T) {
	tests := []struct {
		name     string
		existing map[string]string // files in the directory beforehand
		wantErr  string
		wantOut  []string
		created  []string // files that must exist afterwards
	}{
		{
			name:     "empty module",
			existing: map[string]string{"go.mod": "module x\n"},
			wantOut:  []string{"AGENTS.md", "CLAUDE.md", ".mcp.json"},
			created:  []string{"AGENTS.md", "CLAUDE.md", ".mcp.json"},
		},
		{
			name:     "own CLAUDE.md",
			existing: map[string]string{"go.mod": "module x\n", "CLAUDE.md": "# my notes\n"},
			wantOut:  []string{`add a line "@AGENTS.md" to CLAUDE.md`, "AGENTS.md"},
			created:  []string{"AGENTS.md", ".mcp.json"},
		},
		{
			name:     "own .mcp.json",
			existing: map[string]string{"go.mod": "module x\n", ".mcp.json": `{"mcpServers":{"other":{"command":"x"}}}`},
			wantOut:  []string{".mcp.json", "exists", `"immygo"`},
			created:  []string{"AGENTS.md", "CLAUDE.md"},
		},
		{
			name:     "no go.mod",
			existing: map[string]string{},
			wantErr:  "no go.mod here; run it in your module's root",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			for name, data := range tt.existing {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(data), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			var out bytes.Buffer
			err := runAgentInit(dir, &out)
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("err = %v, want %q", err, tt.wantErr)
				}
				if entries, _ := os.ReadDir(dir); len(entries) != len(tt.existing) {
					t.Errorf("wrote files despite the error")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			for _, want := range tt.wantOut {
				if !strings.Contains(out.String(), want) {
					t.Errorf("output lacks %q:\n%s", want, out.String())
				}
			}
			for _, name := range tt.created {
				if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
					t.Errorf("%s not written", name)
				}
			}
			for name, data := range tt.existing {
				if b, _ := os.ReadFile(filepath.Join(dir, name)); string(b) != data {
					t.Errorf("%s changed", name)
				}
			}
		})
	}
}

func TestDocs(t *testing.T) {
	var out bytes.Buffer
	if err := runDocs("api", &out); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(out.String(), "# ImmyGo ui API index") {
		t.Errorf("docs api starts %.40q", out.String())
	}
	out.Reset()
	if err := runDocs("", &out); err != nil || !strings.HasPrefix(out.String(), "---\nname: immygo") {
		t.Errorf("docs: %v, %.40q", err, out.String())
	}
	if err := runDocs("x", &out); err == nil || !strings.Contains(err.Error(), "skill, api, recipes, pitfalls") {
		t.Errorf("docs x: err = %v", err)
	}
}
