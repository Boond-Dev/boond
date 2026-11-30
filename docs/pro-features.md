# Non-AI Pro features: free in Boond

Boond's product rule: **every Raindrop.io Pro feature except AI/ML is free and enabled
for every user.** There is no billing, plan enforcement, or upgrade path. This chapter
maps each feature to its server behaviour, client gate, and implementation work.

## 1. Entitlement model

- `user.pro = true`, `user.proExpire = null` for every active account.
- `GET /user/subscription` returns an active "boond" entitlement:
  `{"result":true,"plan":"boond","status":"active","pro":true,"gateway":{},"links":{}}`.
- The web app gates features on `state.user.current.pro`
  (`app:src/data/selectors/user.js#L26-L27`), so `true` unlocks permanent copy,
  reminders, highlights, AI (which we hide separately), and other UI.
- There are no plan checks in handlers, no counters that block a Pro feature, and no
  `402 Payment Required` responses. Quotas are operator safety limits only.
- Features that require an external provider (cloud backups, push, social login) are
  not "Pro" in Boond; they are "configured/not configured" and return 501 if absent.

## 2. Feature matrix

| Feature | Raindrop Pro? | Client gate/evidence | Boond behaviour | Server work | Client patch needed? |
| --- | --- | --- | --- | --- | --- |
| Bookmarks, collections, tags | Free | no gate | unlimited | core CRUD | no |
| Nested collections | Free | no gate | unlimited depth | tree model | no |
| Collaborators | Free | no gate | unlimited | shares/invites | no |
| Highlights and annotations | Pro | `isPro` in highlights components; limits docs | unlimited, always on | highlights table/CRUD/export | no (`pro=true`) |
| Reminders | Pro | `isPro` in reminder form | always on; email/push job | reminder columns/jobs | no |
| Permanent copy / web archive | Pro | cache tab `isPro`; docs | always on; 70 MB/item; private | archive queue/renderer/storage | no |
| Full-text search | Pro | `config.raindrops_search_by_score`; product docs; search works for free basics | always on, includes archive/PDF/EPUB/TXT | FTS/content extraction | no |
| Broken-link checker | Pro | settings/filters; docs | always on; mode configurable | scanner job | no |
| Duplicate finder | Pro | filters; docs | always on | duplicate key/job | no |
| Automatic daily backups | Pro | backups page `isPro`; docs | opt-in scheduler; configurable interval/retention; S3 upload | backup jobs/storage/email | no |
| File uploads | 100 MB/month free, 10 GB Pro | upload UI; docs | 100 GB/user, 300 MB/file default | uploads/storage/quota | no |
| Public pages | Free | share UI | always available with verified email | SSR public pages | no |
| Covers/icons | Free/Pro mixed | cover picker | built-in catalog + uploads | cover storage/catalog | optional |
| Themes/fonts | Free | config | server stores config | config | no |
| Import/export | Free | settings | all formats | parsers/exporters | no |
| API access | Free | developer settings | OAuth/test tokens | OAuth | no |
| Cloud backups (Dropbox/GDrive/OneDrive) | Pro | backups cloud tab | OAuth providers still pending; S3 destination available | OAuth/storage adapters | provider-specific |
| S3-compatible backups (MinIO/R2/B2/Wasabi) | Pro in Boond | backups/operator config | implemented; server-side destination, retention, checksums | S3 adapter | no |
| AI suggestions/assistant | Pro | `isPro` + AI config | suggestions are rules-based; assistant removed | 501 for AI chat; `ai_suggestions=true`, `ai_assistant=false` | relabel/remove AI copy |
| MCP | Pro | MCP docs | **removed** | 501 | no |

## 3. Client gates and how they resolve

