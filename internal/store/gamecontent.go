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
