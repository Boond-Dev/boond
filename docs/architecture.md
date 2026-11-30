# Reconstructed Raindrop.io architecture and Boond target

This chapter reconstructs the server-side architecture that must exist behind the
Raindrop.io clients, separates evidence from inference, and defines the architecture
Boond should build instead. It is not a claim that Raindrop.io uses these exact
services. It is a behavioural reconstruction: what the clients force the backend to do.

> **Implementation status (2026-11-30):** the server, web client, extensions, admin
> console, lossless backups, automatic/S3 backups, duplicate detection, SMTP, favicon,
> and render proxy are implemented. Reminder push/email, broken-link scanning,
> rendered-content search, social sign-in, and Dropbox/GDrive/OneDrive OAuth backups
> remain deferred. This chapter describes the target architecture, not every current
> implementation detail.

## 1. Evidence base

| Observation | Evidence | What it proves |
| --- | --- | --- |
| API calls go to `https://api.raindrop.io/v1/` | `app:src/data/constants/app.js#L13`; `android:src/data/constants/app.js#L13` | Dedicated API origin, path-versioned |
| Public docs use `https://api.raindrop.io/rest/v1/…` | `developer-site/README.md#L15-L25`, endpoint pages | A second path alias exists |
| Static web app hosted on Vercel, with rewrites for app routes | `app:vercel.json#L1-L29` | The web shell is a static SPA, not server-rendered |
| `app.raindrop.io` is the app origin; `api.raindrop.io` is separate | `app:src/data/constants/app.js#L2-L13` | Cross-origin cookie/CORS design is intentional |
| Android comment: API is on DigitalOcean App Platform behind Cloudflare | `android:android/app/src/main/java/io/raindrop/raindropio/NetworkGuard.kt#L18-L29` | Hosting/CDN stack and bot handling |
| Uploaded files live under `https://up.raindrop.io/…` | `developer-site/v1/raindrops/single.md#L156-L171` | Separate media origin/object storage/CDN |
| Thumbnails/favicons use `https://rdl.ink`; legacy `https://stella.raindrop.io` | `app:src/data/constants/app.js#L5-L7`; `app:src/data/modules/format/thumb.js`; `app:src/data/modules/format/favicon.js` | Separate rendering/favicon workers and a migration from `stella` |
| Public pages use `https://{username}.raindrop.page/…` | `app:src/co/collections/sharing/public/link.js#L12`; help centre | Wildcard-subdomain public site with SSR/edge rendering |
| Error strings are Mongoose-style (`Collection validation failed…`, `User validation failed…`) | `developer-site/v1/collections/methods.md#L167-L174`; `v1/user/authenticated.md#L163-L168` | Primary store is likely MongoDB/Mongoose |
| Object-like IDs for highlights, backups, OAuth clients; integer IDs for core entities | `developer-site/v1/highlights.md#L4`; `v1/backups.md#L10-L22`; `v1/collections/README.md#L15-L18` | Mixed ID strategy consistent with MongoDB ObjectIds for some collections and numeric IDs for others |
| `lastAction` + `version` are fetched before list reloads | `app:src/data/sagas/bookmarks/space.js#L34-L53`; `filters.js#L63-L85` | A per-collection change token exists and is used for client cache invalidation |
| `pleaseParse` triggers background metadata extraction | `developer-site/v1/raindrops/single.md#L36-L51`; `app:src/data/sagas/bookmarks/single.js#L79-L98` | Async parse queue/worker |
| `cover:"<screenshot>"` requests a screenshot | `app:src/data/sagas/bookmarks/single.js#L274-L311`; `multiple.md#L97` | Async headless-browser/screenshot service |
| `cache.status` has async states (`retry`, `failed`, `invalid-*`) | `developer-site/v1/raindrops/README.md#L34-L36` | Async archive/cache pipeline with retries and failure classes |
| `PUT /import/file` parses a whole bookmark file synchronously into a tree | `developer-site/v1/import.md#L126-L198`; `app:src/data/sagas/import.js#L13-L32` | Parser service/module, possibly in-process |
| Backups are generated asynchronously and emailed | `developer-site/v1/backups.md#L41-L52`; help centre | Job queue + artifact storage + email |
| Broken links and duplicates are facets with counts | `developer-site/v1/filters.md#L11-L20`; help centre | Periodic scanners/aggregators |
| Sharing is per-collection with inherited nested access | `developer-site/v1/collections/sharing.md`; help centre | ACL model and recursive permission checks |
| Cookies are used by web/extension/desktop; bearer by API/mobile | `app:src/data/modules/api.js#L173-L176`; `developer-site/v1/authentication/calls.md` | Dual authentication, shared user identity |
| Desktop login hands off a JWT to `rnio://account/jwt` | `app:src/routes/account/electron/index.js#L30`; `desktop:src/deeplink.mjs` | Short-lived signed handoff token |
| Mobile registers an FCM token | `android:src/push-notifications.js#L13-L16` | Device token registry + push sender |
| Mobile native auth calls `auth/{provider}/native?...` | `android:src/data/sagas/user.js#L137-L150`; `screens/auth/native/google.js`; `apple.ios.js` | Provider token verification endpoints |
| AI is a separate host (`beta-ai.raindrop.io`) and MCP is `/rest/v2/ai/mcp` | `app:src/data/constants/app.js#L19`; `developer-site/mcp/README.md#L16` | AI is a separate service, not part of the core API |

