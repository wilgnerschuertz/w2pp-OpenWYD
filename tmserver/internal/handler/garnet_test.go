package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/refine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func garnetItem(slot int, level int) world.Item {
	it := world.Item{Index: int16(100 + slot), Effects: [3]world.Effect{{Effect: efSanc}}}
	refine.Set(&it, level, 3)
	return it
}

func TestGarnetDamageAbsorbPercentByEquipmentKind(t *testing.T) {
	e := &world.Entity{}
	e.Equip[1] = garnetItem(1, 15)
	e.Equip[weaponSlotR] = garnetItem(weaponSlotR, 15)
	if got := garnetDamageAbsorbPct(e); got != 4 {
		t.Fatalf("Garnet absorption = %d%%, want 2%% per equipped gem", got)
	}
}

func TestGarnetDamageAbsorbKeepsMinimumHit(t *testing.T) {
	e := &world.Entity{}
	e.Equip[1] = garnetItem(1, 15)
	if got := applyGarnetDamageAbsorb(e, 100); got != 98 {
		t.Fatalf("absorbed damage = %d, want 98", got)
	}
}

func TestEmeraldPiercingReducesTargetDefense(t *testing.T) {
	d := New(Config{})
	attacker := &world.Entity{}
	target := &world.Entity{AC: 1_000}
	attacker.Equip[1] = world.Item{Index: 1, Effects: [3]world.Effect{{Effect: efSanc, Value: 231}}}
	attacker.Equip[2] = world.Item{Index: 2, Effects: [3]world.Effect{{Effect: efSanc, Value: 235}}}
	attacker.Equip[weaponSlotR] = world.Item{Index: 3, Effects: [3]world.Effect{{Effect: efSanc, Value: 239}}}
	if got := d.effectiveACAfterEmerald(attacker, target); got != 940 {
		t.Fatalf("emerald-adjusted AC = %d, want 940", got)
	}
}
