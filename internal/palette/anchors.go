package palette

import "github.com/dpoorc/tanabe/internal/color"

// Anchor is one of the six chromatic ANSI anchors, in color1..color6 order.
type Anchor struct {
	Name string
	Hue  float64
}

var anchorHex = [6]color.RGB{
	{R: 0xcc, G: 0x04, B: 0x03}, // red
	{R: 0x19, G: 0xcb, B: 0x00}, // green
	{R: 0xce, G: 0xcb, B: 0x00}, // yellow
	{R: 0x0d, G: 0x73, B: 0xcc}, // blue
	{R: 0xcb, G: 0x1e, B: 0xd1}, // magenta
	{R: 0x0d, G: 0xcd, B: 0xcd}, // cyan
}

var anchorNames = [6]string{"red", "green", "yellow", "blue", "magenta", "cyan"}

// Anchors are the canonical hues in Oklch, in color1..color6 order.
var Anchors = buildAnchors()

func buildAnchors() [6]Anchor {
	var out [6]Anchor
	for i, h := range anchorHex {
		out[i] = Anchor{Name: anchorNames[i], Hue: color.SRGBToOklch(h).H}
	}
	return out
}
