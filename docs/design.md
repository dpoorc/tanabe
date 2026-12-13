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
- G2. Derive the shades from the image. The chroma, the lightness, and the
  neutrals (background and foreground) come from the image.
- G3. Enforce a contrast floor. Text must be readable on the background.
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
   lightness to match the image.
5. Build color0 and color7, the black and white neutrals, and color8 through
   color15, the brights, by tone steps.
6. Enforce contrast. Adjust the lightness until each color meets the contrast
   floor against the background, and the foreground meets it too.

## Hue policy

Anchors in degrees, in the HSV hue circle:

| Slot | Name | Anchor |
| --- | --- | --- |
| color1 | red | 0 |
| color2 | green | 120 |
| color3 | yellow | 60 |
| color4 | blue | 240 |
| color5 | magenta | 300 |
| color6 | cyan | 180 |

The drift window is a decision for grilling. The rule is: a hue may move toward
a neighbor hue, but it must not cross into the neighbor, and the slot order
never changes.

## Interface, draft

```
tanabe image <path> --mode dark --format kitty --output <file>
tanabe image <path> --mode dark --format json
```

On a decode error, exit non-zero and write no output.

## Performance budget

- Decode and palette: target below 50 ms for a 4K image on the target host.
  Measure and revise.
- No external process for image decode.

## Testing

- Hue lock. Assert that each slot hue stays inside its window, for a set of
  images with different dominant hues.
- Contrast. Assert that every color meets the floor against the background.
- Golden files. Commit sample images and their expected palettes.
- Integration. A script that renders the kitty include and checks the keys.

## Integration with the toybox configuration

The toybox palette hook runs Tanabe and writes the kitty include.
`kde-material-you-colors` keeps the KDE palette. The terminal palette may
differ from the GUI palette.

## Open questions

- Language. Rust, Go, or C. Rust is the proposal: the `image` and `palette`
  crates, one binary, good speed. Go compiles fast and has a standard image
  package. C is fastest and the most work.
- Extraction method. k-means against a histogram against the HCT quantizer.
- Contrast metric and floor. WCAG 4.5 to 1, or a lower terminal floor.
- Light mode. How to derive it from the same image.
- Hue drift window size.
- Seed choice for images with several prominent hues.
- Flags against a config file.
- Bright variants. Fixed tone steps, or relative to the seed.
