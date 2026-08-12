ALTER TABLE item RESET (autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor);
ALTER TABLE account RESET (fillfactor, autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor);
ALTER TABLE character RESET (fillfactor, autovacuum_vacuum_scale_factor, autovacuum_analyze_scale_factor);

DROP INDEX IF EXISTS item_account_owner_slot_uidx;
DROP INDEX IF EXISTS item_character_owner_slot_uidx;
