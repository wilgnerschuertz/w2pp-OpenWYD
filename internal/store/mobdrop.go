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

// SeedMobDropRules inserts legacy-template rules without replacing published
// administrator edits. It is used only by the explicit one-time importer.
func (s *Store) SeedMobDropRules(ctx context.Context, rules []domain.MobDropRule) (int, error) {
	inserted := 0
	for _, r := range rules {
		result, err := s.pool.Exec(ctx, `INSERT INTO mob_drop_rule (template_name, slot, item_index, eff1, effv1, eff2, effv2, eff3, effv3, rate_divisor, enabled) VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11) ON CONFLICT (template_name, slot) DO NOTHING`, r.TemplateName, r.Slot, r.ItemIndex, r.Eff1, r.EffV1, r.Eff2, r.EffV2, r.Eff3, r.EffV3, r.RateDivisor, r.Enabled)
		if err != nil {
			return inserted, fmt.Errorf("store: seed mob drop rule %q/%d: %w", r.TemplateName, r.Slot, err)
		}
		inserted += int(result.RowsAffected())
	}
	return inserted, nil
}
