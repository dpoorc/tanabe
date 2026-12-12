// Command analyze compares two extraction methods on a set of images.
//
//	A: a chroma-weighted hue histogram in Oklch.
//	B: median cut over a coarse RGB cube, then assign the boxes to anchors.
//
// It is throwaway prototype tooling. Run it from the repo root.
package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"math"
	"os"
	"sort"
	"time"
)

var lin [256]float64

func init() {
	for i := 0; i < 256; i++ {
		c := float64(i) / 255.0
		if c <= 0.04045 {
			lin[i] = c / 12.92
		} else {
			lin[i] = math.Pow((c+0.055)/1.055, 2.4)
		}
	}
}

func oklch(r, g, b uint8) (L, C, H float64) {
	R, G, B := lin[r], lin[g], lin[b]
	l := 0.4122214708*R + 0.5363325363*G + 0.0514459929*B
	m := 0.2119034982*R + 0.6806995451*G + 0.1073969566*B
	s := 0.0883024619*R + 0.2817188376*G + 0.6299787005*B
	l_ := math.Cbrt(l)
	m_ := math.Cbrt(m)
	s_ := math.Cbrt(s)
	L = 0.2104542553*l_ + 0.7936177850*m_ - 0.0040720468*s_
	A := 1.9779984951*l_ - 2.4285922050*m_ + 0.4505937099*s_
	Bb := 0.0259040371*l_ + 0.7827717662*m_ - 0.8086757660*s_
	C = math.Hypot(A, Bb)
	H = math.Atan2(Bb, A) * 180 / math.Pi
	if H < 0 {
		H += 360
	}
	return
}

type anchor struct {
	name string
	h    float64
}

var canonical = []struct {
	name    string
	r, g, b uint8
}{
	{"red", 0xcc, 0x04, 0x03},
	{"green", 0x19, 0xcb, 0x00},
	{"yellow", 0xce, 0xcb, 0x00},
	{"blue", 0x0d, 0x73, 0xcc},
	{"magenta", 0xcb, 0x1e, 0xd1},
	{"cyan", 0x0d, 0xcd, 0xcd},
}

const window = 12.0

func angDiff(a, b float64) float64 {
	d := math.Abs(a - b)
	if d > 180 {
		d = 360 - d
	}
	return d
}

func buildAnchors() []anchor {
	out := make([]anchor, 0, len(canonical))
	for _, c := range canonical {
		_, _, h := oklch(c.r, c.g, c.b)
		out = append(out, anchor{c.name, h})
	}
	return out
}

// methodA is the chroma-weighted hue histogram.
type aResult struct {
	seedH, seedL, totalW float64
	perAnchor            map[string]struct {
		peakH, meanH, peakW, share float64
	}
}

const bins = 720

func methodA(img image.Image) aResult {
	var hist [bins]float64
	var sumCos, sumSin, sumW, sumL float64
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			rr, gg, bb := uint8(r>>8), uint8(g>>8), uint8(bl>>8)
			L, C, H := oklch(rr, gg, bb)
			bin := int(H/360*bins) % bins
			hist[bin] += C
			rad := H * math.Pi / 180
			sumCos += C * math.Cos(rad)
			sumSin += C * math.Sin(rad)
			sumW += C
			sumL += L
		}
	}
	res := aResult{totalW: sumW, perAnchor: map[string]struct {
		peakH, meanH, peakW, share float64
	}{}}
	res.seedH = math.Atan2(sumSin, sumCos) * 180 / math.Pi
	if res.seedH < 0 {
		res.seedH += 360
	}
	n := float64(b.Dx() * b.Dy())
	if n > 0 {
		res.seedL = sumL / n
	}
	for _, a := range buildAnchors() {
		lo := int((a.h - window) / 360 * bins)
		hi := int((a.h + window) / 360 * bins)
		var wsum, ccos, csin, peak, peakH float64
		for i := lo; i <= hi; i++ {
			k := ((i % bins) + bins) % bins
			w := hist[k]
			center := (float64(k) + 0.5) / bins * 360
			wsum += w
			rad := center * math.Pi / 180
			ccos += w * math.Cos(rad)
			csin += w * math.Sin(rad)
			if w > peak {
				peak = w
				peakH = center
			}
		}
		mh := math.Atan2(csin, ccos) * 180 / math.Pi
		if mh < 0 {
			mh += 360
		}
		share := 0.0
		if sumW > 0 {
			share = wsum / sumW * 100
		}
		res.perAnchor[a.name] = struct {
			peakH, meanH, peakW, share float64
		}{peakH, mh, peak, share}
	}
	return res
}

// methodB is median cut over a coarse RGB cube.
type cell struct {
	r, g, b uint8
	count   float64
}

