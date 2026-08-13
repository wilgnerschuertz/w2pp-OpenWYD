package combine

import (
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/refine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

const (
	efPos       = 17
	efItemLevel = 87
	efMobType   = 112

	jewelBaseIndex = 2441
	blockedItem747 = 747

	// anctResultSanc is the refine level BASE_SetItemSanc stamps on an Anct
	// success (_MSG_CombineItem.cpp:100).
	anctResultSanc = 7
)

// Catalog holds the item metadata GetMatchCombine reads from g_pItemList.
type Catalog struct {
	Unique     map[int]int
	Extra      map[int]int
	Effects    map[int][]content.BaseEffect
	AnctChance [3]int // retained for legacy CompRate compatibility; Go Anct uses item tier rates.
	// Pos maps item index → nPos (equip-slot class), needed by MatchOdin's
	// "+12+" recipe gate.
	Pos map[int]int
	// Odin rates are PostgreSQL-owned CompRate entries. Defaults preserve
	// compatibility for installations that have not imported content yet.
	OdinRates         [12]int
	OdinRefineBonus   [11]int
	OdinRefinePenalty [4]int
}

// OdinRate returns a recipe's persisted chance, falling back to the original
// client values when no content row exists.
func (c Catalog) OdinRate(recipe int) int {
	if recipe < 0 || recipe >= len(c.OdinRates) {
		return 0
	}
	if c.OdinRates[recipe] <= 0 {
		return defaultOdinRates[recipe]
	}
	return c.OdinRates[recipe]
}

var defaultOdinRates = [12]int{100, 35, 100, 40, 100, 100, 100, 100, 100, 100, 100, 100}

// MatchAnct is the GetMatchCombine port (GetFunc.cpp:76). It returns the recipe
// success rate (0 = invalid). The Go Compositor recipe requires one +9 base
// weapon, one jewel, and exactly four +7..+10 equipment boosters. The chance
// is the exact sum of each booster in tenths of a percent; there is no base
// chance. Its A..E tier is EF_ITEMLEVEL 1..5.
func MatchAnct(cat Catalog, items []world.Item) int {
	for _, it := range items {
		if int(it.Index) == blockedItem747 {
			return 0
		}
	}
	if len(items) != 6 {
		return 0
	}
	target := int(items[0].Index)
	stone := int(items[1].Index)
	if target <= 0 || stone <= 0 {
		return 0
	}
	if stone < jewelBaseIndex || stone > jewelBaseIndex+3 {
		return 0
	}
	nUnique := cat.Unique[target]
	if nUnique < 41 || nUnique > 49 {
		return 0
	}
	if cat.Extra[target] <= 0 || refine.Level(items[0]) != 9 {
		return 0
	}
	if itemAbility(cat, items[0], efMobType) == 3 {
		return 0
	}
	if itemAbility(cat, items[0], efItemLevel) < 1 || itemAbility(cat, items[0], efItemLevel) > 5 {
		return 0
	}
	rate := 0
	for j := 2; j < len(items); j++ {
		it := items[j]
		idx := int(it.Index)
		if idx <= 0 || cat.Pos[idx] == 0 {
			return 0
		}
		il1 := itemAbility(cat, items[0], efItemLevel)
		il2 := itemAbility(cat, it, efItemLevel)
		if il2 < 1 || il2 > 5 || il1 > il2 {
			return 0
		}
		boosterRate := anctBoosterRate(int(il2), refine.Level(it))
		if boosterRate == 0 {
			return 0
		}
		rate += boosterRate
	}
	return rate
}

// MatchAilyn validates the fixed +10 composition: two copies of the same
// weapon/set at +9, one Sage Stone and four copies of one jewel type. The
// caller owns the 50,000,000 gold cost and its special failure consumption rule.
func MatchAilyn(cat Catalog, items []world.Item) int {
	if len(items) != 7 || items[0].Empty() || items[1].Empty() || items[0].Index != items[1].Index {
		return 0
	}
	if refine.Level(items[0]) != 9 || refine.Level(items[1]) != 9 {
		return 0
	}
	switch cat.Pos[int(items[0].Index)] {
	case 2, 4, 8, 16, 32:
	default:
		return 0
	}
	if items[2].Index != 1774 {
		return 0
	}
	jewel := items[3].Index
	if jewel < jewelBaseIndex || jewel > jewelBaseIndex+3 {
		return 0
	}
	for _, item := range items[4:] {
		if item.Index != jewel {
			return 0
		}
	}
	return 50
}

// AilynResult retains every property of the randomly selected original item
// and changes only its refinement to +10.
func AilynResult(items []world.Item) world.Item {
	result := items[0]
	refine.Set(&result, 10, 0)
	return result
}

// anctBoosterRate returns the contribution in tenths of one percent. Tier A..E
// at +9 contributes 2/3/4/5/6%; +7 and +8 are 20% and 40% of that value, and
// +10 is 150%, rewarding the higher-risk refinement.
func anctBoosterRate(tier, sanc int) int {
	basePlus9 := [6]int{0, 20, 30, 40, 50, 60}
	if tier < 1 || tier >= len(basePlus9) {
		return 0
	}
	base := basePlus9[tier]
	switch sanc {
	case 7:
		return base / 5
	case 8:
		return base * 2 / 5
	case 9:
		return base
	case 10:
		return base * 3 / 2
	default:
		return 0
	}
}

func itemAbility(cat Catalog, it world.Item, eff uint8) int32 {
	var sum int32
	for _, be := range cat.Effects[int(it.Index)] {
		if be.Eff == eff {
			sum += int32(be.Val)
		}
	}
	for _, ef := range it.Effects {
		if ef.Effect == eff {
			sum += int32(ef.Value)
		}
	}
	return sum
}

// AnctResult builds the Anct success item (game-rules.md §3.1): joia + Extra, sanc 7.
//
// The result inherits item[0]'s effects wholesale — the legacy memcpy's the whole
// STRUCT_ITEM before overwriting sIndex (_MSG_CombineItem.cpp:97) — and then
// BASE_SetItemSanc writes 7 into whichever slot already carries a sanc pair. When
// item[0] has none that call returns FALSE and the result keeps no sanc at all,
// which refine.Set reproduces.
func AnctResult(cat Catalog, items []world.Item) world.Item {
	result := items[0]
	if len(items) < 2 {
		return result
	}
	extra := cat.Extra[int(items[0].Index)]
	joia := int(items[1].Index) - jewelBaseIndex
	if joia >= 0 && joia <= 3 && extra > 0 {
		result.Index = int16(joia + extra)
	}
	refine.Set(&result, anctResultSanc, 0)
	return result
}
