DELETE FROM npc_definition
WHERE slug IN ('compositor-armia-test', 'aylin-armia-test', 'odin-armia-test');

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
