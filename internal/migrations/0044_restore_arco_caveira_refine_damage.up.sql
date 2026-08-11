BEGIN;

-- The authoritative row must remain the unrefined ItemList value. Refinement
-- is calculated by TMServer at equip/combat time, never stored as base damage.
UPDATE item_definition
SET source_row = '943,Arco_de_Caveira,13.0,0.0.0.0.0,42,10000,64,0,0,EF_CLASS,10,EF_GRID,0,EF_DAMAGE,170,EF_RANGE,5,EF_WTYPE,101,EF_ATTSPEED,1,EF_ITEMLEVEL,3'
WHERE item_index = 943;

UPDATE item_definition_effect
SET effect_value = 170
WHERE item_index = 943 AND effect_code = 'EF_DAMAGE';

-- Old HT starters worked around the wrong 323 catalog row by adding a flat
-- 30 damage instance effect. Remove only that exact former starter shape.
UPDATE item
SET eff2 = 0, effv2 = 0
WHERE item_index = 943
  AND eff1 = 43 AND effv1 = 9
  AND eff2 = 2 AND effv2 = 30;

COMMIT;
