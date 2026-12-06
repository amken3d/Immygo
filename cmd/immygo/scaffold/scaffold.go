// Package scaffold creates new ImmyGo project templates.
package scaffold

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/amken3d/immygo"
	"github.com/amken3d/immygo/ai"
	"github.com/amken3d/immygo/cmd/immygo/agentfiles"
)

// Run creates a new ImmyGo project in the directory name. With
// aiDescription, the AI writes main.go instead of the template.
func Run(name, aiDescription string) error {
	name = strings.TrimSpace(name)
	base := filepath.Base(name)
	if !validName.MatchString(base) {
		return fmt.Errorf("invalid project name %q: use a letter, then letters, digits, - or _", name)
	}
	absPath, err := filepath.Abs(name)
	if err != nil {
		return err
	}
	if _, err := os.Stat(absPath); err == nil {
		return fmt.Errorf("directory %q already exists", name)
	}

	files, err := Files(base)
	if err != nil {
		return err
	}
	if aiDescription != "" {
		fmt.Printf("\033[36m⟳ Generating code with AI...\033[0m\n")
		code, err := ai.DefaultAssistant().Chat(context.Background(), ai.ScaffoldPrompt(base, aiDescription))
		if err != nil {
			return fmt.Errorf("AI generation failed: %w", err)
		}
		files["main.go"] = []byte(extractCode(code) + "\n")
		if !strings.Contains(string(files["main.go"]), "func New() (") {
			delete(files, "main_test.go") // it calls New()
		}
	}
	agents, err := agentfiles.Files(immygo.Version)
	if err != nil {
		return err
	}

	fmt.Printf("\033[36m⟳ Creating project %q...\033[0m\n", name)
	if err := os.MkdirAll(absPath, 0o755); err != nil {
		return err
	}
	for fname, data := range files {
		if err := os.WriteFile(filepath.Join(absPath, fname), data, 0o644); err != nil {
			return err
		}
	}
	if _, _, err := agentfiles.Write(absPath, agents); err != nil {
		return err
	}

	cmd := exec.Command("go", "mod", "tidy")
	cmd.Dir = absPath
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	_ = cmd.Run() // best effort: offline, the user can run it later

	fmt.Println()
	fmt.Printf("\033[32m✓ Project %q created!\033[0m\n\n", name)
	fmt.Println("  Get started:")
	fmt.Printf("    cd %s\n", name)
	fmt.Println("    go run .        # or: immygo dev")
	fmt.Println("    go test ./...   # lays the view out without a window")
	fmt.Println()
	fmt.Println("  AGENTS.md, CLAUDE.md and .mcp.json tell coding agents how to work on it.")
	fmt.Println()
	return nil
}

var validName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]*$`)

// Files returns the files of a new project called name, other than the
// agent files: main.go, main_test.go and go.mod.
func Files(name string) (map[string][]byte, error) {
	data := struct{ Name, Title string }{name, "Welcome to " + name}
	files := map[string][]byte{
		"go.mod": []byte(fmt.Sprintf("module %s\n\ngo 1.26\n\nrequire github.com/amken3d/immygo v%s\n", name, immygo.Version)),
	}
	for fname, tmpl := range map[string]string{
		"main.go":      "templates/main.go.tmpl",
		"main_test.go": "templates/main_test.go.tmpl",
	} {
		b, err := agentfiles.Render(tmpl, data)
		if err != nil {
			return nil, err
		}
		files[fname] = b
	}
	return files, nil
}

// extractCode pulls Go code from a markdown code block, or returns raw text.
func extractCode(response string) string {
	// Look for ```go ... ``` blocks.
	if idx := strings.Index(response, "```go"); idx != -1 {
		start := idx + len("```go")
		if end := strings.Index(response[start:], "```"); end != -1 {
			return strings.TrimSpace(response[start : start+end])
		}
	}
	// Look for ``` ... ``` blocks.
	if idx := strings.Index(response, "```"); idx != -1 {
		start := idx + len("```")
		// Skip to next line if needed.
		if nl := strings.Index(response[start:], "\n"); nl != -1 {
			start += nl + 1
		}
		if end := strings.Index(response[start:], "```"); end != -1 {
			return strings.TrimSpace(response[start : start+end])
		}
	}
	return response
}
