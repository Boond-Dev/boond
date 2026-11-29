# Search, filters, duplicates, and broken links

This chapter expands SPEC §11 and §8.14. It defines what Boond searches, how the query
language is parsed, how results are ranked, and how the sidebar facets are computed.

## 1. Scope

Search applies to:

- `GET /raindrops/{collectionId}?search=…` (list, count, score sort)
- `GET /filters/{collectionId}?search=…` (facet counts)
- batch update/delete `?search=…` selectors (dangerous; require explicit confirmation)
- `GET /raindrops/{collectionId}/export.{format}?search=…`
- public page `/view/search=…`
- extension omnibox (search + `sort=score`)
- `GET /raindrops/links` (no search; excluded)

Search is scoped to the caller's accessible collections. `collectionId=0` means all
active items except Trash; `-1` Unsorted; `-99` Trash; positive means that collection
(or descendants with `nested=true`).

## 2. Searchable fields

| Field | Weight | Source |
| --- | --- | --- |
| `title` | A (8) | raindrop title |
| `tags` | B (6) | tag display names |
| `excerpt` | C (4) | description |
| `note` | C (3) | user note |
| `link` / `domain` | D (2) | URL/host |
| `content` | D (1) | archive text, PDF/EPUB/TXT extraction, YouTube transcript (if available) |
| `highlight.text` / `highlight.note` | C (2) | highlights (search inside highlights) |

Boond does not do semantic/embedding search. AI is out of scope.

Case and accents: use PostgreSQL `unaccent` if available, lowercase; store a
`search_vector` with the `simple` configuration plus trigram indexes. This gives
predictable multilingual matching without per-language stemmers. Diacritics are folded
at query time.

## 3. Query language

### 3.1 Tokens

- Whitespace separates terms.
- Double quotes group a phrase: `"css grid"`.
- Backslash escapes the next character inside/outside quotes.
- `-` prefix negates the next term or operator (`-word`, `-#tag`, `-type:video`).
- `#tag` is equivalent to `tag:tag`; `#"multi word"` supports spaces.
- `key:value` is an operator if `key` is known; otherwise the whole token is text.
- Bare emoji `❤️` is `important:true`.
- `match:OR` toggles OR for the current query (all bare terms OR together).
- Parentheses are not supported in v1; document that. (The UI does not emit them.)
- `*` suffix wildcard: `run*` matches `run`, `running`, `runner` via prefix trigram.
- Max 2000 characters, 64 terms. Exceeding → 400 `query_too_complex`.

### 3.2 Operators

| Operator | Value | SQL predicate |
| --- | --- | --- |
| `title:` | text/phrase | `title ILIKE` or `to_tsvector(title) @@ query` |
| `excerpt:` | text/phrase | excerpt |
| `note:` | text/phrase/`true` | note; `true` = non-empty |
| `link:` | text/phrase | link/domain |
| `domain:` | text | domain equality/suffix |
| `tag:` / `#tag` | name | `EXISTS raindrop_tags/tags` |
| `type:` | `link,article,image,video,document,audio,book` | type equality |
| `important:` / `❤️` | `true/false` | important |
| `file:` | `true/false` | `file_id IS NOT NULL` |
| `notag:` | `true` | no tag rows |
| `broken:` | `true/false` | broken |
| `duplicate:` | `true/false` | `duplicate_of IS NOT NULL` |
| `note:` | `true` | `note <> ''` |
| `highlights:` | `true` | `EXISTS highlights` |
| `reminder:` | `true` | `reminder_at IS NOT NULL` |
| `cache.status:` | `ready,retry,failed,invalid-*` | cache status |
| `created:` | `YYYY`, `YYYY-MM`, `YYYY-MM-DD` | day/month range |
| `lastUpdate:` | same | updated range |
| `lang:` | 2-letter | detected language |
| `info:` | text | title + excerpt only |
| `match:` | `OR` | combinator |

Comparison prefixes for dates: `<created:2024-01`, `>lastUpdate:2024-07-15`,
`<=`, `>=`. A bare `created:2024` means the whole year.

`created:true` and `lastUpdate:true` are not defined; treat as text to avoid surprising
filters.

### 3.3 Combining

