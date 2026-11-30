# Storage and media

This chapter specifies uploads, covers, avatars, archives, previews, and the public
media origin. It expands SPEC §8.11–8.12.

## 1. Storage abstraction

```go
type BlobStore interface {
    Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) (ObjectInfo, error)
    Get(ctx context.Context, key string) (io.ReadCloser, ObjectInfo, error)
    Delete(ctx context.Context, key string) error
    SignedURL(ctx context.Context, key string, ttl time.Duration, downloadName string) (string, error)
    Exists(ctx context.Context, key string) (bool, error)
}
```

Implementations:

- `LocalStore` — root directory from `BOOND_STORAGE_PATH` (default `./data/media`).
  Atomic writes via temp file + rename; no symlinks; path traversal checks. Signed URLs
  are HMAC-signed `/media/...` URLs handled by the API, valid for 10 minutes.
- `S3Store` — `minio-go` (AWS S3, MinIO, Cloudflare R2, Backblaze B2, DigitalOcean
  Spaces). Configure endpoint, region, bucket, access key, secret, path-style, and
  optional CDN base URL. Use server-side encryption when available. Presigned GET URLs
  for cache/backup downloads.

Object keys are opaque and never derived from user filenames:

```
raindrop/{ownerID}/{fileID}/{sanitized-name}
cover/{ownerID}/{fileID}.webp
avatar/{ownerID}/{fileID}.webp
oauth/{clientID}/{fileID}.webp
archive/{ownerID}/{raindropID}/{fileID}.html
backup/{ownerID}/{backupID}/{artifactID}.{html,csv,zip}
tmp/{uploadID}
```

`sanitized-name` is for operator convenience only; strip path separators, control
characters, and limit to 100 bytes. Never trust it for routing.

## 2. Public media URL

The API returns absolute URLs derived from `BOOND_MEDIA_URL`:

```
https://media.example.com/raindrop/32/01J.../report.pdf
https://media.example.com/cover/32/01J....webp
https://media.example.com/avatar/32/01J....webp
```

- `BOOND_MEDIA_URL` MAY point at a CDN in front of the bucket, or at the Boond
  `/media` handler.
- The `/media/{key...}` handler validates the key shape, checks the DB row/visibility
  for private files, sets `Content-Type`, `Content-Length`, `ETag`, `Last-Modified`,
  `Accept-Ranges`, and streams with `http.ServeContent`.
- Media responses set `Cross-Origin-Resource-Policy: cross-origin`. The web app can
  run on a different origin and enable COEP; without this header Firefox blocks the
  avatar/cover image even though the URL works when opened directly. A reverse proxy
  or header preset must not replace it with `same-origin`; Cloudflare also caches the
  old header, so purge the media URL after changing it.
- Avatar/cover image elements request the media with CORS (`crossOrigin=anonymous`).
  If a proxy still emits `Cross-Origin-Resource-Policy: same-origin`, a successful
  CORS response is accepted under COEP, but the media response must keep the
  `Access-Control-Allow-Origin` header for the web app origin. This is a fallback, not
  a replacement for fixing the proxy header.
- `GET /favicon/{domain}` fetches and caches a site favicon with SSRF guards.
- `GET /render?url=...` proxies a configured screenshot renderer
  (`BOOND_RENDER_URL`); without a renderer it returns `501 render_not_configured`.
- Public collection pages may use covers/avatars without auth. Uploaded raindrop files
  require the same access as the raindrop (owner/collaborator/public collection).
- Never expose archive objects on public pages.
- For S3, the API may redirect to a presigned URL (307) instead of proxying bytes. The
  signed URL TTL is 10 minutes; it must include `response-content-disposition` for
  downloads.

## 3. Uploaded raindrop files

### 3.1 Endpoint

`PUT /raindrop/file`, multipart:

| Field | Required | Notes |
| --- | --- | --- |
| `file` | yes | the file part |
| `collectionId` | no | string or number; default `-1` |

The client sends `FormData` with `file` (`app:src/data/modules/api.js#L66-L84`;
`app:src/data/sagas/bookmarks/single.js#L159`). The field name MUST be `file`.

### 3.2 Validation

