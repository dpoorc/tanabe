// Package color converts between sRGB and Oklch, and computes WCAG contrast.
package color

import "math"

// RGB is an 8-bit sRGB color.
type RGB struct{ R, G, B uint8 }

// LCh is a color in Oklch. H is in degrees.
type LCh struct{ L, C, H float64 }

var toLinear [256]float64

func init() {
	for i := 0; i < 256; i++ {
		c := float64(i) / 255
		if c <= 0.04045 {
			toLinear[i] = c / 12.92
		} else {
			toLinear[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
}

// SRGBToOklch converts an sRGB color to Oklch.
func SRGBToOklch(c RGB) LCh {
	R, G, B := toLinear[c.R], toLinear[c.G], toLinear[c.B]
	l := 0.4122214708*R + 0.5363325363*G + 0.0514459929*B
	m := 0.2119034982*R + 0.6806995451*G + 0.1073969566*B
	s := 0.0883024619*R + 0.2817188376*G + 0.6299787005*B
	l_ := math.Cbrt(l)
	m_ := math.Cbrt(m)
	s_ := math.Cbrt(s)
	L := 0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_
	A := 1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_
	Bb := 0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_
	C := math.Hypot(A, Bb)
	H := math.Atan2(Bb, A) * 180 / math.Pi
	if H < 0 {
		H += 360
	}
	return LCh{L, C, H}
}

func oklchToLinear(c LCh) (r, g, b float64) {
	rad := c.H * math.Pi / 180
	a := c.C * math.Cos(rad)
	bb := c.C * math.Sin(rad)
	l_ := c.L + 0.3963377774*a + 0.2158037573*bb
	m_ := c.L - 0.1055613458*a - 0.0638541728*bb
	s_ := c.L - 0.0894841775*a - 1.2914855480*bb
	l := l_ * l_ * l_
	m := m_ * m_ * m_
	s := s_ * s_ * s_
	r = 4.0767416621*l - 3.3077115913*m + 0.2309699292*s
	g = -1.2684380046*l + 2.6097574011*m - 0.3413193965*s
	b = -0.0041960863*l - 0.7034186147*m + 1.7076147010*s
	return
}

func inGamut(r, g, b float64) bool {
	const e = 1e-4
	return r >= -e && r <= 1+e && g >= -e && g <= 1+e && b >= -e && b <= 1+e
}

func linearToSRGB(x float64) uint8 {
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 255
	}
	var v float64
	if x <= 0.0031308 {
		v = 12.92 * x
	} else {
		v = 1.055*math.Pow(x, 1/2.4) - 0.055
	}
	if v < 0 {
		v = 0
	}
	if v > 1 {
		v = 1
	}
	return uint8(math.Round(v * 255))
}

// OklchToSRGB converts to sRGB. If the color is out of gamut, it lowers the
// chroma until the color fits.
func OklchToSRGB(c LCh) RGB {
	cc := math.Max(0, c.C)
	for cc > 0 {
		r, g, b := oklchToLinear(LCh{L: c.L, C: cc, H: c.H})
		if inGamut(r, g, b) {
			return RGB{linearToSRGB(r), linearToSRGB(g), linearToSRGB(b)}
		}
		cc -= 0.002
	}
	r, g, b := oklchToLinear(LCh{L: c.L, C: 0, H: c.H})
	return RGB{linearToSRGB(r), linearToSRGB(g), linearToSRGB(b)}
}

// Luminance is the WCAG relative luminance of an sRGB color.
func Luminance(c RGB) float64 {
	return 0.2126*toLinear[c.R] + 0.7152*toLinear[c.G] + 0.0722*toLinear[c.B]
}

// Contrast is the WCAG contrast ratio between two colors, from 1 to 21.
func Contrast(a, b RGB) float64 {
	l1, l2 := Luminance(a), Luminance(b)
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

// Hex returns the lowercase #rrggbb string.
func (c RGB) Hex() string {
	const d = "0123456789abcdef"
	return string([]byte{
		'#',
		d[c.R>>4], d[c.R&0xf],
		d[c.G>>4], d[c.G&0xf],
		d[c.B>>4], d[c.B&0xf],
	})
}
