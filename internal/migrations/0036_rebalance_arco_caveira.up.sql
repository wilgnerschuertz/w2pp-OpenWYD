-- Arco de Caveira is starter content for HT and is authored in PostgreSQL.
-- Its +9 instance carries the separate +30 EF_DAMAGE enhancement.
UPDATE item_definition_effect
SET effect_value = 323
WHERE item_index = 943
  AND effect_code = 'EF_DAMAGE';
