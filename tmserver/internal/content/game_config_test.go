package content

import "testing"

func TestParseGameConfig(t *testing.T) {
	cfg, err := ParseGameConfig(`{"BILLING":{"FREEEXP":35,"POTIONCOUNT":10,"PARTYBONUS":100},"ETC_EVENT":{"DOUBLEMODE":2},"OTHER":{"PARTY_DIF":200,"PotionDelay":100}}`)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Billing.PartyBonus != 100 || cfg.Other.PartyDifference != 200 {
		t.Fatalf("unexpected config: %+v", cfg)
	}
}
