package store

import (
	"testing"
	"time"
)

func TestAccountAuthBlocked(t *testing.T) {
	now := time.Date(2026, time.August, 10, 12, 0, 0, 0, time.UTC)
	future := now.Add(3 * time.Hour)
	past := now.Add(-time.Second)

	for _, test := range []struct {
		name string
		auth AccountAuth
		want bool
	}{
		{name: "not banned", want: false},
		{name: "permanent", auth: AccountAuth{IsBlocked: true}, want: true},
		{name: "temporary active", auth: AccountAuth{BlockedUntil: &future}, want: true},
		{name: "temporary expired", auth: AccountAuth{BlockedUntil: &past}, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := test.auth.Blocked(now); got != test.want {
				t.Fatalf("Blocked() = %v, want %v", got, test.want)
			}
		})
	}
}
