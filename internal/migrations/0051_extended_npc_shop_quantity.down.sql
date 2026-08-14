-- Downgrade only after clamping existing extended shop stacks to the legacy byte cap.
UPDATE npc_shop_item SET quantity = 255 WHERE quantity > 255;

ALTER TABLE npc_shop_item
    DROP CONSTRAINT IF EXISTS npc_shop_item_quantity_check;

ALTER TABLE npc_shop_item
    ADD CONSTRAINT npc_shop_item_quantity_check
    CHECK (quantity BETWEEN 1 AND 255);
