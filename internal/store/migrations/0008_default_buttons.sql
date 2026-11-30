-- One-time default for accounts created before the bookmark hover-button defaults
-- changed. An empty array was previously the default; users who explicitly wanted
-- no hover buttons can clear them again in Settings → Appearance.
UPDATE users
SET config = jsonb_set(
        config,
        '{raindrops_buttons}',
        '["select","new_tab","copy","edit","remove"]'::jsonb,
        true
    ),
    updated_at = now()
WHERE config->'raindrops_buttons' = '[]'::jsonb;
