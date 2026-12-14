## 0.2.1

### Added

- `--version`, which prints the build version.

### Changed

- The version comes from a `VERSION` file. The Nix package and the release
  binaries inject it.
- The release workflow checks the tag against `VERSION` and the changelog. It
  builds the artifacts first and publishes one release.

## 0.2.0

### Added

- `--fidelity 0..1`: how far the image chroma and lightness pull the style
  colors. The default is 0.8.
- `--contrast-floor 1..10`: the WCAG ratio between each color and the
  background. The default is 4.5 (AA normal text). The floor wins over the
  fidelity.
- `--compensate`: hold the chroma through a contrast lift, so a lifted color
  does not go pale. On by default.

### Changed

- The chroma and the lightness of each chromatic slot now come from the image
  hue family, with the pull above. Before, only the hue came from the image.
- The drift cap is 17 degrees. The nearest-anchor cell is the hard bound, so a
  slot can never reach its neighbor. See the hue policy in the design.
- The contrast floor now covers the foreground and color7 as well.

## 0.1.0

### Added

- A terminal palette derived from an image, with the ANSI hue of each slot
  held at its canonical value.
- Dark and light modes, and `vivid` and `tinted` styles.
- Outputs: `json`, `kitty`, and `png` (the image with the palette overlaid).
- A chroma-cubed Oklch hue histogram, a Gaussian drift falloff, a 15 degree
  cap, and a contrast floor.
- A Nix flake, an HTML preview gallery, and golden tests over the test images.
- AGPL-3.0-only license.
