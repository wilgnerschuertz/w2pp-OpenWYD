-- The preceding catalogue values were already universal.  Keep the rollback
-- data-safe and only refresh the dynamically polled NPC configuration.
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
