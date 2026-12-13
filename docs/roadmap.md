# Roadmap

## Todo

- Collection of the image sources, to fill `testdata/photos/CREDITS.md`.
- Generate `flake.lock` (`nix flake lock`).
- Tune the light mode and the bright variants against the real photos.
- More outputs: Konsole, base16, Xresources.
- `--style material`.
- Wire Tanabe into the toybox palette hook.

## Completed

### 2026-12-13

- Small committed test images in `testdata/photos/` (256 px), made from
  `img/` with `tools/shrink`. The synthetic images in `testdata/` stay.
- Golden tests over all 23 images. They pin the dark vivid palette.
- Golden `C³` histogram weight and a Gaussian falloff, so a vivid patch beats
  a large muted area. Red no longer drifts to orange.
- Lower base lightness and higher chroma. Red reads as red, not salmon.
- AGPL-3.0-only license.

### 2026-12-12

- Spec and grilling. See `docs/index.md`.
- Extraction prototype. See `docs/research/2026-12-12-extraction-prototype.md`.
- Drift-window wheel. See `docs/research/2026-12-12-drift-windows.svg`.
- Core: color, extraction, palette, render, and the CLI. A 4K image is under
  the 1 s budget.
- HTML preview gallery, `tools/preview`.
