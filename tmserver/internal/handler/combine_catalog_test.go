package handler

import (
	"path/filepath"
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/combine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestAnctCombineWithReleaseCatalog(t *testing.T) {
	root := filepath.Join("..", "..", "..", "Release")
	items, err := content.LoadItemList(filepath.Join(root, "Common", "ItemList.csv"))
	if err != nil {
		t.Skipf("ItemList.csv unavailable: %v", err)
	}
	comp, err := content.LoadCompRate(filepath.Join(root, "Common", "Settings", "CompRate.txt"))
	if err != nil {
		t.Skipf("CompRate.txt unavailable: %v", err)
	}
	cat := NewCombineCatalog(items, comp)
	in := []world.Item{
		{Index: 801, Effects: [3]world.Effect{{Effect: 43, Value: 9}}},
		{Index: 2442},
		{Index: 801, Effects: [3]world.Effect{{Effect: 43, Value: 9}}},
		{Index: 801, Effects: [3]world.Effect{{Effect: 43, Value: 9}}},
		{Index: 801, Effects: [3]world.Effect{{Effect: 43, Value: 9}}},
		{Index: 801, Effects: [3]world.Effect{{Effect: 43, Value: 9}}},
	}
	if got := combine.MatchAnct(cat, in); got != 80 {
		t.Fatalf("MatchAnct(A +9 x4) = %d, want 80 tenths (8%%)", got)
	}
	result := combine.AnctResult(cat, in)
	if result.Index != 2452 {
		t.Errorf("AnctResult index = %d, want 2452", result.Index)
	}
}

func TestNewCombineCatalogUsesPostgresOdinRates(t *testing.T) {
	items, err := content.NewItemListFromRows([]string{"1,Test"})
	if err != nil {
		t.Fatalf("NewItemListFromRows: %v", err)
	}
	comp := content.NewCompRate([]content.CompRateEntry{
		{Family: "Odin", Key: "Item_Celestial", Rate: 17},
		{Family: "Odin", Key: "Item_12_Ref_0", Rate: 9},
		{Family: "Odin", Key: "Item_12_Minus_12", Rate: 6},
	})
	cat := NewCombineCatalog(items, comp)
	if got := cat.OdinRate(1); got != 17 {
		t.Fatalf("Odin item celestial rate = %d, want 17", got)
	}
	if got := cat.OdinRefineBonus[0]; got != 9 {
		t.Fatalf("Odin refine bonus = %d, want 9", got)
	}
	if got := cat.OdinRefinePenalty[0]; got != 6 {
		t.Fatalf("Odin refine penalty = %d, want 6", got)
	}
}
