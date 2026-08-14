// Package domain holds the relational target model for migrated accounts
// (data-formats.md §4). It is the compiler-independent representation the
// converter produces from the raw save structs (savefmt) and that the
// persistence layer writes to PostgreSQL. Fixed-size arrays of the C structs are
// normalized into slices; empty item slots (sIndex==0) are dropped.
package domain

import "time"

// Account is one migrated account with its characters and shared cargo.
//
// Secrets are stored ONLY as hashes: PassHash, PinHash and BlockPassHash are
// argon2id (the original plaintext is discarded on import — data-formats.md §1.3,
// migration-plan.md §5). Name is the canonical lowercase login.
type Account struct {
	Name          string
	PassHash      string
	PinHash       string
	BlockPassHash string
	RealName      string
	Email         string
	Telephone     string
	Address       string
	SSN1          int32
	SSN2          int32
	DonateBalance int32
	CargoCoin     int32
	CargoGold     int64
	IsBlocked     bool
	Year          int32 // legacy "once per day" controls, kept raw
	YearDay       int32
	Characters    []Character
	Cargo         []Item // owner_kind = account_cargo
}

// ModerationAccount is the admin-safe projection of an account's current ban
// state and its highest-level character for the web moderation panel.
type ModerationAccount struct {
	ID           int64
	Name         string
	Character    string
	Level        int32
	IsBlocked    bool
	BlockedUntil *time.Time
}

// Character is one of an account's up to four characters.
type Character struct {
	Slot                                                                                   int
	Name                                                                                   string
	Class                                                                                  uint8 // body/visual class sent to the legacy client
	SkillClass                                                                             uint8 // class that owns skills and class-specific combat rules
	Clan                                                                                   uint8
	GuildID                                                                                uint16
	GuildLevel                                                                             uint8
	Level                                                                                  int32
	Exp                                                                                    int64
	Coin                                                                                   int32
	Gold                                                                                   int64
	AC                                                                                     int32
	Damage                                                                                 int32
	Str                                                                                    int16
	Int                                                                                    int16
	Dex                                                                                    int16
	Con                                                                                    int16
	ScoreBonus                                                                             uint16
	SpecialBonus                                                                           uint16
	SkillBonus                                                                             uint16
	Special                                                                                [4]int16 // BaseScore.Special[4]: allocated mastery points
	MaxHp                                                                                  int32
	MaxMp                                                                                  int32
	Hp                                                                                     int32
	Mp                                                                                     int32
	Critical                                                                               uint8
	RegenHP                                                                                uint16
	RegenMP                                                                                uint16
	ResistFire                                                                             int8
	ResistIce                                                                              int8
	ResistThunder                                                                          int8
	ResistMagic                                                                            int8
	LearnedSkill                                                                           int32
	SecLearnedSkill                                                                        int32
	Magic                                                                                  uint32
	SaveX                                                                                  int16
	SaveY                                                                                  int16
	LastCity                                                                               int16  // last city (0..3); login spawn = that city's default area
	Citizen                                                                                uint8  // MobExtra.Citizen
	ClassMaster                                                                            uint8  // MobExtra.ClassMaster
	CelLv40                                                                                uint8  // MobExtra.QuestInfo.Celestial.Lv40 (celestial level-40 gate)
	CelLv90                                                                                uint8  // MobExtra.QuestInfo.Celestial.Lv90 (celestial level-90 gate)
	CelCircle                                                                              uint8  // MobExtra.QuestInfo.Circle (Cythera Arcana quest done)
	TerraMistica                                                                           uint8  // MobExtra.QuestInfo.Mortal.TerraMistica (AMU_MISTICO, issue #139)
	Soul                                                                                   uint8  // MobExtra.Soul
	Fame                                                                                   int32  // MobExtra.Fame
	PKPoint                                                                                uint8  // GetFunc.cpp KILL_MARK slot: chaos/karma counter, 75 = neutral (issue #210)
	Guilty                                                                                 uint8  // KILL_MARK slot: PvP "red nick" decay counter
	CurKill                                                                                uint8  // current PvP kill streak (MobName[13])
	TotKill                                                                                uint16 // lifetime PvP kills (MobName[14..15])
	MortalFace                                                                             uint8
	MortalNewbieQuest, MortalMolarGargula, MortalPilulaOrc, MortalTraining                 uint8
	ArchMortalSlot                                                                         int16 // -1 = no Mortal slot associated yet
	ArchMortalLevel, ArchCristalQuest                                                      uint8
	ArchLevel355, ArchLevel370                                                             bool
	CelestialArchLevel, CelestialOriginalLevel, SubcelestialOriginalLevel                  uint8
	SubcelestialBonus120, SubcelestialBonus150, SubcelestialBonus180, SubcelestialBonus200 bool
	CelestialArcana, CelestialResetCount                                                   uint8
	NightmareTickets                                                                       int32
	NightmareTicketIssuedAtUnix                                                            int64
	KefraTickets                                                                           int32
	LastGuildPenaltyAtUnix                                                                 int64
	KersefBonusSeconds                                                                     int32
	HeldExp, DailyExp                                                                      int64
	DailyExpDay                                                                            int32
	DonateLastAtUnix                                                                       int64
	DonateCount                                                                            int32
	Revision                                                                               int64
	SkillBar                                                                               [4]uint8
	ShortSkill                                                                             [16]uint8
	Equip                                                                                  []Item // owner_kind = char_equip
	Carry                                                                                  []Item // owner_kind = char_carry
	Affects                                                                                []Affect
}

