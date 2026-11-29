# Boond

**Boond** (Hindi: *बूँद*, "drop") is a clean-room, self-hostable reimplementation of the
Raindrop.io server, written in Go.

The purpose of this repository is to specify the server precisely enough that:

1. the core server can be implemented in Go without guessing at wire behaviour;
2. existing Raindrop.io web, browser-extension, desktop, and Android clients can be
   pointed at a Boond instance with a small compatibility layer;
3. all former Raindrop.io **Pro** features except AI/ML integrations are available to
   every user for free on a self-hosted instance.

This repository is currently in the **reverse-engineering and specification** phase.
No production server code has been written yet. The implementation plan, API contract,
and reconstructed architecture live under [`docs/`](docs/README.md).

> Boond is not affiliated with or endorsed by Raindrop.io. Raindrop.io's source
> repositories are used only as behavioural references. Client code is not copied into
> the server.

## Repository map

| Path | Purpose |
| --- | --- |
| [`SPEC.md`](SPEC.md) | Canonical, implementation-ready server specification |
| [`docs/`](docs/README.md) | Detailed chapters that make up the specification |
| [`docs/architecture.md`](docs/architecture.md) | Reconstructed Raindrop.io architecture + Boond target design |
| [`docs/api-reference.md`](docs/api-reference.md) | Endpoint-by-endpoint wire contract |
| [`docs/data-model.md`](docs/data-model.md) | PostgreSQL schema and invariants |
| [`docs/client-compatibility.md`](docs/client-compatibility.md) | How the official clients will be pointed at Boond |
| [`research/`](research/) | Evidence notes extracted from the reference repositories |
| [`PROGRESS.md`](PROGRESS.md) | Running log of what has been done, in progress, and next |
| [`METHODS.md`](METHODS.md) | How the reverse engineering is performed and verified |
| `_refs/` | Local-only shallow clones of reference repositories (git-ignored) |

## What the specification covers

- **Wire contract:** every endpoint the official web app, extensions, desktop app, and
  Android app actually call, plus the documented public API, with both `/v1` and
  `/rest/v1` aliases.
- **Auth:** cookie sessions, bearer/OAuth tokens, test tokens, TOTP, email verification,
  password reset, Google/Apple native login, and the desktop JWT handoff.
- **Data:** users, nested collections, root groups, shared/public collections,
  raindrops, tags, highlights, reminders, files, archives, backups, and counts.
- **Behaviour:** trash/restore/permanent delete, batch operations, ordering,
  `lastAction` cache invalidation, duplicate detection, broken-link checks, import
  formats, exports, and public pages.
- **Architecture:** a pragmatic Go modular monolith on PostgreSQL + object storage,
  with a Postgres-backed job queue and optional headless browser.
- **Policy:** every non-AI Pro feature is free; AI/MCP is explicitly unsupported.

## Start here

1. Read [`SPEC.md`](SPEC.md) §§1–5 for scope, conventions, and auth.
2. Read [`docs/architecture.md`](docs/architecture.md) for the reconstructed system and
   the Boond target.
3. Read [`docs/api-reference.md`](docs/api-reference.md) and
   [`docs/data-model.md`](docs/data-model.md) before writing Go.
4. Read [`docs/client-compatibility.md`](docs/client-compatibility.md) before touching
   the official clients.
5. Read [`docs/open-questions.md`](docs/open-questions.md) for decisions that still need
   evidence.

## Reference repositories

- `https://github.com/raindropio/developer-site` — public REST API documentation
- `https://github.com/raindropio/app` — web app and browser extensions
- `https://github.com/raindropio/desktop` — Electron desktop app
- `https://github.com/raindropio/android` — Android app

## Status

**Specification: complete draft, reviewed against the client call sites and the public
API docs.** No server code has been written yet, by design; the next milestone is the
Go module skeleton and Phase 1 (auth/sessions). See [`PROGRESS.md`](PROGRESS.md) for the
live status and [`docs/open-questions.md`](docs/open-questions.md) for the remaining
protocol decisions.
