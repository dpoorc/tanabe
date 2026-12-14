package palette

import (
	col "github.com/dpoorc/tanabe/internal/color"
)

// Defaults for the CLI and the tools. A zero Options is dark vivid with no
// pull, no compensation, and the default contrast floor.
const (
	// DefaultFidelity is how far the image colors pull the style colors. The
	// user overrides it with --fidelity.
	DefaultFidelity = 0.8
	// DefaultContrastFloor is the WCAG ratio between each color and the
	// background. 4.5 is AA normal text. The user overrides it with
	// --contrast-floor.
	DefaultContrastFloor = 4.5
	// DefaultCompensate holds the chroma through a contrast lift. The user
	// overrides it with --compensate=false.
	DefaultCompensate = true
	// minChroma keeps a chromatic slot from turning gray after a pull from a
	// muted image.
	minChroma = 0.06
	// minFamilyFraction is the least share of the image pixels that a hue
	// family must hold before the image color is used. A family below it is
	// noise, so the style value holds instead.
	minFamilyFraction = 0.001
)

// Options selects the mode, the style, and the two tunable amounts.
type Options struct {
	Mode          string  // "dark" or "light"
	Style         string  // "vivid" or "tinted"
	Fidelity      float64 // 0 = style colors, 1 = image colors
	ContrastFloor float64 // WCAG contrast floor, 1 to 10
	Compensate    bool    // hold the chroma through a contrast lift
	Chroma        float64 // multiplier over the style chroma, default 1
	Tone          float64 // multiplier over the image lightness influence, default 1
}

// Palette is the terminal palette. Colors is color0 through color15.
type Palette struct {
	Background col.RGB
	Foreground col.RGB
	Cursor     col.RGB
	Colors     [16]col.RGB
}

type styleParams struct {
	chroma     float64
	baseL      float64
	brightStep float64
}

func styleFor(name string) styleParams {
	switch name {
	case "tinted":
		return styleParams{chroma: 0.13, baseL: 0.50, brightStep: 0.08}
	default: // vivid
		return styleParams{chroma: 0.22, baseL: 0.55, brightStep: 0.10}
	}
}

// Build turns an extraction result into a full palette.
//
// The hue of each chromatic slot is the canonical anchor plus the image
// drift. The chroma and the lightness start at the style value and move
// toward the image value by the fidelity. The contrast floor then lifts the
// color, so the floor wins over the fidelity when the two cross.
func Build(ex Extract, opt Options) Palette {
	if opt.Mode == "" {
		opt.Mode = "dark"
	}
	if opt.Style == "" {
		opt.Style = "vivid"
	}
	if opt.Chroma == 0 {
		opt.Chroma = 1
	}
	if opt.Tone == 0 {
		opt.Tone = 1
	}
	fidelity := clampFloat(opt.Fidelity, 0, 1)
	floor := opt.ContrastFloor
	if floor <= 0 {
		floor = DefaultContrastFloor
	}
	floor = clampFloat(floor, 1, 10)
	sp := styleFor(opt.Style)
	chroma := sp.chroma * opt.Chroma
	dark := opt.Mode != "light"

	tintH, tintC := 0.0, 0.0
	if ex.SeedH >= 0 {
		tintH, tintC = ex.SeedH, 0.012
	}
	l := ex.SeedL * opt.Tone

	var bgL, fgL, c0L, c8L, c15L, baseL float64
	if dark {
		bgL = clampFloat(0.12+0.06*l, 0.08, 0.18)
		fgL = clampFloat(0.90-0.04*l, 0.82, 0.94)
		c0L = clampFloat(bgL-0.05, 0.02, 0.12)
		c8L, c15L = 0.45, 0.98
		baseL = sp.baseL
	} else {
		bgL = clampFloat(0.95-0.10*l, 0.86, 0.98)
		fgL = clampFloat(0.20+0.06*l, 0.14, 0.30)
		c0L, c8L, c15L = 0.18, 0.55, 0.99
		baseL = sp.baseL * 0.78
	}

	bg := col.OklchToSRGB(col.LCh{L: bgL, C: tintC, H: tintH})
	fg := fitContrast(fgL, tintC, tintH, bg, dark, floor, opt.Compensate)

	p := Palette{Background: bg, Foreground: fg, Cursor: fg}
	p.Colors[0] = col.OklchToSRGB(col.LCh{L: c0L, C: tintC, H: tintH})
	p.Colors[7] = fg
	p.Colors[8] = col.OklchToSRGB(col.LCh{L: c8L})
	p.Colors[15] = col.OklchToSRGB(col.LCh{L: c15L})

	for i := 0; i < 6; i++ {
		L, C := baseL, chroma
		if familyUsed(ex, i) {
			L = lerp(L, ex.AnchorL[i], fidelity)
			C = lerp(C, ex.AnchorC[i], fidelity)
		}
		if C < minChroma {
			C = minChroma
		}
		h := Anchors[i].Hue + ex.Drift[i]
		p.Colors[1+i] = fitContrast(L, C, h, bg, dark, floor, opt.Compensate)
		p.Colors[9+i] = fitContrast(L+sp.brightStep, C*1.08, h, bg, dark, floor, opt.Compensate)
	}
	return p
}

// familyUsed reports whether a hue family holds enough of the image to trust
// its mean color.
func familyUsed(ex Extract, i int) bool {
	if ex.Pixels <= 0 || ex.Weight[i] <= 0 {
		return false
	}
	return float64(ex.Count[i])/float64(ex.Pixels) >= minFamilyFraction
}

func lerp(a, b, t float64) float64 {
	return a + (b-a)*t
}

// fitContrast builds a color and raises its contrast against the background
// until it reaches the floor. In dark mode it lightens, in light mode it
// darkens.
// When comp is set, the chroma follows the lightness, so a lifted color holds
// its apparent saturation instead of going pale.
func fitContrast(L, C, H float64, bg col.RGB, dark bool, floor float64, comp bool) col.RGB {
	l0 := L
	c := col.OklchToSRGB(col.LCh{L: L, C: C, H: H})
	for i := 0; i < 40 && col.Contrast(c, bg) < floor; i++ {
		if dark {
			L += 0.02
		} else {
			L -= 0.02
		}
		L = clampFloat(L, 0.03, 0.98)
		cc := C
		if comp && l0 > 0.01 {
			cc = C * (L / l0)
		}
		c = col.OklchToSRGB(col.LCh{L: L, C: cc, H: H})
	}
	return c
}
