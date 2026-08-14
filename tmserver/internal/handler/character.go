package handler

import (
	"context"
	"encoding/binary"
	"time"

	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/content"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/level"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/protocol"
	"github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"
)

const (
	beginnerMortalSpawnX   int16 = 2110
	beginnerMortalSpawnY   int16 = 2040
	beginnerMortalMinLevel       = 1
	// The client displays the internal level plus one. Internal level 34 is the
	// last Training Field level; level 35 is displayed as 36 and enters Armia.
	beginnerMortalMaxLevel        = 34
	beginnerMortalExitLevel       = beginnerMortalMaxLevel + 1
	trainingFieldMinX       int16 = 2055
	trainingFieldMinY       int16 = 1927
	trainingFieldMaxX       int16 = 2166
	trainingFieldMaxY       int16 = 2059
	trainingFieldExitX      int16 = 2096
	trainingFieldExitY      int16 = 2096
)

// beginnerMortalSpawn reports the fixed entry point for a newly progressing
// Mortal. ClassMaster zero belongs to rows created before that field was
// persisted and is normalized to Mortal later in completeCharacterLogin.
func beginnerMortalSpawn(st world.CharacterState) (int16, int16, bool) {
	if st.Level < beginnerMortalMinLevel || st.Level > beginnerMortalMaxLevel {
		return 0, 0, false
	}
	if st.ClassMaster != 0 && st.ClassMaster != classMasterMortal {
		return 0, 0, false
	}
	return beginnerMortalSpawnX, beginnerMortalSpawnY, true
}

// trainingFieldContains matches the Campo_de_Treino rectangle in Regions.txt.
func trainingFieldContains(x, y int16) bool {
	return x >= trainingFieldMinX && x <= trainingFieldMaxX &&
		y >= trainingFieldMinY && y <= trainingFieldMaxY
}

// trainingFieldGraduate reports whether a Mortal has reached the first level
// outside Campo de Treino. The client presents internal level 35 as level 36.
func trainingFieldGraduate(level int, classMaster uint8) bool {
	return level >= beginnerMortalExitLevel &&
		(classMaster == 0 || classMaster == classMasterMortal)
}

// dropExpired clears any timed item whose expiry has passed (now = Unix seconds).
func dropExpired(items []world.Item, now int64) {
	for i := range items {
		if items[i].ExpiresAt != 0 && now >= items[i].ExpiresAt {
			items[i] = world.Item{}
		}
	}
}

// createCharacter handles _MSG_CreateCharacter (0x020F),
// handlers/_MSG_CreateCharacter.md. Requires USER_SELCHAR and a valid name, then
// relays creation to the dbServer.
func (d *Dispatcher) createCharacter(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	var body protocol.MsgCreateCharacterBody
	if err := body.Decode(payload); err != nil {
		d.log.Warn("create char: decode failed", "conn", s.Conn, "len", len(payload), "err", err)
		w.Send(s, protocol.MsgNewCharacterFail, nil)
		return
	}
	name := cstr(body.MobName[:])
	d.log.Info("create char", "conn", s.Conn, "slot", body.Slot, "class", body.MobClass,
		"name", name, "mode", s.Mode, "want_mode", world.UserSelChar)
	if s.Mode != world.UserSelChar {
		w.Send(s, protocol.MsgNewCharacterFail, nil)
		return
	}
	if !validCharName(name) {
		d.log.Warn("create char: invalid name", "conn", s.Conn, "name", name)
		w.Send(s, protocol.MsgNewCharacterFail, nil)
		return
	}

	slot := int(body.Slot)
	class := int(body.MobClass)
	accID := s.AccountID
	s.Mode = world.UserWaitDB

	p := w.Persistence()
	w.Go(s, func() func(*world.World, *world.Session) {
		ok, err := p.CreateCharacter(context.Background(), accID, slot, name, class)
		if err != nil || !ok {
			return func(w *world.World, s *world.Session) {
				s.Mode = world.UserSelChar
				d.log.Warn("create char: dbServer rejected", "conn", s.Conn, "ok", ok, "err", err)
				w.Send(s, protocol.MsgNewCharacterFail, nil)
			}
		}
		// Success: re-fetch the list and resend the full SELCHAR (the original
		// replies MSG_CNFNewCharacter with the whole selection, now with the new char).
		chars, lerr := p.ListCharacters(context.Background(), accID)
		return func(w *world.World, s *world.Session) {
			s.Mode = world.UserSelChar
			if lerr != nil {
				d.log.Warn("create char: list after create failed", "conn", s.Conn, "err", lerr)
				w.Send(s, protocol.MsgNewCharacterFail, nil)
				return
			}
			d.log.Info("create char: OK", "conn", s.Conn, "name", name, "slot", slot, "total", len(chars))
			body := protocol.EncodeCNFNewCharacterBody(d.selCharsFrom(chars))
			w.SendTo(s, protocol.Header{Type: protocol.MsgCNFNewCharacter, ID: protocol.IDNewCharacter}, body)
		}
	})
}

