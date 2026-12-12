# Extraction prototype

Date: 2026-12-12

## Purpose

Compare two extraction methods for Tanabe on real and synthetic images, and
measure the time, before any production code exists.

- Method A: a chroma-weighted hue histogram in Oklch.
- Method B: median cut over a coarse RGB cube, then assign the boxes to anchors.

Tooling: `tools/gen` (synthetic images) and `tools/analyze` (both methods).
Images: `testdata/` (synthetic) and `img/` (14 real photos). Both directories
are gitignored.

## Findings

### Anchor hues in Oklch

The canonical ANSI colors map to these Oklch hues:

| Anchor | Hex | Oklch hue |
| --- | --- | --- |
| red | #cc0403 | 29.2 |
| yellow | #cecb00 | 108.7 |
| green | #19cb00 | 142.0 |
| cyan | #0dcdcd | 194.8 |
| blue | #0d73cc | 252.1 |
| magenta | #cb1ed1 | 326.6 |

The anchors are not the naive 0, 60, 120, 180, 240, 300. Use these values.

### Method A beats method B

Method A found all six anchors on nearly every real photo, with a drift below
10 degrees. Method B missed most anchors, because median cut spends its boxes
on the dominant background. On `splatter.png` (small color patches on a black
canvas) A found all six and B found two. B adds little. Drop B.

### The 12 degree window is too narrow

`vivid.png` is `#ff0055`, an Oklch hue of 15.5. The red anchor is 29.2, so the
gap from the window is 13.7 degrees. Method A reported a red share of 0.00
percent. A pure vivid pink or red is missed. Widen the window, or assign every
hue to its nearest anchor and cap the applied drift.

### The seed hue is noise on low-chroma images

`gray.png`, `white.png`, and `gradient_gray.png` have no chroma, but the seed
hue reads 89.9 degrees, from rounding noise. Guard the seed: below a chroma
threshold, report no seed hue. The seed lightness is sound, and it drives the
luma shift on grayscale images.

### Time is over budget on the naive path

| Image | Size | Decode | Analyze |
| --- | --- | --- | --- |
| 4K synthetic | 3840x2160 | 60 ms | 1.4 s |
| `szczehoo-lake` | 4032x2268 | 134 ms | 1.7 s |
| `giraffew-budapest` | 6042x4028 | 290 ms | 4.6 s |
| `r-q-yokohama` | 7548x5035 | 1.45 s | 10.0 s |

The analyze step is over 1 s at 4K. The cost is the `image.At` and `RGBA`
interface calls, one per pixel. Read the raw bytes with a type switch on
`*image.RGBA`, `*image.NRGBA`, and `*image.YCbCr` instead. A 4K image should
then land under the 1 s budget.

## Recommendations

- Keep method A. Drop method B.
- Use the anchor hues above.
- Assign each image hue to its nearest anchor, and cap the applied drift.
- Guard the seed hue with a chroma floor.
- Read raw pixels with a type switch for speed.
