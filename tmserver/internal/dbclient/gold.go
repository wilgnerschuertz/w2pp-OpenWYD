package dbclient

func goldOrLegacy(gold int64, legacy int32) int64 {
	if gold == 0 && legacy > 0 {
		return int64(legacy)
	}
	return gold
}
