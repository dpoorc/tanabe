package palette_test

import (
	"bytes"
	"flag"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/dpoorc/tanabe/internal/palette"
	"github.com/dpoorc/tanabe/internal/render"
)

var update = flag.Bool("update", false, "update the golden files")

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
			p := palette.Build(palette.Analyze(img), palette.Options{Mode: "dark", Style: "vivid"})
			got, err := render.JSON(p)
			if err != nil {
				t.Fatal(err)
			}
			gp := filepath.Join(goldenDir, filepath.Base(f)+".json")
			if *update {
				if err := os.WriteFile(gp, got, 0o644); err != nil {
					t.Fatal(err)
				}
				return
			}
			want, err := os.ReadFile(gp)
			if err != nil {
				t.Fatalf("read golden: %v (run with -update)", err)
			}
			if !bytes.Equal(got, want) {
				t.Errorf("palette changed:\n got: %s\nwant: %s", got, want)
			}
		})
	}
}
