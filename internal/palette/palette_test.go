package palette

import (
	"image"
	"image/color"
	"testing"

	col "github.com/dpoorc/tanabe/internal/color"
)

func patchImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			var c color.RGBA
			switch {
			case x < 16:
				c = color.RGBA{200, 10, 10, 255}
			case x < 32:
				c = color.RGBA{10, 200, 10, 255}
			case x < 48:
				c = color.RGBA{10, 10, 200, 255}
			default:
				c = color.RGBA{40, 40, 40, 255}
			}
			img.SetRGBA(x, y, c)
		}
	}
	return img
}

func TestHueLockAndContrast(t *testing.T) {
	ex := Analyze(patchImage())
	p := Build(ex, Options{})
	for i := 0; i < 6; i++ {
		want := Anchors[i].Hue + ex.Drift[i]
		got := col.SRGBToOklch(p.Colors[1+i]).H
		if angDist(got, want) > 1.0 {
			t.Fatalf("%s: hue %v, want %v", Anchors[i].Name, got, want)
		}
		// The slot must stay inside its cell, the half gap to the nearest
		// anchor. This holds even if the drift cap is raised past the gap,
		// because the family mean is confined to the cell.
		if d := angDist(got, Anchors[i].Hue); d > halfGapToNearest(i)+0.5 {
			t.Fatalf("%s: hue %.1f leaves its cell (max %.1f)", Anchors[i].Name, d, halfGapToNearest(i))
		}
		if c := col.Contrast(p.Colors[1+i], p.Background); c < 3.0 {
			t.Fatalf("%s: contrast %.2f", Anchors[i].Name, c)
		}
		if c := col.Contrast(p.Colors[9+i], p.Background); c < 3.0 {
			t.Fatalf("%s bright: contrast %.2f", Anchors[i].Name, c)
		}
	}
	if col.Contrast(p.Foreground, p.Background) < 4.5 {
		t.Fatalf("foreground contrast %.2f", col.Contrast(p.Foreground, p.Background))
	}
}

// halfGapToNearest is the distance from an anchor hue to the nearest anchor
// boundary, which is the midpoint between the two anchors.
func halfGapToNearest(i int) float64 {
	best := 360.0
	for j := range Anchors {
		if j == i {
			continue
		}
		if d := angDist(Anchors[i].Hue, Anchors[j].Hue); d < best {
			best = d
		}
	}
	return best / 2
}

func TestFidelityPullsToImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 64, 64))
	blue := color.RGBA{0x02, 0x43, 0x7a, 255}
	for y := 0; y < 64; y++ {
		for x := 0; x < 64; x++ {
			img.SetRGBA(x, y, blue)
		}
	}
	ex := Analyze(img)
	style := Build(ex, Options{Fidelity: 0, ContrastFloor: 2})
	image := Build(ex, Options{Fidelity: 1, ContrastFloor: 2})
	styleL := col.SRGBToOklch(style.Colors[4]).L
	imageL := col.SRGBToOklch(image.Colors[4]).L
	if imageL >= styleL {
		t.Fatalf("fidelity did not pull blue down: style %.3f, image %.3f", styleL, imageL)
	}
	if imageL > 0.45 {
		t.Fatalf("blue at full fidelity is too light: %.3f", imageL)
	}
}

func TestDeterministic(t *testing.T) {
	img := patchImage()
	a := Build(Analyze(img), Options{})
	b := Build(Analyze(img), Options{})
	if a != b {
		t.Fatal("build is not deterministic")
	}
}

func TestBlackImage(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 32, 32))
	ex := Analyze(img)
	if ex.SeedH != -1 {
		t.Fatalf("black image seed hue = %v, want -1", ex.SeedH)
	}
	p := Build(ex, Options{})
	// The six anchors must still exist.
	for i := 0; i < 6; i++ {
		if p.Colors[1+i] == (col.RGB{}) {
			t.Fatalf("%s missing on a black image", Anchors[i].Name)
		}
	}
}
