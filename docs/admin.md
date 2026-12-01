# Admin console

The admin console is bundled into the API server and served at:

```text
<BOOND_PUBLIC_URL>/admin
```

It uses the normal Boond dark UI palette and the normal session cookie. Only
accounts with `users.is_admin = true` can sign in.

## Default admin

On startup Boond creates the configured admin only when **no administrator exists**
and `BOOND_ADMIN_PASSWORD` is set (12+ characters):

```env
BOOND_ADMIN_USER=admin
BOOND_ADMIN_EMAIL=admin@localhost
BOOND_ADMIN_PASSWORD=
```

If no administrator exists and no password is configured, startup logs a warning and
continues without an admin. Create or reset one from the host:

```sh
BOOND_ADMIN_PASSWORD='...' boond admin create
BOOND_ADMIN_PASSWORD='...' boond admin reset-password
boond admin promote     # explicitly promote BOOND_ADMIN_USER; no password needed
boond admin reset-tfa   # disable 2FA for BOOND_ADMIN_USER after key rotation
```

No password is ever written to logs. Change the username/email/password later in the
Users tab; usernames such as `admin`, `root`, and `support` are reserved for signup.

## Tabs

- **Users** — create, edit, reset password, grant/revoke admin, and soft-delete users.
- **Environment** — edit an allowlisted set of `BOOND_*` values. Values are stored in
  the `settings` table and override `.env` after a server restart. Secret values
  (SMTP password, S3 keys, etc.) are AES-GCM encrypted at rest and are never returned
  by the API; the UI sends only changed keys. The database URL, JWT secret, and
  admin password are deliberately not editable there.
- **Backups** — a backup manager with per-user coverage (current bookmark count vs. latest backup), archive history, item/collection/highlight counts, sizes, destinations, errors, immediate per-user or bulk backup runs, and batch deletion of local/S3 archives.
  The operator `BOOND_S3_*` destination is the default; each user may instead set a
  personal S3 destination from the web Backups screen. Personal secrets are encrypted
  and scoped to that account, and user endpoints are public-address-only unless
  `BOOND_USER_S3_ALLOW_PRIVATE=true`.
- **Database** — download a `pg_dump` SQL archive.

## Database dump

The container image includes `postgresql-client` so `/admin/api/dump` can run
`pg_dump`. Host binaries need `pg_dump` on `PATH`; without it the endpoint returns
`501`. The database password is passed through `PGPASSWORD`, never on the command
line. Admin dump, settings changes, user changes, and backup downloads are written to
`audit_logs`.

## Security notes

- Admin APIs require an authenticated admin session and use the same CSRF/origin
  checks as the rest of the API.
- Admin sessions cannot be created for non-admin users.
- Deleting the current admin account or removing your own admin role is rejected.
- `settings` values may include SMTP/S3 secrets and are readable by database
  administrators; secure the database accordingly.

