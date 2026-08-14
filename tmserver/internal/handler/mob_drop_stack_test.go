package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestWisdomBoxMobDropStacksPastLegacyLimit(t *testing.T) {
	reward := &world.Entity{}
	reward.Carry[0] = world.Item{Index: itemWisdomBox}

	for want := 2; want <= 300; want++ {
		slot, ok := tryStackMobDrop(reward, world.Item{Index: itemWisdomBox})
		if !ok || slot != 0 {
			t.Fatalf("drop %d stack result slot=%d ok=%v, want slot 0", want, slot, ok)
		}
		if got := itemAmount(reward.Carry[0]); got != want {
			t.Fatalf("drop %d amount=%d, want %d", want, got, want)
		}
	}
	if got := reward.Carry[0].Effects[1]; got != (world.Effect{Effect: efAmountHigh, Value: 1}) {
		t.Fatalf("high byte = %+v, want effect %d value 1", got, efAmountHigh)
	}
}

func TestWisdomBoxDropDoesNotMergeDifferentEffects(t *testing.T) {
	reward := &world.Entity{}
	reward.Carry[0] = world.Item{Index: itemWisdomBox, Effects: [3]world.Effect{{Effect: efQuest, Value: 1}}}
	if slot, ok := tryStackMobDrop(reward, world.Item{Index: itemWisdomBox}); ok || slot != -1 {
		t.Fatalf("different effect stack = slot %d ok=%v, want no merge", slot, ok)
	}
}

func TestQuestExpDropsStackEveryRewardType(t *testing.T) {
	for index := range questExpReward {
		reward := &world.Entity{}
		reward.Carry[0] = world.Item{Index: index}
		if slot, ok := tryStackMobDrop(reward, world.Item{Index: index}); !ok || slot != 0 {
			t.Errorf("item %d stack slot=%d ok=%v, want slot 0", index, slot, ok)
		}
	}
}
