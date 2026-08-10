-- Refinement is calculated by tmServer. The catalog must retain the +0 base.
UPDATE item_definition_effect
SET effect_value = 4
WHERE item_index = 1565
  AND effect_code = 'EF_AC';

UPDATE item_definition
SET source_row = replace(source_row, 'EF_AC,7', 'EF_AC,4'),
    updated_at = now()
WHERE item_index = 1565;
