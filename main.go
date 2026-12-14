// Command tanabe derives a semantic terminal palette from an image.
//
// Usage:
//
//	tanabe <image> [--mode dark|light] [--style vivid|tinted]
//	              [--fidelity 0..1] [--contrast-floor 1..10] [--compensate]
//	              [--format json|kitty|png] [--output <file>]
package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strconv"
	"strings"

	"github.com/dpoorc/tanabe/internal/palette"
	"github.com/dpoorc/tanabe/internal/render"
)

// version is injected at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tanabe:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `tanabe <image> [options]

  --mode   dark|light    (default dark)
  --style  vivid|tinted  (default vivid)
  --fidelity 0..1        (default 0.8, 0 = style, 1 = image)
  --contrast-floor 1..10 (default 4.5, WCAG ratio)
  --compensate           hold chroma through a contrast lift
                         (default on, --compensate=false to disable)
  --format json|kitty|png (default json)
  --output <file>        (default stdout)
  --version              print the version
`)
}

func run(args []string) error {
	opt := palette.Options{
		Fidelity:      palette.DefaultFidelity,
		ContrastFloor: palette.DefaultContrastFloor,
		Compensate:    palette.DefaultCompensate,
	}
	var (
		format    = "json"
		output    string
		imagePath string
	)
	for i := 0; i < len(args); i++ {
		a := args[i]
		name, val, hasVal := strings.Cut(a, "=")
		take := func() (string, error) {
			if hasVal {
				return val, nil
			}
			i++
			if i >= len(args) {
				return "", fmt.Errorf("flag %s needs a value", name)
			}
			return args[i], nil
		}
		var err error
		switch name {
		case "--mode":
			opt.Mode, err = take()
		case "--style":
			opt.Style, err = take()
		case "--fidelity":
			var s string
			s, err = take()
			if err == nil {
				var v float64
				if v, err = strconv.ParseFloat(s, 64); err == nil {
					if v < 0 || v > 1 {
						err = fmt.Errorf("--fidelity must be between 0 and 1")
					} else {
						opt.Fidelity = v
					}
				}
			}
		case "--contrast-floor":
			var s string
			s, err = take()
			if err == nil {
				var v float64
				if v, err = strconv.ParseFloat(s, 64); err == nil {
					if v < 1 || v > 10 {
						err = fmt.Errorf("--contrast-floor must be between 1 and 10")
					} else {
						opt.ContrastFloor = v
					}
				}
			}
		case "--compensate":
			opt.Compensate = true
			if hasVal {
				var v bool
				if v, err = strconv.ParseBool(val); err != nil {
					err = fmt.Errorf("--compensate must be true or false")
				} else {
					opt.Compensate = v
				}
			}
		case "--format":
			format, err = take()
		case "--output":
			output, err = take()
		case "--version":
			fmt.Println(version)
			return nil
		case "-h", "--help":
			usage()
			return nil
		default:
			if strings.HasPrefix(a, "-") {
				return fmt.Errorf("unknown flag %s", a)
			}
			imagePath = a
		}
		if err != nil {
			return err
		}
	}
	if imagePath == "" {
		usage()
		return fmt.Errorf("no image given")
	}
	switch opt.Mode {
	case "", "dark", "light":
	default:
		return fmt.Errorf("unknown mode %q", opt.Mode)
	}
	switch opt.Style {
	case "", "vivid", "tinted":
	default:
		return fmt.Errorf("unknown style %q", opt.Style)
	}

	f, err := os.Open(imagePath)
	if err != nil {
		return err
	}
	img, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return err
	}

	p := palette.Build(palette.Analyze(img), opt)

	var data []byte
	switch format {
	case "json":
		data, err = render.JSON(p)
	case "kitty":
		data = render.Kitty(p)
	case "png":
		data, err = render.PNG(img, p, 1600)
	default:
		return fmt.Errorf("unknown format %q", format)
	}
	if err != nil {
		return err
	}
	if output == "" {
		_, err = os.Stdout.Write(data)
		return err
	}
	return os.WriteFile(output, data, 0o644)
}
