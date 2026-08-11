package handler

import (
	"net"
	"testing"
	"time"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func wandererBagDB(carry map[int]world.Item) *fakeDB {
	db := newDB()
	st := world.CharacterState{Slot: 0, Name: "Hero", X: 5, Y: 5, HP: 1000, MaxHP: 1000}
	for slot, it := range carry {
		st.Carry[slot] = it
	}
	db.loadResult = st
	return db
}

func useCarryItem(t *testing.T, c net.Conn, slot int) {
	t.Helper()
	body := protocol.MsgUseItemBody{SourType: world.ItemPlaceCarry, SourPos: int32(slot)}
	send(t, c, protocol.MsgUseItem, body.Encode())
}

func updateCarryIndex(payload []byte, slot int) uint16 {
	return le16(payload[slot*protocol.ItemSize : slot*protocol.ItemSize+2])
}

func TestUniversalWandererBagsUnlockAllPagesOnLogin(t *testing.T) {
	db := wandererBagDB(map[int]world.Item{
		1: {Index: 1100},
	})
	addr, stop, _ := startServerClock(t, db)
	defer stop()
	c := enterWorld(t, addr)
	defer c.Close()

	tradeItemFrame(t, c, world.ItemPlaceCarry, 1, world.ItemPlaceCarry, 30, 0)
	expect(t, c, protocol.MsgTradingItem)
	expect(t, c, protocol.MsgSendItem)
	dst := expect(t, c, protocol.MsgSendItem)
	if got := le16(dst[2:4]); got != 30 {
		t.Fatalf("move destination slot = %d, want 30", got)
	}

	tradeItemFrame(t, c, world.ItemPlaceCarry, 30, world.ItemPlaceCarry, 45, 0)
	expect(t, c, protocol.MsgTradingItem)
	expect(t, c, protocol.MsgSendItem)
	expect(t, c, protocol.MsgSendItem)
}

func TestUniversalWandererBagsRejectsFurtherBagUse(t *testing.T) {
	db := wandererBagDB(map[int]world.Item{
		0: amountItem(itemWandererBag, 3),
		1: {Index: 1100},
	})
	addr, stop, _ := startServerClock(t, db)
	defer stop()
	c := enterWorld(t, addr)
	defer c.Close()

	tradeItemFrame(t, c, world.ItemPlaceCarry, 1, world.ItemPlaceCarry, 45, 0)
	expect(t, c, protocol.MsgTradingItem)
	expect(t, c, protocol.MsgSendItem)
	expect(t, c, protocol.MsgSendItem)

	useCarryItem(t, c, 0)
	if ty, p, ok := readMaybe(t, c); !ok || ty != protocol.MsgMessageBoxOk || noticeCode(t, p) != NoticeMaxBag {
		t.Fatalf("extra bag use got %#x ok=%v, want max-bag notice", ty, ok)
	}
	if ty, _, ok := readMaybe(t, c); ok {
		t.Fatalf("max-bag use produced extra frame %#x", ty)
	}

	send(t, c, protocol.MsgCharacterLogout, nil)
	expect(t, c, protocol.MsgCNFCharacterLogout)
	save, n := db.lastSavedChar()
	if n == 0 {
		t.Fatal("character was not saved on logout")
	}
	carry0, ok := savedItemAt(save.Carry, 0)
	if !ok || carry0.Index != itemWandererBag || carry0.Eff1 != efAmount || carry0.EffV1 != 3 {
		t.Fatalf("saved source bag = %+v ok=%v, want untouched stack", carry0, ok)
	}
	for _, slot := range []int{wandererBagSlot1, wandererBagSlot2} {
		marker, ok := savedItemAt(save.Carry, slot)
		if !ok || marker.Index != itemWandererBag || marker.ExpiresAt != universalWandererBagExpiry {
			t.Fatalf("saved marker slot %d = %+v ok=%v, want global bag", slot, marker, ok)
		}
	}
}

func TestUniversalWandererBagsReplaceExpiredMarkersOnLogin(t *testing.T) {
	db := wandererBagDB(map[int]world.Item{
		30:               {Index: 1100},
		wandererBagSlot1: {Index: itemWandererBag, ExpiresAt: time.Now().Unix() - 1},
	})
	addr, stop, _ := startServerClock(t, db)
	defer stop()
	c := enterWorld(t, addr)
	defer c.Close()

	tradeItemFrame(t, c, world.ItemPlaceCarry, 30, world.ItemPlaceCarry, 0, 0)
	expect(t, c, protocol.MsgTradingItem)
	expect(t, c, protocol.MsgSendItem)
	expect(t, c, protocol.MsgSendItem)

	send(t, c, protocol.MsgCharacterLogout, nil)
	expect(t, c, protocol.MsgCNFCharacterLogout)
	save, n := db.lastSavedChar()
	if n == 0 {
		t.Fatal("character was not saved on logout")
	}
	if marker, ok := savedItemAt(save.Carry, wandererBagSlot1); !ok || marker.Index != itemWandererBag || marker.ExpiresAt != universalWandererBagExpiry {
		t.Fatalf("marker = %+v ok=%v, want global Wanderer Bag", marker, ok)
	}
	if item, ok := savedItemAt(save.Carry, 0); !ok || item.Index != 1100 {
		t.Fatalf("moved item slot 0 = %+v ok=%v, want preserved", item, ok)
	}
}
