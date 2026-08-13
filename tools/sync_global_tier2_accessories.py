"""Synchronize the official Global accessory progression into the 7.69 runtime.

The original runtime reserves the item IDs but leaves these records empty.  The
first 164 bytes of Global's 172-byte record match the legacy layout.  Only the
padding marker differs (255 versus the 7.69 client's 128), so preserve the
legacy marker while copying the official name, slot and effects.
"""

from __future__ import annotations

import argparse
import struct
from pathlib import Path


XOR_KEY = 0x5A
GLOBAL_RECORD_SIZE = 172
LEGACY_RECORD_SIZE = 164
LEGACY_RECORDS = 6500
ITEM_NAME_RECORD_SIZE = 68
ITEM_IDS = (
    5700, 5701, 5702, 5703, 5704, 5706, 5707, 5708, 5709, 5710, 5711, 5713,
    5721, 5722, 5723, 5724, 5725, 5726,
    5750, 5751, 5752, 5753, 5754, 5756, 5757, 5758, 5759, 5760, 5761, 5763,
    5771, 5772, 5773, 5774, 5775, 5776,
)

# Canonical Portuguese names used by the evolution quests. The numerical stats
# remain byte-for-byte those authored by the Global ItemList.
CANONICAL_NAMES = {
    5721: "Cinto de Mana (Tier 1)", 5700: "Cinto de Mana (Tier 2)", 5707: "Cinto de Mana (Tier 3)",
    5722: "Cinto de HP (Tier 1)", 5701: "Cinto de HP (Tier 2)", 5708: "Cinto de HP (Tier 3)",
    5725: "Cinto de Dano (Tier 1)", 5704: "Cinto de Dano (Tier 2)", 5711: "Cinto de Dano (Tier 3)",
    5724: "Cinto de Ataque Magico (Tier 1)", 5703: "Cinto de Ataque Magico (Tier 2)", 5710: "Cinto de Ataque Magico (Tier 3)",
    5723: "Cinto de Velocidade de Ataque (Tier 1)", 5702: "Cinto de Velocidade de Ataque (Tier 2)", 5709: "Cinto de Velocidade de Ataque (Tier 3)",
    5726: "Cinto de Defesa (Tier 1)", 5706: "Cinto de Defesa (Tier 2)", 5713: "Cinto de Defesa (Tier 3)",
    5771: "Colar de Mana (Tier 1)", 5750: "Colar de Mana (Tier 2)", 5757: "Colar de Mana (Tier 3)",
    5772: "Colar de HP (Tier 1)", 5751: "Colar de HP (Tier 2)", 5758: "Colar de HP (Tier 3)",
    5775: "Colar de Dano (Tier 1)", 5754: "Colar de Dano (Tier 2)", 5761: "Colar de Dano (Tier 3)",
    5774: "Colar de Ataque Magico (Tier 1)", 5753: "Colar de Ataque Magico (Tier 2)", 5760: "Colar de Ataque Magico (Tier 3)",
    5773: "Colar de Velocidade de Ataque (Tier 1)", 5752: "Colar de Velocidade de Ataque (Tier 2)", 5759: "Colar de Velocidade de Ataque (Tier 3)",
    5776: "Colar de Defesa (Tier 1)", 5756: "Colar de Defesa (Tier 2)", 5763: "Colar de Defesa (Tier 3)",
}


def decoded(path: Path) -> bytearray:
    return bytearray(value ^ XOR_KEY for value in path.read_bytes())


def sync_item_name_file(path: Path) -> None:
    """Apply the client-side name override format used after ItemList.bin.

    Each record is an item index plus 64 bytes.  The legacy reader subtracts
    the character offset from bytes 0..61, so a correct ItemList name alone is
    not enough when this optional override contains an older translation.
    """
    if not path.is_file():
        return
    data = bytearray(path.read_bytes())
    if len(data) % ITEM_NAME_RECORD_SIZE:
        raise ValueError(f"unexpected Itemname.bin size: {path}")
    offsets: dict[int, int] = {}
    for offset in range(0, len(data), ITEM_NAME_RECORD_SIZE):
        index = struct.unpack_from("<i", data, offset)[0]
        if index >= 0:
            offsets[index] = offset
    for item_id, name in CANONICAL_NAMES.items():
        offset = offsets.get(item_id)
        if offset is None:
            offset = len(data)
            data.extend(b"\0" * ITEM_NAME_RECORD_SIZE)
        struct.pack_into("<i", data, offset, item_id)
        encoded = bytearray(name.encode("cp1252"))
        if len(encoded) > 61:
            raise ValueError(f"item name too long for Itemname.bin: {name}")
        encoded.extend(b"\0" * (64 - len(encoded)))
        for char_offset in range(62):
            encoded[char_offset] = (encoded[char_offset] + char_offset) & 0xFF
        data[offset + 4:offset + ITEM_NAME_RECORD_SIZE] = encoded
    path.write_bytes(data)


def sync(global_path: Path, runtime_path: Path) -> None:
    source = decoded(global_path)
    target = decoded(runtime_path)
    expected = LEGACY_RECORDS * LEGACY_RECORD_SIZE + 4
    if len(target) != expected:
        raise ValueError(f"unexpected legacy ItemList size: {len(target)}")

    for item_id in ITEM_IDS:
        source_record = source[item_id * GLOBAL_RECORD_SIZE:(item_id + 1) * GLOBAL_RECORD_SIZE]
        if len(source_record) != GLOBAL_RECORD_SIZE or not source_record[:64].rstrip(b"\0"):
            raise ValueError(f"Global record {item_id} is empty")
        record = bytearray(source_record[:LEGACY_RECORD_SIZE])
        for offset in range(80, 128, 4):
            if struct.unpack_from("<h", record, offset)[0] == 255:
                struct.pack_into("<h", record, offset, 128)
        target[item_id * LEGACY_RECORD_SIZE:(item_id + 1) * LEGACY_RECORD_SIZE] = record

    for item_id, name in CANONICAL_NAMES.items():
        encoded_name = name.encode("cp1252")
        offset = item_id * LEGACY_RECORD_SIZE
        target[offset:offset + 64] = encoded_name.ljust(64, b"\0")

    runtime_path.with_suffix(runtime_path.suffix + ".tier2-backup").write_bytes(
        bytes(value ^ XOR_KEY for value in decoded(runtime_path))
    )
    runtime_path.write_bytes(bytes(value ^ XOR_KEY for value in target))
    sync_item_name_file(runtime_path.with_name("Itemname.bin"))
    sync_item_name_file(runtime_path.parent / "UI" / "Itemname.bin")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("global_itemlist", type=Path)
    parser.add_argument("runtime_itemlist", type=Path)
    args = parser.parse_args()
    sync(args.global_itemlist, args.runtime_itemlist)
    print(f"synced {len(ITEM_IDS)} accessory progression records")
