package mcp

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/amken3d/immygo/skills"
)

type searchDocsArgs struct {
	Query string `json:"query"`
}

func handleSearchDocs(args json.RawMessage) ToolResult {
	var a searchDocsArgs
	if err := json.Unmarshal(args, &a); err != nil || a.Query == "" {
		return ToolResult{
			Content: []ContentBlock{TextContent("query is required")},
			IsError: true,
		}
	}

	// The skill is embedded, so it is always searched; docs/ only when the
	// source tree is at hand (go run, or the CLI started in a checkout).
	var parts []string
	if r := searchSkill(a.Query); r != "" {
		parts = append(parts, r)
	}
	if docsDir := docsDirFunc(); docsDir != "" {
		if r := searchDocs(docsDir, a.Query); r != "" {
			parts = append(parts, r)
		}
	}
	results := strings.Join(parts, "\n\n")
	if results == "" {
		return ToolResult{
			Content: []ContentBlock{TextContent("no results found for: " + a.Query)},
		}
	}

	return ToolResult{
		Content: []ContentBlock{TextContent(results)},
	}
}

// docsDirFunc finds docs/; tests replace it.
var docsDirFunc = findDocsDir

// searchSkill searches the embedded ImmyGo skill. The API index is filtered
// line by line, like immygo_widget_catalog; other files by section.
func searchSkill(query string) string {
	q := strings.ToLower(query)
	var results []string
	_ = fs.WalkDir(skills.FS, "immygo", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".md") {
			return err
		}
		data, err := skills.FS.ReadFile(path)
		if err != nil || !strings.Contains(strings.ToLower(string(data)), q) {
			return err
		}
		var found string
		if strings.HasSuffix(path, "/api.md") {
			found = filterCatalog(string(data), q)
		} else {
			found = extractSections(string(data), q)
		}
		if found != "" {
			results = append(results, fmt.Sprintf("--- skill: %s ---\n%s", path, found))
		}
		return nil
	})
	return strings.Join(results, "\n\n")
}

// findDocsDir locates the docs/ directory relative to the module root.
func findDocsDir() string {
	// Try relative to the binary's source.
	_, thisFile, _, ok := runtime.Caller(0)
	if ok {
		// thisFile is cmd/immygo/mcp/docs.go, walk up to module root.
		root := filepath.Join(filepath.Dir(thisFile), "..", "..", "..")
		docsDir := filepath.Join(root, "docs")
		if info, err := os.Stat(docsDir); err == nil && info.IsDir() {
			return docsDir
		}
	}

	// Try current working directory.
	if cwd, err := os.Getwd(); err == nil {
		docsDir := filepath.Join(cwd, "docs")
		if info, err := os.Stat(docsDir); err == nil && info.IsDir() {
			return docsDir
		}
	}

	return ""
}

// searchDocs searches all .md files in the docs directory for the query.
func searchDocs(docsDir, query string) string {
	query = strings.ToLower(query)
	var results []string

	entries, err := os.ReadDir(docsDir)
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		data, err := os.ReadFile(filepath.Join(docsDir, entry.Name()))
		if err != nil {
			continue
		}

		content := string(data)
		if !strings.Contains(strings.ToLower(content), query) {
			continue
		}

		// Extract relevant sections (paragraphs containing the query).
		sections := extractSections(content, query)
		if sections != "" {
			results = append(results, fmt.Sprintf("--- %s ---\n%s", entry.Name(), sections))
		}
	}

	return strings.Join(results, "\n\n")
}

// extractSections returns sections of a markdown document that contain the query.
func extractSections(content, query string) string {
	lines := strings.Split(content, "\n")
	var results []string
	var section []string
	var sectionHasMatch bool

	for _, line := range lines {
		if strings.HasPrefix(line, "#") { // any heading starts a section
			if sectionHasMatch && len(section) > 0 {
				results = append(results, strings.Join(section, "\n"))
			}
			section = []string{line}
			sectionHasMatch = strings.Contains(strings.ToLower(line), query)
		} else {
			section = append(section, line)
			if strings.Contains(strings.ToLower(line), query) {
				sectionHasMatch = true
			}
		}
	}

	if sectionHasMatch && len(section) > 0 {
		results = append(results, strings.Join(section, "\n"))
	}

	return strings.Join(results, "\n\n")
}
