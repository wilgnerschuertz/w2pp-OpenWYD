package protocol

// EncodeItemMetadata carries server-owned metadata for one item slot. The
// legacy STRUCT_ITEM remains byte-for-byte unchanged; the maintained client
// stores this sidecar value only for presentation and never sends it back.
//
// Layout: place u16, slot u16, leModifier u8, reserved[3].
func EncodeItemMetadata(place, slot int, leModifier uint8) []byte {
	b := make([]byte, 8)
	le.PutUint16(b[0:], uint16(place))
	le.PutUint16(b[2:], uint16(slot))
	b[4] = leModifier
	return b
}
