"""Copy the official Global Tier-2 accessory records into the 7.69 runtime.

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
ITEM_IDS = (5705, *range(5707, 5714), *range(5758, 5764))

# Canonical Portuguese names used by the evolution quests. The numerical stats
# remain byte-for-byte those authored by the Global ItemList.
CANONICAL_NAMES = {
    5721: "Cinto de MP I", 5700: "Cinto de MP II", 5707: "Cinto de MP III",
    5722: "Cinto de HP I", 5701: "Cinto de HP II", 5708: "Cinto de HP III",
    5723: "Cinto Vel. Atq I", 5702: "Cinto Vel. Atq II", 5709: "Cinto Vel. Atq III",
    5724: "Cinto Atq. Mag I", 5703: "Cinto Atq. Mag II", 5710: "Cinto Atq. Mag III",
    5725: "Cinto de Dano I", 5704: "Cinto de Dano II", 5711: "Cinto de Dano III",
    5771: "Colar de MP I", 5750: "Colar de MP II", 5757: "Colar de MP III",
    5772: "Colar de HP I", 5751: "Colar de HP II", 5758: "Colar de HP III",
    5773: "Colar Vel. Atq I", 5752: "Colar Vel. Atq II", 5759: "Colar Vel. Atq III",
    5774: "Colar Atq. Mag I", 5753: "Colar Atq. Mag II", 5760: "Colar Atq. Mag III",
    5775: "Colar de Dano I", 5754: "Colar de Dano II", 5761: "Colar de Dano III",
}


def decoded(path: Path) -> bytearray:
    return bytearray(value ^ XOR_KEY for value in path.read_bytes())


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


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("global_itemlist", type=Path)
    parser.add_argument("runtime_itemlist", type=Path)
    args = parser.parse_args()
    sync(args.global_itemlist, args.runtime_itemlist)
    print(f"synced {len(ITEM_IDS)} Tier-2 accessory records")
