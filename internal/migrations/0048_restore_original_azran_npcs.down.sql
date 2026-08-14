DELETE FROM npc_definition WHERE slug IN (
    'Arnold-azran-original', 'Ferreiro_-azran-original', 'Rapein_-azran-original',
    'Arnod_-azran-original', 'Rainy_-azran-original', 'Kara-azran-original',
    'Shaman-azran-original', 'Jeffi-azran-original', 'Compositor-azran-original',
    'Aylin-azran-original'
);

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