1. Authenticate and authorize write access to `collectionId`.
2. Enforce `BOOND_MAX_UPLOAD_BYTES` (default 300 MB) before reading the body.
3. Read to a temp file while computing SHA-256 and size.
4. Sniff MIME with `http.DetectContentType`; additionally validate:
   - images: `image.DecodeConfig` supports JPEG/PNG/GIF/WebP/HEIC (HEIC may require an
     optional decoder; if unavailable, accept but do not transcode);
   - PDF: `%PDF-` header and parse page count with a safe limits library;
   - EPUB: ZIP with `mimetype` = `application/epub+zip`;
   - video/audio: container signature (`ftyp`, ID3, RIFF, etc.);
   - text/markdown: UTF-8 with no NUL bytes.
5. Reject unsupported: 400 `{"result":false,"error":"file_invalid","errorMessage":"File is invalid"}`.
6. Enforce per-user quota (`files.used + size <= files.size`), else 413
   `file_size_limit`.
7. Check for an existing object with the same `(owner, sha256, kind)` and reuse it if
   the logical file is identical; still create a new metadata row if the name differs.

### 3.3 Item synthesis

Create a raindrop in the target collection:

```json
{
  "title": "report.pdf",
  "type": "document",
  "link": "https://media.example.com/raindrop/32/…/report.pdf",
  "domain": "media.example.com",
  "file": {"name": "report.pdf", "size": 12345, "type": "application/pdf"},
  "collection": {"$id": 1000001},
  "created": "…",
  "lastUpdate": "…"
}
```

Type mapping:

| MIME | `type` |
| --- | --- |
| `image/*` | `image` |
| `video/*` | `video` |
| `audio/*` | `audio` |
| `application/pdf`, `text/markdown`, `text/plain` | `document` |
| `application/epub+zip` | `book` |
| others | `document` if allowed, else reject |

- `domain` SHOULD be the media host, not literally `raindrop.io`. The docs say files
  always have `raindrop.io`; clients use `file` presence to render a file card, not the
  domain. If strict compatibility is needed, configure `BOOND_FILE_DOMAIN=raindrop.io`.
- Set `cover` for image files to the image URL (or a thumbnail); other files get a
  generated type icon on the client.
- Increment `files.used` by the size, create a `files` row, link `raindrops.file_id`.
- Enqueue text extraction for PDF/EPUB/Markdown/TXT (for free full-text search) and an
  archive only if it is a web link; do not archive uploaded files as web pages.
- Enqueue thumbnail generation for images/PDFs/videos (optional).

### 3.4 Download

`GET /raindrop/{id}/file?download`:

- Authorize as raindrop read.
- If `download`, `Content-Disposition: attachment; filename*=UTF-8''<encoded name>`.
- Otherwise inline for images/PDF/audio/video, attachment for other types.
- Support `Range`; set `Accept-Ranges: bytes`, `ETag` = SHA-256, `Cache-Control:
  private, max-age=3600` (public collection: `public, max-age=86400`).
- 404 if the file row is missing or the object is gone; do not leak storage keys.

## 4. Covers

### 4.1 Raindrop cover

`PUT /raindrop/{id}/cover`, multipart `cover`:

- Max 20 MB; image types PNG/JPEG/GIF/WebP.
- Decode, enforce max 50 MP, auto-orient, strip metadata.
- Generate:
  - `cover` 1200×630 (fit, WebP quality 82),
  - `thumb` 400×400 (cover crop, WebP 75),
  - `original` (optional, preserve for download).
- Store variants; set `raindrops.cover` to the 1200×630 URL.
- Prepend a media entry: `{"link": coverURL, "type":"image", "width":1200, "height":630}`.
  Deduplicate by URL; cap media at 20 entries.
- Return the full raindrop.
- Old cover file is garbage-collected after commit if no longer referenced.

Errors: `no file` (`error:-1`), `file_invalid`, `file_size_limit`.

### 4.2 Collection cover

`PUT /collection/{id}/cover`:

- Same image pipeline; cover variants 1200×630 and 400×400.
- Set `collections.cover = [url]`, `cover_file_id`.
- Return the full collection.
- Public pages use the cover; it can be served without auth if the collection is public.
- A collection may also have a `cover` array supplied as URLs on create/update; do not
  download or rehost arbitrary URLs unless `BOOND_MIRROR_COVERS=true`. External URLs are
  allowed but may break; uploaded covers are preferred.

### 4.3 Avatars and OAuth icons

- `PUT /user/avatar`: square crop 512×512, WebP 85, store, update user.
- `PUT /oauth/client/{id}/icon`: square 512×512, WebP 85, store, update client.
- Old objects are GC'd after commit.

### 4.4 Cover/icon catalog

`GET /collections/covers` and `/collections/covers/{text}`:

