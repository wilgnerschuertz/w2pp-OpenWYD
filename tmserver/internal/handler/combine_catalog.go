package handler

import (
	"strconv"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/combine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

var (
	defaultOdinRates         = [12]int{100, 35, 100, 40, 100, 100, 100, 100, 100, 100, 100, 100}
	defaultOdinRefineBonus   = [11]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 12, 15}
	defaultOdinRefinePenalty = [4]int{2, 3, 4, 5}
)

// NewCombineCatalog builds the item metadata the Anct matcher needs from the
// loaded content tree (ItemList + CompRate Compositor bonuses).
func NewCombineCatalog(items *content.ItemList, comp *content.CompRate) combine.Catalog {
	cat := combine.Catalog{
		Unique:            items.Uniques(),
		Extra:             items.Extras(),
		Effects:           items.BaseEffects(),
		Pos:               items.Positions(),
		OdinRates:         defaultOdinRates,
		OdinRefineBonus:   defaultOdinRefineBonus,
		OdinRefinePenalty: defaultOdinRefinePenalty,
	}
	if comp == nil {
		return cat
	}
	cat.AnctChance = comp.AnctChance()
	for recipe, key := range [12]string{"", "Item_Celestial", "", "Pista", "Destrave_Lv40", "Pedra_da_Furia", "Secreta_Agua", "Secreta_Terra", "Secreta_Sol", "Secreta_Vento", "Semente_Cristal", "Capa_Celestial"} {
		if key == "" {
			continue
		}
		if rate, ok := comp.Rate("Odin", key); ok {
			cat.OdinRates[recipe] = rate
		}
	}
	for level := range cat.OdinRefineBonus {
		if rate, ok := comp.Rate("Odin", "Item_12_Ref_"+strconv.Itoa(level)); ok {
			cat.OdinRefineBonus[level] = rate
		}
	}
	for level := range cat.OdinRefinePenalty {
		if rate, ok := comp.Rate("Odin", "Item_12_Minus_"+strconv.Itoa(level+12)); ok {
			cat.OdinRefinePenalty[level] = rate
		}
	}
	return cat
}

// AnctCombineFamily wires the base _MSG_CombineItem (Anct) recipe from content.
func AnctCombineFamily(cat combine.Catalog) CombineFamily {
	return CombineFamily{
		Name:       "Anct",
		TenthsRate: true,
		Rate: func(items []world.Item) int {
			return combine.MatchAnct(cat, items)
		},
		Apply: func(items []world.Item) world.Item {
			return combine.AnctResult(cat, items)
		},
	}
}

// DefaultCombineFamilies returns the content-driven combine handlers. Only the
// base Anct (MsgCombineItem) is wired today; the other variants keep the
// placeholder until their GetMatchCombine<X> ports land.
func DefaultCombineFamilies(cat combine.Catalog) map[protocol.Type]CombineFamily {
	return map[protocol.Type]CombineFamily{
		protocol.MsgCombineItem: AnctCombineFamily(cat),
		protocol.MsgCombineItemAilyn: {
			Name: "Aylin",
			Rate: func(items []world.Item) int { return combine.MatchAilyn(cat, items) },
			Cost: 50_000_000,
			FailureInputs: func([]world.Item) []int {
				// Preserve both +9 candidates; consume Sage Stone and the four jewels.
				return []int{2, 3, 4, 5, 6}
			},
			ResultInput: func(_ []world.Item, roll func(int) int) int {
				return roll(2)
			},
			ResultFromInput: true,
			Apply:           combine.AilynResult,
		},
		protocol.MsgCombineItemTiny: {
			Name: "ArchAdditional",
			Rate: func(items []world.Item) int {
				return combine.MatchArchAdditional(cat, items)
			},
			FailureInputs: func([]world.Item) []int {
				// Preserve source; a failed transfer loses destination + four stones.
				return []int{1, 2, 3, 4, 5}
			},
			ResultInput: func(_ []world.Item, _ func(int) int) int { return 1 },
			Apply:       combine.ArchAdditionalResult,
		},
		protocol.MsgCombineItemShany: {
			Name: "ArchWeaponAdditional",
			Rate: func(items []world.Item) int {
				return combine.MatchArchWeaponAdditional(cat, items)
			},
			Cost: 100_000_000,
			FailureInputs: func([]world.Item) []int {
				// Failure retains source and destination; only material and gold are lost.
				return []int{2}
			},
			ResultInput: func(_ []world.Item, _ func(int) int) int { return 1 },
			Apply:       combine.ArchWeaponAdditionalResult,
		},
		protocol.MsgCombineItemEhre: {
			Name:       "BlessedRefinement",
			TenthsRate: true,
			Rate: func(items []world.Item) int {
				return combine.MatchBlessedRefinement(cat, items)
			},
			Cost: 10_000_000,
			FailureInputs: func([]world.Item) []int {
				// The source remains and loses one refine; all ingredients are spent.
				return []int{1, 2, 3, 4, 5}
			},
			ConsumeAmount: func(input int, _ world.Item) int {
				if input == 5 {
					return 50 // Poeira de Lactolerium; Emblema is consumed whole.
				}
				return 0
			},
			ResultInput:  func(_ []world.Item, _ func(int) int) int { return 0 },
			Apply:        combine.BlessedRefinementResult,
			FailureApply: combine.BlessedRefinementFailure,
		},
	}
}
