package content

import (
	"encoding/json"
	"fmt"
)

// GameConfig is the PostgreSQL-owned subset of Prime's gameConfig.json used by
// the game loop. Zero values are rejected for percentage rules so a malformed
// administrator edit cannot silently disable gameplay rewards.
type GameConfig struct {
	Billing struct {
		FreeExp     int64 `json:"FREEEXP"`
		PotionCount int64 `json:"POTIONCOUNT"`
		PartyBonus  int64 `json:"PARTYBONUS"`
	} `json:"BILLING"`
	EtcEvent struct {
		DoubleMode int64 `json:"DOUBLEMODE"`
	} `json:"ETC_EVENT"`
	Other struct {
		PartyDifference int64 `json:"PARTY_DIF"`
		PotionDelay     int64 `json:"PotionDelay"`
	} `json:"OTHER"`
}

// ParseGameConfig validates the configuration document imported from Prime.
func ParseGameConfig(body string) (GameConfig, error) {
	var cfg GameConfig
	if err := json.Unmarshal([]byte(body), &cfg); err != nil {
		return GameConfig{}, fmt.Errorf("parse game config: %w", err)
	}
	if cfg.Billing.PartyBonus <= 0 || cfg.Billing.PartyBonus > 500 {
		return GameConfig{}, fmt.Errorf("parse game config: PARTYBONUS must be in 1..500")
	}
	if cfg.Other.PartyDifference <= 0 || cfg.Other.PartyDifference > 1000 {
		return GameConfig{}, fmt.Errorf("parse game config: PARTY_DIF must be in 1..1000")
	}
	if cfg.Billing.PotionCount < 0 || cfg.Billing.FreeExp < 0 || cfg.Other.PotionDelay < 0 {
		return GameConfig{}, fmt.Errorf("parse game config: negative value")
	}
	return cfg, nil
}
