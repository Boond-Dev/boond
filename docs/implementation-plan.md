# Implementation plan

**Status:** implementation-ready draft
**Audience:** the engineers who will write the Boond server
**Normative parents:** [`../SPEC.md`](../SPEC.md), [`data-model.md`](data-model.md),
[`api-reference.md`](api-reference.md), [`architecture.md`](architecture.md),
[`auth-security.md`](auth-security.md), [`testing.md`](testing.md),
[`open-questions.md`](open-questions.md). Where this chapter conflicts with `SPEC.md`,
the spec wins and this chapter is a bug.

This chapter decides *how* Boond is built: module layout, libraries, configuration,
interfaces, HTTP plumbing, milestone order, quality gates, and risks. It contains
interface sketches and DDL deltas only. It is not production code.

## Implementation status (2026-11-30)

Phases 0–6 are substantially implemented: server/config/store/HTTP, auth/TFA/OAuth,
collections/raindrops/sharing/public pages, imports/exports, archives, SMTP, lossless
backups, automatic/S3 backups, duplicate detection, admin console, and `pg_dump`.

Deferred or partial: Dropbox/GDrive/OneDrive OAuth destinations, social sign-in,
reminder delivery, broken-link scanning, rendered-content search, desktop/Android
client patches, full conformance/load/security suites, and the optional screenshot
renderer. The milestone table below remains the target plan.

## 0. Assumptions and conventions

Assumptions are numbered so review comments can target them.

| # | Assumption | Consequence if wrong |
| --- | --- | --- |
| A1 | Module path is `github.com/boond-dev/server`, matching the `origin` remote in `PROGRESS.md` | One-line change in `go.mod` plus import rewrite |
| A2 | Supported Go is **1.27.0** (verified: `go version go1.27.0 windows/amd64`); production target `linux/amd64` + `linux/arm64` | Bump `go` directive and CI matrix |
| A3 | PostgreSQL **16** is the only required datastore; Redis stays optional | Search/rate-limit adapters already isolate it |
| A4 | Docker and `psql` are **not installed** on the primary dev host (verified). Container gates run in CI; integration tests are opt-in locally | Local dev needs a remote Postgres URL or Docker |
| A5 | `BOOND_MODE` (`dev`/`prod`/`single-user`) is a Boond addition; the spec does not define modes | Validation defaults only; no wire impact |
| A6 | `data-model.md` defines the auth/ops tables (`tfa_challenges`, `jwt_replay`, `rate_limit_buckets`, `stats_dirty`, `idempotency_keys`) and `oauth_tokens.test_token_enc`; migration `0002` creates them (P0 may fold them into `0001`) | Auth flows cannot be implemented without them |
| A7 | River is acceptable at v0.x behind a `Queue` interface, with a ~300-line SQL fallback | Swap the adapter; nothing else changes |
| A8 | `/render/...` accepts the existing percent-encoded form (`encodeURIComponent`, `app:src/data/modules/format/thumb.js`) and a `?url=` query form; the handler decodes `RawPath` and rejects malformed/oversized values. Base64url is optional | Existing clients keep working without a new encoding |
| A9 | Public-page wildcard subdomains are resolved by `Host` before routing; path fallback `/p/{username}/...` is always registered | Single-host deployments use the path form |
| A10 | Generated code (`internal/store/sqlc`) is not hand-edited and is excluded from coverage and lint | `sqlc diff` in CI catches drift |
| A11 | Library versions were resolved from `proxy.golang.org` on 2026-11-29; pin exactly at bootstrap | Re-resolve at bootstrap; treat versions as indicative |
| A12 | `testing.md` and `open-questions.md` exist and are normative; this plan folds their gates into §7–§8 and must be re-checked when they change | If either changes, update §7/§8 and the P7/P8 gates |

Conventions: `P0`…`P8` are phases; `C1`…`C10` are the first ten commits; file counts are
estimates with ±20% tolerance and exclude generated `*.sql.go`.

## 1. Module, Go version, package tree, ownership

### 1.1 Module and toolchain

```
module github.com/boond-dev/server

go 1.27.0          // patch-pinned; no `toolchain` line (the go line is authoritative)
```

- `CGO_ENABLED=0` everywhere: `pgx` and the image codecs are pure Go, so `scratch`/
  distroless images and static cross-compilation work.
- Build metadata is injected, never read from VCS at runtime:
  `-ldflags "-s -w -X …/internal/buildinfo.Version=… -X …Commit=… -X …Date=…"`.
- `GOFLAGS=-mod=readonly` in CI; single module, no `go.work`.
- One binary, `boond`, subcommands: `serve`, `worker`, `migrate`, `doctor`, `reconcile`,
  `admin`, `healthcheck`, `version`. `serve` and `worker` share wiring in `internal/app`;
  the only difference is which subsystems start.

### 1.2 Package tree

Counts are new `.go` files per package at the end of P2 unless noted.

```
cmd/boond/                         4   main.go, serve.go, worker.go, ops.go (migrate|doctor|reconcile|admin|healthcheck)
internal/app/                     5   wire.go, serve.go, worker.go, shutdown.go, deps.go   # composition root, no business logic
internal/buildinfo/               1   buildinfo.go
internal/config/                  7   config.go, load.go, env.go, secrets.go, validate.go, mode.go, config_test.go
internal/platform/                9   clock.go, log.go, metrics.go, tracing.go, ids.go, rand.go, crypto.go, httpclient.go, recover.go
internal/domain/                  8   ids.go, time.go, errors.go, fields.go, authority.go, pagination.go, sort.go, validate.go
internal/audit/                   2   audit.go, actions.go
internal/store/                   9   store.go, tx.go, outbox.go, errors.go, pool.go, migrate.go, health.go, retry.go, store_test.go
internal/store/sqlc/              —   generated: db.go, models.go, querier.go, *.sql.go
internal/store/queries/           —   *.sql (sqlc input, ~14 files)
internal/store/migrations/        —   embedded goose SQL (0001…00NN)
internal/policy/                  5   policy.go, roles.go, principal.go, access.go, policy_test.go
internal/auth/                   14   sessions.go, password.go, login.go, signup.go, recover.go, totp.go, jwt.go, oauth_client.go, oauth_server.go, tokens.go, challenge.go, csrf.go, ratelimit.go, serialize.go
internal/users/                  10   service.go, profile.go, config.go, groups.go, avatar.go, stats.go, connections.go, devices.go, delete.go, serialize.go
internal/collections/            13   service.go, create.go, update.go, move.go, reorder.go, delete.go, merge.go, clean.go, cover.go, catalog.go, serialize.go, lastaction.go, tree.go
internal/sharing/                 6   service.go, invites.go, join.go, roles.go, serialize.go, sharing_test.go
internal/raindrops/              17   service.go, create.go, update.go, delete.go, trash.go, batch.go, order.go, move.go, highlights.go, files.go, media.go, cache.go, duplicatekey.go, suggest.go, links.go, serialize.go, raindrops_test.go
internal/tags/                    5   service.go, rename.go, recent.go, serialize.go, tags_test.go
internal/search/                 11   lexer.go, parser.go, ast.go, dates.go, sqlbuild.go, rank.go, facets.go, headline.go, recent.go, index.go, search_test.go
internal/imports/                10   parse.go, detect.go, netscape.go, csv.go, txt.go, json.go, enex.go, htmlgeneric.go, zipguard.go, tree.go
internal/exports/                 8   export.go, html.go, csv.go, txt.go, zip.go, stream.go, naming.go, export_test.go
internal/backups/                 5   service.go, generate.go, artifacts.go, retention.go, serialize.go
internal/media/                  12   store.go, local.go, s3.go, signed.go, keys.go, upload.go, sniff.go, images.go, serve.go, favicon.go, archive.go, media_test.go
internal/fetcher/                 7   fetcher.go, ssrf.go, dial.go, meta.go, iframeable.go, favicon.go, fetcher_test.go
internal/jobs/                    9   queue.go, river.go, fallback.go, dispatcher.go, worker.go, scheduler.go, kinds.go, outbox.go, jobs_test.go
internal/jobs/handlers/          11   parse.go, archive.go, screenshot.go, broken.go, duplicate.go, backup.go, reminder.go, gc.go, purge.go, textract.go, handlers_test.go
internal/mail/                    5   mailer.go, smtp.go, noop.go, templates.go, mail_test.go (+ templates/*.gohtml ×4)
internal/render/                  7   render.go, public.go, rss.go, reader.go, consent.go, error.go, sitemap.go (+ templates/*.gohtml ×3)
internal/httpapi/                14   router.go, mounts.go, respond.go, decode.go, params.go, errors.go, middleware.go, cors.go, ratelimit.go, authmw.go, csrfmw.go, bodylimit.go, requestid.go, router_test.go
internal/httpapi/handlers/       26   auth.go, user.go, oauth.go, collections.go, sharing.go, raindrops.go, tags.go, filters.go, imports.go, exports.go, backups.go, files.go, cache.go, media.go, service.go, ai.go, covers.go, suggest.go, recent.go, public.go, dto_user.go, dto_collection.go, dto_raindrop.go, dto_common.go, handlers_test.go, fakes_test.go
internal/testutil/                6   pg.go (testcontainers), fixtures.go, golden.go, clock.go, httptest.go, mailer.go
```

