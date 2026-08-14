package refine

import "github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"

// efAmount is EF_AMOUNT (ItemEffect.h): a stack size, when an item carries
// one. Shared by the handler and combine packages, which both already depend
// on refine for the sanc encoding.
const (
	efAmount     = 61
	efAmountHigh = 114 // matches the client/handler extended-stack marker
)

// Amount returns an item's stack size (BASE_GetItemAmount), or 1 for an item
// with no EF_AMOUNT pair.
func Amount(it world.Item) int {
	amount := 0
	found := false
	for _, ef := range it.Effects {
		if ef.Effect == efAmount {
			amount = int(ef.Value)
			found = true
		}
		if ef.Effect == efAmountHigh {
			amount |= int(ef.Value) << 8
		}
	}
	if found {
		return amount
	}
	return 1
}
