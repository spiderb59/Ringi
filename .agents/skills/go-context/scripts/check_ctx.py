#!/usr/bin/env python3
"""Check Go files for context.Context stored in structs."""

from __future__ import annotations

import re
import sys
from pathlib import Path

STRUCT_CTX_RE = re.compile(r"\b\w+\s+context\.Context\b")


def scan_file(path: Path) -> list[str]:
    issues: list[str] = []
    in_struct = False
    brace_depth = 0
    for lineno, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
        stripped = line.split("//", 1)[0]
        if re.search(r"\btype\s+\w+\s+struct\s*\{", stripped):
            in_struct = True
            brace_depth = stripped.count("{") - stripped.count("}")
            if brace_depth <= 0:
                in_struct = False
            continue
        if in_struct:
            if STRUCT_CTX_RE.search(stripped):
                issues.append(f"{path}:{lineno}: context.Context stored in struct")
            brace_depth += stripped.count("{") - stripped.count("}")
            if brace_depth <= 0:
                in_struct = False
    return issues


def main() -> int:
    target = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(".")
    files = [target] if target.is_file() else sorted(target.rglob("*.go"))
    all_issues: list[str] = []
    for f in files:
        all_issues.extend(scan_file(f))
    for issue in all_issues:
        print(issue, file=sys.stderr)
    return 1 if all_issues else 0


if __name__ == "__main__":
    raise SystemExit(main())
