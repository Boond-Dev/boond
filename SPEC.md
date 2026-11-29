# Boond Server Specification

**Status:** draft for implementation review  
**Target:** a clean-room, self-hostable Raindrop.io-compatible server in Go  
**Product name:** Boond (Hindi *बूँद*, "drop")  
**Scope:** Raindrop.io REST API v1 and the client-visible server surface used by the
web app, browser extensions, Electron desktop app, and Android app. AI/ML features are
out of scope. Every non-AI Pro feature is available to every user for free.

This document is normative. The key words MUST, MUST NOT, REQUIRED, SHOULD, SHOULD
NOT, and MAY are used as defined in RFC 2119. Chapters in [`docs/`](docs/README.md)
elaborate individual areas; where this document and a chapter disagree, this document
wins and the chapter is a bug.

---

## 1. Goals and non-goals

### 1.1 Goals

1. Serve the Raindrop.io REST API under both `/v1/...` and `/rest/v1/...`, with the
   request/response shapes that the official clients actually consume.
2. Support cookie sessions (web, extension, desktop) and bearer tokens (API, OAuth,
   mobile) against the same data.
3. Reproduce the observable resource model: users, collections (nested, shared,
   public), raindrops, tags, highlights, filters, imports, exports, backups, files,
   covers, archives, previews, and reminders.
4. Reproduce client-critical side effects: automatic metadata parsing, thumbnails,
   counts, `lastAction`, trash/restore, duplicate detection, and broken-link status.
5. Make all non-AI Pro functionality free and enabled by default. `pro` is `true` for
   every active user; no billing, plan enforcement, or subscription checks exist.
6. Run as a single Go binary against PostgreSQL plus local or S3-compatible object
   storage. Redis MUST NOT be required. Docker Compose is the reference deployment.
7. Be implementable without access to Raindrop.io's private source. Where behaviour is
   inferred, this spec says so.

### 1.2 Non-goals

- AI/ML: semantic search, Stella, AI-generated summaries/chat, embeddings, MCP, and
  `/rest/v2/ai/*`. These MUST return a clean "not implemented" error. The server sets
  `config.ai_assistant=false` so the chat UI is hidden. It sets `ai_suggestions=true`
  because the same flag also gates the **rules-based** collection/tag suggestion UI
  (`POST /raindrop/suggest`), which Boond implements with local history/frequency and
  no AI service. The client patch should relabel or remove AI-specific copy, not
  disable those non-AI suggestions.
- Reimplementing Raindrop.io's internal MongoDB schema, service boundaries, or
  deployment topology.
- Payment processing, invoices, plan upgrades, app-store in-app purchases, or billing
  webhooks. Legacy subscription endpoints return a stable free-Pro response.
- Social login providers beyond Google and Apple (Facebook/Twitter/VK are legacy and
  MUST return `501`/`not_configured` unless an operator configures them).
- Cloud backup destinations (Dropbox/Google Drive/OneDrive) in the first release. The
  endpoints exist; they return `unsupported_provider` unless configured.
- Exact byte-for-byte email templates, marketing pages, or help-centre content.

### 1.3 Compatibility targets

| Client | Evidence | Required compatibility |
| --- | --- | --- |
| Web app 5.8.x | `raindropio/app` | Full API, cookie login, OAuth app management, public pages, imports/exports |
| Browser extensions | `raindropio/app/src/target/extension` | Cookie auth, host permissions, `raindrops/links`, highlights, badges |
| Electron desktop | `raindropio/desktop` | JWT login redirect, `rnio://` deep links, file upload, embedded web app |
| Android | `raindropio/android` | Cookie auth, native Google/Apple login, FCM registration, reader/preview, files |
| Public API clients | `raindropio/developer-site` | OAuth2/test tokens, bearer auth, documented v1 resources |

The official clients currently hard-code `https://api.raindrop.io/v1/` and other
Raindrop.io hosts (`app:src/data/constants/app.js#L13`). A later compatibility patch
will point them at a Boond instance. Boond MUST therefore make every base URL,
cookie domain, OAuth redirect, public media URL, and public page origin configurable.

---

## 2. System context

```
Browser / extension / desktop / Android
        │  HTTPS, cookies or bearer
        ▼
┌──────────────────────────────────────────────────────────────┐
│ Boond process (single Go binary)                             │
│  API router ─ auth ─ rate limit ─ CORS ─ handlers            │
│      │                                                       │
│      ├── domain services (users, collections, raindrops, …)  │
│      ├── search / filter query engine                        │
│      ├── worker pool (parse, archive, screenshots, backups)  │
│      └── public-page renderer / media proxy                  │
└──────┬───────────────────────┬───────────────────────┬───────┘
       │                       │                       │
 PostgreSQL 16            object storage           SMTP relay
 (data, queue, FTS)       (local disk or S3)       (transactional mail)
```

A single binary is both API and worker. `boond serve` runs HTTP plus workers;
`boond worker` runs workers only; `boond migrate` applies migrations. Horizontal
scaling is supported with PostgreSQL advisory locks and `FOR UPDATE SKIP LOCKED`.
Redis is an optional cache/rate-limit backend, never a correctness dependency.

The reconstructed Raindrop.io topology (API behind Cloudflare/DigitalOcean App
Platform, static web on Vercel, render/favicon workers on `rdl.ink`,
`*.raindrop.page` public pages, `up.raindrop.io` media) is documented in
[`docs/architecture.md`](docs/architecture.md). Boond deliberately collapses those
into one deployable unit while preserving the public URL surface through aliases.

---

## 3. Hosts, origins, and base paths

### 3.1 Configurable public URLs

Boond MUST expose these settings. Every absolute URL the server emits is derived from
them; no domain is hard-coded.

| Setting | Example | Purpose |
| --- | --- | --- |
| `BOOND_PUBLIC_URL` | `https://boond.example.com` | Canonical site origin; public pages, links, redirects |
| `BOOND_API_URL` | `https://boond.example.com` | API origin; may equal public URL |
| `BOOND_APP_URL` | `https://boond.example.com` | Web app origin for post-login redirects |
| `BOOND_MEDIA_URL` | `https://boond.example.com/media` | Absolute base for uploaded files, covers, avatars |
| `BOOND_PUBLIC_PAGE_DOMAIN` | `boond.example.com` | Public collection pages; supports `{username}` subdomains when wildcard DNS is configured |
| `BOOND_COOKIE_DOMAIN` | `.example.com` | Optional parent-domain cookie; empty means host-only |
| `BOOND_ALLOWED_ORIGINS` | CSV | CORS allowlist, including extension origins |
| `BOOND_TRUSTED_PROXIES` | CIDR list | Forwarded-header trust |

### 3.2 API path aliases

The official clients call `https://api.raindrop.io/v1/...`
(`app:src/data/constants/app.js#L13`), while the developer documentation publishes
`https://api.raindrop.io/rest/v1/...` (`developer-site/README.md#L15-L25`). Boond MUST
serve identical handlers under all of:

- `/v1/...`
- `/rest/v1/...`

The OAuth authorization and token exchange endpoints additionally MUST be served at:

- `/oauth/authorize`, `/oauth/access_token`
- `/v1/oauth/authorize`, `/v1/oauth/access_token`

This covers documented URLs that point at `https://raindrop.io/oauth/...` and client
flows that point at `https://api.raindrop.io/v1/auth/...`.

Unknown `/v2/...` paths MUST return `404` with the standard error envelope. `/rest/v2/ai/*`,
`/v2/ai/*`, `/v1/ai/*`, and `/rest/v1/ai/*` MUST return `501` with
`{"result":false,"error":"not_implemented","errorMessage":"AI features are not part of Boond"}`.

### 3.3 Site paths

| Path | Behaviour |
| --- | --- |
| `/` | Optional redirect to `BOOND_APP_URL`; if static web is bundled, serve it |
| `/account/*`, `/my/*`, `/settings/*`, `/add`, `/join/*`, `/extension/*` | Client-side app routes; serve the SPA index if bundled, else redirect to app |
| `/{username}` | Public profile page (only when the user has at least one public collection) |
| `/{username}/{slug-or-id}` | Public collection page (wildcard subdomain or path host) |
| `/p/{username}/{slug-or-id}` | Path-style fallback when wildcard DNS/TLS is unavailable |
| `/{username}/{slug-or-id}/view/{params}` | Public page with path-style view parameters (`theme`, `sort`, `page`, `perpage`, `search`) |
| `/{username}/{slug-or-id}/share` | Embeddable public page |
| `/{username}/{slug-or-id}/feed` | RSS 2.0 feed of the public collection |
| `/healthz`, `/readyz`, `/metrics` | Liveness, readiness, Prometheus metrics (metrics protected or bound internally) |

`{slug-or-id}` accepts `{id}`, `{slug}`, or `{slug}-{id}`. The web app generates
`https://{username}.raindrop.page/{slug||''}-{id}`
(`app:src/co/collections/sharing/public/link.js#L12`); Boond SHOULD support both
wildcard subdomains and path-style fallback when wildcard DNS/TLS is unavailable.

---

## 4. Request and response conventions

### 4.1 Content types

- JSON requests: `Content-Type: application/json`, UTF-8.
- HTML form login/2FA: `application/x-www-form-urlencoded` (the web app posts forms
  directly to the API; see `app:src/routes/account/login/index.js#L28`).
- Uploads: `multipart/form-data`.
- Responses: `application/json; charset=utf-8` except exports, media, previews, public
  pages, RSS, and `raindrops/links` (plain text).
- Requests with bodies MUST enforce a configured body limit. Default API JSON limit:
  32 MiB, sized for a 1000-item `POST /raindrops` batch where title/excerpt/note can each
  reach their maximum. Upload limits are separate and per file type (see §12.3). A
  single-item request larger than 32 MiB is rejected with 413; if an operator supports
  larger batches, the limit is configurable.

### 4.2 Success envelopes

| Shape | Body |
| --- | --- |
| Single resource | `{"result":true,"item":{...}}` |
| List | `{"result":true,"items":[...]}` plus `count` where paginated |
| Action | `{"result":true}` plus operation-specific fields (`modified`, `count`, `ids`, `link`, `role`, …) |
| Authenticated user | `{"result":true,"user":{...}}` |
| OAuth token | `{"access_token":"…","refresh_token":"…","expires_in":1209599,"expires":1767225600,"token_type":"Bearer"}` |

OAuth `expires` is emitted as a Unix timestamp in **seconds** (the docs' "milliseconds"
comment is wrong); `expires_in` is authoritative and clients should use it.

Some endpoints return fields at the top level rather than inside `item`:
`GET /user/stats`, `GET /filters/{collectionId}`, `GET /collection/{id}/lastAction`,
`GET /tags/{collectionId}`, `GET /backups`, and `GET /raindrops/recent/search`.
These shapes are fixed by the clients and MUST NOT be normalized into `item`.

### 4.3 Error envelope

All JSON errors MUST use:

```json
{"result": false, "error": "validation", "errorMessage": "title is required"}
```

- `error` MAY be a stable string code or a legacy integer (`-1` for generic not found).
- `errorMessage` is human-readable and MUST NOT contain secrets or stack traces.
- HTTP status MUST be meaningful: 400 validation, 401 unauthenticated, 403 forbidden,
  404 not found, 405 method, 409 conflict, 413 too large, 422 semantic validation,
  429 rate limited, 500 internal, 501 unsupported, 503 unavailable.
- Authentication failures MUST include `"auth": false` in addition to `result:false`.
  The web client treats `json.auth === false` as a 401 even when the HTTP status is
  200 (`app:src/data/modules/api.js#L163-L171`). Boond SHOULD still send HTTP 401.
- Validation errors SHOULD use the offending field name as `error` where the legacy
  server did (e.g. `"error":"view"`).
- Not-found collections, raindrops, users, and clients use HTTP 404.
- A request that is syntactically valid but references a collection the user cannot
  access MUST return 404, not 403, to avoid resource enumeration.
- `GET /import/url/parse` is special: it returns `result:true` and a fallback item
  even when parsing fails, with `error` and `errorMessage` fields (see §8.9).

### 4.4 Timestamps

All server timestamps are ISO 8601 UTC with milliseconds:

