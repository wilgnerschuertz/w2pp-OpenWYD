DELETE FROM npc_shop_item
WHERE npc_id = (SELECT id FROM npc_definition WHERE slug = 'Pocoes-Armia');

DELETE FROM npc_definition WHERE slug = 'Pocoes-Armia';

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
