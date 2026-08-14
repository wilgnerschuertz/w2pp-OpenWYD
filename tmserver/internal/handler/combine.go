package handler

import (
	"encoding/binary"
	"fmt"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/combine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/refine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// Combine result codes for _MSG_CombineComplete.Parm (game-rules.md §3.1).
const (
	combineInvalid = 0 // recipe did not match (inputs NOT consumed)
	combineSuccess = 1
	combineFailed  = 2
)

// Magic constants of the base Anct combine (game-rules.md §3.1/§7).
const (
	jewelBase  = 2441 // joia = Item[1].sIndex - 2441 (0..3)
	resultSanc = 7    // BASE_SetItemSanc(result, 7, 0)
)

// CombineFamily parametrizes one combine system (Anct/Ehre/Tiny/…). The ~9
// variants differ ONLY in Rate (GetMatchCombine<X>) and Apply (the result), so
// one engine handles them all (consolidation, guidelines §19.3).
type CombineFamily struct {
	Name            string
	Rate            func(items []world.Item) int                     // 0 = no match; unit follows TenthsRate.
	TenthsRate      bool                                             // true when Rate is tenths of one percent.
	Cost            int64                                            // charged only after a valid recipe match.
	FailureInputs   func(items []world.Item) []int                   // nil consumes every input.
	ConsumeAmount   func(input int, item world.Item) int             // 0 = consume the complete input item.
	ResultInput     func(items []world.Item, roll func(int) int) int // source kept on success.
	ResultFromInput bool                                             // Apply receives selected input as items[0].
	Apply           func(items []world.Item) world.Item              // result item on success
	FailureApply    func(items []world.Item) world.Item              // optional result placed at ResultInput on failure
}

// combineItemTypes are the Item[]-based combine variants sharing the engine.
// MsgCombineItemOdin is NOT here — its recipes don't fit the generic
// CombineFamily{Rate,Apply} shape, so it gets its own dedicated handler
// (combine_odin.go) instead.
var combineItemTypes = []protocol.Type{
	protocol.MsgCombineItem, protocol.MsgCombineItemEhre, protocol.MsgCombineItemTiny,
	protocol.MsgCombineItemShany, protocol.MsgCombineItemAilyn, protocol.MsgCombineItemAgatha,
	protocol.MsgCombineItemLindy, protocol.MsgCombineItemAlquimia,
}

// defaultCombineFamily is the UNVERIFIED placeholder used until the recipe/rate
// tables (Common/Settings/CompRate.txt) and ItemList are loaded (Phase 5): every
// recipe is "no match" (Rate 0), so combines report invalid rather than guess.
func defaultCombineFamily(name string) CombineFamily {
	return CombineFamily{Name: name, Rate: func([]world.Item) int { return 0 }, Apply: anctApply}
}

// anctApply is the base Anct result fallback when no content catalog is mounted.
//
// Like combine.AnctResult, the sanc only lands if the base item already carries a
// sanc pair — BASE_SetItemSanc allocates nothing and returns FALSE otherwise
// (Basedef.cpp:2312). This resolves the old "which slot does sanc live in?"
// UNVERIFIED: it is whichever slot already holds EF_SANC or a [116,125] effect,
// scanning 0→1→2, never a fixed Effects[2].
func anctApply(items []world.Item) world.Item {
	result := items[0]
	if len(items) >= 2 {
		if joia := int(items[1].Index) - jewelBase; joia >= 0 && joia <= 3 {
			result.Index = int16(joia)
		}
	}
	refine.Set(&result, resultSanc, 0)
	return result
}

// resolveComboInputs validates a combine packet's claimed inputs against the
// live accessible carry slots (bounds + sameItem anti-cheat) — the skeleton every
// Item[]-based combine variant shares, generic and Odin alike. It returns the
// items and their carry slots still indexed by ORIGINAL combine-message
// position (zero Item/slot where the client left that position empty), plus
// the list of active positions in ascending order. ok is false once the
// caller has already sent a response (RemoveTrade or _NN_Wrong_Combination)
// and must return immediately without consuming anything.
func (d *Dispatcher) resolveComboInputs(w *world.World, s *world.Session, e *world.Entity, body protocol.MsgCombineItemBody) (items [protocol.MaxCombine]world.Item, slots [protocol.MaxCombine]int, active []int, ok bool) {
	active = make([]int, 0, protocol.MaxCombine)
	for i := 0; i < protocol.MaxCombine; i++ {
		if body.Item[i].Index == 0 {
			continue
		}
		pos := int(body.InvenPos[i])
		if !carrySlotAccessible(e, pos) {
			d.removeTrade(w, s) // out of range → RemoveTrade (anti-cheat)
			return items, slots, active, false
		}
		if !sameItem(body.Item[i], e.Carry[pos]) {
			w.Send(s, protocol.MsgCombineComplete, parmPayload(combineInvalid)) // changed/removed
			return items, slots, active, false
		}
		items[i] = e.Carry[pos]
		slots[i] = pos
		active = append(active, i)
	}
	return items, slots, active, true
}

// combineItem is the shared engine handler for the Item[]-based variants. It
// follows the original ORDER exactly: validate recipe FIRST (invalid ⇒ inputs
// kept), then consume inputs, then roll — so a failed roll still consumes the
// inputs (the intended WYD behaviour, game-rules.md §3.1).
func (d *Dispatcher) combineItem(w *world.World, s *world.Session, h protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || e.HP <= 0 || s.Mode != world.UserPlay {
		d.log.Warn("combine ignored outside play state", "conn", s.Conn, "entity", e != nil, "mode", s.Mode)
		return
	}
	if h.Type == protocol.MsgCombineItemAlquimia && e.Class != 3 {
		w.Send(s, protocol.MsgCombineComplete, parmPayload(combineInvalid))
		return
	}
	fam, ok := d.combineFamilies[h.Type]
	if !ok {
		return
	}
	var body protocol.MsgCombineItemBody
	if err := body.Decode(payload); err != nil {
		d.log.Warn("combine packet decode failed", "conn", s.Conn, "err", err, "length", len(payload))
		return
	}

	byPos, slotByPos, active, ok := d.resolveComboInputs(w, s, e, body)
	if !ok {
		return
	}
	items := make([]world.Item, len(active))
	slots := make([]int, len(active))
	for i, pos := range active {
		items[i] = byPos[pos]
		slots[i] = slotByPos[pos]
	}
	d.log.Info("combine inputs resolved", "conn", s.Conn, "family", fam.Name, "items", items, "slots", slots)

	rate := 0
	if len(items) > 0 {
		rate = fam.Rate(items)
	}
	// Development accounts still have to submit a valid recipe, but a fixed
	// chance keeps functional testing practical without changing the public
	// economy. Preserve the rate unit used by each protocol family.
	adminTestRoll := rate > 0 && s.AccessLevel >= world.AccessDeveloper
	if adminTestRoll {
		if fam.TenthsRate {
			rate = 500
		} else {
			rate = 50
		}
	}
	d.log.Info("combine rate evaluated", "conn", s.Conn, "family", fam.Name, "rate", rate, "tenths", fam.TenthsRate)
	if rate == 0 {
		if fam.Name != "ArchWeaponAdditional" {
			d.sendPanelText(w, s, "Composição incorreta. Os itens não foram consumidos.")
		}
		// _NN_Wrong_Combination — inputs are NOT consumed.
		if fam.Name == "ArchWeaponAdditional" {
			d.sendPanelText(w, s, "Composição incorreta")
		}
		w.Send(s, protocol.MsgCombineComplete, parmPayload(combineInvalid))
		return
	}

	if fam.Cost > 0 && !spendGold(e, fam.Cost) {
		d.sendPanelText(w, s, "Gold insuficiente. Os itens não foram consumidos.")
		w.Send(s, protocol.MsgCombineComplete, parmPayload(combineInvalid))
		return
	}

	// Most legacy families consume every input before the roll. Aylin is a
	// deliberate exception: a failed +10 attempt retains the two +9 items.
	failedInputs := make([]int, len(slots))
	for i := range failedInputs {
		failedInputs[i] = i
	}
	if fam.FailureInputs != nil {
		failedInputs = fam.FailureInputs(items)
	}
	consume := func(indices []int) {
		for _, i := range indices {
			if i < 0 || i >= len(slots) {
				continue
			}
			sl := slots[i]
			amount := 0
			if fam.ConsumeAmount != nil {
				amount = fam.ConsumeAmount(i, e.Carry[sl])
			}
			if amount > 0 && amount < refine.Amount(e.Carry[sl]) {
				refine.SetAmount(&e.Carry[sl], refine.Amount(e.Carry[sl])-amount)
			} else {
				e.Carry[sl] = world.Item{}
			}
			w.Send(s, protocol.MsgSendItem, protocol.EncodeSendItemBody(protocol.ItemPlaceCarry, sl, itemToSel(e.Carry[sl])))
		}
	}
	consume(failedInputs)

	var rawRoll, rollValue int
	var success bool
	if fam.TenthsRate {
		rollValue, success = combine.RollTenths(w.Rand(), rate)
		rawRoll = rollValue
	} else if adminTestRoll {
		// Administration is a testing mode: this unbiased 1..100 result makes
		// the stated 50% chance exact without changing the player economy.
		rollValue = w.Rand().Intn(100) + 1
		rawRoll = rollValue
		success = rollValue <= rate
	} else {
		rawRoll, rollValue, success = combine.RollDetailed(w.Rand(), rate)
	}
	if !success {
		d.log.Info("combine failed", "conn", s.Conn, "family", fam.Name, "rate", rate, "raw_roll", rawRoll, "roll", rollValue)
		d.sendPanelText(w, s, combineFailurePanelText(fam, adminTestRoll, rate, rawRoll, rollValue))
		if false { // superseded by combineFailurePanelText above
			d.sendPanelText(w, s, fmt.Sprintf("Falha na composição: %s de chance.", formatTenthsPercent(rate)))
		}
		if fam.Cost > 0 {
			d.sendEtc(w, s, e)
		}
		if fam.FailureApply != nil && len(slots) > 0 {
			ipos := slots[0]
			e.Carry[ipos] = fam.FailureApply(items)
			w.Send(s, protocol.MsgSendItem, protocol.EncodeSendItemBody(protocol.ItemPlaceCarry, ipos, itemToSel(e.Carry[ipos])))
		}
		w.Send(s, protocol.MsgCombineComplete, parmPayload(combineFailed))
		w.SaveCharacterAsync(s)
		return
	}

	// Successful Aylin attempts also consume both candidates. Keep the selected
	// source in memory first, then restore it in that source slot as +10.
	resultInput := 0
	if fam.ResultInput != nil {
		resultInput = fam.ResultInput(items, func(n int) int { return w.Rand().Intn(n) })
	}
	if resultInput < 0 || resultInput >= len(items) {
		resultInput = 0
	}
	for i := range slots {
		if containsInput(failedInputs, i) || i == resultInput {
			continue
		}
		sl := slots[i]
		e.Carry[sl] = world.Item{}
		w.Send(s, protocol.MsgSendItem, protocol.EncodeSendItemBody(protocol.ItemPlaceCarry, sl, itemToSel(e.Carry[sl])))
	}

	resultItems := append([]world.Item(nil), items...)
	if fam.ResultFromInput {
		resultItems[0] = items[resultInput]
	}
	ipos := slots[resultInput]
	e.Carry[ipos] = fam.Apply(resultItems)
	w.Send(s, protocol.MsgSendItem, protocol.EncodeSendItemBody(protocol.ItemPlaceCarry, ipos, itemToSel(e.Carry[ipos])))
	d.log.Info("combine succeeded", "conn", s.Conn, "family", fam.Name, "rate", rate, "result", e.Carry[ipos].Index)
	if fam.Name == "Anct" {
		d.broadcastAnctSuccess(w, e, e.Carry[ipos])
	}
	if fam.Name == "Aylin" {
		d.broadcastAylinSuccess(w, e, e.Carry[ipos])
	}
	if fam.Name == "BlessedRefinement" {
		d.broadcastBlessedRefinementSuccess(w, e, e.Carry[ipos])
	}
	if fam.Name == "ArchAdditional" {
		d.broadcastArchAdditionalSuccess(w, e, e.Carry[ipos])
	}
	if fam.Name == "ArchWeaponAdditional" {
		d.broadcastArchWeaponAdditionalSuccess(w, e, e.Carry[ipos])
	}
	d.sendPanelText(w, s, "Composição realizada com sucesso.")
	if fam.Cost > 0 {
		d.sendEtc(w, s, e)
	}
	w.Send(s, protocol.MsgCombineComplete, parmPayload(combineSuccess))
	w.SaveCharacterAsync(s)
}

func containsInput(inputs []int, want int) bool {
	for _, input := range inputs {
		if input == want {
			return true
		}
	}
	return false
}

func (d *Dispatcher) broadcastAylinSuccess(w *world.World, player *world.Entity, item world.Item) {
	if player == nil {
		return
	}
	itemName := d.itemNames[int(item.Index)]
	if itemName == "" {
		itemName = fmt.Sprintf("item %d", item.Index)
	}
	text := fmt.Sprintf("O Jogador %s passou o item %s +10", player.Name, itemName)
	var payload [128]byte
	copy(payload[:], protocol.EncodeClientText(text))
	w.ForEachPlaying(-1, func(target *world.Session, _ *world.Entity) {
		w.SendTo(target, protocol.Header{Type: protocol.MsgMessagePanel, ID: 0}, payload[:])
	})
}

func (d *Dispatcher) broadcastAnctSuccess(w *world.World, player *world.Entity, item world.Item) {
	if player == nil {
		return
	}
	itemName := d.itemNames[int(item.Index)]
	if itemName == "" {
		itemName = fmt.Sprintf("item %d", item.Index)
	}
	text := fmt.Sprintf("O Jogador %s passou item %s Anct", player.Name, itemName)
	var payload [128]byte
	copy(payload[:], protocol.EncodeClientText(text))
	w.ForEachPlaying(-1, func(target *world.Session, _ *world.Entity) {
		w.SendTo(target, protocol.Header{Type: protocol.MsgMessagePanel, ID: 0}, payload[:])
	})
}

func (d *Dispatcher) broadcastBlessedRefinementSuccess(w *world.World, player *world.Entity, item world.Item) {
	if player == nil {
		return
	}
	itemName := d.itemNames[int(item.Index)]
	if itemName == "" {
		itemName = fmt.Sprintf("item %d", item.Index)
	}
	text := fmt.Sprintf("O Jogador %s refinou o item %s para +%d", player.Name, itemName, refine.Level(item))
	var payload [128]byte
	copy(payload[:], protocol.EncodeClientText(text))
	w.ForEachPlaying(-1, func(target *world.Session, _ *world.Entity) {
		w.SendTo(target, protocol.Header{Type: protocol.MsgMessagePanel, ID: 0}, payload[:])
	})
}

// broadcastArchWeaponAdditionalSuccess announces a completed additional transfer
// only after the destination item has been written back to the player's carry.
func (d *Dispatcher) broadcastArchWeaponAdditionalSuccess(w *world.World, player *world.Entity, item world.Item) {
	if player == nil {
		return
	}
	itemName := d.itemNames[int(item.Index)]
	if itemName == "" {
		itemName = fmt.Sprintf("item %d", item.Index)
	}
	text := fmt.Sprintf("O Jogador %s passou adicional para a arma %s", player.Name, itemName)
	var payload [128]byte
	copy(payload[:], protocol.EncodeClientText(text))
	w.ForEachPlaying(-1, func(target *world.Session, _ *world.Entity) {
		w.SendTo(target, protocol.Header{Type: protocol.MsgMessagePanel, ID: 0}, payload[:])
	})
}

// broadcastArchAdditionalSuccess announces a completed set-Arch additional
// transfer only after the destination armour has been stored in the inventory.
func (d *Dispatcher) broadcastArchAdditionalSuccess(w *world.World, player *world.Entity, item world.Item) {
	if player == nil {
		return
	}
	itemName := d.itemNames[int(item.Index)]
	if itemName == "" {
		itemName = fmt.Sprintf("item %d", item.Index)
	}
	text := fmt.Sprintf("O Jogador %s passou adicional para o set %s", player.Name, itemName)
	var payload [128]byte
	copy(payload[:], protocol.EncodeClientText(text))
	w.ForEachPlaying(-1, func(target *world.Session, _ *world.Entity) {
		w.SendTo(target, protocol.Header{Type: protocol.MsgMessagePanel, ID: 0}, payload[:])
	})
}

func formatTenthsPercent(rate int) string {
	if rate < 0 {
		rate = 0
	}
	if rate > 1000 {
		rate = 1000
	}
	if rate%10 == 0 {
		return fmt.Sprintf("%d%%", rate/10)
	}
	return fmt.Sprintf("%d,%d%%", rate/10, rate%10)
}

func combineFailurePanelText(fam CombineFamily, adminTestRoll bool, rate, rawRoll, rollValue int) string {
	if fam.TenthsRate {
		return fmt.Sprintf(
			"Falha na composição. Resultado: %s | Necessário: abaixo de %s",
			formatTenthsPercent(rollValue), formatTenthsPercent(rate),
		)
	}
	if adminTestRoll {
		return fmt.Sprintf(
			"Falha na composição. Resultado: %d/100 | Necessário: até %d/100",
			rollValue, rate,
		)
	}
	if rawRoll != rollValue {
		return fmt.Sprintf(
			"Falha na composição. Rolagem: %d para %d | Limite: %d",
			rawRoll, rollValue, rate,
		)
	}
	return fmt.Sprintf("Falha na composição. Rolagem: %d | Limite: %d", rollValue, rate)
}

// combineExtracao handles _MSG_CombineItemExtracao (0x02D4): Huntress extraction
// uses MSG_STANDARDPARM2.Parm2 as the carry slot and consumes one 1774 catalyst.
func (d *Dispatcher) combineExtracao(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	e := w.Entity(s.Conn)
	if e == nil || e.HP <= 0 || s.Mode != world.UserPlay {
		return
	}
	_, p2, ok := protocol.StandardParm2(payload)
	if !ok {
		return
	}
	slot := int(p2)
	if !carrySlotAccessible(e, slot) {
		return
	}
	it := e.Carry[slot]
	if it.Empty() || int(it.Index) >= world.MaxItem {
		return
	}
	itemLevel := d.itemAbility(it, efItemLevel)
	if itemLevel >= 5 || itemSanc(it) < 9 || d.itemAbility(it, efMobType) != 0 {
		return
	}
	switch d.itemPos[int(it.Index)] {
	case 2, 4, 8, 16, 32:
	default:
		return
	}
	catalyst := -1
	for i := 0; i < activeCarryLimit(e); i++ {
		if e.Carry[i].Index == 1774 {
			catalyst = i
			break
		}
	}
	if catalyst < 0 {
		return
	}
	e.Carry[catalyst] = world.Item{}
	w.Send(s, protocol.MsgSendItem, protocol.EncodeSendItemBody(protocol.ItemPlaceCarry, catalyst, itemToSel(e.Carry[catalyst])))

	roll := w.Rand().Intn(115)
	if roll > 100 {
		roll -= 15
	}
	rate := (effectiveSpecial(e, 2) + 1) / 6
	if roll < rate {
		if it.Effects[1].Effect == efDamage {
			it.Effects[1].Value = addEffectByte(it.Effects[1].Value, d.itemBaseDamage(it))
		}
		if it.Effects[2].Effect == efDamage {
			it.Effects[2].Value = addEffectByte(it.Effects[2].Value, d.itemBaseDamage(it))
		}
		it.Effects[0] = world.Effect{Effect: efItemLevel, Value: uint8(itemLevel)}
		it.Index = extractionResultIndex(d.itemPos[int(it.Index)])
		e.Carry[slot] = it
	} else {
		e.Carry[slot] = world.Item{}
	}
	w.Send(s, protocol.MsgSendItem, protocol.EncodeSendItemBody(protocol.ItemPlaceCarry, slot, itemToSel(e.Carry[slot])))
	w.SaveCharacterAsync(s)
}

func addEffectByte(v uint8, add int32) uint8 {
	sum := int32(v) + add
	if sum > 255 {
		return 255
	}
	if sum < 0 {
		return 0
	}
	return uint8(sum)
}

func extractionResultIndex(pos int) int16 {
	switch pos {
	case 4:
		return 3022
	case 8:
		return 3023
	case 16:
		return 3024
	case 32:
		return 3025
	default:
		return 3021
	}
}

func parmPayload(parm int16) []byte {
	var b [2]byte
	binary.LittleEndian.PutUint16(b[:], uint16(parm))
	return b[:]
}