// RankingEntry is a web-facing character ranking projection. Rank is assigned
// by the caller after pagination; the store returns entries in ranking order.
type RankingEntry struct {
	Rank        int32
	Name        string
	Class       uint8
	Clan        uint8
	GuildID     uint16
	Level       int32
	Exp         int64
	ClassMaster uint8
}

// DuelRankingEntry is a web-facing PvP win/loss leaderboard projection (issue
// #118, character_pvp_stats). Rank is assigned by the caller after pagination,
// same as RankingEntry.
type DuelRankingEntry struct {
	Rank    int32
	Name    string
	Class   uint8
	Clan    uint8
	GuildID uint16
	Wins    int32
	Losses  int32
}

// Guild is the durable guild registry entry. ID is the legacy ushort value
// written into STRUCT_MOB.Guild and shown by the 7662 client.
type Guild struct {
	ID      uint16
	Name    string
	Clan    uint8
	Fame    int32
	Citizen uint8
}

// GuildRelationKind identifies one directed guild relation row.
type GuildRelationKind uint8

// Guild relation kinds.
const (
	GuildRelationNone GuildRelationKind = iota
	GuildRelationAlly
	GuildRelationWar
)

// GuildRelation is one directed ally/war relation between guilds.
type GuildRelation struct {
	GuildID       uint16
	TargetGuildID uint16
	Kind          GuildRelationKind
}

// GuildZone is the persisted STRUCT_GUILDZONE subset used by city ownership,
// challenge bids, city tax and castle ownership.
type GuildZone struct {
	Zone           int
	ChargeGuild    uint16
	ChallengeGuild uint16
	Clan           uint8
	Victory        uint8
	CityTax        uint8
	ChallengeMoney int64
	TaxVault       int64
}

// GuildTowerState stores the current GTorre owner.
type GuildTowerState struct {
	OwnerGuild    uint16
	UpdatedAtUnix int64
}

// CastleQuestState stores the single active Castle/Zakum quest state.
type CastleQuestState struct {
	Level      int32
	TimeLeft   int32
	Clear      bool
	LeaderName string
}

// QuestRuntime is the server-authoritative lifetime of a character inside a
// timed quest area. Only one quest may be active for a character at a time;
// permanent quest progression remains on Character.
type QuestRuntime struct {
	QuestKey          string
	EnteredAtUnix     int64
	ExpiresAtUnix     int64
	ReturnCity        uint8
	CooldownUntilUnix int64
}

// PartyGroup is an account-scoped player group. Members are account ids rather
// than character ids so changing character preserves the group while the
// currently selected character supplies the live name, map and status.
type PartyGroup struct {
	ID              int64
	LeaderAccountID int64
	Members         []PartyGroupMember
}

// PartyGroupMember is one ordered account slot in a PartyGroup.
type PartyGroupMember struct {
	AccountID int64
	Position  uint8
}

// Item is a normalized inventory/equip/cargo entry. Slot preserves the array
// index (positional meaning); empty slots are not represented.
type Item struct {
	// InstanceID is the stable UUID of this physical item. It remains unchanged
	// when the item moves across slots, characters, cargo or a P2P trade.
	InstanceID string
	Slot       int
	Index      int16
	Eff1       uint8
	EffV1      uint8
	Eff2       uint8
	EffV2      uint8
	Eff3       uint8
	EffV3      uint8
	// ExpiresAt is the Unix-seconds expiry for timed items (0 = permanent).
	ExpiresAt  int64
	LeModifier uint8
}

