BEGIN;

DELETE FROM npc_definition
WHERE slug IN (
    'Jardineiro-2222-1714',
    'Kaizen-454-3910',
    'Hidra-668-3768',
    'Elfos-1303-4036'
);

COMMIT;
