-- A single NPC shop holds 27 entries. The 7.69 accessory catalog has exactly
-- 27 necklaces and 27 belts, so they are offered by two adjacent merchants
-- using Galford's existing client model (no new client mesh is required).
INSERT INTO npc_definition (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant) VALUES
    ('Colares-3405', 'Galford', 'Colares', TRUE, 0, 2080, 2099, 0, 1),
    ('Cintos-3405', 'Galford', 'Cintos', TRUE, 0, 2081, 2099, 0, 1)
ON CONFLICT (slug) DO UPDATE
SET template_name = EXCLUDED.template_name,
    display_name = EXCLUDED.display_name,
    enabled = EXCLUDED.enabled,
    map_id = EXCLUDED.map_id,
    pos_x = EXCLUDED.pos_x,
    pos_y = EXCLUDED.pos_y,
    route_type = EXCLUDED.route_type,
    merchant = EXCLUDED.merchant;

INSERT INTO npc_shop_item (npc_id, slot, item_index, quantity)
SELECT n.id, s.slot, s.item_index, 1
FROM npc_definition n
JOIN LATERAL (
    SELECT gs AS slot, 5750 + gs AS item_index FROM generate_series(0, 26) AS gs
) AS s ON n.slug = 'Colares-3405'
JOIN item_definition i ON i.item_index = s.item_index
ON CONFLICT (npc_id, slot) DO UPDATE
SET item_index = EXCLUDED.item_index, quantity = EXCLUDED.quantity;

INSERT INTO npc_shop_item (npc_id, slot, item_index, quantity)
SELECT n.id, s.slot, s.item_index, 1
FROM npc_definition n
JOIN LATERAL (
    SELECT gs AS slot, 5700 + gs AS item_index FROM generate_series(0, 26) AS gs
) AS s ON n.slug = 'Cintos-3405'
JOIN item_definition i ON i.item_index = s.item_index
ON CONFLICT (npc_id, slot) DO UPDATE
SET item_index = EXCLUDED.item_index, quantity = EXCLUDED.quantity;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
