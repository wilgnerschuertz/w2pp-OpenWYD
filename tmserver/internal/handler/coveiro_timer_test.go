package handler

import (
	"testing"
	"time"
)

func TestCoveiroSecondsRemaining(t *testing.T) {
	loc := time.FixedZone("BRT", -3*60*60)
	for _, tt := range []struct {
		name string
		now  time.Time
		want int32
	}{
		{"before fifteen", time.Date(2026, 8, 11, 10, 14, 30, 0, loc), 30},
		{"after fifteen", time.Date(2026, 8, 11, 10, 15, 20, 0, loc), 14*60 + 40},
		{"at thirty", time.Date(2026, 8, 11, 10, 30, 0, 0, loc), 15 * 60},
		{"after forty-five", time.Date(2026, 8, 11, 10, 45, 1, 0, loc), 14*60 + 59},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := coveiroSecondsRemaining(tt.now); got != tt.want {
				t.Fatalf("remaining = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestIsCoveiroCloseMinute(t *testing.T) {
	for minute := 0; minute < 60; minute++ {
		got := isCoveiroCloseMinute(time.Date(2026, 8, 11, 10, minute, 0, 0, time.UTC))
		want := minute%15 == 0
		if got != want {
			t.Errorf("minute %d: got %v, want %v", minute, got, want)
		}
	}
}
