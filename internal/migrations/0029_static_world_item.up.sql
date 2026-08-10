CREATE TABLE game_static_world_item (
    spawn_order INTEGER PRIMARY KEY,
    item_index SMALLINT NOT NULL,
    pos_x SMALLINT NOT NULL,
    pos_y SMALLINT NOT NULL,
    rotate SMALLINT NOT NULL DEFAULT 0
);
