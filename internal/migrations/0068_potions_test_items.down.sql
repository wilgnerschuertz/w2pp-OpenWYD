-- Restore the deterministic test slots to the first three catalog entries.
UPDATE npc_shop_item s
SET item_index = v.item_index, quantity = 1
FROM npc_definition n
CROSS JOIN (VALUES
    (0::smallint, 400),
    (1::smallint, 401),
    (2::smallint, 402)
) AS v(slot, item_index)
WHERE s.npc_id = n.id AND n.slug = 'Pocoes-Armia' AND s.slot = v.slot;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
