package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestIsHelperNPC(t *testing.T) {
	tests := []struct {
		name string
		npc  *world.Entity
		want bool
	}{
		{name: "Ajudante", npc: &world.Entity{Merchant: helperMerchant, TemplateName: "Ajudante"}, want: true},
		{name: "Ajudante generated suffix", npc: &world.Entity{Merchant: helperMerchant, TemplateName: "Ajudante__"}, want: true},
		{name: "other merchant 120 NPC", npc: &world.Entity{Merchant: helperMerchant, TemplateName: "Carbuncle_Wind"}, want: false},
		{name: "same name different merchant", npc: &world.Entity{Merchant: 121, TemplateName: "Ajudante"}, want: false},
		{name: "nil", npc: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isHelperNPC(tt.npc); got != tt.want {
				t.Errorf("isHelperNPC() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestHelperFoemaBuffEligible(t *testing.T) {
	tests := []struct {
		name string
		e    *world.Entity
		want bool
	}{
		{name: "Mortal at lower bound", e: &world.Entity{ClassMaster: classMasterMortal, Level: 1}, want: true},
		{name: "Mortal at upper bound", e: &world.Entity{ClassMaster: classMasterMortal, Level: helperMaxMortalLevel}, want: true},
		{name: "Mortal above upper bound", e: &world.Entity{ClassMaster: classMasterMortal, Level: helperMaxMortalLevel + 1}, want: false},
		{name: "Arch", e: &world.Entity{ClassMaster: classMasterArch, Level: 100}, want: false},
		{name: "nil", e: nil, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := helperFoemaBuffEligible(tt.e); got != tt.want {
				t.Errorf("helperFoemaBuffEligible() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestApplyHelperFoemaAffectsUsesLiveSkillData(t *testing.T) {
	d := New(Config{Spells: content.NewSkillData([]content.Spell{
		{Index: 41, AffectType: 2, AffectValue: 19, AffectTime: 10},
		{Index: 43, AffectType: 11, AffectValue: 28, AffectTime: 20},
		{Index: 44, AffectType: 9, AffectValue: 37, AffectTime: 30},
		{Index: 45, AffectType: 15, AffectValue: 46, AffectTime: 40},
	})})
	e := &world.Entity{ID: 1, ClassMaster: classMasterMortal, Level: 390}

	if !d.applyHelperFoemaAffects(e) {
		t.Fatal("applyHelperFoemaAffects() = false, want true")
	}
	for affectType, wantValue := range map[uint8]uint8{2: 19, 11: 28, 9: 37, 15: 46} {
		found := false
		for _, affect := range e.Affect {
			if affect.Type == affectType {
				found = true
				if affect.Value != wantValue || affect.Level != helperBuffMastery {
					t.Errorf("affect %d = value %d level %d, want value %d level %d", affectType, affect.Value, affect.Level, wantValue, helperBuffMastery)
				}
			}
		}
		if !found {
			t.Errorf("missing affect type %d", affectType)
		}
	}
}
