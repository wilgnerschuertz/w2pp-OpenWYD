package protocol

// ExtendedGoldData carries the balances whose authoritative values no longer
// fit in the signed 32-bit fields of the legacy client packets.
type ExtendedGoldData struct {
	Gold      int64
	CargoGold int64
}

const extendedGoldSize = HeaderSize + 4*4

// EncodeExtendedGold encodes MSG_ExtendedGold (0x0EDE). Each 64-bit value is
// split into two little-endian DWORDs so its layout is identical in Go and in
// the maintained 32-bit client.
func EncodeExtendedGold(d ExtendedGoldData) []byte {
	b := make([]byte, extendedGoldSize-HeaderSize)
	le.PutUint32(b[0:], uint32(d.Gold))
	le.PutUint32(b[4:], uint32(uint64(d.Gold)>>32))
	le.PutUint32(b[8:], uint32(d.CargoGold))
	le.PutUint32(b[12:], uint32(uint64(d.CargoGold)>>32))
	return b
}
