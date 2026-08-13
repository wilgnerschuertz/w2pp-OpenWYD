package handler

import "time"

const (
	pocaoGo7Index  int16 = 3379
	pocaoGo15Index int16 = 3380
	pocaoGo30Index int16 = 3381
)

func isPocaoGo(index int16) bool {
	return index == pocaoGo7Index || index == pocaoGo15Index || index == pocaoGo30Index
}

func pocaoGoDuration(index int16) time.Duration {
	switch index {
	case pocaoGo7Index:
		return 7 * 24 * time.Hour
	case pocaoGo15Index:
		return 15 * 24 * time.Hour
	case pocaoGo30Index:
		return 30 * 24 * time.Hour
	default:
		return 0
	}
}

// ConsumibleRule documents consumables that create a visible or gameplay buff.
// The execution path remains in item.go so all item mutations stay inside the
// single-owner world loop; this catalog is used by tests and the validation
// report to keep the tested set explicit.
type ConsumibleRule struct {
	Index    int
	Name     string
	Buff     string
	Duration string
}

// ConsumibleDefinition describes the action selected by EF_38. It covers
// every Global volatile class, including actions that do not create an Affect.
type ConsumibleDefinition struct {
	Volatile int
	Behavior string
	Buff     bool
}

// ConsumibleDefinitionFor returns the server rule for a Global EF_38 value.
// Unknown values remain explicit so useItem can reject them safely instead of
// consuming an item without applying its intended behavior.
func ConsumibleDefinitionFor(volatile int) ConsumibleDefinition {
	definition := ConsumibleDefinition{Volatile: volatile, Behavior: "unmapped"}
	if (volatile >= volWaterMLo && volatile <= volWaterMHi) ||
		(volatile >= volWaterNLo && volatile <= volWaterNHi) ||
		(volatile >= volWaterALo && volatile <= volWaterAHi) {
		definition.Behavior = "water quest scroll"
		return definition
	}
	switch volatile {
	case volHpMpPotion:
		definition.Behavior = "restore hp/mp"
	case volDustOri, volDustLac:
		definition.Behavior = "refine item"
	case volFairyDust:
		definition.Behavior = "increase fairy level"
	case volMountFeed:
		definition.Behavior = "feed mount"
	case volRecallScroll, volGemaEstelar, volPortalScroll:
		definition.Behavior = "teleport or save location"
	case volBuffKappa, volBuffKappa30, volBuffKappa20h, volBuffCombat, volBuffCombat60, volBuffCombat20h, volBuffMental, volBuffMental60, volBuffMental20h, volVigor, volFrango, volChocolate, volCoracaoDoce:
		definition.Behavior, definition.Buff = "apply timed affect", true
	case volDivine7, volDivine30:
		definition.Behavior, definition.Buff = "apply divine affect", true
	case volGemDiamond, volGemEmerald, volGemCoral, volGemGarnet:
		definition.Behavior = "apply base gem"
	case volJoiaPvP, volJoiaRecovery:
		definition.Behavior, definition.Buff = "apply jewel affect", true
	case volExpChest, volQuestExp:
		definition.Behavior = "grant experience"
	case volSilverBar:
		definition.Behavior = "convert currency"
	case volMagicBean:
		definition.Behavior = "apply or remove dye"
	case volAdamantita:
		definition.Behavior = "upgrade equipment"
	case volClasses:
		definition.Behavior = "apply class item"
	case volEntradaTerritorio:
		definition.Behavior = "enter territory quest"
	}
	return definition
}

// ConsumibleCatalog converts the complete EF_38 map loaded from ItemList into
// a deterministic catalog. EF_38 is the Global numeric representation of
// EF_VOLATILE; therefore this includes consumables that do not create buffs.
func ConsumibleCatalog(volatiles map[int]int) []ConsumibleRule {
	rules := make([]ConsumibleRule, 0, len(volatiles))
	for index, volatile := range volatiles {
		_ = volatile
		rules = append(rules, ConsumibleRule{Index: index})
	}
	for i := 1; i < len(rules); i++ {
		for j := i; j > 0 && rules[j].Index < rules[j-1].Index; j-- {
			rules[j], rules[j-1] = rules[j-1], rules[j]
		}
	}
	return rules
}

// BuffConsumibles is the initial server-owned catalog of consumables that
// activate an Affect. Items without an Affect (healing, teleport, refining,
// quest and currency items) are intentionally outside this list.
var BuffConsumibles = []ConsumibleRule{
	{787, "Poção Kappa", "Kappa", "10 minutos"},
	{3310, "Poção Kappa", "Kappa", "30 minutos"},
	{3319, "Poção Kappa", "Kappa", "20 horas"},
	{1764, "Poção de Combate", "Combate", "10 minutos"},
	{3311, "Poção de Combate", "Combate", "1 hora"},
	{3320, "Poção de Combate", "Combate", "20 horas"},
	{1765, "Poção Mental", "Mental", "10 minutos"},
	{3312, "Poção Mental", "Mental", "1 hora"},
	{3321, "Poção Mental", "Mental", "20 horas"},
	{3361, "Poção Sephira", "Sephira", "7 dias"},
	{3362, "Poção Sephira", "Sephira", "15 dias"},
	{3363, "Poção Sephira", "Sephira", "30 dias"},
	{416, "Antídoto", "Antídoto", "30 minutos"},
	{3379, "Poção Go", "Divina/Go", "7 dias"},
	{3380, "Poção Go", "Divina/Go", "15 dias"},
	{3381, "Poção Go", "Divina/Go", "30 dias"},
}
