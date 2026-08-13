-- 0073 proved the EF_CLASS filter, but its broad low-tier query also selected
-- NPC/monster equipment. The original 7.60 ItemList keeps each mortal armour
-- family in a contiguous player-equipment range; use those authoritative
-- ranges so these merchants contain only classic player sets.

INSERT INTO npc_definition
    (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
    ('Huntress-4', 'Galford', 'Huntress 4', TRUE, 0, 2077, 2097, 0, 1),
    ('Huntress-5', 'Galford', 'Huntress 5', TRUE, 0, 2078, 2097, 0, 1),
    ('Huntress-6', 'Galford', 'Huntress 6', TRUE, 0, 2079, 2097, 0, 1),
    ('FM-4', 'Galford', 'Foema 4', TRUE, 0, 2080, 2097, 0, 1),
    ('FM-5', 'Galford', 'Foema 5', TRUE, 0, 2081, 2097, 0, 1),
    ('FM-6', 'Galford', 'Foema 6', TRUE, 0, 2082, 2097, 0, 1),
    ('BM-4', 'Galford', 'BeastMaster 4', TRUE, 0, 2083, 2097, 0, 1),
    ('BM-5', 'Galford', 'BeastMaster 5', TRUE, 0, 2084, 2097, 0, 1),
    ('BM-6', 'Galford', 'BeastMaster 6', TRUE, 0, 2085, 2097, 0, 1),
    ('TK-4', 'Galford', 'TransKnight 4', TRUE, 0, 2086, 2097, 0, 1),
    ('TK-5', 'Galford', 'TransKnight 5', TRUE, 0, 2087, 2097, 0, 1),
    ('TK-6', 'Galford', 'TransKnight 6', TRUE, 0, 2088, 2097, 0, 1)
ON CONFLICT (slug) DO UPDATE SET
    display_name = EXCLUDED.display_name, enabled = TRUE, map_id = EXCLUDED.map_id,
    pos_x = EXCLUDED.pos_x, pos_y = EXCLUDED.pos_y, route_type = EXCLUDED.route_type,
    merchant = 1;

DELETE FROM npc_shop_item WHERE npc_id IN (
    SELECT id FROM npc_definition WHERE slug ~ '^(Huntress|FM|BM|TK)-[1-6]$'
       OR slug ~ '^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[1-3]$'
);

WITH class_range(class_key, first_item, last_item) AS (
    VALUES ('TransKnight', 1101, 1249), ('Foema', 1251, 1384),
           ('BeastMaster', 1401, 1534), ('Huntress', 1551, 1684)
), target(slug, class_key, page) AS (
    VALUES
        ('TK-1','TransKnight',0),('TK-2','TransKnight',1),('TK-3','TransKnight',2),('TK-4','TransKnight',3),('TK-5','TransKnight',4),('TK-6','TransKnight',5),
        ('FM-1','Foema',0),('FM-2','Foema',1),('FM-3','Foema',2),('FM-4','Foema',3),('FM-5','Foema',4),('FM-6','Foema',5),
        ('BM-1','BeastMaster',0),('BM-2','BeastMaster',1),('BM-3','BeastMaster',2),('BM-4','BeastMaster',3),('BM-5','BeastMaster',4),('BM-6','BeastMaster',5),
        ('Huntress-1','Huntress',0),('Huntress-2','Huntress',1),('Huntress-3','Huntress',2),('Huntress-4','Huntress',3),('Huntress-5','Huntress',4),('Huntress-6','Huntress',5)
), chosen AS (
    SELECT r.class_key, i.item_index,
        row_number() OVER (PARTITION BY r.class_key ORDER BY i.item_index) - 1 AS rn
    FROM class_range r JOIN item_definition i ON i.item_index BETWEEN r.first_item AND r.last_item
    WHERE i.position_code IN (2, 4, 8, 16, 32)
)
INSERT INTO npc_shop_item(npc_id, slot, item_index, quantity)
SELECT n.id, (c.rn % 27)::smallint, c.item_index, 1
FROM chosen c JOIN target t ON t.class_key = c.class_key AND t.page = c.rn / 27
JOIN npc_definition n ON n.slug = t.slug;

-- Player weapons are the classic 801-1000 family. Excluding the universal
-- monster masks (255) prevents NPC/quest weapons from leaking into stores.
WITH class_mask(class_key, mask) AS (
    VALUES ('TransKnight',1),('Foema',2),('BeastMaster',4),('Huntress',8)
), target(slug, class_key, page) AS (
    VALUES
        ('Armas-TransKnight-1','TransKnight',0),('Armas-TransKnight-2','TransKnight',1),('Armas-TransKnight-3','TransKnight',2),
        ('Armas-Foema-1','Foema',0),('Armas-Foema-2','Foema',1),('Armas-Foema-3','Foema',2),
        ('Armas-BeastMaster-1','BeastMaster',0),('Armas-BeastMaster-2','BeastMaster',1),('Armas-BeastMaster-3','BeastMaster',2),
        ('Armas-Huntress-1','Huntress',0),('Armas-Huntress-2','Huntress',1),('Armas-Huntress-3','Huntress',2)
), chosen AS (
    SELECT c.class_key, i.item_index,
        row_number() OVER (PARTITION BY c.class_key ORDER BY i.req_level, i.item_index) - 1 AS rn
    FROM class_mask c
    JOIN item_definition_effect e ON e.effect_code='EF_18' AND (e.effect_value & c.mask) <> 0 AND e.effect_value <> 255
    JOIN item_definition i ON i.item_index=e.item_index
    WHERE i.item_index BETWEEN 801 AND 1000 AND i.position_code IN (64,192) AND i.req_level <= 160
)
INSERT INTO npc_shop_item(npc_id, slot, item_index, quantity)
SELECT n.id, (c.rn % 27)::smallint, c.item_index, 1
FROM chosen c JOIN target t ON t.class_key = c.class_key AND t.page = c.rn / 27
JOIN npc_definition n ON n.slug=t.slug;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
