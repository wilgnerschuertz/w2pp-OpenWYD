package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

const maxPartyAccounts = 12

// LoadPartyGroupForAccount returns the account-scoped party that contains an
// account. A member can belong to only one group by schema invariant.
func (s *Store) LoadPartyGroupForAccount(ctx context.Context, accountID int64) (domain.PartyGroup, error) {
	var group domain.PartyGroup
	err := s.pool.QueryRow(ctx, `
		SELECT group_row.id, group_row.leader_account_id
		FROM party_group_member member
		JOIN party_group group_row ON group_row.id = member.party_id
		WHERE member.account_id = $1`, accountID,
	).Scan(&group.ID, &group.LeaderAccountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.PartyGroup{}, ErrNotFound
	}
	if err != nil {
		return domain.PartyGroup{}, fmt.Errorf("store: load party group: %w", err)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT account_id, position FROM party_group_member
		WHERE party_id = $1 ORDER BY position`, group.ID)
	if err != nil {
		return domain.PartyGroup{}, fmt.Errorf("store: list party members: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var member domain.PartyGroupMember
		if err := rows.Scan(&member.AccountID, &member.Position); err != nil {
			return domain.PartyGroup{}, fmt.Errorf("store: scan party member: %w", err)
		}
		group.Members = append(group.Members, member)
	}
	if err := rows.Err(); err != nil {
		return domain.PartyGroup{}, fmt.Errorf("store: iterate party members: %w", err)
	}
	return group, nil
}

// SavePartyGroup atomically replaces one group membership snapshot. The caller
// has already validated live connections in tmServer's single-owner loop.
func (s *Store) SavePartyGroup(ctx context.Context, group domain.PartyGroup) (domain.PartyGroup, error) {
	if err := validPartyGroup(group); err != nil {
		return domain.PartyGroup{}, err
	}
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if group.ID == 0 {
			if err := tx.QueryRow(ctx, `INSERT INTO party_group (leader_account_id) VALUES ($1) RETURNING id`, group.LeaderAccountID).Scan(&group.ID); err != nil {
				return fmt.Errorf("create party group: %w", err)
			}
		} else {
			result, err := tx.Exec(ctx, `UPDATE party_group SET leader_account_id = $2, updated_at = now() WHERE id = $1`, group.ID, group.LeaderAccountID)
			if err != nil {
				return fmt.Errorf("update party group: %w", err)
			}
			if result.RowsAffected() != 1 {
				return ErrNotFound
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM party_group_member WHERE party_id = $1`, group.ID); err != nil {
			return fmt.Errorf("clear party members: %w", err)
		}
		for _, member := range group.Members {
			if _, err := tx.Exec(ctx, `INSERT INTO party_group_member (party_id, account_id, position) VALUES ($1, $2, $3)`, group.ID, member.AccountID, member.Position); err != nil {
				return fmt.Errorf("add party member: %w", err)
			}
		}
		return nil
	})
	if err != nil {
		return domain.PartyGroup{}, fmt.Errorf("store: save party group: %w", err)
	}
	return group, nil
}

func validPartyGroup(group domain.PartyGroup) error {
	if group.LeaderAccountID == 0 || len(group.Members) == 0 || len(group.Members) > maxPartyAccounts {
		return fmt.Errorf("store: invalid party group")
	}
	seen := make(map[int64]struct{}, len(group.Members))
	positions := make(map[uint8]struct{}, len(group.Members))
	leaderFound := false
	for _, member := range group.Members {
		if member.AccountID == 0 || int(member.Position) >= maxPartyAccounts {
			return fmt.Errorf("store: invalid party member")
		}
		if _, duplicate := seen[member.AccountID]; duplicate {
			return fmt.Errorf("store: duplicate party member")
		}
		if _, duplicate := positions[member.Position]; duplicate {
			return fmt.Errorf("store: duplicate party position")
		}
		seen[member.AccountID] = struct{}{}
		positions[member.Position] = struct{}{}
		leaderFound = leaderFound || member.AccountID == group.LeaderAccountID
	}
	if !leaderFound {
		return fmt.Errorf("store: party leader is not a member")
	}
	return nil
}
