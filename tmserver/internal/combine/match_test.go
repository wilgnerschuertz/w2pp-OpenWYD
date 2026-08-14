package combine

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/refine"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// efSanc is EF_SANC (ItemEffect.h:100). The package itself reads levels through
// refine.Level; the tests still need the raw id to plant pairs.
const efSanc = 43

func TestMatchAnctBaseRecipe(t *testing.T) {
	cat := Catalog{
		Unique:  map[int]int{801: 41},
		Extra:   map[int]int{801: 2451},
		Pos:     map[int]int{801: 192},
		Effects: map[int][]content.BaseEffect{801: {{Eff: efItemLevel, Val: 1}}},
	}
	// The selected target must be a +9 weapon and carries a sanc pair so the
	// result's +7 has a slot to land in.
	items := []world.Item{
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 2442},
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 7}}},
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 8}}},
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 230}}},
	}
	if got := MatchAnct(cat, items); got != 62 {
		t.Fatalf("rate = %d, want 62 tenths (6.2%%)", got)
	}
	got := AnctResult(cat, items)
	if got.Index != 2452 {
		t.Errorf("result index = %d, want 2452 (joia 1 + extra 2451)", got.Index)
	}
	if refine.Level(got) != 7 {
		t.Errorf("result sanc = %d, want 7", refine.Level(got))
	}
}

// BASE_SetItemSanc allocates nothing: a base item with no sanc pair produces a
// result with no sanc at all (Basedef.cpp:2312 returns FALSE). The combine path
// does not bootstrap a slot — only the dust-refine path does.
func TestAnctResultWithoutSancSlot(t *testing.T) {
	cat := Catalog{
		Unique: map[int]int{801: 41},
		Extra:  map[int]int{801: 2451},
	}
	items := []world.Item{
		{Index: 801, Effects: [3]world.Effect{{Effect: efPos, Value: 4}, {Effect: efItemLevel, Value: 2}, {Effect: efMobType, Value: 1}}},
		{Index: 2442},
	}
	got := AnctResult(cat, items)
	if got.Index != 2452 {
		t.Errorf("result index = %d, want 2452", got.Index)
	}
	if lvl := refine.Level(got); lvl != 0 {
		t.Errorf("result sanc = %d, want 0 (no slot to write into)", lvl)
	}
	// And the existing effects must survive untouched.
	if got.Effects[2] != (world.Effect{Effect: efMobType, Value: 1}) {
		t.Errorf("Effects[2] = %+v, want the original EF_MOBTYPE pair", got.Effects[2])
	}
}

func TestMatchAnctSacrificeBonus(t *testing.T) {
	cat := Catalog{
		Unique: map[int]int{801: 41},
		Extra:  map[int]int{801: 2451},
		Pos:    map[int]int{900: 4},
		Effects: map[int][]content.BaseEffect{
			801: {{Eff: efItemLevel, Val: 1}},
			900: {{Eff: efItemLevel, Val: 5}},
		},
	}
	items := []world.Item{
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 2441},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
	}
	if got := MatchAnct(cat, items); got != 240 {
		t.Fatalf("rate = %d, want 240 tenths (24%%)", got)
	}
}

func TestMatchAnctRequiresPlus9TargetAndAllowsPlus10Booster(t *testing.T) {
	cat := Catalog{
		Unique: map[int]int{801: 41},
		Extra:  map[int]int{801: 2451},
		Pos:    map[int]int{900: 4},
		Effects: map[int][]content.BaseEffect{
			801: {{Eff: efItemLevel, Val: 1}},
			900: {{Eff: efItemLevel, Val: 5}},
		},
	}
	if got := MatchAnct(cat, []world.Item{{Index: 801}, {Index: 2441}}); got != 0 {
		t.Fatalf("unrefined target rate = %d, want 0", got)
	}
	items := []world.Item{
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 2441},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 230}}},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 230}}},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 230}}},
		{Index: 900, Effects: [3]world.Effect{{Effect: efSanc, Value: 230}}},
	}
	if got := MatchAnct(cat, items); got != 360 {
		t.Fatalf("+10 booster rate = %d, want 360 tenths (36%%)", got)
	}
}

func TestAnctBoosterRateByTierAndRefinement(t *testing.T) {
	want := [5][4]int{
		{4, 8, 20, 30},
		{6, 12, 30, 45},
		{8, 16, 40, 60},
		{10, 20, 50, 75},
		{12, 24, 60, 90},
	}
	for tier := 1; tier <= 5; tier++ {
		for offset, sanc := range []int{7, 8, 9, 10} {
			if got := anctBoosterRate(tier, sanc); got != want[tier-1][offset] {
				t.Errorf("tier %d +%d rate = %d, want %d", tier, sanc, got, want[tier-1][offset])
			}
		}
	}
}

