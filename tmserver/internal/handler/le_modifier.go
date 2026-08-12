package handler

import (
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

type leModifierKind uint8

const (
	leDamagePvP leModifierKind = iota
	leDefensePvP
	leDamagePvM
	leDefensePvM
)

type leModifier struct {
	Kind leModifierKind
	Pct  int
}

// encodeLeModifier gives each of the twenty outcomes a stable compact value.
// rank 1..5 maps to 2/4/6/8/10 percent; the choices are deliberately uniform.
func encodeLeModifier(kind leModifierKind, rank int) uint8 {
	if kind > leDefensePvM || rank < 1 || rank > 5 {
		return 0
	}
	return uint8(kind*8 + leModifierKind(rank))
}

func decodeLeModifier(it world.Item) (leModifier, bool) {
	kind, rank := leModifierKind(it.LeModifier/8), int(it.LeModifier%8)
	if it.LeModifier == 0 || kind > leDefensePvM || rank < 1 || rank > 5 {
		return leModifier{}, false
	}
	return leModifier{Kind: kind, Pct: rank * 2}, true
}

func leModifierWire(it world.Item) []protocol.ItemModifier {
	modifier, ok := decodeLeModifier(it)
	if !ok {
		return nil
	}
	key := protocol.ItemModifierDamagePvP + uint16(modifier.Kind)
	return []protocol.ItemModifier{{Key: key, Mode: protocol.ItemModifierPercent, Value: int64(modifier.Pct)}}
}

func addLeModifier(it *world.Item, roll func(int) int) bool {
	if it == nil || roll == nil {
		return false
	}
	it.LeModifier = encodeLeModifier(leModifierKind(roll(4)), roll(5)+1)
	return it.LeModifier != 0
}

func leModifierPct(e *world.Entity, kind leModifierKind) int {
	if e == nil {
		return 0
	}
	total := 0
	for _, it := range e.Equip {
		if mod, ok := decodeLeModifier(it); ok && mod.Kind == kind {
			total += mod.Pct
		}
	}
	return total
}

func applyLeCombatModifiers(attacker, target *world.Entity, damage int) int {
	if damage <= 0 || attacker == nil || target == nil {
		return damage
	}
	pvp := world.IsPlayer(target.ID)
	attackKind, defenseKind := leDamagePvM, leDefensePvM
	if pvp {
		attackKind, defenseKind = leDamagePvP, leDefensePvP
	}
	damage = damage * (100 + leModifierPct(attacker, attackKind)) / 100
	damage = damage * (100 - leModifierPct(target, defenseKind)) / 100
	if damage < 1 {
		return 1
	}
	return damage
}

// emeraldPiercingPct is the passive penetration from Emerald base gems. It
// follows the same two-percent-per-equipped-gem scale used by Coral and Diamond.
func emeraldPiercingPct(e *world.Entity) int32 {
	if e == nil {
		return 0
	}
	var bonus int32
	for slot, it := range e.Equip {
		if itemGem(it) == 1 {
			bonus += gemPercentForSlot(slot)
		}
	}
	return bonus
}

func (d *Dispatcher) effectiveACAfterEmerald(attacker, target *world.Entity) int32 {
	defense := effectiveAC(target)
	piercing := emeraldPiercingPct(attacker)
	if piercing <= 0 {
		return defense
	}
	defense = defense * (100 - piercing) / 100
	if defense < 0 {
		return 0
	}
	return defense
}
