# Sharing, invitations, and public pages

This chapter expands SPEC §§5.9 and 9 and API reference §6. It covers collection
collaboration and the public `*.raindrop.page` equivalent.

## 1. Collaboration model

- Sharing is per collection. There is no workspace/team entity.
- A share on a parent applies to all descendants. Nested collections are included
  automatically (product docs).
- Roles:
  - `member`: read + write (add/edit/delete raindrops, tags, highlights, uploads).
  - `viewer`: read only.
  - owner: implicit level 4, full control including sharing and deletion.
- Only the owner can invite, change roles, remove members, publish/unpublish, or delete.
- Members cannot re-share (product docs). A member can leave.
- Collaborators need an account. Invite links can be accepted by many users until
  revoked/rotated; per-email invites are single-use.
- Collaborators see the shared collection in their `collections/all`, `groups`, and
  counts. They do not see other collections or the owner's profile beyond public fields.

## 2. Effective access

```
effective_level(user, collection):
  if collection.owner_id == user.id: 4
  roles = shares on collection and all ancestors
  if any role == member: 3
  if any role == viewer: 2
  if collection.public and owner.email_confirmed: 1
  else: 0
```

The maximum role wins. An explicit share on a descendant can be higher than the
inherited parent share; it cannot be lower than the inherited role (max semantics).

`access.draggable` = true only for level 4. `access.root` = parent is null.
`access.for` = current user. `author` = level 4.

Read/write:

| Action | Level 1 public | 2 viewer | 3 member | 4 owner |
| --- | --- | --- | --- | --- |
| List/read raindrops | yes | yes | yes | yes |
| Search/filter | yes | yes | yes | yes |
| Export | yes | yes | yes | yes |
| Create/edit/delete raindrops | no | no | yes | yes |
| Tag mutations | no | no | yes | yes |
| Upload files/covers | no | no | yes | yes |
| Share/manage members | no | no | no | yes |
| Publish/unpublish | no | no | no | yes |
| Delete collection | no | no | no | yes |
| Move collection | no | no | no | yes |

Public level 1 applies only to GETs and public pages; never to mutations. A public
collection can still have collaborators.

## 3. Invitations

### 3.1 Reusable link (current client)

`POST /collection/{id}/sharing {"role":"member"}` returns:

```json
{"result":true,"link":"https://app.example.com/join/<token>","role":"member"}
```

- The app shows the link for the owner to copy
  (`app:src/data/sagas/collections/sharing.js#L50-L66`).
- The token is 32 random bytes, base64url; store SHA-256 hash, role, collection,
  creator, created, revoked, reusable=true, email=null.
- Reusable until rotated (`POST ... {"rotate":true}`) or the collection is unshared/
  deleted. Rotation revokes the old link immediately.
- Acceptance requires auth. If the user is already a collaborator/owner:
  - owner → `CollaboratorsAlready` 403;
  - existing collaborator → return success and their role (idempotent).
- On acceptance: insert share, remove pending per-email invite if matched, add the
  collection to the user's first group if root, bump `lastAction`, return `cId`.
- If the collection no longer exists: 403 `CollaboratorsNoCollection`.
- If the token is invalid/expired: 403 `CollaboratorsIncorrectToken`.

### 3.2 Per-email invite (documented API)

`POST /collection/{id}/sharing {"role":"viewer","emails":["a@example.com"]}`:

- Max 10 emails per request.
- Create one invite per email with `reusable=false`, `email=...`, 14-day expiry.
- Send an email with `https://app.example.com/join/<token>`; the link is single-use and
  bound to the email. If the authenticated user's verified email differs, 403.
- Return `{"result":true,"emails":[...]}`.
- Pending invitations count toward a per-collection limit (100); exceeding returns 403
  `too_many_invites`.
- Resending an invite for the same email rotates the token and resets expiry; do not
  create duplicates.

### 3.3 Accept paths

- `GET /collaborators/join?token=…` (web client): returns `{"result":true,"cId":N}`.
- `POST /collection/{id}/join {"token":"…"}` (documented): returns
  `{"result":true,"role":"member"}`.
- Both call the same service. The path `id` is advisory; the token identifies the
  collection. If `id` is present and mismatches, return 403/404 rather than joining a
  different collection.
