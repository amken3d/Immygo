package immygo

import (
	"os"
	"regexp"
	"testing"
)

// The CHANGELOG's newest release heading and Version must agree, so a
// release cannot ship with a stale version in the CLI and in new projects.
func TestVersionMatchesChangelog(t *testing.T) {
	data, err := os.ReadFile("CHANGELOG.md")
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`(?m)^## v(\d+\.\d+\.\d+) `).FindSubmatch(data)
	if m == nil {
		t.Fatal("CHANGELOG.md has no release heading like \"## v1.2.3 (date)\"")
	}
	if latest := string(m[1]); latest != Version {
		t.Fatalf("immygo.Version is %q but CHANGELOG's latest release is %q; bump immygo.go", Version, latest)
	}
}
