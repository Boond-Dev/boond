# Boond spec review (adversarial)

Reviewed: `SPEC.md` (1714 lines), all 10 files in `docs/`, `research/api-docs.md`, and the
`app`/`android` data call sites under `_refs/`. No files modified; no git used.
`_refs/desktop/src` contains only `webview/` (submodule not populated), so desktop claims
in SPEC §13.2 and `docs/client-compatibility.md` §§1.2, 9 are unverifiable here.
`docs/README.md:19-21` lists `implementation-plan.md`, `testing.md`, `open-questions.md`;
none exist, and SPEC §§15/16.2 link them.

## 0. Blockers (fix before implementation starts)

1. `/import/file` and `/user/avatar` methods: SPEC §7.7/§7.2 say `POST`, SPEC §8.11 says
   `PUT`, both clients send **PUT** (`app:src/data/modules/api.js#L66-L84` is the only
   upload helper; `app:src/data/sagas/import.js#L17`, `app:src/data/sagas/user.js#L95`).
2. `POST /raindrops` 1000 items vs SPEC §4.1 10 MiB JSON body limit (§8.1, `app:.../single.js#L123-L132`).
3. Batch select-all contract: client sends `dangerAll=true` with **no `ids` and no
   `search`**, and always sends `perpage=40` (`app:src/data/sagas/bookmarks/selectMode.js#L202-L231`),
   contradicting `docs/api-reference.md:698-701` and SPEC §8.3's "unless the query is empty".
4. Public descendant privacy is stated as MUST in SPEC §9 but as "inherit by default" in
   `docs/sharing-public.md:141-149`, and SPEC §16.2 lists it as an open question.
5. `GET /backup` response shape (JSON vs plain text) and `GET /user/remove` semantics
   (immediate delete vs confirmation page vs 7-day grace) have three incompatible answers.
6. `PUT /oauth/client/{id}/revoke` is called by a non-owner to disconnect a connection
   (`app:src/routes/settings/integrations/connections/index.js#L24`) but documented as
   revoking all tokens for the app (`docs/api-reference.md:369-371`) — a security decision.
7. `GET /raindrops/links` truncation (SPEC §8.16) silently breaks the extension's
   saved-state check; there is no paging protocol and no client fallback.
8. `config.ai_suggestions=false` (SPEC §1.2/§6.6) hides the non-AI suggestion UI, because
   the web app gates it on `ai_suggestions`, not `pro` alone
   (`app:src/co/bookmarks/edit/form/tags/suggested.js#L29,L44`;
   `.../collection/suggested.js#L41,L56`), contradicting SPEC §8.17.

## 1. SPEC vs docs contradictions

