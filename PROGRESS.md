# Progress

This file is the running, append-only log of the Boond reverse-engineering and
specification effort. Update it before each commit. Newest entries go at the top of
**Log**; the **Now / Next / Done** sections are replaced as work changes.

## Now

- Reconciled the canonical spec, chapters, Go implementation plan, and test plan after
  the adversarial review; fixed all blockers (upload verbs, body limit, select-all,
  public descendants, backup/remove shape, OAuth revoke scope, links truncation, AI
  suggestion gate).
- Final consistency pass on DDL order, route coverage, table formatting, and links.

## Next

- Resolve the remaining protocol unknowns with a disposable live-account probe.
- Turn the spec into the Go module skeleton (`cmd/boond`, `internal/...`) and begin
  Phase 1 (auth/sessions).
- Draft an OpenAPI 3.1 file from `docs/api-reference.md` once the endpoint details are
  frozen.
- Build the client compatibility patch only after the server passes contract tests.

## Done

- 2026-11-29: Initialized the repository on branch `main`.
- 2026-11-29: Shallow-cloned the four reference repositories into `_refs/` (ignored).
- 2026-11-29: Read the full public developer-site documentation (v1 REST + MCP).
- 2026-11-29: Extracted all 83 web/Android API call sites and the extension/desktop
  hidden calls; wrote `research/client-call-sites.md`.
- 2026-11-29: Wrote the canonical `SPEC.md`, the reconstructed architecture, API
  reference, data model, auth/security, storage/media, search, import/export, sharing,
  Pro-feature policy, client compatibility, and open questions.

## Log

### 2026-11-29 — Bootstrap

- Created the `boond` repository and branch `main`.
- Added `.gitignore`, `README.md`, `PROGRESS.md`, and `METHODS.md`.
- Cloned `developer-site`, `app`, `desktop`, and `android` at depth 1 under `_refs/`.
- Read all `developer-site/v1/**` pages plus the MCP page.
- Started extracting the app's data layer: `src/data/modules/api.js`,
  `src/data/sagas/**`, and `src/data/constants/**`.

### 2026-11-29 — Remote

- Created the private GitHub repository `driftywinds/boond` and set `origin`.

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
