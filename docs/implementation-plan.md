# Implementation plan

**Status:** implementation-ready draft
**Audience:** the engineers who will write the Boond server
**Normative parents:** [`../SPEC.md`](../SPEC.md), [`data-model.md`](data-model.md),
[`api-reference.md`](api-reference.md), [`architecture.md`](architecture.md),
[`auth-security.md`](auth-security.md). Where this chapter conflicts with `SPEC.md`, the
spec wins and this chapter is a bug.

This chapter decides *how* Boond is built: module layout, libraries, configuration,
interfaces, HTTP plumbing, milestone order, quality gates, and risks. It contains
interface sketches and DDL deltas only. It is not production code.

## 0. Assumptions and conventions

Assumptions are numbered so review comments can target them.

| # | Assumption | Consequence if wrong |
| --- | --- | --- |
| A1 | Module path is `github.com/driftywinds/boond`, matching the `origin` remote in `PROGRESS.md` | One-line change in `go.mod` plus import rewrite (`go mod edit -module`) |
| A2 | Supported Go is **1.27.0** (verified: `go version go1.27.0 windows/amd64`); production target `linux/amd64` and `linux/arm64` | Bump `go` directive; CI matrix |
| A3 | PostgreSQL **16** is the only required datastore; Redis stays optional | Search/rate-limit adapters already isolate it |
| A4 | Docker and `psql` are **not installed** on the primary dev host (verified). Container-dependent gates therefore run in CI, and `make test-integration` is opt-in locally | Local dev needs a remote Postgres URL or Docker install |
| A5 | `BOOND_MODE` (`dev`/`prod`/`single-user`) is a Boond addition; the spec does not define modes | Validation defaults only; no wire impact |
| A6 | `data-model.md` is missing four tables the auth chapter needs (`tfa_challenges`, `jwt_replay`, `rate_limit_buckets`, `stats_dirty`); they are added in migration `0002` | Auth flows cannot be implemented without them |
| A7 | River is acceptable at v0.x behind a `Queue` interface, with a 300-line SQL fallback | Swap the adapter; nothing else changes |
| A8 | `/render/{encodedURL}` uses base64url so the value never contains `/`; raw path forms are rejected | Patched clients must encode; documented in release notes |
| A9 | Public-page wildcard subdomains are resolved by `Host` before routing; path fallback `/p/{username}/...` is always registered | Single-host deployments use the path form |
| A10 | Generated code (`internal/store/sqlc`) is not hand-edited and is excluded from coverage and lint | `sqlc diff` in CI catches drift |
| A11 | Library versions below were resolved from `proxy.golang.org` on 2026-11-29; pin exactly in `go.mod`/`go.sum` at bootstrap | Re-resolve at bootstrap; treat versions as indicative |
| A12 | Only the five chapters listed above are normative for this plan; `testing.md` and `open-questions.md` referenced by `docs/README.md` do not exist yet | Their content is folded into §7 and §8 here |

Conventions: `P0`…`P8` are phases; `C1`…`C10` are the first ten commits; file counts are
estimates with ±20% tolerance and exclude generated `*.sql.go`.

---

## 1. Module, Go version, package tree, ownership

### 1.1 Module and toolchain

```
module github.com/driftywinds/boond

go 1.27.0          // patch-pinned; no `toolchain` line (the go line is authoritative)
```

- `CGO_ENABLED=0` everywhere. No cgo dependency: `pgx` is pure Go, image codecs are
  pure Go, and this keeps `scratch`/distroless images and cross-compilation trivial.
- Build metadata is injected, never read from VCS at runtime:
  `-ldflags "-s -w -X github.com/driftywinds/boond/internal/buildinfo.Version=… -X …Commit=… -X …Date=…"`.
- `GOFLAGS=-mod=readonly` in CI; `go work` is not used (single module, vendoring
  unnecessary; `go mod download` is cached in CI).
- One binary, `boond`, subcommands: `serve`, `worker`, `migrate`, `doctor`,
  `reconcile`, `admin`, `healthcheck`, `version`. `serve` and `worker` share all wiring
  code in `internal/app`; the only difference is which subsystems start.

### 1.2 Package tree

Counts are new `.go` files per package at the end of P2 unless noted.

```
cmd/boond/                         4   main.go, serve.go, worker.go, ops.go (migrate|doctor|reconcile|admin|healthcheck|version)
internal/app/                     5   wire.go, serve.go, worker.go, shutdown.go, deps.go        # composition root, no business logic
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
internal/mail/                    7   mailer.go, smtp.go, noop.go, templates.go, templates/*.gohtml (4), mail_test.go
internal/render/                 10   render.go, public.go, rss.go, reader.go, consent.go, error.go, sitemap.go, templates/*.gohtml (3)
internal/httpapi/                14   router.go, mounts.go, respond.go, decode.go, params.go, errors.go, middleware.go, cors.go, ratelimit.go, authmw.go, csrfmw.go, bodylimit.go, requestid.go, router_test.go
internal/httpapi/handlers/       26   auth.go, user.go, oauth.go, collections.go, sharing.go, raindrops.go, tags.go, filters.go, imports.go, exports.go, backups.go, files.go, cache.go, media.go, service.go, ai.go, covers.go, suggest.go, recent.go, public.go, dto_user.go, dto_collection.go, dto_raindrop.go, dto_common.go, handlers_test.go, fakes_test.go
internal/testutil/                6   pg.go (testcontainers), fixtures.go, golden.go, clock.go, httptest.go, mailer.go
```

Totals at P5: **~37 packages, ~250 hand-written Go files** plus 7 templates. P6–P8 add
~40 more (job handlers, conformance harness, security and load suites, docs scripts),
landing near **300**. `sqlc.yaml` lives at the repo root and points at
`internal/store/queries` → `internal/store/sqlc`.

### 1.3 Dependency direction

```
cmd/boond ──► internal/app ──► httpapi ──► (services) ──► policy/store/domain/platform
                  │                │
                  │                └──► render, exports, imports, backups, media, fetcher, mail, jobs
                  └──► jobs ──► (services) + media + mail + fetcher
Legend: A ──► B means A may import B. Nothing imports upward.
```

| Rule | Enforced by |
| --- | --- |
| `internal/httpapi` never imports `pgx`, `sqlc`, or `store/sqlc` | `depguard` deny list |
| services (`auth`, `users`, `collections`, `sharing`, `raindrops`, `tags`) never import `httpapi`, `render`, or `jobs` | `depguard` |
| `render` and `jobs` call service methods, never `store` directly, except `jobs` reading `outbox` | review + `depguard` (`render` denies `store`) |
| `store` imports only `domain`, `platform`, `pgx`, generated `sqlc` | `depguard` |
| `domain`/`platform` import stdlib only (+ `pgx` types in `domain/ids.go` only if needed; prefer none) | `depguard` |
| No package-level mutable state except registries in `platform` | review; `-race` tests |
| One composition root (`internal/app`); handlers receive interfaces or concrete services, never build them | review |

Why no interface per service: services are concrete, testable through their public
methods with a real Postgres (testcontainers) or fakes only at external boundaries
(`BlobStore`, `Queue`, `Mailer`, `Clock`, `Fetcher`, `Search`). Interface-per-service
would add ~40 files and no test value.

### 1.4 Table ownership

Every table has exactly one writing package. Reads may cross packages through services
only, never through raw SQL from another package.

| Package | Tables written | Tables read |
| --- | --- | --- |
| `store` | DDL only (`migrations/`), `goose_db_version` | all (health, migrate) |
| `auth` | `sessions`, `user_totp`, `user_recovery_codes`, `tfa_challenges*`, `email_tokens`, `oauth_clients`, `oauth_tokens`, `oauth_codes`, `jwt_replay*`, `rate_limit_buckets*` | `users` |
| `users` | `users`, `user_groups`, `group_collections`, `user_stats`, `devices`, `user_connections` | `files` (usage), `collections` |
| `collections` | `collections` | `raindrops` (counts), `collection_shares` |
| `sharing` | `collection_shares`, `collection_invites` | `collections`, `users` |
| `raindrops` | `raindrops`, `highlights`, `archives` | `collections`, `tags`, `files` |
| `tags` | `tags`, `raindrop_tags` | `raindrops` |
| `search` | `recent_searches` | `raindrops`, `tags`, `highlights` (FTS read-only) |
| `media` | `files` | `raindrops`, `collections`, `users` (reference checks) |
| `backups` | `backups`, `backup_artifacts` | `raindrops`, `collections`, `tags`, `highlights` |
| `jobs` | `outbox`, `jobs` (fallback only), River's `river_*` (via its migrator) | `raindrops`, `collections`, `backups` |
| `audit` | `audit_log` | — |
| `imports`, `exports`, `render`, `fetcher`, `mail` | none | via services |
| `policy` | none | CTE queries via `store` |

