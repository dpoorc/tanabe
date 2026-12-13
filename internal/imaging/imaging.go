// Package imaging holds the small image helpers shared by the renderer and the
// dev tools. It uses the standard library only.
package imaging

import (
	"image"
	"image/color"
	"image/draw"
)

// CropRatio center-crops src to the given aspect ratio and returns the
// largest such rectangle.
func CropRatio(src image.Image, ratioW, ratioH int) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	target := float64(ratioW) / float64(ratioH)
	var cw, ch int
	if float64(w)/float64(h) > target {
		ch = h
		cw = int(float64(h) * target)
	} else {
		cw = w
		ch = int(float64(w) / target)
	}
	x0 := b.Min.X + (w-cw)/2
	y0 := b.Min.Y + (h-ch)/2
	dst := image.NewRGBA(image.Rect(0, 0, cw, ch))
	draw.Draw(dst, dst.Bounds(), src, image.Pt(x0, y0), draw.Src)
	return dst
}

// BoxScale downscales src so its longest side is maxSide. It averages each
// destination pixel's source rectangle. If src is already small enough, it is
// returned unchanged.
func BoxScale(src image.Image, maxSide int) *image.RGBA {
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
