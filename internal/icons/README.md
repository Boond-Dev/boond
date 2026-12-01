# Icon catalog

The collection icon picker combines the
[Aervorn/Trilium_Color-Icon-Packs](https://github.com/Aervorn/Trilium_Color-Icon-Packs)
release `2026.11.20-20`, the free
[Icons8 Flat Color Icons](https://github.com/icons8/flat-color-icons) set at commit
`1bf90d5ff118bc6690120ff9fdfe234565b7e414`, and the complete icon-name indexes for
the following libraries.

The full icon libraries are **searchable**, but their SVG files are **not bundled**.
Only the lightweight name/tag manifests are embedded. When a user selects a remote
icon, the server fetches that one SVG from jsDelivr on demand, normalizes its color,
and caches it for seven days. This keeps the binary and search fast while exposing
the entire library.

| Pack | Searchable icons | Source | License |
| --- | ---: | --- | --- |
| Devicon | 2,762 | [devicon/devicon](https://github.com/devicon/devicon) | MIT |
| Boxicons | 1,634 | [box-icons/boxicons](https://github.com/box-icons/boxicons) | CC BY 4.0 |
| Material Icons | 10,610 | [google/material-design-icons](https://github.com/google/material-design-icons) | Apache 2.0 |
| Font Awesome Free | 2,883 | [FortAwesome/Font-Awesome](https://github.com/FortAwesome/Font-Awesome) | CC BY 4.0 (icons) |
| Feather | 287 | [feathericons/feather](https://github.com/feathericons/feather) | MIT |
| Ionicons | 1,357 | [ionic-team/ionicons](https://github.com/ionic-team/ionicons) | MIT |
| Bootstrap Icons | 2,078 | [twbs/icons](https://github.com/twbs/icons) | MIT |
| Remix Icon | 3,229 | [Remix-Design/remixicon](https://github.com/Remix-Design/remixicon) | Apache 2.0 |
| Heroicons | 1,288 | [tailwindlabs/heroicons](https://github.com/tailwindlabs/heroicons) | MIT |
| css.gg | 704 | [astrit/css.gg](https://github.com/astrit/css.gg) | MIT (v2.0.0) |
| Icons8 Flat Color | 329 local | [icons8/flat-color-icons](https://github.com/icons8/flat-color-icons) | Good Boy License / MIT (no attribution required) |

The existing font packs from the Trilium release still use their bundled WOFF2 files.
Icons8 remains bundled locally and is the featured default group. New remote packs
are served by `/v1/icons/cover/{pack}/{key}` and fall back to a clear 502 if the
upstream CDN is unavailable.

The icon names and tags remain under the licenses above; brand logos remain
trademarks of their owners. This project is not affiliated with the pack authors,
Icons8, Raindrop.io, or icon sources.