// Affect is a persisted buff/debuff (affect[char][32]).
type Affect struct {
	Type  uint8
	Value uint8
	Level uint16
	Time  uint32
}

// NPCDefinition is a moderator-editable NPC/spawn block (npc-editing-plan.md).
// It is cold configuration owned by Postgres, materialized into a live entity by
// tmServer's single-owner loop — never the reverse. Slug is the stable id;
// TemplateName points at the 816-byte STRUCT_MOB in Release/TMsrv/run/npc/.
type NPCDefinition struct {
	ID           int64
	Slug         string
	TemplateName string
	DisplayName  string
	Enabled      bool
	MapID        int32
	PosX         int32
	PosY         int32
	RouteType    int16
	Merchant     int16
	Shop         []NPCShopItem // merchant stock; overlays the template Carry[]
}

// NPCShopItem is one shop slot of a merchant NPC. Prices are NOT stored here —
// the moderator edits the global catalog price (ItemPriceOverride).
type NPCShopItem struct {
	Slot      int16
	ItemIndex int32
	Quantity  int16 // stack amount; 1 means a single item
	Eff1      uint8
	EffV1     uint8
	Eff2      uint8
	EffV2     uint8
	Eff3      uint8
	EffV3     uint8
}

// ItemPriceOverride is a global per-item price set by a moderator. It overlays
// the content catalog price for every NPC that sells the item.
type ItemPriceOverride struct {
	ItemIndex int32
	Price     int64
}

// SkillDefinition is the server-authoritative rule row for one skill.
type SkillDefinition struct {
	Index, SkillPoint, TargetType, ManaSpent, Delay, Range, InstanceType, InstanceValue       int
	TickType, TickValue, AffectType, AffectValue, AffectTime                                  int
	InstanceAttribute, TickAttribute, Aggressive, MaxTarget, PartyWide, AffectResist, Passive int
	Name                                                                                      string
}

// WorldEventConfig is the moderator-managed global event state (issue #116).
// It is cold configuration owned by Postgres and materialized into the tmServer
// loop through dbServer polling. CurrentIndex is live event progress: tmServer
// advances it after a successful indexed/global event drop and persists it back
// without treating that progress write as a moderator config change.
type WorldEventConfig struct {
	Enabled            bool
	ItemIndex          int32
	Rate               int32
	StartIndex         int32
	CurrentIndex       int32
	EndIndex           int32
	Indexed            bool
	NoticeEnabled      bool
	DoubleExpEnabled   bool
	NewbieEventEnabled bool
}

// MobTemplateStat is a moderator-editable stat override for a raw STRUCT_MOB
// mob/NPC template file (Release/TMsrv/run/npc/<TemplateName>) —
// mob-template-editing-plan.md, the equivalent-tool successor to the legacy
// EDITAPPMOB. It covers every field EDITAPPMOB edits except Carry[] (already
// npc_shop_item) and DB-managed spawn position (already NPCDefinition).
// BaseScore and CurrentScore are not modeled separately: tmServer mirrors the
// same values into both, matching EDITAPPMOB's own `CurrentScore = BaseScore`
// on save. Absence of a row means the raw template bytes are used unchanged.
type MobTemplateStat struct {
	TemplateName string
	DisplayName  string // "" keeps the template file's own name
	Clan         uint8
	Merchant     uint8 // STRUCT_MOB top-level Merchant — distinct from NPCDefinition.Merchant
	Class        uint8
	Coin         int32
	Exp          int64
	SPX, SPY     int32
	Level        int32
	AC           int32
	Damage       int32
	ChaosRate    uint8
	AttackRun    uint8
	Direction    uint8
	Str          int16
	Int          int16
	Dex          int16
	Con          int16
	Special      [4]int16
	MaxHp        int32
	Hp           int32
	MaxMp        int32
	Mp           int32
	LearnedSkill int32
	Magic        uint32
	ScoreBonus   uint16
	SpecialBonus uint16
	SkillBonus   uint16
	Critical     uint8
	SaveMana     uint8
	SkillBar     [4]uint8
	GuildLevel   uint8
	RegenHP      uint16
	RegenMP      uint16
	Resist       [4]int8
	Equip        []MobTemplateEquipItem
}