```
YYYY-MM-DDTHH:mm:ss.sssZ
```

Inputs SHOULD accept ISO 8601 strings, Unix seconds, Unix milliseconds, and numeric
strings. Outputs MUST be UTC strings. Date-only search filters use `YYYY-MM-DD` and
`YYYY-MM`.

### 4.5 Identifiers

| Entity | Wire type | Generation |
| --- | --- | --- |
| user `_id` | JSON number (int64) | PostgreSQL identity, start at 1 |
| collection `_id` | JSON number (int64), positive | PostgreSQL identity, start at 1,000,000 |
| raindrop `_id` | JSON number (int64), positive | PostgreSQL identity, start at 1,000,000,000 |
| system collection `_id` | number | fixed `0`, `-1`, `-99`; synthetic `-100`, `-101` are client-only |
| OAuth client `_id` | string, 24 hex chars | random 12 bytes, Mongo ObjectId style |
| highlight `_id` | string, 24 hex chars | random 12 bytes |
| backup `_id` | string, 24 hex chars | random 12 bytes |
| invite/token | opaque string | 32 random bytes, base64url; only a hash is stored |

Numbers MUST be emitted as JSON numbers, not strings. IDs keep the same numeric type
across all responses. Clients compare with `parseInt` and `==`, so leading zeros are
not allowed.

### 4.6 Pagination

- `page` is zero-based (`0`, `1`, `2`, …).
- `perpage` default 25, maximum 50. The web client sends `perpage=40`
  (`app:src/data/constants/bookmarks.js#L2`). Values above 50 MUST be clamped to 50.
- `count` is the total number of matching items, independent of page.
- A page beyond the end returns `{result:true,items:[],count:N}`.
- `GET /raindrops/links` and export endpoints are not paginated in the same way; they
  stream all matching rows with bounded memory.

### 4.7 HTTP caching and conditional requests

- JSON API responses MUST send `Cache-Control: private, no-store` unless explicitly
  documented (public pages and immutable media are cacheable).
- `GET /raindrop/{id}/cache` redirects to a short-lived signed URL.
- Public pages SHOULD send `Cache-Control: public, max-age=60, stale-while-revalidate=300`
  and a weak `ETag` based on collection `lastAction`.
- Media objects under content hashes or generated names SHOULD be
  `Cache-Control: public, max-age=31536000, immutable`.

### 4.8 CORS

For browser clients, Boond MUST:

- echo an allowed `Origin` in `Access-Control-Allow-Origin`;
- set `Access-Control-Allow-Credentials: true` for cookie flows;
- allow methods `GET, POST, PUT, PATCH, DELETE, OPTIONS`;
- allow headers `Authorization, Content-Type, Accept, Origin, X-Requested-With,
  If-None-Match, Range`;
- expose `ETag, Content-Type, Content-Disposition, Content-Length, Accept-Ranges,
  Location, X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset,
  RateLimit-Remaining, RateLimit-Reset`;
- reply `204` to `OPTIONS` with `Access-Control-Max-Age: 600`.

The developer docs advertise CORS with credentials and expose rate-limit headers
(`developer-site/README.md#L69-L80`). Never use `*` when credentials are enabled.
Extension origins (`chrome-extension://…`, `moz-extension://…`, `safari-web-extension://…`)
MUST be explicitly allowlisted by ID or by an operator-configured prefix.

### 4.9 Rate limiting

- Default: 120 requests per minute per authenticated user for bearer/OAuth traffic,
  matching the public API (`developer-site/README.md#L47-L67`).
- Cookie-session traffic default: 600 requests per minute per user, 120 per minute per
  IP for anonymous traffic. All values configurable.
- Responses MUST include:
  `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset` (UTC epoch
  seconds), and the legacy alias `RateLimit-Remaining` for compatibility with the docs.
- On limit: HTTP 429, `Retry-After`, and the standard error envelope with
  `error:"rate_limit"`.
- Successful requests consume quota; `OPTIONS` and `healthz` do not.
- Heavy endpoints have separate budgets so app startup cannot starve them:
  exports 10/min/user, imports 10/min/user, backups 1/10min/user, `raindrops/links`
  30/min/user. They still count against the general bucket.
- Implementation may use an in-process token bucket plus PostgreSQL counters; Redis is
  optional for multi-instance accuracy. Limits are per user, never per token (a user
  with ten tokens must not get ten times the quota).

### 4.10 Request IDs and logging

Every request gets a `X-Request-ID` (accept inbound if valid, else generate). Logs are
structured JSON with request ID, route, status, latency, user ID, and error code. Never
log passwords, cookies, bearer tokens, TOTP codes, or full email bodies.

---

## 5. Authentication and authorization

### 5.1 Principals

A request is authenticated as exactly one principal:

1. **Cookie session** — browser/extension/desktop. HttpOnly session cookie.
2. **Bearer token** — OAuth access token or long-lived test token.
3. **Anonymous** — public pages, public collection reads, health, OAuth authorize
   (login may be required), and a small allowlist of read-only endpoints.

If both cookie and bearer are present, bearer wins for API semantics; cookie wins for
browser form submissions. Never mix identities within one request.

### 5.2 Cookie sessions

- Cookie name: `boond_session` by default; configurable. Value is an opaque 256-bit
  random token; the database stores only a SHA-256 hash (indexed for lookup).
- Attributes: `HttpOnly; Secure; SameSite=Lax; Path=/`. If `BOOND_COOKIE_DOMAIN` is
  set, add `Domain=`. Never use `SameSite=None` unless an operator explicitly needs
  cross-site embedding and understands the CSRF risk.
- Idle timeout default 30 days; absolute timeout default 180 days. Refresh the idle
  expiry on activity at most once per hour.
- Session record: user, token hash, created, last seen, expires, IP, user agent,
  `revoked_at`. Logout revokes the current session; `?all` revokes all sessions.
- Session cookie is set by login, signup, JWT exchange, TFA completion, and social
  login. It is cleared on logout and account deletion.

### 5.3 Bearer tokens

- `Authorization: Bearer <token>`, case-insensitive scheme.
- Normal OAuth access tokens expire after 14 days (`1209599` seconds), matching the
  documented behaviour. Refresh tokens are single-use and rotate.
- Test tokens issued from `oauth/client/{id}/test_token` do not expire until revoked;
  they are bound to the client owner and carry the same rights as a normal token.
- Store only a SHA-256 hash (or HMAC with a server-wide pepper) of access, refresh, and
  test tokens. Never store plaintext. Prefix tokens (`rdt_`, `rdr_`, `rdtest_`) to make
  accidental leakage detectable.
- Token verification is constant-time; revocation is immediate.

### 5.4 Password authentication

- Email or username login (`auth/email/login`), email signup (`auth/email/signup`).
- Passwords hashed with Argon2id (memory 64 MiB, iterations 3, parallelism 2, 16-byte
  salt, 32-byte key) or bcrypt cost 12 as a fallback. Rehash on login when parameters
  change.
- Minimum password length 8; maximum 256. Reject empty and whitespace-only.
- Usernames unique, case-insensitive, 1–64 chars, `[a-zA-Z0-9][a-zA-Z0-9_-]*`
  (the signup UI enforces this pattern: `app:src/routes/account/signup/index.js#L55`).
- Email unique, case-insensitive, normalized lowercase. Signup requires email unless
  the legacy path sends the placeholder `0`; Boond MUST reject `"0"` for new accounts
  and instead require a real email. This is a deliberate divergence because Boond is
  self-hosted and account recovery needs a real address; document it in the release
  notes.
- Login with an unverified email is allowed; publishing a public page requires
  verification.
- Generic login failure message: `Invalid email or password`. Do not reveal whether
  the account exists. Apply per-IP and per-account rate limits and a small constant
  delay on failure.

### 5.5 Two-factor authentication (TOTP)

- TOTP SHA-1, 6 digits, 30-second step, ±1 step window. Secret is 20 random bytes,
  base32-encoded for `otpauth://`; encrypt at rest with an application key.
- `GET /user/tfa` returns `{secret, qrCode}`. `qrCode` is a data URI PNG.
- `POST /user/tfa {code}` enables TFA and returns `{user, recoveryCode}`. Recovery code
  is shown once; store hashes of 10 single-use codes.
- `DELETE /user/tfa {code}` disables TFA after verifying a code.
- When TFA is enabled, password login returns `{result:true, tfa:"<challenge>"}` and no
  session. The challenge is a short-lived signed token (5 minutes), single-use.
  `POST /auth/tfa/{challenge} {code}` completes login and sets the session.
- `DELETE /auth/tfa/{challenge} {code}` verifies the code and **disables TFA** for the
  challenge's user, revokes the challenge, and returns success without creating a
  session. This is the client's "disable 2FA while logging in" flow; it is not merely a
  cancel. Form callers receive a 303 to the app. (A logged-in user can also disable via
  `DELETE /user/tfa`.)
- TOTP failures are rate limited: 5 attempts per challenge, then 423/429; 10 failures
  per account per 15 minutes, then a 15-minute lockout.
- Recovery codes can be used in place of TOTP.

### 5.6 OAuth2

Public API clients use the authorization-code flow documented at
`developer-site/v1/authentication/token.md`. Boond implements:

- `GET /oauth/authorize` with `client_id`, `redirect_uri`, optional `response_type=code`,
  optional `state`, optional PKCE `code_challenge`/`code_challenge_method=S256`.
  - Requires a logged-in cookie session. If absent, redirect to the app login page with
    `redirect` pointing back to the authorize URL; after login, resume authorization.
  - Validate `client_id` exists, is active, and `redirect_uri` is an exact match in the
    client's registered redirects (no wildcard, no prefix match). Reject with a
    redirect containing `error=invalid_request` when the redirect is valid, otherwise
    render a 400 error page (never redirect to an unvalidated URI).
  - Render a consent page listing the client name, site, and the account, with a form
    that POSTs back to `/oauth/authorize` with `decision=approve|deny`, `client_id`,
    `redirect_uri`, `state`, `code_challenge`, and a CSRF token bound to the session and
    pending request. Never auto-approve. The POST validates the CSRF token and uses
    the **stored** redirect URI, not an arbitrary form value.
  - On approval, create a one-time authorization code (60 seconds, hashed at rest)
    bound to client, user, redirect URI, and PKCE challenge; redirect (303) with `code`
    and `state`. Denial redirects (303) with `error=access_denied`.
  - The documented 307 is also acceptable for the initial redirect, but 303 is preferred
    for browser navigation.
- `POST /oauth/access_token` accepts JSON or form-encoded:
  - `grant_type=authorization_code`: `code`, `client_id`, `client_secret`,
    `redirect_uri`, optional `code_verifier`. Returns access + refresh token. Code is
    single-use and deleted on exchange.
  - `grant_type=refresh_token`: `refresh_token`, `client_id`, `client_secret`.
    Rotates the refresh token; the old one is invalid immediately.
  - Client authentication may use HTTP Basic (`client_id`/`client_secret`) in addition
    to body parameters.
  - Errors use OAuth form: `{"error":"invalid_grant"}` with HTTP 400.
- Access tokens are opaque strings, not JWTs. There is no `scope` enforcement in v1;
  a token grants the user's full account. Accept and ignore `scope` for client
  compatibility.
- `GET /oauth/connections` lists clients the user has authorized. `DELETE`/`PUT revoke`
  revokes tokens. `oauth/client/*` manages the user's own developer applications
  (`GET /oauth/clients`, `POST /oauth/client`, etc.).
- Test tokens: `GET/POST /oauth/client/{id}/test_token` returns `{token}`. POST creates
  or rotates; GET returns the existing token (creating one if absent is acceptable).

### 5.7 Login flows used by clients

