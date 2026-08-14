// Package combine holds the refine/combine success roll as a pure function
// (game-rules.md §3.1, _MSG_CombineItem.cpp:80-84). It is the parity-critical
// economy constant shared by all ~9 combine variants.
package combine

// Rand is the minimal RNG; *rng.MSVC satisfies it (Intn(n) == C rand()%n).
type Rand interface {
	Intn(n int) int
}

// Roll constants (_MSG_CombineItem.cpp:80-82).
const (
	RollModulo       = 115 // rand() % 115
	FlattenThreshold = 100 // values >= 100 ...
	FlattenAmount    = 15  // ... are reduced by 15 (so 100..114 → 85..99)
)

// Roll performs the combine luck roll against a recipe rate (0..100). It returns
// the (flattened) roll value and whether it succeeded.
//
// The flattening makes results 85..99 TWICE as likely as 0..84 (they come from
// both the original 85..99 and the reduced 100..114). This exact distribution is
// part of the economy and must NOT be replaced with rand()%100.
func Roll(r Rand, rate int) (value int, success bool) {
	_, value, success = RollDetailed(r, rate)
	return value, success
}

// RollDetailed is Roll with the original rand()%115 result preserved for UI
// feedback. Raw is transformed into Value when it is in the legacy 100..114
// range; game success must always use Value, never Raw.
func RollDetailed(r Rand, rate int) (raw, value int, success bool) {
	raw = r.Intn(RollModulo)
	value = raw
	if value >= FlattenThreshold {
		value -= FlattenAmount
	}
	return raw, value, value <= rate
}

// RollTenths performs an exact percentage roll with a rate in tenths of one
// percent. It is intentionally separate from Roll: the Go Compositor uses
// fractional chances (for example 4.5%) while legacy combine families retain
// their original 115/-15 distribution.
func RollTenths(r Rand, rate int) (value int, success bool) {
	if rate <= 0 {
		return 0, false
	}
	if rate > 1000 {
		rate = 1000
	}
	v := r.Intn(1000)
	return v, v < rate
}

// Odin roll constants (_MSG_CombineItemOdin.cpp:124-129): a distinct fold
// from the base Roll — rand()%199, then values over 100 drop by 99. NOT the
// same distribution as Roll's 115/-15 fold; the two must not be confused.
const (
	OdinRollModulo    = 199
	OdinFlattenAbove  = 100
	OdinFlattenAmount = 99
)

// RollOdin performs the Odin family's luck roll (_MSG_CombineItemOdin.cpp:125-129).
// Unlike Roll, the caller compares the result against a recipe-specific rate
// itself (each Odin branch computes its own threshold), so this only returns
// the folded value.
func RollOdin(r Rand) int {
	v := r.Intn(OdinRollModulo)
	if v > OdinFlattenAbove {
		v -= OdinFlattenAmount
	}
	return v
}
