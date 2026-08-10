-- Quest 256 tickets must use the same client activation class as Entrada do
-- Território (N). Volatile 188 makes the legacy client send MSG_UseItem on a
-- double-click; tmServer then dispatches each ticket by its item index.
UPDATE item_definition_effect
SET effect_value = 188
WHERE item_index BETWEEN 4038 AND 4042
  AND effect_code = 'EF_VOLATILE';

UPDATE item_definition
SET source_row = replace(source_row, 'EF_VOLATILE,198', 'EF_VOLATILE,188'),
    updated_at = now()
WHERE item_index BETWEEN 4038 AND 4042;
