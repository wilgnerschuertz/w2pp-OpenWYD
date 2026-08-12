-- Each persisted slot is unique within its ownership scope.  These indexes are
-- both an anti-dup invariant and the conflict target for incremental snapshots.
CREATE UNIQUE INDEX item_character_owner_slot_uidx
    ON item (character_id, owner_kind, slot)
    WHERE character_id IS NOT NULL;

CREATE UNIQUE INDEX item_account_owner_slot_uidx
    ON item (account_id, owner_kind, slot)
    WHERE account_id IS NOT NULL;

-- Character/account rows are hot update targets.  Leaving room on each page
-- makes frequent in-place updates cheaper and reduces index churn.
ALTER TABLE character SET (fillfactor = 85, autovacuum_vacuum_scale_factor = 0.05, autovacuum_analyze_scale_factor = 0.02);
ALTER TABLE account SET (fillfactor = 85, autovacuum_vacuum_scale_factor = 0.05, autovacuum_analyze_scale_factor = 0.02);
ALTER TABLE item SET (autovacuum_vacuum_scale_factor = 0.05, autovacuum_analyze_scale_factor = 0.02);
