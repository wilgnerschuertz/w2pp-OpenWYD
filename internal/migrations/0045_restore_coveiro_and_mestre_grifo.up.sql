BEGIN;

-- DB-managed NPC mode replaces only definitions present in npc_definition.
-- These two legacy merchants must be materialized from the DB or the generic
-- merchant skip in NPCGener makes them disappear.
INSERT INTO npc_definition (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
    ('Coveiro-2375-2104', 'Coveiro', 'Coveiro', true, 0, 2375, 2104, 2, 1),
    ('Mestre-Grifo-2116-2080', 'Mestre_Grifo', 'Mestre Grifo', true, 0, 2116, 2080, 2, 1)
ON CONFLICT (slug) DO UPDATE
SET template_name = EXCLUDED.template_name,
    display_name = EXCLUDED.display_name,
    enabled = true,
    map_id = EXCLUDED.map_id,
    pos_x = EXCLUDED.pos_x,
    pos_y = EXCLUDED.pos_y,
    route_type = EXCLUDED.route_type,
    merchant = EXCLUDED.merchant;

COMMIT;
