package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"golang.org/x/image/font"
	"golang.org/x/image/font/sfnt"
	"golang.org/x/image/math/fixed"
)

// rect is a rounded rectangle on the mark's 64-unit grid.
type rect struct{ x, y, w, h, rx float64 }

func (r rect) svg(fill string) string {
	return fmt.Sprintf(`<rect x="%s" y="%s" width="%s" height="%s" rx="%s" fill="%s"/>`,
		num(r.x), num(r.y), num(r.w), num(r.h), num(r.rx), fill)
}

// markGeom is the prompt "i": a dot and a stem in the brand gradient, and
// a terminal cursor to the stem's lower right, on a dark rounded tile.
type markGeom struct {
	tileRX            float64
	dot, stem, cursor rect
}

var (
	fullMark = markGeom{15, rect{19, 11, 11, 11, 2.5}, rect{19, 26, 11, 27, 3}, rect{34, 47, 14, 6, 1.5}}
	// smallMark is drawn for 16 px: thicker shapes and wider gaps, so the
	// dot, stem and cursor stay separate when each unit is a quarter pixel.
	smallMark = markGeom{12, rect{16, 8, 14, 13, 3}, rect{16, 25, 14, 31, 3}, rect{34, 45, 18, 11, 2}}
)

const (
	tileColor   = "#15152a"
	cursorColor = "#22D3EE"
)

// gradient is the brand gradient, cyan → indigo → violet, from (x1,y1) to
// (x2,y2) of the filled shape's bounding box.
func gradient(id string, x2, y2 int) string {
	return fmt.Sprintf(`<linearGradient id="%s" x1="0" y1="0" x2="%d" y2="%d">`+
		`<stop offset="0" stop-color="#22D3EE"/><stop offset=".55" stop-color="#6366F1"/><stop offset="1" stop-color="#A78BFA"/>`+
		`</linearGradient>`, id, x2, y2)
}

// markShapes draws the mark with its gradient referenced as url(#gradID).
func markShapes(g markGeom, gradID string) string {
	fill := "url(#" + gradID + ")"
	return rect{0, 0, 64, 64, g.tileRX}.svg(tileColor) + g.dot.svg(fill) + g.stem.svg(fill) + g.cursor.svg(cursorColor)
}

// markSVG is the full-colour mark; small selects the 16 px drawing. id
// makes the gradient's id unique when several logos share a page.
func markSVG(id string, small bool) string {
	g := fullMark
	if small {
		g = smallMark
	}
	gid := "ig-" + id
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64">` +
		`<title>ImmyGo</title><defs>` + gradient(gid, 1, 1) + `</defs>` + markShapes(g, gid) + `</svg>`
}

// monoSVG is the mark in one colour, the surrounding text's, with no tile.
func monoSVG() string {
	g := fullMark
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" width="64" height="64" fill="currentColor">` +
		`<title>ImmyGo</title>` + g.dot.svg("currentColor") + g.stem.svg("currentColor") + g.cursor.svg("currentColor") + `</svg>`
}

