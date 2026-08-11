ALTER TABLE mob_drop_rule
    ADD COLUMN chance_bps INTEGER NOT NULL DEFAULT 0 CHECK (chance_bps BETWEEN 0 AND 10000);

UPDATE mob_drop_rule
SET chance_bps = LEAST(10000, GREATEST(0, 10000 / rate_divisor))
WHERE chance_bps = 0;
