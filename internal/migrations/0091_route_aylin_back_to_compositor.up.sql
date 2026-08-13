-- The Go client now exposes the +10 recipe as a second option in Compositor.
-- Keep Aylin in the neutral composition group; only Compositor is the Go
-- workstation selected by name in the client runtime.
UPDATE npc_definition
SET merchant = 68
WHERE slug = 'aylin-armia-test';

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
