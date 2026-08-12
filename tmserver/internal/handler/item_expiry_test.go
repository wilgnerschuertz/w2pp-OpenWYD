package handler

import (
	"reflect"
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestExpiredItemSlotsClearsOnlyPassedExpiry(t *testing.T) {
	items := []world.Item{
		{Index: 1},
		{Index: 2, ExpiresAt: 99},
		{Index: 3, ExpiresAt: 100},
		{Index: 4, ExpiresAt: 101},
	}
	if got, want := expiredItemSlots(items, 100), []int{1, 2}; !reflect.DeepEqual(got, want) {
		t.Fatalf("expired slots = %v, want %v", got, want)
	}
	if items[0].Empty() || !items[1].Empty() || !items[2].Empty() || items[3].Empty() {
		t.Fatalf("unexpected expiry result: %+v", items)
	}
}
