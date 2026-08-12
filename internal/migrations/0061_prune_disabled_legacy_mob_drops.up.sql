BEGIN;

-- Legacy Carry[] loot was imported once only to preserve the original server.
-- Drops are now explicitly authored in PostgreSQL, so unpublished rows are
-- dead data and must not remain available for an accidental re-enable.
DELETE FROM mob_drop_rule
WHERE enabled = false;

COMMIT;
