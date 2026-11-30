# Progress

This file is the running, append-only log of the Boond reverse-engineering and
specification effort. Update it before each commit. Newest entries go at the top of
**Log**; the **Now / Next / Done** sections are replaced as work changes.

## Now

- Core server, admin console, and collaboration slice are implemented and passing
  embedded-Postgres integration tests: config, schema, cookie auth, users, collections,
  raindrops, tags, filters, keyword search, sharing, public pages, RSS, imports/exports,
  lossless backups, OAuth/TFA, SMTP, automatic/S3 backups, and duplicate detection.
- Bundled admin console at `/admin`: users, persisted environment overrides, backup
  management, and `pg_dump`.
- Web client, Chrome/Firefox extensions, and the `/admin` UI use the Boond dark theme;
  extension versions use `vUpstream-bOurversion` (`6.8.6-b0.12`).
- Focus is client conformance and the remaining external-provider integrations.

## Next

- Dropbox / Google Drive / OneDrive backup destinations (OAuth apps are not configured).
- S3-compatible storage is implemented; add per-user destination credentials only if
  needed.
- Social sign-in (Google/Apple) remains a roadmap item, not a current priority.
- Desktop and Android client patches and an end-to-end conformance run.
- Resolve the remaining protocol unknowns with a disposable live-account probe.
- Optional screenshot renderer (`BOOND_RENDER_URL`); no headless Chromium is bundled.

Explicitly deferred/out of scope:

- reminder push/email delivery
- browser-rendered full-text/content search
- broken-link scanning

## Done

- 2026-11-30: Bundled `/admin`, automatic/S3 backups, duplicate detection, SMTP,
  favicon/render, lossless backups, admin `pg_dump`, and `v0.12.0`.
- 2026-11-30: Published `v0.15.0` with `6.8.6-b0.12` extensions, per-user S3 backups, and `v0.15.0`/`latest` server and web images.
- 2026-11-29: Implemented `cmd/boond` (`serve`, `migrate`, `version`) and the first
  PostgreSQL-backed API slice with integration tests.
- 2026-11-29: Initialized the repository on branch `main`.
- 2026-11-29: Shallow-cloned the four reference repositories into `_refs/` (ignored).
- 2026-11-29: Read the full public developer-site documentation (v1 REST + MCP).
- 2026-11-29: Extracted all 83 web/Android API call sites and the extension/desktop
  hidden calls; wrote `research/client-call-sites.md`.
- 2026-11-29: Wrote the canonical `SPEC.md`, the reconstructed architecture, API
  reference, data model, auth/security, storage/media, search, import/export, sharing,
  Pro-feature policy, client compatibility, and open questions.

## Security hardening (2026-11-30)

Addressed the server audit: persisted HKDF-derived JWT/TOTP keys, exact allowlisted
JWT handoff redirects, removed the OAuth password grant, per-account 2FA lockout and
TOTP replay protection, sandboxed archive CSP and a scheme allowlist, magic-byte-only
favicons, no username-based admin promotion plus `boond admin` CLI, loopback compose
ports and required DB password, image pixel/decode limits and quotas, trusted-proxy
rate limits, Argon2 concurrency cap, closed/invite signup, scope-enforced OAuth and
session-only sensitive routes, re-authentication for email/password/delete/2FA,
SSRF-safe outbound fetches, audit logs, encrypted admin secrets, cleanup/retention,
healthcheck/doctor, and stricter config parsing.

## Log

### 2026-11-30 — Organization profile and per-user S3 backups

- Created the public `Boond-Dev/.github` repository with `profile/README.md`.
- Added optional per-user S3-compatible backup destinations: encrypted credentials,
  SSRF-safe public addressing (private opt-in), save/test/remove API, `backup_destination`
  settings UI, per-backup Upload/Remove S3 actions, and operator-S3 fallback.
