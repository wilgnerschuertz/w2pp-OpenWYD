DROP INDEX IF EXISTS account_blocked_until_idx;

ALTER TABLE account
    DROP COLUMN IF EXISTS blocked_until;