- The legacy server proxies third-party icon providers. Boond does not need external
  providers to function.
- Ship a small built-in catalog (JSON file) of gradient/pattern covers; operators can
  mount their own `BOOND_COVERS_FILE`. Each entry:
  `{"title":"Colors","icons":[{"png":"/media/covers/colors.png","svg":"…"}]}`.
- `GET /collections/covers` returns featured entries; `.../{text}` filters by
  title/tags, case-insensitive, max 50 results.
- If no catalog is configured, return `{"result":true,"items":[]}`; the UI degrades.
- Cache publicly for 1 hour.

## 5. Archive (permanent copy)

### 5.1 Capture

- Trigger: create/update with `pleaseParse`, public page save, or a backfill job.
- Renderer options:
  - `chromedp` (headless Chrome): navigate, wait for network idle (max 30 s), capture
    the DOM, inline CSS/images (or store assets), strip scripts.
  - HTTP-only fallback: fetch HTML, parse with `go-readability`, sanitize, inline
    images up to 70 MB; less faithful but useful without a browser.
  - External renderer: `BOOND_ARCHIVE_RENDER_URL`, POST the URL, receive HTML.
- Sanitize: remove scripts, event handlers, iframes, forms, tracking pixels; rewrite
  relative URLs to absolute or stored assets; inject a minimal reader CSS.
- Size limit 70 MB (post-inline); timeout 60 s; max 5 redirects; block private IPs.
- Store as `archive/{owner}/{id}/{uuid}.html`; optionally a ZIP of assets, but a single
  HTML is the contract.

### 5.2 Status

`archives.status` and `raindrops.cache_status`:

| Status | Meaning | Retry? |
| --- | --- | --- |
| `retry` | queued or transient failure | yes |
| `ready` | stored successfully | no |
| `failed` | parse/render error, blocked | manual/weekly |
| `invalid-origin` | DNS/connect failed | weekly |
| `invalid-timeout` | exceeded 60 s | weekly |
| `invalid-size` | >70 MB | no |

Set `cache.size` = stored bytes, `cache.created` = completion time. A `ready` item must
have a non-null object.

### 5.3 Serving

`GET /raindrop/{id}/cache`:

- Authorize read; archives are always private, even for public collections.
- If not ready: 404 `{"result":false,"error":"cache_not_ready"}`.
- `?json=1`: `{"result":true,"link":"<signed URL>"}`; the link expires in 10 minutes.
- `?download`: 307 to a signed URL with `response-content-disposition=attachment`.
- Otherwise: 307 to a signed URL (HTML inline) or stream the HTML with
  `Content-Type: text/html; charset=utf-8` and a strict CSP.
- The signed URL must not be guessable; bind it to the object key and expiry.

Permanent deletion of a raindrop deletes `archives.file_id` and the object after commit.

## 6. Preview/reader

`GET /raindrop/preview/{id}` returns a standalone HTML reader page.

- Authorize read.
- Prefer extracted `content_text`/article HTML; fall back to the archive HTML; if
  neither, return a minimal page with title/link and an "Open original" button.
- Query: `platform=web|android`, `type=…`; fragment params `theme=day|night`,
  `solid-bg=true|false`, `font-family`, `font-size`.
- The fragment is not sent to the server; the HTML includes **one** tiny inline script
  to read `location.hash` and set CSS custom properties for theme/font. It is the only
  script on the page: use a CSP hash (`script-src 'sha256-…'`) or a per-response nonce,
  never `'unsafe-inline'` and never a remote script. If a strict CSP without inline
  scripts is required, drop the fragment and accept query params instead.
- Sanitize all content. No external scripts; images allowed; no forms/iframes beyond the
  reader itself.
- `?html=1` on the raindrop endpoint returns the same sanitized article fragment in JSON.
- Cache the rendered article by `(raindrop_id, updated_at)` in memory/object storage for
  repeated reads.

## 7. Favicon and render

### 7.1 Favicon

`GET /favicon/{domain}`:

- Validate domain (no scheme/path; `[a-z0-9.-]+`, length ≤253).
- Fetch `https://{domain}/favicon.ico`; if missing/HTML, parse `<link rel="icon">` from
  the homepage; support PNG/ICO/SVG (sanitize SVG or reject).
- Cache in object storage under `favicon/{sha256(domain)}.{ext}` for 7 days.
- Return bytes with `Cache-Control: public, max-age=604800, immutable`.
- If unavailable, return a generated 1×1 transparent PNG or a generic icon; never 500.
- This replaces `https://rdl.ink/favicon/{domain}` (`app:src/data/modules/format/favicon.js`).

