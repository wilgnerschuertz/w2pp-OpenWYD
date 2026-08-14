package handler

import (
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/refine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

const fairyEquipSlot = 13

func (d *Dispatcher) expBonus(e *world.Entity) int32 {
	return e.AffExpBonus + e.EquipExpBonus
}

func (d *Dispatcher) equipExpBonus(e *world.Entity) int32 {
	var bonus int32
	bonus += fairyExpBonus(e.Equip[fairyEquipSlot].Index)
	for slot := range e.Equip {
		it := e.Equip[slot]
		if it.Empty() {
			continue
		}
		if d.itemGrades[int(it.Index)] == 7 {
			bonus += 2
		}
		if itemGem(it) == 2 {
			bonus += gemPercent(it, slot)
		}
	}
	return bonus
}

// equipDropBonus is the passive Drop bonus of the Diamond base gem.  Like the
// existing Coral EXP bonus, every eligible equipped gem contributes two percent
// and the result is evaluated by the server at the moment a configured rule is
// rolled.  It never trusts a client-side tooltip or drop packet.
func equipDropBonus(e *world.Entity) int32 {
	if e == nil {
		return 0
	}
	var bonus int32
	for slot, it := range e.Equip {
		if itemGem(it) == 0 {
			bonus += gemPercent(it, slot)
		}
	}
	return bonus
}

// gemPercent is the server-owned base-gem policy. Coral and Diamond grant
// eight percent; Emerald and Garnet grant two percent. The slot is retained in
// the signature so future weapon-specific tiers do not require another API.
func gemPercent(it world.Item, _ int) int32 {
	switch itemGem(it) {
	case 0, 2: // Diamond Drop, Coral EXP
		return 8
	case 1, 3: // Emerald piercing, Garnet absorption
		return 2
	default:
		return 0
	}
}

func modifiedDropChanceBPS(base int32, bonusPct int32) int32 {
	if base == 0 || bonusPct <= 0 {
		return base
	}
	chance := int64(base) * int64(100+bonusPct) / 100
	if chance > 10_000 {
		chance = 10_000
	}
	return int32(chance)
}

func fairyExpBonus(idx int16) int32 {
	switch idx {
	case 3900:
		return 16
	case 3902, 3905, 3908:
		return 32
	case 3903, 3906, 3911, 3912, 3913:
		return 16
	case 3904, 3907:
		return 32
	default:
		return 0
	}
}

// itemGem is BASE_GetItemGem: the gem index of a +10..+15 item, -1 below +10.
func itemGem(it world.Item) int { return refine.Gem(it) }
