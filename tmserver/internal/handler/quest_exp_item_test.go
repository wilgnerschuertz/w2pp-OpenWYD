package handler

import "testing"

func TestQuestExpRewards(t *testing.T) {
	want := map[int16]int64{
		itemWisdomBox:    7_500,
		itemAngelTear:    15_000,
		itemKaizenHeart:  75_000,
		itemBloodyEye:    150_000,
		itemElfSoulStone: 300_000,
	}
	if len(questExpReward) != len(want) {
		t.Fatalf("quest EXP reward count = %d, want %d", len(questExpReward), len(want))
	}
	for item, exp := range want {
		if got := questExpReward[item]; got != exp {
			t.Errorf("item %d reward = %d, want %d", item, got, exp)
		}
		if !isQuestExpItem(item) || !isSplittable(item) || stackLimit(item) != questExpStackLimit {
			t.Errorf("item %d must be a 255-stackable quest EXP item", item)
		}
	}
}
