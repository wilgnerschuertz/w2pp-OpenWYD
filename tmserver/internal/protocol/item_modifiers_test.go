package protocol

import "testing"

func TestEncodeItemModifiers(t *testing.T) {
	b := EncodeItemModifiers(ItemPlaceEquip, 3, []ItemModifier{{Key: ItemModifierDamagePvP, Mode: ItemModifierPercent, Value: 65_000}})
	if len(b) != 18 || le.Uint16(b[4:6]) != 1 || le.Uint16(b[6:8]) != ItemModifierDamagePvP || b[8] != ItemModifierPercent || int64(le.Uint64(b[10:18])) != 65_000 {
		t.Fatalf("item modifiers = %v; want one 65000%% damage PvP modifier", b)
	}
}
