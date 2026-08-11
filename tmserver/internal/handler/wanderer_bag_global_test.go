package handler

import (
	"testing"
	"time"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestGrantUniversalWandererBagsUnlocksAllCarrySlots(t *testing.T) {
	var carry [world.MaxCarry]world.Item
	grantUniversalWandererBags(&carry)

	for _, slot := range []int{wandererBagSlot1, wandererBagSlot2} {
		if got := carry[slot]; got.Index != itemWandererBag || got.ExpiresAt != universalWandererBagExpiry {
			t.Fatalf("marker slot %d = %+v, want universal Wanderer Bag", slot, got)
		}
	}
	if got := carryLimit(carry[:]); got != maxUnlockedCarry {
		t.Fatalf("carry limit = %d, want %d", got, maxUnlockedCarry)
	}
	if expires := time.Unix(universalWandererBagExpiry, 0).UTC(); expires.Year() != 2300 || expires.Month() != time.January || expires.Day() != 1 {
		t.Fatalf("expiry = %s, want 2300-01-01", expires)
	}
}
