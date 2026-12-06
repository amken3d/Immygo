package ai

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/amken3d/immygo/skills"
)

// WidgetCatalog returns the API index of the ui package, one line per
// function, type and method, generated from the source (see package
// skills). It is meant for AI prompts.
func WidgetCatalog() string {
	api, _ := skills.Doc("api")
	return api
}

// ImmyGoSystemPrompt returns the system prompt for AI code generation: the
// ImmyGo skill's rules and a compact form of the ui API index (constructor
// signatures and method names). It stays near 3k tokens so that local
// models can use it; the full index is WidgetCatalog.
func ImmyGoSystemPrompt() string {
	return `You are an expert ImmyGo developer. ImmyGo is a declarative Go UI framework on Gio (github.com/amken3d/immygo). Return complete, compilable Go: package main with all imports, a New() function as in rule 10, and main calling ui.Run.

Rules:

` + codeBlock.ReplaceAllString(skills.Rules(), "") + "\n\n" + compactAPI(WidgetCatalog())
}

var (
	codeBlock = regexp.MustCompile("(?s)```go\n.*?```\n?")
	// "- `func (r *T) Name(...` or "- `func Name(...)...`" in the index.
	indexFunc = regexp.MustCompile("^- `func (?:\\(\\w+ \\*?(\\w+)(?:\\[\\w+\\])?\\) )?(\\w+)(.*?)`")
)

// compactAPI reduces the generated index to the signatures of the ui
// package's functions and constructors, and the method names of each type.
func compactAPI(index string) string {
	var funcs []string
	methods := map[string][]string{}
	var types []string
	for _, line := range strings.Split(index, "\n") {
		m := indexFunc.FindStringSubmatch(line)
		if m == nil {
			continue
		}
		if recv := m[1]; recv != "" {
			if _, ok := methods[recv]; !ok {
				types = append(types, recv)
			}
			methods[recv] = append(methods[recv], m[2])
			continue
		}
		funcs = append(funcs, "func "+m[2]+m[3])
	}
	var b strings.Builder
	b.WriteString("ui functions (package ui):\n")
	for _, f := range funcs {
		b.WriteString(f + "\n")
	}
	b.WriteString("\nMethods by type (chainable setters return the view):\n")
	sort.Strings(types)
	for _, t := range types {
		b.WriteString(t + ": " + strings.Join(methods[t], ", ") + "\n")
	}
	return b.String()
}

// CodeGenPrompt wraps a user description with code generation instructions.
func CodeGenPrompt(description string) string {
	return fmt.Sprintf(`Generate a complete, compilable ImmyGo UI application for the following description:

%s

Return ONLY the Go source code, wrapped in a single code block. No explanation.`, description)
}

// ScaffoldPrompt wraps a description for full app scaffolding.
func ScaffoldPrompt(appName, description string) string {
	return fmt.Sprintf(`Generate a complete, compilable ImmyGo application called %q.

Description: %s

Requirements:
- Package main with all necessary imports
- Use ui.Run() or ui.RunWith() as entry point
- Include proper state management for any interactive elements
- Apply good Fluent Design spacing and layout
- The app should be functional and look polished

Return ONLY the Go source code, no explanation.`, appName, description)
}

// ResolveProviderConfig builds a ProviderConfig from environment variables,
// with explicit overrides taking priority.
func ResolveProviderConfig(overrides ProviderConfig) ProviderConfig {
	cfg := overrides

	if cfg.Provider == "" {
		cfg.Provider = os.Getenv("IMMYGO_PROVIDER")
	}
	if cfg.Model == "" {
		cfg.Model = os.Getenv("IMMYGO_MODEL")
	}
	if cfg.OllamaHost == "" {
		cfg.OllamaHost = os.Getenv("IMMYGO_OLLAMA_HOST")
	}
	if cfg.MCPCommand == "" {
		cfg.MCPCommand = os.Getenv("IMMYGO_MCP_COMMAND")
	}
	if cfg.MCPTool == "" {
		cfg.MCPTool = os.Getenv("IMMYGO_MCP_TOOL")
	}
	if cfg.AnthropicKey == "" {
		cfg.AnthropicKey = os.Getenv("ANTHROPIC_API_KEY")
	}
	if cfg.YzmaModelPath == "" {
		cfg.YzmaModelPath = os.Getenv("IMMYGO_YZMA_MODEL")
	}
	if cfg.YzmaLibPath == "" {
		cfg.YzmaLibPath = os.Getenv("YZMA_LIB")
	}

	return cfg
}

