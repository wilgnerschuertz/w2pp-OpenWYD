BEGIN;

-- Merchant NPC generators are replaced by DB-managed definitions when NPC
-- editing is enabled. Restore the complete Quest 256 chain so every ticket
-- navigation destination has the NPC that consumes it and starts the trial.
INSERT INTO npc_definition (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
    ('Coveiro-2375-2104', 'Coveiro', 'Coveiro', true, 0, 2375, 2104, 2, 1),
    ('Jardineiro-2222-1714', 'Jardineiro', 'Jardineiro', true, 0, 2222, 1714, 2, 1),
    ('Kaizen-454-3910', 'Patrulha_', 'Kaizen', true, 0, 454, 3910, 2, 1),
    ('Hidra-668-3768', 'Patrulha', 'Hidra', true, 0, 668, 3768, 2, 1),
    ('Elfos-1303-4036', 'Guarda', 'Elfos', true, 0, 1303, 4036, 2, 1)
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
