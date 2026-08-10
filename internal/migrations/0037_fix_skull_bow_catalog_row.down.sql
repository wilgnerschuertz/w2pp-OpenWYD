UPDATE item_definition
SET source_row = replace(source_row, 'EF_DAMAGE,323', 'EF_DAMAGE,170'),
    updated_at = now()
WHERE item_index = 943;
