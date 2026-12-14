package palette_test

import (
	"encoding/json"
	"flag"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/dpoorc/tanabe/internal/palette"
	"github.com/dpoorc/tanabe/internal/render"
)

// tolerance is the maximum per channel difference. The Go JPEG decoder and the
// float math can drift by one or two units between Go versions and platforms,
// so the goldens compare with a small tolerance instead of exact bytes.
const tolerance = 3

var update = flag.Bool("update", false, "update the golden files")

type doc struct {
	Background string   `json:"background"`
	Foreground string   `json:"foreground"`
	Cursor     string   `json:"cursor"`
	Colors     []string `json:"colors"`
}

// TestGolden pins the dark vivid palette for each committed test image. Run
// with -update to regenerate after an intended change.
func TestGolden(t *testing.T) {
	var files []string
	for _, g := range []string{"../../testdata/photos/*.jpg", "../../testdata/*.png"} {
		m, _ := filepath.Glob(g)
		files = append(files, m...)
	}
	if len(files) == 0 {
		t.Skip("no test images")
	}
	goldenDir := "../../testdata/golden"
	if *update {
		if err := os.MkdirAll(goldenDir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range files {
		f := f
		t.Run(filepath.Base(f), func(t *testing.T) {
			fh, err := os.Open(f)
			if err != nil {
				t.Fatal(err)
			}
			img, _, err := image.Decode(fh)
			fh.Close()
			if err != nil {
				t.Fatal(err)
			}
			p := palette.Build(palette.Analyze(img), palette.Options{
				Mode:          "dark",
				Style:         "vivid",
				Fidelity:      palette.DefaultFidelity,
				ContrastFloor: palette.DefaultContrastFloor,
				Compensate:    palette.DefaultCompensate,
			})
			gotBytes, err := render.JSON(p)
			if err != nil {
				t.Fatal(err)
			}
			gp := filepath.Join(goldenDir, filepath.Base(f)+".json")
			if *update {
				if err := os.WriteFile(gp, gotBytes, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			wantBytes, err := os.ReadFile(gp)
			if err != nil {
				t.Fatalf("read golden: %v (run with -update)", err)
			}
			var got, want doc
			if err := json.Unmarshal(gotBytes, &got); err != nil {
				t.Fatal(err)
			}
			if err := json.Unmarshal(wantBytes, &want); err != nil {
				t.Fatal(err)
			}
			if !closeEnough(got, want) {
				t.Errorf("palette moved by more than %d per channel:\n got: %s\nwant: %s", tolerance, gotBytes, wantBytes)
			}
		})
	}
}

func closeEnough(a, b doc) bool {
	if !hexClose(a.Background, b.Background) || !hexClose(a.Foreground, b.Foreground) || !hexClose(a.Cursor, b.Cursor) {
		return false
	}
	if len(a.Colors) != len(b.Colors) {
		return false
	}
	for i := range a.Colors {
		if !hexClose(a.Colors[i], b.Colors[i]) {
			return false
		}
	}
	return true
}

func hexClose(a, b string) bool {
	ar, ag, ab, ok1 := parseHex(a)
	br, bg, bb, ok2 := parseHex(b)
	if !ok1 || !ok2 {
		return a == b
	}
	return abs(ar-br) <= tolerance && abs(ag-bg) <= tolerance && abs(ab-bb) <= tolerance
}

func parseHex(s string) (int, int, int, bool) {
	if len(s) != 7 || s[0] != '#' {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(s[1:], 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return int(v>>16) & 0xff, int(v>>8) & 0xff, int(v) & 0xff, true
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}