### 1.5 Schema deltas required by the auth chapter (A6)

`data-model.md` is authoritative for existing tables. These additions are required and
land in migration `0002`:

| Table | Columns (minimum) | Reason |
| --- | --- | --- |
| `tfa_challenges` | `id uuid pk`, `user_id`, `token_hash bytea unique`, `expires_at`, `attempts int`, `used_at`, `created_at` | `auth-security.md` §6.2 requires a challenge row; `SPEC.md` §5.5 needs `DELETE /auth/tfa/{challenge}` |
| `jwt_replay` | `jti text pk`, `user_id`, `expires_at` | `auth-security.md` §9 single-use handoff |
| `rate_limit_buckets` | `bucket_key text pk`, `tokens numeric`, `reset_at`, `updated_at` | optional multi-instance limiter; default is in-process |
| `stats_dirty` | `user_id`, `collection_id`, `marked_at`, `reason` | `architecture.md` §7 reconcile path |
| `oauth_tokens.test_token_enc bytea` | column add | test tokens must be re-displayable (`data-model.md` §7 note) |
| `idempotency_keys` | `key text pk`, `user_id`, `method`, `path`, `response jsonb`, `expires_at` | P8 only; makes retried destructive `DELETE`s safe |

---

## 2. Library choices

Versions are from A11; pin them in `go.mod` and record the upgrade policy in
`docs/release.md` (P8).

| Concern | Choice (version) | Why | Alternatives considered |
| --- | --- | --- | --- |
| Router | `go-chi/chi/v5` v5.5.0 | `net/http` compatible, `Route` mount tree, per-route middleware, regexp/mixed segments, tiny API; no reflection | stdlib `ServeMux` (no per-group middleware, weak params), `gorilla/mux` (maintenance), `httprouter` (panic-on-conflict, no middleware) |
| DB driver | `jackc/pgx/v5` v5.13.0 + `pgxpool` | Native protocol, `COPY`, `LISTEN/NOTIFY`, typed arrays/JSONB, `pgx.Tx` control, best `numeric`/`timestamptz` mapping | `database/sql`+`lib/pq` (no arrays/COPY, slower), `bun`/`ent` (heavy ORM, hides SQL) |
| Queries | `sqlc` v1.31.1 (`pgx/v5` engine) | Compile-time-checked SQL, no reflection, explicit projections, easy `EXPLAIN` review; generated code is boring | `sqlx` (unchecked strings), `squirrel` (builder drift), hand-written scanning (slow to write) |
| Migrations | `pressly/goose/v3` v3.30.2 (embedded) | `//go:embed`, `NO TRANSACTION` for `CONCURRENTLY`, version table, `goose validate`, no CLI requirement at runtime | `golang-migrate` (CLI-first, weaker embed story), Atlas (external service), hand-rolled |
| Job queue | `riverqueue/river` v0.51.2 + `riverpgxv5` | Postgres-native (`SKIP LOCKED`), transactional enqueue via `InsertTx`, retries/backoff, unique jobs, periodic jobs, no Redis | `asynq` (Redis required), `gocraft/work` (Redis), custom table only (kept as fallback) |
| Logging | stdlib `log/slog` | Structured JSON, `With` context, no dependency, `slog.HandlerOptions` levels; `ReplaceAttr` redaction | `zap`/`zerolog` (faster but another API; `slog` is fast enough at these volumes) |
| Sessions | **custom** `internal/auth/sessions.go` + `middleware` | Requirements are DB-specific: SHA-256 token hash lookup, idle refresh at most hourly, revoke-all, bearer in the same principal resolver, session fixation rotation. `scs` would add a second store abstraction and its own cookie lifecycle | `alexedwards/scs/v2` v2.9.0 (fine library, wrong fit: no per-user revoke query, renew semantics duplicated) |
| Password hashing | `golang.org/x/crypto/argon2` v0.59.0 | Argon2id with the exact §5.4 parameters; `subtle.ConstantTimeCompare`; rehash-on-login | bcrypt (allowed fallback but weaker memory hardness), stdlib (none) |
| JWT | `golang-jwt/jwt/v5` v5.3.1 | Handoff JWT only: `EdDSA` (Ed25519) with HS256 fallback, `aud`/`jti` validation | `lestrrat-go/jwx` (larger), hand-rolled Ed25519 (error-prone) |
| TOTP | `pquerna/otp` v1.5.0 | RFC 6238, ±1 step validation, `otpauth://` URL builder | hand-rolled HMAC (fine but test burden), `boombuler/barcode` only |
| QR codes | `skip2/go-qrcode` (pin at bootstrap) | PNG data URI for `GET /user/tfa` | `boombuler/barcode` |
| Images | `disintegration/imaging` v1.6.2 + `golang.org/x/image` v0.48.0 | Decode config first (pixel guard), auto-orient, resize/crop, WebP decode; pure Go | `bild` (fewer ops), ImageMagick (cgo, ops), `govips` (cgo) |
| HTML parsing | `golang.org/x/net/html` + `go-shiori/go-readability` v0.0.0-20251205110129 | Reader extraction and meta/OG parsing; `x/net/html` is the tokenizer used by sanitizers | `PuerkitoBio/goquery` (jQuery layer, extra dep) |
| HTML sanitizing | `microcosm-cc/bluemonday` v1.0.27 | Allowlist policies for article HTML and public pages; battle-tested | hand-rolled allowlist (XSS risk) |
| Object storage | `minio/minio-go/v7` v7.4.1 + local disk store | One client for AWS S3, MinIO, R2, B2, Spaces; presigned URLs; `PutObject` streaming | `aws-sdk-go-v2` (large surface, S3-only ergonomics), `go-cloud` (abstraction churn) |
| Metrics | `prometheus/client_golang` v1.25.0 | `/metrics`, histograms, `promhttp`; no agent required | OTel metrics only (extra pipeline for little gain) |
| Tracing | `go.opentelemetry.io/otel` v1.47.0 (+ `otlptracehttp`) | Optional OTLP export, W3C propagation; no-op by default | OpenTracing (dead), vendor agents |
| ULID/ObjectIds | `oklog/ulid/v2` v2.1.2, `google/uuid` v1.6.0 | 24-hex IDs are generated by truncating 12 random bytes (`hex`), not UUIDs; ULIDs for sortable internal keys (files) | Mongo driver (wrong DB) |
| RSS | `gorilla/feeds` v1.2.0 | Correct RSS 2.0 with `pubDate`/guid; small | hand-written XML (fine but tests) |
| Screenshots | `chromedp/chromedp` v0.24.0 **optional build path** | Headless capture only when `BOOND_SCREENSHOTS=chromedp`; keeps core binary small | external renderer (`BOOND_RENDER_URL`) is the default |
| Redis (optional) | `redis/go-redis/v9` v9.24.1 behind build tag `redis` | Multi-instance rate limits/cache only; never correctness | none (Postgres counters suffice) |
| Testing | `stretchr/testify` v1.12.1, `testcontainers/testcontainers-go` v0.45.0 | Assertions + throwaway Postgres 16 for integration tests | stdlib `testing` only (verbose), dockertest (older) |
| Lint | `golangci-lint/v2` v2.15.0 (CI tool) | `govet`, `staticcheck`, `errcheck`, `depguard`, `gosec`, `revive`, `bodyclose` | `go vet` only (misses error handling) |

Deliberately **not** used: an ORM, a DI framework (explicit wiring is ~150 lines), an
API-generation framework (hand-written DTOs match legacy quirks better), a validation
tag library (field-level `error` codes must be exact, see §5.4), and any LLM/embedding
client.

---

## 3. Configuration

### 3.1 Model

```go
// internal/config (sketch)
type Config struct {
    Mode        Mode            // dev | prod | single-user
    Listen      string
    PublicURL   *url.URL
    APIURL      *url.URL
    AppURL      *url.URL
    MediaURL    *url.URL
    PageDomain  string          // BOOND_PUBLIC_PAGE_DOMAIN, no scheme
    Cookie      CookieConfig    // Name, Domain, Secure, SameSite, IdleTTL, AbsoluteTTL
    Origins     []Origin        // parsed allowlist incl. extension IDs
    Proxies     []*net.IPNet
    DB          DBConfig        // URL, MaxConns, MinConns, StatementTimeout
    Secrets     Secrets         // Session []byte, Encryption [32]byte, JWT (ed25519.PrivateKey | []byte)
    Storage     StorageConfig   // Backend, Path, S3{…}, CDNURL, SignTTL
    Limits      Limits          // Upload, Import, ImagePixels, Archive, Export, BackupRetention
    Mail        MailConfig      // Addr, User, Pass, From, Mode(log|smtp)
    Jobs        JobsConfig      // Concurrency, Kinds, River schema
    Search      SearchConfig    // postgres (default) | meilisearch
    Fetch       FetchConfig     // AllowPrivate, UA, Timeouts
    Observ      ObservConfig    // LogLevel/Format, MetricsListen/Token, OTLP
    Features    Features        // Signup open|closed, Screenshots, Recaptcha, MigrateOnStart
    Bootstrap   Bootstrap       // Email, Password
}
```

