# Boond specification chapters

The canonical entry point is [`../SPEC.md`](../SPEC.md). These chapters provide the
detail that would make the main spec unreadable if inlined. They are normative unless a
chapter explicitly labels a section "inference" or "open question".

| Chapter | Contents |
| --- | --- |
| [`api-reference.md`](api-reference.md) | Endpoint-by-endpoint request/response tables, examples, errors |
| [`data-model.md`](data-model.md) | Entity model, invariants, PostgreSQL DDL, indexes |
| [`architecture.md`](architecture.md) | Reconstructed Raindrop.io architecture and Boond target design |
| [`auth-security.md`](auth-security.md) | Sessions, OAuth, TOTP, JWT handoff, CSRF, SSRF, threat model |
| [`storage-media.md`](storage-media.md) | Object storage, uploads, covers, archives, previews, signed URLs |
| [`search.md`](search.md) | Query grammar, ranking, filters, duplicate detection |
| [`import-export.md`](import-export.md) | Import formats, parsers, exports, backups |
| [`backup-format.md`](backup-format.md) | Lossless Boond backup ZIP/JSON/HTML format and restore rules |
| [`admin.md`](admin.md) | Bundled admin console, default admin account, env overrides, and dumps |
| [`sharing-public.md`](sharing-public.md) | Collaborators, invite links, public pages, RSS |
| [`pro-features.md`](pro-features.md) | Every non-AI Pro feature and its free-Boond behaviour |
| [`client-compatibility.md`](client-compatibility.md) | Host/path/cookie patching plan for all clients |
| [`implementation-plan.md`](implementation-plan.md) | Go package layout, milestones, interfaces |
| [`testing.md`](testing.md) | Contract, integration, security, and load test plans |
| [`open-questions.md`](open-questions.md) | Unknowns that need a decision or live-server probe |

See [`auth-security.md`](auth-security.md) for the authentication and session controls,
and [`admin.md`](admin.md) for deployment and operator guidance.

## Evidence conventions

- `app:path#Lx` refers to `https://github.com/raindropio/app`.
- `desktop:path#Lx` refers to `https://github.com/raindropio/desktop`.
- `android:path#Lx` refers to `https://github.com/raindropio/android`.
- `developer-site:path#Lx` refers to `https://github.com/raindropio/developer-site`.
- `[inference]` marks a design choice not directly observable in client code or docs.
- `[decision]` marks a deliberate Boond choice where the legacy server is unknown or
  inconsistent.

Reference checkouts are local-only in `_refs/` and are not committed.

