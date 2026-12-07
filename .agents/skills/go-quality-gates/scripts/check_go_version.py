#!/usr/bin/env python3
"""Verify Go minor version matches across go.mod and Dockerfile."""

from __future__ import annotations

import re
import sys
from pathlib import Path


def main() -> int:
    root = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(".")
    gomod = root / "go.mod"
    dockerfile = root / "Dockerfile"
    if not gomod.is_file():
        print("go.mod not found", file=sys.stderr)
        return 1
    m = re.search(r"^go\s+(\d+\.\d+)", gomod.read_text(encoding="utf-8"), re.M)
    if not m:
        print("go directive not found in go.mod", file=sys.stderr)
        return 1
    gomod_ver = m.group(1)
    if dockerfile.is_file():
        dm = re.search(r"FROM\s+golang:(\d+\.\d+)", dockerfile.read_text(encoding="utf-8"))
        if dm and dm.group(1) != gomod_ver:
            print(f"Go version mismatch: go.mod={gomod_ver}, Dockerfile={dm.group(1)}", file=sys.stderr)
            return 1
    print(f"OK: Go version {gomod_ver} is consistent.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
