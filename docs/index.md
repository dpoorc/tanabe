# Tanabe docs

Tanabe derives a semantic terminal palette from an image. The
[README](../README.md) has the pitch and the install steps. This directory has
the detail.

| Topic | Doc |
| --- | --- |
| Usage, flags, and outputs | [usage.md](usage.md) |
| How the palette is built | [design.md](design.md) |
| The extraction prototype | [research/2026-12-12-extraction-prototype.md](research/2026-12-12-extraction-prototype.md) |
| The anchor hue wheel | [research/2026-12-12-drift-windows.svg](research/2026-12-12-drift-windows.svg) |
| Roadmap | [../roadmap.md](../roadmap.md) |

## Layout

```
tanabe/
├── main.go              the CLI
├── internal/color       sRGB and Oklch conversion, WCAG contrast
├── internal/palette     anchors, extraction, and the palette build
├── internal/render      json, kitty, and png output
├── internal/imaging     image helpers
├── tools/               dev tools: shrink, examples, preview, gen, analyze
├── testdata/            synthetic images, photo copies, and goldens
└── docs/                this directory
```

## Status

- Go 1.24, standard library only, one static binary.
- A 4K image is under the 1 s budget.
- Golden tests pin the palette for all committed test images.