| Flow | Endpoint | Notes |
| --- | --- | --- |
| Web form login | `POST /auth/email/login` (form or JSON) | On success set cookie and `303` redirect to safe `redirect` or app; on TFA return challenge |
| Web JSON login | `POST /auth/email/login` `{email,password}` | Returns `{result:true}`/`{tfa}`; cookie set |
| Signup | `POST /auth/email/signup` | `{name,email,password,recaptcha}`; create user, send verification, then client logs in |
| Logout | `GET /auth/logout?no_redirect&all` | Clear cookie, revoke session(s); if no `no_redirect`, redirect to app login |
| Password reset request | `POST /auth/email/lost` | Always return success, send email if account exists |
| Password reset | `POST /auth/email/recover` | `{token,password}` → `{email}` |
| Email verification | `POST /auth/email/confirm` | `{token}` |
| JWT exchange | `POST /auth/jwt {token}` | Validates a short-lived login token, sets cookie |
| JWT handoff | `GET /auth/jwt?done_uri=…` | Requires cookie session; mints short-lived JWT and redirects to `done_uri` with `?token=…` |
| Social login (web) | `GET /auth/google?redirect=…`, `GET /auth/apple?redirect=…` | OAuth redirect flow, then set cookie and redirect to app |
| Social login (native) | `GET /auth/google/native?access_token=…`, `GET /auth/apple/native?code=…&identity_token=…&display_name=…` | Verify provider token, set cookie, return `{auth:true}` or `{tfa}` |
| TFA challenge | `POST /auth/tfa/{challenge}` | `{code}` JSON or form; sets cookie; form gets 303 |
| TFA disable during login | `DELETE /auth/tfa/{challenge}` | `{code}`; disables TFA, no session |

`done_uri` MUST be restricted to configured schemes: `https`, `http` (dev only),
`rnio`, `raindrop`, `rniomacsafari`, and `raindrop` plus the app's own origin. The
desktop uses `rnio://account/jwt` (`app:src/routes/account/electron/index.js#L30`);
Safari uses `rniomacsafari://subscribe` and `raindrop://settings/pro`
(`app:src/config/links.js#L6-L9`). Never mint a login token for an unvalidated URI.

The short-lived JWT handoff format: signed JWT (HS256 or EdDSA) with `sub` (user ID),
`iat`, `exp` (60 seconds), `jti`, `aud:"boond-login"`. The POST exchange verifies
signature, expiry, audience, and single use, then issues a session. Store used `jti`
values until expiry.

### 5.8 CSRF and browser security

Cookie-authenticated unsafe methods (`POST`, `PUT`, `PATCH`, `DELETE`) MUST verify:

- `Origin` or `Referer` is in the configured allowlist (app origin, API origin,
  extension origins); and
- for form posts, the `Content-Type` is form-encoded and the request is a top-level
  navigation (login/logout), or a custom header is present.

If both `Origin` and `Referer` are absent, reject state-changing cookie requests with
`403 csrf`. Bearer-token requests do not require CSRF checks. This is compatible with
the clients (they send `credentials: include` and browser `Origin`) and prevents
cross-site form attacks. Do not implement CSRF tokens that the official clients do not
send.

### 5.9 Authorization model

Collection access levels:

| Level | Meaning | Can read | Can write | Manage sharing | Delete collection |
| --- | --- | --- | --- | --- | --- |
| 1 | public read-only | yes | no | no | no |
| 2 | collaborator viewer | yes | no | no | no |
| 3 | collaborator member | yes | yes | no | no |
| 4 | owner | yes | yes | yes | yes |

- A share on a parent collection applies to all descendants. A descendant may not
  weaken or widen the inherited role except by an explicit share; effective role is
  the maximum of inherited and explicit roles.
- `access.draggable` is true only for level 4.
- `access.root` is true when the collection has no `parent.$id`.
- `access.for` is the authenticated user ID.
- `access.author` is true only for the owner; also emit top-level `author`.
- Public collections are readable anonymously. Public pages are readable only when the
  collection is public AND the owner's email is verified.
- Shared collections are visible in the collaborator's `collections/all`, `groups`, and
  counts; they are not copied.
- Only the owner can invite, change roles, remove members, publish/unpublish, or delete.
  The developer docs' older wording says a `member` "may invite more users"
  (`developer-site/v1/collections/sharing.md#L20`), but the product docs and current UI
  say only the owner can invite. Boond follows the product: members cannot re-share.
