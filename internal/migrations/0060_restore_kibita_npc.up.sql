-- Kibita is the original citizenship NPC at NPCGener block 3811. It is managed
-- by the database so its presence survives automatic NPC reloads.
INSERT INTO npc_definition (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES ('kibita', 'Kibita', 'Kibita', TRUE, 0, 2135, 2104, 2, 0)
ON CONFLICT (slug) DO UPDATE SET
  template_name = EXCLUDED.template_name, display_name = EXCLUDED.display_name,
  enabled = TRUE, map_id = EXCLUDED.map_id, pos_x = EXCLUDED.pos_x,
  pos_y = EXCLUDED.pos_y, route_type = EXCLUDED.route_type, updated_at = now();