- Extension header now links to the web Backups settings; extension version moved to
  `6.8.6-b0.12` / manifest `6.8.6.12`.

### 2026-11-30 — Repository move and Android scaffold

- Moved the server/web/extensions repository to `Boond-Dev/server` and updated the
  Go module/import path to `github.com/boond-dev/server`.
- Created `Boond-Dev/android` from `raindropio/android`, with a server-URL first-run
  flow, Settings → Server, Boond branding/icons, dynamic API endpoints, and a signed
  pre-release workflow using tag-derived versions.

### 2026-11-30 — Admin console, v0.12.0, backups and import copy

- Bundled the `/admin` console into the API server: user management, persisted
  environment overrides, local/S3 backup management, and `pg_dump`.
- Added the default `admin` bootstrap account, generated-password logging, admin
  flag/migration, and non-admin-session redirect to the admin login.
- Added automatic backups, retention pruning, and an S3-compatible (SigV4) uploader;
  S3 is the first implemented cloud destination.
- Added duplicate detection/backfill, SMTP delivery, favicon/render endpoints, and
  the lossless `boond.backup.v1` manifest.
- Added default hover buttons and the corrected import-processing banner.
- Published `v0.15.0` with `6.8.6-b0.12` extensions; server/web images tagged `v0.15.0` and `latest`
  for the admin/backup image build.

### 2026-11-30 — Backups, email, duplicates, media metadata, S3

- HTML/CSV/ZIP backups now preserve the nested collection tree, descriptions,
  notes, covers, important flags, tags, empty collections, dates, and highlights.
- `backup.json` (`boond.backup.v1`) carries the full manifest with a SHA-256
  checksum; backup ZIP import prefers it for restoration.
- Added SMTP delivery for password reset, email confirmation, and backup-ready
  notifications.
- Added normalized-URL duplicate detection (`duplicate_of`) and duplicate filters.
- Added anonymous `/favicon/{domain}` with SSRF checks and a configurable
  `/render` proxy for screenshot services.
- Added automatic backups, retention pruning, and an S3-compatible uploader
  configured by `BOOND_AUTO_BACKUP`, `BOOND_BACKUP_*`, and `BOOND_S3_*`.

### 2026-11-29 — Collection icon catalog

- Vendored the manifests and WOFF2 fonts from the Trilium Color Icon Packs release
  `2026.11.20-20` under `internal/icons`.
- `GET /v1/collections/covers/{query}` now searches the manifests server-side and
  returns grouped icon metadata; empty queries return no results.
- `GET /v1/icons/font/{pack}` serves the selected pack's font lazily. The picker
  renders glyphs, and selecting one rasterizes it to a PNG data URL before saving the
  collection cover.
- The web and extension bundles include the patched picker. No 11,000-image request is
  made; manifests are searched and only matching pack fonts are loaded.

### 2026-11-29 — Account purge and browser extensions

- Added a 24-hour soft-delete purge worker. It clears non-cascading share/invite
  references, preserves shared raindrops by reassigning `creator_id`, then hard-deletes
  the user; the database cascades collections/raindrops/sessions.
- Added prebuilt Chrome and Firefox extensions under `extension/chrome` and
  `extension/firefox`. First install opens server-URL setup, requests host access, stores
  the URL in extension storage + localStorage, then opens the normal login flow.
- Extension API calls resolve the stored server URL, including background service-worker
  requests; CORS supports `chrome-extension://*`/`moz-extension://*` and cookies support
  `BOOND_COOKIE_SAMESITE=none`.
- Avatar uploads now return both `user` (current web client) and `item` (older clients);
  the live test showed a valid 512×512 JPEG served with `image/jpeg`.

### 2026-11-29 — Import tree and Unsorted fixes

- Root-caused the destroyed folder tree: `<DD>` descriptions immediately before a
  folder's `</DL>` consumed the closing token, so the parser never popped that folder;
  every later root was nested under the previous one.
