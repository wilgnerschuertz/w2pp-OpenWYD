package dbclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// MobDropSource reads the published monster drop snapshot.
type MobDropSource struct {
	api dbv1.MobRuleConfigServiceClient
}

// NewMobDropSource creates a drop source over dbServer's gRPC connection.
func NewMobDropSource(conn grpc.ClientConnInterface) *MobDropSource {
	return &MobDropSource{api: dbv1.NewMobRuleConfigServiceClient(conn)}
}

// Fetch groups active rules by concrete template file name.
func (c *MobDropSource) Fetch(ctx context.Context) (map[string][]world.DropRule, error) {
	resp, err := c.api.ListMobDropRules(ctx, &dbv1.ListMobDropRulesRequest{})
	if err != nil {
		return nil, fmt.Errorf("dbclient: list mob drop rules: %w", err)
	}
	out := make(map[string][]world.DropRule)
	for _, r := range resp.GetRules() {
		if !r.GetEnabled() || r.GetRateDivisor() <= 0 || r.GetItemIndex() <= 0 {
			continue
		}
		out[r.GetTemplateName()] = append(out[r.GetTemplateName()], world.DropRule{RateDivisor: r.GetRateDivisor(), Item: world.Item{Index: int16(r.GetItemIndex()), Effects: [3]world.Effect{{Effect: uint8(r.GetEff1()), Value: uint8(r.GetEffv1())}, {Effect: uint8(r.GetEff2()), Value: uint8(r.GetEffv2())}, {Effect: uint8(r.GetEff3()), Value: uint8(r.GetEffv3())}}}})
	}
	return out, nil
}
