// Command tanabe derives a semantic terminal palette from an image.
//
// Usage:
//
//	tanabe <image> [--mode dark|light] [--style vivid|tinted]
//	              [--format json|kitty|png] [--output <file>]
package main

import (
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"strings"

	"github.com/dpoorc/tanabe/internal/palette"
	"github.com/dpoorc/tanabe/internal/render"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "tanabe:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `tanabe <image> [options]

  --mode   dark|light   (default dark)
  --style  vivid|tinted (default vivid)
  --format json|kitty|png (default json)
  --output <file>       (default stdout)
`)
}

func run(args []string) error {
	var (
		opt       palette.Options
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
		case "--format":
			format, err = take()
		case "--output":
			output, err = take()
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
