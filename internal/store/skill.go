package store

import (
	"context"
	"fmt"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// ListSkillDefinitions returns the complete server-authoritative skill catalog.
func (s *Store) ListSkillDefinitions(ctx context.Context) ([]domain.SkillDefinition, error) {
	rows, err := s.pool.Query(ctx, `SELECT skill_index, skill_point, target_type, mana_spent, delay, range, instance_type, instance_value, tick_type, tick_value, affect_type, affect_value, affect_time, instance_attribute, tick_attribute, aggressive, max_target, party_wide, affect_resist, passive, name FROM skill_definition ORDER BY skill_index`)
	if err != nil {
		return nil, fmt.Errorf("store: list skill definitions: %w", err)
	}
	defer rows.Close()
	var out []domain.SkillDefinition
	for rows.Next() {
		var d domain.SkillDefinition
		if err := rows.Scan(&d.Index, &d.SkillPoint, &d.TargetType, &d.ManaSpent, &d.Delay, &d.Range, &d.InstanceType, &d.InstanceValue, &d.TickType, &d.TickValue, &d.AffectType, &d.AffectValue, &d.AffectTime, &d.InstanceAttribute, &d.TickAttribute, &d.Aggressive, &d.MaxTarget, &d.PartyWide, &d.AffectResist, &d.Passive, &d.Name); err != nil {
			return nil, fmt.Errorf("store: scan skill definition: %w", err)
		}
		out = append(out, d)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("store: iterate skill definitions: %w", err)
	}
	return out, nil
}

// UpsertSkillDefinitions imports the catalog transactionally and is idempotent.
func (s *Store) UpsertSkillDefinitions(ctx context.Context, defs []domain.SkillDefinition) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("store: begin skills: %w", err)
	}
	defer tx.Rollback(ctx)
	for _, d := range defs {
		_, err := tx.Exec(ctx, `INSERT INTO skill_definition VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21) ON CONFLICT (skill_index) DO UPDATE SET skill_point=EXCLUDED.skill_point,target_type=EXCLUDED.target_type,mana_spent=EXCLUDED.mana_spent,delay=EXCLUDED.delay,range=EXCLUDED.range,instance_type=EXCLUDED.instance_type,instance_value=EXCLUDED.instance_value,tick_type=EXCLUDED.tick_type,tick_value=EXCLUDED.tick_value,affect_type=EXCLUDED.affect_type,affect_value=EXCLUDED.affect_value,affect_time=EXCLUDED.affect_time,instance_attribute=EXCLUDED.instance_attribute,tick_attribute=EXCLUDED.tick_attribute,aggressive=EXCLUDED.aggressive,max_target=EXCLUDED.max_target,party_wide=EXCLUDED.party_wide,affect_resist=EXCLUDED.affect_resist,passive=EXCLUDED.passive,name=EXCLUDED.name`, d.Index, d.SkillPoint, d.TargetType, d.ManaSpent, d.Delay, d.Range, d.InstanceType, d.InstanceValue, d.TickType, d.TickValue, d.AffectType, d.AffectValue, d.AffectTime, d.InstanceAttribute, d.TickAttribute, d.Aggressive, d.MaxTarget, d.PartyWide, d.AffectResist, d.Passive, d.Name)
		if err != nil {
			return fmt.Errorf("store: upsert skill %d: %w", d.Index, err)
		}
	}
	return tx.Commit(ctx)
}
