DROP TABLE item_modifier;

ALTER TABLE item
    DROP CONSTRAINT item_instance_id_unique,
    DROP COLUMN instance_id;
