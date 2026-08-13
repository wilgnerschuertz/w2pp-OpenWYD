from __future__ import annotations

import argparse
from pathlib import Path


RECORD_SIZE = 172
XOR_KEY = 0x5A


def disable(path: Path, indexes: set[int]) -> None:
    data = bytearray(path.read_bytes())
    decoded = bytearray(value ^ XOR_KEY for value in data)
    for index in indexes:
        start = index * RECORD_SIZE
        if start + RECORD_SIZE <= len(decoded):
            decoded[start:start + RECORD_SIZE] = b"\0" * RECORD_SIZE
    path.write_bytes(bytes(value ^ XOR_KEY for value in decoded))


if __name__ == "__main__":
    parser = argparse.ArgumentParser()
    parser.add_argument("itemlist", type=Path)
    parser.add_argument("indexes", nargs="+", type=int)
    args = parser.parse_args()
    disable(args.itemlist, set(args.indexes))
