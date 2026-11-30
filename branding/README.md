# Boond branding patch

The branding layer is deliberately separate from the connection layer so an upstream
client update can be rebranded without touching the Go server or the extension API
resolution.

## Canonical source files

These live in the repository root and are the only files to edit when the brand changes:

```text
assets/boond-logo.svg
assets/boond-extension-icon-in-browser.svg
assets/boond.svg       # palette/scratch source only — do not ship or reference
```

`boond-logo.svg` is the project logo used by the web app, README, welcome page, and
generated browser favicons. `boond-extension-icon-in-browser.svg` is the extension
toolbar/store icon. `boond.svg` is intentionally not used by any build.

## Generated outputs

The patch supplies generated PNG/WebP/ICO files in:

```text
web/overrides/src/assets/brand/
extension/overrides/src/assets/target/extension/
```

- `icon_*.png`, `favicon.ico`, `macos_512.png`, `maskable_512.png`, `og.png` — project
  logo for the web/PWA build.
- `icon_*.png`, `action.svg`, `action_chrome_*.png` under `target/extension` — extension
  install/toolbar icon.
- `welcome/logo-icon.webp` — project logo on the extension welcome page.

`extension/scripts/build-manifest.cjs` overwrites the manifest icons with the
extension-specific icons after the upstream manifest is generated. This keeps the
web project logo and the extension icon independent.

## UI text

`branding/apply-branding.ps1` replaces visible `Raindrop.io` / `Raindrop` strings in
upstream `src/` and `build/` files. It deliberately leaves:

- lowercase URLs such as `https://help.raindrop.io` and upstream source links;
- identifiers such as `RaindropMobile`, `RAINDROP_ENVIRONMENT`, and `raindrops`;
- upstream attribution and legal references in the project README.

The same replacement files are already checked into `web/overrides` and
`extension/overrides`, so a normal override-copy build gets the branding without
running the script.

## Applying to a new upstream checkout

```sh
git clone https://github.com/raindropio/app.git /tmp/raindrop-app
cd /tmp/raindrop-app
git checkout <upstream-tag>
cp -R /path/to/boond/web/overrides/. .
cp -R /path/to/boond/extension/overrides/. .
```

If upstream added new visible brand strings outside the overridden files:

```powershell
powershell -File /path/to/boond/branding/apply-branding.ps1 -AppDir /tmp/raindrop-app
```

Review the result with:

```sh
git diff --stat
git diff -- src build
```

Then rebuild using the commands in `extension/README.md` and
`docs/upstream-maintenance.md`. The extension bundle fix and CORS/COEP image fixes are
separate build steps and must still run.

## Rules

- Do not edit `_refs/app`.
- Do not use `assets/boond.svg` in a build; it is a working palette.
- Do not replace upstream attribution links in `README.md` just to make the product
  look wholly original; keep the MIT notice and the Raindrop.io upstream references.
- Regenerate all raster sizes from the two canonical SVGs when the artwork changes.
