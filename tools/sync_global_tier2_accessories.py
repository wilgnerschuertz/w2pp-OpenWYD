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
