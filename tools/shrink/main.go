// Command shrink makes committed test images from the large photos in
// testdata/photos-large/. It searches for the longest side that lands near
// the size budget, and writes a JPEG to testdata/photos/. Run it from the repo
// root.
package main

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/dpoorc/tanabe/internal/imaging"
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
		inter := imaging.BoxScale(src, interMax)
		lo, hi := minSide, inter.Bounds().Dx()
		if d := inter.Bounds().Dy(); d > hi {
			hi = d
		}
		var best *image.RGBA
		bestSize := 0
		for iter := 0; iter < 12 && lo <= hi; iter++ {
			mid := (lo + hi) / 2
			scaled := imaging.BoxScale(inter, mid)
			n := encodeSize(scaled)
			if n <= targetBytes {
				best, bestSize = scaled, n
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		if best == nil {
			best = imaging.BoxScale(inter, minSide)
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