- Added boundary-aware text reading and close-tag handling; the actual 4,000-bookmark
  export now parses to the expected roots (EMO, FANDOMS, PIRACY, GAMING, Genshin,
  LISTS, TECHNOLOGY, HARDWARE, WORK, YOUTUBE, ENTERTAINMENT, Kdramas).
- The web client's importer now sends the export's synthetic `Unsorted` folder to the
  system Unsorted collection instead of creating a visible collection.
- Reduced import write amplification: affected-tag recounts, one collection-count
  update per batch, and serialized group saves.

### 2026-11-29 — Self-hosted web client and live smoke test

- Added `web/`: a prebuilt, connection-only patch of the upstream MIT web client.
  UI/routes are untouched; only API/app/public URLs, redirect hosts, CSP/preconnect
  hosts, telemetry, and a runtime `/config.js` are changed.
- Added same-origin Caddy example and source-override scripts for rebuilding.
- Live server at `https://boond.example.com` responds `200` on `/healthz` and `/readyz`;
  unauthenticated `/v1/user` returns `401`.
- Live smoke test succeeded for signup, login, collection create, raindrop create,
  list, tags, public toggle, and public page render. The temporary account was removed;
  soft-deleted rows may remain until the retention purge.
- Note: the live deployment is the 2026-11-29 image and does not include the new
  `web/` static bundle until it is deployed separately.

### 2026-11-29 — Archive capture and cache serving

- Added an SSRF-guarded archive fetcher with private-IP checks at DNS and dial time,
  redirect limits, size/time caps, and HTML sanitization (removes scripts, frames,
  forms, event handlers, and `javascript:` URLs; absolutizes relative URLs).
- `pleaseParse` now schedules background capture; success stores
  `cache/{owner}/{id}.html` and marks `cache.ready`, failures store the specific
  `invalid-origin`/`invalid-timeout`/`invalid-size`/`failed` status.
- `GET /raindrop/{id}/cache` serves the archived HTML, supports `?download`, and
  `?json=1` returns an authenticated cache link.
- Added sanitizer/SSRF unit tests and a cache-status HTTP test.

### 2026-11-29 — Reminder sweep and device registration

- Added `reminder_sent_at` and `push_devices`.
- `POST /user/connect/fcm_device` now persists the device token.
- A startup worker sweeps due reminders once a minute, logs them, and marks them sent so
  they do not retry forever when FCM/SMTP is not configured.
- Added a store integration test for due/duplicate reminder behavior.

### 2026-11-29 — Public sitemap

- `/sitemap.xml` now lists public collections and inherited public descendants for
  confirmed owners, using canonical `/p/{username}/{slug}-{id}` URLs.
- Added a sitemap assertion to the public-page integration test.

### 2026-11-29 — Avatar crop and image validation

- Avatar and OAuth icon uploads now decode the image, center-crop to a square, scale to
  512×512 with Catmull-Rom, and store JPEG.
- Rejects malformed image bytes with `file_invalid` instead of storing arbitrary files.
- Added a 512×512 dimension assertion to the HTTP upload test and a unit test for the
  crop/scale helper.

### 2026-11-29 — Full-text search ranking

- Added a generated `search_vector` column (title A, excerpt B, note C, link D) with a
  GIN index.
- `sort=score` now orders by `ts_rank` for searched lists, with the existing filters
  still applied.
- Added a score-ordered search assertion to the core integration flow.

### 2026-11-29 — Atomic batch update

- Extracted raindrop mutation and SQL execution into shared helpers.
- `PUT /raindrops/{collectionId}` now resolves and access-checks every selected item
  before opening one transaction, then applies all updates together.
- Batch tag/media append semantics are preserved inside the shared transaction.
- Added an access-failure test proving a mixed-owner batch leaves the first item
  unchanged.

### 2026-11-29 — Atomic batch delete

