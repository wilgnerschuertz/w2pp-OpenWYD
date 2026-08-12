package grpcsrv

const maxLegacyGold = int64(2_000_000_000)

func goldOrLegacy(gold int64, legacy int32) int64 {
	if gold == 0 && legacy > 0 {
		return int64(legacy)
	}
	return gold
}

func legacyGold(gold int64) int32 {
	if gold > maxLegacyGold {
		return int32(maxLegacyGold)
	}
	return int32(gold)
}
