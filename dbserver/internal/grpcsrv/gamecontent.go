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