Totals at P5: **~30 packages, ~245 hand-written Go files** plus 7 templates. P6–P8 add
~50 (job handlers, conformance, security/load suites), landing near **295**. `sqlc.yaml`
lives at the repo root and points at `internal/store/queries` → `internal/store/sqlc`.

### 1.3 Dependency direction

```
cmd/boond ──► internal/app ──► httpapi ──► (services) ──► policy/store/domain/platform
                  │                └──────► render, exports, imports, backups, media, fetcher, mail, jobs
                  └──► jobs ──► (services) + media + mail + fetcher
Legend: A ──► B means A may import B. Nothing imports upward.
```

| Rule | Enforced by |
| --- | --- |
| `httpapi` never imports `pgx`, `sqlc`, or `store/sqlc` | `depguard` deny list |
| services (`auth`, `users`, `collections`, `sharing`, `raindrops`, `tags`) never import `httpapi`, `render`, or `jobs` | `depguard` |
| `render`/`jobs` call services; `jobs` may read `outbox` directly, nothing else | review + `depguard` (`render` denies `store`) |
| `store` imports only `domain`, `platform`, `pgx`, generated `sqlc` | `depguard` |
| `domain`/`platform` import stdlib only | `depguard` |
| No package-level mutable state except registries in `platform` | review; `-race` tests |
| One composition root (`internal/app`); handlers receive services, never construct them | review |

No interface per service: services are concrete and are tested through their public
methods against Postgres (testcontainers); interfaces exist only at external boundaries
(`BlobStore`, `Queue`, `Mailer`, `Clock`, `Fetcher`, `Search`). Interface-per-service
would add ~40 files and no test value.

### 1.4 Table ownership

Every table has exactly one writing package. Cross-package reads go through services, not
raw SQL.

| Package | Tables written | Tables read |
| --- | --- | --- |
| `store` | DDL (`migrations/`), `goose_db_version` | all (health, migrate) |
| `auth` | `sessions`, `user_totp`, `user_recovery_codes`, `tfa_challenges*`, `email_tokens`, `oauth_clients`, `oauth_tokens`, `oauth_codes`, `jwt_replay*`, `rate_limit_buckets*` | `users` |
| `users` | `users`, `user_groups`, `group_collections`, `user_stats`, `devices`, `user_connections` | `files` (usage), `collections` |
| `collections` | `collections` | `raindrops` (counts), `collection_shares` |
| `sharing` | `collection_shares`, `collection_invites` | `collections`, `users` |
| `raindrops` | `raindrops`, `highlights`, `archives` | `collections`, `tags`, `files` |
| `tags` | `tags`, `raindrop_tags` | `raindrops` |
| `search` | `recent_searches` | `raindrops`, `tags`, `highlights` (FTS read-only) |
| `media` | `files` | `raindrops`, `collections`, `users` (reference checks) |
| `backups` | `backups`, `backup_artifacts` | `raindrops`, `collections`, `tags`, `highlights` |
| `jobs` | `outbox`, `jobs` (fallback only), River's `river_*` (via its migrator) | `outbox`, `backups` |
| `audit` | `audit_log` | — |
| `imports`, `exports`, `render`, `fetcher`, `mail`, `policy` | none | via services |

### 1.5 Schema additions required by the auth chapter (A6)

`data-model.md` stays authoritative. These tables/columns are defined there and land in
migration `0002` (or `0001` if P0 includes the complete schema):

| Table / column | Minimum shape | Reason |
| --- | --- | --- |
| `tfa_challenges` | `id uuid pk`, `user_id`, `token_hash bytea unique`, `expires_at`, `attempts`, `used_at`, `created_at` | `auth-security.md` §6.2 challenge row; `DELETE /auth/tfa/{challenge}` |
| `jwt_replay` | `jti text pk`, `user_id`, `expires_at` | `auth-security.md` §9 single-use handoff |
| `rate_limit_buckets` | `bucket_key text pk`, `tokens numeric`, `reset_at`, `updated_at` | optional multi-instance limiter |
| `stats_dirty` | `user_id`, `collection_id`, `marked_at`, `reason` | `architecture.md` §7 reconcile path |
| `oauth_tokens.test_token_enc bytea` | column add | test tokens must be re-displayable |
| `idempotency_keys` | `key text pk`, `user_id`, `method`, `path`, `response jsonb`, `expires_at` | P8 only; safe retried destructive `DELETE`s |

## 2. Library choices

Versions are from A11; pin them and record the upgrade policy in `docs/release.md` (P8).

| Concern | Choice (version) | Why | Alternatives considered |
| --- | --- | --- | --- |
| Router | `go-chi/chi/v5` v5.5.0 | `net/http` compatible, `Route` mount tree, per-route middleware, regexp/mixed segments, no reflection | stdlib `ServeMux` (no group middleware, weak params), `gorilla/mux` (maintenance), `httprouter` (panic-on-conflict) |
| DB driver | `jackc/pgx/v5` v5.13.0 + `pgxpool` | Native protocol, `COPY`, `LISTEN/NOTIFY`, typed arrays/JSONB, real tx control, best `numeric`/`timestamptz` mapping | `database/sql`+`lib/pq` (no arrays/COPY), `bun`/`ent` (ORM hides SQL) |
| Queries | `sqlc` v1.31.1 (`pgx/v5` engine) | Compile-time-checked SQL, explicit projections, reviewable plans, boring generated code | `sqlx` (unchecked strings), `squirrel` (builder drift) |
| Migrations | `pressly/goose/v3` v3.30.2 (embedded) | `//go:embed`, `NO TRANSACTION` for `CONCURRENTLY`, `goose validate`, version table | `golang-migrate` (CLI-first), Atlas (external), hand-rolled |
| Job queue | `riverqueue/river` v0.51.2 + `riverpgxv5` | Postgres-native `SKIP LOCKED`, transactional enqueue, retries/backoff, unique + periodic jobs, no Redis | `asynq`/`gocraft/work` (Redis required), custom table (kept as fallback) |
| Logging | stdlib `log/slog` | Structured JSON, `With`, `ReplaceAttr` redaction, zero dependency | `zap`/`zerolog` (faster, another API; volume is low) |
| Sessions | **custom** `internal/auth/sessions.go` | DB-specific needs: token-hash lookup, hourly idle refresh, revoke-all, bearer in the same resolver, fixation rotation | `alexedwards/scs/v2` v2.9.0 (good library, duplicates the lifecycle and lacks per-user revoke) |
| Passwords | `golang.org/x/crypto/argon2` v0.59.0 | Argon2id with the exact §5.4 parameters; constant-time compare; rehash-on-login | bcrypt (weaker memory hardness; fallback only) |
| JWT + TOTP + QR | `golang-jwt/jwt/v5` v5.3.1, `pquerna/otp` v1.5.0, `skip2/go-qrcode` | EdDSA/HS256 with `aud`/`jti`; RFC 6238 ±1 step; PNG data URI | `jwx` (larger), hand-rolled HMAC (test burden), `boombuler/barcode` (QR only) |
| Images | `disintegration/imaging` v1.6.2 + `golang.org/x/image` v0.48.0 | Decode-config pixel guard, auto-orient, resize/crop, WebP decode; pure Go | `bild` (fewer ops), ImageMagick/`govips` (cgo) |
| HTML parse/sanitize | `golang.org/x/net/html`, `go-shiori/go-readability` v0.0.0-20251205110129, `microcosm-cc/bluemonday` v1.0.27 | Reader extraction, OG/meta parsing, allowlist sanitizing | `goquery` (extra layer), hand-rolled allowlist (XSS risk) |
| Object storage | `minio/minio-go/v7` v7.4.1 + local disk store | One client for AWS S3, MinIO, R2, B2, Spaces; presigned URLs; streaming puts | `aws-sdk-go-v2` (large, S3-only), `go-cloud` (churn) |
| Metrics/Tracing | `prometheus/client_golang` v1.25.0; `go.opentelemetry.io/otel` v1.47.0 (+ `otlptracehttp`) | `/metrics` with histograms; optional OTLP, no-op default | OTel metrics only (extra pipeline), vendor agents |
| IDs | `oklog/ulid/v2` v2.1.2, `google/uuid` v1.6.0 | 24-hex IDs are 12 random bytes hex-encoded (not UUIDs); ULIDs for sortable object keys | Mongo driver (wrong DB) |
| RSS | `gorilla/feeds` v1.2.0 | Correct RSS 2.0 `pubDate`/guid; small | hand-written XML (fine, more tests) |
| Screenshots | `chromedp/chromedp` v0.24.0, optional | Headless capture only when configured; core binary stays small | external renderer (`BOOND_RENDER_URL`) is the default |
| Redis (optional) | `redis/go-redis/v9` v9.24.1 behind build tag `redis` | Multi-instance limits/cache only; never correctness | none (Postgres counters suffice) |
| Testing / lint | `stretchr/testify` v1.12.1, `testcontainers-go` v0.45.0, `golangci-lint/v2` v2.15.0 (`govet`, `staticcheck`, `errcheck`, `depguard`, `gosec`, `bodyclose`) | Throwaway Postgres 16, real SQL in tests; one lint gate | `dockertest` (older), `go vet` only (misses error handling) |

