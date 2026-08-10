package dbclient

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	dbv1 "github.com/jeanluca/w2pp-openwyd/api/db/v1"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
)

// GameContentSource reads database-owned combination and refinement rates.
type GameContentSource struct {
	api dbv1.GameContentServiceClient
}

// NewGameContentSource wraps a dbServer connection as a gameplay-rate source.
func NewGameContentSource(conn grpc.ClientConnInterface) *GameContentSource {
	return &GameContentSource{api: dbv1.NewGameContentServiceClient(conn)}
}

// Fetch returns a complete rate snapshot. An empty catalog means this is an
// older installation and lets the caller retain the file compatibility fallback.
func (c *GameContentSource) Fetch(ctx context.Context) (*content.CompRate, *content.SancRate, bool, error) {
	combine, err := c.api.ListCombineRates(ctx, &dbv1.ListCombineRatesRequest{})
	if err != nil {
		return nil, nil, false, fmt.Errorf("dbclient: list combine rates: %w", err)
	}
	refine, err := c.api.ListRefineRates(ctx, &dbv1.ListRefineRatesRequest{})
	if err != nil {
		return nil, nil, false, fmt.Errorf("dbclient: list refine rates: %w", err)
	}
	if len(combine.GetRates()) == 0 || len(refine.GetRates()) == 0 {
		return nil, nil, false, nil
	}

	combineEntries := make([]content.CompRateEntry, 0, len(combine.GetRates()))
	for _, rate := range combine.GetRates() {
		combineEntries = append(combineEntries, content.CompRateEntry{
			Family: rate.GetFamily(), Key: rate.GetRateKey(), Rate: int(rate.GetSuccessRate()),
		})
	}
	refineEntries := make([]content.SancRateEntry, 0, len(refine.GetRates()))
	for _, rate := range refine.GetRates() {
		refineEntries = append(refineEntries, content.SancRateEntry{
			Anvil: rate.GetAnvil(), Index: int(rate.GetLevelIndex()), Rate: int(rate.GetSuccessRate()),
		})
	}
	return content.NewCompRate(combineEntries), content.NewSancRate(refineEntries), true, nil
}
