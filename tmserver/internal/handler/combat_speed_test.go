package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestHasDoubleMeleeHit(t *testing.T) {
	tests := []struct {
		name string
		id   int
		aff  int32
		want bool
	}{
		{"exactly 200 percent does not split", 1, 150, false},
		{"above 200 percent splits", 1, 151, true},
		{"npc speed does not split", world.MaxUser, 500, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &world.Entity{ID: tt.id, AffAttackSpeed: tt.aff}
			if got := hasDoubleMeleeHit(e); got != tt.want {
				t.Fatalf("hasDoubleMeleeHit() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSplitDamage(t *testing.T) {
	tests := []struct {
		damage        int
		first, second int
	}{
		{0, 0, 0},
		{1, 1, 0},
		{1000, 500, 500},
		{1001, 500, 501},
	}

	for _, tt := range tests {
		first, second := splitDamage(tt.damage)
		if first != tt.first || second != tt.second {
			t.Errorf("splitDamage(%d) = (%d, %d), want (%d, %d)", tt.damage, first, second, tt.first, tt.second)
		}
		if first+second != tt.damage {
			t.Errorf("splitDamage(%d) total = %d, want %d", tt.damage, first+second, tt.damage)
		}
	}
}

func TestMeleeAbove200AttackSpeedSendsTwoHalfDamageHits(t *testing.T) {
	addr, stop, w := startServerSkillsMob(t, skillCombatDB(0))
	defer stop()

	attacker := enterWorld(t, addr)
	defer attacker.Close()

	runInLoop(t, w, func() {
		// Base speed is 50%, so the +151 bonus puts this character at 201%.
		w.Entity(1).AffAttackSpeed = 151
	})

	attackFrame(t, attacker, serverTime, world.MaxUser, 0)

	hits := make([]int32, 0, 2)
	for range 2 {
		ty, payload, ok := readMaybe(t, attacker)
		if !ok || ty != protocol.MsgAttack {
			t.Fatalf("target got %#x ok=%v, want a MsgAttack hit", ty, ok)
		}
		var body protocol.MsgAttackBody
		if err := body.Decode(payload); err != nil {
			t.Fatal(err)
		}
		if len(body.Dam) != 1 || body.Dam[0].TargetID != world.MaxUser {
			t.Fatalf("Dam = %+v, want a single hit on the mob", body.Dam)
		}
		hits = append(hits, body.Dam[0].Damage)
	}

	if hits[0] <= 0 || hits[1] <= 0 {
		t.Fatalf("split hits = %v, want two positive damage values", hits)
	}
	if hits[0] > hits[1]+1 || hits[1] > hits[0]+1 {
		t.Errorf("split hits = %v, want equal halves (at most one point apart)", hits)
	}
	runInLoop(t, w, func() {
		if got, want := w.Entity(world.MaxUser).HP, int32(50000)-hits[0]-hits[1]; got != want {
			t.Errorf("target HP = %d, want %d after both halves", got, want)
		}
	})
}
