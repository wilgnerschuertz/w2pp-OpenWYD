package handler

import (
	"testing"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

func TestMovementRestrictionTrainingFieldGraduate(t *testing.T) {
	e := &world.Entity{Level: beginnerMortalExitLevel, ClassMaster: classMasterMortal}
	x, y, blocked := movementRestriction(e, 2100, 2000)
	if !blocked || x != trainingFieldExitX || y != trainingFieldExitY {
		t.Fatalf("graduate restriction = (%d,%d,%v), want training exit", x, y, blocked)
	}
}

func TestMovementRestrictionTrainingFieldBridgeRejectsGraduates(t *testing.T) {
	graduate := &world.Entity{Level: beginnerMortalExitLevel, ClassMaster: classMasterMortal}
	x, y, blocked := movementRestriction(graduate, 2112, 2065)
	if !blocked || x != trainingFieldExitX || y != trainingFieldExitY {
		t.Fatalf("graduate bridge restriction = (%d,%d,%v), want Armia return", x, y, blocked)
	}

	eligible := &world.Entity{Level: beginnerMortalMaxLevel, ClassMaster: classMasterMortal}
	if _, _, blocked := movementRestriction(eligible, 2112, 2065); blocked {
		t.Fatal("level 35 (client display) was blocked from the training-field bridge")
	}
}

func TestMovementRestrictionCoveiroRequiresAdmissionFlag(t *testing.T) {
	coveiro := quest256Steps[coveiroQuestStep]
	e := &world.Entity{}
	x, y, blocked := movementRestriction(e, coveiro.x, coveiro.y)
	if !blocked || x != 2100 || y != 2100 {
		t.Fatalf("unauthorised Coveiro restriction = (%d,%d,%v), want Armia", x, y, blocked)
	}
	e.QuestFlag = coveiro.flag
	if _, _, blocked := movementRestriction(e, coveiro.x, coveiro.y); blocked {
		t.Fatal("admitted Coveiro player was blocked")
	}
}

func TestGuildAreasRestrictNonOwner(t *testing.T) {
	for _, area := range guildAccessAreas {
		t.Run("zone", func(t *testing.T) {
			d := New(Config{})
			d.guildZones[area.zone].ChargeGuild = 77
			outsider := &world.Entity{Guild: 76}
			x, y, blocked := d.guildZoneMovementRestriction(outsider, area.x1, area.y1)
			if !blocked || world.Village(x, y) != area.returnCity {
				t.Fatalf("outsider result = (%d,%d,%v), want city %d return", x, y, blocked, area.returnCity)
			}
			owner := &world.Entity{Guild: 77}
			if _, _, blocked := d.guildZoneMovementRestriction(owner, area.x2, area.y2); blocked {
				t.Fatal("owner was blocked from guild area")
			}
			unguilded := New(Config{})
			x, y, blocked = unguilded.guildZoneMovementRestriction(outsider, area.x1, area.y1)
			if !blocked || world.Village(x, y) != area.returnCity {
				t.Fatal("area without owner must reject every entry")
			}
		})
	}
}
