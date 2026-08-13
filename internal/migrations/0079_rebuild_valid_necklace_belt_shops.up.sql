-- Tier-2 placeholder rows have nPos=0 and EF_0 only; they render as icons but
-- cannot be equipped or described by the client. Keep only real slot entries.
DELETE FROM npc_shop_item WHERE npc_id IN (SELECT id FROM npc_definition WHERE slug IN ('Colares-Global','Cintos-Global'));
WITH chosen AS (SELECT item_index,row_number() OVER(ORDER BY item_index)-1 rn FROM item_definition WHERE position_code=65536 AND item_index<=4429 AND name NOT LIKE '[Desativado]%')
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity) SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN npc_definition n ON n.slug='Colares-Global' WHERE c.rn<27;
WITH chosen AS (SELECT item_index,row_number() OVER(ORDER BY item_index)-1 rn FROM item_definition WHERE position_code=131072 AND item_index<=4429 AND name NOT LIKE '[Desativado]%')
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity) SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN npc_definition n ON n.slug='Cintos-Global' WHERE c.rn<27;
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