## 2. Reconstructed topology

```
                             ┌────────────────────────────┐
  app.raindrop.io ──────────►│ Vercel static SPA          │
  (HTML/JS/CSS)              │ rewrites: /my, /settings…  │
                             └─────────────┬──────────────┘
                                           │ fetch credentials: include
                                           ▼
  api.raindrop.io ──────────►┌────────────────────────────┐
  /v1, /rest/v1              │ Cloudflare / DO App Platform│
                             │ API (Node.js, likely)       │
                             └───┬────────┬────────┬───────┘
                                 │        │        │
                    ┌────────────▼─┐  ┌───▼────┐  ┌▼──────────────┐
                    │ MongoDB      │  │ Redis  │  │ Object storage │
                    │ primary data │  │ cache/ │  │ (Spaces/S3) +  │
                    │ + indexes    │  │ queues │  │ CDN up.raindrop│
                    └──────────────┘  └───┬────┘  └────────────────┘
                                          │
              ┌───────────────────────────┼───────────────────────────┐
              ▼                           ▼                           ▼
     ┌─────────────────┐        ┌─────────────────┐        ┌─────────────────┐
     │ Parse/worker    │        │ Archive/        │        │ Import/export/  │
     │ metadata, links │        │ screenshot      │        │ backup workers  │
     └─────────────────┘        └─────────────────┘        └─────────────────┘
              │                           │                           │
              ▼                           ▼                           ▼
     ┌─────────────────┐        ┌─────────────────┐        ┌─────────────────┐
     │ rdl.ink         │        │ S3/CDN          │        │ SMTP/email      │
     │ favicon/render  │        │ archives, media │        │ notifications   │
     └─────────────────┘        └─────────────────┘        └─────────────────┘

  *.raindrop.page ──────────► public-page renderer (edge/SSR) ──► public data
  beta-ai.raindrop.io ──────► AI service (out of scope)
```

### Confidence

| Claim | Confidence | Basis |
| --- | --- | --- |
| API is a dedicated origin behind Cloudflare/DO App Platform | high | explicit Android source comment |
| Static web is Vercel | high | `vercel.json` |
| Primary store is MongoDB | high | Mongoose-style validation errors; ObjectId IDs |
| Object storage/CDN exists for uploads and archives | high | `up.raindrop.io` URLs; cache redirects to S3 |
| Separate render/favicon workers | high | `rdl.ink` constants and format helpers |
| Async queue exists | high | `pleaseParse`, cache states, backup email |
| Search engine is Elasticsearch/Atlas Search | medium | full-text/cached-content search at scale; not observable |
| Redis is used for cache/queues | medium | typical for this stack; not observable |
| Public pages are SSR/edge-rendered | high | wildcard subdomains, SEO, `/view/` paths, RSS |
| Billing is external (Stripe/Paddle/App Store) | medium | `subscription.gateway`, IAP code; not needed |
| AI is a separate service | high | separate host and v2 MCP path |

## 3. Request path and cross-cutting layers

### 3.1 Edge