Precedence: **environment > optional dotenv file (`BOOND_CONFIG_FILE`) > defaults**.
Unknown `BOOND_*` variables are logged at `warn` (`config.unknown_env`) but not fatal.
`_FILE` variants win over the plain variable for every secret (`BOOND_SESSION_SECRET_FILE`
etc.), which is how Docker/K8s secrets are mounted.

### 3.2 Environment variables

| Variable | Default | Notes / validation |
| --- | --- | --- |
| `BOOND_MODE` | `prod` | `dev`, `prod`, `single-user`; unknown → error |
| `BOOND_LISTEN` | `:8080` | `host:port` |
| `BOOND_PUBLIC_URL` | — | **required**, absolute http(s), no path/query |
| `BOOND_API_URL` | = public URL | absolute http(s) |
| `BOOND_APP_URL` | = public URL | absolute http(s) |
| `BOOND_MEDIA_URL` | `${PUBLIC_URL}/media` | absolute http(s); may be a CDN |
| `BOOND_PUBLIC_PAGE_DOMAIN` | = host of public URL | hostname only; wildcard DNS optional |
| `BOOND_COOKIE_DOMAIN` | empty (host-only) | must start with `.`, must suffix the API/app host |
| `BOOND_COOKIE_NAME` | `boond_session` | `^[A-Za-z0-9_]{1,40}$` |
| `BOOND_COOKIE_SECURE` | `auto` | `auto` ⇒ true except `dev` + http URL |
| `BOOND_ALLOWED_ORIGINS` | empty | CSV of exact origins; `chrome-extension://<id>` etc.; `*` rejected when credentials are on |
| `BOOND_TRUSTED_PROXIES` | empty | CSV of CIDRs; empty means ignore `X-Forwarded-*` |
| `BOOND_DATABASE_URL` | — | **required**, `postgres://` with `sslmode`; parsed and pinged at boot |
| `BOOND_DB_MAX_CONNS` / `_MIN_CONNS` | `20` / `2` | 1–500; min ≤ max |
| `BOOND_DB_STATEMENT_TIMEOUT` | `5s` | applied via `pgx.RuntimeParams`, 0 disables |
| `BOOND_SESSION_SECRET` | — | **required**, ≥32 bytes; signs CSRF/state/challenge tokens |
| `BOOND_ENCRYPTION_KEY` | — | **required**, base64 of exactly 32 bytes (AES-256-GCM) |
| `BOOND_JWT_KEY` | — | **required**, Ed25519 seed (base64) or ≥32-byte HMAC secret |
| `BOOND_SESSION_IDLE` / `_ABSOLUTE` | `720h` / `4320h` | idle ≤ absolute |
| `BOOND_STORAGE_BACKEND` | `local` | `local` \| `s3` |
| `BOOND_STORAGE_PATH` | `./data/media` | must be creatable and writable |
| `BOOND_S3_ENDPOINT` / `_BUCKET` / `_REGION` / `_ACCESS_KEY` / `_SECRET_KEY` / `_PATH_STYLE` | — / — / `us-east-1` / — / — / `true` | required when backend=s3; bucket probed at boot unless `BOOND_STARTUP_STRICT=false` |
| `BOOND_CDN_URL` | empty | if set, `SignedURL` returns CDN + path only when public |
| `BOOND_MEDIA_SIGN_TTL` | `10m` | 1m–1h |
| `BOOND_MAX_UPLOAD_BYTES` | `314572800` | 300 MB; 1 MiB–5 GiB |
| `BOOND_MAX_IMPORT_BYTES` | `314572800` | 300 MB |
| `BOOND_MAX_IMAGE_PIXELS` | `50000000` | decompression guard |
| `BOOND_ARCHIVE_MAX_BYTES` / `_TIMEOUT` | `73400320` / `60s` | 70 MB / 60 s |
| `BOOND_EXPORT_MAX_BYTES` | `2147483648` | 2 GiB |
| `BOOND_BACKUP_RETENTION` | `30` | 1–365 |
| `BOOND_SMTP_HOST` / `_PORT` / `_USER` / `_PASS` / `_FROM` | empty / `587` / — / — / `boond@localhost` | all empty ⇒ `log` mailer |
| `BOOND_MAIL_MODE` | `auto` | `auto` (smtp if host set) \| `log` \| `smtp` |
| `BOOND_JOBS_CONCURRENCY` | `4` | 1–64 per worker process |
| `BOOND_JOBS_KINDS` | `all` | CSV of job kinds a worker claims |
| `BOOND_SEARCH` | `postgres` | `postgres` only in v1; `meilisearch` reserved |
| `BOOND_SCREENSHOTS` | `off` | `off` \| `chromedp` \| `external` |
| `BOOND_RENDER_URL` | empty | required when screenshots=external |
| `BOOND_FETCH_ALLOW_PRIVATE` | `false` | SSRF escape hatch; logged at boot as a warning |
| `BOOND_FETCH_UA` | `BoondBot/1.0 (+${PUBLIC_URL})` | must contain the public URL |
| `BOOND_SIGNUP` | `open` | `closed` in single-user deployments |
| `BOOND_BOOTSTRAP_EMAIL` / `_PASSWORD` | empty | creates the first user; password printed once if absent |
| `BOOND_MIGRATE_ON_START` | `false` in prod, `true` in dev | never default true in prod |
| `BOOND_LOG_LEVEL` / `_FORMAT` | `info` / `json` | `debug,info,warn,error` / `json,text` |
| `BOOND_METRICS_LISTEN` | `127.0.0.1:9090` | separate listener; empty disables |
| `BOOND_METRICS_TOKEN` | empty | if set, `/metrics` requires `Authorization: Bearer` |
| `BOOND_OTLP_ENDPOINT` | empty | empty ⇒ no-op tracer |
| `BOOND_RECAPTCHA_SECRET` | empty | enables signup CAPTCHA verification |
| `BOOND_REDIS_URL` | empty | optional limiter/cache backend (build tag `redis`) |
| `BOOND_STARTUP_STRICT` | `true` | if false, degraded dependencies log instead of failing boot |

### 3.3 Validation

`config.Validate()` returns one aggregated error listing every problem (never just the
first), with secrets redacted. Rules:

| Rule | Failure |
| --- | --- |
| Required URLs parse, are absolute, have no query/fragment | `config: BOOND_PUBLIC_URL must be absolute` |
| In `prod`: `https` required for all URLs unless `BOOND_ALLOW_INSECURE_URLS=true` | fatal |
| `BOOND_COOKIE_DOMAIN`, when set, is a suffix of the API and app hosts | fatal |
| Allowed origins contain no `*` and no path/query; each parses | fatal |
| `ENCRYPTION_KEY` decodes to 32 bytes; `SESSION_SECRET` ≥32; `JWT_KEY` parses as Ed25519 seed or ≥32 bytes | fatal |
| SMTP selected but host/from missing | fatal |
| `s3` selected but endpoint/bucket/keys missing (unless instance role intended) | fatal |
| `MODE=single-user` and `SIGNUP=open` | warning (allowed) |
| `MODE=dev` and `COOKIE_SECURE=auto` and public URL is http | cookie secure=false + warning |
| `MIGRATE_ON_START=true` and `MODE=prod` | warning, documented |
| Any numeric limit outside its range | fatal |
| `BOOND_FETCH_ALLOW_PRIVATE=true` | warning at boot, metric `boond_config_unsafe_total` |

Secrets handling: never logged, never in `/version`, never in error strings. `Secrets`
implements `fmt.Stringer` returning `"[redacted]"`. Config is loaded once in `main`,
passed by value/pointer, and immutable; no reload endpoint in v1 (SIGHUP re-reads only
log level).

### 3.4 Modes

| Behaviour | `dev` | `prod` | `single-user` |
| --- | --- | --- | --- |
| Migrate on start | allowed (default true) | explicit only | explicit only |
| Cookie `Secure` | auto | forced true | forced true |
| HSTS | off | on | on |
| Mailer | `log` | `smtp` | `smtp` or `log` |
| Signup | open | open | closed (bootstrap only) |
| OAuth apps | enabled | enabled | enabled (needed for API tokens) |
| Public pages | enabled | enabled | enabled |
| CORS | localhost + configured | configured only | configured only |
| Rate limits | 10× looser, logged | spec values | spec values |
| `/debug/pprof` | 127.0.0.1 only | absent | absent |

