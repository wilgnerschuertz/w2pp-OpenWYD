ALTER TABLE mob_behavior_rule
    DROP CONSTRAINT mob_behavior_rule_respawn_delay_ms_check;

ALTER TABLE mob_behavior_rule
    ADD CONSTRAINT mob_behavior_rule_respawn_delay_ms_check
    CHECK (respawn_delay_ms BETWEEN 1000 AND 3600000);
