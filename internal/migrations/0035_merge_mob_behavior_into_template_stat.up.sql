-- AI behavior belongs to the concrete monster template. Move the published
-- values into the template record before retiring the redundant one-to-one table.
ALTER TABLE mob_template_stat
    ADD COLUMN aggro_radius SMALLINT NOT NULL DEFAULT 9 CHECK (aggro_radius BETWEEN 1 AND 16),
    ADD COLUMN leash_radius SMALLINT NOT NULL DEFAULT 16 CHECK (leash_radius BETWEEN 1 AND 64),
    ADD COLUMN move_interval_ms INTEGER NOT NULL DEFAULT 750 CHECK (move_interval_ms BETWEEN 100 AND 5000),
    ADD COLUMN respawn_delay_ms INTEGER NOT NULL DEFAULT 250 CHECK (respawn_delay_ms BETWEEN 250 AND 3600000),
    ADD COLUMN behavior_enabled BOOLEAN NOT NULL DEFAULT TRUE;

UPDATE mob_template_stat AS stat
SET aggro_radius = behavior.aggro_radius,
    leash_radius = behavior.leash_radius,
    move_interval_ms = behavior.move_interval_ms,
    respawn_delay_ms = behavior.respawn_delay_ms,
    behavior_enabled = behavior.enabled,
    updated_at = now()
FROM mob_behavior_rule AS behavior
WHERE behavior.template_name = stat.template_name;

DROP TRIGGER IF EXISTS mob_behavior_rule_live_version ON mob_behavior_rule;
DROP TABLE mob_behavior_rule;
