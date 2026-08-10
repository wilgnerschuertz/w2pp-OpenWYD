CREATE TABLE mob_behavior_rule (
    template_name TEXT PRIMARY KEY,
    aggro_radius SMALLINT NOT NULL CHECK (aggro_radius BETWEEN 1 AND 16),
    leash_radius SMALLINT NOT NULL CHECK (leash_radius BETWEEN 1 AND 64),
    move_interval_ms INTEGER NOT NULL CHECK (move_interval_ms BETWEEN 100 AND 5000),
    respawn_delay_ms INTEGER NOT NULL CHECK (respawn_delay_ms BETWEEN 250 AND 3600000),
    enabled BOOLEAN NOT NULL DEFAULT TRUE,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO mob_behavior_rule (template_name, aggro_radius, leash_radius, move_interval_ms, respawn_delay_ms, enabled)
SELECT template_name, aggro_radius, leash_radius, move_interval_ms, respawn_delay_ms, behavior_enabled
FROM mob_template_stat;

CREATE TRIGGER mob_behavior_rule_live_version AFTER INSERT OR UPDATE OR DELETE ON mob_behavior_rule FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();

ALTER TABLE mob_template_stat
    DROP COLUMN behavior_enabled,
    DROP COLUMN respawn_delay_ms,
    DROP COLUMN move_interval_ms,
    DROP COLUMN leash_radius,
    DROP COLUMN aggro_radius;
