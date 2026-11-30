# Icon catalog

The collection icon picker combines the
[Aervorn/Trilium_Color-Icon-Packs](https://github.com/Aervorn/Trilium_Color-Icon-Packs)
release `2026.11.20-20` with the free
[Icons8 Flat Color Icons](https://github.com/icons8/flat-color-icons) set at commit
`1bf90d5ff118bc6690120ff9fdfe234565b7e414`. Icons8 is
the icon provider Raindrop.io uses for its color icon search; Boond bundles the free
329-icon subset because the full 13,000+ color library is a paid Icons8 product.

Only the lightweight manifests are searched. Font-pack WOFF2 files are fetched lazily
when glyphs are displayed or selected. Icons8 SVG assets are served by
`/v1/icons/cover/i8/{key}` with long-lived immutable caching.

| Pack | License |
| --- | --- |
| selfh.st Icons | CC BY 4.0 |
| Devicon | MIT |
| Material Icon Theme | MIT |
| Fluent Emoji | MIT |
| Dashboard Icons | Apache 2.0 |
| Simple Icons | CC0 1.0 |
| Flat Color Icons | MIT |
| Fluent UI System Icons | MIT |
| Extra Icons | per icon |
| Icons8 Flat Color | Good Boy License / MIT (no attribution required) |

The pack repository's code is MIT; the icons remain under the licenses above. Brand
logos remain trademarks of their owners. This project is not affiliated with the
pack authors, Icons8, Raindrop.io, or icon sources.
