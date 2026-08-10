-- Canonical, queryable projection of ItemList.csv. Item instances continue in
-- `item`; this catalog is immutable-style game content and preserves every
-- static EF_* pair instead of the Prime SQLite editor's fixed 12-effect limit.
CREATE TABLE item_definition (
    item_index INTEGER PRIMARY KEY,
    name TEXT NOT NULL,
    mesh TEXT NOT NULL DEFAULT '',
    req_level SMALLINT NOT NULL DEFAULT 0,
    req_str SMALLINT NOT NULL DEFAULT 0,
    req_int SMALLINT NOT NULL DEFAULT 0,
    req_dex SMALLINT NOT NULL DEFAULT 0,
    req_con SMALLINT NOT NULL DEFAULT 0,
    price INTEGER NOT NULL DEFAULT 0,
    unique_code INTEGER NOT NULL DEFAULT 0,
    position_code INTEGER NOT NULL DEFAULT 0,
    extra INTEGER NOT NULL DEFAULT 0,
    grade INTEGER NOT NULL DEFAULT 0,
    source_row TEXT NOT NULL DEFAULT '',
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE item_definition_effect (
    item_index INTEGER NOT NULL REFERENCES item_definition(item_index) ON DELETE CASCADE,
    effect_slot SMALLINT NOT NULL CHECK (effect_slot >= 0),
    effect_code TEXT NOT NULL,
    effect_value INTEGER NOT NULL,
    PRIMARY KEY (item_index, effect_slot)
);
