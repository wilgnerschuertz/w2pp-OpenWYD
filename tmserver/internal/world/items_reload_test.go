package world

import "testing"

func TestReplaceStaticWorldItemsPreservesPlayerDrops(t *testing.T) {
	w := New(Config{GridDim: 64}, slogDiscard(), nil, nil)
	dropID := w.CreateGroundItem(Item{Index: 100}, 10, 10)
	if dropID < 0 {
		t.Fatal("CreateGroundItem failed")
	}

	w.ReplaceStaticWorldItems([]StaticWorldItem{{Item: Item{Index: 200}, X: 20, Y: 20, State: StateOpen}})
	firstStatic := w.GroundItem(2) // id 1 is occupied by the player drop.
	if firstStatic == nil || !firstStatic.Static || firstStatic.Item.Index != 200 {
		t.Fatalf("first static item = %+v, want item 200", firstStatic)
	}

	w.ReplaceStaticWorldItems([]StaticWorldItem{{Item: Item{Index: 300}, X: 30, Y: 30, State: StateLocked}})
	if got := w.GroundItem(dropID); got == nil || got.Item.Index != 100 {
		t.Fatalf("player drop after reload = %+v, want item 100", got)
	}
	staticCount := 0
	for id := 1; id < MaxItem; id++ {
		item := w.GroundItem(id)
		if item != nil && item.Static {
			staticCount++
			if item.Item.Index != 300 || item.X != 30 || item.Y != 30 || item.State != StateLocked {
				t.Fatalf("reloaded static item = %+v, want locked item 300 at 30,30", item)
			}
		}
	}
	if staticCount != 1 {
		t.Fatalf("static world item count=%d, want 1", staticCount)
	}
}
