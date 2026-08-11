BEGIN;

DELETE FROM mob_drop_rule
WHERE template_name IN ('Esqueleto', 'Aparicao')
  AND slot = 63
  AND item_index = 4117;

COMMIT;