| # | Area | SPEC | Chapter | Ruling / fix |
|---|---|---|---|---|
| 1 | Upload method | §7.2 `POST /user/avatar`; §7.7 `POST /import/file` | `api-reference.md:242,881` POST; `storage-media.md:180` PUT avatar | Client = PUT for all uploads (`api.js#L66-L84`). Keep PUT; accept POST as alias |
| 2 | OAuth `expires` | §4.2 `"expires":1209599768000` (ms) | `api-reference.md:411-416` seconds (`1209599000`); `api-docs.md:270-273` docs say ms, value is seconds | Emit seconds per api-reference; delete the 2018-valued example |
| 3 | OAuth consent | §5.6 defines only `GET /oauth/authorize` | `auth-security.md:256-259` requires a `POST /oauth/authorize` with `decision` + CSRF token | SPEC must define the POST and its CSRF token; api-reference §4.10 must list it |
| 4 | OAuth authorize status | §5.6 "redirect with code" (no code) | `api-docs.md:296-299` docs use 307 | State 303 (or 307) explicitly |
| 5 | TFA attempt limits | §5.5 "5 per 5 min per account, then 423/429" | `auth-security.md:169` 5/challenge + 10/account/15 min; `api-reference.md:174` 5 then 15-min lock | One rule; chapters disagree with each other too |
| 6 | Backup trigger | §8.10 `{result:true}` JSON | `api-reference.md:925-936` `text/plain`; `import-export.md:267` "plain-text or JSON" | Client ignores the body (`user.js#L221-L230`). Pick text/plain default + JSON via `Accept`, update SPEC |
| 7 | Backup list fields | §8.10 `_id,created,status,size` | `api-docs.md:275-278` docs: `_id,created` only; `api-reference.md:917-923` adds `format,size` | Additive; client uses `_id`/`created` (`settings/backups/files/item.js`). Tie `size`/`format` to artifact rows |
| 8 | Backup zip | §8.10 "optional zip"; §16.2 open question | `api-docs.md:459` docs have no zip; `import-export.md:300` optional | Decide: no zip in v1, or always generate; remove duplication |
| 9 | Account deletion | §7.2 "GET /user/remove deletes" | `api-reference.md:295-307` confirmation page + POST; `auth-security.md:346-349` one-shot guard; `data-model.md:815` 7-day purge | Define one flow: GET renders confirm, POST schedules purge, 303 back |
| 10 | No-write status | §4.3/§5.9: inaccessible → 404 | `api-reference.md:984` "403 no write access" in CRUD matrix | 404 for unreadable; 403 only for readable-but-not-writable actions (e.g. viewer edit) |
| 11 | Batch selector | §8.3 `dangerAll` = current search scope "unless query is empty" | `api-reference.md:698-701` require `ids` or `search`; `api-docs.md:684-685` reject empty selector | Client sends neither; `dangerAll` + space scope must mean all items in the space |
| 12 | `PUT /collections` dispatch | §8.6 lists `expanded`/`sort`/`view` with no precedence | `api-reference.md:500-508` apply in order; `api-docs.md:681` 400 if both | Accept combinations in fixed order; only 400 when empty |
| 13 | `type` enum | §6.3 + `search.md:67` include `book` | `api-docs.md:146` docs list 6 values (no `book`) | Keep 7 (files map EPUB→book, `storage-media.md:122`); note as superset |
| 15 | `perpage` default | §4.6 default 25, max 50 | `api-docs.md:375-386` docs: no default; recommends 50 | Define 25 for raindrops and highlights or 50; client always sends 40 |
| 16 | Sort aliases | §8.5: "`-sort` deprecated but MUST be accepted as an alias for `-sort`" (self-referential) | `api-docs.md:390-396` docs manual sort is `-sort`; client map uses `sort` (`blankSpace.js#L17-L26`) | Rewrite: `sort` = manual asc, `-sort` = manual desc, both valid; drop the sentence |
| 17 | `tagsSort` default | §8.14 default `-count`; §6.6 `tags_sort` default `_id` | `api-docs.md:252` docs default `-count` | Server default `-count`; config default `_id` (client always sends it, `filters.js#L91-L99`) |
| 18 | Import formats | §8.9 has no ZIP import | `import-export.md:29,208-216` supports ZIP | Remove ZIP import or add it to §8.9 with limits |
| 19 | Import errors | §8.9 "413/422"; §4.3 422 semantic | `api-reference.md:896-897` 422 `file_invalid`, 413; `import-export.md:318-330` 422 `parse_timeout`/`file_invalid` | One table: 413 size, 422 unsupported/parse_failed, 504 timeout |
| 20 | Publish verification | §5.4/§5.9 verify at read time | `api-reference.md:451-469` 422 `email_unverified` at create/update; `sharing-public.md:137` 422 on publish | Return 422 on `public:true` and also hide unverified pages |
| 21 | Archive cache initial state | §6.3 "cache omitted until a copy exists"; §8.12 "absent → retry" | `data-model.md:519` archives default `retry` | Define: no `archives` row until first capture; wire `cache` absent until retry begins |
| 22 | `lastAction` scope | §8.13 documents `0` global only | Client also calls `-99` (`filters.js#L68`, `space.js#L38`) | Serve `0`, `-1`, `-99`, and positive IDs |
| 23 | Public page paths | §3.3 `/{username}/{slug-or-id}`; §9 fallback `/p/{username}/{...}` | `sharing-public.md:154-162` subdomain + `/p/...` only | Serve both; list every alias in §3.3 |
| 24 | Embed framing | §9 `X-Frame-Options: ALLOWALL` | `auth-security.md:461` `X-Frame-Options: DENY` except `/share`; CSP in `sharing-public.md:211` | `ALLOWALL` is not a valid XFO value; use CSP `frame-ancestors *` only |
| 25 | Invite caps | §6.8 none | `api-reference.md:582` 100 pending; `sharing-public.md:91` 100; `pro-features.md:169` 1000 collaborators | One number table; remove "unlimited/1000/100" spread |
| 26 | Sharing role powers | §5.9 owner-only invite | `api-docs.md:236` docs: `member` = "write + **may invite**" | State the divergence explicitly (product docs vs server) |
| 28 | SSRF redirect cap | §8.9 max 10 redirects | `auth-security.md:360` max 5 | 5 everywhere |
| 29 | Chapter links | §15 `implementation-plan.md`, §16.2 `open-questions.md` | Files absent under `docs/` | Add them or drop the links |