- TLS terminators, bot management, and rate limiting at Cloudflare. The Android
  client sends a custom User-Agent specifically because Cloudflare's bot scoring
  intermittently 403s `okhttp` (`NetworkGuard.kt#L18-L29`).
- The edge forwards `X-Forwarded-For`, `X-Forwarded-Proto`, and the original `Host`.
- CORS is handled by the API, not only the edge, because the docs advertise
  credentials and exposed rate-limit headers (`developer-site/README.md#L69-L80`).

### 3.2 API process

A typical Node.js API with:

- router/middleware (body parsing, cookies, CORS, auth, rate limit);
- controllers for auth, users, collections, raindrops, tags, filters, imports,
  exports, backups, OAuth apps, sharing, uploads, cache/preview;
- Mongoose models for the core entities;
- a queue producer for parse/archive/screenshot/import/backup jobs;
- an S3 client for uploads and archives;
- an email client for verification, password reset, invites, backup notifications,
  reminders.

The `/v1/...` alias used by all official clients is served directly. The documented
`/rest/v1/...` is either a second mount or an edge rewrite; Boond serves both directly.

### 3.3 Data access

The validation prose leaks Mongoose:

- `Collection validation failed: view: \`bla\` is not a valid enum value for path \`view\`.`
  (`developer-site/v1/collections/methods.md#L167-L174`)
- `User validation failed: config.raindrops_sort: \`1\` is not a valid enum value…`
  (`v1/user/authenticated.md#L163-L168`)

This implies schema validation at the ODM layer, enum constraints, and error messages
formatted from validator paths. Boond should not reproduce the prose, only the status
and a field-oriented `error` code.

### 3.4 Sessions and tokens

- Cookie sessions for the browser app, extension, desktop, and mobile WebView.
  `credentials: include` is explicit (`app:src/data/modules/api.js#L173-L176`).
- Bearer tokens for public API clients and OAuth apps.
- A user can have multiple sessions and tokens; logout has an "all" mode
  (`app:src/data/sagas/user.js#L204-L215`).
- Login form posts directly to the API origin, so the API sets a cookie on
  `.raindrop.io` (parent domain); this is why the app and API can be different hosts.
- The extension's Safari cookie fix copies cookies for both the apex and API hosts
  (`app:src/target/extension/background/fix-safari-profile-cookies.js#L23-L26`),
  confirming a parent-domain cookie design.

## 4. Service responsibilities

### 4.1 Identity/auth

- Email/password, Google, Apple, TOTP, recovery codes, email verification, password
  reset.
- Session store; token store; OAuth clients/codes/tokens; test tokens.
- Desktop JWT handoff.
- Rate limiting per account/IP for login and TOTP.

### 4.2 Users/profile

- Username, display name, avatar, email, config, groups, file quota.
- Public projection by username.
- Account deletion.
- Provider connections (Google/Apple sign-in, Dropbox/GDrive/OneDrive backup).

### 4.3 Collections/permissions

- Nested tree, root grouping/order, per-user view/expanded state, counts.
- Sharing and invitations; public flag/slug.
- The permission resolver is the most critical shared component: every read/write,
  list, export, public page, search, and job uses it.
- Root order is per-user; a shared collection's position is independent for each
  collaborator. Do not store root order on the collection.

### 4.4 Raindrops

- CRUD, move, reorder, trash/restore, batch operations.
- Tags, highlights, reminders, covers, media, files.
- Duplicate key computation, canonical duplicate assignment.
- Cache/archive status fields.
- `creatorRef` on shared items.

### 4.5 Search/filters

- Full-text matching over title/excerpt/note/URL/tags and (Pro) archive/PDF content.
- Filter aggregation for the sidebar.
- Sorting/ranking and pagination.
- Duplicate and broken facets.

At Raindrop scale, this is likely an external search index (Elasticsearch/OpenSearch or
MongoDB Atlas Search) rather than `$text` on the primary. The clients cannot tell, so
Boond starts with PostgreSQL FTS and keeps an interface for an external engine.

### 4.6 Link parser

Fetches and parses URLs for `pleaseParse` and `import/url/parse`. Extracts title,
description, OpenGraph/Twitter metadata, canonical URL, images, site name, type, and
article content. Runs in a worker to isolate failures and enforce SSRF/timeouts.

