package protocol

import "testing"

func TestEncodeExtendedGold(t *testing.T) {
	body := EncodeExtendedGold(ExtendedGoldData{Gold: 999_999_999_999, CargoGold: 5_000_000_000})
	if len(body) != 16 {
		t.Fatalf("encoded size = %d, want 16", len(body))
	}
	if got := uint64(le.Uint32(body[0:])) | uint64(le.Uint32(body[4:]))<<32; got != 999_999_999_999 {
		t.Fatalf("gold = %d, want 999999999999", got)
	}
	if got := uint64(le.Uint32(body[8:])) | uint64(le.Uint32(body[12:]))<<32; got != 5_000_000_000 {
		t.Fatalf("cargo gold = %d, want 5000000000", got)
	}
}
