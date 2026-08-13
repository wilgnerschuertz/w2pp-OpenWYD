UPDATE npc_definition SET display_name = CASE
    WHEN slug LIKE 'FM-%' THEN replace(slug, 'FM-', 'FM ')
    WHEN slug LIKE 'TK-%' THEN replace(slug, 'TK-', 'TK ')
    WHEN slug LIKE 'BM-%' THEN replace(slug, 'BM-', 'BM ')
    ELSE display_name
END
WHERE slug LIKE 'FM-%' OR slug LIKE 'TK-%' OR slug LIKE 'BM-%';

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
