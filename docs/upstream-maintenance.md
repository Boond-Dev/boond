# Upstream maintenance

Boond ships a self-hosted connection layer around the upstream Raindrop.io clients.
The goal is to keep that layer small, path-for-path replaceable, and independent of
the rest of the server so upstream updates never require merging a fork of the whole
client.

## Extension versioning

Extension versions use `vUpstream-bOurversion`, for example `6.8.6-b0.11`.
The canonical values live in [`extension/version.json`](../extension/version.json).
Browser manifests use a numeric equivalent because AMO/Chrome reject arbitrary
version strings; Chrome exposes the display form through `version_name`.

## Repository layout

| Path | Role |
| --- | --- |
| `_refs/app` | Read-only upstream reference checkout. Never edit. |
| `.webbuild` | Staging copy used to build web and extension bundles. Generated output, not source of truth. |
| `web/overrides` | Canonical web-client replacement files. |
| `extension/overrides` | Canonical extension replacement files, including onboarding and manifest build policy. |
| `web/build` | Generated web bundle served by nginx/Caddy. Do not hand-edit. |
| `extension/chrome`, `extension/firefox` | Generated store artifacts. Do not hand-edit. |
| `internal/httpapi` | Boond API implementation; independent of the clients. |
| `internal/icons` | Boond-owned collection icon catalog; independent of the clients. |
| `branding/` | Canonical Boond logo/extension icon and the rebranding patch |

The upstream client is used as a **base**, not a fork. Boond’s changes are complete
replacement files copied over it before building. That keeps upstream updates to a
small, known set of files instead of a giant merge.

## Patch inventory

### Connection layer

| Upstream path | Override | Job |
| --- | --- | --- |
| `src/data/constants/app.js` | `web/overrides/...` | Resolve API/app/public origins from runtime config or extension storage; disable upstream analytics. |
| `src/data/modules/api.js` | `web/overrides/...` | Use the resolved API origin, credentials, and retry behavior. |
| `src/index.js` | `extension/overrides/...` | Send a fresh extension install to server setup before rendering the app. |
| `src/assets/target/extension/welcome/index.html` | `extension/overrides/...` | First-run server URL overlay. |
| `src/assets/target/extension/welcome/logic.js` | `extension/overrides/...` | Validate URL, request host permission, persist it, redirect to login. |
| `build/extension.js` | `extension/overrides/...` | Manifest-build compatibility fallback. |
| `assets/app.js`, `background.js` | `extension/scripts/fix-extension-bundles.cjs` | Removes the core-js circular import that crashes the popup; opens first-run setup in a tab. |
| `src/co/picker/icon/*` | `web/overrides/...` and `extension/overrides/...` | Searchable collection icon picker backed by the Boond catalog. |
| `src/routes/settings/backups/*` | `web/overrides/...` | Personal S3 destination form and Upload/Remove S3 actions. |
| `src/co/user/profile/menu.js` | `web/overrides/...` and `extension/overrides/...` | Boond profile menu: settings, latest-release extension link, logout; no download/blog/help items. |
| `src/routes/account/tfa/login.js` | `web/overrides/...` and `extension/overrides/...` | TFA login accepts recovery codes as well as six-digit TOTP codes. |\n| `src/routes/account/login/index.js` | `web/overrides/...` and `extension/overrides/...` | Hides the register link when the server has registration closed. |\n| `src/routes/account/signup/index.js` | `web/overrides/...` and `extension/overrides/...` | Reflects open/closed/invite signup policy and collects the invite code. |\n| `src/data/modules/api.js` | `web/overrides/...` and `extension/overrides/...` | Reads API error bodies so signup failures show the server reason (invite, closed, validation) instead of `fail_fetch_status`. |\n| `src/data/actions/user.js` | `web/overrides/...` and `extension/overrides/...` | Carries the invite code from the signup form into the Redux action. |\n| `src/data/sagas/user.js` | `web/overrides/...` and `extension/overrides/...` | Sends the invite code; skips reCAPTCHA on self-hosted builds; extension logout uses POST and clears local state. |\n| `src/routes/settings/extension/index.js` and `server/*` | `extension/overrides/...` | Server URL card: validate, request host permission, save, reload. |\n| `src/routes/account/layout.js` | `web/overrides/...` and `extension/overrides/...` | Boond logo links to the configured app URL, not raindrop.io. |
| `src/config/links.js` | `web/overrides/...` and `extension/overrides/...` | Extension/download links point at the latest Boond release. |
| `src/routes/extension/clipper/header.js` | `extension/overrides/...` | Opens the web Backups settings; removes the upstream AI action. |
| `src/target/extension/manifest/index.js` | upstream (not edited) | Manifest fields are post-processed by `extension/scripts/build-manifest.cjs`. |

### Server-owned extensions

These do not touch upstream client code at all:

- `internal/httpapi/collections.go` — `/v1/collections/covers/{query}`
- `internal/httpapi/server.go` — `/v1/icons/font/{pack}`
- `internal/icons` — embedded manifests/fonts
- purge worker, archive, import, etc.

## Updating upstream

1. Record the current upstream version/commit in `web/README.md`,
   `extension/README.md`, and this file.
