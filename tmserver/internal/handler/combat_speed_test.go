package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestAttackHitCount(t *testing.T) {
	tests := []struct {
		name  string
		id    int
		aff   int32
		equip int32
		want  int
	}{
		{"199 percent remains one hit", 1, 149, 0, 1},
		{"200 percent sends two hits", 1, 150, 0, 2},
		{"500 percent remains two hits", 1, 450, 0, 2},
		{"2000 percent remains two hits", 1, 1950, 0, 2},
		{"equipment speed counts", 1, 0, 150, 2},
		{"npc speed remains one hit", world.MaxUser, 5000, 0, 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := &world.Entity{ID: tt.id, AffAttackSpeed: tt.aff, AttackSpeedBonus: tt.equip}
			if got := attackHitCount(e); got != tt.want {
				t.Fatalf("attackHitCount() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestEffectiveAttackSpeedIncludesDexDisplayTerm(t *testing.T) {
	e := &world.Entity{ID: 1, Dex: 590, AttackSpeedBonus: 151}
	if got := effectiveAttackSpeed(e); got != 237 {
		t.Fatalf("effectiveAttackSpeed() = %d, want 237", got)
	}
}

func TestSplitDamageByAttackSpeedTier(t *testing.T) {
	tests := []struct {
		damage, count int
		want          []int
	}{
		{100, 2, []int{50, 50}},
		{100, 3, []int{34, 33, 33}},
		{100, 4, []int{25, 25, 25, 25}},
	}
	for _, tt := range tests {
		got := splitDamage(tt.damage, tt.count)
		if len(got) != len(tt.want) {
			t.Fatalf("splitDamage(%d, %d) = %v, want %v", tt.damage, tt.count, got, tt.want)
		}
		for i := range got {
			if got[i] != tt.want[i] {
				t.Errorf("splitDamage(%d, %d) = %v, want %v", tt.damage, tt.count, got, tt.want)
				break
			}
		}
	}
}

func TestMeleeAt200AttackSpeedSendsTwoSixtyPercentDamageHits(t *testing.T) {
	addr, stop, w := startServerSkillsMob(t, skillCombatDB(0))
	defer stop()

	attacker := enterWorld(t, addr)
	defer attacker.Close()

	runInLoop(t, w, func() {
		// Base speed is 50%, so the +150 bonus puts this character at 200%.
		w.Entity(1).AffAttackSpeed = 150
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
		t.Errorf("split hits = %v, want two equal 60%% slices (at most one point apart)", hits)
	}
	runInLoop(t, w, func() {
		if got, want := w.Entity(world.MaxUser).HP, int32(50000)-hits[0]-hits[1]; got != want {
			t.Errorf("target HP = %d, want %d after both slices", got, want)
		}
	})
}
