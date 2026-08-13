-- Compact, deterministic mortal test mall. EF_ITEMLEVEL 1..5 is the classic
-- A..E progression, shared by armour and class weapons.
DELETE FROM npc_shop_item WHERE npc_id IN (SELECT id FROM npc_definition WHERE slug ~ '^(Huntress|FM|BM|TK)-[1-6]$|^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[1-7]$|^(Set_|Arma_Mortal|Runas_Joias|Gold-|Acessorios-|Evento-|Trajes|Fadas-|Consumiveis-|Montarias-)' OR slug ~ '^mortal-(set|weapon)-');
DELETE FROM npc_definition WHERE slug ~ '^(Huntress|FM|BM|TK)-[1-6]$|^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[1-7]$|^(Set_|Arma_Mortal|Runas_Joias|Gold-|Acessorios-|Evento-|Trajes|Fadas-|Consumiveis-|Montarias-)' OR slug ~ '^mortal-(set|weapon)-';

WITH classes(code,mask) AS (VALUES ('HT',8),('FM',2),('BM',4),('TK',1)), kinds(kind,label,positions) AS (VALUES ('set','',ARRAY[2,4,8,16,32]),('weapon','Armas ',ARRAY[64,192])), groups(letter,level) AS (VALUES ('A',1),('B',2),('C',3),('D',4),('E',5)), pages(page) AS (VALUES (0),(1)), rows AS (SELECT c.code,c.mask,k.kind,k.label,g.letter,g.level,p.page,row_number() OVER(ORDER BY k.kind,c.code,g.level,p.page)-1 rn FROM classes c CROSS JOIN kinds k CROSS JOIN groups g CROSS JOIN pages p)
INSERT INTO npc_definition(slug,template_name,display_name,enabled,map_id,pos_x,pos_y,route_type,merchant)
SELECT 'mortal-'||kind||'-'||lower(code)||'-'||lower(letter)||'-'||(page+1),'Galford',label||code||' '||letter||CASE WHEN page=1 THEN '2' ELSE '' END,TRUE,0,2068+(rn%12),2096+(rn/12),0,1 FROM rows;

WITH classes(code,mask) AS (VALUES ('HT',8),('FM',2),('BM',4),('TK',1)), kinds(kind,positions) AS (VALUES ('set',ARRAY[2,4,8,16,32]),('weapon',ARRAY[64,192])), groups(letter,level) AS (VALUES ('A',1),('B',2),('C',3),('D',4),('E',5)), candidates AS (SELECT DISTINCT c.code,k.kind,g.letter,i.item_index,i.req_level FROM classes c CROSS JOIN kinds k CROSS JOIN groups g JOIN item_definition_effect cls ON cls.effect_code='EF_18' AND ((cls.effect_value & c.mask)<>0 OR (k.kind='weapon' AND cls.effect_value=255)) JOIN item_definition_effect il ON il.item_index=cls.item_index AND il.effect_code='EF_87' AND il.effect_value=g.level JOIN item_definition i ON i.item_index=cls.item_index WHERE i.position_code=ANY(k.positions) AND i.item_index<=4429 AND i.name NOT LIKE '[Desativado]%'), numbered AS (SELECT *,row_number() OVER(PARTITION BY code,kind,letter ORDER BY req_level,item_index)-1 rn FROM candidates)
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity) SELECT n.id,(c.rn%27)::smallint,c.item_index,1 FROM numbered c JOIN npc_definition n ON n.slug='mortal-'||c.kind||'-'||lower(c.code)||'-'||lower(c.letter)||'-'||((c.rn/27)+1) WHERE c.rn<54;

-- Keep these two concise accessory shops for completing the mortal equipment slots.
UPDATE npc_definition SET display_name='Colares',pos_x=2080,pos_y=2105 WHERE slug='Colares-Global';
UPDATE npc_definition SET display_name='Cintos',pos_x=2081,pos_y=2105 WHERE slug='Cintos-Global';
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