`boond doctor` prints the resolved config with secrets redacted, then checks DB,
migration version, storage write/read/delete, SMTP connect, and metrics listener.

---

## 4. Interfaces, errors, transactions

### 4.1 Store

```go
package store

type Store struct{ pool *pgxpool.Pool; q *sqlc.Queries; clock platform.Clock }

func Open(ctx context.Context, cfg config.DBConfig) (*Store, error)
func (s *Store) Ping(ctx context.Context) error
func (s *Store) Close()
func (s *Store) Q() *sqlc.Queries

// InTx runs fn in a transaction, retrying serialization failures (40001) and
// deadlocks (40P01) up to cfg.Retry times with jittered backoff.
func (s *Store) InTx(ctx context.Context, iso pgx.TxIsoLevel, fn func(context.Context, *Tx) error) error

type Tx struct{ q *sqlc.Queries; tx pgx.Tx; events []Event; now time.Time }
func (t *Tx) Q() *sqlc.Queries
func (t *Tx) Emit(e Event)                 // outbox row, written by the caller's tx
func (t *Tx) AfterCommit(fn func())        // best-effort notifications (NOTIFY, wake dispatcher)
func (t *Tx) Now() time.Time               // transaction-stable clock
```

Services receive `*store.Store`; only `InTx` gives write access. Read-only paths use
`Q()` directly with `ctx` carrying a statement timeout. `Tx.Now()` exists because
`now()` inside a transaction is fixed and several behaviours (idle refresh, debounce)
must agree with it.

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

Implementations: `media.LocalStore` (temp file + `rename`, `O_NOFOLLOW` semantics on
Unix, key-shape validation, HMAC-signed `/media/{key}` URLs verified by the media
handler), `media.S3Store` (minio-go, presigned GET with
`response-content-disposition`). Keys are opaque (see `storage-media.md` §1); no user
filename ever reaches a path.

### 4.3 Queue

```go
type Queue interface {
    Insert(ctx context.Context, job Job) (string, error)
    InsertTx(ctx context.Context, tx *store.Tx, job Job) error   // transactional enqueue
    Start(ctx context.Context, kinds []Kind, h Handler) error    // blocks until ctx done
    Stats(ctx context.Context) (Stats, error)
}
type Job struct {
    Kind Kind; Payload json.RawMessage; Priority int
    RunAt time.Time; MaxAttempts int; UniqueKey string   // dedupe
}
type Handler interface{ Handle(ctx context.Context, j Job) error }
```

`jobs.RiverQueue` is primary (River `InsertTx`, `UniqueOpts`, periodic jobs).
`jobs.SQLQueue` is the fallback: `FOR UPDATE SKIP LOCKED` on `jobs`, `locked_by` =
`hostname:pid:rand`, stale-lock reaper, exponential backoff, `idempotency_key` unique.
Both must pass the same conformance suite (`jobs/jobs_test.go`) so the fallback stays
honest. Job kinds: `parse`, `archive`, `screenshot`, `broken_check`, `duplicate_scan`,
`backup`, `reminder`, `gc`, `purge_user`, `text_extract`.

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

`search.Postgres` compiles the AST to a `WHERE` fragment plus ordered args; it never
accepts SQL text. `Scope` carries the accessible collection ID set, trash policy, and
`nested`. `Query` is the parsed AST from `search/parser.go`; parsing happens in the HTTP
layer so invalid queries return 400 before touching the DB. `search.Meilisearch` is a
stub reserved for later (returns `ErrUnsupported`).

### 4.5 Mailer, clock, fetcher

```go
type Mailer interface {
    Send(ctx context.Context, m Message) error
}
type Message struct{ To, Subject, Text, HTML string; Headers map[string]string }

type Clock interface {
    Now() time.Time
    Since(time.Time) time.Duration
    // NewTimer exists for tests that must not sleep.
    NewTimer(d time.Duration) Timer
}
type Timer interface{ C() <-chan time.Time; Stop() bool }

type Fetcher interface {
    Fetch(ctx context.Context, req Request) (*Response, error)   // metadata, archive, text
    Head(ctx context.Context, rawURL string) (Status, error)
}
type Request struct {
    URL     string
    Purpose Purpose   // meta | archive | screenshot | iframeable | favicon | broken | text
    MaxBytes int64
    Timeout  time.Duration
    MaxRedirects int
}
```

`Fetcher` is the **only** outbound HTTP path for user-supplied URLs. `fetcher.Safe`
implements SSRF policy from `auth-security.md` §11: scheme allowlist, DNS resolution,
reject loopback/private/link-local/multicast/metadata, dial the resolved IP with the
original SNI/`Host`, re-check every redirect, cap bytes and time, strip credentials and
cookies. `Purpose` selects caps and user agent. Unit tests use a fake resolver so no
real DNS is needed.

### 4.6 Error taxonomy

One error type crosses layers; HTTP mapping happens once, in `httpapi/errors.go`.

```go
package domain

type Kind int
const (
    KindInternal Kind = iota; KindValidation; KindUnauthorized; KindForbidden
    KindNotFound; KindConflict; KindPayloadTooLarge; KindUnprocessable
    KindRateLimited; KindUnsupported; KindUnavailable
)

type Error struct {
    Kind    Kind
    Code    any        // string or int, emitted as the `error` field
    Message string     // safe for clients
    Field   string     // for validation errors
    Cause   error      // logged, never serialized
    RetryAfter time.Duration
}
func (e *Error) Error() string; func (e *Error) Unwrap() error
```

| Kind | Constructor example | HTTP | Wire `error` | Logged |
| --- | --- | --- | --- | --- |
| Validation | `domain.Invalid("title", "title is required")` | 400 | `"title"` or `"validation"` | info |
| Unauthorized | `domain.Unauth()` → adds `auth:false` | 401 | `"unauthorized"` | info |
| Forbidden | `domain.Denied("csrf")` | 403 | `"csrf"` | warn |
| Not found (incl. inaccessible resource) | `domain.NotFound()` | 404 | `"not_found"` or `-1` | info |
| Conflict | `domain.Conflict("conflict", "email exists")` | 409 | `"conflict"` | info |
| Too large | `domain.TooLarge("file_size_limit")` | 413 | `"file_size_limit"` | info |
| Unprocessable | `domain.Semantic("collection_cycle")` | 422 | code | info |
| Rate limited | `domain.Limited("rate_limit", retryAfter)` | 429 | `"rate_limit"` | warn |
| Unsupported | `domain.Unsupported("not_implemented", msg)` | 501 | code | info |
| Unavailable | `domain.Unavailable("unavailable")` | 503 | `"unavailable"` | error |
| Internal | `domain.Internal(err)` | 500 | `"internal"` | error + stack |

Rules: inaccessible resources are **not found**, never forbidden (§4.3). `Cause` is
logged with request ID and never serialized. `errors.Is/As` work on `*domain.Error` and
on `pgx` error types in the store layer, which translates `23505` → conflict,
`23503` → validation, `40001`/`40P01` → retry, `57014` → unavailable/timeout.

### 4.7 Transaction + outbox helper

```go
type Event struct {
    Aggregate string          // "raindrop:373777232"
    Kind      string          // "created" | "updated" | "deleted" | "share_changed" | ...
    Payload   json.RawMessage
    Available time.Time
}

// service code
err := s.store.InTx(ctx, pgx.ReadCommitted, func(ctx context.Context, tx *store.Tx) error {
    row, err := tx.Q().CreateRaindrop(ctx, params)     // sqlc
    if err != nil { return store.Translate(err) }
    if err := s.tags.Set(ctx, tx, row.ID, tags); err != nil { return err }
    if err := s.counts.Adjust(ctx, tx, row.CollectionID, +1); err != nil { return err }
    if err := bumpLastAction(ctx, tx, row.OwnerID, row.CollectionID); err != nil { return err }
    tx.Emit(store.Event{Aggregate: fmt.Sprintf("raindrop:%d", row.ID), Kind: "created"})
    return nil
})
```

Dispatcher (single goroutine per process, multi-instance safe):

1. `LISTEN boond_outbox`; on notify **or** every 500 ms, claim up to 100 rows with
   `UPDATE … SET processed_at = now() WHERE id IN (SELECT id FROM outbox WHERE processed_at IS NULL AND available_at <= now() ORDER BY id FOR UPDATE SKIP LOCKED) RETURNING *`.
2. For each event, insert the derived job through `Queue.InsertTx`-equivalent using the
   outbox row ID as `UniqueKey` (idempotent replay).
