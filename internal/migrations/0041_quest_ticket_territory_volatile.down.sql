UPDATE item_definition_effect
SET effect_value = 198
WHERE item_index BETWEEN 4038 AND 4042
  AND effect_code = 'EF_VOLATILE'
  AND effect_value = 188;

UPDATE item_definition
SET source_row = replace(source_row, 'EF_VOLATILE,188', 'EF_VOLATILE,198'),
    updated_at = now()
WHERE item_index BETWEEN 4038 AND 4042;