## 2. Claims contradicted by `api-docs.md` or client code

1. **`POST /import/file`** (SPEC §7.7, `api-reference.md:881`) — client calls it with PUT
   (`app:src/data/modules/api.js#L75`, `sagas/import.js#L17`). Same for `/user/avatar`
   (`sagas/user.js#L95`) and confirm `PUT /oauth/client/{id}/icon` (`sagas/oauth.js#L126`).
2. **`POST /raindrops` atomicity/max** (SPEC §8.1) — client chunks 999 and, on failure of
   `POST /raindrop`, retries with `collectionId:-1` (`sagas/bookmarks/single.js#L89-L98`);
   the spec's "never silently fall back" is correct server-side but the client fallback
   also fires on unrelated 4xx/5xx, so 400s must be safe to retry.
3. **Restore** (SPEC §8.3) — client always sends `{collectionId:-1, removed:false}`
   (`sagas/bookmarks/single.js#L221-L246`). There is no "restore to original" path from
   any client; `trashedFrom` can only be used for a server-side default.
4. **Single-item `media`/`cover` update** (SPEC §8.2) — client sends the **full desired**
   `media` array plus `{link:'<screenshot>'}` (`single.js#L284-L295`), and clears with
   `media:[]`, `cover:''` on reparse (`single.js#L321-L333`). SPEC never says replace vs
   append for single PUT; batch is append (`api-reference.md:702-704`).
5. **`POST /user` response `lastUpdate`** — the app discards the returned user when
   `lastUpdate` is unchanged (`app:src/data/reducers/user.js#L119-L129`). SPEC §6.1 never
   requires `lastUpdate` to advance on PUT /user; missing this breaks group/config saves.
6. **`GET /backup`** — body is discarded (`sagas/user.js#L221-L230`), so JSON is harmless;
   but `api-reference.md:927-932` mandates plain text. Pick one and align SPEC/api-reference.
7. **`DELETE /auth/tfa/{challenge}`** (SPEC §5.5 "cancel pending challenge") — the web
   "disable" page uses it to disable 2FA, then navigates to `/account` **without a new
   session** (`routes/account/tfa/revoke.js#L24-L39`, `sagas/user.js#L257-L273`). The
   endpoint must verify the code, disable TFA (or finish login), and return success.
8. **TFA form flow** — `routes/account/tfa/login.js#L37` posts `application/x-www-form-urlencoded`
   to `/v1/auth/tfa/{token}` and expects 303 + cookie. SPEC §5.7 lists no form behaviour
   for `POST /auth/tfa/{challenge}`.
9. **`GET /user/connect/{provider}`** — client navigates to a **trailing-slash** URL and
   expects the app to receive `?connect_error=conflict` on failure
   (`routes/settings/account/connect.js#L16-L32,L60`; `settings/backups/cloud.js#L39`).
   SPEC §7.2 and `api-reference.md:309-321` omit both.
10. **`PUT /oauth/client/{id}/revoke` scope** — the connections page calls it for apps the
    user does not own (`routes/settings/integrations/connections/index.js#L24`); if it
    revokes globally, any user can break every connection to a public client.
11. **`GET /user/stats` shape** — client does `items.map(...)` and reads `result`
    (`sagas/collections/single.js#L83-L93`), so `items` must always be an array of the
    three system collections; SPEC §4.2 only says "top-level fields".
12. **`GET /raindrops/recent/search` DELETE** — `modified` must be non-zero or the client
    reports an error (`recent.js#L62-L66`).