- Default: all positive terms/operators AND.
- Negated terms: `NOT`.
- `match:OR`: bare terms OR; explicit operators still AND with the group. Example:
  `superman batman match:OR type:article` = `(title/excerpt/... superman OR batman) AND type=article`.
- Multiple tags: AND by default; `match:OR` makes them OR.
- Repeated operator of the same key: AND (date ranges combine).
- Unknown key with colon: free text including the colon.

### 3.4 Examples

```
css grid
"css grid" -bootstrap
#design #inspiration
#design match:OR #ux
type:video created:>2024-01
title:"release notes" -type:document
❤️ notag:true
duplicate:true
cache.status:ready type:article
info:"design system"
```

## 4. Parser and AST

```go
type Query struct {
    MatchOR bool
    Terms   []Term
}

type Term struct {
    Negate   bool
    Field    Field      // any, title, excerpt, note, link, domain, tag, type, ...
    Value    string
    Phrase   bool
    Prefix   bool
    Cmp      Compare    // eq, lt, lte, gt, gte
    Date     *DateRange // parsed from YYYY[-MM[-DD]]
}
```

Parsing is a small hand-written lexer/parser (no parser generator):

1. Scan runes; handle quotes, escapes, `-`, `#`, `:`.
2. Classify known keys case-insensitively.
3. Parse date values into a half-open range:
   - `2024` → `[2024-01-01, 2025-01-01)`
   - `2024-01` → `[2024-01-01, 2024-02-01)`
   - `2024-01-15` → `[2024-01-15, 2024-01-16)`
   - `<2024-01` → `< 2024-01-01`
4. Unknown keys remain terms with `Value = "key:value"`.
5. Validate max terms/length; return a typed error with a position for diagnostics.

The AST is compiled to SQL by a builder that only emits placeholders:

```
(tsv @@ websearch_to_tsquery('simple', $n) OR title ILIKE $m ...)
AND type = $k
AND EXISTS (SELECT 1 FROM raindrop_tags rt JOIN tags t ... WHERE t.name = $tag)
AND NOT (...)
```

For phrases, use `phraseto_tsquery` or `websearch_to_tsquery`; for prefix, use
`to_tsquery('simple', $prefix || ':*')` plus a trigram fallback. Escape `tsquery`
operators in user text; never interpolate raw input into `to_tsquery`.

## 5. Ranking

`sort=score` (only meaningful with search):

```
score =
  ts_rank_cd(search_vector, query)
+ 2.0 * (exact title phrase ? 1 : 0)
+ 1.5 * (title prefix ? 1 : 0)
+ 0.1 * similarity(title, $query)
```

`search_vector` is a single weighted vector: title A, tags B, excerpt/note/highlights C,
URL/domain/content D. `ts_rank_cd` honors `setweight`, so the field tiers are encoded in
the vector; there is no need for six separate indexes. Postgres has only four weight
tiers, so excerpt/note/highlights share C; if exact per-field weights matter, add
separate vectors behind the `Search` interface. If finer control is required later, add per-field generated vectors behind the
same `Search` interface. If no text term remains (only filters), fall back to `-created`.
Ties break by `-created`, then `id DESC`. Normalize score to a float; do not expose it
unless debugging.

The extension omnibox expects `highlight.title` with `<em>` around matches. Boond
builds these fields with `ts_headline` on the title/excerpt (or a simple case-insensitive
match) and escapes HTML; the UI converts `<em>` to its own `<match>` tags. If `ts_headline`
is not usable, return plain text; the client still displays it.

## 6. Filters aggregate

`GET /filters/{collectionId}` returns top-level counts. Compute in one SQL query (or a
few CTEs) over the same scope/predicate as the list:

```sql
WITH scoped AS (
  SELECT r.*
  FROM raindrops r
  WHERE r.deleted_at IS NULL
    AND <access predicate>
    AND <collection predicate>
    AND <search predicate>
)
SELECT
  (SELECT count(*) FROM scoped WHERE important) AS important,
  (SELECT count(*) FROM scoped WHERE NOT EXISTS (SELECT 1 FROM raindrop_tags rt WHERE rt.raindrop_id = scoped.id)) AS notag,
  (SELECT count(*) FROM scoped WHERE broken) AS broken,
  (SELECT count(*) FROM scoped WHERE duplicate_of IS NOT NULL) AS duplicate,
  (SELECT count(*) FROM scoped WHERE duplicate_of IS NOT NULL) AS duplicates,
  (SELECT count(*) FROM scoped WHERE note <> '') AS note,
  (SELECT count(*) FROM scoped WHERE EXISTS (SELECT 1 FROM highlights h WHERE h.raindrop_id = scoped.id)) AS highlights,
  (SELECT count(*) FROM scoped WHERE reminder_at IS NOT NULL) AS reminder;
```

