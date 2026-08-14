package combine

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/rng"
)

type fixedRand struct{ v int }

func (f fixedRand) Intn(int) int { return f.v }

func TestRollExact(t *testing.T) {
	tests := []struct {
		roll, rate int
		wantValue  int
		wantOK     bool
	}{
		{41, 50, 41, true},   // 41 <= 50
		{41, 30, 41, false},  // 41 > 30
		{99, 99, 99, true},   // no flatten
		{100, 85, 85, true},  // flattened to 85
		{114, 99, 99, true},  // flattened to 99
		{114, 98, 99, false}, // flattened 99 > 98
	}
	for _, tt := range tests {
		v, ok := Roll(fixedRand{tt.roll}, tt.rate)
		if v != tt.wantValue || ok != tt.wantOK {
			t.Errorf("Roll(%d, rate %d) = (%d,%v), want (%d,%v)", tt.roll, tt.rate, v, ok, tt.wantValue, tt.wantOK)
		}
	}
}

// TestRollWithLCG ties to the real stream: first rand 41 ⇒ value 41.
func TestRollDetailedRetainsLegacyRawValue(t *testing.T) {
	raw, value, success := RollDetailed(fixedRand{100}, 84)
	if raw != 100 || value != 85 || success {
		t.Fatalf("RollDetailed(100, 84) = (%d, %d, %v), want (100, 85, false)", raw, value, success)
	}
}

func TestRollWithLCG(t *testing.T) {
	if v, ok := Roll(rng.New(), 50); v != 41 || !ok {
		t.Errorf("Roll(LCG, 50) = (%d,%v), want (41,true)", v, ok)
	}
}

func TestRollTenths(t *testing.T) {
	for _, tt := range []struct {
		roll, rate int
		want       bool
	}{
		{79, 80, true},  // 7.9% succeeds at an 8.0% threshold.
		{80, 80, false}, // threshold is exclusive, so this remains exactly 8.0%.
		{449, 450, true},
		{450, 450, false},
	} {
		if _, got := RollTenths(fixedRand{tt.roll}, tt.rate); got != tt.want {
			t.Errorf("RollTenths(%d, %d) success = %v, want %v", tt.roll, tt.rate, got, tt.want)
		}
	}
}

// TestRollDistribution validates the flattening: over many samples, values 85..99
// occur ~2x as often per value as 0..84, and nothing lands in 100..114.
func TestRollDistribution(t *testing.T) {
	const n = 300000
	r := rng.New()
	var counts [RollModulo]int
	for i := 0; i < n; i++ {
		v, _ := Roll(r, 0) // rate irrelevant; we only inspect the value
		if v >= 100 {
			t.Fatalf("value %d landed in the flattened range [100,114]", v)
		}
		counts[v]++
	}
	low := 0
	for v := 0; v < 85; v++ {
		low += counts[v]
	}
	high := 0
	for v := 85; v < 100; v++ {
		high += counts[v]
	}
	lowPer := float64(low) / 85
	highPer := float64(high) / 15
	ratio := highPer / lowPer
	if ratio < 1.8 || ratio > 2.2 {
		t.Errorf("per-value ratio high/low = %.3f, want ~2.0", ratio)
	}
}
