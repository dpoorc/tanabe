// Command gen writes the edge-case test images for the extraction prototype.
// It is throwaway tooling. Run it from the repo root.
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math/rand"
	"os"
	"path/filepath"
)

const (
	w = 3840
	h = 2160
)

func save(name string, img image.Image) {
	if err := os.MkdirAll("testdata", 0o755); err != nil {
		panic(err)
	}
	f, err := os.Create(filepath.Join("testdata", name))
	if err != nil {
		panic(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		panic(err)
	}
	fmt.Println("wrote", name)
}

func solid(c color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func main() {
	save("black.png", solid(color.RGBA{0, 0, 0, 255}))
	save("white.png", solid(color.RGBA{255, 255, 255, 255}))
	save("gray.png", solid(color.RGBA{128, 128, 128, 255}))
	save("single_hue_blue.png", solid(color.RGBA{30, 80, 160, 255}))
	save("pastel.png", solid(color.RGBA{232, 216, 224, 255}))
	save("vivid.png", solid(color.RGBA{255, 0, 85, 255}))

	g := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			v := uint8(x * 255 / (w - 1))
			g.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	save("gradient_gray.png", g)

	t := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			if x < w/2 {
				t.SetRGBA(x, y, color.RGBA{20, 30, 90, 255})
			} else {
				t.SetRGBA(x, y, color.RGBA{150, 60, 20, 255})
			}
		}
	}
	save("two_tone.png", t)

	// Small color patches on a black canvas. This attacks the case where a
	// strong hue covers only a few pixels out of millions.
	rng := rand.New(rand.NewSource(42))
	s := solid(color.RGBA{0, 0, 0, 255})
	splats := []struct {
		c  color.RGBA
		sw int
		sh int
	}{
		{color.RGBA{255, 0, 0, 255}, 3, 3},
		{color.RGBA{0, 0, 255, 255}, 2, 2},
		{color.RGBA{0, 255, 0, 255}, 5, 5},
		{color.RGBA{255, 255, 0, 255}, 4, 4},
		{color.RGBA{255, 0, 255, 255}, 3, 3},
		{color.RGBA{0, 255, 255, 255}, 2, 2},
	}
	for _, sp := range splats {
		x0 := rng.Intn(w - sp.sw)
		y0 := rng.Intn(h - sp.sh)
		for y := 0; y < sp.sh; y++ {
			for x := 0; x < sp.sw; x++ {
				s.SetRGBA(x0+x, y0+y, sp.c)
			}
		}
	}
	save("splatter.png", s)
}
