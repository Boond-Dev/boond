# Progress

This file is the running, append-only log of the Boond reverse-engineering and
specification effort. Update it before each commit. Newest entries go at the top of
**Log**; the **Now / Next / Done** sections are replaced as work changes.

## Now

- Scaffolding the repository, methodology, and evidence intake.
- Mining the public API contract from `raindropio/developer-site` and the actual
  client call sites in `raindropio/app`, `desktop`, and `android`.

## Next

- Reconcile every documented endpoint with every client call site.
- Reconstruct server-side services, storage, queues, search, and permission model.
- Write the canonical Go specification and OpenAPI contract.
- Build a conformance checklist for the future web/extension compatibility patch.

## Done

- 2026-11-29: Initialized the repository on branch `main`.
- 2026-11-29: Shallow-cloned the four reference repositories into `_refs/` (ignored).
- 2026-11-29: Read the full public developer-site documentation (v1 REST + MCP).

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
