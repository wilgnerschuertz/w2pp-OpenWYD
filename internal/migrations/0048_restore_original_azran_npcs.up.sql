-- Restore the original Azran merchant blocks omitted by the curated default
-- roster. With W2PP_NPC_EDITING enabled, every CurrentScore.Merchant block is
-- DB-owned, therefore omitted legacy blocks do not spawn from NPCGener.txt.
-- Coordinates, route type, merchant code and shop stock below are copied from
-- Release/TMsrv/run/NPCGener.txt and its matching npc templates.

INSERT INTO npc_definition (slug, template_name, display_name, enabled, map_id, pos_x, pos_y, route_type, merchant) VALUES
    ('Arnold-azran-original', 'Arnold', 'Arnold', TRUE, 0, 2460, 1734, 2, 1),
    ('Ferreiro_-azran-original', 'Ferreiro_', 'Ferreiro', TRUE, 0, 2500, 1684, 2, 1),
    ('Rapein_-azran-original', 'Rapein_', 'Rapein', TRUE, 0, 2466, 1692, 2, 1),
    ('Arnod_-azran-original', 'Arnod_', 'Arnod', TRUE, 0, 2466, 1686, 2, 1),
    ('Rainy_-azran-original', 'Rainy_', 'Rainy', TRUE, 0, 2500, 1690, 2, 1),
    ('Kara-azran-original', 'Kara', 'Kara', TRUE, 0, 2538, 1714, 0, 6),
    ('Shaman-azran-original', 'Shaman', 'Shaman', TRUE, 0, 2506, 1727, 2, 13),
    ('Jeffi-azran-original', 'Jeffi', 'Jeffi', TRUE, 0, 2517, 1727, 2, 12),
    ('Compositor-azran-original', 'Compositor', 'Compositor', TRUE, 0, 2530, 1734, 2, 224),
    ('Aylin-azran-original', 'Aylin', 'Aylin', TRUE, 0, 2528, 1725, 2, 68)
ON CONFLICT (slug) DO NOTHING;

-- Shop slots use the client order 0..26 (not raw Carry[] offsets).
INSERT INTO npc_shop_item (npc_id, slot, item_index, eff1, effv1, eff2, effv2, eff3, effv3)
SELECT id, v.slot, v.item_index, 0, 0, 0, 0, 0, 0
FROM npc_definition n
JOIN (VALUES
 ('Arnold-azran-original',0,835),('Arnold-azran-original',2,880),('Arnold-azran-original',4,865),('Arnold-azran-original',5,805),('Arnold-azran-original',7,820),('Arnold-azran-original',9,850),('Arnold-azran-original',11,895),('Arnold-azran-original',13,1705),
 ('Ferreiro_-azran-original',0,1179),('Ferreiro_-azran-original',2,1182),('Ferreiro_-azran-original',4,1185),('Ferreiro_-azran-original',6,1188),('Ferreiro_-azran-original',9,1180),('Ferreiro_-azran-original',11,1183),('Ferreiro_-azran-original',13,1186),('Ferreiro_-azran-original',15,1189),('Ferreiro_-azran-original',18,1181),('Ferreiro_-azran-original',20,1184),('Ferreiro_-azran-original',22,1187),('Ferreiro_-azran-original',24,1190),
 ('Rapein_-azran-original',0,1314),('Rapein_-azran-original',2,1317),('Rapein_-azran-original',4,1320),('Rapein_-azran-original',6,1323),('Rapein_-azran-original',9,1315),('Rapein_-azran-original',11,1318),('Rapein_-azran-original',13,1321),('Rapein_-azran-original',15,1324),('Rapein_-azran-original',18,1316),('Rapein_-azran-original',20,1319),('Rapein_-azran-original',22,1322),('Rapein_-azran-original',24,1325),
 ('Arnod_-azran-original',0,1464),('Arnod_-azran-original',2,1467),('Arnod_-azran-original',4,1470),('Arnod_-azran-original',6,1473),('Arnod_-azran-original',9,1465),('Arnod_-azran-original',11,1468),('Arnod_-azran-original',13,1471),('Arnod_-azran-original',15,1474),('Arnod_-azran-original',18,1466),('Arnod_-azran-original',20,1469),('Arnod_-azran-original',22,1472),('Arnod_-azran-original',24,1475),
 ('Rainy_-azran-original',0,1614),('Rainy_-azran-original',2,1617),('Rainy_-azran-original',4,1620),('Rainy_-azran-original',6,1623),('Rainy_-azran-original',9,1615),('Rainy_-azran-original',11,1618),('Rainy_-azran-original',13,1621),('Rainy_-azran-original',15,1624),('Rainy_-azran-original',18,1616),('Rainy_-azran-original',20,1619),('Rainy_-azran-original',22,1622),('Rainy_-azran-original',24,1625)
) AS v(slug, slot, item_index) ON n.slug = v.slug
ON CONFLICT (npc_id, slot) DO NOTHING;

UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
