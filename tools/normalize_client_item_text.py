"""Generate readable Client item names/help from the canonical emulator catalog."""

from __future__ import annotations

import argparse
import csv
import re
import struct
from pathlib import Path


MAX_ITEMLIST = 14500
NAME_RECORD_SIZE = 68
COLOR_PREFIX = re.compile(r"^([0-9A-Fa-f]{6,8})([ \t]*)(.*)$")


def read_catalog(path: Path) -> dict[int, str]:
    names = {}
    # ItemList.csv follows the legacy Windows-1252 encoding used by WYD 760.
    with path.open(encoding="cp1252", newline="") as stream:
        for fields in csv.reader(stream):
            if len(fields) < 2:
                continue
            try:
                index = int(fields[0])
            except ValueError:
                continue
            if 0 <= index < MAX_ITEMLIST:
                names[index] = fields[1].strip().replace("_", " ")
    return names


def write_itemname(path: Path, names: dict[int, str]) -> None:
    with path.open("wb") as stream:
        for index in sorted(names):
            raw = bytearray(64)
            encoded = names[index].encode("cp1252", errors="replace")[:63]
            raw[:len(encoded)] = encoded
            # The original client subtracts the byte position when reading.
            for offset in range(62):
                raw[offset] = (raw[offset] + offset) & 0xFF
            stream.write(struct.pack("<i", index))
            stream.write(raw)


def normalize_help(source: Path, target: Path) -> None:
    lines = source.read_text(encoding="cp1252", errors="replace").splitlines()
    normalized = []
    for line in lines:
        if line and not line.lstrip().isdigit():
            match = COLOR_PREFIX.match(line)
            if match:
                line = f"{match.group(1)}{match.group(2)}{match.group(3).replace('_', ' ')}"
            else:
                line = line.replace("_", " ")
        normalized.append(line)
    target.write_text("\n".join(normalized) + "\n", encoding="cp1252", errors="replace")


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("catalog", type=Path)
    parser.add_argument("itemname", type=Path)
    parser.add_argument("help_source", type=Path)
    parser.add_argument("help_target", type=Path)
    args = parser.parse_args()
    catalog = read_catalog(args.catalog)
    write_itemname(args.itemname, catalog)
    normalize_help(args.help_source, args.help_target)
    print(f"names={len(catalog)} help={args.help_target}")
