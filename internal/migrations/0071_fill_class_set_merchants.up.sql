-- The Global set names are not class-prefixed. Until the per-class visual
-- mapping is finalized, expose the complete armor catalog on each class tab;
-- this keeps every set testable without inventing an incorrect class filter.
DELETE FROM npc_shop_item
WHERE npc_id IN (
    SELECT id FROM npc_definition WHERE slug ~ '^(Huntress|FM|BM|TK)-[1-3]$'
);

WITH armor AS (
    SELECT i.item_index, row_number() OVER (ORDER BY i.item_index)-1 AS rn
    FROM item_definition i
    WHERE i.position_code IN (2,4,8,16,32)
      AND i.name NOT LIKE '[Desativado]%'
), targets AS (
    SELECT slug, grp FROM (VALUES
        ('Huntress-1',0),('Huntress-2',1),('Huntress-3',2),
        ('FM-1',0),('FM-2',1),('FM-3',2),
        ('BM-1',0),('BM-2',1),('BM-3',2),
        ('TK-1',0),('TK-2',1),('TK-3',2)
    ) v(slug,grp)
)
INSERT INTO npc_shop_item(npc_id,slot,item_index,quantity)
SELECT n.id,(a.rn%27)::smallint,a.item_index,1
FROM armor a JOIN targets t ON floor(a.rn/27)=t.grp
JOIN npc_definition n ON n.slug=t.slug
WHERE a.rn < 81;

UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