Deliberately **not** used: an ORM, a DI framework (~150 lines of explicit wiring), an
API-generation framework (hand-written DTOs match legacy quirks), a validation tag library
(field-level `error` codes must be exact, §5.3), and any LLM/embedding client.

## 3. Configuration

### 3.1 Model

```go
// internal/config (sketch)
type Config struct {
    Mode        Mode            // dev | prod | single-user
    Listen      string
    PublicURL, APIURL, AppURL, MediaURL *url.URL
    PageDomain  string          // BOOND_PUBLIC_PAGE_DOMAIN, no scheme
    Cookie      CookieConfig    // Name, Domain, Secure, SameSite, IdleTTL, AbsoluteTTL
    Origins     []Origin        // parsed allowlist incl. extension IDs
    Proxies     []*net.IPNet
    DB          DBConfig        // URL, MaxConns, MinConns, StatementTimeout
    Secrets     Secrets         // Session []byte, Encryption [32]byte, JWT ed25519.PrivateKey
    Storage     StorageConfig   // Backend, Path, S3{…}, CDNURL, SignTTL
    Limits      Limits          // Upload, Import, ImagePixels, Archive, Export, BackupRetention
    Mail        MailConfig      // Addr, User, Pass, From, Mode
    Jobs        JobsConfig      // Concurrency, Kinds, River schema
    Search      SearchConfig    // postgres (v1) | meilisearch (reserved)
    Fetch       FetchConfig     // AllowPrivate, UA, Timeouts
    Observ      ObservConfig    // LogLevel/Format, MetricsListen/Token, OTLP
    Features    Features        // Signup, Screenshots, Recaptcha, MigrateOnStart
    Bootstrap   Bootstrap       // Email, Password
}
```

Precedence: **environment > optional dotenv file (`BOOND_CONFIG_FILE`) > defaults**.
Unknown `BOOND_*` names log `config.unknown_env` at warn but are not fatal. For every
secret, a `_FILE` variant wins (`BOOND_SESSION_SECRET_FILE`, …), which is how Docker/K8s
secrets are mounted.

### 3.2 Environment variables

| Variable(s) | Default | Notes / validation |
| --- | --- | --- |
| `BOOND_MODE` | `prod` | `dev`, `prod`, `single-user`; anything else is an error |
| `BOOND_LISTEN` | `:8080` | `host:port` |
| `BOOND_PUBLIC_URL`, `BOOND_API_URL`, `BOOND_APP_URL`, `BOOND_MEDIA_URL` | public: **required**; others inherit public; media = `${PUBLIC}/media` | absolute http(s), no query/fragment |
| `BOOND_PUBLIC_PAGE_DOMAIN` | host of public URL | hostname only; wildcard DNS optional |
| `BOOND_COOKIE_NAME` / `_DOMAIN` / `_SECURE` | `boond_session` / empty / `auto` | name `^[A-Za-z0-9_]{1,40}$`; domain starts with `.` and suffixes API+app hosts; secure auto = true except dev+http |
| `BOOND_SESSION_IDLE` / `_ABSOLUTE` | `720h` / `4320h` | idle ≤ absolute |
| `BOOND_ALLOWED_ORIGINS` | empty | exact origins incl. `chrome-extension://<id>`; `*` rejected with credentials |
| `BOOND_TRUSTED_PROXIES` | empty | CIDR CSV; empty means ignore `X-Forwarded-*` |
| `BOOND_DATABASE_URL` | — | **required**, `postgres://…`; parsed and pinged at boot |
| `BOOND_DB_MAX_CONNS` / `_MIN_CONNS` | `20` / `2` | 1–500; min ≤ max |
| `BOOND_DB_STATEMENT_TIMEOUT` | `5s` | via `pgx.RuntimeParams`; 0 disables |
| `BOOND_SESSION_SECRET` / `BOOND_ENCRYPTION_KEY` / `BOOND_JWT_KEY` | — | **required**; ≥32 bytes / exactly 32 bytes base64 (AES-256-GCM) / Ed25519 seed or ≥32-byte HMAC |
| `BOOND_STORAGE_BACKEND` / `BOOND_STORAGE_PATH` | `local` / `./data/media` | `local`\|`s3`; path must be writable |
| `BOOND_S3_ENDPOINT` / `_BUCKET` / `_REGION` / `_ACCESS_KEY` / `_SECRET_KEY` / `_PATH_STYLE` | — / — / `us-east-1` / — / — / `true` | required for `s3`; bucket probed at boot unless `STARTUP_STRICT=false` |
| `BOOND_CDN_URL` / `BOOND_MEDIA_SIGN_TTL` | empty / `10m` | CDN base for public reads; signed TTL 1m–1h |
| `BOOND_MAX_UPLOAD_BYTES` / `_IMPORT_BYTES` | `314572800` | 300 MB each; 1 MiB–5 GiB |
| `BOOND_MAX_IMAGE_PIXELS` | `50000000` | decompression guard |
| `BOOND_ARCHIVE_MAX_BYTES` / `_TIMEOUT` | `73400320` / `60s` | 70 MB / 60 s |
| `BOOND_EXPORT_MAX_BYTES` / `BOOND_BACKUP_RETENTION` | `2147483648` / `30` | 2 GiB; 1–365 backups |
| `BOOND_SMTP_HOST` / `_PORT` / `_USER` / `_PASS` / `_FROM` / `BOOND_MAIL_MODE` | empty / `587` / — / — / `boond@localhost` / `auto` | `auto` = smtp when host set, else `log` mailer |
| `BOOND_JOBS_CONCURRENCY` / `BOOND_JOBS_KINDS` | `4` / `all` | 1–64; CSV of kinds a worker claims |
| `BOOND_SEARCH` / `BOOND_SCREENSHOTS` / `BOOND_RENDER_URL` | `postgres` / `off` / empty | meilisearch reserved; `off`\|`chromedp`\|`external` |
| `BOOND_FETCH_ALLOW_PRIVATE` / `BOOND_FETCH_UA` | `false` / `BoondBot/1.0 (+PUBLIC_URL)` | SSRF escape hatch (warned + metric); UA must contain the public URL |
| `BOOND_SIGNUP` / `BOOND_BOOTSTRAP_EMAIL` / `_PASSWORD` | `open` / empty / empty | `closed` for single-user; password printed once if absent |
| `BOOND_MIGRATE_ON_START` | true in dev, false otherwise | never default true in prod |
| `BOOND_LOG_LEVEL` / `_FORMAT` | `info` / `json` | `debug,info,warn,error` / `json,text` |
| `BOOND_METRICS_LISTEN` / `BOOND_METRICS_TOKEN` | `127.0.0.1:9090` / empty | internal listener (satisfies "metrics bound internally"); empty listen disables metrics; token enables bearer auth |
| `BOOND_OTLP_ENDPOINT` / `BOOND_RECAPTCHA_SECRET` / `BOOND_REDIS_URL` | empty | empty ⇒ no-op tracer / CAPTCHA off / in-process limiter |
| `BOOND_STARTUP_STRICT` | `true` | false ⇒ log degraded dependencies instead of failing boot |

