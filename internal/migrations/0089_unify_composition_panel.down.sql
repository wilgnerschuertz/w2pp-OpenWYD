-- Restore the original client merchant routes if this deployment is rolled back.
UPDATE npc_definition
SET merchant = CASE slug
    WHEN 'compositor-armia-test' THEN 224
    WHEN 'aylin-armia-test' THEN 68
    WHEN 'odin-armia-test' THEN 24
END
WHERE slug IN (
    'compositor-armia-test',
    'aylin-armia-test',
    'odin-armia-test'
);

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
