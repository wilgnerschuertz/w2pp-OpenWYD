package handler

import "github.com/jeanluca/w2pp-openwyd/tmserver/internal/world"

// Mount (montaria) attribute bonuses. In legacy WYD a mount's combat stats do NOT
// come from the item's catalog effects — they are read from the g_pMountBonus /
// g_pMountTempBonus tables inside BASE_GetItemAbility (Basedef.cpp:1599-1654) and
// summed into CurrentScore by the normal equip loop. Columns are
// {Attack, Magic, Evasion, Resist, Speed}; the Speed column is applied separately
// by attackRunOf (issue #64), so only the first four matter here.
//
// Both tables are ported verbatim from Basedef.h. They intentionally differ by
// mount; flattening them makes a Porco provide the same combat score as a Grifo.

// mountBonusTable is g_pMountBonus[30][5] — persistent/adult mounts (item indices
// 2360-2389, indexed by sIndex-2360). Basedef.cpp:238.
var mountBonusTable = [30][5]int32{
	{10, 1, 0, 0, 4}, {10, 1, 0, 0, 4}, {50, 10, 0, 0, 5}, {80, 15, 0, 0, 5},
	{100, 20, 0, 0, 4}, {150, 25, 0, 0, 5}, {250, 50, 40, 0, 6}, {300, 60, 50, 0, 6},
	{350, 65, 60, 0, 6}, {400, 70, 70, 0, 6}, {500, 85, 80, 0, 6}, {250, 50, 0, 16, 6},
	{300, 60, 0, 20, 6}, {350, 65, 0, 24, 6}, {400, 70, 0, 28, 6}, {500, 85, 0, 32, 6},
	{550, 90, 0, 0, 6}, {600, 90, 0, 0, 6}, {550, 90, 0, 20, 6}, {650, 100, 60, 28, 6},
	{700, 110, 80, 32, 6}, {570, 90, 20, 16, 6}, {570, 90, 30, 8, 6}, {570, 90, 40, 12, 6},
	{590, 95, 30, 20, 6}, {600, 95, 40, 16, 6}, {600, 95, 50, 16, 6}, {600, 40, 60, 28, 6},
	{300, 95, 60, 28, 6}, {150, 25, 0, 20, 5},
}

// mountTempBonusTable is g_pMountTempBonus[20][5] — temporary/premium mounts (item
// indices 3980-3994, indexed by sIndex-3980). Only 15 rows are defined in the legacy
// Source; the rest stay zero. Basedef.cpp:274.
var mountTempBonusTable = [20][5]int32{
	{35, 7, 0, 0, 6}, {350, 55, 10, 28, 6}, {450, 55, 0, 0, 6},
	{35, 7, 0, 0, 6}, {450, 72, 10, 28, 6}, {450, 72, 0, 0, 6},
	{120, 45, 0, 0, 6}, {450, 72, 10, 28, 6}, {450, 72, 0, 0, 6},
	{325, 35, 16, 28, 6}, {350, 45, 10, 4, 6}, {250, 25, 0, 31, 6},
	{80, 15, 0, 31, 6}, {950, 145, 60, 20, 6}, {950, 145, 60, 20, 6},
	{300, 60, 50, 0, 6}, {350, 65, 60, 0, 6}, {400, 70, 70, 0, 6},
	{500, 85, 80, 0, 6},
}

// mountAttrBonus is one mount's flat contribution to CurrentScore. resist is applied
// identically to all four resistances (the legacy uses g_pMountBonus[cd][3] for every
// EF_RESISTi). magicRaw is the pre-scaling EF_MAGIC value — mountMagicScore turns the
// accumulated raw sum into the final CurrentScore.Magic addend.
type mountAttrBonus struct {
	damage   int32
	magicRaw int32
	parry    int32
	resist   int32
}

// mountBonusFor returns the mount stat bonus for an item equipped in Equip[14],
// replicating BASE_GetItemAbility's mount branch (Basedef.cpp:1599-1654). ok is false
// for any non-mount item, and for an adult mount whose HP has run out (matching the
// legacy stEffect[0].sValue <= 0 guard). Column order is {Attack, Magic, Evasion,
// Resist, Speed}; Speed is handled by attackRunOf, so it is ignored here.
func mountBonusFor(it world.Item) (mountAttrBonus, bool) {
	idx := int(it.Index)

	switch {
	// Adult mounts: Attack/Magic scale with the mount level and require live HP.
	case idx >= 2362 && idx < 2390:
		// The legacy STRUCT_ITEM aliases stEffect[0] (cEffect,cValue) as a 16-bit
		// sValue holding the mount's current HP, and stEffect[1].cEffect as its level.
		hp := int16(uint16(it.Effects[0].Effect) | uint16(it.Effects[0].Value)<<8)
		if hp <= 0 {
			return mountAttrBonus{}, false
		}
		lv := int32(it.Effects[1].Effect)
		row := mountBonusTable[idx-2360]
		return mountAttrBonus{
			damage:   (lv + 20) * row[0] / 100,
			magicRaw: (lv + 15) * row[1] / 100,
			parry:    row[2],
			resist:   row[3],
		}, true

	// Temporary/premium mounts: flat table values, no HP gate or level scaling.
	case idx >= 3980 && idx < 4000:
		row := mountTempBonusTable[idx-3980]
		return mountAttrBonus{
			damage:   row[0],
			magicRaw: row[1],
			parry:    row[2],
			resist:   row[3],
		}, true
	}

	return mountAttrBonus{}, false
}

// mountMagicScore turns the accumulated raw EF_MAGIC+EF_MAGICADD sum (mount bonus plus
// ordinary equipment's flat magic-attack, see equipBonus.magicRaw) into the
// CurrentScore.Magic addend: magic = (sum + 1) / 4 (Basedef.cpp:3194-3195). Zero when
// there is no equip magic.
func mountMagicScore(raw int32) int32 {
	if raw <= 0 {
		return 0
	}
	return (raw + 1) / 4
}

// resistCap is the per-resistance ceiling the legacy applies to a player's
// equipment-derived resist (CMob.cpp:640-643, min(value, 100)).
const resistCap = 100

// criticalCap is the maximum partial-critical chance accepted by the gameplay
// rules. The wire field is a byte, but values above 102 would make item/skill
// combinations exceed the configured balance ceiling.
const criticalCap = 102

// clampResist caps an equipment-derived resistance at the legacy ceiling.
func clampResist(v int16) int16 {
	if v > resistCap {
		return resistCap
	}
	return v
}