| Gate | File | Effect of `pro=true` |
| --- | --- | --- |
| `isPro` selector | `app:src/data/selectors/user.js#L26-L27` | all Pro UI unlocked |
| Cache tab | `app:src/routes/my/item/tab/cache.js#L72-L80` | shows archive |
| Reminder form | `app:src/co/bookmarks/edit/form/reminder.js#L59-L78` | shows date picker |
| Highlights | `app:src/co/highlights/items/index.js` | editing enabled |
| Suggested tags/collections | `app:src/co/bookmarks/edit/form/...` | shows suggestions (rules-based) |
| Automatic backups | `app:src/routes/settings/backups/automatic.js#L13-L25` | shows "learn more" |
| Cloud backups | `app:src/routes/settings/backups/cloud.js#L31-L47` | checkboxes enabled |
| AI settings | `app:src/routes/settings/app/ai.js` | assistant hidden via `ai_assistant=false`; suggestions flag stays true for the non-AI endpoint |
| Upgrade prompts | `app:src/co/user/upgrade/index.js` | should not appear once `pro=true`; remove in patch |

The server does not need to know about these files; it only emits `pro`, `config`, and
the relevant feature data. The client patch should remove upgrade/AI links and hard-coded
Raindrop URLs, not reimplement gating.

## 4. Feature-by-feature server behaviour

### 4.1 Web archive

- Automatically enqueue on create/update with `pleaseParse`; also a backfill for
  existing items on first boot (optional, rate-limited).
- Capture full page (text/images/formatting), strip ads/scripts, max 70 MB, 60 s.
- Store privately; `cache.status` states as in the API.
- Serve via 307 signed URL; `?json=1` and `?download`.
- No storage cap per user by default; operator can set one.
- On permanent delete, remove archive bytes.
- When an item is trashed, keep the archive (restore should preserve it); when
  permanently deleted, delete it.

### 4.2 Full-text search

- Index title/excerpt/note/URL/tags immediately.
- Index archive/PDF/EPUB/TXT/YouTube transcript asynchronously when available.
- Search content for all users, not just Pro.
- `score` ranking and `info:`/`title:`/`note:` operators.
- `lang:` facet if detection is enabled.
- No AI semantic search; exact/prefix/trigram/phrase only.

### 4.3 Broken links

- Modes: `off`, `basic`, `default`, `strict`; default `default`.
- Scheduled scan; user can change mode in settings (stored in config).
- UI filter `broken:true` and count.
- Clear on URL edit and recheck.
- Never block the app if the scanner is down.

### 4.4 Duplicates

- Canonical URL normalization.
- Filter `duplicate:true`, count, only non-canonical rows.
- Do not auto-delete; user selects.
- Recompute after create/update/delete; nightly reconciliation.

### 4.5 Highlights

- Unlimited; 100 per raindrop cap (product limit, keep for UI sanity).
- Colors enum; notes; position anchors.
- Export `.txt`/`.csv`.
- Search includes highlight text/notes.
- Global `/highlights` list.
- No Pro gate.

### 4.6 Reminders

- `reminder.date` on raindrop; timezone-aware but stored UTC.
- Job scans due reminders every minute, sends email and FCM push if configured.
- Client shows a date picker; no gate.
- Clear/update/delete via `PUT /raindrop/{id}`.
- FCM payload: `{type:"raindrop_reminder", link:"<raindrop link>", title, body}`;
  Android opens the link (`android:.../fcm/FCM.kt#L30-L44`).
- If push is not configured, email only; if neither, mark as no-op and log.

### 4.7 Automatic backups

- Daily per user if changed; 30 retained.
- Manual backup any time (rate-limited).
- HTML + CSV; optional ZIP.
- Email notification.
- No cloud destinations in v1; endpoints return 501 `not_configured` if called.
- Restore is via import (user-driven); Boond can add a "restore backup" admin tool
  later, but the API has no restore endpoint.

### 4.8 File uploads

- 300 MB per file, 100 GB per user default; configurable.
- Allowed types as in the API.
- Quota counts only uploads, not covers/archives/backups.
- Images/videos/audio/PDF/EPUB/Markdown/TXT.
- Serve with Range and download.
- Text extraction for PDF/EPUB/TXT/Markdown into search.
- No Pro check.