// ResolveProvider creates a Provider based on the given config.
// If Provider is empty, it auto-detects: tries Ollama first, then MCP, then simulation.
func ResolveProvider(cfg ProviderConfig) Provider {
	cfg = ResolveProviderConfig(cfg)

	switch cfg.Provider {
	case "yzma", "local":
		if cfg.YzmaModelPath == "" {
			fmt.Fprintln(os.Stderr, "warning: no model path set (IMMYGO_YZMA_MODEL), falling back to simulation")
			return &simulationProvider{}
		}
		return NewYzmaProvider(cfg.YzmaLibPath, cfg.YzmaModelPath, 0, 0, 0.7)
	case "ollama":
		return NewOllamaProvider(cfg.OllamaHost, cfg.Model)
	case "anthropic", "claude":
		if cfg.AnthropicKey == "" {
			fmt.Fprintln(os.Stderr, "warning: ANTHROPIC_API_KEY not set, falling back to simulation")
			return &simulationProvider{}
		}
		return NewAnthropicProvider(cfg.AnthropicKey, cfg.Model)
	case "mcp":
		if cfg.MCPCommand == "" {
			fmt.Fprintln(os.Stderr, "warning: IMMYGO_MCP_COMMAND not set, falling back to simulation")
			return &simulationProvider{}
		}
		return NewMCPClientProvider(cfg.MCPCommand, cfg.MCPTool)
	case "simulation":
		return &simulationProvider{}
	case "":
		// Auto-detect: try Yzma first (fully local, no server needed)
		if YzmaAvailable(cfg.YzmaLibPath, cfg.YzmaModelPath) {
			p := NewYzmaProvider(cfg.YzmaLibPath, cfg.YzmaModelPath, 0, 0, 0.7)
			fmt.Fprintf(os.Stderr, "  \033[90mUsing provider:\033[0m %s\n", p.Name())
			return p
		}
		// Try Ollama
		if OllamaAvailable(cfg.OllamaHost) {
			p := NewOllamaProvider(cfg.OllamaHost, cfg.Model)
			fmt.Fprintf(os.Stderr, "  \033[90mUsing provider:\033[0m %s\n", p.Name())
			return p
		}
		// Try Anthropic if key is available
		if cfg.AnthropicKey != "" {
			p := NewAnthropicProvider(cfg.AnthropicKey, cfg.Model)
			fmt.Fprintf(os.Stderr, "  \033[90mUsing provider:\033[0m %s\n", p.Name())
			return p
		}
		// Try MCP if configured
		if cfg.MCPCommand != "" {
			p := NewMCPClientProvider(cfg.MCPCommand, cfg.MCPTool)
			fmt.Fprintf(os.Stderr, "  \033[90mUsing provider:\033[0m %s\n", p.Name())
			return p
		}
		// Fallback to simulation
		fmt.Fprintln(os.Stderr, "\033[33mwarning: no AI provider available\033[0m")
		fmt.Fprintln(os.Stderr, "\033[33m  Option 1: Set YZMA_LIB + IMMYGO_YZMA_MODEL for local inference (no server)\033[0m")
		fmt.Fprintln(os.Stderr, "\033[33m  Option 2: Install Ollama (https://ollama.com) then: ollama pull qwen2.5-coder\033[0m")
		fmt.Fprintln(os.Stderr, "\033[33m  Option 3: Set ANTHROPIC_API_KEY for Claude\033[0m")
		fmt.Fprintln(os.Stderr, "\033[33m  Option 4: Set IMMYGO_MCP_COMMAND for an MCP server\033[0m")
		return &simulationProvider{}
	default:
		fmt.Fprintf(os.Stderr, "warning: unknown provider %q, falling back to simulation\n", cfg.Provider)
		return &simulationProvider{}
	}
}

var (
	defaultAssistant     *Assistant
	defaultAssistantOnce sync.Once
	defaultProviderCfg   ProviderConfig
	defaultProviderMu    sync.Mutex
)

// SetDefaultProviderConfig sets the provider config used by DefaultAssistant.
// Must be called before the first call to DefaultAssistant().
func SetDefaultProviderConfig(cfg ProviderConfig) {
	defaultProviderMu.Lock()
	defer defaultProviderMu.Unlock()
	defaultProviderCfg = cfg
}

// DefaultAssistant returns a singleton Assistant configured for ImmyGo code generation.
// It auto-detects available providers unless configured via SetDefaultProviderConfig.
func DefaultAssistant() *Assistant {
	defaultAssistantOnce.Do(func() {
		defaultProviderMu.Lock()
		pcfg := defaultProviderCfg
		defaultProviderMu.Unlock()

		provider := ResolveProvider(pcfg)

		cfg := DefaultConfig()
		cfg.SystemPrompt = ImmyGoSystemPrompt()
		cfg.MaxTokens = 2048

		engine := NewEngineWithProvider(cfg, provider)
		defaultAssistant = NewAssistant("ImmyGo Assistant", engine)
	})
	return defaultAssistant
}

// GenerateCode is a convenience function that generates ImmyGo code from a description.
func GenerateCode(ctx context.Context, description string) (string, error) {
	return DefaultAssistant().Chat(ctx, CodeGenPrompt(description))
}
