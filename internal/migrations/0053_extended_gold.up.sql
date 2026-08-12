-- Gold Estendido is stored separately from the legacy 32-bit wire fields.
-- The latter remain untouched until the dedicated 64-bit client packets land.
ALTER TABLE account
    ADD COLUMN IF NOT EXISTS cargo_gold BIGINT NOT NULL DEFAULT 0
    CHECK (cargo_gold BETWEEN 0 AND 999999999999);

ALTER TABLE character
    ADD COLUMN IF NOT EXISTS gold BIGINT NOT NULL DEFAULT 0
    CHECK (gold BETWEEN 0 AND 999999999999);

UPDATE account SET cargo_gold = cargo_coin WHERE cargo_gold = 0 AND cargo_coin > 0;
UPDATE character SET gold = coin WHERE gold = 0 AND coin > 0;
