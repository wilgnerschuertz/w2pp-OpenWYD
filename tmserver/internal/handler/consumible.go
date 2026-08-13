package handler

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
