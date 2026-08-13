"""Validate that the emulator CSV represents the Global ItemList.bin."""

from __future__ import annotations

import argparse
import csv
import struct
from pathlib import Path


RECORD_SIZE = 172
XOR_KEY = 0x5A


def i16(data: bytes, offset: int) -> int:
    return struct.unpack_from("<h", data, offset)[0]


def read_bin(path: Path) -> dict[int, tuple[str, str, tuple[str, ...]]]:
    decoded = bytes(value ^ XOR_KEY for value in path.read_bytes())
    count, _ = divmod(len(decoded), RECORD_SIZE)
    out = {}
    for index in range(count):
        record = decoded[index * RECORD_SIZE:(index + 1) * RECORD_SIZE]
        name = record[:64].split(b"\0", 1)[0].decode("cp1252", errors="replace").strip()
        if not name and not any(record[64:]):
            continue
        req = ".".join(str(i16(record, offset)) for offset in range(70, 80, 2))
        effects = tuple(
            value
            for offset in range(80, 128, 4)
            for value in (f"EF_{i16(record, offset)}", str(i16(record, offset + 2)))
        )
        out[index] = (name, f"{i16(record, 64)}.0", (req, *effects))
    return out


def read_csv(path: Path) -> dict[int, tuple[str, str, tuple[str, ...]]]:
    out = {}
    with path.open(encoding="cp1252", newline="") as stream:
        for fields in csv.reader(stream):
            if len(fields) < 15:
                continue
            try:
                index = int(fields[0])
            except ValueError:
                continue
            effects = tuple(fields[14:-1])
            out[index] = (fields[1].strip(), fields[2].strip(), (fields[3].strip(), *effects))
    return out


def validate(source: Path, target: Path) -> int:
    expected, actual = read_bin(source), read_csv(target)
    errors = []
    for index, value in expected.items():
        if index not in actual:
            errors.append(f"missing index {index}")
            continue
        if value != actual[index]:
            errors.append(f"different index {index}: expected={value[:2]} actual={actual[index][:2]}")
    errors.extend(f"extra index {index}" for index in sorted(set(actual) - set(expected)))
    if errors:
        for error in errors[:20]:
            print(error)
        print(f"FAIL mismatches={len(errors)} expected={len(expected)} actual={len(actual)}")
        return 1
    print(f"OK records={len(expected)}")
    return 0


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("global_bin", type=Path)
    parser.add_argument("emulator_csv", type=Path)
    args = parser.parse_args()
    raise SystemExit(validate(args.global_bin, args.emulator_csv))
