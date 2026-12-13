// Command shrink makes committed test images from the large photos in
// testdata/photos-large/. It searches for the longest side that lands near
// the size budget, and writes a JPEG to testdata/photos/. Run it from the repo
// root.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
)

const (
	targetBytes = 300 * 1024
	quality     = 87
	interMax    = 2560 // intermediate side, large enough for the search
	minSide     = 256
)

func main() {
	if err := os.MkdirAll("testdata/photos", 0o755); err != nil {
		panic(err)
	}
	files, _ := filepath.Glob("testdata/photos-large/*")
	for _, f := range files {
		src, err := open(f)
		if err != nil {
			fmt.Fprintln(os.Stderr, "skip", f, err)
			continue
		}
		inter := boxScale(src, interMax)
		lo, hi := minSide, inter.Bounds().Dx()
		if d := inter.Bounds().Dy(); d > hi {
			hi = d
		}
		var best *image.RGBA
		bestSize := 0
		for iter := 0; iter < 12 && lo <= hi; iter++ {
			mid := (lo + hi) / 2
			scaled := boxScale(inter, mid)
			n := encodeSize(scaled)
			if n <= targetBytes {
				if scaled.Bounds().Dx()*scaled.Bounds().Dy() > 0 {
					best, bestSize = scaled, n
				}
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		if best == nil {
			best = boxScale(inter, minSide)
			bestSize = encodeSize(best)
		}
		base := strings.TrimSuffix(filepath.Base(f), filepath.Ext(f)) + ".jpg"
		out := filepath.Join("testdata/photos", base)
		w, err := os.Create(out)
		if err != nil {
			panic(err)
		}
		if err := jpeg.Encode(w, best, &jpeg.Options{Quality: quality}); err != nil {
			panic(err)
		}
		w.Close()
		fmt.Printf("%-52s %4dx%-4d %6.1f KiB\n", base, best.Bounds().Dx(), best.Bounds().Dy(), float64(bestSize)/1024)
	}
}

func encodeSize(img image.Image) int {
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality})
	return buf.Len()
}

func open(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	return img, err
}

// boxScale downscales by averaging each destination pixel's source rectangle.
// It keeps the standard library only, so the module needs no dependencies.
func boxScale(src image.Image, maxSide int) *image.RGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	scale := 1.0
	if sw > sh {
		scale = float64(maxSide) / float64(sw)
	} else {
		scale = float64(maxSide) / float64(sh)
	}
	if scale > 1 {
		scale = 1
	}
	dw, dh := int(float64(sw)*scale), int(float64(sh)*scale)
	if dw < 1 {
		dw = 1
	}
	if dh < 1 {
		dh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, dw, dh))
	for y := 0; y < dh; y++ {
		sy0 := b.Min.Y + y*sh/dh
		sy1 := b.Min.Y + (y+1)*sh/dh
		if sy1 <= sy0 {
			sy1 = sy0 + 1
		}
		for x := 0; x < dw; x++ {
			sx0 := b.Min.X + x*sw/dw
			sx1 := b.Min.X + (x+1)*sw/dw
			if sx1 <= sx0 {
				sx1 = sx0 + 1
			}
			var r, g, bl, al, n uint64
			for yy := sy0; yy < sy1; yy++ {
				for xx := sx0; xx < sx1; xx++ {
					cr, cg, cb, ca := src.At(xx, yy).RGBA()
					r += uint64(cr)
					g += uint64(cg)
					bl += uint64(cb)
					al += uint64(ca)
					n++
				}
			}
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8(r / n >> 8),
				G: uint8(g / n >> 8),
				B: uint8(bl / n >> 8),
				A: uint8(al / n >> 8),
			})
		}
	}
	return dst
}
