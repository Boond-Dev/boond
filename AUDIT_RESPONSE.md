# Audit response

Mapping of the 2026-11-30 server audit to the code. Verification commands are at the
bottom. Some fixes changed defaults; see the migration notes in `README.md` and
`docs/auth-security.md`.

| ID | Status | Main changes |
| --- | --- | --- |
| BND-01 | Fixed | `.env.example` no longer contains a JWT secret. Empty secrets are generated once under `$BOOND_STORAGE_PATH/secrets/jwt.key` (0600), short values are rejected and the retired public example is rotated once with a warning, and TOTP sealing uses an HKDF-derived key. |
| BND-02 | Fixed | `doneURIAllowed` rejects backslashes/control characters/`//` and requires exact scheme+host for absolute URLs; safe relative same-origin redirects remain. |
| BND-03 | Fixed | The OAuth `password` grant is removed (unsupported grant type); the dead implementation was deleted. |
| BND-04 | Fixed | Shared 2FA path enforces per-challenge and per-account locks, TOTP step replay protection, and atomic recovery-code consumption. |
| BND-05 | Fixed | Cache responses are served with `sandbox` CSP + nosniff; sanitizer removes base/svg/style/form elements, event/style/srcdoc attributes, and only permits http/https/mailto/tel after control-character checks. |
| BND-06 | Fixed | Favicons are accepted only by magic bytes (no SVG), every path is checked, type is derived from bytes, CSP is sandboxed, and requests are rate-limited. |
| BND-07 | Fixed | Admin bootstrap only runs with zero admins, never promotes by username, requires a 12+ password, and adds `boond admin create|reset-password`. Reserved names are rejected. Migration 0010 only promotes when exactly one user exists. |
| BND-08 | Fixed | Compose Postgres/Adminer/API ports bind to loopback and Postgres requires `POSTGRES_PASSWORD`. |
| BND-09 | Fixed | `image.DecodeConfig` + pixel/side caps run before `image.Decode`; decoding is bounded by a semaphore. |
| BND-10 | Fixed | Trusted-proxy CIDRs + rightmost-untrusted X-Forwarded-For/X-Real-IP, endpoint limits for login/signup/forgot/2FA/OAuth token, limiter before auth, and periodic window pruning. |
| BND-11 | Fixed | All Argon2 calls share a bounded semaphore (`BOOND_PASSWORD_CONCURRENCY`, max 4). |
| BND-12 | Fixed | `BOOND_SIGNUP=open|closed|invite` (default closed), 5 GiB quota, email confirmation default off, signup throttling, generic conflict errors. |
| BND-13 | Fixed | OAuth scopes are normalized/enforced; admin APIs are session-only; consent requires explicit allow; test tokens are hashed/expiring; PKCE `plain` is rejected; refresh tokens expire and reuse revokes the family. |
| BND-14 | Fixed | Password/email/2FA/delete flows require re-authentication, password changes revoke sessions and reissue the current one, unconfirmed logins are blocked by default, and `/v1/user/sessions` lists/revokes sessions. |
| BND-15 | Fixed | `/iframeable` now uses the dial-time-safe archive fetch, `/render` requires auth and validates its target, and CGNAT/NAT64/6to4/private ranges are denied. |
| BND-16 | Fixed | Non-blocking archive queue with per-user cap, atomic quota reservations and image accounting, backup retention/rate limit, background manual backups, import size/depth caps, config/URL/field limits, and batch size caps. |
| BND-17 | Fixed | Admin secrets are AES-GCM encrypted at rest and masked in the API, only changed settings are saved, no admin password is logged, `pg_dump` uses `PGPASSWORD`, config parsing fails loudly, and admin pages have frame protection. |
| BND-18 | Partial | Logout/backup state changes are POST-first, extension origins must be explicitly allowlisted; invite/join and 2FA setup remain GET-compatible for official clients. |
| BND-19 | Fixed | CSV formula escaping, public email hash removed, media URL validation, canonical email storage, forgot-password limits, targeted user updates, atomic quota checks, nosniff/CSP on file downloads, expiry cleanup, complete account purge, no reminder content in logs, SameSite-aware logout. |

## QoL items

- Email invites now return links and send mail when SMTP is configured.
- `text/plain` and JSON uploads are accepted by parsed media type.
- OAuth icons are served from `/media/oauth-icons/*`.
- Upload/media/backup/dump handlers extend request deadlines.
- Manual backups are background jobs (`?wait=1` for synchronous tests) with status
  polling through `/v1/backups`.
- Admin settings are validated with a dry-run config load; effective values are
  applied only on restart.
- `/version` reports the ldflags build, and `boond healthcheck`/`boond doctor` exist.
- Dockerfile and compose include health checks.
- Cleanup loop removes expired sessions, JWT replay rows, TFA challenges, email
  tokens, OAuth codes, and old revoked OAuth tokens.
- Admin actions write to `audit_logs`.
- `govulncheck`, `go vet`, and Dependabot are configured.
- Request-scoped collection-access caching removes the worst N+1s without stale
  cross-request permissions.

## Verification

```sh
go test ./...
go vet ./...
go test -tags=integration ./internal/httpapi ./internal/store
```

The integration suite needs PostgreSQL; the test harness downloads a temporary
cluster when `testing.Short()` is not set.