3. On handler success mark `processed_at`; on failure set `attempts+1`, `last_error`,
   `available_at = now() + backoff`; at 8 attempts move to a dead-letter metric and log.
4. `boond reconcile` can re-drive `outbox` rows with `processed_at IS NULL AND
   available_at < now() - 1h`.

Invariants: an outbox row and the mutation commit together; the response never depends
on the dispatcher; `lastAction` is bumped inside the mutation transaction, not via the
outbox.

---

## 5. HTTP layer

### 5.1 Middleware order

Outermost → innermost. Each step explains why it is where it is.

| # | Middleware | Why here |
| --- | --- | --- |
| 1 | `RequestID` | Every later log/metric needs it; accepts a valid inbound `X-Request-ID`, else ULID |
| 2 | `RealIP` | Rewrites `RemoteAddr` from `X-Forwarded-For` only for `BOOND_TRUSTED_PROXIES` |
| 3 | `Recoverer` | Panics become a 500 envelope + `slog.Error` with stack; must be inside `RequestID` |
| 4 | `AccessLog` | One line per request: route, status, bytes, latency, user, error code |
| 5 | `Metrics` | Route-labelled counters/histograms; needs the matched route (see `RoutePattern` note) |
| 6 | `Tracing` | Optional OTLP span; no-op tracer by default |
| 7 | `SecurityHeaders` | HSTS (prod), `nosniff`, `Referrer-Policy`, `Permissions-Policy`; per-route CSP added by handlers |
| 8 | `CORS` | Answers `OPTIONS` before any auth/rate-limit work; must precede them |
| 9 | `BodyLimit` | `http.MaxBytesReader` from `Content-Length`/config; rejects 413 before decode |
| 10 | `Auth` | Resolves exactly one principal (bearer wins over cookie) and loads the user |
| 11 | `CSRF` | Only unsafe methods **and** cookie principal; bearer skips |
| 12 | `RateLimit` | Keys by principal, else IP; needs auth; `OPTIONS`/health excluded |
| 13 | `RoutePattern` | Sets the chi route pattern on the context for logs/metrics after matching |
| 14 | Handler | Decode → validate → service → serialize |

`/healthz`, `/readyz`, `/version`, `/metrics`, `/media/*`, and public-page GETs run a
reduced chain (1–9, no auth unless needed) via `chi.Group` so anonymous traffic does not
touch the session table.

### 5.2 Routing tree (traps called out)

Handler groups expose `func(chi.Router)` mount functions (e.g. `d.H.AuthRoutes`, not
`http.Handler`); every subgroup is registered exactly once per alias mount.

```go
func NewRouter(d *Deps) http.Handler {
    r := chi.NewRouter()
    r.Use(d.Middleware.Core...)                 // 1–9

    r.Group(func(pub chi.Router) {              // anonymous surface
        pub.Use(d.Middleware.RateLimitIP)
        pub.Get("/healthz", d.H.Health)
        pub.Get("/readyz", d.H.Ready)
        pub.Get("/version", d.H.Version)
        pub.Get("/favicon/{domain}", d.H.Favicon)
        pub.Get("/render/{encoded}", d.H.Render)
        pub.Handle("/media/*", d.H.Media)
        pub.Get("/sitemap.xml", d.H.Sitemap)
    })

    mountAPI := func(m chi.Router) {            // registered TWICE, never redirected
        m.Route("/auth", d.H.Auth)              // /auth/email/{signup,login,lost,recover,confirm},
                                                // /auth/{google,apple}, /auth/{p}/native,
                                                // /auth/jwt, /auth/tfa/{challenge}, /auth/logout
        m.Route("/user", d.H.User)
        m.Route("/oauth", d.H.OAuthApp)         // clients, connections, client/{id}/…
        m.Get("/oauth/authorize", d.H.Authorize)
        m.Post("/oauth/access_token", d.H.Token)
        m.Route("/collections", d.H.Collections)
        m.Route("/collection", d.H.Collection)
        m.Route("/raindrops", d.H.Raindrops)
        m.Route("/raindrop", d.H.Raindrop)
        m.Route("/tags", d.H.Tags)
        m.Get("/tag", d.H.TagLegacy)
        m.Route("/filters", d.H.Filters)
        m.Route("/import", d.H.Import)
        m.Route("/backup", d.H.Backup)
        m.Get("/backups", d.H.Backups)
        m.Route("/collaborators", d.H.Collaborators)
        m.Handle("/ai/*", d.H.AI)               // 501, also /v1/ai and /rest/v1/ai
    }
    r.Route("/v1", mountAPI)
    r.Route("/rest", func(r chi.Router) { r.Route("/v1", mountAPI) })

    r.Get("/oauth/authorize", d.H.Authorize)    // documented root alias
    r.Post("/oauth/access_token", d.H.Token)

    r.Get("/{username}", d.H.PublicProfile)     // LAST: wildcard-ish, reserved names blocked
    r.Get("/{username}/{slugID}", d.H.PublicCollection)
    r.Get("/{username}/{slugID}/view/{params}", d.H.PublicCollectionView)
    r.Get("/{username}/{slugID}/share", d.H.PublicEmbed)
    r.Get("/{username}/{slugID}/feed", d.H.PublicFeed)

    r.NotFound(d.H.NotFound)                    // envelope 404, including /v2/*
    r.MethodNotAllowed(d.H.MethodNotAllowed)    // envelope 405
    return r
}
```

Traps and the required treatment:

| Trap | Why it bites | Treatment |
| --- | --- | --- |
| `/collections` vs `/collection/{id}` | plural bulk ops vs singular CRUD; `DELETE /collections` takes `{ids}` | Separate `Route` trees; `PUT+DELETE /collections` dispatch on body keys; no shared handler |
| `/collection/-99` (delete trash) vs `GET /collection/{id}` | `-99` is valid only for DELETE; GET of system IDs must 404 | `params.CollectionID` parses an int64; `GetCollection` rejects `id <= 0` with 404; delete switches on `-99` |
| `/collections/{id}` is **not** a route | clients use singular; a plural POST would 405 | Only singular is mounted; add a 405 test |
| `/raindrops/{collectionId}` | `{collectionId}` can be `0`, `-1`, `-99`, or positive; `/raindrops/links` and `/raindrops/recent/search` are static | chi prefers static over param, but ordering must be tested: `links` and `recent/search` registered before the param route; param parser accepts only int64 and returns 404 otherwise |
| `/raindrops/{collectionId}/export.{format}` | mixed literal+param segment; `.` parsing | chi supports mixed segments; a routing test asserts `html/csv/txt/zip` match and `exe` does not. Fallback if unsupported: `{collectionId}/export/{format}` plus a 404 for the dotted form |
| `/raindrop/file` (PUT upload) vs `/raindrop/{id}` | static must win or uploads hit the CRUD handler | Static registered first; test asserts PUT `/raindrop/file` reaches the upload handler with no `{id}` |
| `/raindrop/preview/{id}` vs `/raindrop/{id}` | same conflict class | Static sub-route first; test both |
| `/raindrop/{id}/highlights.txt` / `.csv`, `/cache`, `/file`, `/cover`, `/suggest` | suffix routes on a param resource | Mounted as `/raindrop/{id}/…` static suffixes; `.txt`/`.csv` are two explicit routes (no regex suffix) |
| `/tags/recent` vs `/tags/{collectionId}` | `recent` is not an ID | Static route first; param parser rejects non-int with 404 |
| `/raindrops/recent/search` [GET, DELETE] vs `/raindrops/{collectionId}` | same | Static subtree first |
| `/backup/{id}.{format}` vs `/backup` (generate) | generate is bare path; download needs 24-hex + format | Bare `GET /backup` route; `{id}.{format}` route validates `^[0-9a-f]{24}$` and format ∈ {html,csv,zip} |
| `/{username}` vs `/account`, `/my`, `/settings`, `/add`, `/join`, `/extension`, `/media`, `/oauth`, `/v1`, `/favicon`, `/render`, `/healthz`, `/readyz`, `/metrics`, `/version`, `/sitemap.xml` | catch-all would swallow reserved paths | Reserved prefixes are all registered before the username routes; additionally usernames in a reserved-name list are rejected at signup and by `PUT /user` |
| `/{username}/{slug-or-id}` | `slug-{id}` and plain `{id}` and `{slug}` | Handler parses trailing `-<digits>` first, then pure digits, then slug lookup; ambiguous slug → 404 |
| `/view/{params}` | params are path-style `theme=dark&page=1` encoded | Accept `key=value` pairs separated by `&`; unknown keys ignored |
| Wildcard public subdomains | `alice.example.com` has no `/p/alice` prefix | Host switch before routing: host is a subdomain of `BOOND_PUBLIC_PAGE_DOMAIN` and not the API/app host → public router with `username` from the host |
| `/v2/*` unknown | must be an envelope 404, not HTML | `NotFound` handler always emits JSON unless the path is a public-page host |
| `/v1/ai`, `/rest/v1/ai`, `/v2/ai`, `/rest/v2/ai` | must be 501 with a fixed body | `Handle("/ai/*")` in both mounts plus a top-level `/v2/ai/*`; test all six prefixes |
| Trailing slash | `/raindrop/1/` must not 404 differently | Custom normalize: strip one trailing slash for JSON routes before matching; never 301 (clients lose POST bodies) |