13. **`GET /tags/{id}` / `/filters/{id}` receive `perpage=40`** because the client reuses
    `getUrl` (`helpers/bookmarks/getUrl.js#L5-L25`, `sagas/filters.js#L94-L99`). SPEC does
    not say to ignore `perpage` on non-list endpoints.
15. **Create body carries parse artefacts** — when title is empty the client merges the
    parse result (including `meta`, `parser`, `error`, `type`) into `POST /raindrop`
    (`single.js#L84-L87`). SPEC §8.1's closed field list does not say unknown fields are
    ignored (`api-reference.md:20` does).
16. **`import/url/exists` id order** — clients use `ids[0]` (`bookmarks/draft.js#L40-L45`,
    `target/extension/background/highlights/logic.js#L141-L148`). SPEC never defines order.
17. **`import/url/exists` duplicates.link** — client filters with `dup.link == link`
    (`sagas/import.js#L149-L154`); reserach hedges whether `link` is the stored or input
    URL (`api-docs.md:508-515`, `import-export.md:255-260`). It must be the **input URL**.
18. **`?html`** — client sends bare `?html` (`sagas/bookmarks/html.js#L16`); SPEC §8.12
    says `?html=1` while §7.6 says `?html`. Accept presence or `=1`.
19. **Extension links format** — text must be served as `text/plain`; for any other
    content type the client returns `{}` and the saved badge goes empty
    (`modules/api.js#L15-L24`, `target/extension/background/links.js#L60-L89`).
20. **Suggestion UI gate** — as in §0.8: `ai_suggestions` gates the UI, so SPEC §8.17's
    "client gates the UI on `pro`" is false.
21. **`reminder.date`** — client reads `item.reminder?.date`
    (`helpers/bookmarks/index.js#L90`); `api-docs.md:154` transcribes the docs' `reminder.data`.
    SPEC is right; record the docs typo so it is not "fixed" backwards.
22. **Signup email `'0'`** — the shared client sends `email: email||'0'`
    (`sagas/user.js#L129`); SPEC §5.4 rejects `"0"`. The Android register screen has no
    `required` on the email input (`android:.../auth/register/index.js#L65-L74`), so that
    path fails with a generic error. Divergence must be an explicit documented 400.

## 3. Missing client-required endpoints/fields/behaviours

- `GET /highlights` and `GET /highlights/{collectionId}` exist in SPEC §8.7 but are absent
  from the §7 endpoint catalog and from `api-reference.md` (docs list them, `api-docs.md:91-92`).
- `GET /auth/{provider}/callback` is required by `auth-security.md:181-193` and
  `api-reference.md:145-152` but missing from SPEC §7.1/§3.3.
- `POST /user/subscription/google_restore` (and an Apple equivalent) is called by Android
  IAP (`android:src/screens/settings/pro/purchase/flow.js#L22-L30`, expects `{valid}`).
  SPEC §12.1 only says "legacy purchase endpoint → 501", which leaves the unpatched app's
  purchase flow broken and the Play transaction unacknowledged.
- FCM push delivery/payload is absent from SPEC; only registration is specified. The
  client-side contract is documented elsewhere (`pro-features.md:111-117`).
- `GET /user/{name}` public projection shape (SPEC §7.2 only says "public profile").
- `user.files.lastCheckPoint` appears in SPEC §6.1 and `api-reference.md:205`; no column or
  semantics exist in `data-model.md:70-71`.
- `collaborators:{$id:"<24hex>"}` (SPEC §6.2) has no data-model source; serializer must
  synthesize a stable value.
- `GET /raindrops/links` is a hidden, client-only endpoint; it is in SPEC §8.16 but not in
  the §7 catalog nor the developer docs (`api-docs.md` has no row for it).
- Batch `media`/`cover` semantics (`media:[{link:"<screenshot>"}]` append vs replace,
  `media:[]` clear) are undefined in SPEC §8.2/§8.3 although used by select-mode
  (`sagas/bookmarks/selectMode.js#L36-L47`).
- `GET /user/stats` is called after every create/remove (`collections/single.js#L83`), i.e.
  it is a hot path; SPEC gives no caching/consistency requirement.
