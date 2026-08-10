package store

import (
	"context"
	"fmt"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// ListCombineRates returns the authoritative combination chance catalog.
func (s *Store) ListCombineRates(ctx context.Context) ([]domain.CombineRate, error) {
	rows, err := s.pool.Query(ctx, `SELECT family, rate_key, success_rate FROM game_combine_rate ORDER BY family, rate_key`)
	if err != nil {
		return nil, fmt.Errorf("store: list combine rates: %w", err)
	}
	defer rows.Close()

	var out []domain.CombineRate
	for rows.Next() {
		var rate domain.CombineRate
		if err := rows.Scan(&rate.Family, &rate.Key, &rate.SuccessRate); err != nil {
			return nil, fmt.Errorf("store: scan combine rate: %w", err)
		}
		out = append(out, rate)
	}
	return out, rows.Err()
}

// ListRefineRates returns the authoritative refinement chance catalog.
func (s *Store) ListRefineRates(ctx context.Context) ([]domain.RefineRate, error) {
	rows, err := s.pool.Query(ctx, `SELECT anvil, level_index, success_rate FROM game_refine_rate ORDER BY anvil, level_index`)
	if err != nil {
		return nil, fmt.Errorf("store: list refine rates: %w", err)
	}
	defer rows.Close()

	var out []domain.RefineRate
	for rows.Next() {
		var rate domain.RefineRate
		if err := rows.Scan(&rate.Anvil, &rate.LevelIndex, &rate.SuccessRate); err != nil {
			return nil, fmt.Errorf("store: scan refine rate: %w", err)
		}
		out = append(out, rate)
	}
	return out, rows.Err()
}

// ListMobSpawnGenerators returns the complete database-owned NPC spawn catalog.
func (s *Store) ListMobSpawnGenerators(ctx context.Context) ([]domain.MobSpawnGenerator, error) {
	rows, err := s.pool.Query(ctx, `SELECT generator_id, leader_template, follower_template, minute_generate, max_num_mob, min_group, max_group, formation, route_type FROM mob_spawn_generator ORDER BY generator_id`)
	if err != nil {
		return nil, fmt.Errorf("store: list mob spawn generators: %w", err)
	}
	defer rows.Close()
	var out []domain.MobSpawnGenerator
	for rows.Next() {
		var generator domain.MobSpawnGenerator
		if err := rows.Scan(&generator.ID, &generator.LeaderTemplate, &generator.FollowerTemplate, &generator.MinuteGenerate, &generator.MaxNumMob, &generator.MinGroup, &generator.MaxGroup, &generator.Formation, &generator.RouteType); err != nil {
			return nil, fmt.Errorf("store: scan mob spawn generator: %w", err)
		}
		out = append(out, generator)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Build pointers only after the result slice has reached its final backing
	// array. Capturing pointers during append would leave most waypoint/action
	// writes attached to stale copies after slice growth.
	byID := make(map[int32]*domain.MobSpawnGenerator, len(out))
	for i := range out {
		byID[out[i].ID] = &out[i]
	}
	waypoints, err := s.pool.Query(ctx, `SELECT generator_id, waypoint, x, y, range, wait FROM mob_spawn_waypoint ORDER BY generator_id, waypoint`)
	if err != nil {
		return nil, fmt.Errorf("store: list mob spawn waypoints: %w", err)
	}
	defer waypoints.Close()
	for waypoints.Next() {
		var id int32
		var point domain.MobSpawnWaypoint
		if err := waypoints.Scan(&id, &point.Waypoint, &point.X, &point.Y, &point.Range, &point.Wait); err != nil {
			return nil, fmt.Errorf("store: scan mob spawn waypoint: %w", err)
		}
		if generator := byID[id]; generator != nil {
			generator.Waypoints = append(generator.Waypoints, point)
		}
	}
	if err := waypoints.Err(); err != nil {
		return nil, err
	}
	actions, err := s.pool.Query(ctx, `SELECT generator_id, phase, action_slot, action FROM mob_spawn_action ORDER BY generator_id, phase, action_slot`)
	if err != nil {
		return nil, fmt.Errorf("store: list mob spawn actions: %w", err)
	}
	defer actions.Close()
	for actions.Next() {
		var id int32
		var action domain.MobSpawnAction
		if err := actions.Scan(&id, &action.Phase, &action.Slot, &action.Action); err != nil {
			return nil, fmt.Errorf("store: scan mob spawn action: %w", err)
		}
		if generator := byID[id]; generator != nil {
			generator.Actions = append(generator.Actions, action)
		}
	}
	if err := actions.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *Store) ListStaticWorldItems(ctx context.Context) ([]domain.StaticWorldItem, error) {
	rows, err := s.pool.Query(ctx, `SELECT item_index, pos_x, pos_y, rotate FROM game_static_world_item ORDER BY spawn_order`)
	if err != nil {
		return nil, fmt.Errorf("store: list static world items: %w", err)
	}
	defer rows.Close()
	var out []domain.StaticWorldItem
	for rows.Next() {
		var item domain.StaticWorldItem
		if err := rows.Scan(&item.Index, &item.X, &item.Y, &item.Rotate); err != nil {
			return nil, fmt.Errorf("store: scan static world item: %w", err)
		}
		out = append(out, item)
	}
	return out, rows.Err()
}

func (s *Store) ListItemCatalogRows(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT source_row FROM item_definition ORDER BY item_index`)
	if err != nil {
		return nil, fmt.Errorf("store: list item catalog rows: %w", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var row string
		if err := rows.Scan(&row); err != nil {
			return nil, err
		}
		out = append(out, row)
	}
	return out, rows.Err()
}

func (s *Store) ContentDocument(ctx context.Context, key string) (string, bool, error) {
	var body string
	err := s.pool.QueryRow(ctx, `SELECT body FROM game_content_document WHERE document_key=$1`, key).Scan(&body)
	if err != nil {
		if err.Error() == "no rows in result set" {
			return "", false, nil
		}
		return "", false, fmt.Errorf("store: content document: %w", err)
	}
	return body, true, nil
}
func (s *Store) ListMobBinaryTemplates(ctx context.Context, kind string) ([]domain.MobBinaryTemplate, error) {
	rows, err := s.pool.Query(ctx, `SELECT template_key, body FROM mob_binary_template WHERE template_kind=$1 ORDER BY template_key`, kind)
	if err != nil {
		return nil, fmt.Errorf("store: list mob binary templates: %w", err)
	}
	defer rows.Close()
	var out []domain.MobBinaryTemplate
	for rows.Next() {
		var x domain.MobBinaryTemplate
		if err := rows.Scan(&x.Key, &x.Body); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}
