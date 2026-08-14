DELETE FROM npc_definition WHERE slug IN ('Colares-3405', 'Cintos-3405');
UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
