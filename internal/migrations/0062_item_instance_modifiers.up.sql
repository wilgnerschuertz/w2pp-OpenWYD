-- Instance identity makes an item independent from the slot that currently
-- contains it. A modifier therefore travels with an item through equip, cargo,
-- trade and future auction flows rather than being accidentally tied to a grid.
ALTER TABLE item
    ADD COLUMN instance_id UUID NOT NULL DEFAULT gen_random_uuid(),
    ADD CONSTRAINT item_instance_id_unique UNIQUE (instance_id);

-- An intentionally open-ended attribute ledger. `value` is BIGINT so new game
-- rules are not constrained by the legacy unsigned-byte effect values.
CREATE TABLE item_modifier (
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    instance_id UUID NOT NULL REFERENCES item(instance_id) ON DELETE CASCADE,
    modifier_key TEXT NOT NULL CHECK (modifier_key ~ '^[a-z][a-z0-9_]{0,63}$'),
    value       BIGINT NOT NULL,
    value_mode  TEXT NOT NULL DEFAULT 'flat' CHECK (value_mode IN ('flat', 'percent', 'multiplier')),
    source      TEXT NOT NULL DEFAULT 'system' CHECK (source ~ '^[a-z][a-z0-9_]{0,63}$'),
    display_order SMALLINT NOT NULL DEFAULT 0,
    expires_at  TIMESTAMPTZ,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (instance_id, modifier_key, source)
);

CREATE INDEX item_modifier_instance_id_idx ON item_modifier(instance_id);
CREATE INDEX item_modifier_balance_idx ON item_modifier(modifier_key, value_mode, value);

-- Preserve every currently assigned Legionário result while moving its meaning
-- out of the old single-byte compatibility field.
INSERT INTO item_modifier (instance_id, modifier_key, value, value_mode, source, display_order)
SELECT instance_id,
       CASE le_modifier / 8
           WHEN 0 THEN 'damage_pvp'
           WHEN 1 THEN 'defense_pvp'
           WHEN 2 THEN 'damage_pvm'
           WHEN 3 THEN 'defense_pvm'
       END,
       (le_modifier % 8) * 2,
       'percent',
       'legionario',
       100
  FROM item
 WHERE le_modifier BETWEEN 1 AND 29
   AND (le_modifier % 8) BETWEEN 1 AND 5;
