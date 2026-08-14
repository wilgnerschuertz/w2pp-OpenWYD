package refine

import "github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"

// efAmount is EF_AMOUNT (ItemEffect.h): a stack size, when an item carries
// one. Shared by the handler and combine packages, which both already depend
// on refine for the sanc encoding.
const (
	efAmount     = 61
	efAmountHigh = 114 // matches the client/handler extended-stack marker
	// Keep partial ingredient consumption aligned with the inventory's visible
	// stack cap. The wire encoding can represent more, but WYD.exe is fixed at
	// 9,999 and must never receive a larger stack from a composition result.
	maxAmount = 9_999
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

// SetAmount writes a stack quantity using the same legacy EF_AMOUNT encoding
// used by inventory movement. Combine recipes use it when an ingredient takes
// only part of a stack (for example, ten Lac dust from a larger pile).
func SetAmount(it *world.Item, n int) {
	if n < 0 {
		n = 0
	}
	if n > maxAmount {
		n = maxAmount
	}
	for i := range it.Effects {
		if it.Effects[i].Effect == efAmount {
			it.Effects[i].Value = uint8(n)
			break
		}
	}
	if n > 0xFF {
		for i := range it.Effects {
			if it.Effects[i].Effect == efAmountHigh {
				it.Effects[i].Value = uint8(n >> 8)
				return
			}
		}
		for i := range it.Effects {
			if it.Effects[i].Effect == 0 {
				it.Effects[i] = world.Effect{Effect: efAmountHigh, Value: uint8(n >> 8)}
				return
			}
		}
		return
	}
	for i := range it.Effects {
		if it.Effects[i].Effect == efAmountHigh {
			it.Effects[i] = world.Effect{}
		}
	}
}
