package handler

import "testing"

func TestQuestExpRewards(t *testing.T) {
	want := map[int16]int64{
		itemWisdomBox:    50_000,
		itemAngelTear:    100_000,
		itemKaizenHeart:  150_000,
		itemBloodyEye:    200_000,
		itemElfSoulStone: 250_000,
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