func methodB(img image.Image, nboxes int) map[string]float64 {
	var cube [32][32][32]float64
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, _ := img.At(x, y).RGBA()
			cube[r>>11][g>>11][bl>>11]++
		}
	}
	var cells []cell
	for r := 0; r < 32; r++ {
		for g := 0; g < 32; g++ {
			for bl := 0; bl < 32; bl++ {
				if cube[r][g][bl] > 0 {
					cells = append(cells, cell{uint8(r*8 + 4), uint8(g*8 + 4), uint8(bl*8 + 4), cube[r][g][bl]})
				}
			}
		}
	}
	boxes := medianCut(cells, nboxes)
	sums := map[string]float64{}
	weights := map[string]float64{}
	for _, box := range boxes {
		var sr, sg, sb, sw float64
		for _, c := range box.cells {
			sr += float64(c.r) * c.count
			sg += float64(c.g) * c.count
			sb += float64(c.b) * c.count
			sw += c.count
		}
		if sw == 0 {
			continue
		}
		r, g, bl := uint8(sr/sw), uint8(sg/sw), uint8(sb/sw)
		_, C, H := oklch(r, g, bl)
		for _, a := range buildAnchors() {
			if angDiff(H, a.h) <= window {
				sums[a.name] += H * sw * (0.5 + C)
				weights[a.name] += sw * (0.5 + C)
			}
		}
	}
	out := map[string]float64{}
	for name, w := range weights {
		if w > 0 {
			out[name] = sums[name] / w
		}
	}
	return out
}

type box struct {
	cells []cell
}

func medianCut(cells []cell, n int) []box {
	boxes := []box{{cells}}
	for len(boxes) < n {
		// pick the box with the widest channel range
		bi, bc, bspan := -1, 0, -1
		for i, bx := range boxes {
			if len(bx.cells) < 2 {
				continue
			}
			minv := [3]int{255, 255, 255}
			maxv := [3]int{0, 0, 0}
			for _, c := range bx.cells {
				v := [3]int{int(c.r), int(c.g), int(c.b)}
				for k := 0; k < 3; k++ {
					if v[k] < minv[k] {
						minv[k] = v[k]
					}
					if v[k] > maxv[k] {
						maxv[k] = v[k]
					}
				}
			}
			for k := 0; k < 3; k++ {
				if maxv[k]-minv[k] > bspan {
					bspan = maxv[k] - minv[k]
					bi = i
					bc = k
				}
			}
		}
		if bi < 0 || bspan <= 0 {
			break
		}
		bb := boxes[bi]
		ch := bc
		sort.Slice(bb.cells, func(i, j int) bool {
			vi := [3]int{int(bb.cells[i].r), int(bb.cells[i].g), int(bb.cells[i].b)}[ch]
			vj := [3]int{int(bb.cells[j].r), int(bb.cells[j].g), int(bb.cells[j].b)}[ch]
			return vi < vj
		})
		var total, run float64
		for _, c := range bb.cells {
			total += c.count
		}
		split := 0
		for i, c := range bb.cells {
			run += c.count
			if run >= total/2 {
				split = i + 1
				break
			}
		}
		if split <= 0 || split >= len(bb.cells) {
			break
		}
		boxes = append(boxes[:bi], boxes[bi+1:]...)
		boxes = append(boxes, box{bb.cells[:split]}, box{bb.cells[split:]})
	}
	return boxes
}

func main() {
	fmt.Println("canonical anchors in Oklch:")
	for _, a := range buildAnchors() {
		fmt.Printf("  %-8s H=%6.1f\n", a.name, a.h)
	}
	fmt.Println()

	paths := os.Args[1:]
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			fmt.Println("skip", p, err)
			continue
		}
		t0 := time.Now()
		img, _, err := image.Decode(f)
		f.Close()
		if err != nil {
			fmt.Println("skip", p, err)
			continue
		}
		dec := time.Since(t0)
		t1 := time.Now()
		a := methodA(img)
		an := time.Since(t1)
		fmt.Printf("=== %s  (%dx%d)  decode=%v analyze=%v total=%v\n", p, img.Bounds().Dx(), img.Bounds().Dy(), dec.Round(time.Millisecond), an.Round(time.Millisecond), (dec + an).Round(time.Millisecond))
		fmt.Printf("    seedH=%6.1f seedL=%.3f totalChroma=%.0f\n", a.seedH, a.seedL, a.totalW)
		for _, an := range buildAnchors() {
			r := a.perAnchor[an.name]
			fmt.Printf("    A %-8s peak=%6.1f@H=%6.1f mean=%6.1f drift=%+5.1f share=%5.2f%%\n", an.name, r.peakW, r.peakH, r.meanH, angSigned(r.meanH, an.h), r.share)
		}
		if len(a.perAnchor) > 0 {
			bm := methodB(img, 16)
			for _, an := range buildAnchors() {
				if h, ok := bm[an.name]; ok {
					fmt.Printf("    B %-8s mean=%6.1f drift=%+5.1f\n", an.name, h, angSigned(h, an.h))
				} else {
					fmt.Printf("    B %-8s none\n", an.name)
				}
			}
		}
		fmt.Println()
	}
}

func angSigned(x, ref float64) float64 {
	d := x - ref
	for d > 180 {
		d -= 360
	}
	for d < -180 {
		d += 360
	}
	return d
}
