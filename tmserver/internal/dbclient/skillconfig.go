package dbclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
)

// SkillSource reads the server-authoritative skill catalog from dbServer.
type SkillSource struct {
	api dbv1.SkillConfigServiceClient
}

// NewSkillSource wraps a dbServer connection as a skill catalog source.
func NewSkillSource(conn grpc.ClientConnInterface) *SkillSource {
	return &SkillSource{api: dbv1.NewSkillConfigServiceClient(conn)}
}

// Fetch converts the database snapshot into the gameplay catalog used by every
// cast handler. SkillData.csv is intentionally not consulted at this point.
func (c *SkillSource) Fetch(ctx context.Context) (*content.SkillData, error) {
	resp, err := c.api.ListSkillDefinitions(ctx, &dbv1.ListSkillDefinitionsRequest{})
	if err != nil {
		return nil, fmt.Errorf("dbclient: list skill definitions: %w", err)
	}
	spells := make([]content.Spell, 0, len(resp.GetSkills()))
	for _, d := range resp.GetSkills() {
		spells = append(spells, content.Spell{
			Index: int(d.GetSkillIndex()), SkillPoint: int(d.GetSkillPoint()), TargetType: int(d.GetTargetType()),
			ManaSpent: int(d.GetManaSpent()), Delay: int(d.GetDelay()), Range: int(d.GetRange()),
			InstanceType: int(d.GetInstanceType()), InstanceValue: int(d.GetInstanceValue()), TickType: int(d.GetTickType()),
			TickValue: int(d.GetTickValue()), AffectType: int(d.GetAffectType()), AffectValue: int(d.GetAffectValue()),
			AffectTime: int(d.GetAffectTime()), InstanceAttribute: int(d.GetInstanceAttribute()), TickAttribute: int(d.GetTickAttribute()),
			Aggressive: int(d.GetAggressive()), MaxTarget: int(d.GetMaxTarget()), BParty: int(d.GetPartyWide()),
			AffectResist: int(d.GetAffectResist()), Passive: int(d.GetPassive()), Name: d.GetName(),
		})
	}
	if len(spells) == 0 {
		return nil, fmt.Errorf("dbclient: skill catalog is empty")
	}
	return content.NewSkillData(spells), nil
}
