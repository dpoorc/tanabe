package palette

import (
	col "github.com/dpoorc/tanabe/internal/color"
)

// Options selects the mode and the style.
type Options struct {
	Mode   string  // "dark" or "light"
	Style  string  // "vivid" or "tinted"
	Chroma float64 // multiplier over the style chroma, default 1
	Tone   float64 // multiplier over the image lightness influence, default 1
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
	fg := col.OklchToSRGB(col.LCh{L: fgL, C: tintC, H: tintH})

	p := Palette{Background: bg, Foreground: fg, Cursor: fg}
	p.Colors[0] = col.OklchToSRGB(col.LCh{L: c0L, C: tintC, H: tintH})
	p.Colors[7] = fg
	p.Colors[8] = col.OklchToSRGB(col.LCh{L: c8L})
	p.Colors[15] = col.OklchToSRGB(col.LCh{L: c15L})

	for i := 0; i < 6; i++ {
		h := Anchors[i].Hue + ex.Drift[i]
		p.Colors[1+i] = fitContrast(baseL, chroma, h, bg, dark)
		p.Colors[9+i] = fitContrast(baseL+sp.brightStep, chroma*1.08, h, bg, dark)
	}
	return p
}

// fitContrast builds a color and raises its contrast against the background
// until it reaches the floor. In dark mode it lightens, in light mode it
// darkens.
func fitContrast(L, C, H float64, bg col.RGB, dark bool) col.RGB {
	c := col.OklchToSRGB(col.LCh{L: L, C: C, H: H})
	for i := 0; i < 40 && col.Contrast(c, bg) < 3.0; i++ {
		if dark {
			L += 0.02
		} else {
			L -= 0.02
		}
		L = clampFloat(L, 0.03, 0.98)
		c = col.OklchToSRGB(col.LCh{L: L, C: C, H: H})
	}
	return c
}
