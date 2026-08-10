-- Fast respawn is a server policy; retain validation while allowing the
-- administrator-configured 250 ms floor for every published mob behavior.
ALTER TABLE mob_behavior_rule
    DROP CONSTRAINT mob_behavior_rule_respawn_delay_ms_check;

ALTER TABLE mob_behavior_rule
    ADD CONSTRAINT mob_behavior_rule_respawn_delay_ms_check
    CHECK (respawn_delay_ms BETWEEN 250 AND 3600000);

-- Bring late-imported stat templates into the editable behavior catalog without
-- replacing any behavior an administrator already configured.
INSERT INTO mob_behavior_rule (template_name, aggro_radius, leash_radius, move_interval_ms, respawn_delay_ms, enabled)
SELECT template_name, 9, 16, 750, 250, TRUE
FROM mob_template_stat
ON CONFLICT (template_name) DO NOTHING;

UPDATE mob_behavior_rule
SET move_interval_ms = 750,
    respawn_delay_ms = 250,
    updated_at = now();
