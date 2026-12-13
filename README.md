# Tanabe

A palette-generator that doesn't try to deceive you.
Your terminal can use a bit of love.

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
For each of the six chromatic ANSI anchors it asks one question: which image
hues sit near this anchor, and how far do they pull it? The pull is capped, so
red stays red. The background and foreground come from the image lightness,
and every color meets a contrast floor.



## Install

From source:

    go install github.com/dpoorc/tanabe@latest

With Nix:

    nix build

Usage:

    tanabe <image> [--mode dark|light] [--style vivid|tinted]
                  [--format json|kitty] [--output <file>]



## Related

[matugen](https://github.com/InioX/matugen)
[wallust](https://codeberg.org/explosion-mental/wallust)
[pywal](https://github.com/dylanaraps/pywal)
[hellwal](https://github.com/danihek/hellwal)
[lule](https://github.com/termworks/lule)
[pywal16](https://github.com/eylles/pywal16)

## The canonical set, just because

```
black
color0 #000000
color8 #767676

red
color1 #cc0403
color9 #f2201f

green
color2  #19cb00
color10 #23fd00

yellow
color3  #cecb00
color11 #fffd00

blue
color4  #0d73cc
color12 #1a8fff

magenta
color5  #cb1ed1
color13 #fd28ff

cyan
color6  #0dcdcd
color14 #14ffff

white
color7  #dddddd
color15 #ffffff
```

## License

AGPL-3.0-only. See `LICENSE`. The test images keep their own license; see
`testdata/photos/CREDITS.md`.