### 4.7 Screenshot/render

`rdl.ink` serves `/favicon/{domain}` and `/render/{encodedURL}`; `cover:"<screenshot>"`
and media `<screenshot>` placeholders request a capture. This is a headless browser
service (or an external screenshot API) with cache/storage. Boond can make it optional.

### 4.8 Archive/permanent copy

Captures a page into a single-file HTML/WARC, strips scripts/ads, stores it in object
storage, and tracks `cache.status`. The 70 MB per-item limit and 1,000-per-30-minute
backfill rate are documented product behaviour. It is a queue with retries and
distinct failure classes.

### 4.9 Broken-link checker

Periodic HEAD/GET checks, with modes basic/default/strict. The result is a boolean and
a timestamp; the filter aggregate counts broken items. Needs concurrency limits and
per-host backoff.

### 4.10 Duplicate finder

Canonical URL grouping, with exact-URL matching after normalization; duplicates are
all but the canonical. The duplicate list excludes the original by design. Recompute
asynchronously; update `duplicate` and the `duplicates.count` facet.

### 4.11 Import

Synchronous file parsing into a folder/bookmark tree (HTML, CSV, TXT, JSON, ENEX), plus
URL existence checks. The client persists the tree itself, so the server's import
surface is mostly a parser and metadata service.

### 4.12 Export/backup

Streaming exports (HTML/CSV/TXT/ZIP). Full-account backups are generated async,
stored, emailed, retained (30), and downloadable as HTML/CSV. Boond adds ZIP optionally.

### 4.13 Email/push

- Verification, password reset, invitations, backup-ready, reminders.
- FCM/APNs push for reminders; mobile registers an FCM token.
- SMTP/API relay; templates; retries; bounce handling (minimal).

### 4.14 Billing (out of scope)

The app has subscription UI and mobile IAP checks. Boond replaces this with a constant
free-Pro entitlement and no billing service.

### 4.15 AI (out of scope)

Separate host `beta-ai.raindrop.io`, `/rest/v2/ai/mcp`, semantic search, suggestions,
and Stella. Boond returns 501 and sets config flags false. No outbound AI calls.

## 5. Asynchronous pipelines

### 5.1 Parse pipeline

```
create/update raindrop with pleaseParse
  → transaction: write item + outbox(parse)
  → dispatcher: enqueue parse job (dedupe by raindrop id + link hash)
  → worker: fetch URL (SSRF-safe), parse metadata
  → transaction: update title/excerpt/media/cover/type only if empty or forced
                bump updated_at? (not lastUpdate for background parse? see below)
                outbox(search_update, archive, screenshot)
```

Semantics:

- On create, background parse fills empty fields only. It MUST NOT overwrite a user's
  explicit title/excerpt/cover.
- On reparse (`pleaseParse` on update, or `BOOKMARK_REPARSE`), it replaces metadata
  fields and clears old media/cover as requested by the client.
- `lastUpdate` changes when the user edits; background parse SHOULD NOT bump it, or
  the UI's "recently updated" sort would churn. Use `metadata_updated_at` separately if
  needed.
- The reply to create/update is immediate; parsing may finish later.
- Deduplicate jobs by `(raindrop_id, link_hash, requested_at)`; a newer request cancels
  or supersedes an older one.
- Retries: transient network 5xx/timeouts with exponential backoff up to 8 attempts;
  permanent 4xx/invalid URL fails quickly.

### 5.2 Archive pipeline

```
outbox(archive) → job
  → fetch full page (browser or HTTP)
  → sanitize, inline/stash assets, enforce 70 MB / 60 s
  → write object storage
  → transaction: archives row + raindrops.cache_status/size/created
  → outbox(search_update(content_text))
```

Status transitions:

```
(none) --enqueue--> retry --success--> ready
                      │
                      ├─ 4xx/blocked ──► failed
                      ├─ DNS/connect ──► invalid-origin
                      ├─ timeout ──────► invalid-timeout
                      └─ >70 MB ───────► invalid-size
```

Retries: `retry` for transient errors, backoff 1m, 5m, 30m, 2h, 12h; max 5. Failed
items may be retried weekly. A bookmark in Trash is not archived; deleting a raindrop
deletes its archive object.

