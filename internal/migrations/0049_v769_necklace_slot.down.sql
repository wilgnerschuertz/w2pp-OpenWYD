UPDATE item_definition
SET position_code = 256,
    source_row = regexp_replace(source_row, ',65536,0,0,EF_CLASS,255,', ',256,0,0,EF_CLASS,255,'),
    updated_at = now()
WHERE item_index BETWEEN 640 AND 643
  AND position_code = 65536;
