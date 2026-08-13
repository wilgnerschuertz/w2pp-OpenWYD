package dbclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/mobstat"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

// LiveRules is one coherent snapshot of every database-owned gameplay rule.
type LiveRules struct {
	Catalog       *content.ItemList
	Combine       *content.CompRate
	Sanc          *content.SancRate
	HasRates      bool
	Spells        *content.SkillData
	Drops         map[string][]world.DropRule
	Behaviors     map[string]world.BehaviorRule
	Stats         map[string]mobstat.Override
	Generators    []content.NPCGenerator
	HasGenerators bool
	// RuntimeGenerators is built off-loop by the TM, because loading the binary
	// NPC templates belongs to its mounted content tree rather than dbServer.
	RuntimeGenerators []*world.Generator
	StaticItems       []content.InitItem
	HasStaticItems    bool
}

// LiveRuleSource polls the shared version and retrieves live gameplay snapshots.
type LiveRuleSource struct {
	conn grpc.ClientConnInterface
	npc  dbv1.NpcConfigServiceClient
}

func NewLiveRuleSource(conn grpc.ClientConnInterface) *LiveRuleSource {
	return &LiveRuleSource{conn: conn, npc: dbv1.NewNpcConfigServiceClient(conn)}
}
func (s *LiveRuleSource) Version(ctx context.Context) (int64, error) {
	r, err := s.npc.NpcConfigVersion(ctx, &dbv1.NpcConfigVersionRequest{})
	if err != nil {
		return 0, fmt.Errorf("dbclient: live rule version: %w", err)
	}
	return r.GetVersion(), nil
}
func (s *LiveRuleSource) Fetch(ctx context.Context) (LiveRules, error) {
	catalog, err := NewGameContentSource(s.conn).FetchItemCatalog(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	combine, sanc, hasRates, err := NewGameContentSource(s.conn).Fetch(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	spells, err := NewSkillSource(s.conn).Fetch(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	drops, err := NewMobDropSource(s.conn).Fetch(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	behaviors, err := NewMobBehaviorSource(s.conn).Fetch(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	stats, err := NewMobStatSource(s.conn).Fetch(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	contentSource := NewGameContentSource(s.conn)
	generators, hasGenerators, err := contentSource.FetchMobSpawnGenerators(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	staticItems, hasStaticItems, err := contentSource.FetchStaticWorldItems(ctx)
	if err != nil {
		return LiveRules{}, err
	}
	return LiveRules{Catalog: catalog, Combine: combine, Sanc: sanc, HasRates: hasRates, Spells: spells, Drops: drops, Behaviors: behaviors, Stats: stats, Generators: generators, HasGenerators: hasGenerators, StaticItems: staticItems, HasStaticItems: hasStaticItems}, nil
}
