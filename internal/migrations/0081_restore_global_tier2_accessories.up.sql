-- The Global client defines these reserved records. Restore their original
-- names, slots and effects so PostgreSQL and the patched 7.69 runtime agree.
INSERT INTO npc_definition(slug,template_name,display_name,enabled,map_id,pos_x,pos_y,route_type,merchant)
VALUES ('Cintos-Global-2','Galford','Cintos 2',TRUE,0,2082,2105,0,1),
       ('Colares-Global-2','Galford','Colares 2',TRUE,0,2083,2105,0,1)
ON CONFLICT(slug) DO UPDATE SET display_name=EXCLUDED.display_name,enabled=TRUE,map_id=EXCLUDED.map_id,pos_x=EXCLUDED.pos_x,pos_y=EXCLUDED.pos_y,merchant=1;
WITH rows(item_index, name, position_code, effects) AS (
    VALUES
      (5705,'Madness_belt',131072,'[[18,255],[87,5],[3,100],[76,12]]'::jsonb),
      (5707,'Bahamut_Mana''s_belt',131072,'[[18,255],[46,20],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),
      (5708,'Bahamut_Physical_Strength_belt',131072,'[[18,255],[45,20],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),
      (5709,'Bahamut_Dexterity_belt',131072,'[[18,255],[26,250],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),
      (5710,'Bahamut_Magical_belt',131072,'[[18,255],[60,12],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),
      (5711,'Bahamut_Power_belt',131072,'[[18,255],[2,54],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),
      (5712,'Bahamut_Madness_belt',131072,'[[18,255],[76,17],[87,5],[7,150],[9,150],[8,150],[10,150],[57,20],[3,100],[112,3]]'::jsonb),
      (5713,'Bahamut_Guardian_belt',131072,'[[18,255],[77,15],[87,5],[7,150],[9,150],[8,150],[10,150],[57,20],[3,100],[112,3]]'::jsonb),
      (5758,'Bahamut_Physical_Strength_necklace',65536,'[[18,255],[45,20],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),
      (5759,'Bahamut_Dexterity_necklace',65536,'[[18,255],[26,250],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),
      (5760,'Bahamut_Magical_necklace',65536,'[[18,255],[60,12],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),
      (5761,'Bahamut_Power_necklace',65536,'[[18,255],[2,54],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),
      (5762,'Bahamut_Madness_necklace',65536,'[[18,255],[76,16],[87,5],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),
      (5763,'Bahamut_Guardian_necklace',65536,'[[18,255],[77,14],[87,5],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb)
), source AS (
  SELECT item_index, name, position_code, effects,
    item_index::text || ',' || name || ',0.0,0.0.0.0.0,0,10000000,' || position_code::text || ',10000,0,0,0,0,0,' ||
    (SELECT string_agg('EF_' || (pair->>0) || ',' || (pair->>1), ',' ORDER BY ordinality) FROM jsonb_array_elements(effects) WITH ORDINALITY p(pair, ordinality)) AS source_row
  FROM rows
)
INSERT INTO item_definition(item_index,name,mesh,price,unique_code,position_code,extra,grade,source_row)
SELECT item_index,name,'0',10000000,0,position_code,10000,0,source_row FROM source
ON CONFLICT(item_index) DO UPDATE SET name=EXCLUDED.name,mesh=EXCLUDED.mesh,price=EXCLUDED.price,unique_code=0,position_code=EXCLUDED.position_code,extra=10000,grade=0,source_row=EXCLUDED.source_row,updated_at=now();

DELETE FROM item_definition_effect WHERE item_index IN (5705,5707,5708,5709,5710,5711,5712,5713,5758,5759,5760,5761,5762,5763);
WITH rows(item_index, effects) AS (
    VALUES
      (5705,'[[18,255],[87,5],[3,100],[76,12]]'::jsonb),(5707,'[[18,255],[46,20],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),(5708,'[[18,255],[45,20],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),(5709,'[[18,255],[26,250],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),(5710,'[[18,255],[60,12],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),(5711,'[[18,255],[2,54],[87,4],[7,150],[9,150],[8,150],[10,150],[57,20],[3,80],[112,3]]'::jsonb),(5712,'[[18,255],[76,17],[87,5],[7,150],[9,150],[8,150],[10,150],[57,20],[3,100],[112,3]]'::jsonb),(5713,'[[18,255],[77,15],[87,5],[7,150],[9,150],[8,150],[10,150],[57,20],[3,100],[112,3]]'::jsonb),(5758,'[[18,255],[45,20],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),(5759,'[[18,255],[26,250],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),(5760,'[[18,255],[60,12],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),(5761,'[[18,255],[2,54],[87,4],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),(5762,'[[18,255],[76,16],[87,5],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb),(5763,'[[18,255],[77,14],[87,5],[7,150],[9,150],[8,150],[10,150],[56,20],[112,3]]'::jsonb)
)
INSERT INTO item_definition_effect(item_index,effect_slot,effect_code,effect_value)
SELECT item_index,ordinality-1,'EF_' || (pair->>0),(pair->>1)::integer FROM rows CROSS JOIN LATERAL jsonb_array_elements(effects) WITH ORDINALITY p(pair,ordinality);

WITH rows(item_index, position_code) AS (VALUES
  (5705,131072),(5707,131072),(5708,131072),(5709,131072),(5710,131072),(5711,131072),(5712,131072),(5713,131072),
  (5758,65536),(5759,65536),(5760,65536),(5761,65536),(5762,65536),(5763,65536)
)
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(row_number() OVER (PARTITION BY r.position_code ORDER BY r.item_index)-1)::smallint,r.item_index,1
FROM rows r JOIN npc_definition n ON n.slug=CASE WHEN r.position_code=131072 THEN 'Cintos-Global-2' ELSE 'Colares-Global-2' END
ON CONFLICT(npc_id,slot) DO UPDATE SET item_index=EXCLUDED.item_index,quantity=1;
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