- `DELETE /raindrops/{collectionId}` now resolves all selected items first, validates
  access, and applies trash/permanent deletion in one transaction; any inaccessible
  item leaves the batch untouched.
- Refreshes collection counts, owner stats, and tag counts after the transaction.
- Added coverage through the existing batch create/update/delete HTTP test.

### 2026-11-29 — Atomic batch raindrop create

- Extracted raindrop preparation and insert logic into shared helpers.
- `POST /raindrops` now validates the whole batch before opening a transaction and
  inserts all items in one transaction, preserving input order.
- Added an atomicity test: a valid first item plus an invalid second item leaves zero
  rows.

### 2026-11-29 — Collection ordering and moves

- Moving a collection into a child removes its root-group entry; moving it back to
  root re-adds it.
- Updating `sort` now shifts siblings in the destination parent; moving without an
  explicit sort appends at the end.
- Added integration coverage for move → nested → root and root reordering.

### 2026-11-29 — Public descendants and parentId shape

- Fixed public child pages: a non-public child is still readable when an ancestor is
  public, matching the descendant-inheritance rule; direct child pages now load.
- Public lookup falls back from a trailing numeric suffix to the literal slug, so
  slugs like `release-2024` still resolve.
- `collection.parentId` is always emitted (null for roots) while `parent` stays omitted.
- Added a public-child page test and member subcollection coverage.

### 2026-11-29 — Group/root consistency and scoped tags

- Moving an owned collection into a child now removes its root group entry; moving
  it back to root re-adds it.
- Tag rename/delete now uses the collection's descendant scope, so a scoped rename
  does not touch the same tag in a sibling collection.
- Verified scoped tag rename/delete and member-created subcollections with integration
  tests.

### 2026-11-29 — Nested collaboration and batch selection

- Members with write access can create subcollections under a shared parent; the
  resulting collection is owned by the parent owner and remains visible through the
  share.
- Added `ids=` selection to raindrop lists with access/scope checks and pagination.
- Tightened group payloads to accessible roots, one group per root.
- Avatar responses now return the full user; avatar/cover size limits are separate.

### 2026-11-29 — Batch create and root-group semantics

- Added `POST /raindrops` batch create (1–1000, input order, per-item validation via
  the single-create path) and integration coverage.
- Enforced group payload rules: root-accessible collections only, each root in at
  most one group; empty group collections serialize as `[]`.
- Fixed `PUT /user/avatar` to return the full user and separated avatar (10 MB) from
  cover (20 MB) limits.
- Added collection root/list/children assertions to the signup flow.
- Added `POST /raindrops` to the route table so imports can create chunks.

### 2026-11-29 — Core auth and collection hardening

- Added self-host email auto-confirm, signup email-required error code, password bounds,
  bootstrap confirmation, and unique-username/email conflict mapping.
- Added collection slug updates, insert-position shifting, color/cover validation,
  publish-time email verification, and group payload validation.
- Fixed trash/restore transitions (including `collectionId:-99` and
  `removed` toggles) to preserve `trashedFrom`, clear duplicates on link change, and
  avoid invalid `removed`/`collection_id` combinations.
- Added `ids` selection to raindrop lists, ETag/304 on the extension link cache, and
  blob/quota cleanup on permanent and empty-trash deletion.
- Added nested tag/filter scopes and aggregate tags by name across shared owners.
- Added a signup → auto-confirm → login → public-page integration test.
- Docker image runs as nonroot with a writable `/data` and builds both target arches.

### 2026-11-29 — Core collaboration hardening and container workflow

- Fixed shared-collection roots: a collection shared directly is now a root for the
  collaborator even when it has an owner-side parent; descendants stay non-root.
- Allowed members with write access to edit collection metadata (but not move or
  publish), and moved the DB update off owner-only filtering.
- Fixed tags in shared collections by scoping tags to accessible raindrops instead of
  the caller's tag owner; added nested tag/filter scopes.
