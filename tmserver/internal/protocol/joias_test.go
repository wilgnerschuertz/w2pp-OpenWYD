package protocol

import "testing"

func TestEncodeUpdateJoiasMapsNecklaceToSlot17(t *testing.T) {
	necklace := SelItem{Index: 1600}
	belt := SelItem{Index: 1700}
	body := EncodeUpdateJoias(necklace, belt)
	if got := le.Uint16(body[0:2]); got != 1700 {
		t.Errorf("Joias[0] = %d, want belt 1700", got)
	}
	if got := le.Uint16(body[8:10]); got != 1600 {
		t.Errorf("Joias[1] = %d, want necklace 1600", got)
	}
}