### 7.2 Render/thumbnail

`GET /render/{encodedURL}` or `GET /render?url=…`:

- URL-decode the path form (percent-encoded, as the client sends) or read `url=`; validate;
  SSRF-safe fetch.
- If a browser renderer is configured, capture a 1200×630 screenshot, store under
  `render/{sha256(url)}.webp`, return it with long cache.
- If not configured, return 501 `render_not_configured` (the patched client should fall
  back to a local placeholder).
- Do not proxy arbitrary remote images without limits; max 15 s, 10 MB.
- This replaces `https://rdl.ink/render/{url}` for thumbnails.

## 8. Quotas and accounting

- `users.files_used_bytes` counts only `kind='raindrop_file'` uploads. Covers, avatars,
  OAuth icons, archives, and backups do not count toward the product's "file uploads"
  quota.
- Defaults: 100 GB per user, 300 MB per file, 300 MB per import, 70 MB per archive.
- Recompute usage nightly from `files` where `kind='raindrop_file' AND deleted_at IS NULL`
  and reconcile drift.
- On permanent raindrop deletion, decrement usage by the file size if no other raindrop
  references the same `file_id`.
- On account deletion, delete all objects for the user after the grace period.

## 9. Image processing

Use `disintegration/imaging` or `bild` for resize/crop; add `golang.org/x/image/webp`
for decode. Pipeline:

```
read → decode config (dimensions) → reject >50MP/10000px
     → decode → auto-orient (EXIF) → resize/crop
     → encode WebP/JPEG/PNG → strip metadata
     → store variants → write DB row
```

- Preserve transparency for PNG/WebP; use JPEG for photos if WebP is unavailable.
- Animated GIF/WebP: preserve the original and generate a static first-frame thumbnail;
  do not attempt to re-encode all frames by default.
- HEIC: accept if the decoder is available; otherwise store original and skip
  conversion, with a clear `image/heic` content type.
- Never trust image dimensions from headers; decode with limits.

## 10. Garbage collection

A daily job:

1. Find `files` rows with `deleted_at` older than 24 hours and no references.
2. Delete objects, then rows.
3. Find objects in storage with no DB row older than 24 hours (orphans) and delete.
4. Delete expired backups and archives of permanently deleted raindrops.
5. Delete temp upload files older than 24 hours.
6. Recompute `files_used_bytes`.

Use a DB `advisory lock` to ensure one GC per cluster.

## 11. Failure handling

- Upload: if object write succeeds but DB commit fails, delete the object (compensate)
  or leave it for GC; never return success without a DB row.
- Cover update: write new object, commit DB, then delete old object asynchronously.
- Archive: write object, then update rows; if DB update fails, delete the object.
- Backup: write artifacts, mark ready, then email; if email fails, retry without
  duplicating the backup.
- Signed URL generation failure: 503; do not fall back to a public URL.
- Storage full: 507 or 503 with `storage_unavailable`; never partially write.

## 12. Configuration summary

| Variable | Default | Purpose |
| --- | --- | --- |
| `BOOND_MEDIA_URL` | `${PUBLIC_URL}/media` | Public base for media URLs |
| `BOOND_STORAGE_BACKEND` | `local` | `local` or `s3` |
| `BOOND_STORAGE_PATH` | `./data/media` | Local root |
| `BOOND_S3_ENDPOINT` | — | S3 endpoint |
| `BOOND_S3_BUCKET` | — | bucket |
| `BOOND_S3_REGION` | `us-east-1` | region |
| `BOOND_S3_ACCESS_KEY` / `SECRET_KEY` | — | credentials |
| `BOOND_S3_PATH_STYLE` | `true` | MinIO compatibility |
| `BOOND_CDN_URL` | — | optional CDN base for reads |
| `BOOND_MAX_UPLOAD_BYTES` | `314572800` | 300 MB |
| `BOOND_MAX_IMAGE_PIXELS` | `50000000` | decompression guard |
| `BOOND_ARCHIVE_MAX_BYTES` | `73400320` | 70 MB |
| `BOOND_ARCHIVE_TIMEOUT` | `60s` | capture timeout |
| `BOOND_SCREENSHOTS` | `off` | `off`, `chromedp`, `external` |
| `BOOND_RENDER_URL` | — | external screenshot service |
| `BOOND_COVERS_FILE` | — | optional cover catalog JSON |
