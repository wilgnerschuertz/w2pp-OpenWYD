-- Shops materialize a stack as EF_AMOUNT plus the private high-byte marker.
-- Keep the configurable database quantity aligned with the client/TM cap.
ALTER TABLE npc_shop_item
    DROP CONSTRAINT IF EXISTS npc_shop_item_quantity_check;

ALTER TABLE npc_shop_item
    ADD CONSTRAINT npc_shop_item_quantity_check
    CHECK (quantity BETWEEN 1 AND 9999);
