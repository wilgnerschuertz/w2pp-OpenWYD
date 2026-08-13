-- Complete the test shops with every base weapon supported by each mortal
-- class. EF_ITEMLEVEL=6 is an already-created ancient result, not stock.

INSERT INTO npc_definition(slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
 ('Armas-Huntress-4','Galford','Armas Huntress 4',TRUE,0,2074,2103,0,1),('Armas-Huntress-5','Galford','Armas Huntress 5',TRUE,0,2075,2103,0,1),('Armas-Huntress-6','Galford','Armas Huntress 6',TRUE,0,2076,2103,0,1),('Armas-Huntress-7','Galford','Armas Huntress 7',TRUE,0,2077,2103,0,1),
 ('Armas-Foema-4','Galford','Armas Foema 4',TRUE,0,2078,2103,0,1),('Armas-Foema-5','Galford','Armas Foema 5',TRUE,0,2079,2103,0,1),('Armas-Foema-6','Galford','Armas Foema 6',TRUE,0,2080,2103,0,1),('Armas-Foema-7','Galford','Armas Foema 7',TRUE,0,2081,2103,0,1),
 ('Armas-BeastMaster-4','Galford','Armas BeastMaster 4',TRUE,0,2082,2103,0,1),('Armas-BeastMaster-5','Galford','Armas BeastMaster 5',TRUE,0,2083,2103,0,1),('Armas-BeastMaster-6','Galford','Armas BeastMaster 6',TRUE,0,2084,2103,0,1),('Armas-BeastMaster-7','Galford','Armas BeastMaster 7',TRUE,0,2085,2103,0,1),
 ('Armas-TransKnight-4','Galford','Armas TransKnight 4',TRUE,0,2086,2103,0,1),('Armas-TransKnight-5','Galford','Armas TransKnight 5',TRUE,0,2087,2103,0,1),('Armas-TransKnight-6','Galford','Armas TransKnight 6',TRUE,0,2088,2103,0,1),('Armas-TransKnight-7','Galford','Armas TransKnight 7',TRUE,0,2089,2103,0,1),
 ('Brincos-1','Galford','Brincos e Anéis 1',TRUE,0,2090,2103,0,1),('Brincos-2','Galford','Brincos e Anéis 2',TRUE,0,2091,2103,0,1),
 ('Amuletos-1','Galford','Amuletos',TRUE,0,2092,2103,0,1),('Ankhs-1','Galford','Ankhs e Planetas 1',TRUE,0,2093,2103,0,1),('Ankhs-2','Galford','Ankhs e Planetas 2',TRUE,0,2094,2103,0,1),
 ('Orbs-1','Galford','Orbs e Olhos',TRUE,0,2095,2103,0,1),('Escudos-1','Galford','Escudos 1',TRUE,0,2096,2103,0,1),('Escudos-2','Galford','Escudos 2',TRUE,0,2097,2103,0,1)
ON CONFLICT(slug) DO UPDATE SET display_name=EXCLUDED.display_name,enabled=TRUE,map_id=EXCLUDED.map_id,pos_x=EXCLUDED.pos_x,pos_y=EXCLUDED.pos_y,route_type=EXCLUDED.route_type,merchant=1;

DELETE FROM npc_shop_item WHERE npc_id IN (SELECT id FROM npc_definition WHERE slug ~ '^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[1-7]$' OR slug ~ '^(Brincos|Amuletos|Ankhs|Orbs|Escudos)-[1-2]$');

WITH class_mask(class_key,mask) AS (VALUES ('Huntress',8),('Foema',2),('BeastMaster',4),('TransKnight',1)),
target(slug,class_key,page) AS (VALUES
 ('Armas-Huntress-1','Huntress',0),('Armas-Huntress-2','Huntress',1),('Armas-Huntress-3','Huntress',2),('Armas-Huntress-4','Huntress',3),('Armas-Huntress-5','Huntress',4),('Armas-Huntress-6','Huntress',5),('Armas-Huntress-7','Huntress',6),
 ('Armas-Foema-1','Foema',0),('Armas-Foema-2','Foema',1),('Armas-Foema-3','Foema',2),('Armas-Foema-4','Foema',3),('Armas-Foema-5','Foema',4),('Armas-Foema-6','Foema',5),('Armas-Foema-7','Foema',6),
 ('Armas-BeastMaster-1','BeastMaster',0),('Armas-BeastMaster-2','BeastMaster',1),('Armas-BeastMaster-3','BeastMaster',2),('Armas-BeastMaster-4','BeastMaster',3),('Armas-BeastMaster-5','BeastMaster',4),('Armas-BeastMaster-6','BeastMaster',5),('Armas-BeastMaster-7','BeastMaster',6),
 ('Armas-TransKnight-1','TransKnight',0),('Armas-TransKnight-2','TransKnight',1),('Armas-TransKnight-3','TransKnight',2),('Armas-TransKnight-4','TransKnight',3),('Armas-TransKnight-5','TransKnight',4),('Armas-TransKnight-6','TransKnight',5),('Armas-TransKnight-7','TransKnight',6)),
chosen AS (SELECT c.class_key,i.item_index,row_number() OVER(PARTITION BY c.class_key ORDER BY i.req_level,i.item_index)-1 rn FROM class_mask c JOIN item_definition_effect e ON e.effect_code='EF_18' AND ((e.effect_value & c.mask)<>0 OR e.effect_value=255) JOIN item_definition i ON i.item_index=e.item_index WHERE i.item_index BETWEEN 801 AND 4429 AND i.position_code IN(64,192) AND i.name NOT LIKE '[Desativado]%' AND NOT EXISTS(SELECT 1 FROM item_definition_effect l WHERE l.item_index=i.item_index AND l.effect_code='EF_87' AND l.effect_value>5))
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity) SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN target t ON t.class_key=c.class_key AND t.page=c.rn/27 JOIN npc_definition n ON n.slug=t.slug WHERE c.rn<189;

WITH target(slug,position_code,page) AS (VALUES ('Brincos-1',256,0),('Brincos-2',256,1),('Amuletos-1',512,0),('Ankhs-1',2048,0),('Ankhs-2',2048,1),('Orbs-1',1024,0),('Escudos-1',128,0),('Escudos-2',128,1)), chosen AS (SELECT i.position_code,i.item_index,row_number() OVER(PARTITION BY i.position_code ORDER BY i.item_index)-1 rn FROM item_definition i WHERE i.item_index<=4429 AND i.position_code IN(128,256,512,1024,2048) AND i.name NOT LIKE '[Desativado]%')
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity) SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN target t ON t.position_code=c.position_code AND t.page=c.rn/27 JOIN npc_definition n ON n.slug=t.slug;

-- Existing necklace/belt vendors already cover all entries in the current 7.60 catalogue.
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