// deleteCharacter handles _MSG_DeleteCharacter (0x0211),
// handlers/lote2-sessao-conta.md. Requires USER_SELCHAR; password is verified by
// the dbServer.
func (d *Dispatcher) deleteCharacter(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	var body protocol.MsgDeleteCharacterBody
	if err := body.Decode(payload); err != nil {
		return
	}
	if s.Mode != world.UserSelChar {
		d.notify(w, s, NoticeDeletingWait)
		return
	}
	slot := int(body.Slot)
	name := cstr(body.MobName[:])
	pass := cstr(body.Password[:])
	accID := s.AccountID
	s.Mode = world.UserWaitDB

	p := w.Persistence()
	w.Go(s, func() func(*world.World, *world.Session) {
		ok, err := p.DeleteCharacter(context.Background(), accID, slot, name, pass)
		if err != nil || !ok {
			return func(w *world.World, s *world.Session) {
				s.Mode = world.UserSelChar
				w.Send(s, protocol.MsgNewCharacterFail, nil)
			}
		}
		// Success: re-fetch the list and resend the full SELCHAR, same as
		// createCharacter. MSG_CNFDeleteCharacter (Basedef.h:1646-1652) carries the
		// identical `STRUCT_SELCHAR sel` body as MSG_CNFNewCharacter — without
		// resending the refreshed list, the client keeps its stale pre-delete slot
		// array, which desyncs the remaining characters on screen until relogin.
		chars, lerr := p.ListCharacters(context.Background(), accID)
		return func(w *world.World, s *world.Session) {
			s.Mode = world.UserSelChar
			if lerr != nil {
				d.log.Warn("delete char: list after delete failed", "conn", s.Conn, "err", lerr)
				w.Send(s, protocol.MsgNewCharacterFail, nil)
				return
			}
			respBody := protocol.EncodeCNFNewCharacterBody(d.selCharsFrom(chars))
			w.SendTo(s, protocol.Header{Type: protocol.MsgCNFDeleteCharacter, ID: protocol.IDNewCharacter}, respBody)
		}
	})
}

// characterLogin handles _MSG_CharacterLogin (0x0213),
// handlers/_MSG_CharacterLogin.md. Requires USER_SELCHAR and a valid slot; loads
// the character from the dbServer and injects the player into the world.
//
// The billing gate is the NEW boundary (binServer over gRPC, Fase 6): before
// loading the character we ask World.Billing whether the account may enter. The
// legacy hardcoded free-exp gate (Unk_*, BILLING, FREEEXP, g_Hour) is NOT
// reproduced — it is UNVERIFIED. The default gate (AllowAllBilling) is
// free-to-play, so this is non-breaking until a binServer is wired.
func (d *Dispatcher) characterLogin(w *world.World, s *world.Session, _ protocol.Header, payload []byte) {
	var body protocol.MsgCharacterLoginBody
	if err := body.Decode(payload); err != nil {
		return
	}
	slot := int(body.Slot)
	if slot < 0 || slot >= world.MobPerAccount {
		d.notify(w, s, NoticeSelectCharacter)
		return
	}
	if s.Mode != world.UserSelChar {
		d.notify(w, s, NoticeSelectCharacter)
		return
	}
	d.log.Info("character login request", "conn", s.Conn, "slot", slot, "mode", s.Mode)
	s.Slot = slot
	s.Mode = world.UserCharWait
	accID := s.AccountID
	accName := s.AccountName

	p := w.Persistence()
	b := w.Billing()
	// Both calls are blocking I/O; run them sequentially off the loop. The result
	// re-enters the loop via the returned callback.
	w.Go(s, func() func(*world.World, *world.Session) {
		allowed, berr := b.Check(context.Background(), accName)
		if berr != nil {
			return func(w *world.World, s *world.Session) { d.billingFailed(w, s, berr) }
		}
		if !allowed {
			return func(w *world.World, s *world.Session) { d.billingDenied(w, s) }
		}
		st, err := p.LoadCharacter(context.Background(), accID, slot)
		if err != nil {
			return func(w *world.World, s *world.Session) {
				d.completeCharacterLogin(w, s, st, world.QuestRuntime{}, world.PartyGroup{}, err)
			}
		}
		runtime, runtimeErr := p.LoadQuestRuntime(context.Background(), accID, slot)
		if runtimeErr != nil {
			// A quest-runtime read failure must never manufacture admission. The
			// character can still safely enter its normal city spawn.
			runtime = world.QuestRuntime{}
		}
		if runtime.ExpiresAtUnix != 0 && runtime.ExpiresAtUnix <= d.now().Unix() {
			// Cleanup happens before the player is injected, so an expired row
			// cannot be revived by reconnecting during a busy world tick.
			_ = p.ClearQuestRuntime(context.Background(), accID, slot)
			runtime = world.QuestRuntime{}
		}
		group, groupErr := p.LoadPartyGroup(context.Background(), accID)
		if groupErr != nil {
			group = world.PartyGroup{}
		}
		return func(w *world.World, s *world.Session) { d.completeCharacterLogin(w, s, st, runtime, group, err) }
	})
}

// billingDenied returns the player to character selection after the binServer
// refuses entry (expired/blocked). UNVERIFIED: the real S→C deny message is not
// captured; a notice placeholder stands in (parity-tests.md §5).
func (d *Dispatcher) billingDenied(w *world.World, s *world.Session) {
	s.Mode = world.UserSelChar
	d.notify(w, s, NoticeBillingDenied)
}

// billingFailed handles a billing-service error (treated as "deny, try again").
func (d *Dispatcher) billingFailed(w *world.World, s *world.Session, err error) {
	d.log.Error("billing check failed", "conn", s.Conn, "account", s.AccountName, "err", err)
	s.Mode = world.UserSelChar
	d.notify(w, s, NoticeDBError)
}

