"""Convert the Global ItemList.bin to the emulator's ItemList.csv layout."""

from __future__ import annotations

import argparse
import csv
import struct
from pathlib import Path


RECORD_SIZE = 172
XOR_KEY = 0x5A


def i16(record: bytes, offset: int) -> int:
    return struct.unpack_from("<h", record, offset)[0]


def i32(record: bytes, offset: int) -> int:
    return struct.unpack_from("<i", record, offset)[0]


def convert(source: Path, target: Path) -> int:
    decoded = bytes(value ^ XOR_KEY for value in source.read_bytes())
    count, _ = divmod(len(decoded), RECORD_SIZE)
    written = 0
    target.parent.mkdir(parents=True, exist_ok=True)

    with target.open("w", newline="", encoding="utf-8") as stream:
        writer = csv.writer(stream, lineterminator="\n")
        for index in range(count):
            record = decoded[index * RECORD_SIZE:(index + 1) * RECORD_SIZE]
            name = record[:64].split(b"\0", 1)[0].decode("cp1252", errors="replace").strip()
            if not name and not any(record[64:]):
                continue

            requirements = ".".join(str(i16(record, offset)) for offset in range(70, 80, 2))
            # The emulator schema keeps unique/position/extra/grade before the
            # 12 effect pairs. These are the corresponding Global binary fields.
            fields = [
                index,
                name,
                f"{i16(record, 64)}.0",
                requirements,
                i16(record, 132),  # unique
                0,
                i32(record, 136),  # position mask
                i16(record, 140),  # extra/result item
                i16(record, 142),  # grade
                i16(record, 148),  # mtype
                i16(record, 150),  # mdata
                i16(record, 134),
                i32(record, 144),
                i16(record, 152),
            ]
            for offset in range(80, 128, 4):
                fields.extend((f"EF_{i16(record, offset)}", i16(record, offset + 2)))
            fields.append("0.0.0.0")
            writer.writerow(fields)
            written += 1

    return written


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("target", type=Path)
    args = parser.parse_args()
    print(f"records={convert(args.source, args.target)}")
