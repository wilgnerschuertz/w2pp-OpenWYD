-- World-map content shares the gameplay publication version. The TM fetches a
-- complete snapshot off-loop, then replaces only NPCGener-owned mobs and static
-- map objects inside World.Run.
CREATE TRIGGER mob_spawn_generator_live_version AFTER INSERT OR UPDATE OR DELETE ON mob_spawn_generator FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER mob_spawn_waypoint_live_version AFTER INSERT OR UPDATE OR DELETE ON mob_spawn_waypoint FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER mob_spawn_action_live_version AFTER INSERT OR UPDATE OR DELETE ON mob_spawn_action FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
CREATE TRIGGER game_static_world_item_live_version AFTER INSERT OR UPDATE OR DELETE ON game_static_world_item FOR EACH ROW EXECUTE FUNCTION bump_live_rule_version();
