# Backup format

Boond backups are generated from **Settings → Backups** or `GET /v1/backup`.
A backup directory contains three files:

| File | Purpose |
| --- | --- |
| `backup.html` | Nested Netscape bookmark file for Raindrop/browser interoperability |
| `backup.csv` | Flat CSV with folder paths for spreadsheet/import use |
| `backup.json` | Full-fidelity Boond manifest, used first when restoring a ZIP |

## `backup.json` — `boond.backup.v1`

The manifest is the source of truth. It contains:

- `user`: account profile and config (no password hash, TOTP secret, or recovery codes)
- `config`: the user config map
- `collections`: collection ID, `parentId`, title, description, slug, sort, color,
  cover, created/updated timestamps
- `raindrops`: all raindrop fields, including excerpt, note, tags, important, cover,
  media, file metadata, cache metadata, reminder, highlights, created/updated,
  canonical URL, duplicate key, and trash origin
- `tags`: sorted unique tags
- `counts`: collection, raindrop, tag, and highlight totals
- `schema`, `version`, `createdAt`, `checksumAlgorithm`, and `checksum`

The checksum is SHA-256 over the document with the `checksum` field omitted.

## Restoring

Upload the whole backup ZIP to **Settings → Import**. The importer prefers
`backup.json` over the lossy HTML/CSV members and restores the collection tree,
descriptions, notes, flags, covers, tags, dates, and highlights. The HTML/CSV files
remain useful for interoperability with Raindrop and other bookmark managers.

## HTML compatibility fields

`backup.html` uses the nested `<DL>` tree and these attributes:

- `HREF`, `ADD_DATE`, `LAST_MODIFIED`, `TAGS`
- `DATA-COVER`
- `DATA-IMPORTANT`
- `DATA-NOTE`

The bookmark description is written as `<DD>`, matching Raindrop's export format.