func (d *Dispatcher) completeCharacterLogin(w *world.World, s *world.Session, st world.CharacterState, runtime world.QuestRuntime, group world.PartyGroup, err error) {
	if err != nil {
		d.log.Error("load character failed", "conn", s.Conn, "slot", s.Slot, "err", err)
		s.Mode = world.UserSelChar
		w.Send(s, protocol.MsgCharacterLoginFail, nil)
		return
	}
	// Drop any timed items (e.g. an expired 30-day Perzen mount) before injecting
	// the character — the expiry is enforced here on load.
	now := d.now().Unix()
	dropExpired(st.Equip[:], now)
	dropExpired(st.Carry[:], now)
	grantUniversalWandererBags(&st.Carry)
	// Seed the starter gear for characters that have none yet (newly created, or
	// created before seeding existed). This restores the class look (the body item
	// in equip slot 0 is what gives a TK/FM/BM/HT its appearance), hands out the
	// class armor/weapon, AND the class starter inventory (HP/MP potions, etc. from
	// the template's Carry). It persists on the next save. An empty equip is the
	// "fresh character" marker, so the inventory is granted only once (not
	// re-granted after a player uses up the potions).
	if equipEmpty(st.Equip) {
		st.Equip = d.starterEquip(st.Class)
		d.grantStarterCarry(&st.Carry, st.Class)
	}
	// Heal characters whose equip slots were corrupted by an earlier bug that let
	// non-gear (a potion, a mount in the wrong hand) be equipped — most visibly a
	// consumable in the body slot, which makes the body invisible/wrong. Mis-slotted
	// items go back to the inventory and the class body item is restored.
	d.repairEquip(&st)
	// A character must never enter the world dead. Now that mobs can kill players
	// (mobai.go), one that was slain and then disconnected without restarting is
	// persisted at HP 0 — reviving it on login (full HP/MP) puts it back in play in
	// its city instead of logging in stuck/dead (passive regen excludes HP 0).
	if st.HP <= 0 {
		st.HP = st.MaxHP
		st.MP = st.MaxMP
		if st.HP <= 0 {
			st.HP = 1 // guard a broken/zero MaxHP so the player can still act
		}
	}
	// Login position follows the legacy split: STRUCT_MOB.SPX/SPY is the Gema
	// Estelar warp save-point (st.SaveX/SaveY, rehydrated onto the entity below),
	// while MSG_CNFCharacterLogin.PosX/PosY is the actual world-entry tile
	// (st.X/Y). An explicit loaded position (tests/captures) is honored when
	// present; live DB loads currently fall back to the last-city spawn rule.
	saveX, saveY := st.SaveX, st.SaveY
	loginX, loginY := st.X, st.Y
	if loginX == 0 && loginY == 0 {
		if x, y, ok := beginnerMortalSpawn(st); ok {
			loginX, loginY = x, y
		} else {
			loginX, loginY = world.CitySpawn(int(st.LastCity))
			if x, y, ok := w.EmptyCellNear(loginX, loginY); ok {
				loginX, loginY = x, y
			}
		}
	}
	// Repair characters saved in Campo de Treino before the level-36 exit rule
	// existed. New graduates take the live teleport in applyLevelUps; this path
	// ensures an already level-36 character cannot re-enter the training area.
	if trainingFieldContains(loginX, loginY) && trainingFieldGraduate(st.Level, st.ClassMaster) {
		loginX, loginY = trainingFieldExitX, trainingFieldExitY
		st.LastCity = 0
	}
	questStep, resumeQuest := quest256StepForRuntimeKey(runtime.QuestKey)
	if resumeQuest {
		// The runtime was validated off-loop. Re-enter the matching arena only
		// for the same level band; otherwise discard it and use the city spawn.
		if runtime.ExpiresAtUnix <= now || int32(st.Level) < questStep.minLevel || int32(st.Level) >= questStep.maxLevel {
			resumeQuest = false
			runtime = world.QuestRuntime{}
			p := w.Persistence()
			accountID, slot := s.AccountID, s.Slot
			w.Go(s, func() func(*world.World, *world.Session) {
				_ = p.ClearQuestRuntime(context.Background(), accountID, slot)
				return nil
			})
		} else {
			loginX = questStep.x + int16(w.Rand().Intn(5)-3)
			loginY = questStep.y + int16(w.Rand().Intn(5)-3)
		}
	}
	s.LoginSpawnX, s.LoginSpawnY = loginX, loginY
	s.LoginTick = w.Now()
	s.LoggedFirstAction = false
	// Inject the player entity into the world (the slot was docked at connect).
	if e := w.Entity(s.Conn); e != nil {
		e.Mode = world.MobUser
		// The entity is per-connection: wipe any affect left by a previously
		// played character before rehydrating this one's persisted slots (the
		// rehydrate below only ADDS slots, which caused the issue #21/#47
		// cross-character leaks).
		e.ResetAffects()
		e.Name = st.Name
		e.Class = uint8(st.Class)
		e.SkillClass = uint8(st.SkillClass)
		if e.SkillClass > 3 {
			e.SkillClass = e.Class
		}
		e.LastCity = st.LastCity
		// Entity instances are per TCP connection and survive character switches;
		// never leak a prior character's quest pass into this login.
		e.QuestFlag, e.QuestKey, e.QuestExpiresAt = 0, "", 0
		if resumeQuest {
			e.QuestFlag = questStep.flag
			e.QuestKey = runtime.QuestKey
			e.QuestExpiresAt = runtime.ExpiresAtUnix
		}
		e.SaveX, e.SaveY = st.SaveX, st.SaveY
		// Register the player in the spatial grid, not just the entity fields —
		// mob aggro (FindEnemyFromView) and the view reconciliation scan the
		// grid, so a player standing still since login must be there.
		w.SetEntityPos(s.Conn, loginX, loginY)
		e.HP, e.MaxHP = st.HP, st.MaxHP
		e.MP, e.MaxMP = st.MP, st.MaxMP
		// Critical is a save-side cache only: refreshScore below re-derives it from the
		// equipment (Basedef.cpp:3209), so the stored value never survives login.
		e.Damage, e.AC, e.Master, e.Critical, e.Resist = st.Damage, st.AC, st.Master, st.Critical, st.Resist
		e.Level, e.Coin, e.Gold, e.Exp = int32(st.Level), st.Coin, st.Gold, st.Exp
		e.Clan, e.Guild, e.GuildLevel, e.Citizen, e.ClassMaster, e.Soul = st.Clan, st.GuildID, st.GuildLevel, st.Citizen, st.ClassMaster, st.Soul
		e.Fame = st.Fame
		// Older rows created before ClassMaster was persisted may still carry 0.
		// Treat that as MORTAL (=2, Basedef.h:238) so EXP does not route through
		// the celestial divisor path (issue #43).
		if e.ClassMaster == 0 {
			e.ClassMaster = classMasterMortal
		}
		// PK/karma state (issue #210). PKPoint == 0 means "never persisted"
		// (SetPKPoint never legitimately writes 0; the DB column defaults to 75)
		// — pre-migration rows and zero-valued test fixtures both read back 0, so
		// treat that as neutral, the same convention as ClassMaster == 0 above.
		e.PKPoint, e.Guilty, e.CurKill, e.TotKill = st.PKPoint, st.Guilty, st.CurKill, st.TotKill
		if e.PKPoint == 0 {
			e.PKPoint = pkPointNeutral
		}
		// Celestial quest gates (set by /destravar40/90 and /arcana; CheckGetLevel
		// reads Lv40/Lv90 to unlock the 40/90 caps).
		e.CelLv40, e.CelLv90, e.CelCircle = st.CelLv40, st.CelLv90, st.CelCircle
		e.TerraMistica = st.TerraMistica
		e.MortalFace = st.MortalFace
		e.MortalNewbieQuest, e.MortalMolarGargula, e.MortalPilulaOrc, e.MortalTraining = st.MortalNewbieQuest, st.MortalMolarGargula, st.MortalPilulaOrc, st.MortalTraining
		e.ArchMortalSlot, e.ArchMortalLevel, e.ArchCristalQuest = st.ArchMortalSlot, st.ArchMortalLevel, st.ArchCristalQuest
		e.ArchLevel355, e.ArchLevel370 = st.ArchLevel355, st.ArchLevel370
		e.CelestialArchLevel, e.CelestialOriginalLevel, e.SubcelestialOriginalLevel = st.CelestialArchLevel, st.CelestialOriginalLevel, st.SubcelestialOriginalLevel
		e.SubcelestialBonus120, e.SubcelestialBonus150, e.SubcelestialBonus180, e.SubcelestialBonus200 = st.SubcelestialBonus120, st.SubcelestialBonus150, st.SubcelestialBonus180, st.SubcelestialBonus200
		e.CelestialArcana, e.CelestialResetCount = st.CelestialArcana, st.CelestialResetCount
		e.NightmareTickets, e.NightmareTicketIssuedAtUnix, e.KefraTickets = st.NightmareTickets, st.NightmareTicketIssuedAtUnix, st.KefraTickets
		e.LastGuildPenaltyAtUnix, e.KersefBonusSeconds = st.LastGuildPenaltyAtUnix, st.KersefBonusSeconds
		e.HeldExp, e.DailyExp, e.DailyExpDay = st.HeldExp, st.DailyExp, st.DailyExpDay
		e.DonateLastAtUnix, e.DonateCount, e.CharacterRevision = st.DonateLastAtUnix, st.DonateCount, st.Revision
		e.Str, e.Int, e.Dex, e.Con, e.ScoreBonus = st.Str, st.Int, st.Dex, st.Con, st.ScoreBonus
		// Skill state: the learned mask, allocated mastery and the hotbar come
		// straight from the DB; SkillBonus is re-derived from level + learned
		// costs (BASE_GetBonusSkillPoint on character load, ProcessDBMessage.cpp:816).
		e.LearnedSkill, e.SecLearnedSkill, e.SpecialBonus = st.LearnedSkill, st.SecLearnedSkill, st.SpecialBonus
		e.BaseSpecial, e.SkillBar, e.Magic = st.BaseSpecial, st.SkillBar, st.Magic
		s.ShortSkill = st.ShortSkill
		d.deriveSkillBonus(e)
		// Score derivation must see this character's persisted equipment. Deriving
		// before this assignment used a prior session's gear (or an empty array),
		// which made repeated logins drift defense and damage.
		e.Equip = st.Equip
		e.Carry = st.Carry
		// Capture the equipment-free BaseScore from the loaded CurrentScore, so later
		// equip/unequip recomputes (refreshScore) reflect gear changes without double-
		// counting the gear already baked into the stored CurrentScore.
		d.deriveBaseScore(e)
		// ScoreBonus is a derived value. Rebuilding it here corrects starter rows
		// created before the HT 150/150/150/150 policy accounted for those values
		// as class base rather than player-spent points.
		// The new-character package grants 250 distributable points at level 1.
		// Keep that persisted grant instead of deriving it from legacy class bases.
		if !(e.Level == 1 && st.ScoreBonus > 0 && e.BaseStr >= 25 && e.BaseInt >= 25 && e.BaseDex >= 25 && e.BaseCon >= 25) {
			e.ScoreBonus = uint16(level.ScoreBonus(e.Class, e.Level, e.BaseStr, e.BaseInt, e.BaseDex, e.BaseCon))
		}
		// Re-apply a still-active Divine buff from the persisted deadline (the buff is
		// read-time, so this doesn't affect the base just derived). Expired → dropped.
		if st.DivineEnd > time.Now().Unix() {
			if slot := e.EmptyAffect(world.AffectDivine); slot >= 0 {
				e.DivineEnd = st.DivineEnd
				e.Affect[slot] = world.Affect{Type: world.AffectDivine, Level: 1, Time: divineAffectTime}
			}
		}
		// Rehydrate the other persisted buff slots (Time in 8s affect ticks; the
		// tick sweep resumes counting them down).
		for _, a := range st.Affects {
			if a.Type == 0 || a.Type == world.AffectDivine || a.Time == 0 {
				continue
			}
			if slot := e.EmptyAffect(a.Type); slot >= 0 {
				e.Affect[slot] = a
			}
		}
		// Recompute the live score once (idempotent right after deriveBaseScore:
		// current = base + equip reproduces the loaded values) — this is what fills
		// the live Special (= BaseSpecial + gear) and the affect caches, which are
		// not persisted.
		d.refreshScore(e)
		s.ReqHp, s.ReqMp = e.HP, e.MP
		s.CriticalProgress = 0
		// Visual gear codes from the character's REAL equipment, so others (and the
		// own client, via UpdateEquip) see what is actually equipped — not the class
		// starter set. Empty slots → 0 (no item). AFTER the affect rehydrate +
		// refreshScore, so a persisted transform (affect 16) renders its beast mesh.
		e.EquipVisual, e.EquipAnct = equipVisual(e)
	}
	s.Mode = world.UserPlay
	d.restorePartyGroup(w, s, group)
	// The persisted skill block rides the login snapshot (mask/points/bar/Special);
	// the live Special (base + equip) is on the Entity after refreshScore-on-login
	// hasn't run yet, so send base+equip via the entity when available.
	var skill protocol.SkillState
	loginPKPoint := pkPointNeutral // MobName[12] for the own nick: 75 = white (fresh char is never guilty)
	if e := w.Entity(s.Conn); e != nil {
		skill = protocol.SkillState{
			LearnedSkill: e.LearnedSkill,
			ScoreBonus:   e.ScoreBonus, SpecialBonus: e.SpecialBonus, SkillBonus: e.SkillBonus,
			Special: e.Special, BaseSpecial: e.BaseSpecial, SkillBar: e.SkillBar,
		}
		loginPKPoint = pkPoint(e)
	}
	shortSkill := s.ShortSkill
	// Prefer the per-class BaseMob template (real STRUCT_MOB with starter equipment
	// → correct class model and no client crash); patch name + position.
	if tmpl, ok := d.baseMobs[st.Class]; ok && len(tmpl) == content.BaseMobSize {
		var equip [16]protocol.SelItem
		for i := range equip {
			equip[i] = itemToSel(st.Equip[i])
		}
		var carry [64]protocol.SelItem
		for i := range st.Carry {
			if i >= 64 {
				break
			}
			carry[i] = itemToSel(st.Carry[i])
		}
		// Weather rides the login snapshot rather than a separate packet, exactly
		// as the legacy does (sm.Weather = CurrentWeather, ProcessDBMessage.cpp:834).
		body := protocol.EncodeCNFCharacterLoginRaw(tmpl, st.Name, st.Coin, st.Exp, equip, carry, loginX, loginY, saveX, saveY, s.Slot, s.Conn, uint16(d.currentWeather()), shortSkill, skill, loginPKPoint)
		d.logCNFCharacterLogin("template", s, st, loginX, loginY, body)
		w.SendTo(s, protocol.Header{Type: protocol.MsgCNFCharacterLogin, ID: protocol.IDScene}, body)
		if resumeQuest && questStep.flag == quest256Steps[coveiroQuestStep].flag {
			d.startCoveiroTimer(w, s)
		}
		d.enterWorldView(w, s)
		if e := w.Entity(s.Conn); e != nil {
			d.syncPartyRoster(w, e)
			d.refreshBabyMountSummon(w, s, e)
		}
		d.sendLoginAffects(w, s)
		return
	}
	d.log.Info("char login: sending CNFCharacterLogin (fallback, no template)",
		"conn", s.Conn, "class", st.Class)
	// Fallback: build the snapshot from the stored relational state (no equipment).
	// Byte-exact MSG_CNFCharacterLogin (STRUCT_MOB + pos + skillbar), ID=30000.
	if saveX == 0 && saveY == 0 {
		saveX, saveY = loginX, loginY
	}
	m := protocol.MobSnapshot{
		Name:  st.Name,
		Clan:  st.Clan,
		Guild: st.GuildID,
		Class: uint8(st.Class),
		Coin:  st.Coin,
		Exp:   st.Exp,
		SPX:   saveX, SPY: saveY,
		Level: int32(st.Level), Ac: st.AC, Damage: st.Damage,
		MaxHp: st.MaxHP, MaxMp: st.MaxMP, Hp: st.HP, Mp: st.MP,
		Str: st.Str, Int: st.Int, Dex: st.Dex, Con: st.Con,
		AttackRun:  baseAttackRun,
		PKPoint:    loginPKPoint, // MobName[12]: 75 = white nick (issue #59)
		ScoreBonus: st.ScoreBonus, GuildLevel: st.GuildLevel,
		LearnedSkill: skill.LearnedSkill, SpecialBonus: skill.SpecialBonus,
		SkillBonus: skill.SkillBonus, Special: skill.Special, SkillBar: skill.SkillBar,
	}
	for i := range st.Carry {
		if i >= len(m.Carry) {
			break
		}
		m.Carry[i] = protocol.SelItem{
			Index: uint16(st.Carry[i].Index),
			Eff: [3][2]uint8{
				{st.Carry[i].Effects[0].Effect, st.Carry[i].Effects[0].Value},
				{st.Carry[i].Effects[1].Effect, st.Carry[i].Effects[1].Value},
				{st.Carry[i].Effects[2].Effect, st.Carry[i].Effects[2].Value},
			},
		}
	}
	body := protocol.EncodeCNFCharacterLoginBody(s.Slot, s.Conn, uint16(d.currentWeather()), loginX, loginY, m, shortSkill)
	d.logCNFCharacterLogin("fallback", s, st, loginX, loginY, body)
	w.SendTo(s, protocol.Header{Type: protocol.MsgCNFCharacterLogin, ID: protocol.IDScene}, body)
	if resumeQuest && questStep.flag == quest256Steps[coveiroQuestStep].flag {
		d.startCoveiroTimer(w, s)
	}
	d.enterWorldView(w, s)
	if e := w.Entity(s.Conn); e != nil {
		d.syncPartyRoster(w, e)
		d.refreshBabyMountSummon(w, s, e)
	}
	d.sendLoginAffects(w, s)
}