- Preserved a viewer's own email in sharing lists while hiding other collaborators.
- Cleared collaborator group entries on unshare/removal.
- Added email auto-confirm for self-hosted signups (configurable), collection
  color/cover/title validation, public-publish email verification, raindrop field
  validation, `ids` selection for list queries, ETag/304 for the link cache, and
  blob/quota cleanup on permanent delete and empty-trash.
- Added `.github/workflows/build-push.yml`: manual dispatch with arbitrary tags and
  `v*` tag pushes, multi-arch GHCR builds, pinned actions, provenance/SBOM.
- Dockerfile now cross-compiles `linux/amd64` and `linux/arm64`.

### 2026-11-29 — TFA, JWT handoff, highlights, recent searches, merge

- Added TOTP setup/enable/disable with sealed secrets, recovery codes, signed
  5-minute login challenges, failure locking, and the disable-at-login flow.
- Added the desktop JWT handoff (`aud=boond-login`, 60 s, single-use `jti`) and
  exchange endpoint with replay protection.
- Added password reset/email confirmation token flows.
- Added global/scoped highlight listing and highlight TXT/CSV export.
- Added recent-search recording (debounced, capped at 20), listing, and clearing.
- Added collection merge with descendant movement, source cleanup, and count refresh.
- Integration tests cover TFA login, JWT replay, highlights, recent searches, and
  merge.

### 2026-11-29 — Import, export, and backups

- Added multipart import parsing for Netscape HTML, CSV, JSON, TXT, ENEX, and ZIP,
  returning the folder tree and counts without creating rows (matching the client's
  preview-then-create flow).
- Added `html`, `csv`, `txt`, and `zip` exports with UTC timestamps, tags, folders,
  notes, highlights, BOM-prefixed CSV, and size caps.
- Added backup records/artifacts, 10-minute coalescing, legacy plain-text response,
  JSON job id, listing, and owner-only HTML/CSV downloads.
- Added integration tests for all three import formats and all export formats plus a
  generated backup download.

### 2026-11-29 — OAuth applications and bearer tokens

- Added migration `0002_oauth.sql`: client icons/test tokens and authorization codes.
- Added client CRUD, secret rotation, owner-vs-connected-user revoke semantics,
  test tokens, and connection listing.
- Added authorization-code flow with registered redirect validation, state, PKCE
  (S256/plain), one-time codes, refresh-token rotation, password grant, and bearer
  access-token issuance.
- Added OAuth consent HTML and JSON consent data.
- Added an integration test covering client creation, test-token bearer auth,
  authorize → code → token → user, connections, and revoke.

### 2026-11-29 — Uploads, files, covers, avatars

- Added `internal/blob` filesystem store with traversal-safe keys, size limits,
  atomic put/cleanup, and unit tests.
- Added `PUT /raindrop/file`, `GET /raindrop/{id}/file`, raindrop/collection cover
  uploads, avatar upload, and `/media/*` for public covers/avatars.
- Added file metadata (`file_json`), quota accounting, MIME sniffing, filename
  sanitization, and attachment/inline serving.
- Added an HTTP integration test covering upload, byte-for-byte download, avatar
  fetch, and collection cover.

### 2026-11-29 — Sharing and public pages

- Added `internal/store/sharing.go`: collaborator list, reusable/per-email
  invitations, role changes, removal, leave, token join, collection tree bumps.
- Added `internal/store/public.go`: public lookup by owner/slug/id, descendant
  inheritance, public item projection, tags, tree.
- Added `internal/httpapi/sharing.go` and `public.go`: sharing endpoints,
  `collaborators/join`, server-rendered public pages, embed mode, RSS, JSON mode,
  canonical/OG meta, CSP.
- Added integration tests for member/viewer writes, invite acceptance, public page
  privacy projection, and public HTML/RSS endpoints.

### 2026-11-29 — Go server vertical slice

