package store

import (
	"context"
	"fmt"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// ListMobBehaviorRules returns the behavior columns published with each mob
// template. The RPC retains its focused behavior shape while PostgreSQL keeps
// the values on mob_template_stat, their single source of ownership.
func (s *Store) ListMobBehaviorRules(ctx context.Context) ([]domain.MobBehaviorRule, error) {
	rows, err := s.pool.Query(ctx, `SELECT template_name, aggro_radius, leash_radius, move_interval_ms, respawn_delay_ms, behavior_enabled FROM mob_template_stat ORDER BY template_name`)
	if err != nil {
		return nil, fmt.Errorf("store: list mob behavior rules: %w", err)
	}
	defer rows.Close()
	var out []domain.MobBehaviorRule
	for rows.Next() {
		var r domain.MobBehaviorRule
		if err := rows.Scan(&r.TemplateName, &r.AggroRadius, &r.LeashRadius, &r.MoveIntervalMS, &r.RespawnDelayMS, &r.Enabled); err != nil {
			return nil, fmt.Errorf("store: scan mob behavior rule: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate mob behavior rules: %w", err)
	}
	return out, nil
}
