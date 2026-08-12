package handler

import (
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// maxTradeSlot is the absolute upper bound for normal player carry slots. The
// per-character active limit may be lower when Bolsa do Andarilho is inactive.
const maxTradeSlot = maxUnlockedCarry

// trade handles _MSG_Trade (0x0383): validate the offer and confirm; when BOTH
// sides have confirmed a matching trade, perform the atomic swap. Any validation
// failure cancels the trade on both sides (anti-dup). The offer is checked by
// memcmp against the real inventory (anti item-swap during confirm).
func (d *Dispatcher) trade(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || e.HP == 0 || s.Mode != world.UserPlay {
		w.AddCrackError(s, 5, 18)
		d.removeTrade(w, s)
		return
	}
	var body protocol.MsgTradeBody
	if err := body.Decode(payload); err != nil {
		d.removeTrade(w, s)
		return
	}
	opp := int(body.OpponentID)
	other := w.Session(opp)
	if opp <= 0 || opp >= world.MaxUser || other == nil || other.Mode != world.UserPlay {
		d.removeTrade(w, s)
		return
	}
	if body.TradeMoney < 0 || int64(body.TradeMoney) > balanceGold(e) {
		d.removeTrade(w, s)
		return
	}

	var slots []int
	for i := 0; i < protocol.MaxTrade; i++ {
		if body.Item[i].Index == 0 {
			continue
		}
		pos := int(body.InvenPos[i])
		if pos < 0 || pos >= maxTradeSlot || !carrySlotAccessible(e, pos) || !sameItem(body.Item[i], e.Carry[pos]) {
			d.removeTrade(w, s) // bounds or item changed during confirm
			return
		}
		slots = append(slots, pos)
	}

	s.Trade.Active = true
	s.Trade.OpponentID = opp
	s.Trade.Money = body.TradeMoney
	s.Trade.Slots = slots
	s.Trade.Confirmed = body.MyCheck != 0

	if s.Trade.Confirmed && other.Trade.Active && other.Trade.OpponentID == s.Conn && other.Trade.Confirmed {
		d.executeSwap(w, s, other)
		return
	}
	// MSG_Trade is also the request/update packet. Relay it to the opponent so an
	// initial request opens their confirmation dialog and later offers update their
	// trade window. The recipient must see the sender's connection ID.
	update := body
	update.OpponentID = uint16(s.Conn)
	w.Send(other, protocol.MsgTrade, update.Encode())
}

// executeSwap transfers both offers atomically (validate-all-then-apply-all):
// items are taken from both sides, room is checked, then handed over with money.
// Any shortfall rolls back and cancels the trade.
func (d *Dispatcher) executeSwap(w *world.World, a, b *world.Session) {
	ea, eb := w.Entity(a.Conn), w.Entity(b.Conn)
	if ea == nil || eb == nil {
		d.removeTrade(w, a)
		return
	}
	if !tradeSlotsAccessible(ea, a.Trade.Slots) || !tradeSlotsAccessible(eb, b.Trade.Slots) {
		d.removeTrade(w, a)
		return
	}

	aItems := takeItems(ea, a.Trade.Slots)
	bItems := takeItems(eb, b.Trade.Slots)
	if freeCarry(eb) < len(aItems) || freeCarry(ea) < len(bItems) {
		putBack(ea, a.Trade.Slots, aItems) // not enough room → rollback
		putBack(eb, b.Trade.Slots, bItems)
		d.removeTrade(w, a)
		return
	}
	for _, it := range aItems {
		if dst := firstEmptyAccessibleCarry(eb); dst >= 0 {
			eb.Carry[dst] = it
		}
	}
	for _, it := range bItems {
		if dst := firstEmptyAccessibleCarry(ea); dst >= 0 {
			ea.Carry[dst] = it
		}
	}
	// The legacy trade message still limits a single offer to int32, but the
	// settlement itself uses the authoritative balances and retains all overflow.
	creditGold(ea, int64(b.Trade.Money))
	spendGold(ea, int64(a.Trade.Money))
	creditGold(eb, int64(a.Trade.Money))
	spendGold(eb, int64(b.Trade.Money))

	a.Trade = world.TradeState{}
	b.Trade = world.TradeState{}
	// Do not confirm the visual exchange until both character projections commit
	// together. If PostgreSQL rejects it, closing both sessions reloads the last
	// durable state and avoids a partial trade surviving in memory.
	w.CommitCharactersThen(a, b, func(w *world.World, err error) {
		if err != nil {
			d.log.Warn("trade commit failed", "left", a.Conn, "right", b.Conn, "err", err)
			w.Close(a)
			w.Close(b)
			return
		}
		d.sendCarry(w, a, ea)
		d.sendCarry(w, b, eb)
		w.Send(a, protocol.MsgQuitTrade, nil)
		w.Send(b, protocol.MsgQuitTrade, nil)
	})
}

// quitTrade handles _MSG_QuitTrade (0x0384): cancel the trade.
func (d *Dispatcher) quitTrade(w *world.World, s *world.Session, _ protocol.Header, _ []byte) {
	if e := w.Entity(s.Conn); e == nil || e.HP <= 0 || s.Mode != world.UserPlay {
		w.AddCrackError(s, 10, 17)
	}
	d.removeTrade(w, s)
}

// removeTrade cancels any active trade on s and its opponent, notifying both.
// It is also the anti-dup hook called when a player drops/uses/attacks mid-trade.
func (d *Dispatcher) removeTrade(w *world.World, s *world.Session) {
	// RemoveTrade in the original also closes an open personal shop (Server.cpp:8124);
	// this is what makes walking/buying/item-ops/quit-trade tear the stall down.
	d.closeAutoTrade(w, s)
	if !s.Trade.Active {
		return
	}
	opp := s.Trade.OpponentID
	s.Trade = world.TradeState{}
	w.Send(s, protocol.MsgQuitTrade, nil)
	if other := w.Session(opp); other != nil && other.Trade.OpponentID == s.Conn {
		other.Trade = world.TradeState{}
		w.Send(other, protocol.MsgQuitTrade, nil)
	}
}

// sameItem reports whether a wire item equals the inventory item (the memcmp
// used to detect an item swapped in during confirmation).
func sameItem(wi protocol.WireItem, it world.Item) bool {
	if wi.Index != it.Index {
		return false
	}
	for i := 0; i < 3; i++ {
		if wi.Effects[i].Effect != it.Effects[i].Effect || wi.Effects[i].Value != it.Effects[i].Value {
			return false
		}
	}
	return true
}

func freeCarry(e *world.Entity) int {
	return freeAccessibleCarry(e)
}

func tradeSlotsAccessible(e *world.Entity, slots []int) bool {
	for _, sl := range slots {
		if sl < 0 || sl >= maxTradeSlot || !carrySlotAccessible(e, sl) || e.Carry[sl].Empty() {
			return false
		}
	}
	return true
}

// takeItems removes the items at the given carry slots, returning them aligned to
// slots (so putBack can restore them on rollback).
func takeItems(e *world.Entity, slots []int) []world.Item {
	out := make([]world.Item, len(slots))
	for i, sl := range slots {
		if sl >= 0 && sl < world.MaxCarry {
			out[i] = e.Carry[sl]
			e.Carry[sl] = world.Item{}
		}
	}
	return out
}

func putBack(e *world.Entity, slots []int, items []world.Item) {
	for i, sl := range slots {
		if sl >= 0 && sl < world.MaxCarry {
			e.Carry[sl] = items[i]
		}
	}
}