// MobTemplateEquipItem is one Equip[] slot override for a mob template
// (0..15), same shape as NPCShopItem minus Quantity (equip slots don't stack).
type MobTemplateEquipItem struct {
	Slot      int16
	ItemIndex int32
	Eff1      uint8
	EffV1     uint8
	Eff2      uint8
	EffV2     uint8
	Eff3      uint8
	EffV3     uint8
}

// MobDropRule is one server-authoritative loot roll for a monster template.
// RateDivisor follows the legacy convention: one success in N rolls.
type MobDropRule struct {
	TemplateName string
	Slot         int16
	ItemIndex    int32
	Eff1, EffV1  uint8
	Eff2, EffV2  uint8
	Eff3, EffV3  uint8
	RateDivisor  int32
	ChanceBPS    int32
	Enabled      bool
}

// CombineRate is one PostgreSQL-owned CompRate.txt entry.
type CombineRate struct {
	Family, Key string
	SuccessRate int32
}

// RefineRate is one PostgreSQL-owned SancRate.txt entry.
type RefineRate struct {
	Anvil                   string
	LevelIndex, SuccessRate int32
}

// MobSpawnGenerator is one persisted NPCGener spawn recipe. Runtime population
// counters remain exclusively inside the TM world loop.
type MobSpawnGenerator struct {
	ID                                                                  int32
	LeaderTemplate, FollowerTemplate                                    string
	MinuteGenerate, MaxNumMob, MinGroup, MaxGroup, Formation, RouteType int32
	Waypoints                                                           []MobSpawnWaypoint
	Actions                                                             []MobSpawnAction
}

// MobSpawnWaypoint is one of the five route anchors for a generator.
type MobSpawnWaypoint struct{ Waypoint, X, Y, Range, Wait int32 }

// MobSpawnAction is one fight/die action phrase attached to a generator.
type MobSpawnAction struct {
	Phase  string
	Slot   int32
	Action string
}

// StaticWorldItem is one boot-time gate, door, or decoration.
type StaticWorldItem struct{ Index, X, Y, Rotate int32 }
type MobBinaryTemplate struct {
	Key  string
	Body []byte
}

// MobBehaviorRule configures the server-owned perception, leash, movement and
// respawn behaviour for one concrete monster template.
type MobBehaviorRule struct {
	TemplateName   string
	AggroRadius    int16
	LeashRadius    int16
	MoveIntervalMS int32
	RespawnDelayMS int32
	Enabled        bool
}

// DonateShopItem is one moderator-managed offer in the donate web shop (issue
// #34): an item (index + up to three effect/value pairs) sold for Price units of
// the account's donate balance. It is cold config owned by Postgres — the
// tmServer never reads it; only the web-api serves the vitrine and processes
// purchases. ExpiresDays > 0 makes the delivered item timed.
type DonateShopItem struct {
	ID          int64
	ItemIndex   int32
	Eff1        uint8
	EffV1       uint8
	Eff2        uint8
	EffV2       uint8
	Eff3        uint8
	EffV3       uint8
	Price       int32
	Title       string
	Description string
	Enabled     bool
	ExpiresDays int32
}

// Delivery is one pending item grant the tmServer drains from delivery_queue
// into the account cargo (web-platform-plan.md §mailbox). ExpiresAt on the Item
// is absolute Unix-seconds (0 = permanent).
type Delivery struct {
	ID   int64
	Item Item
}

// DailyRewardItem is one moderator-managed offer in the daily reward catalog
// (issue #35): an item (index + up to three effect/value pairs) claimable once
// per account per UTC calendar day, free of charge. Cold config owned by
// Postgres — the tmServer never reads it; only the web-api serves the vitrine
// and processes claims. ExpiresDays > 0 makes the delivered item timed.
type DailyRewardItem struct {
	ID          int64
	ItemIndex   int32
	Eff1        uint8
	EffV1       uint8
	Eff2        uint8
	EffV2       uint8
	Eff3        uint8
	EffV3       uint8
	Title       string
	Description string
	Enabled     bool
	ExpiresDays int32
}

// TopupOrder is one payment-method-agnostic donate top-up order (web-api). The
// portal owns no database, so the order and the idempotency of its credit live
// in Postgres. ExternalReference (the portal's UUID) is the idempotency anchor;
// PaymentMethod/Status are the wire enums' integer values (1=PIX/2=CREDIT_CARD;
// 1=PENDING/2=PAID). AmountCents is money in integer cents — never a float.
type TopupOrder struct {
	ID                int64
	ExternalReference string
	AccountID         int64
	Credits           int32
	AmountCents       int64
	PaymentMethod     int16
	Status            int16
}