### 5.3 Screenshot pipeline

`cover:"<screenshot>"` or `media` placeholder → job → headless browser at 1200×630 →
store → update `cover` and prepend `media` entry. Deduplicate by raindrop ID and link;
one pending job per item. Failure sets a flag but does not block the item.

### 5.4 Broken-link checker

Periodic scheduler scans active items in batches, honoring `config.broken_level`:

- `off`: no checks.
- `basic`: only 404/410.
- `default`: basic + DNS/connection failures.
- `strict`: default + 5xx, timeouts, too many redirects.

Store `broken`, `broken_checked_at`; update filter counts. Backoff per host; cap
concurrency; never check private/local addresses.

### 5.5 Duplicate detection

On create/update/move, compute `duplicate_key`; periodically group by
`(owner_id, duplicate_key)` and set `duplicate_of` to the oldest item. Only active items
in the same owner's accessible library; shared items are de-duplicated from the owner's
perspective. Update `duplicates.count` and filter facets. Race: concurrent creates can
both be canonical; the next run resolves deterministically by `(created_at, id)`.

### 5.6 Backup pipeline

```
GET /backup → outbox(backup) → job
  → snapshot rows (repeatable read)
  → generate HTML + CSV
  → store artifacts
  → backups.status=ready
  → email user
  → retention job deletes >30
```

Daily scheduler creates one backup per user if `changedBookmarksDate` advanced; unique
`(user_id, date)` to avoid duplicates. Manual requests are rate-limited.

### 5.7 Import parsing

Synchronous in the request for compatibility, CPU-bound. Use a worker pool with a
semaphore (max N concurrent, default 2), a 120 s timeout, 300 MB upload limit, and
zip-bomb guards. Parsers are pure functions over `io.Reader`, unit-tested against
fixtures. For large files, stream and build the tree with bounded memory (100k nodes).

## 6. `lastAction` and client cache invalidation

The clients fetch `GET /collection/{id}/lastAction` before loading a list and skip the
list request if both `lastAction` and `version` match the cached values
(`app:src/data/sagas/bookmarks/space.js#L82-L93`; `filters.js#L63-L85`).

Design:

- Global `last_action_seq` sequence. Every mutation that affects a list calls
  `nextval` and writes the value to `users.last_action` and affected
  `collections.last_action`.
- `lastAction` wire token = `<collection.updated_at RFC3339>:<last_action>`; for `0`,
  use `<user.updated_at>:<user.last_action>`.
- `version` = per-collection `version` integer as a string, or a hash of
  `(count, updated_at, sharing_updated_at, public)`. Increment on any change.
- Sharing a collection bumps the token for the collection and all descendants, and for
  the affected users' global token.
- Tag-only changes and count-only changes bump too, because the sidebar/filters change.
- A background parse that only fills empty metadata SHOULD bump the collection token
  (the item changed) but SHOULD NOT bump `lastUpdate` for sort purposes; clients that
  cached the list will reload and see the new title.
- The client compares strings; any opaque values work. Keep them stable between
  mutations.
- Do not rely on `updated_at` alone: timestamp resolution and transactions can produce
  equal values. Always include the sequence.

## 7. Counts and stats consistency

Denormalized values:

- `collections.count`: direct active raindrops.
- `user_stats.all_count`: all active except Trash.
- `user_stats.unsorted_count`: `collection_id=-1`.
- `user_stats.trash_count`: `collection_id=-99`.
- tag counts.
- `duplicates_count`, `broken_count`.

Rules:

1. In a mutation transaction, update affected counts by the exact delta (`+1`, `-1`,
   moved pairs). This is fast and correct under row locks.
2. For bulk operations, recompute affected rows with `UPDATE … SET count = (SELECT …)`
   inside the transaction; cap at a few thousand, otherwise mark dirty.
3. A `stats_dirty` table/flag plus a reconciliation worker recomputes from source when
   deltas are uncertain (crash, manual DB edit, import).
4. A nightly full reconcile verifies and fixes all counts; emit metrics for drift.
5. Reads may use cached counts. After a mutation response, the client immediately
   reloads the collection and stats; the transaction must have committed the new counts
   before the response, or the read-after-write will be stale. Use synchronous updates
   for single-item mutations.
