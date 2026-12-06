package main

import (
	"encoding/xml"
	"io"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"golang.org/x/image/font/sfnt"
)

var urlRef = regexp.MustCompile(`url\(#([^)]+)\)`)

// parseSVG checks that svg is well-formed XML and returns the ids it defines
// and the ids its url(#…) references point to.
func parseSVG(t *testing.T, svg string) (ids, refs map[string]bool) {
	t.Helper()
	ids, refs = map[string]bool{}, map[string]bool{}
	d := xml.NewDecoder(strings.NewReader(svg))
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("not well-formed: %v\n%s", err, svg)
		}
		if el, ok := tok.(xml.StartElement); ok {
			for _, a := range el.Attr {
				if a.Name.Local == "id" {
					ids[a.Value] = true
				}
				for _, m := range urlRef.FindAllStringSubmatch(a.Value, -1) {
					refs[m[1]] = true
				}
			}
		}
	}
	return ids, refs
}

func viewBoxSize(t *testing.T, svg string) (w, h float64) {
	t.Helper()
	m := regexp.MustCompile(`viewBox="([-\d.]+) ([-\d.]+) ([\d.]+) ([\d.]+)"`).FindStringSubmatch(svg)
	if m == nil {
		t.Fatal("no viewBox")
	}
	w, _ = strconv.ParseFloat(m[3], 64)
	h, _ = strconv.ParseFloat(m[4], 64)
	return w, h
}

func loadFont(t *testing.T, path string) *sfnt.Font {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	f, err := sfnt.Parse(data)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// Every SVG parses, has the expected viewBox, and references only gradients it defines.
func TestMarkSVGs(t *testing.T) {
	for name, svg := range map[string]string{"mark": markSVG("m", false), "mark-16": markSVG("m16", true), "mono": monoSVG()} {
		ids, refs := parseSVG(t, svg)
		if !strings.Contains(svg, `viewBox="0 0 64 64"`) {
			t.Errorf("%s: viewBox", name)
		}
		for r := range refs {
			if !ids[r] {
				t.Errorf("%s: url(#%s) not defined", name, r)
			}
		}
	}
	if strings.Contains(monoSVG(), "Gradient") || !strings.Contains(monoSVG(), "currentColor") {
		t.Error("mono: must use currentColor and no gradient")
	}
	if markSVG("a", false) == markSVG("a", true) {
		t.Error("the 16 px variant must differ from the full mark")
	}
}

func TestWordmark(t *testing.T) {
	path := os.Getenv("IMMYGO_LOGO_FONT")
	if path == "" {
		t.Skip("set IMMYGO_LOGO_FONT to JetBrainsMono-Bold.ttf")
	}
	f := loadFont(t, path)
	for _, dark := range []bool{true, false} {
		svg, err := wordmarkSVG(f, "w", dark)
		if err != nil {
			t.Fatal(err)
		}
		ids, refs := parseSVG(t, svg)
		for r := range refs {
			if !ids[r] {
				t.Errorf("url(#%s) not defined", r)
			}
		}
		if n := strings.Count(svg, "<path"); n != 6 { // i m m y g o
			t.Errorf("glyph paths = %d, want 6", n)
		}
		// wide lockup: width at least 3× height
		if w, h := viewBoxSize(t, svg); w < 3*h {
			t.Errorf("viewBox %vx%v is not a wide lockup", w, h)
		}
	}
}