### 3.3 Validation

`Validate()` reports every problem in one aggregated error (never just the first), with
secrets redacted.

| Rule | Result |
| --- | --- |
| Required URLs parse, absolute, no path/query/fragment | fatal |
| `prod`: https required for every URL unless `BOOND_ALLOW_INSECURE_URLS=true` | fatal |
| Cookie domain (when set) is a suffix of API and app hosts; origins parse and contain no `*` | fatal |
| Secrets: encryption key is 32 bytes, session secret ≥32, JWT key parses | fatal |
| SMTP selected but host/from missing; S3 selected but endpoint/bucket/keys missing | fatal |
| Numeric limits outside their ranges | fatal |
| `single-user` + `SIGNUP=open`, `prod` + `MIGRATE_ON_START=true`, `dev` + http URL + `COOKIE_SECURE=auto` | warning |
| `BOOND_FETCH_ALLOW_PRIVATE=true` | warning + `boond_config_unsafe_total` |

Secrets are never logged, never in `/version`, never in error strings; `Secrets`
implements `fmt.Stringer` returning `[redacted]`. Config loads once in `main` and is
immutable; there is no reload endpoint (SIGHUP re-reads only the log level).

### 3.4 Modes

| Behaviour | `dev` | `prod` | `single-user` |
| --- | --- | --- | --- |
| Migrate on start | allowed (default true) | explicit only | explicit only |
| Cookie `Secure` / HSTS | auto / off | forced true / on | forced true / on |
| Mailer | `log` | `smtp` | `smtp` or `log` |
| Signup | open | open | closed (bootstrap only) |
| CORS | localhost + configured | configured only | configured only |
| Rate limits | 10× looser, logged | spec values | spec values |
| `/debug/pprof` | 127.0.0.1 only | absent | absent |

## 4. Interfaces, errors, transactions

### 4.1 Store

```go
package store

type Store struct{ pool *pgxpool.Pool; q *sqlc.Queries; clock platform.Clock }

func Open(ctx context.Context, cfg config.DBConfig) (*Store, error)
func (s *Store) Ping(ctx context.Context) error
func (s *Store) Q() *sqlc.Queries   // reads only

// InTx runs fn in one transaction, retrying 40001/40P01 with jittered backoff.
func (s *Store) InTx(ctx context.Context, iso pgx.TxIsoLevel, fn func(context.Context, *Tx) error) error

type Tx struct{ /* q, tx, events, now */ }
func (t *Tx) Q() *sqlc.Queries
func (t *Tx) Emit(e Event)          // outbox row in the caller's tx
func (t *Tx) AfterCommit(fn func()) // best-effort NOTIFY / dispatcher wake
func (t *Tx) Now() time.Time        // transaction-stable clock
```

Services receive `*store.Store`; only `InTx` yields write access. `Tx.Now()` exists
because `now()` is fixed inside a transaction and idle-refresh/debounce must agree with it.
The store translates `pgx` errors: `23505`→conflict, `23503`→validation,
`40001`/`40P01`→retry, `57014`→unavailable/timeout, everything else→internal.

### 4.2 Blob store

```go
type BlobStore interface {
    Put(ctx context.Context, key string, r io.Reader, size int64, ct string) (Object, error)
    Open(ctx context.Context, key string) (io.ReadCloser, Object, error)
    Stat(ctx context.Context, key string) (Object, error)
    Delete(ctx context.Context, key string) error
    SignedGetURL(ctx context.Context, key string, ttl time.Duration, o SignedOpts) (string, error)
}
type Object struct{ Key, ETag, ContentType string; Size int64; ModTime time.Time }
type SignedOpts struct{ DownloadName string; Inline bool }
```

`media.LocalStore` uses temp-file + rename, key-shape validation, and HMAC-signed
`/media/{key}` URLs verified by the media handler; `media.S3Store` uses minio-go presigned
GETs with `response-content-disposition`. Keys are opaque (`storage-media.md` §1); user
filenames never become paths.

### 4.3 Queue

```go
type Queue interface {
    Insert(ctx context.Context, job Job) (string, error)
    InsertTx(ctx context.Context, tx *store.Tx, job Job) error   // transactional enqueue
    Start(ctx context.Context, kinds []Kind, h Handler) error
    Stats(ctx context.Context) (Stats, error)
}
type Job struct {
    Kind Kind; Payload json.RawMessage; Priority int
    RunAt time.Time; MaxAttempts int; UniqueKey string   // dedupe
}
type Handler interface{ Handle(ctx context.Context, j Job) error }
```

`jobs.RiverQueue` is primary (River `InsertTx`, `UniqueOpts`, periodic jobs).
`jobs.SQLQueue` is the fallback: `FOR UPDATE SKIP LOCKED` on `jobs`, `locked_by =
hostname:pid:rand`, stale-lock reaper, exponential backoff, unique `idempotency_key`. Both
pass one conformance suite (`jobs/jobs_test.go`). Kinds: `parse`, `archive`, `screenshot`,
`broken_check`, `duplicate_scan`, `backup`, `reminder`, `gc`, `purge_user`, `text_extract`.

### 4.4 Search

```go
type Search interface {
    Search(ctx context.Context, q Query, scope Scope, p Page, s Sort) (Result, error)
    Count(ctx context.Context, q Query, scope Scope) (int, error)
    Facets(ctx context.Context, q Query, scope Scope, opts FacetOpts) (Facets, error)
    Headline(ctx context.Context, q Query, ids []int64) (map[int64]Highlight, error)
    RecentRecord(ctx context.Context, tx *store.Tx, userID int64, q string, coll int64) error
}
```

`search.Postgres` compiles the AST to a `WHERE` fragment plus ordered args and never
accepts SQL text. `Scope` carries the accessible collection set, trash policy, and
`nested`; parsing happens in the HTTP layer so invalid queries fail before the DB.
`search.Meilisearch` is a stub returning `ErrUnsupported`.

### 4.5 Mailer, clock, fetcher

```go
type Mailer interface{ Send(ctx context.Context, m Message) error }
type Message struct{ To, Subject, Text, HTML string; Headers map[string]string }

type Clock interface {
    Now() time.Time
    NewTimer(d time.Duration) Timer   // tests never sleep
}
type Timer interface{ C() <-chan time.Time; Stop() bool }

type Fetcher interface {
    Fetch(ctx context.Context, req Request) (*Response, error)  // meta, archive, text
    Head(ctx context.Context, rawURL string) (Status, error)
}
type Request struct {
    URL string; Purpose Purpose     // meta|archive|screenshot|iframeable|favicon|broken|text
    MaxBytes, MaxRedirects int64
    Timeout time.Duration
}
```

`fetcher.Safe` is the only outbound path for user-supplied URLs and implements
`auth-security.md` §11: scheme allowlist, DNS resolution, reject
loopback/private/link-local/multicast/metadata, dial the resolved IP with the original
SNI/`Host`, re-check every redirect, cap bytes/time, strip credentials and cookies.
`Purpose` selects caps and user agent. Tests inject a fake resolver, so no real DNS.

### 4.6 Error taxonomy

