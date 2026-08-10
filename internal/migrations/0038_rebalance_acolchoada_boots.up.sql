-- The A-grade Acolchoadas boot contributes seven points of defense. Keep the
-- normalized effect and the PostgreSQL source-row catalog in lockstep.
UPDATE item_definition_effect
SET effect_value = 7
WHERE item_index = 1565
  AND effect_code = 'EF_AC';

UPDATE item_definition
SET source_row = replace(source_row, 'EF_AC,4', 'EF_AC,7'),
    updated_at = now()
WHERE item_index = 1565;
