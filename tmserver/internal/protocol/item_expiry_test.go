package protocol

import "testing"

func TestEncodeItemExpiry(t *testing.T) {
	b := EncodeItemExpiry(ItemPlaceEquip, 13, 1_800_000_000)
	if len(b) != 12 || le.Uint16(b[0:2]) != ItemPlaceEquip || le.Uint16(b[2:4]) != 13 || int64(le.Uint64(b[4:12])) != 1_800_000_000 {
		t.Fatalf("item expiry = %v, want equip/13/1800000000", b)
	}
}
