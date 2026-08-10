-- Temporary bans are represented by one expiry timestamp.  is_blocked remains
-- the explicit permanent-ban flag, so clearing a temporary ban cannot
-- accidentally lift a permanent moderation decision.
ALTER TABLE account
    ADD COLUMN blocked_until TIMESTAMPTZ;

CREATE INDEX account_blocked_until_idx
    ON account (blocked_until)
    WHERE blocked_until IS NOT NULL;
