DELETE FROM item_definition_effect
WHERE item_index BETWEEN 4038 AND 4042
  AND effect_slot = 2
  AND effect_code = 'EF_VOLATILE'
  AND effect_value = 198;

UPDATE item_definition
SET source_row = replace(source_row, ',EF_VOLATILE,198', ''),
    updated_at = now()
WHERE item_index BETWEEN 4038 AND 4042;
