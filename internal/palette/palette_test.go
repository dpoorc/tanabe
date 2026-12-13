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
		if c := col.Contrast(p.Colors[1+i], p.Background); c < 3.0 {
			t.Fatalf("%s: contrast %.2f", Anchors[i].Name, c)
		}
		if c := col.Contrast(p.Colors[1+i], p.Background); c < 3.0 {
			t.Fatalf("%s bright: contrast %.2f", Anchors[i].Name, c)
		}
	}
	if col.Contrast(p.Foreground, p.Background) < 4.5 {
		t.Fatalf("foreground contrast %.2f", col.Contrast(p.Foreground, p.Background))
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
