-- Names and shop composition are content policy. Keep historical instances
-- intact on rollback and refresh the dynamically polled NPC configuration.
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
