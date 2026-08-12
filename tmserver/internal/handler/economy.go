package handler

import "github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"

// balanceGold returns the authoritative carried balance. Pre-migration entities
// may only have Coin populated, so retain it as a one-time compatibility seed.
func balanceGold(e *world.Entity) int64 {
	if e.Gold == 0 && e.Coin > 0 {
		e.Gold = int64(e.Coin)
	}
	return e.Gold
}

func syncGoldMirror(e *world.Entity) {
	e.Coin = legacyGold(e.Gold)
}

func spendGold(e *world.Entity, amount int64) bool {
	if amount < 0 || balanceGold(e) < amount {
		return false
	}
	e.Gold -= amount
	syncGoldMirror(e)
	return true
}

func creditGold(e *world.Entity, amount int64) bool {
	if amount < 0 || balanceGold(e)+amount > maxExtendedGold {
		return false
	}
	e.Gold += amount
	syncGoldMirror(e)
	return true
}
