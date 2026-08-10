// Package accountmoderation implements the durable account-ban controls used
// by the administrator portal.
package accountmoderation

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
	"github.com/jeanluca/w2pp-openwyd/internal/store"
)

// Store is the persistence boundary required for account moderation.
type Store interface {
	AccountRole(ctx context.Context, id int64) (string, error)
	ListModerationAccounts(ctx context.Context, query string) ([]domain.ModerationAccount, error)
	ModerationAccountByID(ctx context.Context, accountID int64) (domain.ModerationAccount, error)
	SetModerationBan(ctx context.Context, accountID int64, permanent bool, until *time.Time, clear bool) error
}

// Action identifies a permitted account moderation operation.
type Action int

const (
	ActionBan3Hours Action = iota + 1
	ActionBan1Day
	ActionBan3Days
	ActionBanPermanent
	ActionUnban
)

// Result is the business outcome of a moderation request.
type Result int

const (
	OK Result = iota
	Forbidden
	Invalid
	NotFound
)

// Service applies and lists account bans.
type Service struct{ store Store }

// New builds an account moderation service.
func New(s Store) *Service { return &Service{store: s} }

// List returns up to 100 matching accounts after requiring the admin role.
func (s *Service) List(ctx context.Context, moderatorID int64, query string) (Result, []domain.ModerationAccount, error) {
	if result, err := s.authorize(ctx, moderatorID); result != OK || err != nil {
		return result, nil, err
	}
	accounts, err := s.store.ListModerationAccounts(ctx, query)
	if err != nil {
		return Invalid, nil, err
	}
	return OK, accounts, nil
}

// Moderate changes an account's durable ban state and returns its refreshed row.
func (s *Service) Moderate(ctx context.Context, moderatorID, accountID int64, action Action) (Result, domain.ModerationAccount, error) {
	if result, err := s.authorize(ctx, moderatorID); result != OK || err != nil {
		return result, domain.ModerationAccount{}, err
	}
	if accountID <= 0 {
		return Invalid, domain.ModerationAccount{}, nil
	}

	now := time.Now().UTC()
	var permanent, clear bool
	var until *time.Time
	switch action {
	case ActionBan3Hours:
		expires := now.Add(3 * time.Hour)
		until = &expires
	case ActionBan1Day:
		expires := now.Add(24 * time.Hour)
		until = &expires
	case ActionBan3Days:
		expires := now.Add(72 * time.Hour)
		until = &expires
	case ActionBanPermanent:
		permanent = true
	case ActionUnban:
		clear = true
	default:
		return Invalid, domain.ModerationAccount{}, nil
	}
	if err := s.store.SetModerationBan(ctx, accountID, permanent, until, clear); errors.Is(err, store.ErrNotFound) {
		return NotFound, domain.ModerationAccount{}, nil
	} else if err != nil {
		return Invalid, domain.ModerationAccount{}, fmt.Errorf("moderate account %d: %w", accountID, err)
	}
	account, err := s.store.ModerationAccountByID(ctx, accountID)
	if errors.Is(err, store.ErrNotFound) {
		return NotFound, domain.ModerationAccount{}, nil
	}
	if err != nil {
		return Invalid, domain.ModerationAccount{}, fmt.Errorf("load moderated account: %w", err)
	}
	return OK, account, nil
}

func (s *Service) authorize(ctx context.Context, accountID int64) (Result, error) {
	role, err := s.store.AccountRole(ctx, accountID)
	if errors.Is(err, store.ErrNotFound) {
		return Forbidden, nil
	}
	if err != nil {
		return Invalid, fmt.Errorf("authorize moderator: %w", err)
	}
	if role != "admin" {
		return Forbidden, nil
	}
	return OK, nil
}