func (d *Dispatcher) logCNFCharacterLogin(path string, s *world.Session, st world.CharacterState, spawnX, spawnY int16, body []byte) {
	var msgX, msgY, mobSPX, mobSPY uint16
	if len(body) >= 4+44 {
		msgX = binary.LittleEndian.Uint16(body[0:])
		msgY = binary.LittleEndian.Uint16(body[2:])
		mobSPX = binary.LittleEndian.Uint16(body[4+40:])
		mobSPY = binary.LittleEndian.Uint16(body[4+42:])
	}
	d.log.Info("char login: sending CNFCharacterLogin",
		"path", path,
		"conn", s.Conn,
		"slot", s.Slot,
		"client_id", s.Conn,
		"class", st.Class,
		"name", st.Name,
		"last_city", st.LastCity,
		"spawn_x", spawnX,
		"spawn_y", spawnY,
		"cnf_pos_x", int16(msgX),
		"cnf_pos_y", int16(msgY),
		"mob_spx", int16(mobSPX),
		"mob_spy", int16(mobSPY),
		"body", len(body))
}

// sendLoginAffects pushes the rehydrated buff snapshot right after the world
// entry, so persisted buffs show their icons without waiting for a cast/score
// event (the CNFCharacterLogin blob carries no affect array).
func (d *Dispatcher) sendLoginAffects(w *world.World, s *world.Session) {
	if e := w.Entity(s.Conn); e != nil && e.HasAnyAffect() {
		d.sendAffect(w, s, e)
	}
}

