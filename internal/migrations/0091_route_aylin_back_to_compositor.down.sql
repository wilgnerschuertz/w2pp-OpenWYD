UPDATE npc_definition
SET merchant = 55
WHERE slug = 'aylin-armia-test';

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
