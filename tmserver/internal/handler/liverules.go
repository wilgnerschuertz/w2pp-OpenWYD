package handler

import (
	"context"
	"time"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/dbclient"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/mobstat"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

const liveRulePollPeriod = 5

// pollLiveRules refreshes server-owned gameplay rules without blocking the
// world loop. Every successful publication is announced as exactly "!!!".
func (d *Dispatcher) pollLiveRules(w *world.World) {
	if d.liveRules == nil || d.liveRulePolling || d.tickCount%liveRulePollPeriod != 0 {
		return
	}
	known := d.liveRuleVersion
	d.liveRulePolling = true
	w.GoDetached(func() func(*world.World) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		version, err := d.liveRules.Version(ctx)
		if err != nil {
			return func(*world.World) {
				d.liveRulePolling = false
				d.log.Warn("live rule version poll failed", "err", err)
			}
		}
		// The first poll establishes the boot snapshot's version. It is not a
		// publication and therefore must not show a notice after every restart.
		if known == 0 || version == known {
			return func(*world.World) {
				d.liveRuleVersion = version
				d.liveRulePolling = false
			}
		}
		snap, err := d.liveRules.Fetch(ctx)
		if err != nil {
			return func(*world.World) {
				d.liveRulePolling = false
				d.log.Warn("live rule reload failed", "err", err)
			}
		}
		if snap.HasGenerators && d.buildGenerators != nil {
			generators, buildErr := d.buildGenerators(snap.Generators, snap.Drops, snap.Behaviors, snap.Stats)
			if buildErr != nil {
				return func(*world.World) {
					d.liveRulePolling = false
					d.log.Warn("live generator reload failed", "err", buildErr)
				}
			}
			snap.RuntimeGenerators = generators
		}
		return func(w *world.World) {
			d.applyLiveRules(w, version, snap)
			d.liveRulePolling = false
		}
	})
}

func (d *Dispatcher) applyLiveRules(w *world.World, version int64, snap dbclient.LiveRules) {
	// Replace every catalog-derived map as one loop-owned publication. Existing
	// equipment is recalculated before the next action can observe the new data.
	if snap.Catalog != nil {
		d.baseItemPrices = snap.Catalog.Prices()
		d.itemEffects = snap.Catalog.BaseEffects()
		d.itemReqs = snap.Catalog.Requirements()
		d.itemVolatiles = snap.Catalog.Volatiles()
		d.itemPos = snap.Catalog.Positions()
		d.itemUnique = snap.Catalog.Uniques()
		d.itemGrades = snap.Catalog.Grades()
		d.itemExtra = snap.Catalog.Extras()
		d.rebuildItemPrices(d.priceOverrides)
		w.ForEachPlaying(-1, func(s *world.Session, e *world.Entity) {
			d.refreshEquip(w, s, e)
		})
	}
	if snap.HasRates {
		d.sancRate = snap.Sanc
		d.odinCatalog = NewCombineCatalog(snap.Catalog, snap.Combine)
		d.combineFamilies = DefaultCombineFamilies(d.odinCatalog)
	}
	if snap.RuntimeGenerators != nil {
		w.ReplaceGenerators(snap.RuntimeGenerators)
	} else {
		// Existing entities still carry snapshots of their old templates. Rebuild
		// the NPCGener-owned population so HP, EXP, damage and drops all change at
		// the same instant instead of leaving a mixed old/new world alive.
		w.RebuildGeneratorPopulation()
	}
	if snap.HasStaticItems {
		items := make([]world.StaticWorldItem, 0, len(snap.StaticItems))
		for _, item := range snap.StaticItems {
			items = append(items, world.StaticWorldItem{Item: world.Item{Index: item.Index}, X: item.PosX, Y: item.PosY, State: world.StateOpen})
		}
		w.ReplaceStaticWorldItems(items)
	}
	d.spells = snap.Spells
	w.ForEachMob(func(_ int, e *world.Entity) {
		if e.TemplateName == "" {
			return
		}
		e.DropRules = dbclient.DropRulesForTemplate(snap.Drops, e.TemplateName)
		e.Behavior = snap.Behaviors[e.TemplateName]
		if ov, ok := snap.Stats[e.TemplateName]; ok {
			e.Template = mobstat.Apply(e.Template, ov)
			e.Exp, e.Level, e.AC, e.Damage, e.MaxHP, e.MaxMP = ov.Exp, ov.Level, ov.AC, ov.Damage, ov.MaxHp, ov.MaxMp
			if e.HP > e.MaxHP || e.HP <= 0 {
				e.HP = ov.Hp
			}
			if e.MP > e.MaxMP || e.MP <= 0 {
				e.MP = ov.Mp
			}
		}
	})
	for i := 0; i < w.GeneratorCount(); i++ {
		g := w.GeneratorAt(i)
		if g == nil {
			continue
		}
		g.LeaderDrops = dbclient.DropRulesForTemplate(snap.Drops, g.LeaderName)
		g.FollowerDrops = dbclient.DropRulesForTemplate(snap.Drops, g.FollowerName)
		g.LeaderBehavior, g.FollowerBehavior = snap.Behaviors[g.LeaderName], snap.Behaviors[g.FollowerName]
		if ov, ok := snap.Stats[g.LeaderName]; ok {
			g.LeaderTmpl = mobstat.Apply(g.LeaderTmpl, ov)
		}
		if ov, ok := snap.Stats[g.FollowerName]; ok {
			g.FollowerTmpl = mobstat.Apply(g.FollowerTmpl, ov)
		}
	}
	d.liveRuleVersion = version
	payload := protocol.EncodeMessageChatBody("!!!")
	w.ForEachPlaying(-1, func(s *world.Session, _ *world.Entity) {
		w.SendTo(s, protocol.Header{Type: protocol.MsgMessageChat, ID: 0}, payload)
	})
	d.log.Info("live gameplay rules applied", "version", version)
}
