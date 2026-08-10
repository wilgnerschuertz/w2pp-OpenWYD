-- tmServer receives the PostgreSQL-owned source_row catalogue, not the
-- normalized effect projection. Keep both representations in sync.
UPDATE item_definition
SET source_row = replace(source_row, 'EF_DAMAGE,170', 'EF_DAMAGE,323'),
    updated_at = now()
WHERE item_index = 943;