func (d *Dispatcher) sendLoginItemExpiries(w *world.World, s *world.Session) {
	e := w.Entity(s.Conn)
	if e == nil {
		return
	}
	for slot, it := range e.Equip {
		if it.ExpiresAt != 0 {
			w.Send(s, protocol.MsgItemExpiry, protocol.EncodeItemExpiry(world.ItemPlaceEquip, slot, it.ExpiresAt))
		}
	}
	for slot, it := range e.Carry {
		if it.ExpiresAt != 0 {
			w.Send(s, protocol.MsgItemExpiry, protocol.EncodeItemExpiry(world.ItemPlaceCarry, slot, it.ExpiresAt))
		}
	}
}

// enterWorldView wires entity visibility after a player enters the world
// (ProcessDBMessage.cpp:1021): broadcast the newcomer's MSG_CreateMob to every
// in-view player (CreateType=2), and send each in-view player's MSG_CreateMob to
// the newcomer. Without this the client invents a duplicate avatar from every
// _MSG_Action of an unknown entity (B1). HEADER.ID is always IDScene (30000); the
// entity id travels in MobID.
func (d *Dispatcher) enterWorldView(w *world.World, s *world.Session) {
	self := w.Entity(s.Conn)
	if self == nil {
		return
	}
	w.ClearSeen(s) // fresh view set on (re)entering the world
	// The legacy login path does not send UpdateScore here. The CNF login blob
	// and the following CreateMob establish the character before incremental
	// score updates are allowed; sending one here creates an extra/out-of-order
	// frame for the original client.
	if self.HasAnyAffect() {
		d.sendAffect(w, s, self) // buff icons/timers (e.g. a re-applied Divine)
	}
	d.sendLoginItemExpiries(w, s)
	selfMob := protocol.EncodeCreateMobBody(d.createMobFrom(self, 2))
	// Send the newcomer its OWN CreateMob (the legacy GridMulticast has skip=0, so
	// the conn — already in the grid — receives its own, ProcessDBMessage.cpp:1029).
	// This is what colors the player's OWN nick via MobName[12] (PKPoint): without
	// it the own nick renders forever from the login blob and can't recolor. PKInfo
	// (attackable flag) rides along for parity (SendPKInfo, SendFunc.cpp:1869).
	w.SendTo(s, protocol.Header{Type: protocol.MsgCreateMob, ID: protocol.IDScene}, selfMob)
	w.SendTo(s, protocol.Header{Type: protocol.MsgPKInfo, ID: uint16(s.Conn)}, protocol.EncodeStandardParm(pkInfoParm(self)))
	w.ForEachInView(s.Conn, func(vs *world.Session, ve *world.Entity) {
		// (A) other players see the newcomer
		w.MarkSeen(vs, s.Conn)
		w.SendTo(vs, protocol.Header{Type: protocol.MsgCreateMob, ID: protocol.IDScene}, selfMob)
		w.SendTo(vs, protocol.Header{Type: protocol.MsgPKInfo, ID: uint16(s.Conn)}, protocol.EncodeStandardParm(pkInfoParm(self)))
		// (B) the newcomer sees each player already in view
		w.MarkSeen(s, ve.ID)
		ty, body := d.createMobViewPacket(w, ve, 0)
		w.SendTo(s, protocol.Header{Type: ty, ID: protocol.IDScene}, body)
		w.SendTo(s, protocol.Header{Type: protocol.MsgPKInfo, ID: uint16(ve.ID)}, protocol.EncodeStandardParm(pkInfoParm(ve)))
	})
	// (C) the newcomer sees the NPCs/monsters in view.
	d.revealMobsInView(w, s)
}

