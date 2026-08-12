-- VIP remains an explicit account entitlement as well as having an expiry.
-- The boolean makes administrative queries simple; the timestamp remains the
-- source of the precise expiration instant.
ALTER TABLE account
    ADD COLUMN IF NOT EXISTS is_vip BOOLEAN NOT NULL DEFAULT TRUE;

ALTER TABLE account
    ALTER COLUMN vip_until DROP NOT NULL,
    ALTER COLUMN vip_until SET DEFAULT (now() + INTERVAL '30 days');

-- Preserve existing valid grants (including the temporary 2300 grants) and
-- normalize any already-expired row to the same disabled representation the
-- daily maintenance job uses.
UPDATE account
   SET is_vip = vip_until IS NOT NULL AND vip_until > now();

UPDATE account
   SET vip_until = NULL
 WHERE is_vip = FALSE;
