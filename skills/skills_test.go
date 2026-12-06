package skills

import (
	"strings"
	"testing"

	"github.com/amken3d/immygo/internal/apiindex"
)

func TestAPIIndexCurrent(t *testing.T) {
	want, err := apiindex.Render("../ui", "github.com/amken3d/immygo/ui")
	if err != nil {
		t.Fatal(err)
	}
	got, err := FS.ReadFile("immygo/reference/api.md")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatal("skills/immygo/reference/api.md is stale: run go generate ./skills")
	}
}

func TestAPIIndexCoversCore(t *testing.T) {
	api, err := Doc("api")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"func Run(", "func Flex(", "func Post(", "type ThemeRefValue", "func CheckView(", ") Spacing("} {
		if !strings.Contains(api, s) {
			t.Errorf("api index lacks %q", s)
		}
	}
}

func TestDocTopics(t *testing.T) {
	for _, topic := range append([]string{""}, Topics...) {
		if d, err := Doc(topic); err != nil || d == "" {
			t.Errorf("Doc(%q) = %d bytes, %v", topic, len(d), err)
		}
	}
	if _, err := Doc("nope"); err == nil || !strings.Contains(err.Error(), "want one of skill, api, recipes, pitfalls") {
		t.Errorf("Doc(\"nope\") error = %v", err)
	}
}

func TestRules(t *testing.T) {
	if r := Rules(); !strings.Contains(r, "1.") {
		t.Errorf("Rules() = %q, want the numbered rules from SKILL.md", r)
	}
}
