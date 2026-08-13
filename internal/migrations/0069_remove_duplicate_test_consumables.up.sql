-- Keep only the canonical test items: 415 (herb), 3314 (chicken), 4144 (XP box).
DELETE FROM npc_shop_item
WHERE item_index IN (4139, 4140, 3318);

UPDATE item_definition
SET name = '[Desativado] ' || name,
    source_row = item_index::text || ',[Desativado] ' || name || ',0,0.0.0.0.0,0,0,0,0,0'
WHERE item_index IN (4139, 4140, 3318);

DELETE FROM item_definition_effect WHERE item_index IN (4139, 4140, 3318);
UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