// revealMobsInView sends a MSG_CreateMob for every NPC/monster now in the player's
// view that the client hasn't seen yet (once per entity). Called on entry and on
// each move, so NPCs appear as the player explores.
const initialMobCreateBurst = 16

func (d *Dispatcher) revealMobsInView(w *world.World, s *world.Session) {
	w.ForEachMobInView(s.Conn, func(me *world.Entity) {
		w.QueueMobCreate(s, me.ID)
	})
	d.flushPendingMobCreates(w, s, initialMobCreateBurst)
}

// flushPendingMobCreates sends a bounded part of the scene snapshot. Keeping
// the burst below the 64-frame socket queue leaves room for the character-login
// frames and regular movement packets produced in the same world pulse.
func (d *Dispatcher) flushPendingMobCreates(w *world.World, s *world.Session, limit int) {
	for _, id := range w.PopPendingMobCreates(s, limit) {
		me := w.Entity(id)
		if me == nil || me.Mode == world.MobEmpty || !w.MarkSeen(s, id) {
			continue
		}
		w.SendTo(s, protocol.Header{Type: protocol.MsgCreateMob, ID: protocol.IDScene},
			protocol.EncodeCreateMobBody(d.createMobFrom(me, 0)))
	}
}

// createMobFrom builds MSG_CreateMob data from a world entity (player or NPC).
// The visual equipment codes and glow overlays come from the entity's
// EquipVisual/EquipAnct, set at login/spawn from the relevant STRUCT_MOB data.
// createType: 0 normal, 2 "just entered".
func (d *Dispatcher) createMobFrom(e *world.Entity, createType uint16) protocol.CreateMobData {
	data := protocol.CreateMobData{
		MobID:           e.ID,
		Name:            e.Name,
		PosX:            e.X,
		PosY:            e.Y,
		Guild:           e.Guild,
		GuildMemberType: e.GuildLevel,
		Level:           e.Level,
		Ac:              e.AC,
		// CreateMob is emitted after the login UpdateScore and the client applies
		// it to its own avatar too. It must therefore carry the same effective
		// damage (including WeaponDamage) or it overwrites the correct login
		// score until the player equips/unequips something.
		Damage: d.effectiveDamage(e),
		// HP/MP must match the authoritative score (effective max incl. HP/MP% gear):
		// the self-CreateMob now drives the player's own bars, so a missing MaxMp/Mp
		// zeroed the client's MP (regression from adding the login self-CreateMob).
		MaxHp: effectiveMaxHP(e), Hp: e.HP,
		MaxMp: effectiveMaxMP(e), Mp: e.MP,
		Str: e.Str, Int: e.Int, Dex: e.Dex, Con: e.Con,
		Merchant:   e.Merchant,
		AttackRun:  attackRunOf(e),
		Equip:      e.EquipVisual,
		AnctCode:   e.EquipAnct,
		CreateType: createType,
		// Players pack PKPoint/CurKill/TotKill into MobName[12..15] to color the nick
		// (75 neutral/white, 0 chaos/red) and show the kill-streak bytes (issue #210);
		// mobs send a raw name with no PK coloring.
		IsPlayer: world.IsPlayer(e.ID),
		PKPoint:  playerPKPoint(e),
		CurKill:  e.CurKill,
		TotKill:  e.TotKill,
	}
	for i := range e.Affect {
		if e.Affect[i].Type == 0 {
			continue
		}
		data.Affect[i] = protocol.PackAffect(protocol.AffectData{
			Type: e.Affect[i].Type,
			Time: e.Affect[i].Time,
		})
	}
	return data
}

