DELETE FROM npc_shop_item WHERE npc_id IN (SELECT id FROM npc_definition WHERE slug LIKE '%-Global' OR slug ~ '^(Huntress|FM|BM|TK|Arma)-[1-3]$');
DELETE FROM npc_definition WHERE slug LIKE '%-Global' OR slug ~ '^(Huntress|FM|BM|TK|Arma)-[1-3]$';
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
