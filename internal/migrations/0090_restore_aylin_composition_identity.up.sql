-- Aylin's +10 panel is hard-coded by the legacy client under merchant/head 55.
-- Migration 0089 temporarily routed every composition NPC through merchant 68,
-- which made Aylin indistinguishable from the generic Compositor.
UPDATE npc_definition
SET merchant = 55
WHERE slug = 'aylin-armia-test';

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
