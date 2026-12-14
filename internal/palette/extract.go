package palette

import (
	"image"
	"image/color"
	"math"
	"runtime"
	"sync"

	col "github.com/dpoorc/tanabe/internal/color"
)

const (
	bins          = 720
	driftCap      = 17.0
	falloffSigma  = 10.0
	seedChromaMin = 0.02
)

// Extract is the result of the image scan.
type Extract struct {
	// SeedH is the dominant hue in degrees. It is -1 when the image has too
	// little chroma for the hue to be meaningful.
	SeedH float64
	// SeedL is the mean Oklab lightness, from 0 to 1.
	SeedL float64
	// SeedChroma is the mean Oklch chroma.
	SeedChroma float64
	// AnchorL is the weighted mean Oklab lightness of each hue family, in
	// Anchors order. It is valid when Weight[i] is above zero.
	AnchorL [6]float64
	// AnchorC is the weighted mean Oklch chroma of each hue family.
	AnchorC [6]float64
	// Drift is the applied hue drift per anchor, in degrees, in Anchors order.
	Drift [6]float64
	// Weight is the total claimed weight per anchor.
	Weight [6]float64
	// Count is the number of chromatic pixels in each hue family.
	Count [6]int64
	// Pixels is the number of image pixels that the scan read.
	Pixels int64
}

// The scale used to keep the accumulation in fixed point integers. Integer
// addition is associative, so the total does not depend on the worker count
// or the merge order. Floating point would drift with the row partition.
const weightScale = 1e9

type acc struct {
	hist [bins]int64
	lum  [bins]int64
	chr  [bins]int64
	cnt  [bins]int64
	sumL int64
	sumC int64
	n    int64
}

func (a *acc) add(r, g, b uint8) {
	c := col.SRGBToOklch(col.RGB{R: r, G: g, B: b})
	bin := int(c.H / 360 * bins)
	if bin < 0 {
		bin = 0
	}
	if bin >= bins {
		bin = bins - 1
	}
	// Weight by the cube of the chroma, so a vivid patch outweighs a
	// large muted area of the same hue family. The lightness and the chroma
	// ride the same weight, so the family means describe its vivid pixels.
	w := c.C * c.C * c.C
	a.hist[bin] += int64(w * weightScale)
	a.lum[bin] += int64(w * c.L * weightScale)
	a.chr[bin] += int64(w * c.C * weightScale)
	a.cnt[bin]++
	a.sumL += int64(c.L * 1e6)
	a.sumC += int64(c.C * 1e6)
	a.n++
}

