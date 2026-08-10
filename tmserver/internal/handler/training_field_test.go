package handler

import "testing"

func TestTrainingFieldGraduateUsesClientVisibleLevelBoundary(t *testing.T) {
	tests := []struct {
		name        string
		level       int
		classMaster uint8
		want        bool
	}{
		{name: "displayed level 35 remains in field", level: 34, classMaster: classMasterMortal, want: false},
		{name: "displayed level 36 exits field", level: 35, classMaster: classMasterMortal, want: true},
		{name: "legacy zero class master is treated as mortal", level: 35, classMaster: 0, want: true},
		{name: "arch does not use beginner exit", level: 35, classMaster: classMasterArch, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := trainingFieldGraduate(tt.level, tt.classMaster); got != tt.want {
				t.Fatalf("trainingFieldGraduate(%d, %d) = %v, want %v", tt.level, tt.classMaster, got, tt.want)
			}
		})
	}
}

func TestTrainingFieldContainsRegionBounds(t *testing.T) {
	for _, point := range [][2]int16{
		{trainingFieldMinX, trainingFieldMinY},
		{beginnerMortalSpawnX, beginnerMortalSpawnY},
		{trainingFieldMaxX, trainingFieldMaxY},
	} {
		if !trainingFieldContains(point[0], point[1]) {
			t.Fatalf("training field should include %d,%d", point[0], point[1])
		}
	}
	if trainingFieldContains(trainingFieldMaxX+1, trainingFieldMaxY) {
		t.Fatal("training field includes point beyond its east boundary")
	}
}
