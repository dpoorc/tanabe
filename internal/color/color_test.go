package color

import "testing"

func almost(a, b, tol float64) bool {
	d := a - b
	if d < 0 {
		d = -d
	}
	return d <= tol
}

func TestSRGBRedHue(t *testing.T) {
	if got := SRGBToOklch(RGB{0xff, 0, 0}).H; !almost(got, 29.2, 0.5) {
		t.Fatalf("red Oklch hue = %v, want 29.2", got)
	}
}

func TestRoundTrip(t *testing.T) {
	for _, c := range []RGB{{0xff, 0, 0}, {0, 0xff, 0}, {0, 0, 0xff}, {0xcc, 0x04, 0x03}, {128, 128, 128}} {
		back := OklchToSRGB(SRGBToOklch(c))
		if back != c {
			t.Fatalf("round trip %v -> %v", c, back)
		}
	}
}

func TestContrast(t *testing.T) {
	if got := Contrast(RGB{0, 0, 0}, RGB{255, 255, 255}); !almost(got, 21, 0.1) {
		t.Fatalf("black/white contrast = %v, want 21", got)
	}
}

func TestHex(t *testing.T) {
	if got := (RGB{0xcc, 0x04, 0x03}).Hex(); got != "#cc0403" {
		t.Fatalf("Hex = %q", got)
	}
}
