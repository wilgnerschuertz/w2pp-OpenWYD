package store

import (
	"context"
	"fmt"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// ListMobDropRules returns the published loot snapshot consumed by tmServer.
func (s *Store) ListMobDropRules(ctx context.Context) ([]domain.MobDropRule, error) {
	rows, err := s.pool.Query(ctx, `SELECT template_name, slot, item_index, eff1, effv1, eff2, effv2, eff3, effv3, rate_divisor, chance_bps, enabled FROM mob_drop_rule ORDER BY template_name, slot`)
	if err != nil {
		return nil, fmt.Errorf("store: list mob drop rules: %w", err)
	}
	defer rows.Close()
	var out []domain.MobDropRule
	for rows.Next() {
		var r domain.MobDropRule
		if err := rows.Scan(&r.TemplateName, &r.Slot, &r.ItemIndex, &r.Eff1, &r.EffV1, &r.Eff2, &r.EffV2, &r.Eff3, &r.EffV3, &r.RateDivisor, &r.ChanceBPS, &r.Enabled); err != nil {
			return nil, fmt.Errorf("store: scan mob drop rule: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate mob drop rules: %w", err)
	}
	return out, nil
}
