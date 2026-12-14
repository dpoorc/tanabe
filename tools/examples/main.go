// Command examples writes the README palette images to docs/assets/. It calls
// the same PNG renderer as the CLI. Run it from the repo root.
package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"

	"github.com/dpoorc/tanabe/internal/imaging"
	"github.com/dpoorc/tanabe/internal/palette"
	"github.com/dpoorc/tanabe/internal/render"
)

type example struct {
	name  string
	path  string
	mode  string
	style string
}

var examples = []example{
	{"lake-dark-vivid", "testdata/photos/szczehoo-lake-10582410.jpg", "dark", "vivid"},
	{"rose-dark-vivid", "testdata/photos/neelam279-rose-10586682.jpg", "dark", "vivid"},
	{"tunnel-dark-tinted", "testdata/photos/dariuszsankowski-tunnel-957963.jpg", "dark", "tinted"},
	{"castle-light-vivid", "testdata/photos/tama66-castle-10573188.jpg", "light", "vivid"},
}

func main() {
	if err := os.MkdirAll("docs/assets", 0o755); err != nil {
		panic(err)
	}
	for _, e := range examples {
		f, err := os.Open(e.path)
		if err != nil {
			panic(err)
		}
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			panic(err)
		}
		img = imaging.CropRatio(img, 16, 9)
		p := palette.Build(palette.Analyze(img), palette.Options{
			Mode:          e.mode,
			Style:         e.style,
			Fidelity:      palette.DefaultFidelity,
			ContrastFloor: palette.DefaultContrastFloor,
			Compensate:    palette.DefaultCompensate,
		})
		data, err := render.PNG(img, p, 1000)
		if err != nil {
			panic(err)
		}
		out := "docs/assets/" + e.name + ".png"
		if err := os.WriteFile(out, data, 0o644); err != nil {
			panic(err)
		}
		fmt.Printf("%-28s %5d KiB\n", out, len(data)/1024)
	}
}