### 4.9 Covers/icons

- Upload covers/avatars/client icons.
- Built-in cover catalog; no third-party icon provider required.
- Public collection cover is public; user avatar public.
- If the catalog is empty, the UI still works with uploads/colors.

### 4.10 Public pages

- Free, but require verified email.
- SSR, RSS, embed, view params.
- No password protection (product limitation); operators can put a reverse-proxy auth
  in front if needed.

### 4.11 API access

- OAuth apps and test tokens for everyone.
- No paid API tier; rate limits are abuse controls.
- Developer settings still work; the UI may link to `developer.raindrop.io` (patch it).

## 5. Limits and defaults

| Limit | Boond default | Config |
| --- | --- | --- |
| Bookmarks | unlimited | — |
| Collections | unlimited | — |
| Depth | 100 | `BOOND_MAX_COLLECTION_DEPTH` |
| Tags per raindrop | 100 | — |
| Tag length | 100 | — |
| Highlights per raindrop | 100 | — |
| Collaborators per collection | unlimited (accepted) | pending email invites: 100 per collection |
| File upload / user | 100 GB | `BOOND_USER_QUOTA_BYTES` |
| Single file | 300 MB | `BOOND_MAX_UPLOAD_BYTES` |
| Import file | 300 MB | `BOOND_MAX_IMPORT_BYTES` |
| Archive / item | 70 MB | `BOOND_ARCHIVE_MAX_BYTES` |
| Backups retained | 30 | `BOOND_BACKUPS_RETAIN` |
| API rate | 120/min bearer; 600/min cookie | `BOOND_RATE_*` |
| Export | 2 GiB | `BOOND_MAX_EXPORT_BYTES` |

When a limit is exceeded:

- 413 `file_size_limit` for uploads.
- 422 `quota_exceeded` for user storage/quota.
- 400 `too_many_tags`/`too_many_highlights`.
- 429 `rate_limit`.
- Never `402`; never a plan-upgrade message. The error should tell the user which
  limit and how to contact the operator.

## 6. Billing, subscriptions, and IAP removal

- No Stripe/Paddle/RevenueCat/App Store integration.
- `GET /user/subscription` returns the free-Pro object.
- Remove/disable:
  - web settings pro pages (patch to redirect to settings),
  - upgrade banners (`co/user/upgrade`),
  - mobile IAP (`react-native-iap`), Safari in-app purchase links,
  - `pro/buy` links.
- Legacy purchase endpoints return 501 `billing_disabled`.
- Existing clients may still call `user/subscription`; return 200, not 404.
- Do not implement invoices, receipts, tax, or plan changes.

## 7. AI removal

Out of scope, and actively hidden:

- `config.ai_assistant=false` hides chat; `config.ai_suggestions=true` is kept for the
  rules-based local suggestions endpoint (no AI call).
- `/v1/ai/*`, `/v2/ai/*`, `/rest/v2/ai/*` → 501.
- No calls to OpenAI/Anthropic/Google/embedding services.
- No semantic search; `sort=score` uses lexical ranking only.
- Do not implement MCP.
- Patch client UI: remove AI settings, Stella links, "Ask AI" menus, AI upgrade prompts.
- The extension manifest/UI may still contain AI strings; patch later.

## 8. Acceptance criteria

1. A free account has `pro=true` immediately after signup.
2. Cache tab shows archives; reminders are usable; highlights are editable; duplicate
   and broken filters appear after data exists.
3. Full-text search returns items whose content contains the query.
4. Automatic backups run daily and are downloadable.
5. A 200 MB file uploads successfully; a 301 MB file returns 413.
6. No billing/upgrade UI is reachable; no 402 responses.
7. AI endpoints return 501; no outbound AI requests appear in logs/metrics.
8. `GET /user/subscription` works and does not gate any feature.
9. All operator quotas are configurable and produce clear errors, not paywalls.