- Added `go.mod` (Go 1.27), `cmd/boond`, `internal/config`, `internal/domain`,
  `internal/platform`, `internal/auth`, `internal/store`, and `internal/httpapi`.
- Added embedded SQL migrations: users, sessions, collections/groups/shares,
  raindrops, highlights, tags, stats, outbox, OAuth clients/tokens, email tokens.
- Implemented:
  - Argon2id passwords, opaque tokens, username/email login, cookie sessions,
    bearer-token lookup, logout, account deletion, public user lookup;
  - collection CRUD, roots/all/children, bulk expand/view/sort, clean, lastAction;
  - raindrop CRUD, list/paging/sort/basic search, batch update/delete, trash/restore,
    tags, filters, links cache, duplicate lookup, preview;
  - `/v1` and `/rest/v1` aliases, CORS, CSRF for cookie writes, body limits, rate
    limiting, structured JSON errors.
- Added embedded-Postgres integration tests for the store and HTTP flows; core flow
  passes end-to-end (signup path, login, collections, raindrops, tags, trash, links).
- Added `Dockerfile` (distroless), Compose stack, `.env.example`, `Makefile`,
  Windows dev-DB helper.
- Known stubs return `501`: TFA, social/JWT handoff, OAuth, sharing/public pages,
  uploads/files/covers, archive, import/export, reminders, backups, global highlights.

### 2026-11-29 — Bootstrap

- Created the `boond` repository and branch `main`.
- Added `.gitignore`, `README.md`, `PROGRESS.md`, and `METHODS.md`.
- Cloned `developer-site`, `app`, `desktop`, and `android` at depth 1 under `_refs/`.
- Read all `developer-site/v1/**` pages plus the MCP page.
- Started extracting the app's data layer: `src/data/modules/api.js`,
  `src/data/sagas/**`, and `src/data/constants/**`.

### 2026-11-29 — Remote

- Created the original GitHub repository and set `origin`; it later moved to
  `Boond-Dev/server`.

### 2026-11-29 — Specification draft

- Added `SPEC.md` with the full compatibility contract: hosts/aliases, envelopes,
  auth, IDs, pagination, endpoint catalog, operation semantics, free-Pro policy,
  security, acceptance criteria.
- Added `docs/`: architecture reconstruction, API reference, PostgreSQL data model,
  auth/security, storage/media, search, import/export, sharing/public pages,
  Pro-feature matrix, client compatibility, and open questions.
- Added `research/api-docs.md` (documentation evidence) and
  `research/client-call-sites.md` (client evidence).
- Committed and pushed `9d67b1b`.
- Kicked off parallel reviews: Go implementation plan, test/conformance plan, and an
  adversarial spec consistency review.

### 2026-11-29 — Review and reconciliation

- Finished `docs/implementation-plan.md` (Go module/layout, libraries, config,
  interfaces, milestones, risks) and `docs/testing.md` (test pyramid, contract matrix,
  security/load/conformance gates).
- Ran an adversarial review (`research/spec-review.md`) and fixed all blockers:
  - uploads are PUT (`POST` alias) for avatar/import;
  - JSON body limit raised to 32 MiB for 1000-item batches;
  - `dangerAll` select-all semantics documented for `0`/`-1`/`-99`;
  - public descendants default to inherit, with an explicit strict mode;
  - `GET /backup` is text/plain by default; account deletion is GET-confirm + POST;
  - OAuth `/revoke` is owner-all vs connected-user-self;
  - `raindrops/links` streams completely (no silent truncation) with ETag;
  - `ai_suggestions=true` for the rules-based suggestion UI, assistant false.
- Reconciled the DDL (table order, FKs, archives `ready` check, `removed`,
  `highlights_text`, OAuth scope/test token, auth tables), search ranking, and the
  testing plan's module/route assumptions.
- Added `research/client-call-sites.md` with all 83 web/Android call sites plus hidden
  extension/desktop calls.