func TestMatchAnctRejectsInvalid(t *testing.T) {
	cat := Catalog{Unique: map[int]int{100: 10}, Extra: map[int]int{100: 1}}
	if got := MatchAnct(cat, []world.Item{{Index: 100}, {Index: 2441}}); got != 0 {
		t.Errorf("bad nUnique rate = %d, want 0", got)
	}
}

func TestMatchAilynRequiresTwoPlus9ItemsSageAndEqualJewels(t *testing.T) {
	// Weapons use the legacy 192 slot mask and must be eligible, including
	// Anct weapons created by the preceding Compositor recipe.
	cat := Catalog{Pos: map[int]int{801: 192}}
	items := []world.Item{
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}, {Effect: 2, Value: 20}}},
		{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}, {Effect: 2, Value: 24}}},
		{Index: 1774},
		{Index: 2441}, {Index: 2441}, {Index: 2441}, {Index: 2441},
	}
	if got := MatchAilyn(cat, items); got != 50 {
		t.Fatalf("MatchAilyn() = %d, want 50", got)
	}
	items[6].Index = 2442
	if got := MatchAilyn(cat, items); got != 0 {
		t.Errorf("mixed jewels rate = %d, want 0", got)
	}
}

func TestAilynResultPreservesChosenItemAndRaisesOnlyRefinement(t *testing.T) {
	chosen := world.Item{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}, {Effect: 2, Value: 24}}}
	got := AilynResult([]world.Item{chosen})
	if got.Index != chosen.Index || got.Effects[1] != chosen.Effects[1] {
		t.Errorf("result did not preserve item details: %+v", got)
	}
	if level := refine.Level(got); level != 10 {
		t.Errorf("result refinement = %d, want 10", level)
	}
}

func TestMatchBlessedRefinementAndLevelChanges(t *testing.T) {
	cat := Catalog{Pos: map[int]int{801: 2}}
	target := world.Item{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 234}}} // +11
	items := []world.Item{
		target,
		{Index: 3338, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}}, {Index: 3338, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 3338, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}}, {Index: 3338, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
		{Index: 4043},
	}
	if got := MatchBlessedRefinement(cat, items); got != 400 {
		t.Fatalf("four +9 items at +11 rate = %d, want 400 tenths", got)
	}
	if got := BlessedRefinementResult(items); refine.Level(got) != 12 {
		t.Errorf("success level = %d, want 12", refine.Level(got))
	}
	if got := BlessedRefinementFailure(items); refine.Level(got) != 10 {
		t.Errorf("failure level = %d, want 10", refine.Level(got))
	}

	refine.Set(&items[0], 14, refine.Gem(items[0]))
	if got := MatchBlessedRefinement(cat, items); got != 100 {
		t.Errorf("four +9 items at +14 rate = %d, want 100 tenths", got)
	}
	refine.Set(&items[0], 15, refine.Gem(items[0]))
	if got := MatchBlessedRefinement(cat, items); got != 0 {
		t.Errorf("+15 rate = %d, want 0", got)
	}
	for i := 1; i <= 4; i++ {
		items[i].Effects[0].Value = 7
	}
	refine.Set(&items[0], 11, refine.Gem(items[0]))
	if got := MatchBlessedRefinement(cat, items); got != 280 {
		t.Errorf("four +7 items at +11 rate = %d, want 280 tenths", got)
	}
	items[5] = world.Item{Index: 413, Effects: [3]world.Effect{{Effect: 61, Value: 50}}}
	if got := MatchBlessedRefinement(cat, items); got != 0 {
		t.Errorf("Lac rate = %d, want 0", got)
	}
	items[5] = world.Item{Index: 4043}
	if got := MatchBlessedRefinement(cat, items); got != 280 {
		t.Errorf("protection emblem rate = %d, want 280 tenths", got)
	}
}

func TestMatchArchAdditionalAndResult(t *testing.T) {
	cat := Catalog{Pos: map[int]int{1644: 4, 1656: 4, 1661: 4}}
	source := world.Item{Index: 1644, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}, {Effect: 2, Value: 30}, {Effect: 7, Value: 7}}}
	target := world.Item{Index: 1656, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}}
	items := []world.Item{source, target, {Index: 3140}, {Index: 3140}, {Index: 3140}, {Index: 3140}}
	if got := MatchArchAdditional(cat, items); got != 33 {
		t.Fatalf("Teia transfer chance = %d, want 33", got)
	}
	got := ArchAdditionalResult(items)
	if got.Index != 1656 || refine.Level(got) != 7 || got.Effects[1] != source.Effects[1] || got.Effects[2] != source.Effects[2] {
		t.Errorf("transfer result = %+v, want Rake +7 with source additions", got)
	}
	items[0].Index, items[1].Index = 1661, 1656
	if got := MatchArchAdditional(cat, items); got != 45 {
		t.Errorf("Legionário transfer chance = %d, want 45", got)
	}
}

