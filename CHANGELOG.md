# Changelog

All notable changes to this project are in this file. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project
follows [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## Unreleased

## 0.1.0 - 2026-12-13

### Added

- A terminal palette derived from an image, with the ANSI hue of each slot
  held at its canonical value.
- Dark and light modes, and `vivid` and `tinted` styles.
- Outputs: `json`, `kitty`, and `png` (the image with the palette overlaid).
- A chroma-cubed Oklch hue histogram, a Gaussian drift falloff, a 15 degree
  cap, and a contrast floor.
- A Nix flake, an HTML preview gallery, and golden tests over the test images.
- AGPL-3.0-only license.

[Unreleased]: https://github.com/dpoorc/tanabe/compare/v0.1.0...HEAD
[0.1.0]: https://github.com/dpoorc/tanabe/releases/tag/v0.1.0
