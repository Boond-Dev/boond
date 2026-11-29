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
| [`research/`](research/) | Evidence notes extracted from the reference repositories |
| [`PROGRESS.md`](PROGRESS.md) | Running log of what has been done, in progress, and next |
| [`METHODS.md`](METHODS.md) | How the reverse engineering is performed and verified |
| `_refs/` | Local-only shallow clones of reference repositories (git-ignored) |

## Reference repositories

- `https://github.com/raindropio/developer-site` — public REST API documentation
- `https://github.com/raindropio/app` — web app and browser extensions
- `https://github.com/raindropio/desktop` — Electron desktop app
- `https://github.com/raindropio/android` — Android app

## Status

See [`PROGRESS.md`](PROGRESS.md) for the live status. The first deliverable is the
server specification; implementation follows once the spec is reviewed.
