// Package render writes a palette as JSON or as a kitty include.
package render

import (
	"encoding/json"
	"fmt"
	"strings"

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
