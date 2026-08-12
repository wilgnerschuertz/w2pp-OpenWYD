package handler

import (
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// maxCoin remains the compatibility cap of the legacy 32-bit packets.
const maxCoin = 2_000_000_000

func legacyGold(gold int64) int32 {
	if gold > maxCoin {
		return maxCoin
	}
	return int32(gold)
}

// openCargo shows the account warehouse to the client: the cargo gold plus every
// occupied vault slot. Triggered by clicking the cargo-guard NPC (Merchant==2).
func (d *Dispatcher) openCargo(w *world.World, s *world.Session) {
	cargo := w.Cargo(s.AccountID)
	if cargo == nil {
		return
	}
	w.Send(s, protocol.MsgUpdateCargoCoin, protocol.EncodeUpdateCargoCoin(cargo.Coin))
	d.sendEtc(w, s, w.Entity(s.Conn))
	for slot := range cargo.Items {
		if cargo.Items[slot].Empty() {
			continue
		}
		d.sendSlot(w, s, world.ItemPlaceCargo, slot, cargo.Items[slot])
	}
	d.log.Info("cargo opened", "conn", s.Conn, "account", s.AccountID, "coin", cargo.Coin)
}

// deposit handles _MSG_Deposit (0x0388): move gold from the character into the
// account-shared cargo. Mirror of withdraw. The two coin pools are distinct
// (character e.Coin vs account cargo.Coin); both keep the 2G ceiling.
func (d *Dispatcher) deposit(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	coin, ok := protocol.StandardParm(payload)
	if !ok {
		return
	}
	d.moveCargoGold(w, s, int64(coin), true, protocol.MsgDeposit, payload)
}

// extendedCargoGold accepts a maintained-client 64-bit transfer. Header.ID is
// zero for deposit and one for withdrawal; the server validates both balances.
func (d *Dispatcher) extendedCargoGold(w *world.World, s *world.Session, h protocol.Header, payload []byte) {
	amount, ok := protocol.ExtendedCargoGoldAmount(payload)
	if !ok {
		return
	}
	d.moveCargoGold(w, s, amount, h.ID == 0, protocol.MsgExtendedCargoGold, nil)
}

// withdraw handles _MSG_Withdraw (0x0387): move gold from the account-shared
// cargo back into the character. Mirror of deposit.
func (d *Dispatcher) withdraw(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	coin, ok := protocol.StandardParm(payload)
	if !ok {
		return
	}
	d.moveCargoGold(w, s, int64(coin), false, protocol.MsgWithdraw, payload)
}

func (d *Dispatcher) moveCargoGold(w *world.World, s *world.Session, amount int64, depositing bool, echo protocol.Type, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || e.HP <= 0 || s.Mode != world.UserPlay {
		w.AddCrackError(s, 10, 1)
		return
	}
	cargo := w.Cargo(s.AccountID)
	if cargo == nil {
		return
	}
	if e.Gold == 0 && e.Coin > 0 {
		e.Gold = int64(e.Coin)
	}
	if cargo.Gold == 0 && cargo.Coin > 0 {
		cargo.Gold = int64(cargo.Coin)
	}
	if amount <= 0 {
		return
	}
	// Legacy 32-bit cargo packets retain the original 2G ceiling. The
	// maintained client uses MsgExtendedCargoGold and is allowed to use the
	// authoritative 999B balance.
	limit := int64(maxCoin)
	if echo == protocol.MsgExtendedCargoGold {
		limit = maxExtendedGold
	}
	if depositing {
		if amount > e.Gold || cargo.Gold+amount > limit {
			if cargo.Gold+amount > limit {
				d.notify(w, s, NoticeCargoFull)
			}
			return
		}
		e.Gold -= amount
		cargo.Gold += amount
	} else {
		if amount > cargo.Gold || e.Gold+amount > limit {
			if e.Gold+amount > limit {
				d.notify(w, s, NoticeCargoFull)
			}
			return
		}
		e.Gold += amount
		cargo.Gold -= amount
	}
	e.Coin = legacyGold(e.Gold)
	cargo.Coin = legacyGold(cargo.Gold)
	d.log.Info("cargo transfer", "conn", s.Conn, "account", s.AccountID, "deposit", depositing, "gold", amount, "cargo_gold", cargo.Gold)
	d.echoCargoCoin(w, s, e, cargo.Coin, echo, payload)
	w.SaveCharacterAsync(s)
	w.SaveCargoAsync(s)
}

// echoCargoCoin acks a deposit/withdraw: it echoes the original message (scene
// id) and refreshes both gold displays — the character gold (MSG_UpdateEtc, full
// SendEtc so it doesn't zero the client's ScoreBonus/Exp) and the account cargo
// gold (MSG_UpdateCargoCoin).
func (d *Dispatcher) echoCargoCoin(w *world.World, s *world.Session, e *world.Entity, cargoCoin int32, echo protocol.Type, payload []byte) {
	if echo != protocol.MsgExtendedCargoGold {
		w.SendTo(s, protocol.Header{Type: echo, ID: protocol.IDScene}, payload)
	}
	w.Send(s, protocol.MsgUpdateCargoCoin, protocol.EncodeUpdateCargoCoin(cargoCoin))
	d.sendEtc(w, s, e)
}
