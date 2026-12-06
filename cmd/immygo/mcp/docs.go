package mcp

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"

	"github.com/amken3d/immygo/docs"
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

	// The skill and the docs pages are both embedded in the binary.
	var parts []string
	for _, r := range []string{searchSkill(a.Query), searchDocs(docs.FS, a.Query)} {
		if r != "" {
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

// searchDocs searches the documentation pages in fsys for the query.
func searchDocs(fsys fs.FS, query string) string {
	query = strings.ToLower(query)
	var results []string

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return ""
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}

		data, err := fs.ReadFile(fsys, entry.Name())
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