- Extension links cache invalidation has no mechanism: the extension re-downloads the whole
  list on every `BOOKMARKS_CHANGED` (`links.js#L95-L114`) and SPEC §8.1's "extension links
  cache version" is never exposed. Add `ETag`/`Last-Modified` or a version endpoint, and
  allow conditional GET.
- Deep link coverage: `rnio://account/jwt` is handled, but `rniomacsafari://subscribe` /
  `raindrop://settings/pro` (SPEC §5.7) point at a purchase UI that SPEC §12 removes.
- `GET /raindrops/-99` and `PUT/DELETE` with `collectionId=0` must be supported (client,
  `selectMode.js#L202-L231`); SPEC §8.3 never mentions `0` for batch mutations and
  `api-docs.md:684` says it is unsupported.

## 4. SQL/DDL and data-model defects

- **Table order**: `group_collections` (`data-model.md:115-121`) references `collections`,
  created 100 lines later (`:215`). Migration fails on a fresh database.
- `archives.status DEFAULT 'retry' NOT NULL` (`:519`) contradicts SPEC §6.3 ("cache omitted
  until a copy exists") and permits `status='ready'` with `file_id IS NULL`
  (`ON DELETE SET NULL`, `:520`) — add `CHECK (status <> 'ready' OR file_id IS NOT NULL)`.
- `raindrops.duplicate_of ... ON DELETE SET NULL` (`:344`) silently makes duplicates
  canonical; `search.md:268` requires promoting the next-oldest.
- Shared tagging is unrepresentable: `tags.owner_id` + unique `(owner_id,name)` (`:452-461`)
  with `raindrop_tags` (`:463-467`) cannot hold two users' tag namespaces for one raindrop,
  yet SPEC §5.9 lets a `member` tag items owned by someone else (§6.5 says tags are
  user-scoped). Decide: tags are per-owner (collaborator renames affect everyone) or add
  `raindrop_tags.user_id`.
- `highlights.user_id` semantics are left as a question in prose (`:795-797`) instead of a
  constraint; same owner/creator problem as tags.
- `collections.slug` is `NOT NULL UNIQUE(owner_id,slug)` (`:221,234`) but SPEC never says
  whether a title change regenerates the slug; the client builds public URLs from `slug`
  (`link.js#L12,L154-155` in sharing-public), so regeneration breaks links.
- `collections.version BIGINT` (`:233`) vs SPEC §8.13's `"version":"a1b2c3"` and
  `api-reference.md:531` `"9f2c1a"` — type/format conflict; pick an opaque string token.
- `sessions` has no keyed lookup prefix although SPEC §5.2 requires "hash plus a keyed
  lookup prefix"; `sessions` also cannot revoke by IP/UA (no index).
- `oauth_tokens` lacks `scope` (`auth-security.md:299-300` says store/expose it) and lacks
  the `test_token_enc` column the prose says to add (`:620-623`).
- `backups` has no `size`/`format`; SPEC §8.10 and `api-reference.md:920` emit them. Derive
  from `backup_artifacts` or add columns.
- `raindrops` has no `removed` column although SPEC §8.3 sets `removed = true` and §8.2
  accepts `removed:false`; either drop the field from the wire spec or persist it.
- Missing FKs make invariant "file deleted only when unreferenced" (`:798`, SPEC §8.11)
  unenforceable: `raindrops.file_id` (`:348`), `collections.cover_file_id` (`:228`),
  `users.avatar_file_id` (`:66`) have no FK.
- `user_groups` `UNIQUE(group_id,position)` (`:120`) turns "append shared root to first
  group" into a full reorder of that group; `sharing-public.md:77` doesn't mention it.
- Search ranking cannot be computed from the schema's single vector: `data-model.md:353-360`
  weights only A/B/C/D, while `search.md:163-173` needs separate per-field
  `ts_rank_cd` values (and gives excerpt 4 but note 3, both weight C). Add generated
  per-field vectors or change the ranking formula.
- `search.md:32` claims highlight text is searchable but the generated vector
  (`search.md:306-313`, `data-model.md:353-360`) has no highlight input; `search.md:189-206`
  computes only `duplicates`, not the `duplicate` key SPEC §8.14 requires.
- `search.md:67,212` and SPEC §6.3 include `book`, but the docs' enum and `filters.types`
  facets do not; filtering must tolerate a 7th value.

## 5. Security/architecture flaws

- **CSRF and clients**: SPEC §5.8 requires `Origin`/`Referer` and rejects when both are
  absent, while `auth-security.md:329-334` allows a `Sec-Fetch-Site` fallback. Extension
  origins are per-install IDs; SPEC §4.8 requires an explicit allowlist, so a rebuilt or
  unpacked extension breaks. State the extension-ID configuration and test Chrome/Firefox/Safari.
- **Cookie domain**: `BOOND_COOKIE_DOMAIN` cannot span registrable domains, and a host-only
  API cookie is sufficient for `fetch(credentials:'include')`; SPEC §13.1 implies it is
  required for subdomains. Add a startup check that APP/API share a registrable domain when
  the setting is used, and document the third-party-cookie failure mode.
- **Secure cookies** are unconditional (SPEC §5.2) while Android dev uses cleartext
  (`client-compatibility.md:55`); add a dev-only insecure-cookie/HTTP mode or document that
  local testing must use TLS.
- **SSRF coverage**: SPEC §14 omits `/favicon/{domain}`, `/render/{encodedURL}`, and the
  `?html`/reader path, while `api-reference.md:955-963` and `storage-media.md:266-286`
  require it. Move all outbound fetches (including `GET /raindrop/{id}/cache` and preview
  fallbacks) under one `SafeFetcher`.
- **Rate limits**: `/raindrops/links` (10 MB), exports (2 GiB), and import parsing share the
  600/min cookie bucket with the app's startup burst (≈6 parallel calls,
  `sagas/collections/items.js#L47-L51`). Add separate budgets for heavy endpoints, and key
  bearer limits by **user**, not token (SPEC says per user; a user with 10 tokens gets 10×).
