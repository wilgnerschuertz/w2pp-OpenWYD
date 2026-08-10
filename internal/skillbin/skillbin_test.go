package skillbin

import (
	"encoding/binary"
	"testing"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

func TestRenderOverlaysDatabaseFieldsAndPreservesClientOnlyBytes(t *testing.T) {
	base := make([]byte, fileSize)
	for i := range base {
		base[i] = byte(i)
	}
	baseCopy := append([]byte(nil), base...)

	out, err := Render(base, []domain.SkillDefinition{{
		Index: 2, SkillPoint: 24, TargetType: 3, ManaSpent: 15, Delay: 1, Range: 5,
		InstanceType: 4, InstanceValue: 5, TickType: 6, TickValue: 7, AffectType: 8,
		AffectValue: 9, AffectTime: 10, InstanceAttribute: 11, TickAttribute: 12,
		Aggressive: 13, MaxTarget: 14, PartyWide: 15, AffectResist: 16, Passive: 17,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if string(base) != string(baseCopy) {
		t.Fatal("Render mutated base")
	}

	plain := make([]byte, len(out))
	for i, b := range out {
		plain[i] = b ^ xorKey
	}
	off := 2 * RecordSize
	if got := int(int32(binary.LittleEndian.Uint32(plain[off+12:]))); got != 1 {
		t.Fatalf("Delay = %d, want 1", got)
	}
	if got, want := out[off+52:off+68], baseCopy[off+52:off+68]; string(got) != string(want) {
		t.Fatalf("Act bytes changed: got %x, want %x", got, want)
	}
	if got, want := out[len(out)-TrailerSize:], baseCopy[len(baseCopy)-TrailerSize:]; string(got) != string(want) {
		t.Fatalf("trailer changed: got %x, want %x", got, want)
	}
}

func TestRenderRejectsUnexpectedBaseFile(t *testing.T) {
	if _, err := Render(make([]byte, fileSize-1), nil); err == nil {
		t.Fatal("Render accepted an invalid base length")
	}
}
