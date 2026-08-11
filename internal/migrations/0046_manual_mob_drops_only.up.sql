BEGIN;

-- Drops are opt-in. Retire the one-time import of legacy Carry[] loot so a
-- monster only drops content explicitly configured by an administrator.
UPDATE mob_drop_rule
SET enabled = false
WHERE enabled;

-- Mortal evolution: one deterministic rule per template, represented by a
-- stable manual slot that is independent from the former legacy Carry slot.
INSERT INTO mob_drop_rule (
    template_name, slot, item_index,
    eff1, effv1, eff2, effv2, eff3, effv3,
    rate_divisor, chance_bps, enabled
)
VALUES
    ('Esqueleto', 63, 4117, 0, 0, 0, 0, 0, 0, 7, 1500, true),
    ('Aparicao', 63, 4117, 0, 0, 0, 0, 0, 0, 4, 2500, true)
ON CONFLICT (template_name, slot) DO UPDATE
SET item_index = EXCLUDED.item_index,
    eff1 = EXCLUDED.eff1,
    effv1 = EXCLUDED.effv1,
    eff2 = EXCLUDED.eff2,
    effv2 = EXCLUDED.effv2,
    eff3 = EXCLUDED.eff3,
    effv3 = EXCLUDED.effv3,
    rate_divisor = EXCLUDED.rate_divisor,
    chance_bps = EXCLUDED.chance_bps,
    enabled = true;

COMMIT;
