package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// syncCharacterItems reconciles one character item scope by slot.  The client
// protocol has no durable item-instance id, so (owner, kind, slot) is the
// stable identity available to the persistence boundary.  Keeping unchanged
// rows avoids turning every autosave into a delete/insert audit storm.
func syncCharacterItems(ctx context.Context, tx pgx.Tx, characterID int64, kind string, items []domain.Item) error {
	if err := validateItemSlots(kind, items); err != nil {
		return err
	}
	slots := itemSlots(items)
	if len(slots) == 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM item WHERE character_id=$1 AND owner_kind=$2`, characterID, kind); err != nil {
			return fmt.Errorf("store: clear %s items: %w", kind, err)
		}
		return nil
	}
	for _, it := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO item (owner_kind, character_id, slot, item_index, eff1, effv1, eff2, effv2, eff3, effv3, expires_at, le_modifier)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			ON CONFLICT (character_id, owner_kind, slot) WHERE character_id IS NOT NULL DO UPDATE SET
				item_index=EXCLUDED.item_index, eff1=EXCLUDED.eff1, effv1=EXCLUDED.effv1,
				eff2=EXCLUDED.eff2, effv2=EXCLUDED.effv2, eff3=EXCLUDED.eff3, effv3=EXCLUDED.effv3,
				expires_at=EXCLUDED.expires_at, le_modifier=EXCLUDED.le_modifier
			WHERE (item.item_index, item.eff1, item.effv1, item.eff2, item.effv2, item.eff3, item.effv3, item.expires_at, item.le_modifier)
			      IS DISTINCT FROM
			      (EXCLUDED.item_index, EXCLUDED.eff1, EXCLUDED.effv1, EXCLUDED.eff2, EXCLUDED.effv2, EXCLUDED.eff3, EXCLUDED.effv3, EXCLUDED.expires_at, EXCLUDED.le_modifier)`,
			kind, characterID, it.Slot, it.Index, it.Eff1, it.EffV1, it.Eff2, it.EffV2, it.Eff3, it.EffV3, expiryTime(it.ExpiresAt), it.LeModifier); err != nil {
			return fmt.Errorf("store: upsert %s item slot %d: %w", kind, it.Slot, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM item WHERE character_id=$1 AND owner_kind=$2 AND NOT (slot = ANY($3::smallint[]))`, characterID, kind, slots); err != nil {
		return fmt.Errorf("store: prune %s items: %w", kind, err)
	}
	return nil
}

// syncAccountItems is the account-cargo counterpart of syncCharacterItems.
func syncAccountItems(ctx context.Context, tx pgx.Tx, accountID int64, kind string, items []domain.Item) error {
	if err := validateItemSlots(kind, items); err != nil {
		return err
	}
	slots := itemSlots(items)
	if len(slots) == 0 {
		if _, err := tx.Exec(ctx, `DELETE FROM item WHERE account_id=$1 AND owner_kind=$2`, accountID, kind); err != nil {
			return fmt.Errorf("store: clear %s items: %w", kind, err)
		}
		return nil
	}
	for _, it := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO item (owner_kind, account_id, slot, item_index, eff1, effv1, eff2, effv2, eff3, effv3, expires_at, le_modifier)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)
			ON CONFLICT (account_id, owner_kind, slot) WHERE account_id IS NOT NULL DO UPDATE SET
				item_index=EXCLUDED.item_index, eff1=EXCLUDED.eff1, effv1=EXCLUDED.effv1,
				eff2=EXCLUDED.eff2, effv2=EXCLUDED.effv2, eff3=EXCLUDED.eff3, effv3=EXCLUDED.effv3,
				expires_at=EXCLUDED.expires_at, le_modifier=EXCLUDED.le_modifier
			WHERE (item.item_index, item.eff1, item.effv1, item.eff2, item.effv2, item.eff3, item.effv3, item.expires_at, item.le_modifier)
			      IS DISTINCT FROM
			      (EXCLUDED.item_index, EXCLUDED.eff1, EXCLUDED.effv1, EXCLUDED.eff2, EXCLUDED.effv2, EXCLUDED.eff3, EXCLUDED.effv3, EXCLUDED.expires_at, EXCLUDED.le_modifier)`,
			kind, accountID, it.Slot, it.Index, it.Eff1, it.EffV1, it.Eff2, it.EffV2, it.Eff3, it.EffV3, expiryTime(it.ExpiresAt), it.LeModifier); err != nil {
			return fmt.Errorf("store: upsert %s item slot %d: %w", kind, it.Slot, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM item WHERE account_id=$1 AND owner_kind=$2 AND NOT (slot = ANY($3::smallint[]))`, accountID, kind, slots); err != nil {
		return fmt.Errorf("store: prune %s items: %w", kind, err)
	}
	return nil
}

func validateItemSlots(kind string, items []domain.Item) error {
	seen := make(map[int]struct{}, len(items))
	for _, it := range items {
		if it.Slot < 0 {
			return fmt.Errorf("store: invalid %s item slot %d", kind, it.Slot)
		}
		if _, exists := seen[it.Slot]; exists {
			return fmt.Errorf("store: duplicate %s item slot %d", kind, it.Slot)
		}
		seen[it.Slot] = struct{}{}
	}
	return nil
}

func itemSlots(items []domain.Item) []int16 {
	slots := make([]int16, 0, len(items))
	for _, it := range items {
		slots = append(slots, int16(it.Slot))
	}
	return slots
}

// syncAffects keeps the existing fixed-size affect representation. Affects do
// not have a stable wire identifier, unlike an inventory slot, and are capped
// at 32 rows; their replacement is intentionally isolated from item lifecycle
// auditing.
func syncAffects(ctx context.Context, tx pgx.Tx, characterID int64, affects []domain.Affect) error {
	if _, err := tx.Exec(ctx, `DELETE FROM affect WHERE character_id=$1`, characterID); err != nil {
		return fmt.Errorf("store: clear affects: %w", err)
	}
	for _, affect := range affects {
		if _, err := tx.Exec(ctx,
			`INSERT INTO affect (character_id, type, value, level, time) VALUES ($1,$2,$3,$4,$5)`,
			characterID, affect.Type, affect.Value, affect.Level, affect.Time); err != nil {
			return fmt.Errorf("store: insert affect: %w", err)
		}
	}
	return nil
}
