// Package skillbin renders the WYD client's encrypted SkillData.bin from the
// server-authoritative PostgreSQL skill catalog.
package skillbin

import (
	"encoding/binary"
	"fmt"

	"github.com/jeanluca/w2pp-openwyd/internal/domain"
)

const (
	// RecordSize is sizeof(STRUCT_SPELL) in the 7662 client.
	RecordSize = 96
	// RecordCount is MAX_SKILLINDEX in the client table.
	RecordCount = 248
	// TrailerSize is the opaque footer shipped with the client file. The client
	// patch disables the legacy checksum checks, so it is retained from the base
	// file rather than invented by the server.
	TrailerSize = 4

	fileSize = RecordSize*RecordCount + TrailerSize
	xorKey   = byte(0x5A)
)

// Render overlays PostgreSQL-owned fields onto a known-good client SkillData.bin.
// The two Act arrays (bytes 52..67) are client animation data absent from the
// relational model and are deliberately preserved from base. The opaque footer
// is preserved too, keeping this operation safe for the patched 7662 client.
func Render(base []byte, definitions []domain.SkillDefinition) ([]byte, error) {
	if len(base) != fileSize {
		return nil, fmt.Errorf("skillbin: base size %d, want %d", len(base), fileSize)
	}

	plain := make([]byte, len(base))
	for i, b := range base {
		plain[i] = b ^ xorKey
	}
	for _, d := range definitions {
		if d.Index < 0 || d.Index >= RecordCount {
			return nil, fmt.Errorf("skillbin: skill index %d outside [0,%d)", d.Index, RecordCount)
		}
		off := d.Index * RecordSize
		put32(plain, off, []int{
			d.SkillPoint, d.TargetType, d.ManaSpent, d.Delay, d.Range,
			d.InstanceType, d.InstanceValue, d.TickType, d.TickValue,
			d.AffectType, d.AffectValue, d.AffectTime,
		})
		// Offset 48 is an unused legacy integer. Preserve its base-file value;
		// the ClientPatch changes this field for a limited set of old client rows.
		put32(plain, off+52+16, []int{
			d.InstanceAttribute, d.TickAttribute, d.Aggressive, d.MaxTarget,
			d.PartyWide, d.AffectResist, d.Passive,
		})
	}

	out := make([]byte, len(plain))
	for i, b := range plain {
		out[i] = b ^ xorKey
	}
	return out, nil
}

func put32(dst []byte, offset int, values []int) {
	for i, v := range values {
		binary.LittleEndian.PutUint32(dst[offset+i*4:], uint32(int32(v)))
	}
}
