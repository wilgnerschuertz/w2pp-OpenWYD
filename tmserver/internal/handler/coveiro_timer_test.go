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

func TestQuest256ExpiryCapsEveryAdmissionAtFifteenMinutes(t *testing.T) {
	loc := time.FixedZone("BRT", -3*60*60)
	now := time.Date(2026, 8, 12, 10, 17, 30, 0, loc)

	for _, step := range quest256Steps[1:] {
		if got, want := quest256ExpiresAt(step, now), now.Add(15*time.Minute); !got.Equal(want) {
			t.Fatalf("quest %d expiry = %v, want %v", step.flag, got, want)
		}
	}

	// Coveiro preserves its announced 15-minute wall-window: admission at 10:17
	// ends at 10:30, never at the former 30-minute maximum.
	if got, want := quest256ExpiresAt(quest256Steps[coveiroQuestStep], now), time.Date(2026, 8, 12, 10, 30, 0, 0, loc); !got.Equal(want) {
		t.Fatalf("coveiro expiry = %v, want %v", got, want)
	}
}

func TestQuest256RuntimeKeyRoundTrip(t *testing.T) {
	for _, step := range quest256Steps {
		got, ok := quest256StepForRuntimeKey(quest256RuntimeKey(step))
		if !ok || got.flag != step.flag {
			t.Fatalf("runtime key for quest %d did not resolve", step.flag)
		}
	}
	if _, ok := quest256StepForRuntimeKey("quest256-99"); ok {
		t.Fatal("unknown runtime key was accepted")
	}
}
