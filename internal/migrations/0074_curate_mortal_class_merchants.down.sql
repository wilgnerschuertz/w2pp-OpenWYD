DELETE FROM npc_shop_item WHERE npc_id IN (
    SELECT id FROM npc_definition WHERE slug ~ '^(Huntress|FM|BM|TK)-[4-6]$'
);
DELETE FROM npc_definition WHERE slug ~ '^(Huntress|FM|BM|TK)-[4-6]$';
UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
