CREATE TABLE game_combine_rate (
    family TEXT NOT NULL,
    rate_key TEXT NOT NULL,
    success_rate SMALLINT NOT NULL CHECK (success_rate BETWEEN 0 AND 100),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (family, rate_key)
);

CREATE TABLE game_refine_rate (
    anvil TEXT NOT NULL,
    level_index SMALLINT NOT NULL CHECK (level_index BETWEEN 0 AND 11),
    success_rate SMALLINT NOT NULL CHECK (success_rate BETWEEN 0 AND 100),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (anvil, level_index)
);
