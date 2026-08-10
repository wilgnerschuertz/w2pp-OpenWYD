-- Every gameplay-rule write bumps the version polled by tmServer. This keeps
-- direct SQL administration and future web editors on the same live-reload path.
CREATE OR REPLACE FUNCTION bump_live_rule_version() RETURNS trigger AS $$
BEGIN
  UPDATE npc_config_meta SET version = version + 1 WHERE id = TRUE;
  RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER skill_definition_live_version AFTER INSERT OR UPDATE OR DELETE ON skill_definition FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER mob_template_stat_live_version AFTER INSERT OR UPDATE OR DELETE ON mob_template_stat FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER mob_drop_rule_live_version AFTER INSERT OR UPDATE OR DELETE ON mob_drop_rule FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER mob_behavior_rule_live_version AFTER INSERT OR UPDATE OR DELETE ON mob_behavior_rule FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
