-- Admin console, admin flag, and persisted environment overrides.
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_admin BOOLEAN NOT NULL DEFAULT FALSE;

CREATE TABLE IF NOT EXISTS settings (
    key        TEXT PRIMARY KEY,
    value      TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Preserve the conventional admin account created by older deployments.
UPDATE users SET is_admin = TRUE
WHERE username = 'admin' AND deleted_at IS NULL
  AND (SELECT count(*) FROM users WHERE deleted_at IS NULL) = 1;