```go
type Kind int
const (
    KindInternal Kind = iota; KindValidation; KindUnauthorized; KindForbidden
    KindNotFound; KindConflict; KindPayloadTooLarge; KindUnprocessable
    KindRateLimited; KindUnsupported; KindUnavailable
)
type Error struct {
    Kind    Kind
    Code    any            // string or int, emitted as `error`
    Message string         // client-safe
    Field   string         // validation
    Cause   error          // logged, never serialized
    RetryAfter time.Duration
}
```

| Kind | Constructor | HTTP | Wire `error` |
| --- | --- | --- | --- |
| Validation | `domain.Invalid("title", …)` | 400 | field name, else `"validation"` |
| Unauthorized | `domain.Unauth()` (adds `auth:false`) | 401 | `"unauthorized"` |
| Forbidden | `domain.Denied("csrf")` | 403 | `"csrf"` / `"forbidden"` |
| Not found (incl. inaccessible) | `domain.NotFound()` | 404 | `"not_found"` or `-1` |
| Conflict / too large / unprocessable | `Conflict`, `TooLarge`, `Semantic` | 409 / 413 / 422 | `conflict`, `file_size_limit`, `collection_cycle` |
| Limited / unsupported / unavailable | `Limited`, `Unsupported`, `Unavailable` | 429 / 501 / 503 | `rate_limit`, `not_implemented`, `unavailable` |
| Internal | `domain.Internal(err)` | 500 | `"internal"` |

Inaccessible resources are **not found**, never forbidden (`SPEC.md` §4.3). `Cause` is
logged with the request ID and never serialized; `errors.Is/As` work through the chain.

### 4.7 Transaction + outbox helper

```go
type Event struct {
    Aggregate string          // "raindrop:373777232"
    Kind      string          // created | updated | deleted | share_changed | …
    Payload   json.RawMessage
    Available time.Time
}

err := s.store.InTx(ctx, pgx.ReadCommitted, func(ctx context.Context, tx *store.Tx) error {
    row, err := tx.Q().CreateRaindrop(ctx, params)
    if err != nil { return store.Translate(err) }
    if err := s.tags.Set(ctx, tx, row.ID, tags); err != nil { return err }
    if err := s.counts.Adjust(ctx, tx, row.CollectionID, +1); err != nil { return err }
    if err := bumpLastAction(ctx, tx, row.OwnerID, row.CollectionID); err != nil { return err }
    tx.Emit(store.Event{Aggregate: fmt.Sprintf("raindrop:%d", row.ID), Kind: "created"})
    return nil
})
```

Dispatcher (one goroutine per process, multi-instance safe): `LISTEN boond_outbox` plus a
500 ms poll; claim ≤100 rows with
`UPDATE … WHERE id IN (SELECT id … FOR UPDATE SKIP LOCKED) RETURNING *`; enqueue derived
jobs using the outbox ID as `UniqueKey` (idempotent replay); on success set
`processed_at`; on failure bump `attempts`, set `last_error`, `available_at` with backoff,
dead-letter metric at 8. `boond reconcile` re-drives `processed_at IS NULL` rows older
than an hour. Invariants: outbox row and mutation commit together; the HTTP response never
waits for the dispatcher; `lastAction` is bumped in the mutation transaction.

## 5. HTTP layer

### 5.1 Middleware order

Outermost → innermost.

| # | Middleware | Why here |
| --- | --- | --- |
| 1 | `RequestID` + `RealIP` | Every log/metric needs the ID; trusted-proxy IP rewrite is next |
| 2 | `Recoverer` | Panics → 500 envelope + stack log, inside the request ID |
| 3 | `AccessLog` + `Metrics` + `Tracing` | One line and one span per request; needs the ID and final status |
| 4 | `SecurityHeaders` | HSTS (prod), `nosniff`, `Referrer-Policy`, `Permissions-Policy`; per-route CSP in handlers |
| 5 | `CORS` | Answers `OPTIONS` before auth/rate-limit work; must precede them |
| 6 | `BodyLimit` | `http.MaxBytesReader` from config; 413 before decode |
| 7 | `Auth` | Resolves the principal if credentials are present (never rejects); handlers/route groups require one via `RequireUser`. Bearer wins over cookie. |
| 8 | `CSRF` | Only unsafe methods **and** cookie principal; bearer skips |
| 9 | `RateLimit` | Keys by principal, else IP; needs auth; `OPTIONS`/health excluded |
| 10 | `RoutePattern` + handler | Pattern for logs/metrics; decode → validate → service → serialize |

Health, version, metrics, media, and public-page GETs run the reduced chain (1–6, no
session lookup) via `chi.Group`. Per-route timeouts: default 30 s, uploads 10 min, import
120 s, exports/backups 30 min streaming, async jobs unbounded. `ReadHeaderTimeout=10s`,
`IdleTimeout=120s`, `MaxHeaderBytes=64KiB`; no `WriteTimeout` (streaming), request context
via `BaseContext`.

### 5.2 Routing tree and traps

Handler groups expose `func(chi.Router)` mount functions (e.g. `d.H.AuthRoutes`); each
subgroup is registered once per alias mount.

```go
r := chi.NewRouter()
r.Use(d.Middleware.Core...)                    // 1–6

r.Group(func(pub chi.Router) {                 // anonymous surface, reduced chain
    pub.Use(d.Middleware.RateLimitIP)
    pub.Get("/healthz", d.H.Health);  pub.Get("/readyz", d.H.Ready)
    pub.Get("/version", d.H.Version); pub.Get("/favicon/{domain}", d.H.Favicon)
    pub.Get("/render/{encoded}", d.H.Render); pub.Handle("/media/*", d.H.Media)
    pub.Get("/sitemap.xml", d.H.Sitemap); pub.Get("/robots.txt", d.H.Robots)
    pub.Get("/render", d.H.Render); pub.Handle("/render/*", d.H.Render)
})

mountAPI := func(m chi.Router) {               // registered TWICE, never redirected
    m.Use(d.Middleware.Auth, d.Middleware.CSRF, d.Middleware.RateLimit) // Auth resolves optionally; RequireUser per route
    m.Route("/auth", d.H.AuthRoutes)
    m.Route("/user", d.H.UserRoutes)
    m.Get("/oauth/authorize", d.H.Authorize); m.Post("/oauth/authorize", d.H.AuthorizeDecision)
    m.Post("/oauth/access_token", d.H.Token); m.Route("/oauth", d.H.OAuthAppRoutes)
    m.Route("/collections", d.H.CollectionsRoutes); m.Route("/collection", d.H.CollectionRoutes)
    m.Route("/raindrops", d.H.RaindropsRoutes);     m.Route("/raindrop", d.H.RaindropRoutes)
    m.Route("/highlights", d.H.HighlightsRoutes)
    m.Route("/tags", d.H.TagsRoutes); m.Get("/tag", d.H.TagLegacy)
    m.Route("/filters", d.H.FiltersRoutes); m.Route("/import", d.H.ImportRoutes)
    m.Get("/backup", d.H.BackupGenerate); m.Get("/backups", d.H.Backups)
    m.Get("/backup/{id}.{format}", d.H.BackupDownload)
    m.Handle("/ai/*", d.H.AI)                  // fixed 501 body
}
r.Route("/v1", mountAPI)
r.Route("/rest", func(r chi.Router) { r.Route("/v1", mountAPI) })
r.Get("/oauth/authorize", d.H.Authorize); r.Post("/oauth/authorize", d.H.AuthorizeDecision)
r.Post("/oauth/access_token", d.H.Token)

for _, v2 := range []string{"/v2", "/rest/v2"} { // AI is absent, not stubbed as working
    r.Route(v2, func(v chi.Router) { v.Handle("/ai", d.H.AI); v.Handle("/ai/*", d.H.AI) })
}

r.Get("/{username}", d.H.PublicProfile)        // LAST; reserved names blocked
r.Get("/{username}/{slugID}", d.H.PublicCollection)
r.Get("/{username}/{slugID}/view/{params}", d.H.PublicCollectionView)
r.Get("/{username}/{slugID}/share", d.H.PublicEmbed)
r.Get("/{username}/{slugID}/feed", d.H.PublicFeed)
r.NotFound(d.H.NotFound); r.MethodNotAllowed(d.H.MethodNotAllowed)
```

