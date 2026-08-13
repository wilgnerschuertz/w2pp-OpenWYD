-- A dedicated consumables merchant beside Galford in Armia.
INSERT INTO npc_definition
    (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
    ('Pocoes-Armia', 'Galford', 'Poções', TRUE, 0, 2079, 2099, 0, 1)
ON CONFLICT (slug) DO UPDATE
SET template_name = EXCLUDED.template_name,
    display_name = EXCLUDED.display_name,
    enabled = EXCLUDED.enabled,
    map_id = EXCLUDED.map_id,
    pos_x = EXCLUDED.pos_x,
    pos_y = EXCLUDED.pos_y,
    route_type = EXCLUDED.route_type,
    merchant = EXCLUDED.merchant;

DELETE FROM npc_shop_item
WHERE npc_id = (SELECT id FROM npc_definition WHERE slug = 'Pocoes-Armia');

-- Shop capacity is 27 slots. Select the first canonical consumables from the
-- Global catalog by name, while EF_38 remains the authoritative consumable tag.
INSERT INTO npc_shop_item (npc_id, slot, item_index, quantity)
SELECT n.id, selected.slot, selected.item_index, 1
FROM npc_definition n
JOIN LATERAL (
    SELECT row_number() OVER (ORDER BY i.item_index)::smallint - 1 AS slot,
           i.item_index
    FROM item_definition i
    WHERE EXISTS (
        SELECT 1 FROM item_definition_effect e
        WHERE e.item_index = i.item_index AND e.effect_code = 'EF_38'
    )
      AND i.name ~* '(potion|medicine|herb|chicken|chocolate|candy|experience|courage|recovery)'
    ORDER BY i.item_index
    LIMIT 27
) AS selected ON TRUE
WHERE n.slug = 'Pocoes-Armia'
ON CONFLICT (npc_id, slot) DO UPDATE
SET item_index = EXCLUDED.item_index, quantity = EXCLUDED.quantity;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
