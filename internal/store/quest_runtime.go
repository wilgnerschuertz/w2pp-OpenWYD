package store

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// LoadQuestRuntime returns the active timed quest for one character slot.
func (s *Store) LoadQuestRuntime(ctx context.Context, accountID int64, slot int) (domain.QuestRuntime, error) {
	var runtime domain.QuestRuntime
	var enteredAt, expiresAt time.Time
	var cooldownUntil *time.Time
	err := s.pool.QueryRow(ctx, `
		SELECT runtime.quest_key, runtime.entered_at, runtime.expires_at,
		       runtime.return_city, runtime.cooldown_until
		FROM character_quest_runtime runtime
		JOIN character character_row ON character_row.id = runtime.character_id
		WHERE character_row.account_id = $1 AND character_row.slot = $2`, accountID, slot,
	).Scan(&runtime.QuestKey, &enteredAt, &expiresAt, &runtime.ReturnCity, &cooldownUntil)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.QuestRuntime{}, ErrNotFound
	}
	if err != nil {
		return domain.QuestRuntime{}, fmt.Errorf("store: load quest runtime: %w", err)
	}
	runtime.EnteredAtUnix = enteredAt.Unix()
	runtime.ExpiresAtUnix = expiresAt.Unix()
	if cooldownUntil != nil {
		runtime.CooldownUntilUnix = cooldownUntil.Unix()
	}
	return runtime, nil
}

// SaveQuestRuntime atomically replaces a character's sole active timed quest.
func (s *Store) SaveQuestRuntime(ctx context.Context, accountID int64, slot int, runtime domain.QuestRuntime) error {
	if runtime.QuestKey == "" || runtime.EnteredAtUnix <= 0 || runtime.ExpiresAtUnix < runtime.EnteredAtUnix {
		return fmt.Errorf("store: invalid quest runtime")
	}
	result, err := s.pool.Exec(ctx, `
		INSERT INTO character_quest_runtime
			(character_id, quest_key, entered_at, expires_at, return_city, cooldown_until, updated_at)
		SELECT id, $3, to_timestamp($4), to_timestamp($5), $6,
		       NULLIF(to_timestamp($7), to_timestamp(0)), now()
		FROM character WHERE account_id = $1 AND slot = $2
		ON CONFLICT (character_id) DO UPDATE
		SET quest_key = EXCLUDED.quest_key,
		    entered_at = EXCLUDED.entered_at,
		    expires_at = EXCLUDED.expires_at,
		    return_city = EXCLUDED.return_city,
		    cooldown_until = EXCLUDED.cooldown_until,
		    updated_at = now()`,
		accountID, slot, runtime.QuestKey, runtime.EnteredAtUnix, runtime.ExpiresAtUnix,
		runtime.ReturnCity, runtime.CooldownUntilUnix,
	)
	if err != nil {
		return fmt.Errorf("store: save quest runtime: %w", err)
	}
	if result.RowsAffected() != 1 {
		return ErrNotFound
	}
	return nil
}

// ClearQuestRuntime ends the active timed quest for a character. It is
// intentionally idempotent so an expiry and disconnect racing at the transport
// boundary cannot produce an error or a duplicate reward.
func (s *Store) ClearQuestRuntime(ctx context.Context, accountID int64, slot int) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM character_quest_runtime runtime
		USING character character_row
		WHERE runtime.character_id = character_row.id
		  AND character_row.account_id = $1 AND character_row.slot = $2`, accountID, slot)
	if err != nil {
		return fmt.Errorf("store: clear quest runtime: %w", err)
	}
	return nil
}
