#!/usr/bin/env python3
"""Validate bilingual screen design docs (docs/{jp,en}/screens/**) against source code.

Stdlib-only checker enforced in `make lint` and CI from commit D1 onwards.
"""

from __future__ import annotations

import json
import re
import sys
from pathlib import Path

REQUIRED_KEYS = (
    "screen_id",
    "routes",
    "components",
    "permissions",
    "operations",
    "testids",
    "i18n_prefix",
    "audit_events",
)

IGNORED_FILES = {"README.md", "CONVENTIONS.md", "TEMPLATE.md"}


def parse_front_matter(text: str) -> tuple[dict[str, object], str]:
    lines = text.splitlines()
    if not lines or lines[0].strip() != "---":
        raise ValueError("missing opening YAML front matter delimiter '---'")
    end = None
    for i in range(1, len(lines)):
        if lines[i].strip() == "---":
            end = i
            break
    if end is None:
        raise ValueError("missing closing YAML front matter delimiter '---'")

    data: dict[str, object] = {}
    current_key: str | None = None
    for raw in lines[1:end]:
        if not raw.strip() or raw.strip().startswith("#"):
            continue
        if raw.startswith("  - ") or raw.startswith("- "):
            if current_key is None or not isinstance(data.get(current_key), list):
                raise ValueError(f"unexpected list item in front matter: {raw!r}")
            item = raw.split("- ", 1)[1].strip()
            data[current_key].append(item)  # type: ignore[union-attr]
            continue
        if ":" not in raw:
            raise ValueError(f"invalid front matter line: {raw!r}")
        key, val = raw.split(":", 1)
        key = key.strip()
        val = val.strip()
        if val == "[]":
            data[key] = []
            current_key = key
        elif val == "":
            data[key] = []
            current_key = key
        else:
            data[key] = val
            current_key = None

    body = "\n".join(lines[end + 1 :])
    return data, body


def extract_heading_levels(body: str) -> list[int]:
    levels: list[int] = []
    in_fence = False
    for line in body.splitlines():
        if line.strip().startswith("```"):
            in_fence = not in_fence
            continue
        if in_fence:
            continue
        m = re.match(r"^(#{1,6})\s+\S", line)
        if m:
            levels.append(len(m.group(1)))
    return levels


def load_operation_ids(root: Path) -> set[str]:
    text = (root / "api" / "openapi.yaml").read_text(encoding="utf-8")
    return set(re.findall(r"^\s*operationId:\s*([A-Za-z0-9_.-]+)\s*$", text, flags=re.M))


def load_router_permissions(root: Path) -> dict[str, set[str]]:
    text = (root / "web" / "src" / "router" / "index.ts").read_text(encoding="utf-8")
    perms_by_path: dict[str, set[str]] = {}
    for m in re.finditer(r"path:\s*'([^']+)'(.*?)(?=\n\s*\{|\n\s*\],)", text, flags=re.S):
        route_path = m.group(1)
        block = m.group(2)
        pm = re.search(r"permissions:\s*\[([^\]]*)\]", block)
        if pm:
            perms_by_path[route_path] = set(re.findall(r"'([^']+)'", pm.group(1)))
        else:
            perms_by_path[route_path] = set()
    return perms_by_path


def load_web_testids(root: Path) -> set[str]:
    found: set[str] = set()
    web_src = root / "web" / "src"
    for ext in ("*.vue", "*.ts"):
        for path in web_src.rglob(ext):
            if "__tests__" in path.parts:
                continue
            text = path.read_text(encoding="utf-8")
            for m in re.finditer(r'data-testid="([^"]+)"', text):
                found.add(m.group(1))
            for m in re.finditer(r'confirm-test-id="([^"]+)"', text):
                found.add(m.group(1))
            for m in re.finditer(r"testId:\s*'([^']+)'", text):
                found.add(m.group(1))
    return found


def load_i18n_prefixes(root: Path, locale: str) -> set[str]:
    data = json.loads((root / "web" / "src" / "i18n" / f"{locale}.json").read_text(encoding="utf-8"))
    return set(data.keys())


def load_backend_audit_events(root: Path) -> set[str]:
    events: set[str] = set()
    for base in ("internal", "cmd"):
        base_dir = root / base
        if not base_dir.exists():
            continue
        for path in base_dir.rglob("*.go"):
            if path.name.endswith("_test.go"):
                continue
            text = path.read_text(encoding="utf-8")
            for m in re.finditer(r'EventType:\s*"([a-z0-9_.]+)"', text):
                events.add(m.group(1))
            for m in re.finditer(r'EventType[A-Za-z0-9_]*\s*=\s*"([a-z0-9_.]+)"', text):
                events.add(m.group(1))
    return events