// wordmarkSVG is the mark followed by "immygo_" in the font f (JetBrains
// Mono Bold), outlined so it renders without the font. The text is light
// for dark backgrounds when dark is set, and near-black otherwise; the
// underscore is in the brand gradient.
func wordmarkSVG(f *sfnt.Font, id string, dark bool) (string, error) {
	var b sfnt.Buffer
	upem := float64(f.UnitsPerEm())
	ppem := fixed.I(int(f.UnitsPerEm()))
	tracking := -0.04 * upem

	type glyph struct {
		d                      string
		minX, minY, maxX, maxY float64
	}
	load := func(r rune, dx float64) (glyph, float64, error) {
		idx, err := f.GlyphIndex(&b, r)
		if err != nil || idx == 0 {
			return glyph{}, 0, fmt.Errorf("glyph %q: missing (%v)", r, err)
		}
		segs, err := f.LoadGlyph(&b, idx, ppem, nil)
		if err != nil {
			return glyph{}, 0, fmt.Errorf("glyph %q: %v", r, err)
		}
		adv, err := f.GlyphAdvance(&b, idx, ppem, font.HintingNone)
		if err != nil {
			return glyph{}, 0, fmt.Errorf("glyph %q: %v", r, err)
		}
		g := glyph{minX: math.Inf(1), minY: math.Inf(1), maxX: math.Inf(-1), maxY: math.Inf(-1)}
		var d strings.Builder
		pt := func(p fixed.Point26_6) string {
			x, y := float64(p.X)/64+dx, float64(p.Y)/64 // sfnt's y axis points down, like SVG's
			g.minX, g.maxX = math.Min(g.minX, x), math.Max(g.maxX, x)
			g.minY, g.maxY = math.Min(g.minY, y), math.Max(g.maxY, y)
			return num(x) + " " + num(y)
		}
		for i, s := range segs {
			switch s.Op {
			case sfnt.SegmentOpMoveTo:
				if i > 0 {
					d.WriteString("Z")
				}
				d.WriteString("M" + pt(s.Args[0]))
			case sfnt.SegmentOpLineTo:
				d.WriteString("L" + pt(s.Args[0]))
			case sfnt.SegmentOpQuadTo:
				d.WriteString("Q" + pt(s.Args[0]) + " " + pt(s.Args[1]))
			case sfnt.SegmentOpCubeTo:
				d.WriteString("C" + pt(s.Args[0]) + " " + pt(s.Args[1]) + " " + pt(s.Args[2]))
			}
		}
		if len(segs) > 0 {
			d.WriteString("Z")
		}
		g.d = d.String()
		return g, float64(adv) / 64, nil
	}

	var paths []string
	top, bottom, right := math.Inf(1), math.Inf(-1), 0.0
	pen := 0.0
	for _, r := range "immygo" {
		g, adv, err := load(r, pen)
		if err != nil {
			return "", err
		}
		paths = append(paths, `<path d="`+g.d+`"/>`)
		top, bottom = math.Min(top, g.minY), math.Max(bottom, g.maxY)
		pen += adv + tracking
	}
	// The underscore takes its place and size from the font's own "_", but
	// is drawn as a rectangle so it can carry the gradient.
	u, _, err := load('_', pen)
	if err != nil {
		return "", err
	}
	top, bottom, right = math.Min(top, u.minY), math.Max(bottom, u.maxY), u.maxX

	// The mark is as tall as the text block, from the i's dot to the
	// descenders, and sits to its left.
	size := bottom - top
	gap := 0.35 * size
	textX := size + gap
	w, h := textX+right, size

	text := "#1b1b2a"
	if dark {
		text = "#e6e6f0"
	}
	markID, underID := "ig-"+id+"-mark", "ig-"+id+"-u"
	scale := size / 64
	underscore := rect{u.minX, u.minY, u.maxX - u.minX, u.maxY - u.minY, 0.15 * (u.maxY - u.minY)}
	return fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %s %s" width="%s" height="%s">`,
		num(w), num(h), num(w/size*64), "64") +
		`<title>ImmyGo</title><defs>` + gradient(markID, 1, 1) + gradient(underID, 1, 0) + `</defs>` +
		fmt.Sprintf(`<g transform="scale(%s)">`, num(scale)) + markShapes(fullMark, markID) + `</g>` +
		fmt.Sprintf(`<g transform="translate(%s %s)" fill="%s">`, num(textX), num(-top), text) +
		strings.Join(paths, "") + underscore.svg("url(#"+underID+")") + `</g></svg>`, nil
}

// num formats v with at most one decimal, which is far below a pixel at
// any size the logo is drawn.
func num(v float64) string {
	return strconv.FormatFloat(math.Round(v*10)/10, 'f', -1, 64)
}