Tags/types/created/lang are grouped counts. Use `GROUP BY` over `scoped` joined to
`raindrop_tags`/`tags`.

- `tags`: `{_id: display_name, count}`; sort `-count` (default) or `_id`.
- `types`: all 7 enum values with count > 0; include `link`; sort count desc then name.
- `created`: last 24 months with count > 0, `_id` = `YYYY-MM`; sort ascending or
  descending? The client uses them as filters; choose descending (newest first).
- `lang`: only if a language is known; `_id` = ISO 639-1; max 20.
- `important`, `notag`, `broken`, `duplicate`, `duplicates`, `note`, `highlights`,
  `reminder`: objects `{count}`; always include them.
- `result:true` always.

Performance: for large libraries, maintain `user_stats`/facet caches and refresh on
mutation; the SQL above can be expensive. The first implementation may compute on
demand with a statement timeout (2 s) and fall back to cached counts.

## 7. Duplicate detection

### 7.1 Normalization

`duplicate_key` = normalized URL:

1. Trim whitespace.
2. Parse; require http/https.
3. Lowercase scheme and host; IDNA-normalize; strip trailing dot.
4. Remove `www.` prefix.
5. Remove default ports (`:80`, `:443`).
6. Remove trailing slash unless the path is exactly `/`.
7. Remove fragment.
8. Remove tracking query parameters: `utm_*`, `ref`, `ref_src`, `source`, `fbclid`,
   `gclid`, `mc_cid`, `mc_eid`, `igshid`, `yclid`, `_hsenc`, `_hsmi`, `mkt_tok`.
9. Sort remaining query parameters by key then value (stable).
10. Percent-encode consistently; decode unreserved characters.
11. Keep path case (paths can be case-sensitive); host case-insensitive.

Examples that collide:

```
http://www.example.com/a/?utm_source=x#frag
https://example.com/a
```

Examples that do not collide:

```
https://example.com/A   vs https://example.com/a
https://example.com/a?x=1 vs ...?x=2
```

### 7.2 Canonical assignment

- On create/update, compute the key and store it.
- A job groups active rows by `(owner_id, duplicate_key)` ordered by `created_at, id`.
- The first is canonical (`duplicate_of = NULL`); the rest point to it.
- Do not mark across owners, even if the same URL is in a shared collection. Duplicates
  are a per-library concept.
- `duplicate` in JSON is `duplicate_of` (or null). The filter count is the number of
  non-canonical rows (`duplicate_of IS NOT NULL`), matching "only duplicate copies"
  in the duplicate list.
- `duplicate:true` search returns non-canonical rows only.
- Deleting a canonical row promotes the next-oldest and updates references.
- Race: concurrent creates may both be canonical; the job resolves deterministically
  on the next run. The API response may briefly show `duplicate:null` for both; this is
  acceptable.

## 8. Broken-link detection

- Modes from `user.config.broken_level`: `off`, `basic`, `default`, `strict` (default
  `default` if unset).
- Schedule: on create/update, enqueue after 5 minutes; nightly scan of active items
  older than 7 days; re-check when the URL changes; backoff per host.
- Request: HEAD first, fall back to GET with `Range: bytes=0-0`; follow ≤5 redirects;
  10 s timeout; no cookies/auth; custom UA.
- Classification:
  - `basic`: 404/410 → broken.
  - `default`: basic + DNS failure / connection refused / TLS failure → broken.
  - `strict`: default + 5xx / timeout / >5 redirects → broken.
- Do not flag 401/403 (often bot protection) or 429; mark `unknown` and retry later.
- `broken` is boolean; `broken_checked_at` timestamp. Clear `broken` within a few hours
  after a URL edit (the next check).
- Filter count counts `broken=true`.
- Per-host concurrency 1; global concurrency configurable; jitter; respect `Retry-After`
  on 429.

## 9. Trash and search