// createMobViewPacket mirrors legacy SendCreateMob: a player with an open
// personal shop must be revealed with MSG_CreateMobTrade, not the normal avatar
// packet, so clients that enter view after the shop opened still see the stall.
func (d *Dispatcher) createMobViewPacket(w *world.World, e *world.Entity, createType uint16) (protocol.Type, []byte) {
	data := d.createMobFrom(e, createType)
	if world.IsPlayer(e.ID) {
		s := w.Session(e.ID)
		if s != nil && s.Mode == world.UserPlay && s.TradeMode == 1 && s.AutoTrade != nil {
			data.Con = 0 // GetCreateMobTrade parity: shop pose hides the Con field.
			return protocol.MsgCreateMobTrade, protocol.EncodeCreateMobTradeBody(data, nil, s.AutoTrade.Title)
		}
	}
	return protocol.MsgCreateMob, protocol.EncodeCreateMobBody(data)
}

// playerPKPoint is pkPoint(e) for a player, or 0 for a mob (mobs never carry PK
// coloring and their MobName is sent raw, so the value is ignored anyway).
func playerPKPoint(e *world.Entity) uint8 {
	if !world.IsPlayer(e.ID) {
		return 0
	}
	return pkPoint(e)
}

// characterLogout handles _MSG_CharacterLogout (0x0215): return to the selection
// screen. (Saving the in-play character is a later batch once SaveCharacter is on
// the port.)
func (d *Dispatcher) characterLogout(w *world.World, s *world.Session, _ protocol.Header, _ []byte) {
	if s.Mode != world.UserPlay {
		return
	}
	// Despawn this entity for in-view players (back to character selection).
	body := protocol.EncodeRemoveMobBody(2)
	w.ForEachInView(s.Conn, func(vs *world.Session, _ *world.Entity) {
		w.SendTo(vs, protocol.Header{Type: protocol.MsgRemoveMob, ID: uint16(s.Conn)}, body)
	})
	// Persist first, then confirm: the client re-reads the character from the DB
	// when it re-selects (and may reconnect/re-login the account), so the save must
	// commit before we hand it back the selection screen (otherwise the reload
	// races the write — last_city/coin). The account-shared cargo is saved in the
	// same flow: deposits/withdrawals exchange items between the character carry and
	// the cargo, so persisting the character without the cargo would duplicate a
	// withdrawn item (saved on the character row while the stale account_cargo row
	// still holds it) on the next load.
	w.SaveCharacterThen(s, func(w *world.World, s *world.Session) {
		w.SaveCargoThen(s, func(w *world.World, s *world.Session) {
			if e := w.Entity(s.Conn); e != nil {
				e.Mode = world.MobUserDock
				// The save above already captured this character's buffs; drop
				// them from the per-connection entity so they can't bleed into
				// the next character selected on this session (issue #21/#47).
				e.ResetAffects()
			}
			// Drop any open personal shop (issue #115): the RemoveMob above already
			// cleared the stall pose for viewers, so just clear the session-only
			// state so it can't leak into the next character on this connection.
			s.AutoTrade = nil
			s.TradeMode = 0
			s.Mode = world.UserSelChar
			w.Send(s, protocol.MsgCNFCharacterLogout, nil)
		})
	})
}

