-- Client 7.69 moves the original necklace family into its added necklace
-- slot (display slot 17 / zero-based Equip[16]). The legacy content CSV used
-- 256 (the old accessory mask), while the 7.69 ItemList uses 65536.
UPDATE item_definition
SET position_code = 65536,
    source_row = regexp_replace(source_row, ',256,0,0,EF_CLASS,255,', ',65536,0,0,EF_CLASS,255,'),
    updated_at = now()
WHERE item_index BETWEEN 640 AND 643
  AND position_code = 256;
