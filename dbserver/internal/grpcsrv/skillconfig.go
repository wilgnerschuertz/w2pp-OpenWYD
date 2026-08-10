package grpcsrv

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// SkillConfigStore is the read surface for the server-authoritative skill catalog.
type SkillConfigStore interface {
	ListSkillDefinitions(context.Context) ([]domain.SkillDefinition, error)
}

// SkillConfigServer exposes skill rules to tmServer; client files are visual only.
type SkillConfigServer struct {
	dbv1.UnimplementedSkillConfigServiceServer
	store SkillConfigStore
}

// NewSkillConfig constructs the skill configuration service.
func NewSkillConfig(s SkillConfigStore) *SkillConfigServer { return &SkillConfigServer{store: s} }

// ListSkillDefinitions returns the complete catalog.
func (s *SkillConfigServer) ListSkillDefinitions(ctx context.Context, _ *dbv1.ListSkillDefinitionsRequest) (*dbv1.ListSkillDefinitionsResponse, error) {
	defs, err := s.store.ListSkillDefinitions(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list skill definitions: %v", err)
	}
	out := make([]*dbv1.SkillDefinition, 0, len(defs))
	for _, d := range defs {
		out = append(out, &dbv1.SkillDefinition{SkillIndex: int32(d.Index), SkillPoint: int32(d.SkillPoint), TargetType: int32(d.TargetType), ManaSpent: int32(d.ManaSpent), Delay: int32(d.Delay), Range: int32(d.Range), InstanceType: int32(d.InstanceType), InstanceValue: int32(d.InstanceValue), TickType: int32(d.TickType), TickValue: int32(d.TickValue), AffectType: int32(d.AffectType), AffectValue: int32(d.AffectValue), AffectTime: int32(d.AffectTime), InstanceAttribute: int32(d.InstanceAttribute), TickAttribute: int32(d.TickAttribute), Aggressive: int32(d.Aggressive), MaxTarget: int32(d.MaxTarget), PartyWide: int32(d.PartyWide), AffectResist: int32(d.AffectResist), Passive: int32(d.Passive), Name: d.Name})
	}
	return &dbv1.ListSkillDefinitionsResponse{Skills: out}, nil
}