| Trap | Why it bites | Treatment |
| --- | --- | --- |
| `/collections` vs `/collection/{id}`; `DELETE /collections` bulk | plural is bulk ops, singular is CRUD | separate trees; bulk handlers dispatch on body keys; no shared handler |
| `/collection/-99` (empty Trash) vs `GET /collection/{id}` | `-99` is DELETE-only; system IDs must 404 on GET | param is parsed as int64; GET rejects `id <= 0`; DELETE switches on `-99` |
| `/raindrops/{collectionId}` with `0`, `-1`, `-99` | sentinel IDs are valid; `/raindrops/links` and `/raindrops/recent/search` are static | static routes registered first; param parser accepts only int64, else 404 |
| `/raindrops/{collectionId}/export.{format}` | mixed literal+param segment, dotted | routing test asserts html/csv/txt/zip match and `exe` does not; fallback is `/export/{format}` plus dotted 404 |
| `/raindrop/file`, `/raindrop/preview/{id}` vs `/raindrop/{id}` | static must beat param or uploads hit CRUD | static sub-routes first; tests for both verbs |
| `/raindrop/{id}/highlights.txt`, `.csv`, `/cache`, `/file`, `/cover`, `/suggest` | suffixed sub-resources on a param resource | explicit static suffix routes (no regex suffix) |
| `/tags/recent` vs `/tags/{collectionId}`; `/raindrops/recent/search` | `recent` is not an ID | static routes first; non-numeric param → 404 |
| `/backup/{id}.{format}` vs `GET /backup` | generate vs download | bare route + `{id}.{format}` with `^[0-9a-f]{24}$` and format ∈ {html,csv,zip} |
| `/{username}` vs `/account`, `/my`, `/settings`, `/add`, `/join`, `/extension`, `/media`, `/oauth`, `/v1`, `/favicon`, `/render`, `/healthz`, `/readyz`, `/metrics`, `/version`, `/sitemap.xml` | catch-all swallows reserved paths | reserved prefixes registered first **and** reserved usernames rejected at signup/rename |
| `/{username}/{slug-or-id}` and `/view/{params}` | `slug-{id}`, pure id, pure slug all valid; params are `key=value&…` | parse trailing `-<digits>`, then digits, then slug; ambiguous slug → 404; unknown view keys ignored |
| Wildcard public subdomains | `alice.example.com` has no `/p/alice` prefix | `Host` switch before routing; API/app hosts always win; `/p/{username}/...` fallback always mounted |
| `/v2/*` unknown; `/v1/ai`, `/rest/v1/ai`, `/v2/ai`, `/rest/v2/ai` | must be envelope 404 / fixed 501, not HTML | `NotFound` emits JSON on API hosts; `/ai` and `/ai/*` mounted in both aliases plus both v2 trees; tests for all four prefix families |
| Trailing slash | `/raindrop/1/` should not 404 differently | strip one trailing slash for JSON routes before matching; never 301 (clients drop POST bodies) |

### 5.3 DTO and JSON rules

- Handlers decode into request structs in `httpapi/handlers/dto_*.go`, never into domain
  or DB types. Decode failures are `400 validation`; the JSON offset is logged only.
- **Never** call `DisallowUnknownFields()`. Unknown fields are ignored
  (`api-reference.md` §1). Nullable inputs are pointers: `null` clears, absent means "not
  provided".
- `error` is `any`; the only numeric value in v1 is `-1` (legacy not-found / no-file).
- Dual shapes are decoded explicitly, never via reflection:
  ```go
  type collectionRef struct {
      CollectionID *int64 `json:"collectionId"`
      Collection   *struct{ ID *int64 `json:"$id"` } `json:"collection"`
  }
  // resolve: CollectionID wins, else Collection.ID, else default (-1 for raindrops).
  ```
- Response writers replace hand-rolled envelopes: `Item`, `Items(+count)`, `Action(extra)`,
  `User`, `Fail(w, r, err)`. Top-level-shaped endpoints (`/user/stats`,
  `/filters/{id}`, `/tags/{id}`, `/backups`, `/raindrops/recent/search`,
  `/collection/{id}/lastAction`) use dedicated writers and are never normalized into `item`.
- IDs marshal as JSON numbers (`int64`), never strings or floats; `_id` is `int64` or
  `string` exactly as the wire requires.
- Timestamps use `domain.Time`:
  ```go
  func (t Time) MarshalJSON() ([]byte, error)  // t.UTC().Format("2006-01-02T15:04:05.000Z")
  func (t *Time) UnmarshalJSON(b []byte) error // RFC3339(Nano), unix s/ms, numeric string, YYYY-MM-DD
  ```
  `time.Time` is never marshaled directly; nullable timestamps (`proExpire`, `reminder`)
  are `*domain.Time`.
- `config` is `json.RawMessage` end-to-end with a recursive merge that preserves unknown
  keys and validates only known ones.
- Validation is hand-written per request (`Validate() error`) so each failure carries the
  legacy field name as `error` (`view`, `ids`, `title`, …); a tag-based validator cannot
  express that without the same custom work.

### 5.4 CORS and rate limiting

| CORS setting | Value |
| --- | --- |
| Origins | exact match against `BOOND_ALLOWED_ORIGINS` (app, API, public site, extension IDs); never `*` with credentials |
| Methods / headers | `GET, POST, PUT, PATCH, DELETE, OPTIONS`; `Authorization, Content-Type, Accept, Origin, X-Requested-With, If-None-Match, Range` |
| Exposed | `ETag, Content-Type, Content-Disposition, Content-Length, Accept-Ranges, Location, X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset, RateLimit-Remaining, RateLimit-Reset` |
| Preflight | `204`, `Access-Control-Max-Age: 600`, `Vary: Origin`; disallowed origins get no CORS headers but the request is still served |

Rate limiting is a per-process token bucket keyed by `user:<id>` for bearer (120/min),
`session:<user>` for cookies (600/min), and `ip:<addr>` for anonymous (120/min);
continuous refill, 5-minute eviction sweep, headers on every authenticated response
including errors, `Retry-After` on 429. `POST /raindrops` costs one token per request, not
per item. Login/TFA use narrower buckets in `auth` (20/5 min per IP, 10/15 min per
account). `OPTIONS` and health checks cost nothing. `ratelimit.Store` abstracts in-memory
(default) vs Redis (`BOOND_REDIS_URL`).

## 6. Milestones 0–8

The `Files` column is **new files / new Go packages** for that phase (estimates; tests and
fixtures included, generated code excluded).

