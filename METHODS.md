# Methods

## Objective

Produce a behavioural specification of the Raindrop.io server that is complete enough
to implement a wire-compatible Go server (`Boond`) and, later, patch the official
clients to use it. The specification must distinguish **observed contract** (things a
client demonstrably depends on), **documented contract** (developer-site promises), and
**inference** (architecture that must exist to make the observed behaviour possible).

## Evidence hierarchy

1. **Client call sites** (`raindropio/app`, `desktop`, `android`) — strongest evidence
   for routes, verbs, payloads, response fields, cookies, headers, and retry behaviour.
2. **Official developer-site** — authoritative for public API semantics, limits, error
   shapes, OAuth, and timestamps.
3. **Type definitions, state reducers, validators, and fixtures** in the clients —
   evidence for field names, enums, nullability, and defaults.
4. **Build/config files** — evidence for hosts, API versions, feature flags, and
   third-party services.
5. **Public product documentation / help centre** — only for product behaviour that is
   not visible in code.
6. **Inference** — explicitly labelled; used for internal architecture that clients
   cannot observe.

Every non-obvious claim in `docs/` must cite one of:

- `ref:developer-site/path#Lx`
- `ref:app/path#Lx`
- `ref:desktop/path#Lx`
- `ref:android/path#Lx`
- `inference` (with reasoning)

## Working rules

- **Read-only references.** `_refs/` is git-ignored. Never modify it and never vendor
  client code into the server.
- **No secret collection.** Do not extract, print, commit, or use user tokens,
  cookies, client secrets, or signing keys found in history. Public client IDs and
  public endpoints are fine.
- **Clients are the oracle.** When docs and clients disagree, record both and design
  the server to satisfy the client while preserving documented behaviour where
  possible. Example: docs say `POST /raindrop`, client also sends `collectionId`.
- **Wire compatibility is not database compatibility.** Reproduce observable JSON,
  status codes, cookies, redirects, and side effects; do not reproduce MongoDB
  internals.
- **Every endpoint gets a test plan.** For each route: happy path, auth failure,
  validation failure, permission failure, pagination, and idempotency/retry notes.
- **Free-Pro policy is a product decision, not a protocol decision.** The wire API
  should still expose `pro: true` where clients expect it; gating logic is removed.

## Process

1. **Inventory.** Enumerate API hosts and every literal path in each client.
2. **Normalize.** Expand template strings and constants into a route table. Mark
   dynamic segments.
3. **Trace.** For each route, follow the call site into reducers/selectors to recover
   expected response fields and types.
4. **Cross-check.** Merge with developer-site. Note undocumented routes, fields, and
   status codes.
5. **Model.** Derive entities, relationships, invariants, indexes, and lifecycle
   rules (trash, restore, sharing, counts, ordering).
6. **Architecture.** Reconstruct services, storage, background jobs, caches, search,
   and external integrations from client-visible side effects.
7. **Specify.** Write endpoint-by-endpoint contracts, data model, auth, storage,
   jobs, permissions, error model, and compatibility rules.
8. **Verify.** Walk each client journey against the spec; flag gaps as open questions.
9. **Commit.** Update `PROGRESS.md`, commit with a descriptive message, push.

## Tooling

- `grep`/`glob` and file reads over shallow clones in `_refs/`.
- Small scripts for extracting string literals and template expressions.
- Subagents for independent repository/axis analyses; the root agent reconciles and
  owns final wording.
- `git` for atomic, documented commits.

## Definition of done for the specification

- Every route observed in any client appears in the route table with verb, auth,
  request, response, and error cases.
- Every persisted entity and relationship is modelled, including system collections.
- OAuth, cookie sessions, test tokens, JWT login, TOTP, and recovery flows are covered.
- File upload, covers, permanent copies, previews, exports, imports, and backups have
  storage and job designs.
- Search syntax and filter aggregation are specified.
- Pro features are mapped to always-on behaviour; AI/MCP is explicitly out of scope.
- A phased Go implementation plan with acceptance tests exists.
- Open questions are listed rather than silently guessed.
