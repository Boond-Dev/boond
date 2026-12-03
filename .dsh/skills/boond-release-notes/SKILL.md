---
name: boond-release-notes
description: >
  Write or update Boond GitHub release notes and release assets. Use whenever a
  Boond version is released, a release is edited, or the user asks for release
  notes/changelog. Never publish generic "images updated" notes.
---

# Boond release notes

Every release must describe the **actual user-visible and operator-visible changes**
included in that version. A release body is not a build log and not a copy of the
previous release.

## Before writing

1. Identify the previous release tag and the new version:
   ```sh
   git tag --sort=-v:refname | head
   git log --oneline <previous-tag>..HEAD
   ```
2. Read the commits and changed files, not just commit subjects. Group them by:
   - Added
   - Fixed
   - Changed
   - Security
   - Upgrade/deployment notes
3. Check which artifacts were actually rebuilt:
   - `ghcr.io/boond-dev/server:vX.Y.Z`
   - `ghcr.io/boond-dev/web:vX.Y.Z`
   - extension version from `extension/version.json` and the ZIPs attached to the
     release
4. Only claim a change is in the release if its commit is an ancestor of the
   release tag. Do not copy notes from a later unreleased branch.

## Required release body shape

```markdown
## Boond vX.Y.Z

One or two sentences describing the main reason for this release.

### Added
- ...

### Fixed
- ...

### Changed
- ...

### Security
- ...

### Upgrade notes
- Required env/config changes, migrations, or compatibility notes.

### Images
- `ghcr.io/boond-dev/server:vX.Y.Z` / `latest`
- `ghcr.io/boond-dev/web:vX.Y.Z` / `latest`

### Extensions
- `6.8.6-bX.Y` — `boond-chrome.zip`, `boond-firefox.zip` (or state "unchanged")
- AMO/Firefox ID: `boond@drifty.win`

### Demo and docs
- Web: https://web.200144.xyz
- API: https://api.200144.xyz
- API docs: https://api.200144.xyz/docs
- Demo: `demo` / `demodemo`

### Deploy
```sh
docker compose pull
docker compose up -d
```
```

Omit empty sections. Keep every bullet specific enough that a user can tell what
changed without reading commits.

## Publishing

- Create the git tag first, then the GitHub release (or use an existing tag).
- Attach the current extension ZIPs when the extension changed.
- Update the release body through the GitHub API; do not leave the auto-generated
  "What's Changed" placeholder.
- Re-read the published body after updating and verify it names the actual fixes,
  image tags, extension version, and deployment notes.
- Keep `AGENTS.md`, `VERSION`, and `docs/releases.md` in sync with the latest
  released version.