### 5.3 DTO and decoding rules

- Handlers decode into **request structs** in `httpapi/handlers/dto_*.go`, never into
  domain or DB types.
- **Never** call `dec.DisallowUnknownFields()`. Unknown fields are ignored (`api-reference.md`
  §1). Known-nullable fields are pointers; `null` clears, absent means "not provided".
- Decode failures are `400 validation`, with the JSON offset only in the log.
- `error` in responses is `any`; the only numeric value in v1 is `-1` (legacy not-found /
  no-file). `domain.Error.Code` therefore carries `any`.
- Dual shapes are decoded explicitly, not magically:
  ```go
  type collectionRef struct {
      CollectionID *int64      `json:"collectionId"`
      Collection   *struct{ ID *int64 `json:"$id"` } `json:"collection"`
  }
  // resolve: CollectionID wins; else Collection.ID; else default.
  ```
- Response writers, so no handler hand-rolls envelopes:

  ```go
  func Item(w http.ResponseWriter, v any)                 // {"result":true,"item":…}
  func Items(w http.ResponseWriter, v any, count *int)    // {"result":true,"items":…,"count":…}
  func Action(w http.ResponseWriter, extra map[string]any) // {"result":true, "modified":N, …}
  func User(w http.ResponseWriter, u dto.User)
  func Fail(w http.ResponseWriter, r *http.Request, err error)
  ```
- Top-level-shaped endpoints (`/user/stats`, `/filters/{id}`, `/tags/{id}`,
  `/backups`, `/raindrops/recent/search`, `/collection/{id}/lastAction`) use dedicated
  writers. They are **not** normalized into `item`.
- IDs marshal as JSON numbers (`int64`); never strings, never floats. `_id` fields in
  structs are `int64` or `string` exactly as the wire requires.
- Timestamps: `domain.Time` wraps `time.Time`:
  ```go
  func (t Time) MarshalJSON() ([]byte, error) // t.UTC().Format("2006-01-02T15:04:05.000Z")
  func (t *Time) UnmarshalJSON(b []byte) error // RFC3339(Nano), unix s/ms, numeric string, YYYY-MM-DD
  ```
  `time.Time` must never be marshaled directly. `null` timestamps (`proExpire`, `cover`,
  `reminder`) are `*domain.Time`.
- `config` is `json.RawMessage` end-to-end; merge is a recursive JSON merge that
  preserves unknown keys and validates only known keys.
- Validation is hand-written per DTO (`func (r *createRaindropReq) Validate() error`) so
  each failure carries the legacy field name as `error` (`view`, `ids`, `title`, …).
  A tag-based validator was rejected: it cannot express "error code = offending field"
  for every case without custom translations anyway.

### 5.4 CORS and rate limiting

CORS:

| Setting | Value |
| --- | --- |
| Allowed origins | exact match against `BOOND_ALLOWED_ORIGINS` (app, API, public site, extension IDs) |
| Credentials | `Access-Control-Allow-Credentials: true`; never `*` |
| Methods | `GET, POST, PUT, PATCH, DELETE, OPTIONS` |
| Headers | `Authorization, Content-Type, Accept, Origin, X-Requested-With, If-None-Match, Range` |
| Exposed | `ETag, Content-Type, Content-Disposition, Content-Length, Accept-Ranges, Location, X-RateLimit-Limit, X-RateLimit-Remaining, X-RateLimit-Reset, RateLimit-Remaining, RateLimit-Reset` |
| Preflight | `204`, `Access-Control-Max-Age: 600`, `Vary: Origin` |
| Disallowed origin | No CORS headers; request still served (non-browser clients unaffected) |

Rate limiting: `platform` token bucket, per process, keyed `user:<id>` for bearer
(120/min), `session:<user>` for cookie (600/min), `ip:<addr>` for anonymous (120/min).
Buckets refill continuously; a sweep goroutine evicts idle buckets every 5 minutes.
Counters: `boond_ratelimit_buckets`, `boond_ratelimit_limited_total{scope}`. Login and
TFA have their own narrower buckets in `auth` (20/5 min per IP, 10/15 min per account).
`POST /raindrops` batches consume 1 token, not 1000. `OPTIONS`, `/healthz`, `/readyz`
consume none. Optional Redis backend (`BOOND_REDIS_URL`) makes limits cluster-wide; the
interface is `ratelimit.Store{ Take(ctx, key, n, window) (Decision, error) }` with
in-memory default. Headers are set on every authenticated JSON response, including
errors; `429` adds `Retry-After`.

### 5.5 Caching, compression, timeouts

- JSON: `Cache-Control: private, no-store`, `Vary: Accept, Origin`.
- Public pages: `public, max-age=60, stale-while-revalidate=300`, weak ETag from
  `lastAction`; media: `immutable` with content-addressed ETags.
- `gzip`/`zstd` via a small wrapper for HTML/JSON >1 KiB; never for already-compressed
  media.
- Per-route timeouts: default 30 s, uploads 10 min, import 120 s, exports 30 min
  (streaming writes reset the timer), backups async.
- `Server.ReadHeaderTimeout=10s`, `IdleTimeout=120s`, `MaxHeaderBytes=64KiB`; no
  `WriteTimeout` (streaming), a `BaseContext` with the request context instead.

---

## 6. Milestones 0–8

