package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestLeModifierEncoding(t *testing.T) {
	it := world.Item{Index: 950}
	if !addLeModifier(&it, func(n int) int { return n - 1 }) {
		t.Fatal("modifier was not assigned")
	}
	mod, ok := decodeLeModifier(it)
	if !ok || mod.Kind != leDefensePvM || mod.Pct != 10 {
		t.Fatalf("modifier = %#v ok=%v, want defense PvM 10%%", mod, ok)
	}
}

func TestLeCombatModifiers(t *testing.T) {
	attacker := &world.Entity{ID: 1}
	target := &world.Entity{ID: 2}
	attacker.Equip[1] = world.Item{LeModifier: encodeLeModifier(leDamagePvP, 5)}
	target.Equip[1] = world.Item{LeModifier: encodeLeModifier(leDefensePvP, 5)}
	if got := applyLeCombatModifiers(attacker, target, 1_000); got != 990 {
		t.Fatalf("pvp modified damage = %d, want 990", got)
	}
	target.ID = world.MaxUser
	attacker.Equip[2] = world.Item{LeModifier: encodeLeModifier(leDamagePvM, 5)}
	if got := applyLeCombatModifiers(attacker, target, 1_000); got != 1_100 {
		t.Fatalf("pvm modified damage = %d, want 1100", got)
	}
}

func TestLeModifierPreservesLegacyEffects(t *testing.T) {
	legacy := [3]world.Effect{{Effect: 3, Value: 30}, {Effect: 54, Value: 18}, {Effect: 43, Value: 250}}
	it := world.Item{Effects: legacy}
	if !addLeModifier(&it, func(n int) int { return n - 1 }) {
		t.Fatal("modifier was not assigned")
	}
	if it.Effects != legacy {
		t.Fatalf("effects = %#v; want legacy effects preserved", it.Effects)
	}
}
