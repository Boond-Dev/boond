# Admin console

The admin console is bundled into the API server and served at:

```text
<BOOND_PUBLIC_URL>/admin
```

It uses the normal Boond dark UI palette and the normal session cookie. Only
accounts with `users.is_admin = true` can sign in.

## Default admin

On startup Boond ensures the configured admin account exists:

```env
BOOND_ADMIN_USER=admin
BOOND_ADMIN_EMAIL=admin@localhost
BOOND_ADMIN_PASSWORD=
```

If the account does not exist and `BOOND_ADMIN_PASSWORD` is empty, a random
password is generated and written to the startup log once. Change the username or
password later in the admin Users tab.

## Tabs

- **Users** — create, edit, reset password, grant/revoke admin, and soft-delete users.
- **Environment** — edit an allowlisted set of `BOOND_*` values. Values are stored in
  the `settings` table and override `.env` after a server restart. The database URL,
  JWT secret, and bootstrap/admin password are deliberately not editable there.
- **Backups** — list, download, and delete local and S3-backed backup archives.
- **Database** — download a `pg_dump` SQL archive.

## Database dump

The container image includes `postgresql-client` so `/admin/api/dump` can run
`pg_dump`. Host binaries need `pg_dump` on `PATH`; without it the endpoint returns
`501`.

## Security notes

- Admin APIs require an authenticated admin session and use the same CSRF/origin
  checks as the rest of the API.
- Admin sessions cannot be created for non-admin users.
- Deleting the current admin account or removing your own admin role is rejected.
- `settings` values may include SMTP/S3 secrets and are readable by database
  administrators; secure the database accordingly.
