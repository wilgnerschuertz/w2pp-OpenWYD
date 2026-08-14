package protocol

// EncodeItemExpiry carries an item's server-owned absolute Unix expiry without
// consuming one of STRUCT_ITEM's three legacy effect slots. A zero timestamp
// explicitly clears an old sidecar value after a slot swap or item removal.
// Layout: place u16, slot u16, expiresAt i64 (little-endian).
func EncodeItemExpiry(place, slot int, expiresAt int64) []byte {
	b := make([]byte, 12)
	le.PutUint16(b[0:], uint16(place))
	le.PutUint16(b[2:], uint16(slot))
	le.PutUint64(b[4:], uint64(expiresAt))
	return b
}
