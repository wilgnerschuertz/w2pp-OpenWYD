package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// CharacterSnapshot is one server-authoritative character projection included
// in an economic commit.
type CharacterSnapshot struct {
	AccountID int64
	Character domain.Character
}

// CargoSnapshot is one account warehouse projection included in an economic
// commit.
type CargoSnapshot struct {
	AccountID int64
	Gold      int64
	Items     []domain.Item
}

// CommitSnapshots stores all supplied character and cargo projections in one
// PostgreSQL transaction. It is the durability boundary for exchanges where
// persisting one side without the other would create an item or gold dupe.
func (s *Store) CommitSnapshots(ctx context.Context, characters []CharacterSnapshot, cargoes []CargoSnapshot) error {
	if len(characters) == 0 && len(cargoes) == 0 {
		return fmt.Errorf("store: empty snapshot commit")
	}
	return s.inTx(ctx, func(tx pgx.Tx) error {
		for _, snapshot := range characters {
			if err := saveCharacterTx(ctx, tx, snapshot.AccountID, snapshot.Character); err != nil {
				return err
			}
		}
		for _, snapshot := range cargoes {
			if err := saveCargoTx(ctx, tx, snapshot.AccountID, snapshot.Gold, snapshot.Items); err != nil {
				return err
			}
		}
		return nil
	})
}
