// Package skills holds ImmyGo's knowledge pack for coding agents: the
// ImmyGo skill (immygo/SKILL.md and its references) and the files that
// `immygo new` and `immygo agent init` write into projects (templates/).
// The CLI, the MCP server and the code-generation prompts all read it from
// here, so they always match the ImmyGo version they ship with.
package skills

import (
	"embed"
	"fmt"
	"strings"
)

//go:generate go run ../internal/apiindex/cmd/apiindex -import github.com/amken3d/immygo/ui -o immygo/reference/api.md ../ui
//go:generate go run ../internal/apiindex/cmd/apiindex -import github.com/amken3d/immygo/ui/uitest -o immygo/reference/uitest.md ../ui/uitest
//go:generate go run ../internal/copydir immygo ../plugins/immygo/skills/immygo

// FS holds immygo/ (the skill) and templates/.
//
//go:embed immygo templates
var FS embed.FS

// Topics are the names Doc accepts.
var Topics = []string{"skill", "api", "recipes", "pitfalls", "testing", "uitest"}

// Doc returns one part of the skill: "skill" (or "") for SKILL.md, or
// "api", "recipes", "pitfalls", "testing" or "uitest" for that reference.
func Doc(topic string) (string, error) {
	path := ""
	switch topic {
	case "", "skill":
		path = "immygo/SKILL.md"
	case "api", "recipes", "pitfalls", "testing", "uitest":
		path = "immygo/reference/" + topic + ".md"
	default:
		return "", fmt.Errorf("unknown topic %q (want one of %s)", topic, strings.Join(Topics, ", "))
	}
	b, err := FS.ReadFile(path)
	return string(b), err
}

// Rules returns the rules section of SKILL.md: the text between
// "<!-- rules:start -->" and "<!-- rules:end -->".
func Rules() string {
	s, _ := Doc("skill")
	_, after, ok := strings.Cut(s, "<!-- rules:start -->")
	if !ok {
		return ""
	}
	rules, _, _ := strings.Cut(after, "<!-- rules:end -->")
	return strings.TrimSpace(rules)
}
