-- The v769 client only exposes the generic Aylin composition panel reliably.
-- Keep the three Armia composition NPC identities, but route each of them to
-- that same client panel. The server distinguishes recipes exclusively from
-- the submitted ingredients, so no client-side quest table governs outcomes.
UPDATE npc_definition
SET merchant = 68
WHERE slug IN (
    'compositor-armia-test',
    'aylin-armia-test',
    'odin-armia-test'
);

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
