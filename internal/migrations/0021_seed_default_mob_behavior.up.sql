-- Every imported mob template receives an explicit, editable baseline AI rule.
-- ON CONFLICT preserves any administrator-tuned behavior.
INSERT INTO mob_behavior_rule (template_name, aggro_radius, leash_radius, move_interval_ms, respawn_delay_ms, enabled)
SELECT template_name, 9, 16, 500, 15000, TRUE
FROM mob_template_stat
ON CONFLICT (template_name) DO NOTHING;
