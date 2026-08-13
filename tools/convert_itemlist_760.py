"""Convert the WYD 760 ItemList.bin to the current Global-compatible layout."""

from __future__ import annotations

import argparse
import csv
import struct
from pathlib import Path


SOURCE_TRAILER = 4
SOURCE_RECORD_SIZE = 164
TARGET_RECORD_SIZE = 172
XOR_KEY = 0x5A


def i16(record: bytes, offset: int) -> int:
    return struct.unpack_from("<h", record, offset)[0]


def i32(record: bytes, offset: int) -> int:
    return struct.unpack_from("<i", record, offset)[0]


def convert(source: Path, target_bin: Path, target_csv: Path) -> int:
    decoded = bytes(value ^ XOR_KEY for value in source.read_bytes())
    if len(decoded) < SOURCE_TRAILER or (len(decoded) - SOURCE_TRAILER) % SOURCE_RECORD_SIZE:
        raise ValueError("ItemList.bin do WYD 760 não possui o tamanho esperado")

    records = (len(decoded) - SOURCE_TRAILER) // SOURCE_RECORD_SIZE
    target_bin.parent.mkdir(parents=True, exist_ok=True)
    target_csv.parent.mkdir(parents=True, exist_ok=True)
    written = 0

    with target_csv.open("w", newline="", encoding="cp1252") as stream:
        writer = csv.writer(stream, lineterminator="\n")
        with target_bin.open("wb") as binary:
            # Both formats keep four reserved bytes after the final record.
            for index in range(records):
                record = decoded[index * SOURCE_RECORD_SIZE:(index + 1) * SOURCE_RECORD_SIZE]
                # The old client stores the same STRUCT_ITEMLIST used by the
                # emulator (164 bytes); the current client appends 8 reserved bytes.
                binary.write(bytes(value ^ XOR_KEY for value in record + b"\0" * 8))

                name = record[:64].split(b"\0", 1)[0].decode("cp1252", errors="replace").strip()
                if not name and not any(record[64:]):
                    continue

                requirements = ".".join(str(i16(record, offset)) for offset in range(70, 80, 2))
                fields = [
                    index, name, f"{i16(record, 64)}.0", requirements,
                    i16(record, 132), 0, i32(record, 136), i16(record, 140),
                    i16(record, 142), i16(record, 148), i16(record, 150),
                    i16(record, 134), i32(record, 144), i16(record, 152),
                ]
                for offset in range(80, 128, 4):
                    fields.extend((f"EF_{i16(record, offset)}", i16(record, offset + 2)))
                fields.append("0.0.0.0")
                writer.writerow(fields)
                written += 1
            binary.write(bytes([XOR_KEY]) * SOURCE_TRAILER)

    return written


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("source", type=Path)
    parser.add_argument("target_bin", type=Path)
    parser.add_argument("target_csv", type=Path)
    args = parser.parse_args()
    print(f"records={convert(args.source, args.target_bin, args.target_csv)}")
