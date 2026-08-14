package protocol

import "testing"

func TestEncodeAdvancedStats(t *testing.T) {
	stats := AdvancedStatsData{Exp: 0x0102030405060708}
	stats.Values[0] = -12
	stats.Values[20] = 99

	body := EncodeAdvancedStats(stats)
	if len(body) != 23*4 {
		t.Fatalf("encoded size = %d, want %d", len(body), 23*4)
	}
	if got := int32(le.Uint32(body[0:])); got != -12 {
		t.Fatalf("first value = %d, want -12", got)
	}
	if got := int32(le.Uint32(body[20*4:])); got != 99 {
		t.Fatalf("last value = %d, want 99", got)
	}
	if got := le.Uint32(body[21*4:]); got != 0x05060708 {
		t.Fatalf("EXP low = %#x, want %#x", got, uint32(0x05060708))
	}
	if got := le.Uint32(body[22*4:]); got != 0x01020304 {
		t.Fatalf("EXP high = %#x, want %#x", got, uint32(0x01020304))
	}
}
