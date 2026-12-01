# Icon catalog

The collection icon picker combines the
[Aervorn/Trilium_Color-Icon-Packs](https://github.com/Aervorn/Trilium_Color-Icon-Packs)
release `2026.11.20-20`, the free
[Icons8 Flat Color Icons](https://github.com/icons8/flat-color-icons) set at commit
`1bf90d5ff118bc6690120ff9fdfe234565b7e414`, and curated ~60-icon subsets from the
following libraries. Icons8 is the icon provider Raindrop.io uses for its color icon
search; Boond bundles the free 329-icon subset because the full 13,000+ color library
is a paid Icons8 product.

Only the lightweight manifests are searched. Font-pack WOFF2 files are fetched lazily
when glyphs are displayed or selected. SVG packs are served by
`/v1/icons/cover/{pack}/{key}` with long-lived immutable caching. Monochrome SVGs are
returned in a neutral grey so they remain visible on light and dark sidebars.

| Pack | Source | License |
| --- | --- | --- |
| selfh.st Icons | Trilium pack | CC BY 4.0 |
| Devicon | [devicon/devicon](https://github.com/devicon/devicon) | MIT |
| Material Icon Theme | Trilium pack | MIT |
| Fluent Emoji | Trilium pack | MIT |
| Dashboard Icons | Trilium pack | Apache 2.0 |
| Simple Icons | Trilium pack | CC0 1.0 |
| Flat Color Icons | Trilium pack | MIT |
| Fluent UI System Icons | Trilium pack | MIT |
| Extra Icons | Trilium pack | per icon |
| Icons8 Flat Color | [icons8/flat-color-icons](https://github.com/icons8/flat-color-icons) | Good Boy License / MIT (no attribution required) |
| Boxicons | [box-icons/boxicons](https://github.com/box-icons/boxicons) | CC BY 4.0 |
| Material Icons | [google/material-design-icons](https://github.com/google/material-design-icons) | Apache 2.0 |
| Font Awesome Free | [FortAwesome/Font-Awesome](https://github.com/FortAwesome/Font-Awesome) | CC BY 4.0 (icons) |
| Feather | [feathericons/feather](https://github.com/feathericons/feather) | MIT |
| Ionicons | [ionic-team/ionicons](https://github.com/ionic-team/ionicons) | MIT |
| Bootstrap Icons | [twbs/icons](https://github.com/twbs/icons) | MIT |
| Remix Icon | [Remix-Design/remixicon](https://github.com/Remix-Design/remixicon) | Apache 2.0 |
| Heroicons | [tailwindlabs/heroicons](https://github.com/tailwindlabs/heroicons) | MIT |
| css.gg | [astrit/css.gg](https://github.com/astrit/css.gg) | MIT (v2.0.0) |

Each library entry is a curated common-icon subset, not the full library. This keeps
search fast and keeps the binary small; the full icon sets are not bundled. Brand
logos remain trademarks of their owners. This project is not affiliated with the
pack authors, Icons8, Raindrop.io, or icon sources.
