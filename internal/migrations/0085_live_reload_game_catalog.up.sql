-- Direct database administration and web-admin writes publish the same version
-- polled by tmServer. The receiver materializes the full snapshot in its sole
-- world loop, so handlers never observe partially reloaded gameplay content.
CREATE TRIGGER item_definition_live_version AFTER INSERT OR UPDATE OR DELETE ON item_definition FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER item_definition_effect_live_version AFTER INSERT OR UPDATE OR DELETE ON item_definition_effect FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER game_refine_rate_live_version AFTER INSERT OR UPDATE OR DELETE ON game_refine_rate FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER game_combine_rate_live_version AFTER INSERT OR UPDATE OR DELETE ON game_combine_rate FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER item_price_live_version AFTER INSERT OR UPDATE OR DELETE ON item_price FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
