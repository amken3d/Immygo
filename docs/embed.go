// Package docs embeds ImmyGo's documentation pages, so the immygo CLI can
// search them wherever it runs: installed with go install, or in a
// container, with no source tree nearby.
package docs

import "embed"

// FS holds the documentation pages (*.md) at its root.
//
//go:embed *.md
var FS embed.FS