func TestMatchArchWeaponAdditionalAndResult(t *testing.T) {
	cat := Catalog{
		Pos: map[int]int{801: 4},
		Effects: map[int][]content.BaseEffect{
			801: {{Eff: efItemLevel, Val: 1}},
		},
	}
	source := world.Item{Index: 2543, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}, {Effect: 2, Value: 30}, {Effect: 7, Value: 7}}}
	target := world.Item{Index: 2551, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}}
	material := world.Item{Index: 801, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}}
	items := []world.Item{source, target, material}
	if got := MatchArchWeaponAdditional(cat, items); got != 30 {
		t.Fatalf("D weapon transfer chance = %d, want 30", got)
	}
	got := ArchWeaponAdditionalResult(items)
	if got.Index != target.Index || refine.Level(got) != 7 || got.Effects[1] != source.Effects[1] || got.Effects[2] != source.Effects[2] {
		t.Errorf("weapon transfer result = %+v, want Skytalos +7 with source additions", got)
	}
	items[0].Index = 2535 // Arco Mythril, C.
	if got := MatchArchWeaponAdditional(cat, items); got != 20 {
		t.Errorf("C weapon transfer chance = %d, want 20", got)
	}
	items[0].Index = 3621 // Arco Guardiao, E.
	if got := MatchArchWeaponAdditional(cat, items); got != 35 {
		t.Errorf("E weapon transfer chance = %d, want 35", got)
	}
	items[1].Index = 2791 // Hermai belongs to another family.
	if got := MatchArchWeaponAdditional(cat, items); got != 0 {
		t.Errorf("cross-family transfer chance = %d, want 0", got)
	}
}

// TestArchWeaponAdditionalMatrix keeps the approved weapon-family matrix
// explicit: a C/D/E source may transfer only to its matching Arch family.
func TestArchWeaponAdditionalMatrix(t *testing.T) {
	const material = 801
	cat := Catalog{
		Pos: map[int]int{material: 4},
		Effects: map[int][]content.BaseEffect{
			material: {{Eff: efItemLevel, Val: 1}},
		},
	}

	tests := []struct {
		name           string
		sourceC        int
		sourceD        int
		sourceE        int
		target         int
		wrongFamilyDst int
	}{
		{"Machado para Balmung", 2475, 2483, 3601, 2491, 2551},
		{"Arco para Skytalos", 2535, 2543, 3621, 2551, 2611},
		{"Garra para Khyrius", 2595, 2603, 3641, 2611, 2671},
		{"Lanca para Gleipir", 2655, 2663, 3661, 2671, 2731},
		{"Espada para Caliburn", 2715, 2723, 3681, 2731, 2791},
		{"Cruz para Hermai", 2775, 2783, 3701, 2791, 2859},
		{"Cajado Foema para Eirenus", 2835, 2843, 3725, 2863, 2895},
		{"Cajado espiritual para Neorion", 2851, 2855, 3721, 2859, 2935},
		{"Lamina dupla para Thrasytes", 2879, 2887, 3761, 2895, 2491},
		{"Martelo para Basileus", 2919, 2927, 3781, 2935, 2551},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, attempt := range []struct {
				name   string
				source int
				want   int
			}{
				{"C", tt.sourceC, 20},
				{"D", tt.sourceD, 30},
				{"E", tt.sourceE, 35},
			} {
				t.Run(attempt.name, func(t *testing.T) {
					items := []world.Item{
						{Index: int16(attempt.source), Effects: [3]world.Effect{{Effect: efSanc, Value: 9}, {Effect: 2, Value: 30}}},
						{Index: int16(tt.target + 3), Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
						{Index: material, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
					}
					if got := MatchArchWeaponAdditional(cat, items); got != attempt.want {
						t.Fatalf("chance = %d, want %d", got, attempt.want)
					}
				})
			}

			items := []world.Item{
				{Index: int16(tt.sourceD), Effects: [3]world.Effect{{Effect: efSanc, Value: 9}, {Effect: 2, Value: 30}}},
				{Index: int16(tt.wrongFamilyDst), Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
				{Index: material, Effects: [3]world.Effect{{Effect: efSanc, Value: 9}}},
			}
			if got := MatchArchWeaponAdditional(cat, items); got != 0 {
				t.Fatalf("cross-family chance = %d, want 0", got)
			}
		})
	}
}
