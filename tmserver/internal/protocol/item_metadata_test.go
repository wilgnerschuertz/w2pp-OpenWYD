package protocol

import "testing"

func TestEncodeItemMetadata(t *testing.T) {
	b := EncodeItemMetadata(ItemPlaceEquip, 4, 29)
	if len(b) != 8 || le.Uint16(b[0:2]) != ItemPlaceEquip || le.Uint16(b[2:4]) != 4 || b[4] != 29 {
		t.Fatalf("metadata = %v; want equip slot 4 modifier 29", b)
	}
}
