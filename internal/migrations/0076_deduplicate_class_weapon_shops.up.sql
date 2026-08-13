-- Some ItemList entries carry EF_CLASS more than once. Deduplicate by item id
-- before pagination so a merchant never repeats an item on a trailing page.
DELETE FROM npc_shop_item WHERE npc_id IN (SELECT id FROM npc_definition WHERE slug ~ '^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[1-7]$');

WITH class_mask(slug,mask) AS (VALUES ('Huntress',8),('Foema',2),('BeastMaster',4),('TransKnight',1)),
target(slug,page) AS (SELECT 'Armas-' || c.slug || '-' || g.page, g.page-1 FROM class_mask c CROSS JOIN generate_series(1,7) g(page)),
candidate AS (SELECT DISTINCT c.slug,i.item_index,i.req_level FROM class_mask c JOIN item_definition_effect e ON e.effect_code='EF_18' AND ((e.effect_value & c.mask)<>0 OR e.effect_value=255) JOIN item_definition i ON i.item_index=e.item_index WHERE i.item_index BETWEEN 801 AND 4429 AND i.position_code IN(64,192) AND i.name NOT LIKE '[Desativado]%' AND NOT EXISTS(SELECT 1 FROM item_definition_effect l WHERE l.item_index=i.item_index AND l.effect_code='EF_87' AND l.effect_value>5)),
numbered AS (SELECT slug,item_index,row_number() OVER(PARTITION BY slug ORDER BY req_level,item_index)-1 rn FROM candidate)
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM numbered c JOIN target t ON t.slug=c.slug AND t.page=c.rn/27 JOIN npc_definition n ON n.slug=t.slug WHERE c.rn<189;
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
