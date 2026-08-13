-- Bring the original composition NPC models to Armia for the composition
-- validation cycle. Their raw templates carry the client-recognized merchant
-- codes: Compositor=224, Aylin=68 and Alquimista_Odin=24.
INSERT INTO npc_definition
    (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
    ('compositor-armia-test', 'Compositor', 'Compositor', TRUE, 0, 2098, 2100, 0, 224),
    ('aylin-armia-test', 'Aylin', 'Aylin', TRUE, 0, 2100, 2100, 0, 68),
    ('odin-armia-test', 'Alquimista_Odin', 'Odin', TRUE, 0, 2102, 2100, 0, 24)
ON CONFLICT (slug) DO UPDATE
SET template_name = EXCLUDED.template_name,
    display_name = EXCLUDED.display_name,
    enabled = EXCLUDED.enabled,
    map_id = EXCLUDED.map_id,
    pos_x = EXCLUDED.pos_x,
    pos_y = EXCLUDED.pos_y,
    route_type = EXCLUDED.route_type,
    merchant = EXCLUDED.merchant;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
