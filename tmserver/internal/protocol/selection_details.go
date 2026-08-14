package protocol

// SelectionDetail is the non-legacy portion of one character-card. The legacy
// STRUCT_SELCHAR remains untouched, preserving compatibility with the original UI.
type SelectionDetail struct {
	Slot, Citizen, LastCity              uint8
	CapeIndex                            uint16
	GuildID                              uint16
	Gold, Exp                            int64
	MaxHP, HP, MaxMP, MP                 int32
	ScoreBonus, SpecialBonus, SkillBonus uint16
	Special                              [4]int16
}

const selectionDetailSize = 48

// EncodeSelectionDetails writes four fixed records, one for each character slot.
func EncodeSelectionDetails(details []SelectionDetail) []byte {
	b := make([]byte, 4*selectionDetailSize)
	for _, d := range details {
		if d.Slot > 3 {
			continue
		}
		o := int(d.Slot) * selectionDetailSize
		b[o], b[o+1], b[o+2] = d.Slot, d.Citizen, d.LastCity
		le.PutUint16(b[o+4:], d.CapeIndex)
		le.PutUint16(b[o+6:], d.GuildID)
		le.PutUint64(b[o+8:], uint64(d.Gold))
		le.PutUint64(b[o+16:], uint64(d.Exp))
		le.PutUint32(b[o+24:], uint32(d.MaxHP))
		le.PutUint32(b[o+28:], uint32(d.HP))
		le.PutUint32(b[o+32:], uint32(d.MaxMP))
		le.PutUint32(b[o+36:], uint32(d.MP))
		le.PutUint16(b[o+40:], d.ScoreBonus)
		le.PutUint16(b[o+42:], d.SpecialBonus)
		le.PutUint16(b[o+44:], d.SkillBonus)
		le.PutUint16(b[o+46:], uint16(d.Special[0]))
	}
	return b
}
