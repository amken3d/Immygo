// Package agentfiles renders the files that tell coding agents how to work
// on an ImmyGo project: AGENTS.md, CLAUDE.md (which imports AGENTS.md) and
// .mcp.json (the ImmyGo MCP server). `immygo new` and `immygo agent init`
// write them.
package agentfiles

import (
	"bytes"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"text/template"

	"github.com/amken3d/immygo/skills"
)

// Files renders the agent files for ImmyGo version (without the "v").
func Files(version string) (map[string][]byte, error) {
	data := struct{ Version, Rules string }{version, skills.Rules()}
	files := map[string][]byte{}
	for name, tmpl := range map[string]string{
		"AGENTS.md": "templates/AGENTS.md.tmpl",
		".mcp.json": "templates/mcp.json.tmpl",
	} {
		b, err := render(tmpl, data)
		if err != nil {
			return nil, err
		}
		files[name] = b
	}
	claude, err := skills.FS.ReadFile("templates/CLAUDE.md")
	if err != nil {
		return nil, err
	}
	files["CLAUDE.md"] = claude
	return files, nil
}

func render(path string, data any) ([]byte, error) {
	src, err := skills.FS.ReadFile(path)
	if err != nil {
		return nil, err
	}
	t, err := template.New(path).Option("missingkey=error").Parse(string(src))
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Render executes the template at path in skills.FS with data.
func Render(path string, data any) ([]byte, error) { return render(path, data) }

// Write creates each file in dir unless it already exists; it never
// modifies a file. It returns the names written and the names skipped
// because they existed, both sorted.
func Write(dir string, files map[string][]byte) (written, skipped []string, err error) {
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		f, err := os.OpenFile(filepath.Join(dir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if errors.Is(err, fs.ErrExist) {
			skipped = append(skipped, name)
			continue
		}
		if err != nil {
			return written, skipped, err
		}
		_, err = f.Write(files[name])
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			return written, skipped, err
		}
		written = append(written, name)
	}
	return written, skipped, nil
}
