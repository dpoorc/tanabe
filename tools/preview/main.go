// Command preview renders an HTML gallery of the palettes for the images in
// img/ and testdata/. It is evaluation tooling, not part of the CLI. Run it
// from the repo root and open preview.html.
package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/dpoorc/tanabe/internal/color"
	"github.com/dpoorc/tanabe/internal/palette"
)

// The sweep axes. fidelity sweeps the image pull, floor sweeps the contrast
// floor, including 1, which is off.
var (
	fidelities = []float64{0, 0.5, 0.6, 0.8, 1.0}
	floors     = []float64{1, 2, 3, 4.5}
	comps      = []bool{false, true}
)

var combos = buildCombos()

func buildCombos() []palette.Options {
	var out []palette.Options
	for _, mode := range []string{"dark", "light"} {
		for _, style := range []string{"vivid", "tinted"} {
			for _, fid := range fidelities {
				for _, fl := range floors {
					for _, comp := range comps {
						out = append(out, palette.Options{
							Mode:          mode,
							Style:         style,
							Fidelity:      fid,
							ContrastFloor: fl,
							Compensate:    comp,
						})
					}
				}
			}
		}
	}
	return out
}

func main() {
	var files []string
	for _, g := range []string{"testdata/photos/*", "testdata/*"} {
		m, _ := filepath.Glob(g)
		files = append(files, m...)
	}
	var b strings.Builder
	head(&b)
	for _, f := range files {
		fh, err := os.Open(f)
		if err != nil {
			continue
		}
		img, _, err := image.Decode(fh)
		fh.Close()
		if err != nil {
			continue
		}
		ex := palette.Analyze(img)
		fmt.Fprintf(&b, "<section class=\"card\">\n")
		fmt.Fprintf(&b, "<img src=\"%s\" loading=\"lazy\">\n", f)
		fmt.Fprintf(&b, "<div class=\"meta\">%s<br><span>%dx%d</span></div>\n", f, img.Bounds().Dx(), img.Bounds().Dy())
		for _, opt := range combos {
			p := palette.Build(ex, opt)
			fmt.Fprintf(&b, "<div class=\"combo\" data-mode=\"%s\" data-style=\"%s\" data-fidelity=\"%.1f\" data-floor=\"%.1f\" data-comp=\"%t\">\n", opt.Mode, opt.Style, opt.Fidelity, opt.ContrastFloor, opt.Compensate)
			swatches(&b, p, opt.ContrastFloor)
			termMock(&b, p)
			fmt.Fprintf(&b, "</div>\n")
		}
		fmt.Fprintf(&b, "</section>\n")
	}
	tail(&b)
	if err := os.WriteFile("preview.html", []byte(b.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("wrote preview.html (%d images)\n", len(files))
}

func head(b *strings.Builder) {
	b.WriteString(`<!doctype html><html><head><meta charset="utf-8"><title>Tanabe preview</title>
<style>
body{font:14px/1.5 system-ui,sans-serif;background:#16161a;color:#e6e6e6;margin:0;padding:24px}
h1{font-weight:600}
#controls{position:sticky;top:0;background:#16161a;padding:10px 0;z-index:2;border-bottom:1px solid #333}
.card{display:grid;grid-template-columns:420px 1fr;gap:16px;align-items:start;border:1px solid #2a2a2e;border-radius:8px;padding:14px;margin:14px 0}
.card img{max-width:420px;max-height:260px;object-fit:cover;border-radius:6px}
.meta{grid-column:1;color:#9aa0a6;font-family:monospace;font-size:12px}
.combo{grid-column:2}
.sw{display:flex;flex-wrap:wrap;gap:4px;margin-bottom:8px}
.sw div{width:56px;height:44px;border-radius:4px;display:flex;align-items:flex-end;justify-content:center;font:10px monospace;color:#000;background:#fff;mix-blend-mode:normal}
.term{font:13px/1.45 "DejaVu Sans Mono",monospace;padding:10px;border-radius:6px;white-space:pre-wrap}
.low{outline:2px solid #ff4d4d}
</style></head><body>
<h1>Tanabe preview</h1>
<div id="controls">mode <select id="mode"><option>dark</option><option>light</option></select>
style <select id="style"><option>vivid</option><option>tinted</option></select>
 fidelity <select id="fidelity">`)
	for _, f := range fidelities {
		fmt.Fprintf(b, "<option>%.1f</option>", f)
	}
	b.WriteString(`</select>
 floor <select id="floor">`)
	for _, f := range floors {
		fmt.Fprintf(b, "<option>%.1f</option>", f)
	}
	b.WriteString(`</select>
 compensate <select id="comp"><option value="false">off</option><option value="true">on</option></select></div>
`)
}

func tail(b *strings.Builder) {
	b.WriteString(`<script>
function apply(){const m=document.getElementById('mode').value,s=document.getElementById('style').value,f=document.getElementById('fidelity').value,l=document.getElementById('floor').value,c=document.getElementById('comp').value;
document.querySelectorAll('.combo').forEach(e=>{e.style.display=(e.dataset.mode===m&&e.dataset.style===s&&e.dataset.fidelity===f&&e.dataset.floor===l&&e.dataset.comp===c)?'grid':'none';});}
document.getElementById('mode').onchange=apply;document.getElementById('style').onchange=apply;document.getElementById('fidelity').onchange=apply;document.getElementById('floor').onchange=apply;document.getElementById('comp').onchange=apply;
document.getElementById('fidelity').value='0.8';document.getElementById('floor').value='4.5';document.getElementById('comp').value='true';apply();
</script></body></html>
`)
}

func swatches(b *strings.Builder, p palette.Palette, floor float64) {
	fmt.Fprintf(b, "<div class=\"sw\">\n")
	for i, c := range p.Colors {
		low := ""
		if i >= 1 && i <= 6 {
			if color.Contrast(c, p.Background) < floor {
				low = " low"
			}
		}
		fmt.Fprintf(b, "<div class=\"%s\" style=\"background:%s\" title=\"color%d %s\">%s</div>\n",
			strings.TrimSpace(low), c.Hex(), i, c.Hex(), c.Hex())
	}
	fmt.Fprintf(b, "</div>\n")
}

func termMock(b *strings.Builder, p palette.Palette) {
	c := func(i int) string { return p.Colors[i].Hex() }
	fmt.Fprintf(b, "<div class=\"term\" style=\"background:%s;color:%s\">", p.Background.Hex(), p.Foreground.Hex())
	fmt.Fprintf(b, "<span style=\"color:%s\">error:</span> cannot open /etc/thing: <span style=\"color:%s\">permission denied</span>\n", c(1), c(1))
	fmt.Fprintf(b, "<span style=\"color:%s\">success:</span> build finished in <span style=\"color:%s\">3.2s</span>\n", c(2), c(3))
	fmt.Fprintf(b, "<span style=\"color:%s\">warning:</span> deprecated option on line <span style=\"color:%s\">42</span>\n", c(3), c(4))
	fmt.Fprintf(b, "<span style=\"color:%s\">info:</span> workspace <span style=\"color:%s\">/home/zaki</span> <span style=\"color:%s\">branch main</span>\n", c(4), c(4), c(5))
	fmt.Fprintf(b, "<span style=\"color:%s\">- removed line</span>\n", c(1))
	fmt.Fprintf(b, "<span style=\"color:%s\">+ added line</span>\n", c(2))
	fmt.Fprintf(b, "<span style=\"color:%s\">dir/</span>  <span style=\"color:%s\">file.txt</span>  <span style=\"color:%s\">archive.tar.gz</span>  <span style=\"color:%s\">run.sh</span>\n", c(4), c(7), c(5), c(2))
	fmt.Fprintf(b, "<span style=\"color:%s\">bright</span> <span style=\"color:%s\">bright</span> <span style=\"color:%s\">bright</span> <span style=\"color:%s\">bright</span> <span style=\"color:%s\">bright</span> <span style=\"color:%s\">bright</span>\n", c(9), c(10), c(11), c(12), c(13), c(14))
	fmt.Fprintf(b, "</div>\n")
}
