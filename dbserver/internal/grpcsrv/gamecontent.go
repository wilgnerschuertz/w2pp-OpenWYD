package grpcsrv

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

// GameContentStore is the PostgreSQL read surface for generic gameplay catalogs.
type GameContentStore interface {
	ListCombineRates(context.Context) ([]domain.CombineRate, error)
	ListRefineRates(context.Context) ([]domain.RefineRate, error)
	ListMobSpawnGenerators(context.Context) ([]domain.MobSpawnGenerator, error)
	ListStaticWorldItems(context.Context) ([]domain.StaticWorldItem, error)
	ListItemCatalogRows(context.Context) ([]string, error)
	ContentDocument(context.Context, string) (string, bool, error)
	ListMobBinaryTemplates(context.Context, string) ([]domain.MobBinaryTemplate, error)
}

func (s *GameContentServer) ListMobBinaryTemplates(ctx context.Context, req *dbv1.ListMobBinaryTemplatesRequest) (*dbv1.ListMobBinaryTemplatesResponse, error) {
	rows, err := s.store.ListMobBinaryTemplates(ctx, req.GetTemplateKind())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list binary templates: %v", err)
	}
	out := make([]*dbv1.MobBinaryTemplate, 0, len(rows))
	for _, x := range rows {
		out = append(out, &dbv1.MobBinaryTemplate{TemplateKey: x.Key, Body: x.Body})
	}
	return &dbv1.ListMobBinaryTemplatesResponse{Templates: out}, nil
}

func (s *GameContentServer) GetContentDocument(ctx context.Context, req *dbv1.GetContentDocumentRequest) (*dbv1.GetContentDocumentResponse, error) {
	body, found, err := s.store.ContentDocument(ctx, req.GetDocumentKey())
	if err != nil {
		return nil, status.Errorf(codes.Internal, "content document: %v", err)
	}
	return &dbv1.GetContentDocumentResponse{Body: body, Found: found}, nil
}

func (s *GameContentServer) ListItemCatalogRows(ctx context.Context, _ *dbv1.ListItemCatalogRowsRequest) (*dbv1.ListItemCatalogRowsResponse, error) {
	rows, err := s.store.ListItemCatalogRows(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list item catalog rows: %v", err)
	}
	return &dbv1.ListItemCatalogRowsResponse{SourceRows: rows}, nil
}

func (s *GameContentServer) ListStaticWorldItems(ctx context.Context, _ *dbv1.ListStaticWorldItemsRequest) (*dbv1.ListStaticWorldItemsResponse, error) {
	items, err := s.store.ListStaticWorldItems(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list static world items: %v", err)
	}
	out := make([]*dbv1.StaticWorldItem, 0, len(items))
	for _, item := range items {
		out = append(out, &dbv1.StaticWorldItem{ItemIndex: item.Index, PosX: item.X, PosY: item.Y, Rotate: item.Rotate})
	}
	return &dbv1.ListStaticWorldItemsResponse{Items: out}, nil
}

// GameContentServer exposes database-owned gameplay rate tables to tmServer.
type GameContentServer struct {
	dbv1.UnimplementedGameContentServiceServer
	store GameContentStore
}

// NewGameContent constructs the generic game-content configuration service.
func NewGameContent(s GameContentStore) *GameContentServer { return &GameContentServer{store: s} }

// ListCombineRates returns every combine-rate row.
func (s *GameContentServer) ListCombineRates(ctx context.Context, _ *dbv1.ListCombineRatesRequest) (*dbv1.ListCombineRatesResponse, error) {
	rates, err := s.store.ListCombineRates(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list combine rates: %v", err)
	}
	out := make([]*dbv1.CombineRate, 0, len(rates))
	for _, rate := range rates {
		out = append(out, &dbv1.CombineRate{Family: rate.Family, RateKey: rate.Key, SuccessRate: rate.SuccessRate})
	}
	return &dbv1.ListCombineRatesResponse{Rates: out}, nil
}

// ListRefineRates returns every refine-rate row.
func (s *GameContentServer) ListRefineRates(ctx context.Context, _ *dbv1.ListRefineRatesRequest) (*dbv1.ListRefineRatesResponse, error) {
	rates, err := s.store.ListRefineRates(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list refine rates: %v", err)
	}
	out := make([]*dbv1.RefineRate, 0, len(rates))
	for _, rate := range rates {
		out = append(out, &dbv1.RefineRate{Anvil: rate.Anvil, LevelIndex: rate.LevelIndex, SuccessRate: rate.SuccessRate})
	}
	return &dbv1.ListRefineRatesResponse{Rates: out}, nil
}

// ListMobSpawnGenerators returns every persisted NPCGener block.
func (s *GameContentServer) ListMobSpawnGenerators(ctx context.Context, _ *dbv1.ListMobSpawnGeneratorsRequest) (*dbv1.ListMobSpawnGeneratorsResponse, error) {
	generators, err := s.store.ListMobSpawnGenerators(ctx)
	if err != nil {
		return nil, status.Errorf(codes.Internal, "list mob spawn generators: %v", err)
	}
	out := make([]*dbv1.MobSpawnGenerator, 0, len(generators))
	for _, generator := range generators {
		row := &dbv1.MobSpawnGenerator{GeneratorId: generator.ID, LeaderTemplate: generator.LeaderTemplate, FollowerTemplate: generator.FollowerTemplate, MinuteGenerate: generator.MinuteGenerate, MaxNumMob: generator.MaxNumMob, MinGroup: generator.MinGroup, MaxGroup: generator.MaxGroup, Formation: generator.Formation, RouteType: generator.RouteType}
		for _, point := range generator.Waypoints {
			row.Waypoints = append(row.Waypoints, &dbv1.MobSpawnWaypoint{Waypoint: point.Waypoint, X: point.X, Y: point.Y, Range: point.Range, Wait: point.Wait})
		}
		for _, action := range generator.Actions {
			row.Actions = append(row.Actions, &dbv1.MobSpawnAction{Phase: action.Phase, ActionSlot: action.Slot, Action: action.Action})
		}
		out = append(out, row)
	}
	return &dbv1.ListMobSpawnGeneratorsResponse{Generators: out}, nil
}