// restart handles _MSG_Restart (0x0289): the death-respawn / town-recall button
// (TMSrv/_MSG_Restart.cpp). It revives the character at 2 HP (NOT a full heal —
// recalling always costs you down to 2 HP, even alive) and recalls it to its
// last-city spawn. This is how a player gets up after a mob kills it (mobai.go).
//
// UNVERIFIED / deferred: the original's per-clan capital-region destinations
// (clan 7/8 coordinate boxes) and the exact DoRecall save-point logic are not
// reproduced — we recall to the last-city default spawn. The dedicated
// _MSG_SetHpMp (0x0181) carries the HP/MP request targets; send it after the
// score refresh so the client bars snap to the post-restart state.
func (d *Dispatcher) restart(w *world.World, s *world.Session, _ protocol.Header, _ []byte) {
	if s.Mode != world.UserPlay {
		return
	}
	e := w.Entity(s.Conn)
	if e == nil {
		return
	}
	e.HP = 2         // revive (CurrentScore.Hp = 2)
	s.CrackError = 0 // NumError = 0
	d.sendScore(w, s, e)
	s.ReqHp = e.HP
	setReqMp(s, e)
	d.sendSetHpMp(w, s, e)

	d.recall(w, s, e)
	d.sendEtc(w, s, e) // SendEtc (gold + ScoreBonus)
}

func (d *Dispatcher) recall(w *world.World, s *world.Session, e *world.Entity) {
	e.QuestFlag = 0
	rx, ry := world.CitySpawn(int(e.LastCity))
	d.doTeleport(w, s, rx, ry)
}

// mountEquipSlot is the mount equip slot (Equip[14]). Mounts are acquired in-game
// (capture/shop, quest reward, the Perzen sphere trade-in — docs/migration/handlers/
// npc-map.md, _MSG_Quest-npcs.md) — no class starts with one, so starterEquip never
// populates this slot.
const mountEquipSlot = 14

// equipEmpty reports whether a character has no equipped items at all (a fresh or
// never-seeded character), so starter gear should be granted.
func equipEmpty(equip [world.MaxEquip]world.Item) bool {
	for _, it := range equip {
		if !it.Empty() {
			return false
		}
	}
	return true
}

// repairEquip moves any item sitting in an equip slot it does not belong in (nPos
// mismatch — a consumable in the body slot, a mount in a weapon hand) back into the
// inventory, then restores the class body item if slot 0 ended up empty. This heals
// characters corrupted before equip-slot validation existed; for clean characters it
// is a no-op.
func (d *Dispatcher) repairEquip(st *world.CharacterState) {
	for s := 0; s < world.MaxEquip; s++ {
		it := st.Equip[s]
		if it.Empty() || d.canEquipSlot(it.Index, s) {
			continue
		}
		if dst := firstEmptyCarry(&st.Carry); dst >= 0 {
			st.Carry[dst] = it // preserve the displaced item
		}
		st.Equip[s] = world.Item{}
	}
	if st.Equip[0].Empty() {
		st.Equip[0] = d.classBody(st.Class) // restore the class look
	}
}

// classBody returns the class's body item (template Equip slot 0), the item that gives
// a TK/FM/BM/HT its appearance. Empty when the class template is unavailable.
func (d *Dispatcher) classBody(class int) world.Item {
	return d.starterEquip(class)[0]
}

// starterEquip builds the new-character starter gear for a class: the class
// template's equipment (the body item @slot 0 — which drives the class look —
// plus armor and weapon). Returns an empty set if the class template is
// unavailable. The mount slot (14) is intentionally left empty — matching every
// shipped BaseMob template — since mounts are acquired in-game, not granted.
func (d *Dispatcher) starterEquip(class int) [world.MaxEquip]world.Item {
	var eq [world.MaxEquip]world.Item
	if tmpl, ok := d.baseMobs[class]; ok && len(tmpl) == content.BaseMobSize {
		for i, it := range protocol.MobEquip(tmpl) {
			eq[i] = world.Item{
				Index: int16(it.Index),
				Effects: [3]world.Effect{
					{Effect: it.Eff[0][0], Value: it.Eff[0][1]},
					{Effect: it.Eff[1][0], Value: it.Eff[1][1]},
					{Effect: it.Eff[2][0], Value: it.Eff[2][1]},
				},
			}
		}
	}
	return eq
}

// grantStarterCarry places the class template's starter inventory (HP/MP potions,
// luck sphere, exp chest — STRUCT_MOB.Carry@268) into the character's first empty
// carry slots, preserving anything already there. No-op if the class template is
// unavailable.
func (d *Dispatcher) grantStarterCarry(carry *[world.MaxCarry]world.Item, class int) {
	tmpl, ok := d.baseMobs[class]
	if !ok || len(tmpl) != content.BaseMobSize {
		return
	}
	for _, it := range protocol.MobCarry(tmpl) {
		if it.Index == 0 {
			continue
		}
		dst := firstEmptyCarry(carry)
		if dst < 0 {
			return // inventory full
		}
		carry[dst] = world.Item{
			Index: int16(it.Index),
			Effects: [3]world.Effect{
				{Effect: it.Eff[0][0], Value: it.Eff[0][1]},
				{Effect: it.Eff[1][0], Value: it.Eff[1][1]},
				{Effect: it.Eff[2][0], Value: it.Eff[2][1]},
			},
		}
	}
}

// firstEmptyCarry returns the index of the first empty inventory slot, or -1.
func firstEmptyCarry(carry *[world.MaxCarry]world.Item) int {
	return firstEmptyCarrySlot(carry[:], carryLimit(carry[:]))
}

// validCharName approximates BASE_CheckValidString.
//
// UNVERIFIED: the exact allowed character set / profanity rules are not in the
// source (handlers/_MSG_CreateCharacter.md). This accepts 1..15 chars of
// ASCII letters, digits and underscore as a conservative placeholder.
func validCharName(name string) bool {
	if len(name) == 0 || len(name) > 15 {
		return false
	}
	for _, r := range name {
		ok := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') ||
			r == '_' || r == '-'
		if !ok {
			return false
		}
	}
	return true
}