- `collectionId=-99` searches Trash only; all other scopes exclude `collection_id=-99`.
- Content of trashed items is not indexed into the active search vector? Keep the row's
  `search_vector`; simply exclude by predicate. This allows Trash search without a
  separate index.
- Deleting permanently removes the row and its highlights; search index is updated by
  the outbox.

## 10. PostgreSQL implementation

### 10.1 Generated vector

```sql
search_vector TSVECTOR GENERATED ALWAYS AS (
  setweight(to_tsvector('simple', coalesce(title,'')), 'A') ||
  setweight(to_tsvector('simple', coalesce(tags_text,'')), 'B') ||
  setweight(to_tsvector('simple', coalesce(excerpt,'')), 'C') ||
  setweight(to_tsvector('simple', coalesce(note,'')), 'C') ||
  setweight(to_tsvector('simple', coalesce(link,'') || ' ' || coalesce(domain,'')), 'D') ||
  setweight(to_tsvector('simple', coalesce(content_text,'')), 'D')
) STORED
```

`tags_text` and `content_text` are maintained by the application in the same
transaction. A trigger could maintain `tags_text`, but explicit service updates are
easier to test and avoid write amplification.

### 10.2 Indexes

```sql
CREATE INDEX raindrops_search_idx ON raindrops USING gin (search_vector);
CREATE INDEX raindrops_title_trgm_idx ON raindrops USING gin (title gin_trgm_ops);
CREATE INDEX raindrops_link_trgm_idx ON raindrops USING gin (link gin_trgm_ops);
CREATE INDEX raindrops_note_trgm_idx ON raindrops USING gin (note gin_trgm_ops);
```

### 10.3 Query

```sql
SELECT r.*, ts_rank_cd(r.search_vector, q) AS rank
FROM raindrops r, websearch_to_tsquery('simple', $1) q
WHERE r.deleted_at IS NULL
  AND r.collection_id = ANY($2)
  AND r.search_vector @@ q
ORDER BY rank DESC, r.created_at DESC, r.id DESC
LIMIT $3 OFFSET $4;
```

For operator-only queries (e.g. `type:video`), skip FTS and use SQL predicates. For
short text (`<3` chars), use trigram `ILIKE` because FTS tokens may be too short.

### 10.4 Count

`SELECT count(*)` with the same predicate, not `COUNT(*) OVER()` with a limited page
unless benchmarking shows it is faster. Cache facet counts per `(user, collection,
search hash)` for 30 seconds if needed.

## 11. External search adapter (optional)

Interface:

```go
type Index interface {
    Index(ctx context.Context, docs []Document) error
    Delete(ctx context.Context, ids []int64) error
    Search(ctx context.Context, q Query, scope Scope, page Page) (Result, error)
}
```

Implementations: `postgresIndex` (default), `meilisearchIndex` (optional). The API
chooses based on `BOOND_SEARCH`. Do not require an external service for v1.

## 12. Acceptance tests

Fixtures:

- 10k raindrops across 50 collections, nested 3 deep.
- Titles/excerpts/notes with Unicode, emoji, accents, quotes.
- Tags with spaces and mixed case.
- Duplicate URLs with tracking params/case/trailing slash.
- Broken states, cache states, reminders, highlights, files.
- Shared collections with different roles.

Cases:

| Case | Expected |
| --- | --- |
| `css grid` | matching title/excerpt/note/content, AND semantics |
| `"css grid"` | phrase only |
| `-bootstrap` | excludes |
| `#design` / `#"web design"` | tag exact |
| `-#design` | excludes tag |
| `type:video` | only videos |
| `created:2024-01` | January 2024 only |
| `created:<2024-01` | before Jan 2024 |
| `❤️` / `important:true` | favorites |
| `notag:true` | no tags |
| `duplicate:true` | non-canonical only |
| `match:OR` | OR semantics |
| `info:css` | title/excerpt only |
| `sort=score` | relevance order, stable ties |
| `page/perpage` | count stable, no dupes/skips |
| search + filter | intersection |
| Trash | excluded from `0`, included in `-99` |
| shared viewer | can search, cannot mutate |
| public | no private fields |

Performance target: p95 < 250 ms for 10k items on a 2-vCPU instance; filter aggregate
p95 < 400 ms with caching; 100k items p95 < 800 ms with proper indexes or external
search.