| P | Scope & packages | Key deliverables | Exit criteria | Files / pkgs | Depends |
| --- | --- | --- | --- | --- | --- |
| **0** | `cmd`, `app`, `config`, `platform`, `store`, `httpapi`, `domain`, `buildinfo` | `go.mod`; config + validation; pgxpool; embedded goose `0001` (users, sessions, collections, raindrops, tags, outbox, files skeleton); slog JSON; request ID; error taxonomy; chi skeleton; `/healthz`, `/readyz`, `/version`; Dockerfile + Compose + `.env.example`; CI (lint, build, unit) | `boond migrate` on an empty DB; `boond serve` boots; `/healthz` 200; `/readyz` reports DB+storage; `go vet ./...` and `go test ./...` green; Compose smoke passes in CI; config table-driven tests cover §3.2 | 45 / 9 | — |
| **1** | `auth`, identity subset of `users`, `audit` | `0002` auth tables; signup/login/logout/lost/recover/confirm; Argon2id; sessions + fixation rotation; cookie attributes; TFA setup/enable/disable + challenge login; JWT handoff (`GET/POST /auth/jwt`); OAuth clients/codes/tokens/test tokens + consent page; CSRF; login/TFA limits; audit rows | Cookie and bearer resolve the same principal, bearer wins when both are sent; TFA challenge single-use; OAuth code+PKCE exchange and refresh rotation; `jti` replay rejected; log-redaction test proves no token/secret is logged | 55 / 7 | P0 |
| **2** | `collections`, `raindrops`, `tags`, `policy`, `httpapi/handlers` | Collections CRUD/tree/move/reorder/merge/clean/covers catalog; raindrops CRUD/batch(≤1000 atomic)/trash/restore/order/highlights/files-lite; tags rename/merge/delete/recent; counts + `user_stats`; `lastAction`+`version`; outbox dispatcher; `boond reconcile` | Client-shaped CRUD contract tests; counts and stats correct immediately after mutation (GET-after-PUT in one test); atomic batch rejects the whole request; trash/restore/permanent delete incl. collection cascade; policy matrix for owned/shared/public/unrelated; every 404-not-403 case asserted | 70 / 10 | P0, P1 |
| **3** | `search` (+ filters/recent handlers) | Lexer/parser/AST per `search.md` §3; SQL builder with placeholders; `sort=score`; escaped `ts_headline`; filters aggregate; duplicate-key normalizer + `duplicate_scan` job; recent searches; broken-link checker (basic); trigram/`ILIKE` fallback for short terms | `search.md` §12 acceptance table passes; fuzz proves the parser never emits SQL text or panics; 10k-item p95 < 250 ms and filters p95 < 400 ms on CI hardware; every operator in `SPEC.md` §11 has a test | 30 / 4 | P2 |
| **4** | `sharing`, `render`, public routes | Shares/invites/join/leave/role change; inherited-role CTE; public pages (profile, collection, `/view/`, embed, RSS, sitemap) with CSP/ETag; reader preview; consent/error HTML; private-field audit | Role matrix incl. nested inheritance and share removal; public HTML contains no email/collaborator/config/archive data (golden snapshot + deny-list test); RSS validates; `frame-ancestors` differs only for `/share` | 35 / 3 | P2 (P1 for sessions) |
| **5** | `media`, `imports`, `exports`, `backups`, `fetcher` | Local+S3 stores with signed URLs; `/media/*` with Range; uploads/covers/avatars/oauth icons with magic-byte + pixel guards; imports (Netscape/Pocket/CSV/TXT/JSON/ENEX) + zip-bomb guards; streaming exports (html/csv/txt/zip); user backups + retention; favicon cache | Multipart limits and error codes exactly as `api-reference.md` §7.9; renamed executables rejected; 300 MB streams with bounded memory; one fixture per import format plus malformed inputs; exports re-import cleanly; backup download owner-only; tampered signed URLs fail | 45 / 5 | P2 |
| **6** | `jobs`, `jobs/handlers`, `mail` | River wiring + SQL fallback passing one suite; parse/archive/screenshot/broken/duplicate/backup/reminder/gc/purge/text-extract handlers; scheduler (daily backup, nightly broken scan, GC); retry/backoff/unique jobs; cache status transitions; `boond worker --kinds` | Handler idempotency test (run twice → one effect); every `cache_status` in `storage-media.md` §5.2 exhaustively tested; worker-only process drains jobs while `serve` is stopped; queue depth/age metrics; permanent delete removes archive+file objects after commit | 35 / 3 | P2, P5 |
| **7** | client compatibility + `internal/conformance` | Base-URL/cookie/CORS knobs exercised from a real origin; recorded client journeys replayed via `httptest` + golden JSON; alias parity (`/v1` ≡ `/rest/v1` byte-for-byte); header/cookie assertions; documented client patch list | `SPEC.md` §17 items 1–5 pass against recorded journeys for web, extension, desktop JWT handoff, and Android native login; alias diff empty for every endpoint; cookie/CSRF matrix matches `auth-security.md` §10 | 20 / 2 | P1–P6 |
| **8** | hardening + release | SSRF/CSRF/XSS/IDOR/zip-bomb/upload suites; k6 load at 10k and 100k items; OTel spans; SBOM + signed images; backup/restore drill; N-1→N upgrade test; docs (`docs/deploy.md`, `docs/upgrades.md`, release notes); `open-questions.md` resolutions | `SPEC.md` §17 checklist complete; security suites green; `search.md` p95 targets met on 2 vCPU; restore drill RTO < 30 min recorded; clean-host Compose smoke passes; no `TODO` in shipped paths | 25 / 2 | P0–P7 |

Ordering rationale: P1 before P2 because authorization and audit gate every mutation; P3
before P4 because public pages reuse search/filter scope; P5 before P6 because handlers
need storage; P7 is late but its fixtures are captured from P2 onward (recorded client
traces go to `internal/conformance/testdata` as they are found), so P7 is assembly, not
research. Phase totals: **~360 files across P0–P8**, counting tests, golden fixtures,
templates, CI/Compose files and docs scripts; the package tree in §1.2 is ≈245 Go files at
P5 and ≈295 at P8.

## 7. Testing, CI, and operations

### 7.1 Test layers and per-phase gates

| Layer | Tooling | From |
| --- | --- | --- |
| Unit (pure) | `go test`, table-driven, fakes for `Clock`/`Fetcher`/`Mailer`/`BlobStore` | P0 |
| Store/integration | `testcontainers-go` Postgres 16, real migrations, `-p 1` where schemas are shared | P0 |
| HTTP contract | `httptest` + golden JSON per endpoint; alias parity; envelope/error codes | P1 |
| Authorization | matrix tests (actor × resource × action) + policy fuzz | P2 |
| Search | grammar goldens, parser fuzz, `EXPLAIN` snapshots, 10k-seed benchmarks | P3 |
| Security | SSRF table, CSRF matrix, XSS payloads through public pages/reader, IDOR sweep, zip bombs, polyglot uploads | P4 (incremental), P8 (full) |
| Jobs | idempotency (run twice), retry classification, stale-lock recovery, outbox replay | P6 |
| Conformance / load | recorded journeys, cookie/CORS/header assertions, k6 thresholds in code | P7 / P8 |

Minimum per phase: `go test -race ./...` green, ≥70% coverage on non-generated packages
(50% at P0), zero lint findings, `sqlc diff` clean, `goose validate` clean, plus that
phase's gate tests. Local integration tests skip without `BOOND_TEST_DATABASE_URL` or
Docker (A4); CI always runs them.

### 7.2 CI pipeline

| Job | Command | Notes |
| --- | --- | --- |
| `lint` | `golangci-lint run ./...`, `gofumpt -l`, `go vet ./...` | `depguard` rules from §1.3 |
| `sqlc` | `sqlc generate && git diff --exit-code internal/store/sqlc` | generated drift |
| `migrate` | `goose … validate`, `boond migrate` on empty DB, then again (idempotent) | down migrations where present |
| `unit` | `go test -race -count=1 ./...` | DB packages skip without a DB |
| `integration` | `go test -race -tags=integration ./...` with testcontainers | Postgres 16 + MinIO containers |
| `contract` | `go test ./internal/httpapi/... -run Contract` | goldens, alias parity |
| `security` | targeted suites + `govulncheck ./...` | `govulncheck` from P0; suites from P4 |
| `build` | `CGO_ENABLED=0 GOOS=linux GOARCH=amd64,arm64 go build ./cmd/boond` | release flags |
| `docker` | build image, `docker compose up -d --wait`, smoke script, `down -v` | the only pre-release Compose run |
| `release` (tags) | SBOM (`syft`), `cosign` sign, multi-arch push, changelog | P8 |

`setup-go` with module cache; tool versions pinned; PR workflows hold no secrets; only
`unreachable` `govulncheck` findings may be waived with a linked issue; superseded branch
runs are cancelled.

### 7.3 Migrations

- `internal/store/migrations/NNNN_slug.sql`, goose `Up`/`Down` blocks, embedded with
  `//go:embed`.
- Forward-only in production; `Down` only for genuinely reversible object drops, tested.
  Data-destructive downs are not provided.
- `CREATE INDEX CONCURRENTLY` requires `-- +goose NO TRANSACTION`; every such migration is
  reviewed for lock level and paired with `StatementBegin`.
- Expand/contract for live upgrades: add nullable column → backfill job → switch reads →
  drop old column in a later release; never `ACCESS EXCLUSIVE` rewrite a large table.
- At boot the binary compares `goose_db_version` with its embedded max: DB newer than
  binary → 503 with a clear message; DB older → refuse unless `MIGRATE_ON_START=true`.
- `boond migrate --dry-run` lists pending migrations; `boond doctor` prints versions.
  River's schema is migrated by `rivermigrate` inside `boond migrate`, after goose, under
  `pg_advisory_lock(0x626f6f6e64)`.

### 7.4 Docker and Compose

