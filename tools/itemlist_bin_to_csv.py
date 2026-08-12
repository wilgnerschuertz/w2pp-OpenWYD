"""Decode the Global client's XOR-obfuscated ItemList.bin into an audit CSV."""

from __future__ import annotations

import argparse
import csv
import struct
from pathlib import Path


RECORD_SIZE = 172
XOR_KEY = 0x5A


def i16(data: bytes, offset: int) -> int:
    return struct.unpack_from("<h", data, offset)[0]


def i32(data: bytes, offset: int) -> int:
    return struct.unpack_from("<i", data, offset)[0]


def decode(input_path: Path, output_path: Path) -> int:
    raw = input_path.read_bytes()
    decoded = bytes(value ^ XOR_KEY for value in raw)
    count, trailing = divmod(len(decoded), RECORD_SIZE)

    headers = ["index", "name", "mesh", "texture", "visual_effect", "req_level",
               "req_str", "req_int", "req_dex", "req_con"]
    headers += [f"effect_{i}_{part}" for i in range(12) for part in ("type", "value")]
    headers += ["price", "unique", "pos", "extra", "grade", "mtype", "mdata",
                "unknown_1", "unknown_2", "unknown_3", "global_extra_hex"]

    output_path.parent.mkdir(parents=True, exist_ok=True)
    written = 0
    with output_path.open("w", newline="", encoding="utf-8") as stream:
        writer = csv.writer(stream)
        writer.writerow(headers)
        for index in range(count):
            record = decoded[index * RECORD_SIZE:(index + 1) * RECORD_SIZE]
            name = record[:64].split(b"\0", 1)[0].decode("cp1252", errors="replace").strip()
            if not name and not any(record[64:]):
                continue
            row = [index, name, i16(record, 64), i16(record, 66), i16(record, 68),
                   i16(record, 70), i16(record, 72), i16(record, 74), i16(record, 76),
                   i16(record, 78)]
            for offset in range(80, 128, 4):
                row.extend((i16(record, offset), i16(record, offset + 2)))
            row.extend((i32(record, 128), i16(record, 132), i32(record, 136),
                        i16(record, 140), i16(record, 142), i16(record, 148),
                        i16(record, 150), i16(record, 134), i32(record, 144),
                        i16(record, 152), record[164:172].hex()))
            writer.writerow(row)
            written += 1

    print(f"records={count} written={written} trailing_bytes={trailing}")
    return written


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("input", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    decode(args.input, args.output)
