-- Keep the first slots deterministic for gameplay validation.
INSERT INTO npc_shop_item (npc_id, slot, item_index, quantity)
SELECT n.id, v.slot, v.item_index, 1
FROM npc_definition n
CROSS JOIN (VALUES
    (0::smallint, 415),   -- Erva de Recuperação
    (1::smallint, 4139),  -- Baú de Experiência
    (2::smallint, 3314)   -- Frango
) AS v(slot, item_index)
WHERE n.slug = 'Pocoes-Armia'
ON CONFLICT (npc_id, slot) DO UPDATE
SET item_index = EXCLUDED.item_index, quantity = EXCLUDED.quantity;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
