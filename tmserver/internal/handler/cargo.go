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
		w.Send(s, protocol.MsgSendItem, protocol.EncodeSendItemBody(world.ItemPlaceCargo, slot, itemToSel(cargo.Items[slot])))
	}
	d.log.Info("cargo opened", "conn", s.Conn, "account", s.AccountID, "coin", cargo.Coin)
}

// deposit handles _MSG_Deposit (0x0388): move gold from the character into the
// account-shared cargo. Mirror of withdraw. The two coin pools are distinct
// (character e.Coin vs account cargo.Coin); both keep the 2G ceiling.
func (d *Dispatcher) deposit(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || e.HP <= 0 || s.Mode != world.UserPlay {
		w.AddCrackError(s, 10, 1)
		return
	}
	cargo := w.Cargo(s.AccountID)
	if cargo == nil {
		return // no vault loaded for this account
	}
	if e.Gold == 0 && e.Coin > 0 {
		e.Gold = int64(e.Coin)
	}
	if cargo.Gold == 0 && cargo.Coin > 0 {
		cargo.Gold = int64(cargo.Coin)
	}
	coin, ok := protocol.StandardParm(payload)
	if !ok || coin <= 0 || int64(coin) > e.Gold {
		return
	}
	if cargo.Gold+int64(coin) > maxExtendedGold {
		d.notify(w, s, NoticeCargoFull)
		return
	}
	e.Gold -= int64(coin)
	cargo.Gold += int64(coin)
	e.Coin = legacyGold(e.Gold)
	cargo.Coin = legacyGold(cargo.Gold)
	d.log.Info("cargo deposit", "conn", s.Conn, "account", s.AccountID, "gold", coin, "cargo_gold", cargo.Gold)
	d.echoCargoCoin(w, s, e, cargo.Coin, protocol.MsgDeposit, payload)
}

// withdraw handles _MSG_Withdraw (0x0387): move gold from the account-shared
// cargo back into the character. Mirror of deposit.
func (d *Dispatcher) withdraw(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || e.HP <= 0 || s.Mode != world.UserPlay {
		w.AddCrackError(s, 10, 2)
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
	coin, ok := protocol.StandardParm(payload)
	if !ok || coin <= 0 || int64(coin) > cargo.Gold {
		return
	}
	if e.Gold+int64(coin) > maxExtendedGold {
		d.notify(w, s, NoticeCargoFull)
		return
	}
	e.Gold += int64(coin)
	cargo.Gold -= int64(coin)
	e.Coin = legacyGold(e.Gold)
	cargo.Coin = legacyGold(cargo.Gold)
	d.log.Info("cargo withdraw", "conn", s.Conn, "account", s.AccountID, "gold", coin, "cargo_gold", cargo.Gold)
	d.echoCargoCoin(w, s, e, cargo.Coin, protocol.MsgWithdraw, payload)
}

// echoCargoCoin acks a deposit/withdraw: it echoes the original message (scene
// id) and refreshes both gold displays — the character gold (MSG_UpdateEtc, full
// SendEtc so it doesn't zero the client's ScoreBonus/Exp) and the account cargo
// gold (MSG_UpdateCargoCoin).
func (d *Dispatcher) echoCargoCoin(w *world.World, s *world.Session, e *world.Entity, cargoCoin int32, echo protocol.Type, payload []byte) {
	w.SendTo(s, protocol.Header{Type: echo, ID: protocol.IDScene}, payload)
	w.Send(s, protocol.MsgUpdateCargoCoin, protocol.EncodeUpdateCargoCoin(cargoCoin))
	d.sendEtc(w, s, e)
}
