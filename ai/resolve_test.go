package ai

import (
	"context"
	"strings"
	"testing"
)

// cleanEnv clears every variable ResolveProviderConfig reads, so the
// machine's own settings (a running Ollama, an API key) cannot leak in.
func cleanEnv(t *testing.T) {
	for _, k := range []string{"IMMYGO_PROVIDER", "IMMYGO_MODEL", "IMMYGO_OLLAMA_HOST", "IMMYGO_MCP_COMMAND",
		"IMMYGO_MCP_TOOL", "ANTHROPIC_API_KEY", "IMMYGO_YZMA_MODEL", "YZMA_LIB"} {
		t.Setenv(k, "")
	}
}

func TestResolveProviderConfigReadsTheEnvironment(t *testing.T) {
	cleanEnv(t)
	t.Setenv("IMMYGO_PROVIDER", "ollama")
	t.Setenv("IMMYGO_MODEL", "env-model")
	t.Setenv("IMMYGO_OLLAMA_HOST", "http://env:1")
	t.Setenv("IMMYGO_MCP_COMMAND", "env-cmd")
	t.Setenv("IMMYGO_MCP_TOOL", "env-tool")
	t.Setenv("ANTHROPIC_API_KEY", "env-key")
	t.Setenv("IMMYGO_YZMA_MODEL", "env.gguf")
	t.Setenv("YZMA_LIB", "env.so")
	got := ResolveProviderConfig(ProviderConfig{Model: "mine"})
	want := ProviderConfig{Provider: "ollama", Model: "mine", OllamaHost: "http://env:1", MCPCommand: "env-cmd",
		MCPTool: "env-tool", AnthropicKey: "env-key", YzmaModelPath: "env.gguf", YzmaLibPath: "env.so"}
	if got != want {
		t.Errorf("got %+v\nwant %+v (explicit values win over the environment)", got, want)
	}
}

func TestResolveProvider(t *testing.T) {
	cleanEnv(t)
	ollama := (&fakeOllama{}).start(t)
	down := closedServer(t)
	cases := []struct {
		name string
		cfg  ProviderConfig
		want string
	}{
		{"ollama", ProviderConfig{Provider: "ollama", Model: "m"}, "ollama (m)"},
		{"anthropic", ProviderConfig{Provider: "anthropic", AnthropicKey: "k", Model: "m"}, "anthropic (m)"},
		{"claude without a key", ProviderConfig{Provider: "claude"}, "simulation"},
		{"mcp", ProviderConfig{Provider: "mcp", MCPCommand: "srv"}, "mcp (srv)"},
		{"mcp without a command", ProviderConfig{Provider: "mcp"}, "simulation"},
		{"yzma without a model", ProviderConfig{Provider: "yzma"}, "simulation"},
		{"simulation", ProviderConfig{Provider: "simulation"}, "simulation"},
		{"unknown", ProviderConfig{Provider: "gpt"}, "simulation"},
		{"auto: ollama answers", ProviderConfig{OllamaHost: ollama, Model: "m"}, "ollama (m)"},
		{"auto: then a key", ProviderConfig{OllamaHost: down, AnthropicKey: "k", Model: "m"}, "anthropic (m)"},
		{"auto: then mcp", ProviderConfig{OllamaHost: down, MCPCommand: "srv"}, "mcp (srv)"},
		{"auto: nothing", ProviderConfig{OllamaHost: down}, "simulation"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := ResolveProvider(c.cfg).Name(); got != c.want {
				t.Errorf("provider %q, want %q", got, c.want)
			}
		})
	}
}

// DefaultAssistant is made once per program; this is the only test that
// asks for it.
func TestDefaultAssistantAndGenerateCode(t *testing.T) {
	cleanEnv(t)
	SetDefaultProviderConfig(ProviderConfig{Provider: "simulation"})
	a := DefaultAssistant()
	if a != DefaultAssistant() || a.Name() != "ImmyGo Assistant" || !a.engine.IsLoaded() {
		t.Fatalf("DefaultAssistant: %p, name %q", a, a.Name())
	}
	if !strings.Contains(a.engine.config.SystemPrompt, "ImmyGo") {
		t.Error("the default assistant lacks ImmyGo's system prompt")
	}
	// The simulation echoes the prompt, so the reply is what was sent.
	got, err := GenerateCode(context.Background(), "a counter")
	if err != nil || got != CodeGenPrompt("a counter") {
		t.Errorf("GenerateCode sent %q (err %v), want CodeGenPrompt(description)", got, err)
	}
}