| P | Scope & packages | Key deliverables | Exit criteria (all must pass) | Files | Depends |
| --- | --- | --- | --- | --- | --- |
| **0** | `cmd`, `app`, `config`, `platform`, `store`, `httpapi`, `domain`, `buildinfo` | `go.mod`; config + validation; pgxpool; goose embedded `0001` (users, sessions, collections, raindrops, tags, outbox, files skeleton); slog JSON; request ID; error taxonomy; chi skeleton; `/healthz`, `/readyz`, `/version`; Dockerfile + Compose + `.env.example`; CI (lint, build, unit) | `boond migrate` on empty DB; `boond serve` boots; `/healthz` 200 and `/readyz` reports DB+storage; `go vet ./...` and `go test ./...` green; `docker compose up` smoke passes in CI; config table covered by table-driven tests | 45 / 9 | — |
| **1** | `auth`, `users` (identity subset), `audit` | 0002 (`tfa_challenges`, `jwt_replay`, `rate_limit_buckets`, `stats_dirty`); signup/login/logout/lost/recover/confirm; Argon2id; sessions + rotation; cookie attributes; TFA setup/enable/disable + challenge login; JWT handoff (`GET/POST /auth/jwt`); OAuth clients/codes/tokens/test tokens + consent page; CSRF; login/TFA rate limits; audit rows | Auth matrix (`auth-security.md` §15 partial): cookie and bearer resolve the same principal; bearer wins when both are sent; fixation rotation verified; TFA challenge single-use; OAuth code+PKCE exchange and refresh rotation; `jti` replay rejected; no token/secret appears in logs (log-redaction test) | 55 / 7 | P0 |
| **2** | `collections`, `raindrops`, `tags`, `policy`, `httpapi/handlers` | Collections CRUD/tree/move/reorder/merge/clean/covers catalog; raindrops CRUD/batch(≤1000 atomic)/trash/restore/order/highlights/files-lite; tags rename/merge/delete/recent; counts + `user_stats`; `lastAction`+`version`; outbox dispatcher; `boond reconcile` | Client-shaped CRUD contract tests; counts and stats correct immediately after mutation (`GET` after `PUT` in the same test); atomic batch rejects whole request; trash/restore/permanent-delete semantics incl. collection delete cascade; policy matrix for owned/shared/public/unrelated; every 404-not-403 case asserted | 70 / 10 | P0, P1 |
| **3** | `search` (+ handlers filters/recent) | Lexer/parser/AST per `search.md` §3; SQL builder with placeholders; `sort=score` ranking; `ts_headline` highlights escaped; filters aggregate; duplicate-key normalizer + `duplicate_scan` job; recent searches; broken-link checker (basic mode); `ILIKE`/trigram fallback for short terms | `search.md` §12 acceptance table passes; fuzz test proves parser never emits SQL text and never panics; 10k-item p95 < 250 ms and filters p95 < 400 ms on CI hardware; all operators in §11 of the spec have a test | 30 / 4 | P2 |
| **4** | `sharing`, `render`, public routes | Shares/invites/join/leave/role change; inherited-role CTE; public pages (profile, collection, `/view/`, embed, RSS, sitemap) with CSP/ETag; reader preview; consent/error HTML pages; private-field audit | Role matrix incl. nested inheritance and share-removal; public page HTML contains no email/collaborator/config/archive data (golden snapshot + explicit deny-list test); RSS validates; anonymous rates limited; `frame-ancestors` differs for `/share` only | 35 / 3 | P2 (P1 for session) |
| **5** | `media`, `imports`, `exports`, `backups`, `fetcher` | Local+S3 blob stores and signed URLs; `/media/*` with Range; upload/covers/avatars/oauth icons with magic-byte + pixel guards; imports (Netscape/Pocket/CSV/TXT/JSON/ENEX) and zip-bomb guards; exports (html/csv/txt/zip) streaming; user backups + retention; favicon cache | Multipart limits and error codes exactly as `api-reference.md` §7.9; sniffing rejects a renamed `.exe`; 300 MB path streams with bounded memory; import fixtures (one per format + malformed) pass; export fixtures are re-importable; backup download is owner-only; signed URL tampering fails | 45 / 5 | P2 |
| **6** | `jobs`, `jobs/handlers`, `mail` | River wiring + SQL fallback conforming to one suite; parse/archive/screenshot/broken/duplicate/backup/reminder/gc/purge/text-extract handlers; scheduler (daily backup, nightly broken scan, GC); retry/backoff/unique jobs; status transitions; `boond worker --kinds` | Handler idempotency test (run twice, one effect); cache status table from `storage-media.md` §5.2 exhaustively tested; worker-only process passes jobs while `serve` is stopped; queue depth/age metrics exposed; permanent delete removes archive+file objects after commit | 35 / 3 | P2, P5 |
| **7** | client compatibility + harness (`internal/conformance`, build tags) | Base-URL/cookie/CORS knobs verified from a real origin; recorded client journeys replayed with `httptest` + golden JSON; alias parity test (`/v1` ≡ `/rest/v1` byte-for-byte); header/cookie assertions; documented patch list | SPEC §17 items 1–5 pass against recorded journeys for web, extension, desktop JWT handoff, Android native login; alias parity diff is empty for every endpoint; cookie/CSRF matrix matches `auth-security.md` §10 | 20 / 2 | P1–P6 |
| **8** | hardening, release | SSRF/CSRF/XSS/IDOR/zip-bomb/upload suites; load tests (k6) at 10k and 100k items; OTel spans; SBOM + signed images; backup/restore drill; upgrade test N-1→N; docs (`README`, `docs/deploy.md`, `docs/upgrades.md`, release notes); `open-questions.md` resolutions | SPEC §17 checklist complete; security suites green; p95 targets from `search.md` met on 2 vCPU; restore drill RTO < 30 min recorded; `docker compose up` from a clean host passes the smoke suite; no `TODO` in shipped paths | 25 / 2 | P0–P7 |

Ordering rationale: P1 before P2 because authorization and audit are prerequisites for
every mutation; P3 before P4 because public pages reuse search/filter scope; P5 before P6
because job handlers need storage; P7 is deliberately late but its *fixtures* are
captured from P2 onward (recorded client traces are stored under
`internal/conformance/testdata` as they are discovered, so P7 is assembly, not research).

Per-phase estimate totals: **~360 files across P0–P8**, counting tests, golden fixtures,
templates, CI/Compose files and docs scripts; the Go package tree in §1.2 is ≈250 files
at P5 and ≈300 at P8 (the phase table is the schedule estimate, the tree is the shape).

---

## 7. Testing, CI, and operations

### 7.1 Test layers and gates per phase

| Layer | Tooling | Gate from |
| --- | --- | --- |
| Unit (pure) | `go test`, table-driven, fakes for `Clock`/`Fetcher`/`Mailer`/`BlobStore` | P0 |
| Store/integration | `testcontainers-go` Postgres 16, real migrations, one DB per package, `-p 1` for shared schemas | P0 |
| HTTP contract | `httptest` + golden JSON fixtures per endpoint; alias parity; envelope/error codes | P1 |
| Authorization | matrix tests (actor × resource × action), fuzz on policy predicates | P2 |
| Search | grammar golden tests, fuzz parser, plan regression (`EXPLAIN` snapshot), benchmark with 10k seed | P3 |
| Security | `zap`-style SSRF table, CSRF matrix, XSS payload set through public pages/reader, IDOR sweep, zip-bomb fixtures, upload polyglots | P4 (incremental), P8 (full) |
| Job semantics | idempotency (run twice), retry classification, stale-lock recovery, outbox replay | P6 |
| Conformance | recorded journeys, cookie/CORS/header assertions, desktop JWT, native login | P7 |
| Load | `k6` scripts in `test/load`, thresholds in code, artifacts uploaded | P8 |

Per-phase minimum: `go test -race ./...` green, coverage ≥ 70% on non-generated
packages (P2 onward; P0 baseline 50%), zero `golangci-lint` findings, `sqlc diff` clean,
`goose validate` clean, and the phase's gate tests above. Local runs skip container tests
unless `BOOND_TEST_DATABASE_URL` or Docker is present (A4); CI always runs them.

### 7.2 CI pipeline

One workflow, jobs in order (fail fast, re-run single job on flake):

| Job | Command | Notes |
| --- | --- | --- |
| `lint` | `golangci-lint run ./...` + `gofumpt -l` + `go vet ./...` | depguard rules from §1.3 live here |
| `sqlc` | `sqlc generate && git diff --exit-code internal/store/sqlc` | generated code drift |
| `migrate` | `goose -dir internal/store/migrations validate` + `boond migrate` on empty DB + `boond migrate` idempotent | also asserts down-migrations where present |
| `unit` | `go test -race -count=1 ./...` | Postgres-backed packages skip without a DB |
| `integration` | `go test -race -count=1 -tags=integration ./...` with `testcontainers` | Postgres 16 service container; MinIO container for S3 store |
| `contract` | `go test ./internal/httpapi/... -run Contract` | golden JSON, alias parity |
| `security` | targeted suites + `govulncheck ./...` | P4+; `govulncheck` from P0 |
| `build` | `GOOS=linux GOARCH=amd64,arm64 CGO_ENABLED=0 go build ./cmd/boond` | reproduces release flags |
| `docker` | build image, `docker compose up -d --wait`, run smoke script, then `down -v` | only place Compose runs before release |
| `release` (tags) | SBOM (`syft`), sign (`cosign`), multi-arch push, changelog | P8 |

Caching: `setup-go` with `cache: true`; `sqlc`/`goose`/`golangci-lint` pinned binaries via
`tools.go` or `go install` with versions from §2. Concurrency group cancels superseded
branch runs. No secrets in PR workflows; `govulncheck` allowed to fail only on
`unreachable` advisories with a linked issue.

### 7.3 Migrations

- Files `internal/store/migrations/NNNN_slug.sql`, goose `-- +goose Up` / `Down`,
  `//go:embed migrations/*.sql` in `store/migrate.go`.
- Forward-only in production. `Down` blocks are written only when they are genuinely safe
  (drop newly added object) and are tested; data-destructive downs are not provided.
- `CREATE INDEX CONCURRENTLY` requires `-- +goose NO TRANSACTION`; every such migration is
  paired with a `-- +goose StatementBegin` block and reviewed for lock level.
- Expand/contract for live upgrades: add nullable column → backfill in a job → switch
  reads → drop old column in a later release. Never rewrite a table with
  `ACCESS EXCLUSIVE` on a large table in one release.
- At boot, the binary compares `goose_db_version` with its embedded max. DB newer than
  binary → refuse to serve with a clear 503 message; DB older → refuse unless
  `MIGRATE_ON_START=true`.
- `boond migrate --dry-run` prints pending migrations; `boond doctor` prints versions.
- River's schema is migrated by `rivermigrate` inside `boond migrate`, after goose; a
  version table check prevents double-migration races (advisory lock
  `pg_advisory_lock(0x626f6f6e64)`).

### 7.4 Docker and Compose

- Multi-stage: `golang:1.27.0` build → `gcr.io/distroless/static-debian12:nonroot`
  (CA certs, tzdata, no shell). `USER 65532:65532`, read-only rootfs compatible (only
  `/data` writable), `tmpfs /tmp`.
- Healthcheck uses the binary itself:
  `HEALTHCHECK CMD ["/boond","healthcheck","--url=http://127.0.0.1:8080/healthz"]`
  (distroless has no shell/curl).