- A member may leave (`DELETE /collection/{id}/sharing`).
- Deleting a collection moves its raindrops (and descendants' raindrops) to Trash, per
  the developer docs (`developer-site/v1/collections/methods.md#L252-L258`).
- A raindrop belongs to the owner of its collection for visibility, but retains
  `creatorRef` pointing at the original creator (`developer-site/v1/raindrops/README.md#L37-L39`).

Permission checks MUST be centralized in one policy function used by REST, public
pages, exports, search, and jobs. Do not duplicate them per handler.

---

## 6. Domain model summary

Full table definitions are in [`docs/data-model.md`](docs/data-model.md). The wire
model is authoritative; the database is an implementation detail.

### 6.1 User

```json
{
  "_id": 32,
  "name": "rustem",
  "fullName": "Rustem Mussabekov",
  "email": "user@example.com",
  "email_MD5": "13a0a20681d8781912e5314150694bf7",
  "emailConfirmed": true,
  "avatar": "https://…",
  "password": true,
  "pro": true,
  "proExpire": null,
  "registered": "2014-09-30T07:51:15.406Z",
  "lastUpdate": "2026-01-01T00:00:00.000Z",
  "files": {"used": 6766094, "size": 100000000000, "lastCheckPoint": "…"},
  "groups": [{"_id":"g1","title":"My Collections","hidden":false,"sort":0,"collections":[8364483]}],
  "config": {…},
  "tfa": {"enabled": true},
  "google": {"enabled": true},
  "apple": {"enabled": false},
  "dropbox": {"enabled": false},
  "gdrive": {"enabled": false},
  "onedrive": {"enabled": false}
}
```

- `name` is the unique username (the app reads `user.name` for public links); `fullName`
  is the display name. Emit both.
- `email_MD5` is lowercase hex MD5 of the normalized email, for Gravatar.
- `password` is a boolean indicating whether a password is set, never a hash.
- `pro` is always `true` for active Boond users. `proExpire` is `null`.
- `files.size` is the configured per-user quota; `files.used` is current storage.
- `config` is a free-form JSON object with the keys in §6.6. Unknown keys MUST be
  preserved on update.
- `lastUpdate` MUST advance on every successful `PUT /user` (profile, config, groups,
  avatar). The web client discards the returned user when `lastUpdate` is unchanged, so
  failing to bump it breaks group/config saves (`app:src/data/reducers/user.js#L119-L129`).
- `groups` order is authoritative for root collections. `_id` is `g1`, `g2`, … and is
  generated by the client/server; accept arbitrary strings matching `^g\d+$`.

### 6.2 Collection

```json
{
  "_id": 8492393,
  "title": "Development",
  "description": "",
  "slug": "development",
  "count": 16,
  "public": false,
  "expanded": false,
  "view": "list",
  "sort": 8492393,
  "color": "#0c797d",
  "cover": ["https://…"],
  "created": "2019-10-09T11:49:53.518Z",
  "lastUpdate": "2019-11-27T17:51:19.085Z",
  "parent": {"$id": 1111},
  "parentId": 1111,
  "user": {"$id": 32},
  "access": {"for": 32, "level": 4, "root": true, "draggable": true},
  "author": true,
  "collaborators": {"$id": "5dc1759a0e123be5f2654b6f"}
}
```

- `cover` is always an array (legacy); zero or one element is used by the UI.
- `parent` is omitted for roots; `parentId` is emitted as a convenience and MUST match
  `parent.$id` (or `null`).
- `collaborators` is present only for shared collections; its content is private. The
  app only checks for its presence.
- `view` ∈ `list`, `simple`, `grid`, `masonry`.
- `sort` is a number; lower appears earlier among siblings. The client sorts ascending
  (`app:src/data/selectors/collections/items.js#L56`). Root ordering still comes from
  the user's `groups[].collections`.
- `count` is the number of active raindrops directly in the collection (not descendants,
  not trash). It is eventually consistent but MUST be correct after the mutation's
  response when the client immediately reloads.
- `access.level` follows §5.9.

### 6.3 Raindrop

```json
{
  "_id": 373777232,
  "collection": {"$id": -1},
  "collectionId": -1,
  "title": "Example",
  "excerpt": "Description",
  "note": "My note",
  "link": "https://example.com/",
  "domain": "example.com",
  "type": "link",
  "cover": "https://…",
  "media": [{"link": "https://…", "type": "image"}],
  "tags": ["tag1", "tag2"],
  "important": false,
  "broken": false,
  "duplicate": null,
  "cache": {"status": "ready", "size": 12345, "created": "…"},
  "file": {"name": "doc.pdf", "size": 123, "type": "application/pdf"},
  "highlights": [{"_id":"62388e9e48b63606f41e44a6","text":"…","note":"","color":"yellow","created":"…","lastUpdate":"…","position":{"…":0}}],
  "reminder": {"date": "2026-01-01T09:00:00.000Z"},
  "order": 0,
  "created": "…",
  "lastUpdate": "…",
  "creatorRef": {"_id": 32, "fullName": "Rustem"},
  "user": {"$id": 32}
}
```

- `type` ∈ `link`, `article`, `image`, `video`, `document`, `audio`, `book`.
- `domain` is the hostname without `www.`; uploaded files use `raindrop.io` per docs,
  but Boond SHOULD use the configured media hostname while keeping `file` populated.
- `tags` is an array of strings in the response; the web client joins them for display
  and expects `meta.tags` to be an array (`app:src/data/helpers/bookmarks/index.js#L123-L129`).
- `collection` and `collectionId` are both emitted. The client uses either
  (`normalizeBookmark` prefers `collectionId`, falls back to `collection.$id`).
- `duplicate` is `null` or the ID of the canonical raindrop. The filter aggregate uses
  `duplicate` (client) and `duplicates` (docs); emit both.
- `cache` is omitted until a copy exists; `status` ∈ `ready`, `retry`, `failed`,
  `invalid-origin`, `invalid-timeout`, `invalid-size`.
- `file` is present only for uploaded files. `fileType` is a legacy client-derived
  field and need not be emitted.
- `highlights` are included in single-raindrop responses and list responses when the
  client requests them; list responses SHOULD include them for small counts and MAY
  omit `position` if large.
- `reminder` is `{date}` or omitted.
- `order` is the manual sort position within a collection; lower is earlier.
- `creatorRef` is present when the creator differs from the owner; otherwise it MAY be
  omitted. The UI displays it in shared collections.

### 6.4 Highlight

`_id` string, `text` (required, 1–10000), `note` (0–10000), `color` ∈ `blue`, `brown`,
`cyan`, `gray`, `green`, `indigo`, `orange`, `pink`, `purple`, `red`, `teal`, `yellow`;
default `yellow`; `created`, `lastUpdate`, optional `position` (opaque JSON: text
offset, xpath, quote prefix/suffix), `title`, `link`, `tags` (for exported/global
highlight responses), `raindropRef`.

### 6.5 Tag

Tags are strings scoped to a user. Canonical storage preserves the first-seen case but
uniqueness and search are case-insensitive. `GET /tags/{collectionId}` returns
`{"_id":"api","count":100}`. Counts include active raindrops only, excluding trash, and
honor the collection scope and search filter.

### 6.6 User config

The web client initializes these keys (`app:src/data/reducers/config.js#L49-L86`).
Boond MUST accept partial updates and preserve unknown keys.

| Key | Type | Default | Notes |
| --- | --- | --- | --- |
| `lang` | string | `en` | 2-char or `ru_RU` style |
| `last_collection` | int | `0` | last viewed collection |
| `raindrops_sort` | string | `-created` | UI default; client defaults to `sort` when absent |
| `raindrops_hide` | array | `[]` | view field toggles |
| `raindrops_grid_cover_size` | int | `2` | |
| `raindrops_list_cover_size` | int | `1` | |
| `raindrops_list_cover_right` | bool | `false` | |
| `raindrops_click` | string | `new_tab` | |
| `raindrops_buttons` | array | `[]` | |
| `raindrops_search_by_score` | bool | `true` | |
| `raindrops_search_incollection` | bool | `false` | |
| `filters_hide` | bool | `false` | |
| `tags_sort` | string | `_id` | `_id` or `-count` |
| `tags_hide` | bool | `false` | |
| `default_collection_view` | string | `list` | |
| `nested_view_legacy` | bool | `false` | |
| `font_size` | int | `0` | 0–9 |
| `font_color` | string | `""` | `sunset`, `night`, or empty |
| `font_family` | string | `""` | |
| `broken_level` | string | `default` | `off`, `basic`, `default`, `strict` |
| `add_default_collection` | int | `0` | |
| `add_auto_save` | bool | `false` | |
| `mobile_add_auto_save` | bool | `false` | |
| `browser_extension_mode` | string | `clipper` | |
| `acknowledge` | array | `[]` | |
| `ai_suggestions` | bool | `true` | Gates the rules-based suggestion UI; no AI calls |
| `ai_assistant` | bool | `false` | Hides chat/Stella; no AI calls |

### 6.7 System collections

| ID | Name | Semantics |
| --- | --- | --- |
| `0` | All | All active raindrops except Trash, across accessible collections |
| `-1` | Unsorted | Active raindrops not assigned to a user collection |
| `-99` | Trash | Deleted raindrops, restorable; permanently deleted when deleted again |
| `-100` | One click new item | Client-only placeholder, never returned as a collection |
| `-101` | Blank collection | Client-only draft ID, never persisted |

System collections do not appear in `GET /collections` or `GET /collections/all`.
Their counts come from `GET /user/stats` and their contents from
`GET /raindrops/{0|-1|-99}`. The stats shape is fixed:

```json
{"result":true,"items":[{"_id":0,"count":1570},{"_id":-1,"count":34},{"_id":-99,"count":543}],
 "meta":{"pro":true,"_id":32,"changedBookmarksDate":"2026-01-01T00:00:00.000Z","duplicates":{"count":3},"broken":{"count":31}}}
```

`items` MUST always be an array containing all three system collections, even when a
count is zero. The web app maps it directly (`app:src/data/sagas/collections/single.js#L83-L93`).

### 6.8 `access` and sharing objects

Collaborator item:

```json
{"_id": 373381, "email": "some@mail.com", "email_MD5": "…", "fullName": "Jakie Future", "registered": "2019-08-18T17:01:43.664Z", "role": "viewer"}
```

Role ∈ `member` (read/write) and `viewer` (read-only). The app also uses `"read-only"`
in product copy; the wire value is `viewer`.

Invite link response for `POST /collection/{id}/sharing`:

```json
{"result": true, "link": "https://app.example.com/join/<token>", "role": "member"}
```

The app opens `link` for the user to copy (`app:src/data/sagas/collections/sharing.js#L50-L66`).
It is reusable until revoked. The older documented API accepted `emails` and sent
invitations; Boond supports both: if `emails` is non-empty, create per-email invitations
and send mail; always return a reusable `link` when no emails are supplied.

---

## 7. Endpoint catalog

Paths are shown without the `/v1` or `/rest/v1` prefix; both prefixes are required.
`A` = anonymous allowed, `U` = authenticated user required. See
[`docs/api-reference.md`](docs/api-reference.md) for field-level detail and examples.

### 7.1 Authentication

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| POST | `/auth/email/signup` | A | Create account `{name,email,password,recaptcha?}` |
| POST | `/auth/email/login` | A | Password login (JSON or form), optional TFA challenge |
| POST | `/auth/email/lost` | A | Send password-reset email |
| POST | `/auth/email/recover` | A | Reset password with token |
| POST | `/auth/email/confirm` | A | Verify email with token |
| GET | `/auth/google` | A | Google OAuth redirect |
| GET | `/auth/apple` | A | Apple OAuth redirect |
| GET | `/auth/google/callback`, `/auth/apple/callback` | A | Provider OAuth callbacks |
| GET | `/auth/{provider}/native` | A | Native Google/Apple token exchange |
| POST | `/auth/jwt` | A | Exchange short-lived JWT for session |
| GET | `/auth/jwt` | U | Mint JWT and redirect to `done_uri` |
| POST | `/auth/tfa/{challenge}` | A | Complete TFA login |
| DELETE | `/auth/tfa/{challenge}` | A | Cancel/revoke TFA challenge |
| GET | `/auth/logout` | U | Logout current/all sessions |

### 7.2 User

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/user` | U | Current user |
| PUT | `/user` | U | Update profile/config/groups/password/email |
| PUT | `/user/avatar` | U | Multipart avatar (POST alias) |
| GET | `/user/stats` | U | System collection counts and metadata |
| GET | `/user/subscription` | U | Legacy subscription object (free-Pro) |
| POST | `/user/subscription/google_restore` | U | IAP restore stub (`{valid:false}`) |
| POST | `/user/subscription/apple_restore` | U | IAP restore stub (`{valid:false}`) |
| GET | `/user/tfa` | U | Start TFA setup (`secret`, `qrCode`) |
| POST | `/user/tfa` | U | Enable TFA with `{code}` |
| DELETE | `/user/tfa` | U | Disable TFA with `{code}` |
| POST | `/user/send_email_confirm` | U | Resend verification email |
| GET | `/user/remove` | U | Account-deletion confirmation page |
| POST | `/user/remove` | U | Confirm account deletion |
| GET | `/user/connect/{provider}` | U | Begin cloud/social connection |
| GET | `/user/connect/{provider}/revoke` | U | Disconnect provider |
| POST | `/user/connect/fcm_device` | U | Register FCM token `{token}` |
| GET | `/user/{name}` | A | Public profile by username |

### 7.3 OAuth application management

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/oauth/connections` | U | Apps authorized by this user |
| GET | `/oauth/clients` | U | Apps owned by this user |
| POST | `/oauth/client` | U | Create app |
| PUT | `/oauth/client/{id}` | U | Update app |
| DELETE | `/oauth/client/{id}` | U | Delete app |
| PUT | `/oauth/client/{id}/revoke` | U | Owner: revoke all tokens; connected user: revoke own connection |
| PUT | `/oauth/client/{id}/icon` | U | Multipart icon |
| PUT | `/oauth/client/{id}/reset_secret` | U | Rotate secret |
| GET | `/oauth/client/{id}/test_token` | U | Read existing test token |
| POST | `/oauth/client/{id}/test_token` | U | Create/rotate test token |
| GET | `/oauth/authorize` | U | OAuth consent page |
| POST | `/oauth/authorize` | U | Consent decision (approve/deny) |
| POST | `/oauth/access_token` | A | Code/refresh exchange |

### 7.4 Collections

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/collections` | U | Root accessible collections |
| GET | `/collections/all` | U | All accessible collections (roots + children + shared) |
| GET | `/collections/childrens` | U | All collections with a parent |
| GET | `/collection/{id}` | U | One collection |
| POST | `/collection` | U | Create |
| PUT | `/collection/{id}` | U | Update/move/reorder |
| DELETE | `/collection/{id}` | U | Delete subtree (or empty Trash for `-99`) |
| PUT | `/collection/{id}/cover` | U | Multipart cover |
| PUT | `/collections` | U | Bulk `{expanded}` / `{sort}` / `{view}` |
| DELETE | `/collections` | U | Bulk delete `{ids}` (max 20 per request in client) |
| PUT | `/collections/merge` | U | Merge `{to,ids}` |
| PUT | `/collections/clean` | U | Delete empty collections |
| GET | `/collections/covers` | A | Featured covers |
| GET | `/collections/covers/{text}` | A | Search covers/icons |
| GET | `/collection/{id}/lastAction` | U | Change token for cache invalidation |

### 7.5 Sharing

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/collection/{id}/sharing` | U | Collaborators |
| POST | `/collection/{id}/sharing` | U | Create invite link / invite emails |
| DELETE | `/collection/{id}/sharing` | U | Owner unshares; member leaves |
| PUT | `/collection/{id}/sharing/{userId}` | U | Change role |
| DELETE | `/collection/{id}/sharing/{userId}` | U | Remove collaborator |
| GET | `/collaborators/join?token=…` | U | Accept invite (client path) |
| POST | `/collection/{id}/join` | U | Accept invite (documented path) |

### 7.6 Raindrops

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/raindrops/{collectionId}` | U/A | List/search, `count` |
| GET | `/raindrop/{id}` | U/A | One raindrop; `?html` adds reader HTML |
| POST | `/raindrop` | U | Create |
| POST | `/raindrops` | U | Create many (`items`, up to 1000) |
| PUT | `/raindrop/{id}` | U | Update |
| DELETE | `/raindrop/{id}` | U | Trash or permanently delete |
| PUT | `/raindrops/{collectionId}` | U | Batch update (`ids` or `dangerAll`) |
| DELETE | `/raindrops/{collectionId}` | U | Batch trash/permanent delete |
| PUT | `/raindrop/file` | U | Multipart file upload |
| PUT | `/raindrop/{id}/cover` | U | Multipart cover |
| GET | `/raindrop/{id}/file?download` | U/A | Download uploaded file |
| GET | `/raindrop/{id}/cache` | U | Archive redirect/stream; `?json=1`, `?download` |
| GET | `/raindrop/{id}/highlights.txt` | U/A | Highlight export |
| GET | `/raindrop/{id}/highlights.csv` | U/A | Highlight export |
| GET | `/raindrop/preview/{id}` | U/A | Reader HTML iframe |
| GET | `/raindrop/{id}/suggest` | U | Suggested collections/tags for existing item |
| POST | `/raindrop/suggest` | U | Suggest for a new link |
| GET | `/raindrops/recent/search` | U | Recent searches |
| DELETE | `/raindrops/recent/search` | U | Clear recent searches |
| GET | `/raindrops/links` | U | Plain-text link→id cache for extension |
| GET | `/highlights` | U | All accessible highlights, paginated |
| GET | `/highlights/{collectionId}` | U/A | Highlights in a collection |
| GET | `/raindrops/{collectionId}/export.{format}` | U | Export (`html`, `csv`, `txt`, `zip`) |
| GET | `/raindrops/{collectionId}/filters` | U | Deprecated alias for `/filters/{id}` |

### 7.7 Tags, filters, import, backups

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/tags`, `/tags/{collectionId}` | U | Tags with counts (optional collection scope) |
| PUT | `/tags`, `/tags/{collectionId}` | U | Rename/merge tags |
| DELETE | `/tags`, `/tags/{collectionId}` | U | Remove tags |
| DELETE | `/tag?tag=…` | U | Legacy single-tag delete |
| GET | `/tags/recent` | U | Recently used tags |
| GET | `/filters/{collectionId}` | U | Filter aggregate for sidebar |
| GET | `/import/url/parse` | U | Parse metadata for a URL |
| GET/POST | `/import/url/exists` | U | Check existing URLs |
| GET | `/import/url/iframeable` | U | Check whether a URL can be iframed |
| PUT | `/import/file` | U | Parse/import an uploaded file (POST alias) |
| GET | `/backups` | U | List backups |
| GET | `/backup` | U | Generate a backup |
| GET | `/backup/{id}.{format}` | U | Download backup (`html`, `csv`) |

### 7.8 Service and compatibility

| Verb | Path | Auth | Purpose |
| --- | --- | --- | --- |
| GET | `/healthz` | A | Liveness |
| GET | `/readyz` | A | Readiness (DB/storage/queue) |
| GET | `/favicon/{domain}` | A | Favicon proxy/cache (replaces `rdl.ink/favicon`) |
| GET | `/render/{encodedURL}` or `/render?url=` | A | Thumbnail/screenshot (optional; replaces `rdl.ink/render`) |
| GET | `/version` | A | Build/version metadata |
| GET | `/sitemap.xml` | A | Public profiles/collections sitemap |
| GET | `/robots.txt` | A | Crawl policy |

---

## 8. Operation semantics

This section specifies behaviour that is easy to get subtly wrong. Field-level
requests are in [`docs/api-reference.md`](docs/api-reference.md).

### 8.1 Creating a raindrop

`POST /raindrop` body:

- `link` required, absolute `http`/`https` URL (or a `file:`? no).
- `collectionId` or `collection:{$id}`; default `-1`.
- `title` (≤1000), `excerpt` (≤10000), `note` (≤10000), `type`, `tags`, `media`,
  `cover`, `important`, `created`, `lastUpdate`, `order`, `highlights`, `reminder`,
  `pleaseParse`, `file` (internal only).
- If `collectionId` is absent, use `-1`. If it is invalid or inaccessible, return 404
  and do not silently fall back; the web client itself retries with `-1`
  (`app:src/data/sagas/bookmarks/single.js#L89-L98`), so a silent server fallback would
  mask bugs.
- Normalize `link`: trim, add `https://` if scheme missing, lowercase scheme/host,
  remove default ports, strip URL fragment for duplicate key, preserve query except
  tracking parameters for the duplicate key. The stored original URL SHOULD preserve
  the user's input (minus whitespace); the canonical duplicate key is separate.
- Set `domain` from the hostname, stripping `www.`.
- If `title` is empty and no parse is requested, the item may be created with an empty
  title; the client immediately requests `import/url/parse` in that case.
- If `pleaseParse` is present (object, any contents), enqueue a parse job. Return the
  item immediately with `reparse:true`-equivalent state; do not block on the network.
- `created` defaults to now; `lastUpdate` defaults to now. Accept client-provided
  `created` for imports, but never allow it to be in the future by more than 5 minutes.
- `order`: if omitted, append to the end of the target collection (max+1). If provided,
  insert at that position and shift siblings.
- `highlights` on create: validate and create them; IDs generated server-side.
- Duplicate prevention is client-driven for save flows (`preventDuplicate`). The server
  MAY still create duplicates; duplicate detection is a separate query feature.
- On create, update collection counts, user stats, `lastAction`, search index, and the
  extension links cache version. All in the same transaction or via an outbox.

`POST /raindrops` accepts `{items:[…]}`. The developer docs say maximum 100
(`developer-site/v1/raindrops/multiple.md#L58`), but the official web/Android clients
send chunks of 999 (`app:src/data/sagas/bookmarks/single.js#L123-L132`). Boond MUST
accept up to 1000 items per request. Process in a single transaction per chunk of at
most 250 rows internally; return `{result:true,items:[…]}` in input order. If any item
is invalid, reject the whole request with 400 and create nothing (atomic batch). This
differs from the legacy server, which may partially create; atomicity is safer and the
client retries the whole chunk on failure.

### 8.2 Updating a raindrop

`PUT /raindrop/{id}` accepts any subset of the create fields plus:

- `collectionId` or `collection:{$id}` to move.
- `order` to reorder within the target collection.
- `removed:false` with `collectionId:-1` to restore from Trash.
- `pleaseParse` to re-enqueue metadata parsing (title/excerpt/media/cover/type).
- `cover:"<screenshot>"` to request a screenshot cover (queue job).
- `media:[{link:"<screenshot>"}]` to request a screenshot and add it to media.
- `highlights:[…]` to merge highlight operations (see §8.7).
- `important`, `tags`, `note`, `excerpt`, `title`, `link`, `type`, `reminder`.
- `lastUpdate` is server-controlled; ignore client values except imports (admin only).

Semantics:

- Only provided fields change. `null` clears a nullable field; `""` for text sets empty.
- `media` and `cover` are **replace** operations on a single-item update: the client
  sends the full desired media array and sends `media:[]`/`cover:""` to clear. Batch
  update is different: `media` and `tags` append, and `[]` clears (§8.3). This asymmetry
  is required by the screenshot flow, which sends `[...existing, {link:"<screenshot>"}]`
  (`app:src/data/sagas/bookmarks/single.js#L284-L295`).
- Moving between collections updates both counts, `order` positions, `lastAction` on
  both, and preserves the raindrop ID.
- Updating `link` recomputes `domain`, duplicate key, broken status (reset to false and
  schedule a check), and enqueues a parse if `pleaseParse` is set.
- Updating tags replaces the whole tag set (the UI computes the desired set). Batch
  update with `tags` appends, per docs (`developer-site/v1/raindrops/multiple.md#L93-L97`).
  This asymmetry is intentional: single update replaces, batch update appends.
- Empty `tags:[]` clears tags on single update; batch `tags:[]` clears tags on all
  matched items (docs).
- Response is the full updated item, not a patch. If the item was moved, `collection`
  and `collectionId` reflect the new collection.
- Return 404 if the item is not accessible or is permanently gone. Updating a trashed
  item is allowed only for restore or metadata edits? The UI only restores; allow any
  owner edit, but keep it in Trash until `collectionId` changes away from `-99`.

### 8.3 Deleting, trash, and restore

- `DELETE /raindrop/{id}`:
  - If the item is not in Trash: move to Trash. Set `collection.$id = -99`, `removed =
    true`, remember `trashedFrom = originalCollectionId`, clear manual order, update
    counts, `lastAction`, search (exclude from normal search but keep in trash index).
  - If the item is already in Trash: permanently delete the row, highlights, file
    objects (after reference check), archive objects, and search documents. Return
    `{result:true}`.
  - The response is `{result:true}`; the client removes it locally.
- `DELETE /raindrops/{collectionId}` with `{ids:[…]}` or `?dangerAll=true`:
  - For `collectionId != -99`: trash all matching items (same as single delete).
  - For `collectionId == -99`: permanently delete all matching items.
  - Selector: a non-empty `ids` array wins; otherwise `dangerAll=true` selects every
    item in the path's collection scope (including `0` = all accessible active items,
    `-1` = Unsorted, `-99` = Trash), even when `search` is empty. `perpage` is ignored.
    This is the client's "select all" contract. Without `ids` or `dangerAll=true`,
    return 400 `ids` ("nothing selected"). Apply the same ownership checks as the list
    query; `dangerAll` is an explicit destructive intent, not an admin bypass.
  - Return `{result:true,"modified":N}`.