- **Permission model**: public level 1 must be read-only in the policy function
  (`sharing-public.md:22-36` returns 1); ensure mutation checks require level ≥3, and add a
  test for `PUT /raindrop/{id}` as viewer.
- **Public descendant privacy** is the key privacy flaw (SPEC §9 hides, chapter inherits).
  A private child under a public parent leaks via the tree, RSS, sitemap, and search facet.
  Choose "exclude" and apply the same predicate to every public surface.
- **`GET /backup`** is a side-effecting GET reachable from `<img>`/prefetch; API-reference
  adds 1/10 min but SPEC §8.10 does not. Keep a server-side one-shot guard and a POST
  alternative; same for `GET /user/remove` and `GET /auth/logout`.
- **Invite tokens in query strings** (`GET /collaborators/join?token=`, `.../backup/{id}`)
  appear in proxy logs and Referer; SPEC §14 forbids logging tokens but does not mandate
  `Referrer-Policy: no-referrer` or query redaction in access logs.
- **OAuth revoke scope** (§2.10 above) is a cross-tenant revocation vector.
- **OAuth consent** has no state requirement and no POST definition in SPEC; the consent
  form's CSRF token is only in a chapter. An implementer following SPEC ships a
  GET-only consent page without CSRF.
- **Archive signed URLs** (SPEC §8.12, `storage-media.md:237-241`) bypass revocation for
  their TTL; cap TTL, bind to key+expiry+user, and never log them.
- **Backups contain collaborator data**: items in shared collections are owned by the
  owner, so the owner's backup includes collaborator-created content; `import-export.md:278-282`
  excludes shares but SPEC §8.10 is silent. Decide and document.
- **XSS surface**: reader `?html` and preview are the largest; SPEC §14 mandates sanitizing
  but `storage-media.md:254-257` allows an inline script for theme params, which conflicts
  with "no scripts" and needs a nonce + CSP hash.

## 6. Ambiguity ranking

