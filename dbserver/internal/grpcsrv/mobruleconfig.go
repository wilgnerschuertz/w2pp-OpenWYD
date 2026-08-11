package grpcsrv

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// MobRuleConfigStore is the published monster-rule read surface.
type MobRuleConfigStore interface {
	ListMobDropRules(context.Context) ([]domain.MobDropRule, error)
	ListMobBehaviorRules(context.Context) ([]domain.MobBehaviorRule, error)
}

// ListMobBehaviorRules returns the published AI settings.
func (s *MobRuleConfigServer) ListMobBehaviorRules(ctx context.Context, _ *dbv1.ListMobBehaviorRulesRequest) (*dbv1.ListMobBehaviorRulesResponse, error) {
	rules, err := s.store.ListMobBehaviorRules(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list mob behavior rules: %v", err)
	}
	out := make([]*dbv1.MobBehaviorRule, 0, len(rules))
	for _, r := range rules {
		out = append(out, &dbv1.MobBehaviorRule{TemplateName: r.TemplateName, AggroRadius: int32(r.AggroRadius), LeashRadius: int32(r.LeashRadius), MoveIntervalMs: r.MoveIntervalMS, RespawnDelayMs: r.RespawnDelayMS, Enabled: r.Enabled})
	}
	return &dbv1.ListMobBehaviorRulesResponse{Rules: out}, nil
}

// MobRuleConfigServer exposes database-owned monster loot rules to tmServer.
type MobRuleConfigServer struct {
	dbv1.UnimplementedMobRuleConfigServiceServer
	store MobRuleConfigStore
}

// NewMobRuleConfig constructs the monster-rule service.
func NewMobRuleConfig(s MobRuleConfigStore) *MobRuleConfigServer {
	return &MobRuleConfigServer{store: s}
}

// ListMobDropRules returns every published rule in a deterministic order.
func (s *MobRuleConfigServer) ListMobDropRules(ctx context.Context, _ *dbv1.ListMobDropRulesRequest) (*dbv1.ListMobDropRulesResponse, error) {
	rules, err := s.store.ListMobDropRules(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list mob drop rules: %v", err)
	}
	out := make([]*dbv1.MobDropRule, 0, len(rules))
	for _, r := range rules {
		out = append(out, &dbv1.MobDropRule{TemplateName: r.TemplateName, Slot: int32(r.Slot), ItemIndex: r.ItemIndex, Eff1: int32(r.Eff1), Effv1: int32(r.EffV1), Eff2: int32(r.Eff2), Effv2: int32(r.EffV2), Eff3: int32(r.Eff3), Effv3: int32(r.EffV3), RateDivisor: r.RateDivisor, ChanceBps: r.ChanceBPS, Enabled: r.Enabled})
	}
	return &dbv1.ListMobDropRulesResponse{Rules: out}, nil
}