- `compose.yaml` services: `boond` (depends_on postgres healthy), `postgres:16-alpine`
  (volume `pgdata`, `shared_buffers`, `max_connections`), optional profiles `s3` (minio +
  bucket init), `tls` (caddy), `render` (chromedp sidecar). `.env.example` mirrors §3.2.
- Graceful shutdown: SIGTERM → stop accepting, drain 20 s, stop worker (finish in-flight
  job or release lock), close pool.
- Migrations in Compose: one-shot `boond migrate` service with `restart: "no"`, `boond`
  `depends_on: service_completed_successfully`.
- Images: `ghcr.io/driftywinds/boond:{version,latest}`, multi-arch, non-root, labels
  (`org.opencontainers.image.*`), SBOM attached.

### 7.5 Backup, restore, upgrades

**Infrastructure (operator):**

| Item | Policy |
| --- | --- |
| Postgres | Nightly `pg_dump -Fc` (or WAL archiving for PITR), 14 daily + 8 weekly retained; encryption at rest by storage layer |
| Object storage | Nightly sync/versioning of the bucket (or `restic` for local disk) |
| Config | Secrets in a secret manager, `.env` excluded from git; `boond doctor` output archived with each release |
| Restore drill | Quarterly into a scratch host: restore dump + bucket, run `boond migrate`, `boond doctor`, smoke suite; record RTO/RPO |
| Verification | `boond reconcile --all --dry-run` and `boond admin verify-objects` after restore |

**User-facing backups** (in-product, distinct from infra): `backups` rows + artifacts,
30 retained, generated by a job, emailed, downloadable owner-only (`api-reference.md`
§11).

**Upgrades:** semver `0.MINOR.PATCH` until 1.0. Procedure: read release notes →
snapshot DB + bucket → `boond migrate --dry-run` → deploy new binary with
`MIGRATE_ON_START=false` → run `boond migrate` job → roll pods → `/readyz`. Rollback is
restore-from-snapshot, because migrations are forward-only; the release notes state the
oldest schema version the binary can read. Wire compatibility is never broken in a minor
release. Support window: N-1 minor.

---

## 8. Risks and the first ten commits

### 8.1 Risk register

| # | Risk | L | I | Mitigation | Early signal |
| --- | --- | --- | --- | --- | --- |
| R1 | River v0 API churn breaks upgrades | M | M | Pin exact version; `Queue` interface; SQL fallback passes the same conformance suite; River only in `jobs/river.go` | Renovate PR needs code changes outside `river.go` |
| R2 | Wire-shape drift vs real clients (hidden fields, ordering) | H | H | Capture fixtures from P2; golden HTTP tests; alias parity; P7 conformance; never "clean up" envelopes | Contract diff on a recorded journey |
| R3 | Permission bugs (IDOR) | M | H | One policy package + SQL predicate; matrix tests per endpoint; 404-not-403 sweep; fuzz policy | Any handler doing its own `owner_id` check in review |
| R4 | Count/stat drift after bulk operations | H | M | In-tx deltas for single rows, recompute for bulk, `stats_dirty` + nightly reconcile, drift metric | `boond_stats_drift_total` > 0 |
| R5 | Outbox/job duplication or lost events | M | M | Transactional emit; outbox ID as unique job key; idempotent handlers; replay command | Duplicate side effects in integration tests |
| R6 | Search latency/quality at 100k items | M | M | FTS + trigram indexes; statement timeout; facet cache; external adapter stub; benchmarks gated in CI | p95 regression in `bench` job |
| R7 | Cross-origin cookie/CORS misconfiguration by operators | H | M | `BOOND_MODE` presets, strict validation, `boond doctor` checks, deploy doc with 3 canonical topologies | Support issues: login loop, `auth:false` with a valid token |
| R8 | SSRF bypass (DNS rebinding, redirect chain, metadata IP) | M | H | Single `SafeFetcher`, IP pinning, per-redirect recheck, private-range tests, `ALLOW_PRIVATE` warning | Any direct `http.Get` outside `fetcher` (lint rule) |
| R9 | Upload/image decompression bombs or zip bombs | M | M | Sniff + decode config with pixel caps, temp-file streaming, entry/size caps, timeouts, `MaxBytesReader` | Memory spike/OOM in upload tests |
| R10 | Session-table write amplification and bloat | M | L | Idle refresh max once/hour, `last_seen_at` only, revoked/expired purge job, index on expiry | Table size growth vs user count |
| R11 | Dev on Windows, prod on Linux (paths, permissions, signals) | M | L | No cgo, `filepath` only, CI on Linux, container smoke, `os/signal` tests | Windows-only test pass, CI failure |
| R12 | Scope creep (AI, billing, cloud backups) | M | M | Non-goals enforced by 501 handlers and config flags; review checklist | New package importing an LLM client |
| R13 | No Docker/psql on the primary dev host (A4) | H | L | CI is authoritative; `BOOND_TEST_DATABASE_URL` escape hatch; `make test-unit` works offline | Integration tests unrun for >1 week |
| R14 | Legacy quirks missing from the spec (unknown unknowns) | M | H | `open-questions.md`; probe against a real account when available; keep compatibility code isolated in handlers/serializers | Repeated "client shows blank" reports |

### 8.2 First ten commits

Each commit builds, passes `go test ./...`, and leaves `main` runnable. Estimated 0.5–2
days each.

| # | Commit | Contents | Done when |
| --- | --- | --- | --- |
| C1 | `chore: bootstrap module and build info` | `go.mod`/`go.sum`, `.gitignore` additions, `.editorconfig`, `Makefile`, `cmd/boond/main.go` + `version`, `internal/buildinfo`, `tools.go` (lint/tool pins) | `go build ./...`; `boond version` prints injected values |
| C2 | `feat(config): env loader, defaults, validation` | `internal/config/*`, `.env.example`, table-driven tests, redaction | every §3.2 variable parsed; invalid combos fail with aggregated errors |
| C3 | `feat(store): pgx pool, goose, initial schema` | `internal/store/*`, `0001_init.sql`, embedded migrations, `boond migrate`, `boond doctor` (DB only) | `boond migrate` twice is a no-op; `doctor` reports schema version |
| C4 | `feat(platform): logging, clock, metrics, error taxonomy` | `platform/*`, `domain/errors.go`, `domain/time.go`, request-scoped logger | `domain.Error` mapping table tested; timestamps round-trip |
| C5 | `feat(httpapi): router, middleware, envelopes, health` | `httpapi/*`, `handlers/service.go`, `/healthz`, `/readyz`, `/version`, alias mounts, 404/405/501, router trap tests | trap table from §5.2 has a test per row; alias parity skeleton green |
| C6 | `feat(auth): sessions and password auth` | `sessions.go`, `password.go`, `login.go`, `signup.go`, `users` identity subset, `principal` middleware, `audit` | login/logout/signup cookie flow; session rotation on login; bearer-vs-cookie precedence |
| C7 | `feat(auth): TFA, JWT handoff, CSRF, rate limits` | `totp.go`, `jwt.go`, `challenge.go`, `csrf.go`, `ratelimit.go`, `0002` auth tables | TFA challenge + replay tests; CSRF matrix; login rate limit |
| C8 | `feat(auth): OAuth server and client management` | `oauth_client.go`, `oauth_server.go`, `tokens.go`, consent page, `/oauth/*` + aliases | code exchange, PKCE, refresh rotation, test token, revoke; consent never auto-approves |
| C9 | `feat(collections): tree, CRUD, policy, lastAction` | `policy/*`, `collections/*`, collection handlers, `0003` collection indexes if needed | role matrix; move/reorder/cycle; `lastAction`/`version` semantics; 404 policy |
| C10 | `feat(raindrops): CRUD, batch, trash, counts, outbox` | `raindrops/*` (create/update/delete/trash/batch/order/serialize), tags subset, outbox dispatcher, `boond reconcile` | atomic 1000-item batch; trash/restore/permanent; counts + stats in-tx; outbox event emitted once |

After C10 the P2 exit criteria are the next gate; P3 starts only when they pass.

---

## 9. Open items this plan depends on

These are decisions this chapter makes that should be confirmed in
`docs/open-questions.md` before the phase that needs them:

1. Module path (A1) — confirm the final GitHub org before C1; renames are cheap now.
2. Public-page host strategy (A9): wildcard DNS in the reference deployment, or path
   fallback everywhere? Affects P4 and the deploy docs.
3. `/render/{encodedURL}` encoding (A8): base64url vs raw; only matters for patched
   clients in P7.
4. River acceptance (A7): if the team rejects a v0 dependency, P6 starts from the SQL
   queue and River is deferred; the `Queue` interface is unchanged.
5. Whether `BOOND_MIGRATE_ON_START` may default to true for single-user deployments
   (security review, P8).
6. Whether the optional Redis limiter ships in v1 or stays build-tagged (P8).
