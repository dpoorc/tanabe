// Package render writes a palette as JSON, a kitty include, or a PNG preview.
package render

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	stdcolor "image/color"
	"image/draw"
	"image/png"
	"strings"

	tcolor "github.com/dpoorc/tanabe/internal/color"
	"github.com/dpoorc/tanabe/internal/imaging"
	"github.com/dpoorc/tanabe/internal/palette"
)

type jsonDoc struct {
	Background string   `json:"background"`
	Foreground string   `json:"foreground"`
	Cursor     string   `json:"cursor"`
	Colors     []string `json:"colors"`
}

// JSON renders the palette as an indented JSON document.
func JSON(p palette.Palette) ([]byte, error) {
	colors := make([]string, len(p.Colors))
	for i := range p.Colors {
		colors[i] = p.Colors[i].Hex()
	}
	doc := jsonDoc{
		Background: p.Background.Hex(),
		Foreground: p.Foreground.Hex(),
		Cursor:     p.Cursor.Hex(),
		Colors:     colors,
	}
	b, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// Kitty renders a kitty include file: the settings, one per line.
func Kitty(p palette.Palette) []byte {
	var b strings.Builder
	fmt.Fprintf(&b, "background %s\n", p.Background.Hex())
	fmt.Fprintf(&b, "foreground %s\n", p.Foreground.Hex())
	fmt.Fprintf(&b, "cursor %s\n", p.Cursor.Hex())
	fmt.Fprintf(&b, "cursor_text_color %s\n", p.Background.Hex())
	fmt.Fprintf(&b, "selection_background %s\n", p.Colors[8].Hex())
	fmt.Fprintf(&b, "selection_foreground %s\n", p.Colors[7].Hex())
	for i := range p.Colors {
		fmt.Fprintf(&b, "color%d %s\n", i, p.Colors[i].Hex())
	}
	return []byte(b.String())
}

const (
	panelHeight = 132
	swatchGap   = 6
)

// PNG renders the source image with the palette overlaid as a bottom panel.
// The panel background is the palette background, and the 16 colors fill two
// rows of eight.
func PNG(src image.Image, p palette.Palette, maxWidth int) ([]byte, error) {
	img := imaging.BoxScale(src, maxWidth)
	w := img.Bounds().Dx()
	h := img.Bounds().Dy()
	out := image.NewRGBA(image.Rect(0, 0, w, h+panelHeight))

	draw.Draw(out, image.Rect(0, 0, w, h), img, image.Point{}, draw.Src)
	draw.Draw(out, image.Rect(0, h, w, h+panelHeight), image.NewUniform(rgba(p.Background)), image.Point{}, draw.Src)

	cellW := w / 8
	cellH := panelHeight / 2
	for i := 0; i < 16; i++ {
		col, row := i%8, i/8
		x := col*cellW + swatchGap
		y := h + row*cellH + swatchGap
		r := image.Rect(x, y, x+cellW-2*swatchGap, y+cellH-2*swatchGap)
		draw.Draw(out, r, image.NewUniform(rgba(p.Colors[i])), image.Point{}, draw.Src)
	}

	var buf bytes.Buffer
	if err := png.Encode(&buf, out); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func rgba(c tcolor.RGB) stdcolor.RGBA {
	return stdcolor.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
}