def discover_screen_docs(base: Path) -> dict[str, Path]:
    docs: dict[str, Path] = {}
    if not base.exists():
        return docs
    for path in sorted(base.rglob("*.md")):
        if path.name in IGNORED_FILES:
            continue
        rel = path.relative_to(base).as_posix()
        docs[rel] = path
    return docs


def validate_repo(root: Path) -> list[str]:
    errors: list[str] = []
    jp_base = root / "docs" / "jp" / "screens"
    en_base = root / "docs" / "en" / "screens"
    jp_docs = discover_screen_docs(jp_base)
    en_docs = discover_screen_docs(en_base)

    if set(jp_docs.keys()) != set(en_docs.keys()):
        errors.append(
            f"screen doc parity mismatch: jp={sorted(jp_docs.keys())} en={sorted(en_docs.keys())}"
        )

    ops = load_operation_ids(root)
    router_perms = load_router_permissions(root)
    testids = load_web_testids(root)
    ja_prefixes = load_i18n_prefixes(root, "ja")
    en_prefixes = load_i18n_prefixes(root, "en")
    audit_events = load_backend_audit_events(root)

    seen_routes: dict[str, str] = {}
    for rel, jp_path in jp_docs.items():
        try:
            jp_meta, jp_body = parse_front_matter(jp_path.read_text(encoding="utf-8"))
        except ValueError as exc:
            errors.append(f"{rel} (jp): {exc}")
            continue

        for key in REQUIRED_KEYS:
            if key not in jp_meta:
                errors.append(f"{rel} (jp): missing required front matter key '{key}'")

        en_path = en_docs.get(rel)
        if en_path is not None:
            try:
                en_meta, en_body = parse_front_matter(en_path.read_text(encoding="utf-8"))
            except ValueError as exc:
                errors.append(f"{rel} (en): {exc}")
            else:
                if jp_meta != en_meta:
                    errors.append(f"{rel}: front matter differs between jp and en")
                jp_h = extract_heading_levels(jp_body)
                en_h = extract_heading_levels(en_body)
                if jp_h != en_h:
                    errors.append(f"{rel}: heading structure mismatch jp={jp_h} en={en_h}")

        routes = jp_meta.get("routes", [])
        if isinstance(routes, list):
            matched_router_perms: set[str] = set()
            has_router_match = False
            for route in routes:
                if route in seen_routes:
                    errors.append(f"{rel}: duplicate route {route!r} (already in {seen_routes[route]})")
                else:
                    seen_routes[route] = rel
                if route in router_perms:
                    has_router_match = True
                    matched_router_perms |= router_perms[route]
            if has_router_match:
                doc_perms = set(jp_meta.get("permissions", []))  # type: ignore[arg-type]
                if doc_perms != matched_router_perms:
                    errors.append(
                        f"{rel}: permissions {sorted(doc_perms)} != router meta union for {routes!r} {sorted(matched_router_perms)}"
                    )

        for comp in jp_meta.get("components", []):  # type: ignore[union-attr]
            if not (root / comp).exists():
                errors.append(f"{rel}: component file does not exist: {comp}")

        for op in jp_meta.get("operations", []):  # type: ignore[union-attr]
            if op not in ops:
                errors.append(f"{rel}: unknown OpenAPI operationId: {op}")

        for tid in jp_meta.get("testids", []):  # type: ignore[union-attr]
            if tid not in testids:
                errors.append(f"{rel}: unknown data-testid: {tid}")

        prefix = jp_meta.get("i18n_prefix")
        if isinstance(prefix, str) and prefix:
            if prefix not in ja_prefixes or prefix not in en_prefixes:
                errors.append(f"{rel}: i18n_prefix {prefix!r} missing in ja.json or en.json")

        for ev in jp_meta.get("audit_events", []):  # type: ignore[union-attr]
            if ev not in audit_events:
                errors.append(f"{rel}: unknown backend audit_event: {ev}")

        for lang, doc_path, body in (("jp", jp_path, jp_body), ("en", en_path, en_body if en_path is not None else "")):
            if doc_path is None:
                continue
            for img in re.findall(r"!\[[^\]]*\]\(([^)]+)\)", body):
                if img.startswith(("http://", "https://")):
                    continue
                target = (doc_path.parent / img).resolve()
                if not target.is_file():
                    errors.append(f"{rel} ({lang}): missing image file: {img}")

    return errors


def main() -> int:
    root = Path(sys.argv[1] if len(sys.argv) > 1 else ".").resolve()
    errors = validate_repo(root)
    if errors:
        for err in errors:
            print(f"ERROR: {err}", file=sys.stderr)
        return 1
    jp_count = len(discover_screen_docs(root / "docs" / "jp" / "screens"))
    print(f"OK: {jp_count} screen design doc(s) validated across JP/EN, OpenAPI, router, testids, i18n, and audit events.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
