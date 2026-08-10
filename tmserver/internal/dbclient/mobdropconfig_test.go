package dbclient

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestDropRulesForTemplatePrefersExactAndFallsBackToCanonicalName(t *testing.T) {
	base := []world.DropRule{{Item: world.Item{Index: 4104}, RateDivisor: 35}}
	exact := []world.DropRule{{Item: world.Item{Index: 1}, RateDivisor: 2}}
	rules := map[string][]world.DropRule{"Porco": base, "Porco__": exact}

	if got := DropRulesForTemplate(rules, "Porco_"); len(got) != 1 || got[0].Item.Index != 4104 {
		t.Fatalf("underscore variant rules = %+v, want canonical Porco rules", got)
	}
	if got := DropRulesForTemplate(rules, "Porco__"); len(got) != 1 || got[0].Item.Index != 1 {
		t.Fatalf("exact variant rules = %+v, want explicit variant rules", got)
	}
}