| # | Decision needed | Rank |
|---|---|---|
| 1 | Upload verbs (`PUT` for `/import/file`, `/user/avatar`, covers, icons) and POST aliases | blocker |
| 2 | `dangerAll`/space-scope semantics for batch PUT/DELETE incl. `0`, `-99`, `ids` precedence | blocker |
| 3 | Single-PUT `media`/`cover` replace-vs-append vs batch append; clearing | blocker |
| 4 | JSON body limit vs 1000-item batch (raise to ≥32 MiB or 1000×limits) | blocker |
| 5 | Public descendant privacy (MUST hide vs inherit) and enforcement points | blocker |
| 6 | `GET /backup` body + guard; `GET /user/remove` flow; deletion grace period | blocker |
| 7 | `PUT /oauth/client/{id}/revoke` authorization scope (self vs owner/all) | blocker |
| 8 | TFA disable-via-challenge semantics and form/JSON redirects | high |
| 9 | `lastUpdate` bump requirement for `PUT /user` (client discards stale responses) | high |
| 10 | `ai_suggestions=false` vs rules-based suggestions UI; §8.17 correction | high |
| 11 | OAuth `expires` type/value; consent POST; authorize status code | high |
| 12 | Trash restore target (`-1` only), update-in-trash, `removed` field | high |
| 13 | Batch selector vs client select-all; perpage on non-list endpoints | high |
| 14 | `GET /user/connect` `connect_error` contract and trailing slash | high |
| 15 | Status codes: 403 vs 404; 413 vs 422 quota; parse timeout; TFA limits | high |
| 16 | Extension links cache invalidation/truncation strategy | high |
| 17 | Tag ownership on shared items; highlight owner/collaborator rules | high |
| 18 | Missing DDL columns (scope, test_token_enc, backup size/format, removed, lookup prefix) | high |
| 19 | Missing endpoints in catalog (`/highlights*`, callbacks, IAP restore, links) | medium |
| 20 | `slug` stability across title edits; `-123` (empty slug) URL parsing | medium |
| 21 | `GET /user/stats` response contract in SPEC (not just chapter) | medium |
| 22 | `perpage` default (25 vs 50) and public page default 30 | medium |
| 23 | `type` 7th value `book`; cover array cardinality; avatar max size | low |

## 7. Correction list (suggested wording; no files edited)

1. SPEC §7.2/§7.7/§8.11 — "Upload endpoints accept `PUT` (canonical, sent by all official
   clients) and `POST` as a compatibility alias: `PUT|POST /user/avatar`, `PUT|POST
   /import/file`, `PUT /raindrop/file`, `PUT /raindrop/{id}/cover`,
   `PUT /collection/{id}/cover`, `PUT /oauth/client/{id}/icon`."
2. SPEC §4.1 — "JSON body limit is 32 MiB by default (1000 raindrops × the maximum
   title/excerpt/note sizes); upload limits are separate."
3. SPEC §8.3 — "For batch PUT/DELETE, a non-empty `ids` is the selector if present;
   otherwise `dangerAll=true` selects every item in the collection scope of the path,
   including `collectionId=0` (all accessible) and `-99` (Trash). `perpage` is ignored.
   An empty selector with `dangerAll` is an error."
4. SPEC §8.2 — "Single `PUT /raindrop/{id}` replaces `media` and `cover` with the supplied
   values (`media:[]`, `cover:""` clear them); batch update appends `media` and `tags`, and
   `[]` clears them."
5. SPEC §9 + §16.2 + `sharing-public.md` §5.1 — "A descendant with `public=false` under a
   public parent MUST NOT be exposed on public pages, RSS, sitemap, or anonymous API
   reads. Remove the open question in §16.2 and the `BOOND_PUBLIC_DESCENDANTS=inherit`
   option, or make `explicit` the default."
6. SPEC §8.10 + §7.2 — "`GET /backup` returns `200 text/plain` with the legacy message,
   or JSON when `Accept: application/json`; it is guarded to one request per 10 minutes
   per user. `GET /user/remove` renders a confirmation page; `POST /user/remove
   confirm=1` schedules deletion with a 7-day grace and revokes sessions."
7. SPEC §5.6 — "`PUT /oauth/client/{id}/revoke`: if the caller owns the client, revoke all
   its tokens and test token; otherwise revoke only the caller's tokens for that client."
8. SPEC §5.5 — "`DELETE /auth/tfa/{challenge}` verifies a TOTP or recovery code, disables
   TFA for the challenge's user, revokes the challenge, and returns `{result:true}`; it
   does not create a session. Form callers receive 303 to the app."
9. SPEC §5.7 — "`POST /auth/tfa/{challenge}` accepts JSON or form-encoded bodies; form
   success returns 303 to `redirect` or the app."
