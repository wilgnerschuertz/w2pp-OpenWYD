DELETE FROM npc_shop_item WHERE npc_id IN (SELECT id FROM npc_definition WHERE slug ~ '^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[4-7]$' OR slug ~ '^(Brincos|Amuletos|Ankhs|Orbs|Escudos)-[1-2]$');
DELETE FROM npc_definition WHERE slug ~ '^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[4-7]$' OR slug ~ '^(Brincos|Amuletos|Ankhs|Orbs|Escudos)-[1-2]$';
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
