-- Quest 256 tickets are activated by right-click. Mark them like the EXP
-- chest so catalog consumers classify them as usable rather than equipment.
INSERT INTO item_definition_effect (item_index, effect_slot, effect_code, effect_value)
SELECT source.item_index, source.effect_slot, source.effect_code, source.effect_value
FROM (VALUES
    (4038, 2, 'EF_VOLATILE', 198),
    (4039, 2, 'EF_VOLATILE', 198),
    (4040, 2, 'EF_VOLATILE', 198),
    (4041, 2, 'EF_VOLATILE', 198),
    (4042, 2, 'EF_VOLATILE', 198)
) AS source(item_index, effect_slot, effect_code, effect_value)
JOIN item_definition AS definition ON definition.item_index = source.item_index
ON CONFLICT (item_index, effect_slot) DO UPDATE
SET effect_code = EXCLUDED.effect_code,
    effect_value = EXCLUDED.effect_value;

UPDATE item_definition
SET source_row = replace(source_row, 'EF_SANC,9', 'EF_SANC,9,EF_VOLATILE,198'),
    updated_at = now()
WHERE item_index BETWEEN 4038 AND 4042
  AND source_row NOT LIKE '%EF_VOLATILE,198%';
