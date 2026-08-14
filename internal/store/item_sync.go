package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// syncCharacterItems reconciles one character item scope by instance identity.
// Slot is only the current location: moving an item, equipping it or completing
// a P2P trade must preserve the same item.instance_id row.
func syncCharacterItems(ctx context.Context, tx pgx.Tx, characterID int64, kind string, items []domain.Item) error {
	if err := validateItemSlots(kind, items); err != nil {
		return err
	}
	// Free every live slot before placing the snapshot. This makes swaps (A↔B)
	// and moves into an occupied former slot safe under the unique slot index.
	if _, err := tx.Exec(ctx, `UPDATE item SET slot = slot + 1000 WHERE character_id=$1 AND owner_kind=$2`, characterID, kind); err != nil {
		return fmt.Errorf("store: stage %s item slots: %w", kind, err)
	}
	for _, it := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO item (owner_kind, character_id, slot, item_index, eff1, effv1, eff2, effv2, eff3, effv3, expires_at, le_modifier, instance_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,COALESCE(NULLIF($13,'')::uuid, gen_random_uuid()))
			ON CONFLICT (instance_id) DO UPDATE SET
				owner_kind=EXCLUDED.owner_kind, account_id=NULL, character_id=EXCLUDED.character_id,
				slot=EXCLUDED.slot, item_index=EXCLUDED.item_index,
				eff1=EXCLUDED.eff1, effv1=EXCLUDED.effv1, eff2=EXCLUDED.eff2, effv2=EXCLUDED.effv2,
				eff3=EXCLUDED.eff3, effv3=EXCLUDED.effv3, expires_at=EXCLUDED.expires_at,
				le_modifier=EXCLUDED.le_modifier`,
			kind, characterID, it.Slot, it.Index, it.Eff1, it.EffV1, it.Eff2, it.EffV2, it.Eff3, it.EffV3, expiryTime(it.ExpiresAt), it.LeModifier, it.InstanceID); err != nil {
			return fmt.Errorf("store: upsert %s item slot %d: %w", kind, it.Slot, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM item WHERE character_id=$1 AND owner_kind=$2 AND slot >= 1000`, characterID, kind); err != nil {
		return fmt.Errorf("store: prune %s items: %w", kind, err)
	}
	return nil
}

// syncAccountItems is the account-cargo counterpart of syncCharacterItems.
func syncAccountItems(ctx context.Context, tx pgx.Tx, accountID int64, kind string, items []domain.Item) error {
	if err := validateItemSlots(kind, items); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE item SET slot = slot + 1000 WHERE account_id=$1 AND owner_kind=$2`, accountID, kind); err != nil {
		return fmt.Errorf("store: stage %s item slots: %w", kind, err)
	}
	for _, it := range items {
		if _, err := tx.Exec(ctx, `
			INSERT INTO item (owner_kind, account_id, slot, item_index, eff1, effv1, eff2, effv2, eff3, effv3, expires_at, le_modifier, instance_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,COALESCE(NULLIF($13,'')::uuid, gen_random_uuid()))
			ON CONFLICT (instance_id) DO UPDATE SET
				owner_kind=EXCLUDED.owner_kind, account_id=EXCLUDED.account_id, character_id=NULL,
				slot=EXCLUDED.slot, item_index=EXCLUDED.item_index,
				eff1=EXCLUDED.eff1, effv1=EXCLUDED.effv1, eff2=EXCLUDED.eff2, effv2=EXCLUDED.effv2,
				eff3=EXCLUDED.eff3, effv3=EXCLUDED.effv3, expires_at=EXCLUDED.expires_at,
				le_modifier=EXCLUDED.le_modifier`,
			kind, accountID, it.Slot, it.Index, it.Eff1, it.EffV1, it.Eff2, it.EffV2, it.Eff3, it.EffV3, expiryTime(it.ExpiresAt), it.LeModifier, it.InstanceID); err != nil {
			return fmt.Errorf("store: upsert %s item slot %d: %w", kind, it.Slot, err)
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM item WHERE account_id=$1 AND owner_kind=$2 AND slot >= 1000`, accountID, kind); err != nil {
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