// Analyze scans an image and returns the seed and the anchor drift. It reads
// raw pixels for the common image types and falls back to At for the rest.
func Analyze(img image.Image) Extract {
	b := img.Bounds()
	h := b.Dy()
	workers := runtime.NumCPU()
	if workers > h {
		workers = h
	}
	if workers < 1 {
		workers = 1
	}
	parts := make([]acc, workers)
	var wg sync.WaitGroup
	rows := (h + workers - 1) / workers
	for i := 0; i < workers; i++ {
		y0 := b.Min.Y + i*rows
		y1 := y0 + rows
		if y1 > b.Max.Y {
			y1 = b.Max.Y
		}
		if y0 >= y1 {
			continue
		}
		wg.Add(1)
		go func(i, y0, y1 int) {
			defer wg.Done()
			scan(img, y0, y1, &parts[i])
		}(i, y0, y1)
	}
	wg.Wait()

	var total acc
	for i := range parts {
		for j := range total.hist {
			total.hist[j] += parts[i].hist[j]
			total.lum[j] += parts[i].lum[j]
			total.chr[j] += parts[i].chr[j]
			total.cnt[j] += parts[i].cnt[j]
		}
		total.sumL += parts[i].sumL
		total.sumC += parts[i].sumC
		total.n += parts[i].n
	}
	var ex Extract
	if total.n == 0 {
		ex.SeedH = -1
		return ex
	}
	ex.SeedL = float64(total.sumL) / float64(total.n) / 1e6
	ex.SeedChroma = float64(total.sumC) / float64(total.n) / 1e6

	var sc, ss float64
	for j, w := range total.hist {
		if w == 0 {
			continue
		}
		wf := float64(w)
		rad := ((float64(j) + 0.5) / bins * 360) * math.Pi / 180
		sc += wf * math.Cos(rad)
		ss += wf * math.Sin(rad)
	}
	ex.SeedH = math.Atan2(ss, sc) * 180 / math.Pi
	if ex.SeedH < 0 {
		ex.SeedH += 360
	}
	if ex.SeedChroma < seedChromaMin {
		ex.SeedH = -1
	}

	var ccos, csin, aW, aLW, aCW [6]float64
	var aN [6]int64
	for j, w := range total.hist {
		if w == 0 {
			continue
		}
		hue := (float64(j) + 0.5) / bins * 360
		ai, d := nearestAnchor(hue)
		// A Gaussian falloff keeps the mean near the anchor. The old linear
		// 60 degree falloff pulled red toward the orange skin and hair.
		g := math.Exp(-(d * d) / (2 * falloffSigma * falloffSigma))
		wf := float64(w) * g
		rad := hue * math.Pi / 180
		ccos[ai] += wf * math.Cos(rad)
		csin[ai] += wf * math.Sin(rad)
		aW[ai] += wf
		aLW[ai] += float64(total.lum[j]) * g
		aCW[ai] += float64(total.chr[j]) * g
		aN[ai] += total.cnt[j]
	}
	for i := 0; i < 6; i++ {
		ex.Weight[i] = aW[i]
		ex.Count[i] = aN[i]
		if aW[i] == 0 {
			continue
		}
		ex.AnchorL[i] = aLW[i] / aW[i]
		ex.AnchorC[i] = aCW[i] / aW[i]
		mh := math.Atan2(csin[i], ccos[i]) * 180 / math.Pi
		ex.Drift[i] = clampFloat(angSigned(mh, Anchors[i].Hue), -driftCap, driftCap)
	}
	ex.Pixels = total.n
	return ex
}

func scan(img image.Image, y0, y1 int, a *acc) {
	b := img.Bounds()
	switch m := img.(type) {
	case *image.RGBA:
		for y := y0; y < y1; y++ {
			row := m.Pix[(y-m.Rect.Min.Y)*m.Stride:]
			for x := b.Min.X; x < b.Max.X; x++ {
				i := (x - m.Rect.Min.X) * 4
				r, g, bl, al := row[i], row[i+1], row[i+2], row[i+3]
				if al == 0 {
					continue
				}
				if al < 255 {
					r = uint8(uint32(r) * 255 / uint32(al))
					g = uint8(uint32(g) * 255 / uint32(al))
					bl = uint8(uint32(bl) * 255 / uint32(al))
				}
				a.add(r, g, bl)
			}
		}
	case *image.NRGBA:
		for y := y0; y < y1; y++ {
			row := m.Pix[(y-m.Rect.Min.Y)*m.Stride:]
			for x := b.Min.X; x < b.Max.X; x++ {
				i := (x - m.Rect.Min.X) * 4
				if row[i+3] == 0 {
					continue
				}
				a.add(row[i], row[i+1], row[i+2])
			}
		}
	case *image.YCbCr:
		for y := y0; y < y1; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl := color.YCbCrToRGB(m.Y[m.YOffset(x, y)], m.Cb[m.COffset(x, y)], m.Cr[m.COffset(x, y)])
				a.add(r, g, bl)
			}
		}
	default:
		for y := y0; y < y1; y++ {
			for x := b.Min.X; x < b.Max.X; x++ {
				r, g, bl, al := img.At(x, y).RGBA()
				if al == 0 {
					continue
				}
				a.add(uint8(r>>8), uint8(g>>8), uint8(bl>>8))
			}
		}
	}
}

func nearestAnchor(hue float64) (int, float64) {
	best, bd := 0, math.MaxFloat64
	for i, a := range Anchors {
		d := angDist(hue, a.Hue)
		if d < bd {
			bd, best = d, i
		}
	}
	return best, bd
}

func angDist(a, b float64) float64 {
	d := math.Abs(a - b)
	if d > 180 {
		d = 360 - d
	}
	return d
}

func angSigned(a, b float64) float64 {
	d := a - b
	for d > 180 {
		d -= 360
	}
	for d < -180 {
		d += 360
	}
	return d
}

func clampFloat(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
