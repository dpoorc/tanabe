# Roadmap

## Todo

- Generate `flake.lock` (`nix flake lock`).
- Golden-file tests over the real photos in `img/`.
- Tune the light mode and the bright variants against the real photos.
- More outputs: Konsole, base16, Xresources.
- `--style material`.
- Wire Tanabe into the toybox palette hook.

## Completed

### 2026-12-12

- Spec and grilling. See `docs/index.md`.
- Extraction prototype. See `docs/research/2026-12-12-extraction-prototype.md`.
- Drift-window wheel. See `docs/research/2026-12-12-drift-windows.svg`.
- Core: color, extraction, palette, render, and the CLI. Tests pass. A 4K
  image is under the 1 s budget.
