package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/refine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestNyerdesLivesConsumeRefineThenFairy(t *testing.T) {
	fairy := world.Item{Index: itemNyerdes, Effects: [3]world.Effect{{Effect: efSanc, Value: 1}}}

	level, consumed, ok := consumeNyerdesLife(&fairy)
	if !ok || consumed || level != 1 {
		t.Fatalf("+1 use = level %d consumed=%v ok=%v, want 1/false/true", level, consumed, ok)
	}
	if got := refine.Level(fairy); got != 0 || fairy.Index != itemNyerdes {
		t.Fatalf("after +1 use = item %d +%d, want Nyerdes +0", fairy.Index, got)
	}

	level, consumed, ok = consumeNyerdesLife(&fairy)
	if !ok || !consumed || level != 0 {
		t.Fatalf("+0 use = level %d consumed=%v ok=%v, want 0/true/true", level, consumed, ok)
	}
	if !fairy.Empty() {
		t.Fatalf("final Nyerdes use left %+v, want empty", fairy)
	}
}

func TestNyerdesZeroWithoutSancEffectStillHasFinalLife(t *testing.T) {
	fairy := world.Item{Index: itemNyerdes}
	_, consumed, ok := consumeNyerdesLife(&fairy)
	if !ok || !consumed || !fairy.Empty() {
		t.Fatalf("unrefined Nyerdes final life = item %+v consumed=%v ok=%v", fairy, consumed, ok)
	}
}
