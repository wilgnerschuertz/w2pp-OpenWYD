-- Replace the temporary Armia test vendors with deterministic category shops.
DELETE FROM npc_shop_item WHERE npc_id IN (
    SELECT id FROM npc_definition WHERE slug IN (
        'Colares-3405','Cintos-3405','Fadas-6080','Montarias-6073',
        'Arma_Arch-6070','Arma_SemiDeus-6099','Entradas-6079','Evolucao-6071',
        'Tintas-6074','Pocoes-Armia'
    )
);
DELETE FROM npc_definition WHERE slug IN (
    'Colares-3405','Cintos-3405','Fadas-6080','Montarias-6073',
    'Arma_Arch-6070','Arma_SemiDeus-6099','Entradas-6079','Evolucao-6071',
    'Tintas-6074','Pocoes-Armia'
);

INSERT INTO npc_definition
    (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
    ('Huntress-1','Galford','Huntress 1',TRUE,0,2074,2097,0,1),
    ('Huntress-2','Galford','Huntress 2',TRUE,0,2075,2097,0,1),
    ('Huntress-3','Galford','Huntress 3',TRUE,0,2076,2097,0,1),
    ('FM-1','Galford','FM 1',TRUE,0,2077,2097,0,1),
    ('FM-2','Galford','FM 2',TRUE,0,2078,2097,0,1),
    ('FM-3','Galford','FM 3',TRUE,0,2079,2097,0,1),
    ('BM-1','Galford','BM 1',TRUE,0,2080,2097,0,1),
    ('BM-2','Galford','BM 2',TRUE,0,2081,2097,0,1),
    ('BM-3','Galford','BM 3',TRUE,0,2082,2097,0,1),
    ('TK-1','Galford','TK 1',TRUE,0,2083,2097,0,1),
    ('TK-2','Galford','TK 2',TRUE,0,2084,2097,0,1),
    ('TK-3','Galford','TK 3',TRUE,0,2085,2097,0,1),
    ('Arma-1','Galford','Arma 1',TRUE,0,2074,2101,0,1),
    ('Arma-2','Galford','Arma 2',TRUE,0,2075,2101,0,1),
    ('Arma-3','Galford','Arma 3',TRUE,0,2076,2101,0,1),
    ('Fadas-Global','Galford','Fadas',TRUE,0,2077,2101,0,1),
    ('Consumiveis-Global','Galford','Consumíveis',TRUE,0,2078,2101,0,1),
    ('Montarias-Global','Galford','Montarias',TRUE,0,2079,2101,0,1),
    ('Colares-Global','Galford','Colares',TRUE,0,2080,2101,0,1),
    ('Cintos-Global','Galford','Cintos',TRUE,0,2081,2101,0,1)
ON CONFLICT (slug) DO UPDATE SET
    display_name=EXCLUDED.display_name, enabled=TRUE, map_id=EXCLUDED.map_id,
    pos_x=EXCLUDED.pos_x, pos_y=EXCLUDED.pos_y, merchant=1;

-- Helper pattern: one category is split into three 27-slot vendors.
WITH chosen AS (
    SELECT i.item_index, row_number() OVER (ORDER BY i.item_index)-1 AS rn
    FROM item_definition i
    WHERE i.position_code IN (2,4,8,16,32)
      AND i.name ~* '(Hunter|Huntress)'
), targets AS (SELECT * FROM (VALUES ('Huntress-1',0),('Huntress-2',1),('Huntress-3',2)) v(slug,grp))
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN targets t ON floor(c.rn/27)=t.grp JOIN npc_definition n ON n.slug=t.slug WHERE c.rn<81;

WITH chosen AS (
    SELECT i.item_index, row_number() OVER (ORDER BY i.item_index)-1 AS rn
    FROM item_definition i WHERE i.position_code IN (2,4,8,16,32) AND i.name ~* '(Foema|Foema)'
), targets AS (SELECT * FROM (VALUES ('FM-1',0),('FM-2',1),('FM-3',2)) v(slug,grp))
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN targets t ON floor(c.rn/27)=t.grp JOIN npc_definition n ON n.slug=t.slug WHERE c.rn<81;

WITH chosen AS (
    SELECT i.item_index, row_number() OVER (ORDER BY i.item_index)-1 AS rn
    FROM item_definition i WHERE i.position_code IN (2,4,8,16,32) AND i.name ~* '(Beast|Beastmaster|Wolf_Master)'
), targets AS (SELECT * FROM (VALUES ('BM-1',0),('BM-2',1),('BM-3',2)) v(slug,grp))
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN targets t ON floor(c.rn/27)=t.grp JOIN npc_definition n ON n.slug=t.slug WHERE c.rn<81;

WITH chosen AS (
    SELECT i.item_index, row_number() OVER (ORDER BY i.item_index)-1 AS rn
    FROM item_definition i WHERE i.position_code IN (2,4,8,16,32) AND i.name ~* '(Transknight|Templer|Titan)'
), targets AS (SELECT * FROM (VALUES ('TK-1',0),('TK-2',1),('TK-3',2)) v(slug,grp))
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN targets t ON floor(c.rn/27)=t.grp JOIN npc_definition n ON n.slug=t.slug WHERE c.rn<81;

WITH chosen AS (
    SELECT i.item_index, row_number() OVER (ORDER BY i.item_index)-1 AS rn
    FROM item_definition i WHERE i.position_code IN (64,192)
), targets AS (SELECT * FROM (VALUES ('Arma-1',0),('Arma-2',1),('Arma-3',2)) v(slug,grp))
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM chosen c JOIN targets t ON floor(c.rn/27)=t.grp JOIN npc_definition n ON n.slug=t.slug WHERE c.rn<81;

INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(row_number() OVER (ORDER BY i.item_index)-1)::smallint,i.item_index,1
FROM npc_definition n CROSS JOIN item_definition i
WHERE n.slug='Fadas-Global' AND i.name ~* '(Fairy|Fada)' LIMIT 27;

INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(row_number() OVER (ORDER BY i.item_index)-1)::smallint,i.item_index,1
FROM npc_definition n CROSS JOIN item_definition i
WHERE n.slug='Consumiveis-Global' AND EXISTS (SELECT 1 FROM item_definition_effect e WHERE e.item_index=i.item_index AND e.effect_code='EF_38') LIMIT 27;

INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(row_number() OVER (ORDER BY i.item_index)-1)::smallint,i.item_index,1
FROM npc_definition n CROSS JOIN item_definition i
WHERE n.slug='Montarias-Global' AND i.position_code=16384 AND i.name !~* '(Egg|Baby|Feed|Essence)' LIMIT 27;

INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(row_number() OVER (ORDER BY i.item_index)-1)::smallint,i.item_index,1
FROM npc_definition n CROSS JOIN item_definition i
WHERE n.slug='Colares-Global' AND i.position_code=65536 LIMIT 27;

INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(row_number() OVER (ORDER BY i.item_index)-1)::smallint,i.item_index,1
FROM npc_definition n CROSS JOIN item_definition i
WHERE n.slug='Cintos-Global' AND i.position_code IN (131072,262144) LIMIT 27;

UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