- Multi-stage `golang:1.27.0` → `gcr.io/distroless/static-debian12:nonroot` (CA certs,
  tzdata, no shell), `USER 65532:65532`, read-only rootfs, only `/data` writable,
  `tmpfs /tmp`.
- Healthcheck uses the binary (distroless has no curl):
  `HEALTHCHECK CMD ["/boond","healthcheck","--url=http://127.0.0.1:8080/healthz"]`.
- `compose.yaml`: `boond` (depends on healthy postgres), `postgres:16-alpine` with `pgdata`
  volume and tuned `shared_buffers`/`max_connections`, profiles `s3` (MinIO + bucket init),
  `tls` (Caddy), `render` (chromedp sidecar). `.env.example` mirrors §3.2.
- A one-shot `boond migrate` service (`restart: "no"`, `service_completed_successfully`)
  runs before `boond` starts.
- Graceful shutdown: SIGTERM → stop accepting, drain 20 s, finish or release the in-flight
  job, close the pool.
- Images: `ghcr.io/boond-dev/server:{version,latest}`, multi-arch, non-root, OCI labels,
  SBOM attached.

### 7.5 Backup, restore, upgrades

| Item | Policy |
| --- | --- |
| Postgres | Nightly `pg_dump -Fc` (or WAL archiving for PITR); 14 daily + 8 weekly; storage-encrypted |
| Object storage | Nightly sync/versioning (or `restic` for local disk) |
| Config/secrets | Secret manager; `.env` excluded from git; `boond doctor` output archived per release |
| Restore drill | Quarterly into a scratch host: restore dump + bucket, `boond migrate`, `boond doctor`, smoke suite; record RTO/RPO |
| Verification | `boond reconcile --all --dry-run` and `boond admin verify-objects` after restore |

In-product user backups are separate: `backups` rows + artifacts, 30 retained, generated
by a job, emailed, downloadable owner-only (`api-reference.md` §11).

Upgrades: semver `0.MINOR.PATCH` until 1.0. Procedure: read notes → snapshot DB + bucket →
`boond migrate --dry-run` → deploy with `MIGRATE_ON_START=false` → run `boond migrate` →
roll pods → `/readyz`. Rollback is restore-from-snapshot, because migrations are
forward-only; release notes state the oldest readable schema version. Wire compatibility
never breaks in a minor release. Support window: N-1 minor.

## 8. Risks, first ten commits, open decisions

### 8.1 Risk register

| # | Risk | L | I | Mitigation | Early signal |
| --- | --- | --- | --- | --- | --- |
| R1 | River v0 API churn | M | M | Pin version; `Queue` interface; SQL fallback passes the same suite; River only in `jobs/river.go` | Renovate PR needs changes outside `river.go` |
| R2 | Wire-shape drift vs real clients | H | H | Fixtures captured from P2; golden HTTP tests; alias parity; P7 conformance; never "clean up" envelopes | Contract diff on a recorded journey |
| R3 | Permission bugs / IDOR | M | H | One policy package + SQL predicate; per-endpoint matrix; 404-not-403 sweep; policy fuzz | A handler doing its own `owner_id` check in review |
| R4 | Count/stat drift after bulk ops | H | M | In-tx deltas for single rows, recompute for bulk, `stats_dirty` + nightly reconcile, drift metric | `boond_stats_drift_total` > 0 |
| R5 | Outbox/job duplication or loss | M | M | Transactional emit; outbox ID as unique job key; idempotent handlers; replay command | Duplicate side effects in integration tests |
| R6 | Search latency/quality at 100k items | M | M | FTS + trigram indexes; statement timeout; facet cache; external adapter stub; benchmark gate | p95 regression in the bench job |
| R7 | Operator cookie/CORS misconfiguration | H | M | Mode presets, strict validation, `boond doctor`, deploy doc with three canonical topologies | Login loops or `auth:false` with a valid token |
| R8 | SSRF bypass (DNS rebinding, redirects, metadata IP) | M | H | Single `SafeFetcher`, IP pinning, per-redirect recheck, private-range tests, warning flag | Any `http.Get` outside `fetcher` |
| R9 | Upload/image/zip bombs | M | M | Sniff + decode-config pixel caps, temp-file streaming, entry/size caps, timeouts, `MaxBytesReader` | Memory spikes in upload tests |
| R10 | Session-table write amplification | M | L | Idle refresh ≤ once/hour, `last_seen_at` only, purge job, expiry index | Table growth vs user count |
| R11 | Windows dev vs Linux prod (paths, signals), no local Docker (A4) | M | L | No cgo, `filepath` only, Linux CI, container smoke; CI authoritative | CI-only failures; integration tests unrun > 1 week |
| R12 | Scope creep (AI, billing, cloud backups) | M | M | 501 handlers + config flags enforce non-goals; review checklist | New package importing an LLM client |
| R13 | Unknown legacy quirks | M | H | `open-questions.md`; probe a real account when available; compatibility code isolated in handlers/serializers | Repeated "client shows blank" reports |

### 8.2 First ten commits

Each commit builds, passes `go test ./...`, and leaves `main` runnable (≈0.5–2 days each).

| # | Commit | Contents | Done when |
| --- | --- | --- | --- |
| C1 | `chore: bootstrap module and build info` | `go.mod`/`go.sum`, `.gitignore` additions, `.editorconfig`, `Makefile`, `cmd/boond/main.go` + `version`, `internal/buildinfo`, `tools.go` | `go build ./...`; `boond version` prints injected values |
| C2 | `feat(config): env loader, defaults, validation` | `internal/config/*`, `.env.example`, table-driven tests, redaction | every §3.2 variable parsed; invalid combos aggregate into one error |
| C3 | `feat(store): pgx pool, goose, initial schema` | `internal/store/*`, `0001_init.sql`, embedded migrations, `boond migrate`, `boond doctor` (DB only) | `migrate` twice is a no-op; `doctor` reports schema version |
| C4 | `feat(platform): logging, clock, metrics, error taxonomy` | `platform/*`, `domain/errors.go`, `domain/time.go`, request-scoped logger | error→HTTP mapping tested; timestamps round-trip |
| C5 | `feat(httpapi): router, middleware, envelopes, health` | `httpapi/*`, `/healthz`, `/readyz`, `/version`, alias mounts, 404/405/501, router trap tests | one test per trap row in §5.2; alias parity skeleton green |
| C6 | `feat(auth): sessions and password auth` | sessions, password, login/signup, identity subset of `users`, principal middleware, audit | login/logout/signup cookie flow; fixation rotation; bearer-vs-cookie precedence |
| C7 | `feat(auth): TFA, JWT handoff, CSRF, rate limits` | TOTP, challenge, JWT, CSRF, rate limit, `0002` auth tables | TFA challenge + replay tests; CSRF matrix; login limits |
| C8 | `feat(auth): OAuth server and client management` | OAuth clients/codes/tokens, consent page, `/oauth/*` + aliases | code exchange, PKCE, refresh rotation, test token, revoke; consent never auto-approves |
| C9 | `feat(collections): tree, CRUD, policy, lastAction` | `policy/*`, `collections/*`, collection handlers | role matrix; move/reorder/cycle; `lastAction`/`version`; 404 policy |
| C10 | `feat(raindrops): CRUD, batch, trash, counts, outbox` | raindrops create/update/delete/trash/batch/order/serialize, tags subset, outbox dispatcher, `reconcile` | atomic 1000-item batch; trash/restore/permanent; counts+stats in-tx; one outbox event per mutation |

P2 exit criteria are the next gate after C10; P3 starts only when they pass.

### 8.3 Open decisions to confirm

1. Module path (A1) — confirm the GitHub org before C1; renames are cheap now.
2. Public-page host strategy (A9) — wildcard DNS in the reference deployment, or path
   fallback everywhere? Affects P4 and the deploy docs.
3. `/render/...` encoding (A8) — accept the existing percent-encoded path and a
   `?url=` query; base64url is optional and only matters for patched clients in P7.
4. River acceptance (A7) — if rejected, P6 starts from the SQL queue; the interface holds.
5. `MIGRATE_ON_START` default for single-user deployments (security review, P8), and
   whether the optional Redis limiter ships in v1 or stays build-tagged.




