-- One explicit, Portuguese progression for the two accessory slots.  The
-- Guardian variants are the defense track; the older Madness record provides
-- its Tier 1 counterpart so each track has I, II and III.
WITH names(item_index, name, position_code) AS (VALUES
 (5721,'Cinto de Mana (Tier 1)',131072),(5700,'Cinto de Mana (Tier 2)',131072),(5707,'Cinto de Mana (Tier 3)',131072),
 (5722,'Cinto de HP (Tier 1)',131072),(5701,'Cinto de HP (Tier 2)',131072),(5708,'Cinto de HP (Tier 3)',131072),
 (5725,'Cinto de Dano (Tier 1)',131072),(5704,'Cinto de Dano (Tier 2)',131072),(5711,'Cinto de Dano (Tier 3)',131072),
 (5724,'Cinto de Ataque Magico (Tier 1)',131072),(5703,'Cinto de Ataque Magico (Tier 2)',131072),(5710,'Cinto de Ataque Magico (Tier 3)',131072),
 (5723,'Cinto de Velocidade de Ataque (Tier 1)',131072),(5702,'Cinto de Velocidade de Ataque (Tier 2)',131072),(5709,'Cinto de Velocidade de Ataque (Tier 3)',131072),
 (5726,'Cinto de Defesa (Tier 1)',131072),(5706,'Cinto de Defesa (Tier 2)',131072),(5713,'Cinto de Defesa (Tier 3)',131072),
 (5771,'Colar de Mana (Tier 1)',65536),(5750,'Colar de Mana (Tier 2)',65536),(5757,'Colar de Mana (Tier 3)',65536),
 (5772,'Colar de HP (Tier 1)',65536),(5751,'Colar de HP (Tier 2)',65536),(5758,'Colar de HP (Tier 3)',65536),
 (5775,'Colar de Dano (Tier 1)',65536),(5754,'Colar de Dano (Tier 2)',65536),(5761,'Colar de Dano (Tier 3)',65536),
 (5774,'Colar de Ataque Magico (Tier 1)',65536),(5753,'Colar de Ataque Magico (Tier 2)',65536),(5760,'Colar de Ataque Magico (Tier 3)',65536),
 (5773,'Colar de Velocidade de Ataque (Tier 1)',65536),(5752,'Colar de Velocidade de Ataque (Tier 2)',65536),(5759,'Colar de Velocidade de Ataque (Tier 3)',65536),
 (5776,'Colar de Defesa (Tier 1)',65536),(5756,'Colar de Defesa (Tier 2)',65536),(5763,'Colar de Defesa (Tier 3)',65536)
)
UPDATE item_definition i
SET name=n.name,
    position_code=n.position_code,
    req_level=0, req_str=0, req_int=0, req_dex=0, req_con=0,
    source_row=regexp_replace(i.source_row, '^[^,]+,[^,]*', i.item_index::text || ',' || n.name),
    updated_at=now()
FROM names n
WHERE i.item_index=n.item_index;

UPDATE item_definition_effect
SET effect_value=255
WHERE item_index IN (5700,5701,5702,5703,5704,5706,5707,5708,5709,5710,5711,5713,5721,5722,5723,5724,5725,5726,5750,5751,5752,5753,5754,5756,5757,5758,5759,5760,5761,5763,5771,5772,5773,5774,5775,5776)
  AND effect_code='EF_18';

-- The two public shops contain only the six three-tier tracks.  The old
-- temporary second pages are disabled instead of leaving duplicate wares.
DELETE FROM npc_shop_item
WHERE npc_id IN (SELECT id FROM npc_definition WHERE slug IN ('Cintos-Global','Colares-Global','Cintos-Global-2','Colares-Global-2'));
WITH items(slug,item_index) AS (VALUES
 ('Cintos-Global',5721),('Cintos-Global',5700),('Cintos-Global',5707),('Cintos-Global',5722),('Cintos-Global',5701),('Cintos-Global',5708),('Cintos-Global',5725),('Cintos-Global',5704),('Cintos-Global',5711),('Cintos-Global',5724),('Cintos-Global',5703),('Cintos-Global',5710),('Cintos-Global',5723),('Cintos-Global',5702),('Cintos-Global',5709),('Cintos-Global',5726),('Cintos-Global',5706),('Cintos-Global',5713),
 ('Colares-Global',5771),('Colares-Global',5750),('Colares-Global',5757),('Colares-Global',5772),('Colares-Global',5751),('Colares-Global',5758),('Colares-Global',5775),('Colares-Global',5754),('Colares-Global',5761),('Colares-Global',5774),('Colares-Global',5753),('Colares-Global',5760),('Colares-Global',5773),('Colares-Global',5752),('Colares-Global',5759),('Colares-Global',5776),('Colares-Global',5756),('Colares-Global',5763)
), numbered AS (SELECT slug,item_index,row_number() OVER(PARTITION BY slug ORDER BY item_index)-1 AS slot FROM items)
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,numbered.slot::smallint,numbered.item_index,1 FROM numbered JOIN npc_definition n ON n.slug=numbered.slug;

UPDATE npc_definition SET enabled=FALSE WHERE slug IN ('Cintos-Global-2','Colares-Global-2');
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