6. Collection deletion moves items to Trash in bulk; recompute affected counts and
   stats in the same transaction.

## 8. Multi-tenancy and permissions

Raindrop is multi-tenant by `user_id`. Boond MUST scope every query by an access
predicate, not by trusting a path ID.

- Owned data: `owner_id = current_user`.
- Shared data: collections reachable through `collection_shares` and their descendants.
- Public data: `public=true` and owner email verified, for read-only GETs and public
  pages.
- System collections: derived from the accessible set.

The canonical policy:

```
can_read(user, collection):
  collection.owner_id == user.id
  or effective_role(user, collection) >= viewer
  or (collection.public and owner.email_confirmed)

can_write(user, collection):
  collection.owner_id == user.id
  or effective_role(user, collection) == member

can_manage(user, collection):
  collection.owner_id == user.id

effective_role(user, collection):
  if owner: owner
  max(role of share on collection or any ancestor)
```

Write a single SQL predicate/CTE and reuse it. For list endpoints, resolve the set of
accessible collection IDs once per request, then filter raindrops by
`collection_id = ANY($ids)`. Never loop queries per item.

Public pages apply an additional filter. By default (`BOOND_PUBLIC_DESCENDANTS=inherit`)
a public parent exposes all descendants, matching the product's "nested collections are
included automatically" rule. A child's `public=false` does not hide it. Operators can
set `explicit` to require every descendant to be independently public; document the
trade-off. Apply the same predicate to the page, tree, RSS, sitemap, and anonymous API
reads so they cannot diverge.

## 9. Storage and media

Raindrop separates:

- **Core data** (MongoDB) — users, collections, raindrops, tags, shares, tokens.
- **Object storage** — uploaded files, covers, avatars, archives, backups.
- **CDN** — `up.raindrop.io`, public page assets, thumbnails.
- **Search index** — full text and filters.
- **Cache/queue** — sessions? rate limits? jobs.

Boond uses:

- PostgreSQL for all relational data, FTS, and the job queue (River).
- Local disk or S3-compatible storage behind a `/media` handler.
- No Redis by default; an optional Redis adapter for multi-instance rate limits and
  hot caches.
- Optional headless Chromium for screenshots/archives; if absent, statuses are
  `failed` with a clear operator message.

This preserves the client contract: absolute URLs, `up.`-style media, 307 cache
redirects, and immutable caching.

## 10. Boond target architecture

### 10.1 Modular monolith

```mermaid
flowchart TB
  subgraph Edge
    RP[Reverse proxy / TLS]
  end
  subgraph Boond["boond (single Go binary)"]
    HTTP[HTTP API + middleware]
    PUB[Public page renderer]
    MEDIA[Media handler]
    AUTH[Auth service]
    USERS[User service]
    COLL[Collection service]
    DROPS[Raindrop service]
    TAGS[Tag/filter service]
    SHARE[Sharing service]
    SEARCH[Search service]
    JOBS[Job dispatcher + workers]
    MAIL[Mailer]
  end
  PG[(PostgreSQL)]
  OBJ[(Object storage)]
  SMTP[(SMTP)]
  BROWSER[Headless browser optional]
  RP --> HTTP
  RP --> PUB
  RP --> MEDIA
  HTTP --> AUTH & USERS & COLL & DROPS & TAGS & SHARE & SEARCH
  PUB --> COLL & DROPS
  MEDIA --> OBJ
  AUTH --> PG
  USERS --> PG
  COLL --> PG
  DROPS --> PG
  TAGS --> PG
  SHARE --> PG
  SEARCH --> PG
  JOBS --> PG
  JOBS --> OBJ
  JOBS --> BROWSER
  JOBS --> SMTP
  MAIL --> SMTP
```

Why a monolith:

- The legacy system's boundaries are not observable; copying them would add operational
  cost without compatibility benefit.
- Transactions across collections/raindrops/tags/counts are much simpler in one
  database.
- Background work shares the same models and policy; a separate service would duplicate
  them.
- A single binary is the easiest self-hosted deployment.

### 10.2 Package boundaries