- `DELETE /collection/-99`: empty Trash permanently. Return `{result:true}`.
- Deleting a collection moves its direct raindrops and all descendants' raindrops to
  Trash, then deletes the collection rows. The raindrops retain `trashedFrom` so a
  future restore can choose Unsorted if the original is gone.
- Restore: `PUT /raindrop/{id}` with `{collectionId:-1, removed:false}` (the client's
  recover action, `app:src/data/sagas/bookmarks/single.js#L221-L246`). If the original
  collection still exists and the client sends it, restore there; otherwise `-1`.
- Permanently deleting a raindrop MUST also delete its highlights and archive, and
  decrement file usage only when the file is not referenced by another raindrop.
- Trash is excluded from `GET /raindrops/0`, search, filters, public pages, exports of
  active collections, and counts of active collections. It appears only in
  `GET /raindrops/-99` and `GET /user/stats`.

### 8.4 Listing and searching raindrops

`GET /raindrops/{collectionId}`:

- `collectionId=0`: all accessible active raindrops except Trash.
- `-1`: Unsorted only.
- `-99`: Trash only.
- Positive: that collection, or its descendants when `nested=true`.
- `nested` default `false` (the app does not send it; `true` is explicit).
- `search` parsed per §11.
- `sort` per §8.5.
- `page`, `perpage` per §4.6.
- Response `{result:true, items:[…], count:N}`.
- Each item includes a `highlight` object when the search matched fields that are not
  normally displayed. The extension omnibox expects `highlight.title` (possibly with
  `<em>` markers escaped as `<match>` by the UI) and `highlight.excerpt`, `note`,
  `body`, `link`. Boond SHOULD emit `<em>…</em>` around matched terms in these fields;
  if it emits plain text, search still works but the omnibox loses emphasis.
- Access: owner, collaborator with readable role, or public collection (anonymous).
  Public collection list responses MUST NOT include private fields (email, collaborator
  object internals, `creatorRef` email).
- If the collection does not exist or is inaccessible: 404.
- The list MUST be sorted deterministically; add `_id` as a tiebreaker.

### 8.5 Sorting

Accepted `sort` values:

| Value | Meaning |
| --- | --- |
| `-created` | newest first (default for the public API) |
| `created` | oldest first |
| `-lastUpdate` | most recently updated first |
| `lastUpdate` | least recently updated first |
| `title` | title A→Z, case-insensitive |
| `-title` | title Z→A |
| `domain` | hostname A→Z |
| `-domain` | hostname Z→A |
| `sort` | manual `order` ascending (the web app's default) |
| `-sort` | manual `order` descending |
| `score` | relevance, only with `search`; otherwise behaves like `-created` |

The app's sort map includes `sort`, `-created`, `created`, `title`, `-title`, `domain`,
`-domain`, `score` (`app:src/data/helpers/bookmarks/blankSpace.js#L17-L26`). Invalid
values MUST fall back to `-created` (the app does this client-side too). `sort` is
manual order ascending; `-sort` is manual order descending. Both are valid; the
developer docs only list `-sort`, so accept it for compatibility.

For `sort=score`, rank by weighted full-text relevance; if no search is present, fall
back to `-created`. Ties break by `-created`, then `_id`.

### 8.6 Collections: create, update, move, reorder, delete

`POST /collection` accepts:

- `title` required, 1–1000 chars.
- `view` ∈ `list`, `simple`, `grid`, `masonry`; default `list`.
- `public` boolean; default false.
- `parentId` or `parent:{$id}`; `parentId:"root"` and `null` mean root.
- `sort` or `order` numeric; default append.
- `cover` array of URLs (zero/one) or a string; normalize to array.
- `color` hex; `description`; `expanded`; `slug` (server-generated if absent).

`PUT /collection/{id}` accepts the same fields plus `expanded`. Moving a collection
under one of its own descendants MUST fail 422 `collection_cycle`. Moving a collection
to another owner is not allowed. Reordering siblings renumbers them contiguously (or
uses fractional positions) and updates `lastAction`. The app sends `order` as the
target index and `parentId` (`app:src/data/sagas/collections/single.js#L515-L522`);
accept `order` as alias for `sort`.

`PUT /collections`:

- `{expanded:true|false}` sets `expanded` for all accessible collections.
- `{sort:"title"|"-title"|"-count"}` reorders all collections. `title` sorts roots and
  groups alphabetically; `-count` sorts by count descending. Child collections get
  contiguous `sort` values. Return `{result:true}`.
- `{view:"list"|...}` sets the default view for all collections (the app calls this
  via `COLLECTIONS_CHANGE_VIEW`; see `app:src/data/sagas/collections/items.js#L100-L104`).
  This one is app-specific; also persist it in `user.config.default_collection_view`.

`DELETE /collection/{id}`:

- `id > 0`: delete the collection and all descendants after moving their raindrops to
  Trash. Only the owner may do this. Return `{result:true}`.
- `id == -99`: empty Trash permanently. Return `{result:true}`.
- `id` other system: 400.

`DELETE /collections` body `{ids:[…]}`: bulk delete, max 20 per request in the client
(`app:src/data/sagas/collections/selectMode.js#L34-L42`); server SHOULD accept up to
100 and process atomically. Return `{result:true,"modified":N}`. Nested collections are
not implicitly included (the docs say include IDs explicitly); Boond SHOULD still
cascade descendants to avoid orphans, matching single-delete semantics.

`PUT /collections/merge` body `{to,ids}`: move all raindrops from each source
collection (and descendants) into `to`, delete empty source collections, preserve
tags/notes/highlights, update counts and `lastAction`. Return `{result:true}`. The
client batches by 20 and expects `result` (`app:src/data/sagas/collections/selectMode.js#L66-L99`).

`PUT /collections/clean`: delete all empty collections (no raindrops, no non-empty
descendants); return `{result:true,"count":N}`. Do not delete collections with children
that contain raindrops.

### 8.7 Highlights

Highlights are subdocuments of a raindrop on the wire, but separate rows in Boond.

- `PUT /raindrop/{id}` with `highlights:[…]` merges each entry by `_id`:
  - No `_id`: create a new highlight. `text` required, non-empty. `color` defaults
    `yellow`. `created` defaults now. `position` preserved.
  - `_id` present and `text` non-empty: update provided fields.
  - `_id` present and `text === ""`: delete that highlight.
  - `_id` present but not found: 404 `highlight_not_found` (do not create).
  - Multiple entries are processed in order; response contains the full resulting
    `highlights` array.
- `GET /raindrop/{id}` includes `highlights` (full array).
- `GET /highlights` returns all accessible highlights, paginated, with `title`, `link`,
  `raindropRef`, `tags`; default perpage 25, max 50. `GET /highlights/{collectionId}`
  scopes to a collection (including nested? default direct; support `nested=true`).
- Highlight export:
  - `GET /raindrop/{id}/highlights.txt`: plain text, one highlight per block, with
    title/link/quote/note/color/tags; UTF-8; `Content-Disposition: attachment`.
  - `GET /raindrop/{id}/highlights.csv`: CSV with header
    `text,note,color,created,title,link,tags`; RFC 4180 quoting.
- Highlights require no Pro plan in Boond. The client gates them on `user.pro`; setting
  `pro=true` unlocks the UI.

### 8.8 Tags

- `GET /tags/{collectionId}`: optional collection scope; default `0` (all active).
  Returns `{result:true,"items":[{"_id":"tag","count":N}]}`. Sort by count descending
  by default; `?tagsSort=_id` sorts case-insensitively by name.
- `PUT /tags/{collectionId}` body supports both documented and client shapes:
  - `{"tags":["old"],"replace":"new"}` (rename one)
  - `{"tags":["a","b"],"replace":"c"}` (merge many)
  - `{"tag":"old","replace":"new"}` (the app's current shape,
    `app:src/data/sagas/tags/single.js#L21`)
  - Empty or missing `replace` deletes the tags (the docs' remove is a separate call;
    be strict and require `replace` for rename).
  - `collectionId=0` means all collections; a positive ID restricts to that collection
    and its nested descendants.
  - Renaming to an existing tag merges counts and does not create duplicates.
  - Tag names: trim, collapse internal whitespace, 1–100 chars, case-insensitive
    uniqueness. Preserve display case.
- `DELETE /tags/{collectionId}` body `{tags:[…]}` removes tags from matching items.
- `DELETE /tag?tag=…` legacy single-name form; accept and behave like the above.
- `GET /tags/recent`: up to 20 recently used tags, most recent first, each with
  `_id`/`count`; used by the tag autocomplete.
- Any tag mutation updates affected raindrops' `lastUpdate`, search documents, tag
  aggregate counts, filters, and `lastAction`. Return `{result:true}`.

### 8.9 Import

**URL parse** — `GET /import/url/parse?url=…`

- Fetch the URL with a 5-second connect / 20-second total timeout, max 5 redirects,
  max 5 MiB HTML, `User-Agent: BoondBot/1.0 (+<public URL>)`.
- Extract `<title>`, meta description, OpenGraph/Twitter title/description/image,
  canonical URL, site name, language, and whether the page looks like an article.
- Detect type from content: `image` for direct images, `video` for YouTube/Vimeo and
  `og:type=video`, `audio` for direct audio, `document` for PDF/EPUB/DOC, `article`
  for readable HTML, else `link`.
- Return:

```json
{"result":true,"item":{"title":"…","excerpt":"…","media":[{"type":"image","link":"…"}],"type":"link","meta":{"possibleArticle":false,"canonical":"…","site":"…","tags":[]}}}
```

- On failure, still return `result:true` with a fallback item:
  `{title:url, excerpt:"", media:[{link:"<screenshot>"}], type:"link", parser:"local",
  meta:{possibleArticle:false,tags:[]}}` and `error:"not_found"` plus
  `errorMessage:"invalid_url"|"url_status_404"|"timeout"`. This exact fallback shape is
  in `developer-site/v1/import.md#L54-L87`.
- Never fetch private/link-local/loopback addresses (SSRF). Resolve DNS and re-check
  every redirect; allow an operator to permit private ranges for intranet use.

**URL existence** — `GET /import/url/exists?url=…` and `POST /import/url/exists {urls:[…]}`

- Normalize each URL with the duplicate key. Return IDs of matching active raindrops,
  **oldest first** (the clients use `ids[0]` as the canonical ID; `app:.../bookmarks/draft.js#L40-L45`).
- `GET` response: `{result:true,"ids":[…]}`.
- `POST` response MUST include both shapes the clients expect:
  `{result:true,"ids":[…],"duplicates":[{"link":"<input URL>","_id":123}]}`.
  `duplicates[].link` MUST be the URL **as supplied in the request**, not the stored
  link, because the import saga filters with `dup.link == link`
  (`app:src/data/sagas/import.js#L143-L155`). Include `_id` for clients that match by ID.
  The draft flow consumes `ids`.
- `result` MAY be false when no matches; clients treat `ids`/`duplicates` as authoritative,
  but to be safe emit `result:true` and empty arrays.

**Iframeable check** — `GET /import/url/iframeable?url=…`

- HEAD/GET the URL, inspect `X-Frame-Options` and CSP `frame-ancestors`, return
  `{result:true|false}`. Used by the reader to decide whether to embed. Cache for 1 hour.

**File import** — `PUT /import/file` multipart field `import` (the clients' upload helper
always uses PUT; `POST` is accepted as a compatibility alias).

- Max file size 300 MB (zipped files expand with a zip-bomb limit of 2 GiB and 100k
  entries).
- Detect by content, not extension: Netscape bookmarks HTML, Pocket HTML, Instapaper
  CSV/HTML, generic HTML, CSV (`folder,url,title,note,tags,created`), TXT (one URL per
  line), JSON (Raindrop, Pinboard, Omnivore, Toby, Anybox, Mymind), ENEX (Evernote).
- Return a parsed tree, not a committed import:

```json
{"result":true,"items":[{"title":"Folder","folders":[…],"bookmarks":[{"link":"…","title":"…","lastUpdate":"…","tags":["…"],"excerpt":""}]}],"count":{"bookmarks":1,"folders":1,"tags":1,"duplicates":0,"highlights":0}}
```

- Parsing is synchronous with a 120-second timeout; for huge files return 202 with a
  job ID and a status endpoint? The official clients expect the parsed tree inline, so
  v1 MUST parse inline up to the limit. If it exceeds the timeout, return 413/422 with
  a clear message; operators can raise the timeout.
- The client then creates collections and raindrops itself via `POST /collection` and
  `POST /raindrops` (`app:src/data/sagas/import.js#L64-L166`); Boond MUST support that
  flow. A server-side bulk import endpoint is out of scope.
- Duplicate handling is client-side via `import/url/exists`; the server MUST NOT
  silently drop duplicates on `POST /raindrops` (except an optional `skipDuplicates`
  flag, default false).

### 8.10 Export and backups

**Export** — `GET /raindrops/{collectionId}/export.{format}`

- `format` ∈ `html`, `csv`, `txt`, `zip`.
- Query: `search`, `sort`, `page`? (exports all matching, ignore page), `ids`
  comma-separated. The web app sends `sort`, `search`, `perpage`, and `ids`
  (`app:src/co/bookmarks/export/popover.js#L19-L27`).
- `html`: Netscape Bookmark file with nested `<DL><DT><H3>` folders and
  `<A HREF>` entries; include `ADD_DATE`, `LAST_MODIFIED`, `TAGS`, `NOTE` where
  possible. UTF-8.
- `csv`: header `id,title,note,excerpt,url,folder,tags,created,cover,highlights`;
  RFC 4180, UTF-8 with BOM for spreadsheet compatibility; tags joined with `,` inside
  a quoted field.
- `txt`: one URL per line, no header.
- `zip`: a ZIP containing `bookmarks.html`, `bookmarks.csv`, `files/…` for uploaded
  files referenced by the selection, and `highlights.csv`. For `collectionId=0` with
  no search/ids this is the "download uploaded files" archive
  (`app:src/co/bookmarks/export/popover.js#L34-L46`).
- `Content-Disposition: attachment; filename="raindrops-<collection>-<date>.<ext>"`.
- Stream generation; do not load everything into memory. Max export size configurable
  (default 2 GiB); larger requests return 413.

**Backups** — `GET /backups`, `GET /backup`, `GET /backup/{id}.{format}`

- `GET /backups`: `{result:true,"items":[{"_id":"659d42a35ffbb2eb5ae1cb86","created":"…","status":"ready","size":123}]}`.
  The app only reads `_id` and `created`. `status`/`size` are additive.
- `GET /backup`: enqueue a full-account backup. For legacy compatibility return
  `200 text/plain` with "We will send you an email with the export file when it is
  ready." (the documented response); if `Accept: application/json`, return
  `{result:true,"jobId":"…"}` instead. Rate limit to one request per 10 minutes per user;
  if a backup is already queued/running, return the same message without enqueuing a
  duplicate. Treat this as a side-effecting GET: ignore obvious prefetch requests
  (`Sec-Purpose: prefetch`), set `Cache-Control: no-store`, and never include the
  artifact URL in the response. Send email when ready. Backups include bookmarks,
  collections, tags, highlights, notes, reminders, and metadata, but not uploaded file
  bytes or collaborator identities (per product docs). Content in shared collections
  belongs to the collection owner, so it is included in the owner's backup; do not
  include collaborator emails, tokens, or private data outside the owner's readable
  scope.
- Automatic daily backup when the account changed, retaining 30; all accounts are
  "Pro" so this is always on. Manual backups also count toward retention.
- `GET /backup/{id}.html` and `.csv`: stream the stored artifact. Support `.zip`
  optionally (bundle both). Check ownership.
- Store backup artifacts in object storage under `backups/{user}/{id}/…`; expire after
  30 days or configured retention. A job deletes expired rows and objects.

### 8.11 Files, covers, avatars, and media

- `PUT /raindrop/file` multipart:
  - `file` required; `collectionId` optional (default `-1`).
  - Max single file size 300 MB by default (product Pro limit), configurable. Free
    quota is irrelevant in Boond; `files.size` is a generous configurable quota
    (default 100 GB) and `files.used` tracks uploads.
  - Allowed MIME types: images `image/jpeg`, `image/png`, `image/gif`, `image/webp`,
    `image/heic`; video `video/mp4`, `video/quicktime`, `video/x-ms-wmv`,
    `video/webm`; audio `audio/mpeg`, `audio/wav`, `audio/aiff`, `audio/flac`;
    books `application/epub+zip`; documents `application/pdf`, `text/markdown`,
    `text/plain`. Validate by sniffing magic bytes, not only the declared type.
  - Create the raindrop with `file:{name,size,type}`, `type` mapped from MIME,
    `link` = absolute media URL, `domain` = media host, `title` = original filename
    (without extension? preserve full name), `collection` = requested.
  - Response `{result:true,"item":{…}}`, same as create.
  - Errors: `{error:-1,errorMessage:"no file"}` for missing file;
    `{error:"file_invalid",errorMessage:"File is invalid"}` for unsupported;
    `{error:"file_size_limit",errorMessage:"File size limit"}` for too large.
- `PUT /raindrop/{id}/cover` multipart field `cover`; PNG/GIF/JPEG/WebP; max 20 MB;
  re-encode to WebP/JPEG variants; update `cover` and prepend the new media entry;
  return the full item.
- `PUT /collection/{id}/cover` multipart field `cover`; same constraints; update
  `cover` array; return the collection.
- `PUT /user/avatar` multipart field `avatar`; square-crop 512×512; return the user.
- `PUT /oauth/client/{id}/icon` multipart field `icon`; 512×512; return the client.
- Serve media at `BOOND_MEDIA_URL/{kind}/{id}/{name}` with `Content-Type`,
  `Content-Length`, `ETag`, `Cache-Control: immutable`, and `Accept-Ranges: bytes`.
  Support `Range` for video/audio/PDF. Never execute or inline untrusted HTML/SVG;
  serve `Content-Disposition: attachment` for non-image documents when `?download`.
- Store metadata in `files`; bytes in object storage. Deduplicate by SHA-256; only
  delete bytes when no raindrop/avatar/client references remain.

### 8.12 Archive (permanent copy), preview, reader, screenshots

- On create/update with `pleaseParse` (or a public page save), enqueue:
  1. metadata parse;
  2. archive capture (if enabled; always free in Boond);
  3. screenshot/thumbnail generation for link items without a cover.
- Archive:
  - Capture a single-file HTML (or WARC) copy, strip scripts/ads/trackers, rewrite
    resource URLs to local stored assets or data URIs, max 70 MB, max 60 seconds.
  - Store `cache.status` transitions: no row/absent wire field until the first capture
    is enqueued; then `retry` → `ready` or `failed` / `invalid-origin` /
    `invalid-timeout` / `invalid-size`. A `ready` row MUST have a stored object.
  - `GET /raindrop/{id}/cache` requires the item to be accessible and the owner's
    archive to exist. Without `?json=1`/`?download`, respond `307` to a signed URL
    (or stream the HTML with `Content-Type: text/html; charset=utf-8`). With
    `?json=1`, return `{result:true,"link":"https://…"}` (the client's `cache_url`
    helper, `app:src/data/modules/format/cache_url.js#L3-L5`). With `?download`,
    force `Content-Disposition: attachment`.
  - Archived copies are private; never expose them on public pages.
- Preview/reader:
  - `GET /raindrop/preview/{id}` returns sanitized reader HTML (no scripts), with a
    responsive reading layout.
  - Query `platform=android`, `type=…`; fragment `theme`, `solid-bg`, `font-family`,
    `font-size`. The Android app builds this URL with platform/type
    (`android:src/screens/browser/internal/webview.js#L19`).
  - Use the parsed article content if available; otherwise redirect to the original
    URL? For iframe safety, return a minimal page with an "open original" link.
  - Set `Content-Security-Policy: default-src 'none'; img-src * data:; style-src
    'unsafe-inline'; script-src 'sha256-<theme-script-hash>'; media-src *;
    frame-ancestors 'self' <app origins>`. The only script is the tiny theme/font
    fragment handler, pinned by hash.
- `?html` (presence) or `?html=1` on `GET /raindrop/{id}` returns
  `{result:true,"item":{…,"html":"<article>…"}}`
  for the reader (the app calls `raindrop/:id?html`,
  `app:src/data/sagas/bookmarks/html.js#L16`).
- Screenshot:
  - `cover:"<screenshot>"` or a media entry `{link:"<screenshot>"}` enqueues a headless
    browser capture. On success, set `cover` to the screenshot URL, add a media entry
    `{link:<url>,screenshot:true,width,height}`, enqueue archive if not present.
  - Screenshot service is optional. If no browser is configured, mark the request
    `failed` (visible in UI) rather than silently doing nothing; expose a config flag
    `BOOND_SCREENSHOTS=off|chromedp|external`.

### 8.13 `lastAction` and cache invalidation

`GET /collection/{collectionId}/lastAction` returns:

```json
{"result": true, "lastAction": "2026-01-01T00:00:00.000Z:42", "version": "a1b2c3"}
```

- `collectionId=0` means the user's global change token. Positive IDs, `-1` (Unsorted),
  and `-99` (Trash) are also valid scopes; the token changes on any change visible in
  that scope. The client calls `0` on startup and may call `-99` when opening Trash.
- `lastAction` is an opaque, monotonically increasing token. It changes on any
  mutation that affects the collection's raindrops, tags, counts, sharing, or
  public state. A UUID/ULID or timestamp+counter is fine; clients only compare
  equality.
- `version` is an opaque hash/version of the collection row, also changing on
  mutation. Clients store both and skip a reload if both match
  (`app:src/data/sagas/bookmarks/space.js#L82-L93`).
- Emit these fields even if unchanged. Never omit them.
- On a shared collection, a change by any collaborator updates the same token.
- For `0`, include changes to any accessible collection and the user's groups/config
  that affect the list.

### 8.14 Filters aggregate

`GET /filters/{collectionId}?tagsSort=-count|_id&search=…`

Returns top-level:

```json
{
  "result": true,
  "tags": [{"_id":"api","count":100}],
  "types": [{"_id":"article","count":313}],
  "created": [{"_id":"2024-01","count":12}],
  "lang": [{"_id":"en","count":300}],
  "important": {"count":59},
  "notag": {"count":1366},
  "broken": {"count":31},
  "duplicate": {"count":7},
  "duplicates": {"count":7},
  "note": {"count":12},
  "highlights": {"count":8},
  "reminder": {"count":3}
}
```

- Scope follows `GET /raindrops/{collectionId}`, including `search`, `nested`, and
  Trash exclusion.
- Counts respect `search`; tags/types counts are over matching active items.
- `created` buckets by month (`YYYY-MM`) for the last 24 months present in the data;
  `lang` from detected page language (optional, empty when unknown).
- Omit a bucket with zero count? The app tolerates absent fields, but always include
  `tags`, `types`, `important`, `notag`, `broken`, `duplicate`/`duplicates` objects
  with count 0 so the UI can hide them consistently.
- `tagsSort=-count` (default) sorts count desc then name; `_id` sorts name asc.
- The deprecated `/raindrops/{collectionId}/filters` MUST alias this handler.

### 8.15 Recent searches

- `GET /raindrops/recent/search`: `{result:true,"items":[…]}`. Items are recent search
  objects; the client normalizes them as `{_id, collectionRef}` (see
  `app:src/data/helpers/bookmarks/normalizeRecentSearch.js`). Store the query string in
  `_id`, optional `collectionRef`.
- Upsert on each successful search list request (debounced, max 20 per user).
- `DELETE /raindrops/recent/search`: clear all; return `{result:true,"modified":N}`.

### 8.16 Extension link cache

`GET /raindrops/links` returns `text/plain` with one line per active raindrop:

```
<id></-rl-/><url-encoded-link>
```

- Ordered newest first. Stream the complete list; do **not** silently truncate. The
  extension has no pagination and treats absent lines as "not saved", so a partial
  response is a correctness bug. If an operator cap (`BOOND_LINKS_MAX_BYTES`, default
  64 MiB) is exceeded, return `413 links_too_large` rather than a partial body.
- Send `ETag` based on the user's `lastAction` and honor `If-None-Match` with `304` so
  the extension can refresh cheaply. `Content-Type: text/plain; charset=utf-8` is
  mandatory; the client only reads text/plain (`app:src/data/modules/api.js#L15-L24`).
- The extension splits on the literal `</-rl-/>`, then `decodeURIComponent`
  (`app:src/target/extension/background/links.js#L75-L89`). Do not add a header or
  trailing spaces.
- Only link/URL fields are needed; include file and article raindrops too.

### 8.17 Suggestions (non-AI)

`POST /raindrop/suggest {link}` and `GET /raindrop/{id}/suggest` return
`{result:true,"item":{"collections":[{"$id":123}],"tags":["…"],"new_tags":["…"]}}`.

This is a rules-based suggestion, not AI: rank collections by the user's historical
co-occurrence of the link's domain/hostname/title tokens, and tags by frequency among
similar links. If uncertain, return empty arrays. `config.ai_suggestions=true` makes the
client show the suggestion UI, but this endpoint uses only local frequency/history; it
never calls an AI/LLM service. `config.ai_assistant=false` keeps the chat UI hidden.

### 8.18 Reminders and push notifications

- `reminder.date` is stored UTC. A scheduler scans due reminders every minute, sends an
  email, and (if configured) an FCM push to the user's registered devices.
- Device registration: `POST /user/connect/fcm_device {"token":"…"}`; store the token
  encrypted/hashed, scoped to the user, upserted per device. Android registers on login
  (`android:src/push-notifications.js#L13-L16`).
- FCM payload data-only:
  `{"type":"raindrop_reminder","link":"<raindrop link>","title":"…","body":"…"}`.
  The Android client reads `type`, `link` and opens the link
  (`android:.../fcm/FCM.kt#L30-L44`). Do not put secrets in the payload.
- If FCM is not configured, email only; if SMTP is also absent, log the reminder and
  mark it delivered (no infinite retry). Reminders are free for all users.
- Deleting a device token (logout on mobile) should remove the token if the client sends
  a revoke; otherwise prune tokens FCM reports as invalid.

---

## 9. Public pages and RSS

A public collection is a server-rendered, read-only page. It MUST be shareable without
auth and indexable by search engines.

- URL forms: `https://{username}.{PUBLIC_PAGE_DOMAIN}/{slug}-{id}` and path fallback
  `https://{PUBLIC_PAGE_DOMAIN}/p/{username}/{slug}-{id}`. Also accept `/{id}` and
  `/{slug}`.
- Include nested public descendants automatically: a public parent exposes all
  descendants, matching the product's "nested collections are included" rule. A child's
  `public=false` does not hide it while an ancestor is public. This is a deliberate
  compatibility decision; operators who need private subtrees must not place them under
  a public parent. Document this clearly in the UI/release notes and offer an optional
  strict mode (`BOOND_PUBLIC_DESCENDANTS=explicit`) for deployments that prefer safety
  over exact product behaviour.
- Render cover, title, description, owner name/avatar, collection tree, and paginated
  raindrops (default perpage 30, max 50). Respect path-style view params
  `theme=light|dark|auto`, `sort`, `search`, `page`, `perpage` (`/view/...`).
- `?embed=1` (or the `/share` suffix) renders a compact embeddable widget suitable for
  iframe; use CSP `frame-ancestors *` for these routes only. Do not emit
  `X-Frame-Options: ALLOWALL` (not a valid value); omit XFO or use `ALLOW-FROM` only if
  a legacy client requires it, with CSP as the real control.
- `/feed` returns RSS 2.0 with channel title/link/description and items for the newest
  50 raindrops; `pubDate` from `created`; `<link>` is the raindrop link; guid is the
  raindrop ID.
- Public pages MUST NOT expose private raindrops, archives, uploaded files with private
  sharing, collaborator emails, or user config.
- Set canonical URL, OpenGraph/Twitter tags, `<meta name="robots" content="index,follow">`
  for public pages, and a sitemap at `/sitemap.xml` listing public profiles and
  collections.

---

## 10. Data, transactions, and consistency

Full schema in [`docs/data-model.md`](docs/data-model.md).

- PostgreSQL is the source of truth. Use `SERIALIZABLE` or `READ COMMITTED` with
  explicit row locks for reorder/move/count operations. All multi-row mutations run in
  one transaction.
- Use an **outbox** table written in the same transaction for search indexing, job
  enqueueing, `lastAction` bump, and analytics. A dispatcher worker publishes after
  commit. This prevents lost updates and duplicated side effects.
- Counts (`collections.count`, `user_stats`) are denormalized. Recompute the affected
  rows in the mutation transaction when the number of affected rows is small; otherwise
  mark dirty and reconcile asynchronously. Provide a nightly reconciliation job and an
  admin command `boond reconcile --user=N`.
- Tags are denormalized aggregates; update them in the same transaction as raindrop
  tag changes. Use `citext` or a normalized lower-name unique key.
- Search documents are updated asynchronously via the outbox. A mutation response MUST
  NOT depend on the search index being up to date. Reads immediately after a write may
  miss the new item in search; the client reloads lists without search, so this is
  acceptable. For `search` immediately after create, include a fallback SQL matching
  path (see §11).
- `lastAction` bumps in the same transaction as the mutation. If the outbox fails, the
  mutation still commits but the token is bumped; that is enough for the client to
  reload.
- File bytes and archive bytes are written before the DB row is committed, with
  compensating deletion on rollback. Or write a pending row first, then bytes, then
  mark ready; GC orphaned bytes.
- Soft-delete Trash rows remain in the table. Permanent deletion is physical, with
  cascading deletes for highlights and dependent rows.

---

## 11. Search and query language

Full grammar and ranking in [`docs/search.md`](docs/search.md).

Boond supports the Raindrop.io search operators used by the app and documented in the
help centre:

| Syntax | Meaning |
| --- | --- |
| `word` | match title, excerpt, note, URL, tags, or article text |
| `"exact phrase"` | phrase match |
| `-word` | exclude |
| `#tag` / `#"multi word"` | tag filter |
| `-#tag` | exclude tag |
| `match:OR` | OR between terms instead of AND |
| `title:word` | title only |
| `excerpt:word` | description only |
| `note:word` | note only |
| `link:word` | URL only |
| `type:article` | type filter (`link`, `article`, `image`, `video`, `document`, `audio`, `book`) |
| `created:2024-01` | creation month/date; `<created:2024-01` / `>created:…` |
| `lastUpdate:2024-07-15` | update date |
| `❤️` | favorites (`important:true`) |
| `important:true` | favorites explicit |
| `file:true` | uploaded files only |
| `notag:true` | no tags |
| `reminder:true` | has reminder |
| `cache.status:ready` | archive status |
| `broken:true` | broken links |
| `duplicate:true` | duplicates |
| `note:true` | has note |
| `highlights:true` | has highlights |
| `lang:en` | detected language |
| `info:` | restrict to title/description |
| `*` | wildcard suffix (optional) |

Parsing rules:

- Split on whitespace, respecting quotes and backslash escapes.
- `key:value` is an operator if the key is known; otherwise treat it as text.
- Multiple bare terms are AND by default; `match:OR` changes to OR.
- Negation applies to the next term/operator.
- Unknown operators are treated as free text, not errors.
- Max query length 2000 chars, max 64 terms; excess returns 400 `query_too_complex`.
- All user text is parameterized; never concatenate into SQL.

Ranking for `sort=score`:

- Title match ×8, tag ×6, excerpt ×4, note ×3, URL ×2, article body ×1.
- Exact phrase bonus ×2; prefix bonus ×1.5; `ts_rank_cd` plus a trigram similarity
  tiebreaker. Normalize to a stable float; no need to match Raindrop's numbers.
- If no search text, fall back to `-created`.
- Search excludes Trash unless the collection is `-99`.

Implementation: PostgreSQL `tsvector` generated columns plus `pg_trgm` for fuzzy/prefix.
If the operator disables FTS or uses `BOOND_SEARCH=postgres`, use SQL `ILIKE` fallback
for short queries. External Meilisearch/Typesense is an optional adapter behind a
`SearchIndex` interface; do not require it in v1. Never implement semantic/embedding
search (AI out of scope).

---

## 12. Free-Pro policy

Full matrix in [`docs/pro-features.md`](docs/pro-features.md).

### 12.1 Rules

- Every active user has `pro:true`, `proExpire:null`. The web app's `isPro` returns
  true (`app:src/data/selectors/user.js#L26-L27`), unlocking all gated UI.
- No feature is denied based on plan, quota, or subscription. All non-AI features are
  enabled: web archive, full-text search, highlights/annotations, reminders, broken-link
  checker, duplicate finder, automatic daily backups, unlimited collections/tags/
  collaborators, nested collections, public pages, imports/exports.
- `GET /user/subscription` returns a stable entitlement object:
  `{"result":true,"plan":"boond","status":"active","gateway":{},"links":{},"pro":true}`.
  The app only stores it; it does not gate features on it. Keep the shape permissive.
- No billing routes, checkout, invoices, or app-store receipt validation. If a client
  calls a legacy purchase endpoint, return `501 billing_disabled`.
- AI features are the only exception: hide them via user config and return 501 for AI
  API paths. Do not pretend AI works.

### 12.2 Defaults and operator overrides

Operators MAY configure quotas to protect their instance, but the default is generous:

| Limit | Default |
| --- | --- |
| File upload per user | 100 GB |
| Single file | 300 MB |
| Import file | 300 MB |
| Archive per item | 70 MB |
| Collections/tags/raindrops | unlimited |
| Collaborators per collection | unlimited |
| Highlights per raindrop | 100 (product limit; keep) |
| Backups retained | 30 |
| API rate limit | 120/min bearer, 600/min cookie |

If an operator sets a lower quota, the server MUST still report `pro:true` but return
413/422 for the quota violation with a clear message. The official UI does not expect a
paywall, so never return `402` or a plan-upgrade prompt.

---

## 13. Client compatibility contract

Full plan in [`docs/client-compatibility.md`](docs/client-compatibility.md).

### 13.1 Required server knobs

- Both `/v1` and `/rest/v1` aliases.
- Configurable `API`, `APP`, `PUBLIC`, `MEDIA`, and public-page origins.
- Cookies valid for the app and API hosts. For subdomain deployments, set
  `BOOND_COOKIE_DOMAIN=.example.com`. For path-only deployments, host-only cookies work.
- CORS credentials for the app/extension origins.
- OAuth redirect allowlist and login `redirect` allowlist.
- Absolute media/cover/avatar URLs under `BOOND_MEDIA_URL`.
- Public page URLs under `BOOND_PUBLIC_PAGE_DOMAIN`; the current app hard-codes
  `*.raindrop.page` and must be patched, but Boond MUST support the same URL shapes.
- `done_uri` allowlist for `rnio`, `raindrop`, `rniomacsafari`, and HTTPS app routes.
- Optional static hosting of the patched web app at the app origin.

### 13.2 Known client-side patches (future work)

These are not implemented now, but the spec must accommodate them:

- `app:src/data/constants/app.js`: replace `APP_DOMAIN`, `API_ENDPOINT_URL`,
  `WORKERS_BASE_URL`, `LEGACY_WORKERS_BASE_URL`, `BETA_AI_URL`.
- `app:src/config/links.js`: replace app/download/help/dev/pro URLs; remove AI links.
- `app:src/routes/account/redirect.js`: allow the self-hosted origin and the login
  redirect, not only `raindrop.io`.
- `app:src/co/collections/sharing/public/link.js`: use a configurable public-page base.
- `app:src/target/extension/manifest/index.js`: add the Boond API origin to
  `host_permissions`; keep `optional_host_permissions` for page access.
- `app:src/target/extension/background/fix-safari-profile-cookies.js`: APEX derivation
  works if the API is a subdomain of the public site; verify for single-host setups.
- `desktop:src/navigation.mjs`, `window.mjs`, `deeplink.mjs`: allow the Boond origin
  and update the JWT `done_uri`.
- `android:src/data/constants/app.js`, `.env`, `AndroidManifest.xml`: API host, Google
  client ID, deep links, cleartext for local dev, FCM sender if used.
- Remove/disable IAP and AI routes; repoint help/privacy/terms links.

### 13.3 Compatibility anti-patterns

- Do not require a custom CSRF header that the official clients do not send.
- Do not change response envelopes to a "cleaner" `{data,error}` shape.
- Do not return 403 for inaccessible resources; use 404.
- Do not require `state` in OAuth (accept but do not require).
- Do not require `scope` or PKCE (support optional PKCE).
- Do not force JSON-only login; the web app posts forms.
- Do not use `SameSite=Strict`; it breaks top-level OAuth redirects and extension flows.
- Do not serve cookies only on the API host when the app is on another origin without a
  parent-domain cookie strategy.

---

## 14. Security requirements

- TLS required in production; HSTS on public origins. Secure cookies. Trust proxy
  headers only from configured CIDRs.
- SSRF protection for URL parse, archive, screenshots, iframeable, favicon, render,
  cache/preview fallbacks, and broken-link checks: deny loopback, link-local, private,
  multicast, metadata endpoint `169.254.169.254`, and IPv6 equivalents; resolve DNS and
  re-check redirects; limit redirects, bytes, and time. All outbound fetches go through
  one `SafeFetcher`; no direct `http.Get` elsewhere.
- HTML sanitization with an allowlist before storing article HTML or rendering previews.
  Strip scripts, event handlers, javascript: URLs, forms, iframes (except allowed
  embeds), and dangerous CSS.
- Upload validation by magic bytes; store outside the web root; randomized object keys;
  serve with `X-Content-Type-Options: nosniff`; never serve SVG as `image/svg+xml`
  inline unless sanitized.
- ZIP extraction: reject absolute paths, `..`, symlinks, and zip bombs; cap entry count
  and expanded size.
- SQL injection: parameterized queries only; search parser emits an AST, not SQL.
- XSS: public pages and previews escape user content; use templating with autoescape;
  CSP on all HTML.
- Authentication: constant-time comparisons; Argon2id; rate limits; generic errors;
  session fixation prevention (rotate session ID on login/TFA); revoke all sessions on
  password change; invalidate tokens on account deletion.
- Authorization: centralized policy; tests for every role/resource pair; no IDOR.
- Secrets: env/file secrets, never logged; encrypt TOTP secrets and OAuth client
  secrets at rest with a key from env/KMS; hash tokens.
- CSRF as §5.8; CORS allowlist; `SameSite=Lax`.
- Audit log for account deletion, password/email changes, token creation/revocation,
  sharing changes, and admin actions.
- Backups encrypted at rest by the storage layer; downloads require auth and ownership.

---

## 15. Implementation plan

Detailed milestones in [`docs/implementation-plan.md`](docs/implementation-plan.md).

| Phase | Deliverable | Exit criteria |
| --- | --- | --- |
| 0 | Repo, config, migrations, health, structured logs | `boond serve` boots; `/healthz` green |
| 1 | Users, sessions, password auth, TFA, JWT, OAuth apps | Web login/logout and API bearer work; auth tests pass |
| 2 | Collections, raindrops, tags, trash/restore, counts | Core CRUD and lastAction pass client-shaped tests |
| 3 | Search, filters, sorting, pagination, duplicate detection | Documented operators and filter aggregates pass |
| 4 | Sharing, public pages, RSS, invitations | Collaborator/viewer matrix passes; public page private-field audit passes |
| 5 | Uploads, covers, avatars, import/export/backups | Multipart, 300 MB limit, exports stream; import parsers pass fixtures |
| 6 | Jobs: parse, archive, screenshots, broken links, backups | Job retries/idempotency tests; cache statuses correct |
| 7 | Client compatibility patch + conformance harness | Web/extension/desktop/Android smoke journeys pass |
| 8 | Hardening, load tests, docs, release | SSRF/CSRF/XSS tests; 10k raindrops/search p95 targets met |

---

## 16. Normative decisions and open questions

### 16.1 Decisions

1. **PostgreSQL, not MongoDB.** Boond does not reproduce Mongo semantics. SQL schema
   and transactions are authoritative.
2. **Opaque tokens, not JWTs** for API access, matching the documented UUID-like tokens.
   JWT is used only for the short-lived desktop login handoff and OAuth codes.
3. **Both `/v1` and `/rest/v1`.** No redirects between them; identical handlers.
4. **Atomic batch create.** Reject the whole `POST /raindrops` batch on any invalid item.
5. **Trash is a real collection ID `-99`** on the wire; storage uses `collection_id=-99`
   plus `trashed_from`.
6. **`pro` is always true.** No plan checks anywhere in the request path.
7. **AI is absent, not stubbed as working.** Return 501 and hide UI via config.
8. **Public pages are server-rendered**, not client-only, so they are shareable and
   indexable.
9. **Email verification is required for public pages**, matching product docs.
10. **Operator-configurable quotas** default generous; never a paywall.

### 16.2 Open questions

These are tracked in [`docs/open-questions.md`](docs/open-questions.md). They MUST be
resolved (or explicitly deferred) before the corresponding phase ships:

- Exact legacy cookie name and session lifetime (not observable from clients).
- Whether `GET /collection/{id}/lastAction` `version` is a hash or a numeric revision;
  Boond uses opaque strings because clients only compare equality.
- Exact export CSV column order and HTML metadata attributes; Boond uses a documented
  superset that imports cleanly.
- Public descendants: Boond defaults to the product's inherit rule (all descendants of
  a public parent are public); an operator can opt into `explicit` mode. Confirm against
  a live public collection before freezing.
