package store

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

func TestValidPartyGroup(t *testing.T) {
	t.Parallel()

	group := domain.PartyGroup{
		LeaderAccountID: 10,
		Members: []domain.PartyGroupMember{
			{AccountID: 10, Position: 0},
			{AccountID: 11, Position: 1},
		},
	}
	if err := validPartyGroup(group); err != nil {
		t.Fatalf("validPartyGroup() error = %v", err)
	}
}

func TestValidPartyGroupRejectsDuplicatePosition(t *testing.T) {
	t.Parallel()

	group := domain.PartyGroup{
		LeaderAccountID: 10,
		Members: []domain.PartyGroupMember{
			{AccountID: 10, Position: 0},
			{AccountID: 11, Position: 0},
		},
	}
	if err := validPartyGroup(group); err == nil {
		t.Fatal("validPartyGroup() error = nil, want duplicate position error")
	}
}