```
cmd/boond/            main, subcommands (serve, worker, migrate, reconcile, admin)
internal/config/      env/file config, validation
internal/httpapi/     router, middleware, handlers, DTOs
internal/auth/        sessions, passwords, TOTP, OAuth, JWT
internal/users/       user/profile/config/groups
internal/collections/ tree, access, sharing, public pages
internal/raindrops/   CRUD, batch, trash, order, duplicates
internal/tags/        tag aggregate, rename/merge
internal/search/      parser, SQL builder, ranking, filter facets
internal/media/       uploads, images, object storage, signed URLs
internal/parser/      URL metadata, readability, import formats
internal/jobs/        queue, workers, scheduler, outbox
internal/mail/        templates, SMTP
internal/store/       pgx/sqlc queries, migrations
internal/views/       html/template public pages, RSS, reader
```

Dependencies point inward: handlers → services → store; jobs and public pages call the
same services. No service imports `httpapi`. `store` exposes interfaces to allow
testing.

### 10.3 Request lifecycle

1. Reverse proxy → Go `net/http`.
2. Request ID, recovery, access log, metrics.
3. Body limit and decompression guard.
4. CORS; preflight short-circuit.
5. Route match; auth middleware (cookie/bearer) resolves principal.
6. Rate limit (user/IP) and CSRF for cookie mutations.
7. Handler decodes/validates, calls service.
8. Service transaction: permission check, mutation, counts, outbox, lastAction.
9. Commit; dispatcher notified (in-process channel or polling).
10. Handler serializes the wire DTO; never expose DB structs directly.
11. Async side effects run after commit.

### 10.4 Failure domains

- Database down: 503; no writes.
- Object storage down: uploads fail 503; existing metadata reads still work; archive
  jobs retry.
- SMTP down: user operations still succeed; email jobs retry.
- Browser/renderer down: screenshots/archives fail with `failed`; the rest works.
- Search index lag: list/search may be stale; return correct results from SQL fallback
  for short queries; expose metrics.

### 10.5 Scaling

- API: stateless, scale horizontally behind a load balancer. Sessions in PostgreSQL.
- Workers: scale horizontally; `FOR UPDATE SKIP LOCKED`/River locks.
- PostgreSQL: primary + read replicas; FTS on the primary; move to external search when
  query latency or index size demands.
- Object storage: S3/CDN for scale; local disk for single-node.
- Rate limits: in-process per instance by default; Redis for global accuracy.

## 11. What not to copy from Raindrop.io

- MongoDB/Mongoose. Use PostgreSQL and explicit constraints.
- Integer-vs-ObjectId inconsistency. Keep the wire types but use a coherent generator.
- The undocumented mix of validation errors. Emit stable codes and a helpful message.
- The lack of restore semantics. Boond explicitly supports restore.
- The legacy `GET /backup` side effect. Keep the endpoint for compatibility but add a
  confirmation/rate limit and a JSON alternative.
- Microservice boundaries that are invisible to clients.
- AI/ML services entirely.

## 12. Operational assumptions

- Single-tenant or small multi-tenant instance; no per-user database sharding.
- Backups of PostgreSQL + object storage are the operator's responsibility; Boond's
  "backup" feature is user-facing export, not infrastructure backup.
- Metrics: request rate/latency/errors, job queue depth/age/failures, DB pool, storage
  bytes, cache hit rate, search latency.
- Logs: structured, request-scoped, no secrets.
- Migrations run at startup only when explicitly enabled; otherwise a separate step.
- Health/readiness checks gate deploys.

## 13. Open architecture questions

1. Is the production search engine Atlas Search or Elasticsearch? Does it affect
   ranking/operators? Boond uses PostgreSQL FTS and documents differences.
2. Does Raindrop store archives as single-file HTML, WARC, or a custom bundle? Boond
   chooses sanitized single-file HTML with rewritten assets; the client only needs a
   navigable page and a download.
3. Are screenshots generated by a third-party service? Boond makes this pluggable.
4. Is `lastAction` a timestamp, ObjectId, or revision? Clients only compare; Boond uses
   an opaque sequence token.
5. Does the legacy server enforce collection counts synchronously? Boond does for
   single mutations to satisfy read-after-write.
6. Are shared descendants materialized or inherited? Boond inherits; verify against
   live behaviour if a test account becomes available.