2. Fetch the new upstream tag into a temporary checkout. Do not overwrite `_refs/app`
   until the new build passes.
3. Copy overrides over the temporary checkout using whole-file replacement:

   ```sh
   git clone https://github.com/raindropio/app.git /tmp/raindrop-app
   cd /tmp/raindrop-app
   git checkout <new-tag>
   cp -R /path/to/boond/web/overrides/. .
   cp -R /path/to/boond/extension/overrides/. .
   ```

   Branding is part of those overlays. If upstream adds new visible brand strings,
   run the rebranding patch as well:

   ```powershell
   powershell -File /path/to/boond/branding/apply-branding.ps1 -AppDir /tmp/raindrop-app
   ```

   See [`branding/README.md`](../branding/README.md) for the logo/extension-icon
   split and the warning not to ship `assets/boond.svg`.

4. Review upstream changes touching the files listed above:

   ```sh
   git log --oneline <old-tag>..<new-tag> -- \
     src/data/constants/app.js src/data/modules/api.js src/index.js \
     src/co/picker/icon src/assets/target/extension/welcome
   ```

   If upstream changed the same file, port the connection logic into the new file
   instead of restoring the old whole file. Keep the override as a complete file.
5. Build web and extensions:

   ```sh
   BOOND_SELFHOST=true npm ci --ignore-scripts
   BOOND_SELFHOST=true npm run build
   BOOND_SELFHOST=true npm run build:extension:chrome
   BOOND_SELFHOST=true npm run build:extension:firefox
   node /path/to/boond/extension/scripts/fix-extension-bundles.cjs dist/chrome/prod
   node /path/to/boond/extension/scripts/fix-extension-bundles.cjs dist/firefox/prod
   node /path/to/boond/extension/scripts/build-manifest.cjs . dist/chrome/prod chrome
   node /path/to/boond/extension/scripts/build-manifest.cjs . dist/firefox/prod firefox
   node /path/to/boond/extension/scripts/validate-manifest.cjs dist/firefox/prod/manifest.json
   powershell -File /path/to/boond/extension/scripts/package-firefox.ps1 `
     -Source dist/firefox/prod -Output boond-firefox.zip
   ```

   The package script checks for `welcome/index.html`, `_locales/en/messages.json`,
   the manifest, the data-collection declaration, and accidental nested ZIPs. It
   also writes ZIP entries with forward slashes: `Compress-Archive` writes Windows
   backslashes, which Firefox does not interpret as directories, so `welcome/` and
   `_locales/` become invisible and the toolbar button opens a blank popup.

6. Run the contract tests and smoke tests:

   ```sh
   go test ./...
   go test -tags=integration ./internal/httpapi ./internal/store
   ```

7. Copy generated output only after the manifest validator and smoke tests pass.
8. Update the pinned version in docs and commit the generated bundles together with
   the overrides.

## Invariants to preserve

- The server URL is **never baked into an extension build**. It comes from
  `localStorage.boond_server_url` / extension storage.
- The web API origin comes from `window.BOOND_CONFIG` (`/config.js`) or same-origin.
- The extension redirects to setup only when no server URL exists.
- CORS must allow the web origin and the extension scheme; cookies need
  `BOOND_COOKIE_SAMESITE=none` + HTTPS for extension requests.
- The collection icon catalog stays server-side. The client may not import the
  manifest/font assets into its bundle.
- Firefox manifest policy is applied by the build script, not by editing upstream
  manifest source.
- Generated bundles (`web/build`, `extension/chrome`, `extension/firefox`) are
  artifacts. Regenerate, don’t hand-edit.

## Firefox / AMO policy

The Firefox manifest must include:

```json
"browser_specific_settings": {
  "gecko": {
    "id": "...",
    "data_collection_permissions": {
      "required": [
        "authenticationInfo",
        "bookmarksInfo",
        "browsingActivity",
        "personallyIdentifyingInfo",
        "websiteContent"
      ]
    }
  }
}
```

The build script applies this because upstream does not yet emit the key. The
declaration matches `extension/PRIVACY.md`: the extension transmits account/session
data and the pages, bookmarks, and content the user explicitly saves to the server
they configured. There is no telemetry or Boond-operated collection service.

If a future change adds or removes a data category, update all of:

- `extension/scripts/build-manifest.cjs`
- `extension/scripts/validate-manifest.cjs`
- `extension/PRIVACY.md`
- the AMO privacy-policy field / listing

Set a unique `browser_specific_settings.gecko.id` before submitting. The upstream
`jid0-...@jetpack` ID is not appropriate for a separate publisher.

## Releasing

- Run `go test ./...`, the targeted integration tests, and the icon catalog test.
- Rebuild `web/build` and both extension folders.
- Run `validate-manifest.cjs` on the Firefox manifest.
- Verify `web/build/config.js` has no machine-specific origins.
- Verify public docs contain no personal domains, hostnames, or local paths.
- The root README proof-of-concept warning remains until the project is stable.

## When an upstream release breaks the connection layer

Prefer changing `web/overrides`/`extension/overrides` and build scripts, not the
server API. The API contract is documented in `docs/api-reference.md`.

If upstream adds a required client feature, add a server endpoint and a focused
override. Do not pull in upstream AI, billing, or hosted-service dependencies.




