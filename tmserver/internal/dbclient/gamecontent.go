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

// FetchMobSpawnGenerators converts the persisted NPCGener rows back into the
// slot-indexed runtime representation. Sparse IDs are retained as blank slots:
// event constants refer to historical generator indexes.
func (c *GameContentSource) FetchMobSpawnGenerators(ctx context.Context) ([]content.NPCGenerator, bool, error) {
	resp, err := c.api.ListMobSpawnGenerators(ctx, &dbv1.ListMobSpawnGeneratorsRequest{})
	if err != nil {
		return nil, false, fmt.Errorf("dbclient: list mob spawn generators: %w", err)
	}
	if len(resp.GetGenerators()) == 0 {
		return nil, false, nil
	}
	maxID := int32(-1)
	for _, generator := range resp.GetGenerators() {
		if generator.GetGeneratorId() > maxID {
			maxID = generator.GetGeneratorId()
		}
	}
	if maxID < 0 {
		return nil, false, nil
	}
	gens := make([]content.NPCGenerator, maxID+1)
	for _, row := range resp.GetGenerators() {
		id := row.GetGeneratorId()
		if id < 0 {
			continue
		}
		generator := content.NPCGenerator{Leader: row.GetLeaderTemplate(), Follower: row.GetFollowerTemplate(), MinuteGenerate: int(row.GetMinuteGenerate()), MaxNumMob: int(row.GetMaxNumMob()), MinGroup: int(row.GetMinGroup()), MaxGroup: int(row.GetMaxGroup()), Formation: int(row.GetFormation()), RouteType: int(row.GetRouteType())}
		for _, point := range row.GetWaypoints() {
			index := point.GetWaypoint()
			if index < 0 || index >= 5 {
				continue
			}
			generator.SegX[index], generator.SegY[index] = int16(point.GetX()), int16(point.GetY())
			generator.SegRange[index], generator.SegWait[index] = int(point.GetRange()), int(point.GetWait())
		}
		for _, action := range row.GetActions() {
			slot := action.GetActionSlot()
			if slot < 0 || slot >= 4 {
				continue
			}
			switch action.GetPhase() {
			case "fight":
				generator.FightAction[slot] = action.GetAction()
			case "die":
				generator.DieAction[slot] = action.GetAction()
			}
		}
		gens[id] = generator
	}
	return gens, true, nil
}

func (c *GameContentSource) FetchStaticWorldItems(ctx context.Context) ([]content.InitItem, bool, error) {
	resp, err := c.api.ListStaticWorldItems(ctx, &dbv1.ListStaticWorldItemsRequest{})
	if err != nil {
		return nil, false, fmt.Errorf("dbclient: list static world items: %w", err)
	}
	if len(resp.GetItems()) == 0 {
		return nil, false, nil
	}
	out := make([]content.InitItem, 0, len(resp.GetItems()))
	for _, item := range resp.GetItems() {
		out = append(out, content.InitItem{Index: int16(item.GetItemIndex()), PosX: int16(item.GetPosX()), PosY: int16(item.GetPosY()), Rotate: int16(item.GetRotate())})
	}
	return out, true, nil
}

func (c *GameContentSource) FetchItemCatalog(ctx context.Context) (*content.ItemList, error) {
	resp, err := c.api.ListItemCatalogRows(ctx, &dbv1.ListItemCatalogRowsRequest{})
	if err != nil {
		return nil, fmt.Errorf("dbclient: list item catalog rows: %w", err)
	}
	if len(resp.GetSourceRows()) == 0 {
		return nil, fmt.Errorf("dbclient: item catalog is empty")
	}
	return content.NewItemListFromRows(resp.GetSourceRows())
}

func (c *GameContentSource) FetchCastleQuests(ctx context.Context) ([]content.CastleQuest, bool, error) {
	resp, err := c.api.GetContentDocument(ctx, &dbv1.GetContentDocumentRequest{DocumentKey: "castle_quest"})
	if err != nil {
		return nil, false, fmt.Errorf("dbclient: get castle quest document: %w", err)
	}
	if !resp.GetFound() {
		return nil, false, nil
	}
	quests, err := content.ParseCastleQuestsText(resp.GetBody())
	return quests, true, err
}

// FetchGameConfig returns the PostgreSQL-owned Prime gameConfig document.
func (c *GameContentSource) FetchGameConfig(ctx context.Context) (content.GameConfig, bool, error) {
	resp, err := c.api.GetContentDocument(ctx, &dbv1.GetContentDocumentRequest{DocumentKey: "game_config"})
	if err != nil {
		return content.GameConfig{}, false, fmt.Errorf("dbclient: get game config document: %w", err)
	}
	if !resp.GetFound() {
		return content.GameConfig{}, false, nil
	}
	cfg, err := content.ParseGameConfig(resp.GetBody())
	if err != nil {
		return content.GameConfig{}, false, err
	}
	return cfg, true, nil
}

func (c *GameContentSource) FetchMobBinaryTemplates(ctx context.Context, kind string) (map[string][]byte, bool, error) {
	resp, err := c.api.ListMobBinaryTemplates(ctx, &dbv1.ListMobBinaryTemplatesRequest{TemplateKind: kind})
	if err != nil {
		return nil, false, fmt.Errorf("dbclient: list %s templates: %w", kind, err)
	}
	if len(resp.GetTemplates()) == 0 {
		return nil, false, nil
	}
	out := make(map[string][]byte, len(resp.GetTemplates()))
	for _, row := range resp.GetTemplates() {
		if len(row.GetBody()) != content.BaseMobSize {
			return nil, false, fmt.Errorf("dbclient: template %s has invalid size", row.GetTemplateKey())
		}
		out[row.GetTemplateKey()] = row.GetBody()
	}
	return out, true, nil
}
