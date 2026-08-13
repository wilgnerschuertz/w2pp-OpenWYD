-- Clear I/II/III labels make the Old -> standard -> Bahamut evolution path
-- explicit while preserving every original Global stat value.
WITH names(item_index, name) AS (VALUES
 (5721,'Cinto de MP I'),(5700,'Cinto de MP II'),(5707,'Cinto de MP III'),
 (5722,'Cinto de HP I'),(5701,'Cinto de HP II'),(5708,'Cinto de HP III'),
 (5723,'Cinto Vel. Atq I'),(5702,'Cinto Vel. Atq II'),(5709,'Cinto Vel. Atq III'),
 (5724,'Cinto Atq. Mag I'),(5703,'Cinto Atq. Mag II'),(5710,'Cinto Atq. Mag III'),
 (5725,'Cinto de Dano I'),(5704,'Cinto de Dano II'),(5711,'Cinto de Dano III'),
 (5771,'Colar de MP I'),(5750,'Colar de MP II'),(5757,'Colar de MP III'),
 (5772,'Colar de HP I'),(5751,'Colar de HP II'),(5758,'Colar de HP III'),
 (5773,'Colar Vel. Atq I'),(5752,'Colar Vel. Atq II'),(5759,'Colar Vel. Atq III'),
 (5774,'Colar Atq. Mag I'),(5753,'Colar Atq. Mag II'),(5760,'Colar Atq. Mag III'),
 (5775,'Colar de Dano I'),(5754,'Colar de Dano II'),(5761,'Colar de Dano III')
)
UPDATE item_definition i SET name=n.name,
 source_row=regexp_replace(i.source_row, '^[^,]+,[^,]*', i.item_index::text || ',' || n.name), updated_at=now()
FROM names n WHERE i.item_index=n.item_index;
UPDATE npc_config_meta SET version=version+1 WHERE id=TRUE;
