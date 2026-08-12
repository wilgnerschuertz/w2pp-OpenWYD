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

func TestAzranGuildAreaRestrictsNonOwner(t *testing.T) {
	d := New(Config{})
	d.guildZones[1].ChargeGuild = 77
	area := guildAccessAreas[0]
	outsider := &world.Entity{Guild: 76}
	x, y, blocked := d.guildZoneMovementRestriction(outsider, area.x1, area.y1)
	if !blocked || world.Village(x, y) != 1 {
		t.Fatalf("outsider result = (%d,%d,%v), want Azran return", x, y, blocked)
	}
	owner := &world.Entity{Guild: 77}
	if _, _, blocked := d.guildZoneMovementRestriction(owner, area.x2, area.y2); blocked {
		t.Fatal("Azran owner was blocked from guild area")
	}
	unguilded := New(Config{})
	x, y, blocked = unguilded.guildZoneMovementRestriction(outsider, area.x1, area.y1)
	if !blocked || world.Village(x, y) != 1 {
		t.Fatal("area without owner must reject every entry")
	}
}
