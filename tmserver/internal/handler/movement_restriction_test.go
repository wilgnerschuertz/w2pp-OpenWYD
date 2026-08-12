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
