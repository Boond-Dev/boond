# START HERE

Boond is a self-hostable, Raindrop.io-compatible bookmark manager. This repository
contains the **server, web client, and browser extensions**. The Android client lives
in [`Boond-Dev/android`](https://github.com/Boond-Dev/android).

This is **not** a wholesale fork of the Raindrop.io server. The server is a clean-room
Go implementation; the web and extension clients are built from the upstream Raindrop
client with a small maintained patch layer.

## Try the hosted demo

- **Web UI:** <https://web.200144.xyz>
- **API:** <https://api.200144.xyz>
- **Username:** `demo`
- **Password:** `demodemo`

This is a shared demo account; don't store private or sensitive data in it.

## Repository layout

| Path | What it is |
| --- | --- |
| [`cmd/boond`](cmd/boond) | Server entrypoint (`serve`, `migrate`, `version`) |
| [`internal/`](internal) | Go API, store, auth, search, backups, admin, mailer, S3 |
| [`web/`](web) | Web client source overrides and prebuilt static bundle |
| [`extension/`](extension) | Chrome/Firefox extension overrides, bundles, packaging scripts |
| [`branding/`](branding) | Reusable Boond branding/patch assets |
| [`assets/`](assets) | Canonical Boond logo and extension icon |
| [`docs/`](docs) | Detailed specification-derived chapters |
| [`SPEC.md`](SPEC.md) | Canonical implementation specification |
| [`PROGRESS.md`](PROGRESS.md) | Current status, decisions, and running log |

## First steps for a new agent

1. Read [`README.md`](README.md) for install/deploy and the current status.
2. Read [`PROGRESS.md`](PROGRESS.md) for what is implemented, deferred, and in flight.
3. Read [`SPEC.md`](SPEC.md) and the chapter index [`docs/README.md`](docs/README.md).
4. Copy [`.env.example`](.env.example) to `.env` for local work. For security and
   deployment configuration, read [`docs/auth-security.md`](docs/auth-security.md) and
   [`docs/admin.md`](docs/admin.md).
5. Run the tests before changing server behavior:

   ```sh
   go test ./...
   go test -tags=integration ./internal/httpapi
   ```

6. For UI/client work, read [`docs/upstream-maintenance.md`](docs/upstream-maintenance.md)
   before rebuilding.

## How upstream patching works

### Server

The Go server is clean-room code. It deliberately follows the public API contract and
the behaviour observed in the official clients; it is not a fork of a Raindrop server
implementation.

Relevant docs:

- [`docs/api-reference.md`](docs/api-reference.md)
- [`docs/architecture.md`](docs/architecture.md)
- [`docs/data-model.md`](docs/data-model.md)
- [`docs/client-compatibility.md`](docs/client-compatibility.md)
- [`docs/auth-security.md`](docs/auth-security.md)
- [`docs/storage-media.md`](docs/storage-media.md)
- [`docs/search.md`](docs/search.md)
- [`docs/sharing-public.md`](docs/sharing-public.md)

### Web and extensions

The clients are based on the upstream Raindrop app (`v5.8.6` when this layer was
created). Do **not** edit the built/vendored client files as the primary change.

- Web connection/branding overrides: [`web/overrides/`](web/overrides)
- Extension overrides: [`extension/overrides/`](extension/overrides)
- Branding patch layer: [`branding/`](branding)
- Upgrade/rebuild runbook: [`docs/upstream-maintenance.md`](docs/upstream-maintenance.md)
- Extension setup/release notes: [`extension/README.md`](extension/README.md)
- Web build notes: [`web/README.md`](web/README.md)

The intended loop is:

```text
clone upstream client -> apply Boond overrides -> build -> test -> refresh vendored output
```

Keep future upstream updates reproducible from **upstream + overrides**, not from
hand-edited generated files.

### Android

Android is a separate repository:

[`Boond-Dev/android`](https://github.com/Boond-Dev/android)

It uses the same overlay model over `raindropio/android`. Read its
[`START_HERE.md`](https://github.com/Boond-Dev/android/blob/main/START_HERE.md) and
[`docs/upstream-maintenance.md`](https://github.com/Boond-Dev/android/blob/main/docs/upstream-maintenance.md)
before touching it.

## Current status and scope

Implemented: core API, auth/TFA/OAuth, collections/raindrops/tags, sharing/public
pages, imports/exports, lossless backups, automatic/S3 backups, duplicate detection,
SMTP, favicon/render proxy, admin console, web UI, Chrome/Firefox extensions.

Deferred/out of scope: reminder delivery, broken-link scanning, rendered-content
full-text search, social sign-in, Dropbox/GDrive/OneDrive OAuth backups, desktop
client; Android is on the roadmap.

Current decisions and release history are in [`PROGRESS.md`](PROGRESS.md).

## Admin and operations

- First admin: set `BOOND_ADMIN_PASSWORD` (12+ chars) before first start, or run
  `boond admin create` / `boond admin reset-password`. No password is logged.
- Admin console: `/admin`
- Admin guide: [`docs/admin.md`](docs/admin.md)
- Backups: [`docs/backup-format.md`](docs/backup-format.md)
- Deployment/container notes: [`README.md`](README.md) and [`docker-compose.yml`](docker-compose.yml)
- Image workflows: [`.github/workflows/build-push.yml`](.github/workflows/build-push.yml),
  [`.github/workflows/build-web.yml`](.github/workflows/build-web.yml)

## Working agreements

- Update [`PROGRESS.md`](PROGRESS.md) with behaviour/scope changes.
- Add regression tests for endpoint/export/auth changes.
- Keep client changes in the override layer and rebuild through the documented path.
- Never commit `.env`, secrets, TOTP secrets, SMTP/S3 credentials, or admin
  passwords.
- `assets/boond.svg` is a palette source only; do not use it in builds.
- Treat upstream clients as behavioural oracles, not as code to copy into the server.