- The app redirects to `/my/{cId}` after success.

### 3.4 Leaving and removal

- `DELETE /collection/{id}/sharing` as a collaborator removes their share and any
  group reference; the collection disappears from their sidebar. Their raindrops in the
  collection are not deleted (they belong to the collection owner).
- As owner, unshares everyone and revokes invites/links.
- `DELETE /collection/{id}/sharing/{userId}` removes one collaborator; revoke their
  tokens? No, only access to this collection. Bump `lastAction`.

## 4. Shared collection visibility and counts

- A collaborator's `GET /collections/all` includes the shared root and all descendants.
- The shared root appears in `groups` (first group if the user has none).
- `count` is the total active raindrops in the collection, visible to all who can read.
- A collaborator's `GET /user/stats` includes shared items in `0`; `-1`/`-99` are
  per-user (a raindrop's Trash belongs to the owner, not the collaborator).
- Trash for shared collections: only the owner can permanently delete; a member can
  move an item to Trash (it disappears from active lists for everyone). Restore by the
  owner or a member with write access. The Trash list of a collaborator should include
  trashed items from shared collections? The product likely shows only own trash; Boond
  scopes `-99` to items the user owns. A collaborator can still restore via the item's
  `removed:false` update if they know the ID. Document this subtlety.
- `creatorRef` shows the original saver when different from the collection owner.
- A member creating an item sets `owner_id` = collection owner, `creator_id` = member.
- A member editing an item does not change `creator_id`.

## 5. Public collections

### 5.1 Publishing

- `PUT /collection/{id} {"public":true}` or `{"public":false}`.
- Requires the owner's email to be verified; otherwise 422 `email_unverified`.
- A public collection is readable anonymously via the API and at its public URL.
- Unpublishing takes effect immediately: the URL returns 404 (or a "private" page) and
  the API hides it.
- A public collection's descendants are included automatically **unless** a descendant
  is explicitly private. How to mark a descendant private? Boond uses
  `public=false` on the descendant as an override; if the parent is public and the child
  is public/unspecified, include it. A child's `public=false` is indistinguishable from
  "not explicitly public"; document that descendants inherit public visibility in v1,
  matching the product's "nested included automatically". For a privacy escape hatch,
  add `BOOND_PUBLIC_DESCENDANTS=inherit|explicit` (default `inherit`), or an admin-only
  `public_override` field. The safest default is **inherit** to match the product; the
  spec notes the trade-off.
- Public pages are indexable; set canonical URLs and sitemap.

### 5.2 URL forms

The app builds `https://{username}.raindrop.page/{slug||''}-{id}`
(`app:src/co/collections/sharing/public/link.js#L12`). Boond supports:

```
https://{username}.{PUBLIC_PAGE_DOMAIN}/{slug}-{id}
https://{username}.{PUBLIC_PAGE_DOMAIN}/{slug}
https://{username}.{PUBLIC_PAGE_DOMAIN}/{id}
https://{PUBLIC_PAGE_DOMAIN}/p/{username}/{slug}-{id}   (path fallback)
```

- Resolve by `username` (subdomain or path) then by `(slug, id)`; if both slug and id
  are present, require both to match. If only slug, find a unique public collection with
  that slug for the user; if ambiguous, 404.
- Legacy IDs may be numeric; parse and look up.
- If the user has no public collections, the profile page returns 404 (product docs).
- Custom domains per user are out of scope; operators can add a wildcard/alias.

### 5.3 Page content

Server-rendered HTML with:

- Owner avatar, display name, collection title/description/cover/color.
- Collection tree (public descendants) and breadcrumbs.
- Paginated raindrops (default 30, max 50), with title, domain, excerpt, cover,
  type icon, tags, created date, link.
- View controls: sort (`-created`, `created`, `-title`, `title`, `-sort`), search,
  theme (`light`, `dark`, `auto`), page, perpage.
- "Open in Raindrop" link to the app (if bundled).
- Footer: RSS link, embed link, "Powered by Boond" optional.
- No private fields: no email, no collaborator details, no archives, no notes? Product
  says tags are visible; notes/excerpt are visible? Public pages typically show title,
  excerpt, cover, tags, link. Boond shows excerpt, not private notes; add a config
  `PUBLIC_SHOW_NOTES=false`.
- JSON-LD `ItemList` for SEO (optional).
- Canonical URL, OpenGraph/Twitter meta, `robots` index/follow.
- Cache `public, max-age=60, stale-while-revalidate=300`; ETag from collection
  `lastAction`/params.

### 5.4 Path-style view params

Product URL:

```
https://exentrich.raindrop.page/design-66/view/theme=dark&sort=-title&page=3
```

- `/view/` followed by `key=value` pairs separated by `&`.
- Supported: `theme`, `sort`, `search`, `page`, `perpage`.
- Also accept query params (`?theme=dark`) for convenience; path wins.
- Validate enums; clamp perpage 1–50; page ≥0.
- Unknown keys ignored.

### 5.5 Embed

`/{slug}-{id}/share` renders a compact widget:

- Grid/list of items, no site header/footer, responsive.
- `X-Frame-Options: ALLOWALL` or CSP `frame-ancestors *` for this route only.
- No cookies required; no private data.
- Theme query/path params respected.
- Cache 5 minutes.

### 5.6 RSS

`/{slug}-{id}/feed`:

```xml
<rss version="2.0"><channel>
  <title>Collection — Username</title>
  <link>https://…</link>
  <description>…</description>
  <item>
    <title>…</title>
    <link>https://…</link>
    <guid isPermaLink="false">raindrop:123</guid>
    <pubDate>Mon, 01 Jan 2026 00:00:00 GMT</pubDate>
    <description>…</description>
  </item>
</channel></rss>
```

- Newest 50 active items; no Trash.
- Escape XML; strip HTML from descriptions; include cover as `<enclosure>` optionally.
- Cache 5 minutes.

### 5.7 Sitemap and robots

- `/sitemap.xml`: all public profiles (`https://{username}.{domain}/`) and public
  collections, with `lastmod`; cap 50k URLs, split into sitemap index if larger.
- `/robots.txt`: allow public pages, disallow `/my`, `/settings`, `/account`, `/api`,
  `/v1`, `/media/private`; point to sitemap.
- Public pages must be crawlable without JS (server-rendered).

## 6. Public API read access

- `GET /raindrops/{collectionId}` for a public collection works anonymously, but the
  response MUST strip private fields:
  - no `email`, `collaborators` internals, `config`, `files.used`, `cache` link,
  - `creatorRef` limited to `_id`/`fullName` (already public-ish),
  - no `note` if `PUBLIC_SHOW_NOTES=false`.
- `GET /raindrop/{id}` for an item in a public collection is anonymous; same stripping.
- `GET /collection/{id}` anonymous only if public; include access level 1 for the
  anonymous principal (`for: 0` or omit).
- Writes and sharing endpoints always require auth.

## 7. Privacy and security

- Never expose invite tokens in logs or referrers. The join page should set
  `Referrer-Policy: no-referrer` and avoid third-party resources.
- Invite tokens are single-use or revocable; rotate on unshare.
- Public page owner email must be verified before publishing.
- A public collection does not make uploaded files or archives public beyond the
  raindrop link. Uploaded files in a public collection may be downloaded by anyone who
  can read the item; archives remain private.
- Public pages must not leak collaborator identities or counts if the owner considers
  them private. Boond does not show collaborators on public pages.
- Rate-limit public reads by IP to prevent scraping; allow search engine bots with a
  generous limit and identify them by UA (optional).

## 8. Acceptance tests

| Case | Expected |
| --- | --- |
| Owner invites link, user joins | collection appears; role correct |
| Reusable link used twice | both users join |
| Rotated link | old token 403, new works |
| Email invite wrong user | 403; correct user succeeds once |
| Viewer tries to edit | 403 |
| Member edits/creates | allowed; owner seen as owner |
| Member tries to invite | 403 |
| Member leaves | collection disappears; others unaffected |
| Owner unshares | all access revoked immediately |
| Parent share | child visible/writable per role |
| Public page | 200, no private fields |
| Unpublish | 404/410 immediately |
| Nested public | included per config |
| RSS | valid XML, 50 newest |
| Embed | frameable, compact |
| Sitemap | lists public only |
| Unverified owner publishes | 422 |
