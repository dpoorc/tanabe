# Tanabe specification

## Summary

Tanabe derives a terminal palette from an image. It keeps the ANSI color
meanings. color1 stays red, color2 stays green, color3 stays yellow, and so on.
Other palette generators assign the image colors to the slots in extraction
order, so red can become green. Tanabe does not do that.

## Problem

Material You and image extraction give few distinct hues, about five. The 16
ANSI slots then repeat, and the contrast is low. Programs that run in the
terminal use the slots with meaning. An error prints red. A success prints
green. A diff uses red and green. The palette must respect that meaning, and it
must be readable.

## Goals

- G1. Keep the canonical hue for each ANSI slot. color1 is red, color2 is
  green, color3 is yellow, color4 is blue, color5 is magenta, color6 is cyan.
- G2. Derive the shades from the image, with a tunable pull. The chroma and
  the lightness of each hue family come from the image, moved toward the style
  value by the fidelity. The neutrals come from the image lightness.
- G3. Enforce a contrast floor. Text must be readable on the background. The
  floor is tunable, and it wins over the fidelity when the two cross.
- G4. Be fast. A new palette must add little time to a wallpaper change.
- G5. Be deterministic. The same image gives the same palette.
- G6. Ship as one compiled binary. No runtime interpreter, no shell-out to
  ImageMagick.

## Non-goals

- The KDE and Material You GUI palette. `kde-material-you-colors` keeps that.
- A live preview GUI.
- Application theming beyond the palette output.
- A colorscheme for one specific program at the expense of the others.

## Input

- An image file. PNG, JPEG, and WebP at minimum.
- The mode: dark or light.
- Optional: a seed color, and a fixed or partial hue set.

## Output

A palette with 16 ANSI colors, plus background, foreground, and cursor.

Encodings:

- A kitty include file. This is the first target.
- A JSON document. This is the machine interface.
- Later: Konsole `.colorscheme`, base16, Xresources, and other templates.

## Design, draft

1. Decode the image at a reduced size. Speed comes from the reduction.
2. Extract a seed. The seed gives the dominant hue, the overall chroma, and the
   lightness. Methods to compare: k-means, a hue histogram, and the Material
   HCT quantizer.
3. Build the neutrals. The background and the foreground come from the seed
   tone. Dark mode keeps a dark background.
4. Build the six anchors. For each anchor, set the hue to the canonical value,
   with a small allowed drift taken from the image. Set the chroma and the
   lightness to the weighted mean of the image pixels in that hue family,
   moved from the style value toward the image value by the fidelity. A family
   with too few pixels keeps the style value.
5. Build color0 and color7, the black and white neutrals, and color8 through
   color15, the brights, by tone steps.
6. Enforce contrast. Adjust the lightness until each color meets the contrast
   floor against the background, and the foreground and color7 meet it too.
   The floor wins over the fidelity.

## Hue policy

The anchors are the canonical terminal colors, in Oklch hue, in color1..color6
order:

| Slot | Name | Anchor | Nearest half gap |
| --- | --- | --- | --- |
| color1 | red | 29.2 | 31.3 |
| color2 | green | 142.0 | 16.65 |
| color3 | yellow | 108.7 | 16.65 |
| color4 | blue | 252.1 | 28.65 |
| color5 | magenta | 326.6 | 31.3 |
| color6 | cyan | 194.8 | 26.4 |

The drift cap is 17 degrees. The hard bound is not the cap but the
nearest-anchor cell. Each pixel joins the family of the nearest anchor, so a
family only holds hues between the two midpoints to its neighbors. A weighted
mean of hues inside a sub-180 degree arc stays inside that arc. Every cell
spans less than 180 degrees, so the drift can never leave the cell. The slot
order never changes, and no slot reaches a neighbor.

The two bounds compose as `min(17, half gap)`. For yellow and green the cell is
the tighter bound, at 16.65. For the other four the cap is the tighter bound.

`driftCap` and the assignment boundary must use the same `nearestAnchor`. If
they diverge, the guarantee is lost.

## Interface

```
tanabe <image> [--mode dark|light] [--style vivid|tinted]
              [--fidelity 0..1] [--contrast-floor 1..10]
              [--format json|kitty|png] [--output <file>]
```

On a decode error, exit non-zero and write no output. A flag value outside its
range is an error.

## Performance budget

- Decode and palette: target below 50 ms for a 4K image on the target host.
  Measure and revise.
- No external process for image decode.

## Testing

- Hue lock. Assert that each slot hue stays inside its cell, the half gap to
  the nearest anchor, for a set of images with different dominant hues.
- Fidelity. Assert that a full pull moves a family color toward the image
  color, and that the contrast floor wins when the two cross.
- Contrast. Assert that every color meets the floor against the background.
- Golden files. Commit sample images and their expected palettes.
- Integration. A script that renders the kitty include and checks the keys.

## Integration with the toybox configuration

The toybox palette hook runs Tanabe and writes the kitty include.
`kde-material-you-colors` keeps the KDE palette. The terminal palette may
differ from the GUI palette.

## Open questions

- Light mode. How to derive it from the same image.
- Seed choice for images with several prominent hues.
- Flags against a config file.
- Bright variants. Fixed tone steps, or relative to the seed.
