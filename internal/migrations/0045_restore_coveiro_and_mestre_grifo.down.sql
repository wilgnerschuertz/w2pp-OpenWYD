BEGIN;

DELETE FROM npc_definition
WHERE slug IN ('Coveiro-2375-2104', 'Mestre-Grifo-2116-2080');

COMMIT;
