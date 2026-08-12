package handler

import (
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// itemExpirySweepPeriod spreads expiration work over one minute. Expiry is
// wall-clock authoritative, so a timed item can never remain effective after
// its timestamp; this cadence only bounds the UI/persistence reconciliation.
const itemExpirySweepPeriod = 60

// expiredItemSlots clears passed timed items and returns their changed slots.
func expiredItemSlots(items []world.Item, now int64) []int {
	changed := make([]int, 0)
	for slot := range items {
		if items[slot].ExpiresAt == 0 || now < items[slot].ExpiresAt {
			continue
		}
		items[slot] = world.Item{}
		changed = append(changed, slot)
	}
	return changed
}

// sweepExpiredItems removes timed items while the character remains online.
// The client receives only the authoritative server slots; it never evaluates
// the expiry timestamp itself.
func (d *Dispatcher) sweepExpiredItems(w *world.World) {
	phase := d.tickCount % itemExpirySweepPeriod
	now := d.now().Unix()
	w.ForEachPlayer(func(s *world.Session, e *world.Entity) {
		if s.Conn%itemExpirySweepPeriod != phase {
			return
		}
		carryChanged := expiredItemSlots(e.Carry[:], now)
		equipChanged := expiredItemSlots(e.Equip[:], now)
		for _, slot := range carryChanged {
			d.sendSlot(w, s, world.ItemPlaceCarry, slot, e.Carry[slot])
		}
		if len(equipChanged) > 0 {
			for _, slot := range equipChanged {
				d.sendSlot(w, s, world.ItemPlaceEquip, slot, e.Equip[slot])
			}
			d.refreshEquip(w, s, e)
			if e.Equip[mountEquipSlot].Empty() {
				d.refreshBabyMountSummon(w, s, e)
			}
		}
		if len(carryChanged) > 0 || len(equipChanged) > 0 {
			w.SaveCharacterAsync(s)
		}

		cargo := w.Cargo(s.AccountID)
		if cargo == nil {
			return
		}
		if changed := expiredItemSlots(cargo.Items[:], now); len(changed) > 0 {
			w.SaveCargoAsync(s)
		}
	})
}
