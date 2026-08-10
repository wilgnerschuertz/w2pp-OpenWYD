package dbclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// MobBehaviorSource reads the database-owned AI snapshot.
type MobBehaviorSource struct {
	api dbv1.MobRuleConfigServiceClient
}

// NewMobBehaviorSource wraps a dbServer connection.
func NewMobBehaviorSource(conn grpc.ClientConnInterface) *MobBehaviorSource {
	return &MobBehaviorSource{api: dbv1.NewMobRuleConfigServiceClient(conn)}
}

// Fetch maps active rules by concrete template name.
func (c *MobBehaviorSource) Fetch(ctx context.Context) (map[string]world.BehaviorRule, error) {
	resp, err := c.api.ListMobBehaviorRules(ctx, &dbv1.ListMobBehaviorRulesRequest{})
	if err != nil {
		return nil, fmt.Errorf("dbclient: list mob behavior rules: %w", err)
	}
	out := make(map[string]world.BehaviorRule)
	for _, r := range resp.GetRules() {
		if r.GetEnabled() {
			out[r.GetTemplateName()] = world.BehaviorRule{AggroRadius: int16(r.GetAggroRadius()), LeashRadius: int16(r.GetLeashRadius()), MoveIntervalMS: r.GetMoveIntervalMs(), RespawnDelayMS: r.GetRespawnDelayMs()}
		}
	}
	return out, nil
}
