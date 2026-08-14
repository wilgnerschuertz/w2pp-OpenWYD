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
	anctResultSanc     = 7
	lightStoneIndex    = 3140
	blessedRefineIndex = 3338
	lacDustIndex       = 413
	protectionEmblem   = 4043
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

// MatchBlessedRefinement validates the Go Compositor's high-refine recipe.
// Each +7/+8/+9 Blessed Refinement adds a portion of the chance. Four +9
// ingredients produce exactly +11→12 40%, +12→13 30%, +13→14 20% and
// +14→15 10%; lower-refined materials deliberately give less chance.
func MatchBlessedRefinement(cat Catalog, items []world.Item) int {
	if len(items) != 6 || items[0].Empty() {
		return 0
	}
	level := refine.Level(items[0])
	if level < 11 || level >= 15 || cat.Pos[int(items[0].Index)] == 0 {
		return 0
	}
	rate := 0
	for _, blessed := range items[1:5] {
		if blessed.Index != blessedRefineIndex {
			return 0
		}
		contribution := blessedRefinementContribution(level, refine.Level(blessed))
		if contribution == 0 {
			return 0
		}
		rate += contribution
	}
	if (items[5].Index != lacDustIndex || refine.Amount(items[5]) < 50) && items[5].Index != protectionEmblem {
		return 0
	}
	return rate
}

// blessedRefinementContribution is in tenths of a percent. The quality curve
// is intentionally nonlinear: +8 is a meaningful improvement over +7, while
// four +9 materials establish the published final chances.
func blessedRefinementContribution(targetLevel, blessedLevel int) int {
	if blessedLevel < 7 || blessedLevel > 9 {
		return 0
	}
	byTarget := map[int][3]int{
		11: {70, 85, 100}, // 28%, 34%, 40% with four equal materials
		12: {50, 64, 75},  // 20%, 25.6%, 30%
		13: {35, 43, 50},  // 14%, 17.2%, 20%
		14: {18, 21, 25},  // 7.2%, 8.4%, 10%
	}
	return byTarget[targetLevel][blessedLevel-7]
}

// BlessedRefinementResult raises the supplied +11..+14 item one step while
// retaining its gem. The matcher guarantees the upper limit.
func BlessedRefinementResult(items []world.Item) world.Item {
	result := items[0]
	refine.Set(&result, refine.Level(result)+1, refine.Gem(result))
	return result
}