10. SPEC §5.6 — "Consent is a `GET /oauth/authorize` page whose form `POST`s back to
    `/oauth/authorize` with `decision`, `client_id`, `redirect_uri`, `state`,
    `code_challenge`, and a CSRF token; only the token's stored redirect_uri may be used."
11. SPEC §4.2/§5.3/`api-reference.md` §4.11 — "`expires` is a Unix timestamp in seconds
    (the docs' millisecond label is wrong); `expires_in` is 1209599. Clients must use
    `expires_in`." Delete the `1209599768000` example.
12. SPEC §6.1 — "`PUT /user` MUST advance `user.lastUpdate` (server time) on every
    successful change, including config, groups, and avatar; clients discard the response
    when `lastUpdate` is unchanged."
13. SPEC §8.17 and §1.2/§6.6 — either set `ai_suggestions=true` so the existing UI can show
    rules-based suggestions, or state that suggestions are API-only in v1 and that the web
    UI hides them because `config.ai_suggestions=false`.
14. SPEC §8.9 — "`POST /import/url/exists` `duplicates[].link` is the URL **as supplied in
    the request**, so the client's exact-match filter works; `ids` are ordered oldest-first."
15. SPEC §8.13 — "Serve `GET /collection/{id}/lastAction` for `0`, `-1`, `-99`, and
    positive IDs; tokens change for any change visible in that scope."
16. SPEC §4.3 + `api-reference.md` §13 — "Unreadable resources return 404; 403 is only for
    an authenticated principal who can read but not perform the action."
17. SPEC §8.12 — "`GET /raindrop/{id}?html` (presence or `=1`) returns sanitized HTML; the
    reader URL is `/raindrop/preview/{id}` with `platform`/`type` query params and
    theme/font in the fragment."
18. SPEC §8.16 — "`GET /raindrops/links` sends `ETag` and honors `If-None-Match`; if the
    list exceeds 10 MB/200k lines, return 413 or stream all rows — never silently truncate,
    because the extension cannot page and will report saved items as unsaved."
19. SPEC §5.4 — "Registration without an email returns 400 `email_required`; the legacy
    `"0"` placeholder is rejected. Client patch: remove the `email||'0'` fallback."
20. SPEC §6.2/§8.6 — "`slug` is immutable after creation unless explicitly supplied;
    public URLs accept `{slug}-{id}`, `{slug}`, `{id}`, and the empty-slug form `-{id}`."
21. SPEC §6.8 — "One active reusable link per role per collection; `POST` with
    `{"rotate":true}` revokes and reissues; at most 100 pending invitations; collaborators
    are unlimited." (`api-reference.md` §6.2, `sharing-public.md` §3.2.)
22. SPEC §§4.2/7.2 — "`GET /user/stats` returns `{result:true, items:[{_id:0},{_id:-1},
    {_id:-99}], meta:{pro,changedBookmarksDate,duplicates,broken}}`; items is always an
    array." Copy this shape into SPEC.
23. SPEC §7 — add rows for `GET /highlights`, `GET /highlights/{collectionId}`,
    `GET /auth/{provider}/callback`, `POST /user/subscription/{google,apple}_restore`
    (501/`{valid:false}` until IAP is patched), and `GET /raindrops/links`.
24. `docs/data-model.md` §3.2 — move `group_collections` after `collections`; add
    `scope TEXT` to `oauth_tokens`, `test_token_enc BYTEA`, `backups.size_bytes`,
    `backups.format TEXT[]`, `sessions.lookup_prefix`, and a `raindrop_tags.user_id`
    (or drop per-user tag scoping). Add the missing `CHECK` on `archives` and replace
    `duplicate_of ON DELETE SET NULL` with an explicit promotion job.
25. `docs/search.md` §5 — either add per-field generated vectors or change the ranking
    formula to weights supported by the single A/B/C/D vector; add `highlight` input to
    the vector and emit both `duplicate` and `duplicates` facets.
26. `docs/README.md:19-21` — write the three missing chapters or delete their rows and the
    SPEC §15/§16.2 references; add `docs/` entries for `highlights`, `notifications` (FCM),
    and `oauth-consent` if kept.
