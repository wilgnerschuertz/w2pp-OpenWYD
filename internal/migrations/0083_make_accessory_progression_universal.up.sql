-- The I/II/III accessory progression is a test/evolution track, not a
-- class- or level-gated reward.  Keep all variants usable by every Mortal,
-- Arch, Celestial and Subcelestial character (HT/FM/BM/TK).
WITH accessory_ids(item_index, position_code) AS (VALUES
    (5700,131072),(5701,131072),(5702,131072),(5703,131072),(5704,131072),
    (5707,131072),(5708,131072),(5709,131072),(5710,131072),(5711,131072),
    (5721,131072),(5722,131072),(5723,131072),(5724,131072),(5725,131072),
    (5750,65536),(5751,65536),(5752,65536),(5753,65536),(5754,65536),
    (5757,65536),(5758,65536),(5759,65536),(5760,65536),(5761,65536),
    (5771,65536),(5772,65536),(5773,65536),(5774,65536),(5775,65536)
)
UPDATE item_definition i
SET req_level=0,
    req_str=0,
    req_int=0,
    req_dex=0,
    req_con=0,
    position_code=a.position_code,
    updated_at=now()
FROM accessory_ids a
WHERE i.item_index=a.item_index;

-- EF_18 is the legacy class bitmask. 255 includes all four Mortal classes;
-- the equip handler intentionally keeps the same catalogue items valid after
-- every evolution tier.
UPDATE item_definition_effect
SET effect_value=255
WHERE item_index IN (
    5700,5701,5702,5703,5704,5707,5708,5709,5710,5711,5721,5722,5723,5724,5725,
    5750,5751,5752,5753,5754,5757,5758,5759,5760,5761,5771,5772,5773,5774,5775
) AND effect_code='EF_18';

UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
