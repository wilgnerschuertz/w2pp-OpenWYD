CREATE TABLE mob_behavior_rule (
    template_name TEXT PRIMARY KEY,
    aggro_radius SMALLINT NOT NULL CHECK (aggro_radius BETWEEN 1 AND 16),
    leash_radius SMALLINT NOT NULL CHECK (leash_radius BETWEEN 1 AND 64),
    move_interval_ms INTEGER NOT NULL CHECK (move_interval_ms BETWEEN 100 AND 5000),
    respawn_delay_ms INTEGER NOT NULL CHECK (respawn_delay_ms BETWEEN 1000 AND 3600000),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
