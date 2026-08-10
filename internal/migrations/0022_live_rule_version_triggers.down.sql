DROP TRIGGER IF EXISTS skill_definition_live_version ON skill_definition;
DROP TRIGGER IF EXISTS mob_template_stat_live_version ON mob_template_stat;
DROP TRIGGER IF EXISTS mob_drop_rule_live_version ON mob_drop_rule;
DROP TRIGGER IF EXISTS mob_behavior_rule_live_version ON mob_behavior_rule;
DROP FUNCTION IF EXISTS bump_live_rule_version();
