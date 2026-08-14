package protocol

// ItemModifier is an extensible, server-authoritative item attribute. Values
// use int64 so they are not limited by the legacy STRUCT_ITEM byte fields.
type ItemModifier struct {
	Key   uint16
	Mode  uint8
	Value int64
}

const (
	ItemModifierFlat uint8 = iota
	ItemModifierPercent
	ItemModifierMultiplier
)

const (
	ItemModifierDamagePvP uint16 = iota + 1
	ItemModifierDefensePvP
	ItemModifierDamagePvM
	ItemModifierDefensePvM
	ItemModifierDefense
	ItemModifierDamage
	ItemModifierAttackSpeed
	ItemModifierMagicAttack
	ItemModifierHP
	// Critical stores hundredths of one percent: 500 means 5.00%.
	ItemModifierCritical
	ItemModifierSkillLearning
	ItemModifierImmunity
	ItemModifierSkillDelay
	ItemModifierDamageAbsorb
	ItemModifierDamagePiercing
	ItemModifierExperienceBonus
	ItemModifierDropBonus
)

// EncodeItemModifiers encodes a variable list: place u16, slot u16, count u16,
// followed by {key u16, mode u8, reserved u8, value i64} entries.
func EncodeItemModifiers(place, slot int, modifiers []ItemModifier) []byte {
	b := make([]byte, 6+len(modifiers)*12)
	le.PutUint16(b[0:], uint16(place))
	le.PutUint16(b[2:], uint16(slot))
	le.PutUint16(b[4:], uint16(len(modifiers)))
	for i, modifier := range modifiers {
		o := 6 + i*12
		le.PutUint16(b[o:], modifier.Key)
		b[o+2] = modifier.Mode
		le.PutUint64(b[o+4:], uint64(modifier.Value))
	}
	return b
}
