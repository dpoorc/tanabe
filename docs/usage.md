# Usage

```
tanabe <image> [--mode dark|light] [--style vivid|tinted]
              [--fidelity 0..1] [--contrast-floor 1..10] [--compensate[=false]]
              [--format json|kitty|png] [--output <file>]
```

The image is any file that the Go image packages decode: PNG, JPEG, or WebP.

## Flags

| Flag | Values | Default | Note |
| --- | --- | --- | --- |
| `--mode` | `dark`, `light` | `dark` | The direction of the neutral tones. |
| `--style` | `vivid`, `tinted` | `vivid` | `vivid` is high chroma with a near neutral background. `tinted` pulls the chroma down and tints the background. |
| `--fidelity` | `0` to `1` | `0.8` | How far the image colors pull the style colors. `0` keeps the style, `1` matches the image. |
| `--contrast-floor` | `1` to `10` | `4.5` | The WCAG ratio between each color and the background. `4.5` is AA normal text, `3` is large text and UI, `7` is AAA. The floor wins over the fidelity. |
| `--compensate` | flag | on | Hold the chroma through a contrast lift, so a lifted color does not go pale. `--compensate=false` turns it off. |
| `--format` | `json`, `kitty`, `png` | `json` | The output encoding. |
| `--output` | a path | stdout | The destination. For `png` it is a binary file. |

## Outputs

**json** is the machine interface:

```json
{
  "background": "#12150f",
  "foreground": "#d4d8cf",
  "cursor": "#d4d8cf",
  "colors": ["#050603", "#ec6105", "..."]
}
```

`colors` is color0 through color15. Values are lowercase `#rrggbb`.

**kitty** is a kitty include, one setting per line:

```
background #12150f
foreground #d4d8cf
cursor #d4d8cf
color0 #050603
...
color15 #f8f8f8
```

**png** is the source image with the palette overlaid as a panel. The panel
background is the palette background, a strip of the foreground crosses its
top, and the 16 colors fill two rows of eight.

## Examples

Write a kitty palette:

```sh
tanabe wallpaper.jpg --format kitty --output ~/.config/kitty/material-you.conf
```

Preview a palette on the image:

```sh
tanabe wallpaper.jpg --format png --output preview.png
```

Read the palette in a script:

```sh
tanabe wallpaper.jpg | jq -r '.colors[1]'
```

## Gallery

Every card is the same 16:9 crop, so the frames are uniform.

| | |
| --- | --- |
| ![rose, dark vivid](assets/rose-dark-vivid.webp) | ![tunnel, dark tinted](assets/tunnel-dark-tinted.webp) |
| ![castle, light vivid](assets/castle-light-vivid.webp) | ![lake, dark vivid](assets/lake-dark-vivid.webp) |

## Build

```sh
go build -o tanabe .
nix build
```

## Dev tools

- `go run ./tools/shrink` makes the committed test images in
  `testdata/photos/` from the originals in `testdata/photos-large/`. The
  originals are not in the repository.
- `go run ./tools/examples` writes the README images to `docs/assets/` as PNG.
  Convert them to WebP for the README, for example with
  `ffmpeg -i x.png -c:v libwebp -quality 82 x.webp`.
- `go run ./tools/preview` writes an HTML gallery of all test images.
- `go test ./internal/palette -update` regenerates the golden files after an
  intended change.
