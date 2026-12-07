package theme

import (
	"image"
	"testing"

	"gioui.org/font"
	"gioui.org/font/gofont"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget"
)

func TestWithFontScale(t *testing.T) {
	th := FluentLight()
	for _, s := range []float32{1, 0, -2} {
		if th.WithFontScale(s) != th {
			t.Errorf("WithFontScale(%v) made a new theme; it should return the receiver", s)
		}
	}
	big := th.WithFontScale(2)
	if big == th {
		t.Fatal("WithFontScale(2) changed the theme in place")
	}
	for _, c := range []struct {
		name      string
		got, base TextStyle
	}{
		{"DisplayLarge", big.Typo.DisplayLarge, th.Typo.DisplayLarge},
		{"BodyMedium", big.Typo.BodyMedium, th.Typo.BodyMedium},
		{"LabelSmall", big.Typo.LabelSmall, th.Typo.LabelSmall},
	} {
		if c.got.Size != 2*c.base.Size || c.got.LineHeight != 2*c.base.LineHeight || c.got.Weight != c.base.Weight {
			t.Errorf("%s: %+v, want %+v with size and line height doubled", c.name, c.got, c.base)
		}
	}
	if big.Palette != th.Palette || th.Typo.BodyMedium.Size != FluentLight().Typo.BodyMedium.Size {
		t.Error("scaling changed the palette or the original theme")
	}
}

// width shapes s with th's shaper and returns its width in pixels.
func width(th *Theme, s string) int {
	gtx := layout.Context{Ops: new(op.Ops), Metric: unit.Metric{PxPerDp: 1, PxPerSp: 1}, Constraints: layout.Constraints{Max: image.Pt(1000, 100)}}
	m := op.Record(gtx.Ops)
	paint.ColorOp{}.Add(gtx.Ops)
	return widget.Label{}.Layout(gtx, th.Shaper, th.DefaultFont, 14, s, m.Stop()).Size.X
}

func TestWithFonts(t *testing.T) {
	faces := gofont.Collection()
	for name, with := range map[string]func(*Theme) *Theme{
		"WithFonts":             func(th *Theme) *Theme { return th.WithFonts(faces...) },
		"WithFontsOnly":         func(th *Theme) *Theme { return th.WithFontsOnly(faces...) },
		"WithEmbeddedFontsOnly": func(th *Theme) *Theme { return th.WithEmbeddedFontsOnly(faces...) },
	} {
		th := FluentLight()
		old := th.Shaper
		if with(th) != th || th.Shaper == old {
			t.Errorf("%s: did not replace the theme's shaper in place", name)
		}
		if w := width(th, "Hello"); w <= 0 {
			t.Errorf("%s: the new shaper laid out \"Hello\" %d wide", name, w)
		}
	}
	mono := font.Font{Typeface: "Go Mono"}
	th := FluentLight()
	if th.WithDefaultFont(mono) != th || th.DefaultFont != mono {
		t.Errorf("WithDefaultFont: %+v", th.DefaultFont)
	}
}
