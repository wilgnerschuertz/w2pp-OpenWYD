package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/refine"
)

func TestParseAdminItemSpecCreatesRefinedItemWithAdds(t *testing.T) {
	it, index, ok := parseAdminItemSpec("801 +9 2 100 4 50")
	if !ok || index != 801 {
		t.Fatalf("parseAdminItemSpec() = %+v, %d, %v", it, index, ok)
	}
	if got := refine.Level(it); got != 9 {
		t.Fatalf("refine level = %d, want 9", got)
	}
	if it.Effects[0].Effect != 2 || it.Effects[0].Value != 100 || it.Effects[1].Effect != 4 || it.Effects[1].Value != 50 {
		t.Fatalf("manual effects = %+v, want effect 2=100 and 4=50", it.Effects)
	}
}

func TestParseAdminItemSpecKeepsLegacyExtendedStackSyntax(t *testing.T) {
	it, index, ok := parseAdminItemSpec("412 61 999")
	if !ok || index != 412 {
		t.Fatalf("parseAdminItemSpec() = %+v, %d, %v", it, index, ok)
	}
	if got := itemAmount(it); got != 999 {
		t.Fatalf("amount = %d, want 999", got)
	}
}

func TestParseAdminItemSpecRejectsThreeAddsWithRefine(t *testing.T) {
	if _, _, ok := parseAdminItemSpec("801 +9 2 100 4 50 3 20"); ok {
		t.Fatal("three manual effects plus refine must be rejected")
	}
}