// BlessedRefinementFailure lowers the supplied +11..+14 item one step. A
// failed +11 attempt therefore returns it to +10, never lower.
func BlessedRefinementFailure(items []world.Item) world.Item {
	result := items[0]
	refine.Set(&result, refine.Level(result)-1, refine.Gem(result))
	return result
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
	case 2, 4, 8, 16, 32, 192:
		// 192 is the legacy weapon slot mask. It must be accepted here as
		// well as the armour slots: a +9 Anct weapon remains a valid +10
		// candidate, just like a +9 set piece.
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

// MatchArchAdditional validates one set-Arch additional transfer. Teia,
// Mytril, Elemental and Embutido transfer at 33%; Legionário, Templário,
// Corvo and Mortal transfer at 45%.
func MatchArchAdditional(cat Catalog, items []world.Item) int {
	if len(items) != 6 || refine.Level(items[0]) != 9 || refine.Level(items[1]) != 9 {
		return 0
	}
	if !hasTransferableAddition(items[0]) {
		return 0
	}
	for _, stone := range items[2:] {
		if stone.Index != lightStoneIndex {
			return 0
		}
	}
	if cat.Pos[int(items[0].Index)] == 0 || cat.Pos[int(items[0].Index)] != cat.Pos[int(items[1].Index)] {
		return 0
	}
	target, chance := archAdditionalTarget(int(items[0].Index))
	if target == 0 || int(items[1].Index) != target {
		return 0
	}
	return chance
}

func hasTransferableAddition(item world.Item) bool {
	for _, effect := range item.Effects {
		// EF_SANC (43) identifies only the +9 requirement, never an addition.
		if effect.Effect != 0 && effect.Effect != 43 && effect.Value != 0 {
			return true
		}
	}
	return false
}

// ArchAdditionalResult changes the destination to +7 and copies the source's
// instance effects, retaining the destination's catalogue-defined base stats.
func ArchAdditionalResult(items []world.Item) world.Item {
	result := items[1]
	result.Effects = items[0].Effects
	refine.Set(&result, 7, 0)
	return result
}

// MatchArchWeaponAdditional validates the C/D/E weapon additional transfer to
// the corresponding first Arch weapon. The +9 material is any A..E equipment;
// it is consumed but never changes the chance of the source weapon.
func MatchArchWeaponAdditional(cat Catalog, items []world.Item) int {
	if len(items) != 3 || refine.Level(items[0]) != 9 || refine.Level(items[1]) != 9 || refine.Level(items[2]) != 9 {
		return 0
	}
	if !hasTransferableAddition(items[0]) {
		return 0
	}
	target, chance := archWeaponAdditionalTarget(int(items[0].Index))
	if target == 0 || int(items[1].Index) < target || int(items[1].Index) > target+3 {
		return 0
	}
	material := int(items[2].Index)
	if material <= 0 || cat.Pos[material] == 0 {
		return 0
	}
	tier := itemAbility(cat, items[2], efItemLevel)
	if tier < 1 || tier > 5 {
		return 0
	}
	return chance
}

// ArchWeaponAdditionalResult preserves the destination identity, copies the
// source's instance effects and resets the resulting Arch weapon to +7.
func ArchWeaponAdditionalResult(items []world.Item) world.Item {
	result := items[1]
	result.Effects = items[0].Effects
	refine.Set(&result, 7, 0)
	return result
}

func archAdditionalTarget(source int) (target, chance int) {
	switch {
	case source >= 1644 && source <= 1646:
		return 1656, 33 // Teia -> Rake
	case source >= 1647 && source <= 1649:
		return 1657, 33
	case source >= 1650 && source <= 1652:
		return 1658, 33
	case source >= 1653 && source <= 1655:
		return 1659, 33
	case source >= 1661 && source <= 1664:
		return 1655 + (source - 1660), 45 // Legionário -> Rake
	case source >= 1344 && source <= 1346:
		return 1356, 33 // Mytril -> Guardiã
	case source >= 1347 && source <= 1349:
		return 1357, 33
	case source >= 1350 && source <= 1352:
		return 1358, 33
	case source >= 1353 && source <= 1355:
		return 1359, 33
	case source >= 1361 && source <= 1364:
		return 1355 + (source - 1360), 45 // Templário -> Guardiã
	case source >= 1494 && source <= 1496:
		return 1506, 33 // Elemental -> Destruição
	case source >= 1497 && source <= 1499:
		return 1507, 33
	case source >= 1500 && source <= 1502:
		return 1508, 33
	case source >= 1503 && source <= 1505:
		return 1509, 33
	case source >= 1511 && source <= 1514:
		return 1505 + (source - 1510), 45 // Corvo -> Destruição
	case source >= 1209 && source <= 1211:
		return 1221, 33 // Embutido -> Flamejante
	case source >= 1212 && source <= 1214:
		return 1222, 33
	case source >= 1215 && source <= 1217:
		return 1223, 33
	case source >= 1218 && source <= 1220:
		return 1224, 33
	case source >= 1226 && source <= 1229:
		return 1220 + (source - 1225), 45 // Mortal -> Flamejante
	}
	return 0, 0
}

// archWeaponAdditionalTarget is the approved C/D/E -> first Arch weapon
// matrix. Every Anct template occupies four adjacent catalogue indices, one
// for each jewel used when it was composed.
func archWeaponAdditionalTarget(source int) (target, chance int) {
	switch {
	// Machado -> Balmung.
	case indexInRanges(source, 2475, 2479):
		return 2491, 20
	case indexInRanges(source, 2483, 2487):
		return 2491, 30
	case indexInRanges(source, 3601):
		return 2491, 35
	// Arco -> Skytalos.
	case indexInRanges(source, 2535, 2539):
		return 2551, 20
	case indexInRanges(source, 2543, 2547):
		return 2551, 30
	case indexInRanges(source, 3621):
		return 2551, 35
	// Garra -> Khyrius.
	case indexInRanges(source, 2595, 2599):
		return 2611, 20
	case indexInRanges(source, 2603, 2607):
		return 2611, 30
	case indexInRanges(source, 3641):
		return 2611, 35
	// Lanca -> Gleipnir.
	case indexInRanges(source, 2655, 2659):
		return 2671, 20
	case indexInRanges(source, 2663, 2667):
		return 2671, 30
	case indexInRanges(source, 3661):
		return 2671, 35
	// Espada -> Caliburn.
	case indexInRanges(source, 2715, 2719):
		return 2731, 20
	case indexInRanges(source, 2723, 2727):
		return 2731, 30
	case indexInRanges(source, 3681):
		return 2731, 35
	// Cruz -> Hermai.
	case indexInRanges(source, 2775, 2779):
		return 2791, 20
	case indexInRanges(source, 2783, 2787):
		return 2791, 30
	case indexInRanges(source, 3701):
		return 2791, 35
	// Cajado Foema -> Eirenus.
	case indexInRanges(source, 2835, 2839):
		return 2863, 20
	case indexInRanges(source, 2843, 2847):
		return 2863, 30
	case indexInRanges(source, 3725):
		return 2863, 35
	// Cajado espiritual -> Neorion.
	case indexInRanges(source, 2851):
		return 2859, 20
	case indexInRanges(source, 2855):
		return 2859, 30
	case indexInRanges(source, 3721):
		return 2859, 35
	// Lamina dupla -> Thrasytes.
	case indexInRanges(source, 2879, 2883):
		return 2895, 20
	case indexInRanges(source, 2887, 2891):
		return 2895, 30
	case indexInRanges(source, 3761):
		return 2895, 35
	// Martelo -> Basileus.
	case indexInRanges(source, 2919, 2923):
		return 2935, 20
	case indexInRanges(source, 2927, 2931):
		return 2935, 30
	case indexInRanges(source, 3781):
		return 2935, 35
	}
	return 0, 0
}

func indexInRanges(index int, starts ...int) bool {
	for _, start := range starts {
		if index >= start && index <= start+3 {
			return true
		}
	}
	return false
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
