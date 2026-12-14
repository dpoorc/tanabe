
# Tanabe

A palette-generator that doesn't try to deceive you.
Your terminal can use a bit of love.

[![License: AGPL-3.0](https://img.shields.io/badge/license-AGPL--3.0-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/go-1.24%2B-00ADD8.svg)](go.mod)
[![CI](https://github.com/dpoorc/tanabe/actions/workflows/ci.yml/badge.svg)](https://github.com/dpoorc/tanabe/actions/workflows/ci.yml)

<p align="right">
  <a href="https://0rwx.com/">
    <picture>
      <source media="(prefers-color-scheme: dark)" srcset="docs/assets/ai-w-dark.svg">
      <img alt="AI:W, AI collaboration" src="docs/assets/ai-w-light.svg" width="48">
    </picture>
  </a>
</p>

![Four wallpapers with their generated palettes overlaid](docs/assets/hero.webp)

## What

Same class of software that is [matugen](https://github.com/InioX/matugen) and [wallust](https://codeberg.org/explosion-mental/wallust):
palette-generator, that takes a picture as input, and outputs a palette of colors.

This one is different in that it takes extra care to avoid deceitful colors: Your errors will never be green again.

## Why

Because [Material](https://m3.material.io/) [Colors](https://github.com/material-foundation/material-color-utilities) were never meant for the terminal.

The semantic ANSI color definitions are a long-lived, traditional set. Many CLI programs, including TUIs like [btop](https://github.com/aristocratos/btop) expect the canonical 16 color set, where red is red, and green is green.

matugen, wallust, and the rest of the existing palette-generators - that I looked at - fail to take into account the significance of red, yellow, green and blue, with maybe the exception of [dank16](https://duxlabs.dev/docs/dms/cli-dank16).

## How

Tanabe scans the image and builds a chroma-weighted hue histogram in Oklch.
For each of the six chromatic ANSI anchors it asks two questions: which image
hues sit near this anchor, and how far do they pull it? The hue pull is capped,
so red stays red. The chroma and the lightness of the family then pull the
style color, by `--fidelity`. The background and the foreground come from the
image lightness, and every color meets `--contrast-floor`.
On a black or grey image the six anchors stay canonical, so you get the classic vivid palette.


## Install

From source:

    go install github.com/dpoorc/tanabe@latest

With Nix:

    nix build

Or as a flake input:

    inputs.tanabe.url = "github:dpoorc/tanabe";

Then use `tanabe.packages.${system}.default` in your configuration.

Prebuilt binaries for linux and macOS are on the [releases page](https://github.com/dpoorc/tanabe/releases).

## Usage

```fish
tanabe <image> [--mode dark|light] [--style vivid|tinted]
                  [--fidelity 0..1] [--contrast-floor 1..10] [--compensate]
                  [--format json|kitty|png] [--output <file>] [--version]
```

`--mode` is `dark` or `light`, default `dark`. `--format` is `json`, `kitty`,
or `png`, default `json`. Without `--output`, the result goes to stdout.
`--version` prints the build version and exits.

Two styles, selected with `--style`:

- `vivid` (default): high chroma, near-neutral background.
- `tinted`: lower chroma, and a tinted background.

`--fidelity` is how far the image colors pull the style colors, from `0` (the
style colors) to `1` (the image colors). The default is `0.8`.
`--contrast-floor` is the WCAG contrast ratio between each color and the
background, from `1` to `10`. The default is `4.5`, the WCAG AA value for
normal text. The floor wins when the two cross, so a low floor follows the
image and a high floor stays readable. `--compensate` is on by default: it
holds the chroma through a lift, so a color that meets a high floor does not
go pale. Turn it off with `--compensate=false`.

Apply the palette to kitty:

    tanabe wallpaper.jpg --format kitty --output ~/.config/kitty/material-you.conf

Preview the palette on the image:

    tanabe wallpaper.jpg --format png --output preview.png

## Outputs

- `json` (default): the machine interface. It has `background`, `foreground`,
  `cursor`, and `colors`, an array of 16 lowercase `#rrggbb` strings in ANSI
  order: black, red, green, yellow, blue, magenta, cyan, white, then the eight
  bright variants.
- `kitty`: a kitty include, one setting per line.
- `png`: the source image with the palette overlaid as a panel.

## Related

[matugen](https://github.com/InioX/matugen)
[wallust](https://codeberg.org/explosion-mental/wallust)
[pywal](https://github.com/dylanaraps/pywal)
[hellwal](https://github.com/danihek/hellwal)
[lule](https://github.com/termworks/lule)
[pywal16](https://github.com/eylles/pywal16)
[dank16](https://duxlabs.dev/docs/dms/cli-dank16)

## The canonical set, just because

```
black           red             green           yellow         
color0 #000000  color1 #cc0403  color2  #19cb00 color3  #cecb00
color8 #767676  color9 #f2201f  color10 #23fd00 color11 #fffd00

blue            magenta         cyan            white          
color4  #0d73cc color5  #cb1ed1 color6  #0dcdcd color7  #dddddd
color12 #1a8fff color13 #fd28ff color14 #14ffff color15 #ffffff
```

## License

AGPL-3.0-only. See `LICENSE`. The test images keep their own license; see
`testdata/photos/CREDITS.md`. The AI:W mark is from
[0rwx.com](https://0rwx.com/), released into the public domain.