- OAuth consent page styling and whether `response_type` is ever omitted.
- Whether notes/excerpts are included in full-text search by default (Boond includes
  them; docs say yes).
- Backup ZIP availability (product docs mention ZIP for uploaded files, not backups).
- Cloud backup providers (Dropbox/GDrive/OneDrive) availability in self-hosted v1.

---

## 17. Acceptance criteria for "done"

A Boond instance is spec-complete when:

1. The web app can log in, load collections/raindrops, create/edit/delete, search,
   filter, tag, highlight, upload files, share, export, and restore from Trash without
   client patches other than base URLs.
2. The browser extension can log in with the same cookie, save the current page, show
   whether it is saved, and sync highlights.
3. The desktop app can complete the `auth/jwt` → `rnio://account/jwt` handoff, load the
   web app, and upload files.
4. The Android app can log in with email/Google/Apple, load/search/edit, upload files,
   register an FCM token, and open the reader.
5. The documented public API passes contract tests for every endpoint in §7.
6. All non-AI Pro features are available with `pro:true` and no billing path.
7. AI endpoints return 501; no outbound AI calls are made.
8. Security tests for SSRF, CSRF, XSS, IDOR, upload abuse, zip bombs, and rate limits
   pass.
9. A fresh `docker compose up` migrates, serves, and passes the smoke suite.
