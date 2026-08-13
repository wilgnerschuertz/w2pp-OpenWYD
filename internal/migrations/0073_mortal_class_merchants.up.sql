-- Mortal armour and weapon shops beside Galford. Class membership comes from
-- EF_CLASS (EF_18) in the canonical ItemList projection, never from translated
-- item names. This keeps the storefront equal to the equip rules used by WYD.

DELETE FROM npc_shop_item
WHERE npc_id IN (
    SELECT id FROM npc_definition
    WHERE slug ~ '^(Huntress|FM|BM|TK)-[1-3]$'
       OR slug ~ '^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[1-3]$'
       OR slug ~ '^Arma-[1-3]$'
);

DELETE FROM npc_definition
WHERE slug ~ '^Armas-(Huntress|Foema|BeastMaster|TransKnight)-[1-3]$'
   OR slug ~ '^Arma-[1-3]$';

INSERT INTO npc_definition
    (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant)
VALUES
    ('Armas-Huntress-1', 'Galford', 'Armas Huntress 1', TRUE, 0, 2074, 2101, 0, 1),
    ('Armas-Huntress-2', 'Galford', 'Armas Huntress 2', TRUE, 0, 2075, 2101, 0, 1),
    ('Armas-Huntress-3', 'Galford', 'Armas Huntress 3', TRUE, 0, 2076, 2101, 0, 1),
    ('Armas-Foema-1', 'Galford', 'Armas Foema 1', TRUE, 0, 2077, 2101, 0, 1),
    ('Armas-Foema-2', 'Galford', 'Armas Foema 2', TRUE, 0, 2078, 2101, 0, 1),
    ('Armas-Foema-3', 'Galford', 'Armas Foema 3', TRUE, 0, 2079, 2101, 0, 1),
    ('Armas-BeastMaster-1', 'Galford', 'Armas BeastMaster 1', TRUE, 0, 2080, 2101, 0, 1),
    ('Armas-BeastMaster-2', 'Galford', 'Armas BeastMaster 2', TRUE, 0, 2081, 2101, 0, 1),
    ('Armas-BeastMaster-3', 'Galford', 'Armas BeastMaster 3', TRUE, 0, 2082, 2101, 0, 1),
    ('Armas-TransKnight-1', 'Galford', 'Armas TransKnight 1', TRUE, 0, 2083, 2101, 0, 1),
    ('Armas-TransKnight-2', 'Galford', 'Armas TransKnight 2', TRUE, 0, 2084, 2101, 0, 1),
    ('Armas-TransKnight-3', 'Galford', 'Armas TransKnight 3', TRUE, 0, 2085, 2101, 0, 1)
ON CONFLICT (slug) DO UPDATE SET
    display_name = EXCLUDED.display_name, enabled = TRUE, map_id = EXCLUDED.map_id,
    pos_x = EXCLUDED.pos_x, pos_y = EXCLUDED.pos_y, route_type = EXCLUDED.route_type,
    merchant = 1;

-- A mortal item has no EF_ITEMLEVEL beyond 5. Items without the marker are
-- retained because the original low-level equipment did not always author it.
WITH class_catalogue(class_key, class_mask) AS (
    VALUES
        ('Huntress', 8), ('Foema', 2), ('BeastMaster', 4), ('TransKnight', 1)
), shop_page(slug, class_key, grp) AS (
    VALUES
        ('Huntress-1', 'Huntress', 0), ('Huntress-2', 'Huntress', 1), ('Huntress-3', 'Huntress', 2),
        ('FM-1', 'Foema', 0), ('FM-2', 'Foema', 1), ('FM-3', 'Foema', 2),
        ('BM-1', 'BeastMaster', 0), ('BM-2', 'BeastMaster', 1), ('BM-3', 'BeastMaster', 2),
        ('TK-1', 'TransKnight', 0), ('TK-2', 'TransKnight', 1), ('TK-3', 'TransKnight', 2)
), mortal_armour AS (
    SELECT i.item_index, c.class_key,
           row_number() OVER (PARTITION BY c.class_key ORDER BY i.req_level, i.item_index) - 1 AS rn
    FROM class_catalogue c
    JOIN item_definition i ON i.position_code IN (2, 4, 8, 16, 32)
    JOIN item_definition_effect cls ON cls.item_index = i.item_index
        AND cls.effect_code = 'EF_18' AND (cls.effect_value & c.class_mask) <> 0
    WHERE i.name NOT LIKE '[Desativado]%'
      AND NOT EXISTS (
          SELECT 1 FROM item_definition_effect level
          WHERE level.item_index = i.item_index
            AND level.effect_code = 'EF_87' AND level.effect_value > 5
      )
)
INSERT INTO npc_shop_item (npc_id, slot, item_index, quantity)
SELECT n.id, (a.rn % 27)::smallint, a.item_index, 1
FROM mortal_armour a
JOIN shop_page p ON p.class_key = a.class_key AND p.grp = (a.rn / 27)
JOIN npc_definition n ON n.slug = p.slug
WHERE a.rn < 81;

WITH class_catalogue(class_key, class_mask) AS (
    VALUES
        ('Huntress', 8), ('Foema', 2), ('BeastMaster', 4), ('TransKnight', 1)
), shop_page(slug, class_key, grp) AS (
    VALUES
        ('Armas-Huntress-1', 'Huntress', 0), ('Armas-Huntress-2', 'Huntress', 1), ('Armas-Huntress-3', 'Huntress', 2),
        ('Armas-Foema-1', 'Foema', 0), ('Armas-Foema-2', 'Foema', 1), ('Armas-Foema-3', 'Foema', 2),
        ('Armas-BeastMaster-1', 'BeastMaster', 0), ('Armas-BeastMaster-2', 'BeastMaster', 1), ('Armas-BeastMaster-3', 'BeastMaster', 2),
        ('Armas-TransKnight-1', 'TransKnight', 0), ('Armas-TransKnight-2', 'TransKnight', 1), ('Armas-TransKnight-3', 'TransKnight', 2)
), numbered AS (
    SELECT i.item_index, c.class_key,
           row_number() OVER (PARTITION BY c.class_key ORDER BY i.req_level, i.item_index) - 1 AS rn
    FROM class_catalogue c
    JOIN item_definition i ON i.position_code IN (64, 192)
    JOIN item_definition_effect cls ON cls.item_index = i.item_index
        AND cls.effect_code = 'EF_18' AND (cls.effect_value & c.class_mask) <> 0
    WHERE i.name NOT LIKE '[Desativado]%'
      AND NOT EXISTS (
          SELECT 1 FROM item_definition_effect level
          WHERE level.item_index = i.item_index
            AND level.effect_code = 'EF_87' AND level.effect_value > 5
      )
)
INSERT INTO npc_shop_item (npc_id, slot, item_index, quantity)
SELECT n.id, (w.rn % 27)::smallint, w.item_index, 1
FROM numbered w
JOIN shop_page p ON p.class_key = w.class_key AND p.grp = (w.rn / 27)
JOIN npc_definition n ON n.slug = p.slug
WHERE w.rn < 81;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
