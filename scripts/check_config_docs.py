#!/usr/bin/env python3
"""Verify environment variables stay in sync across Go code, compose, env examples, and docs."""

from __future__ import annotations

import pathlib
import re
import sys

GETENV_CALL_RE = re.compile(
    r'\b(?:os\.Getenv|os\.LookupEnv|getEnvDefault|parseDurationEnv)\(\s*"([A-Z][A-Z0-9_]*)"'
)
DOC_ROW_RE = re.compile(r'^\|\s*`([A-Z][A-Z0-9_]*)`', re.MULTILINE)
ENV_FILE_RE = re.compile(r'^(?:#\s*)?([A-Z][A-Z0-9_]*)=', re.MULTILINE)
COMPOSE_VAR_RE = re.compile(r'\$\{([A-Z][A-Z0-9_]*)[:\-}]')
COMPOSE_ENV_KEY_RE = re.compile(r'^\s{6}([A-Z][A-Z0-9_]*):', re.MULTILINE)

# CLI inputs / confirmation guards intentionally read outside internal/config (Rule C).
ALLOWED_NON_CONFIG_GETENV: dict[str, set[str]] = {
    "cmd/ringi/dev_admin.go": {"DEV_ADMIN_EMAIL", "DEV_ADMIN_PASSWORD"},
    "cmd/ringi/admin_recover.go": {"RECOVER_ADMIN_CONFIRM"},
}

COMPOSE_ONLY_ALLOWLIST: set[str] = {
    "POSTGRES_USER",
    "POSTGRES_PASSWORD",
    "POSTGRES_DB",
    "POSTGRES_PORT",
    "HTTP_PORT",
    "MAILPIT_UI_PORT",
    "MAILPIT_SMTP_PORT",
    "SWAGGER_PORT",
    "SWAGGER_JSON",
    "WITH_CREDENTIALS",
}

TEST_FIXTURE_ALLOWLIST: set[str] = {
    "TESTCONTAINERS_SKIP",
    "PATH",
}


def check_repo(root: pathlib.Path) -> list[str]:
    """Return a list of drift violations found under root (empty list means clean)."""
    errors: list[str] = []

    config_vars: set[str] = set()
    allowed_cli_vars: set[str] = set()
    for path in sorted(root.rglob("*.go")):
        rel = path.relative_to(root).as_posix()
        if rel.endswith("_test.go"):
            continue
        text = path.read_text(encoding="utf-8")
        found = set(GETENV_CALL_RE.findall(text))
        if not found:
            continue
        if rel.startswith("internal/config/"):
            config_vars.update(found)
            continue
        allowed = ALLOWED_NON_CONFIG_GETENV.get(rel, set())
        unexpected = sorted(found - allowed)
        if unexpected:
            errors.append(
                f"os.Getenv/LookupEnv outside internal/config in {rel}: {', '.join(unexpected)}"
            )
        allowed_cli_vars.update(found & allowed)

    referenced_elsewhere: set[str] = set()
    for name in (".env.example", ".env.qa.example"):
        p = root / name
        if p.exists():
            referenced_elsewhere.update(ENV_FILE_RE.findall(p.read_text(encoding="utf-8")))
    for name in ("compose.yaml", "compose.qa.yaml"):
        p = root / name
        if p.exists():
            content = p.read_text(encoding="utf-8")
            referenced_elsewhere.update(COMPOSE_VAR_RE.findall(content))
            referenced_elsewhere.update(COMPOSE_ENV_KEY_RE.findall(content))

    all_known_valid = config_vars | allowed_cli_vars | COMPOSE_ONLY_ALLOWLIST | TEST_FIXTURE_ALLOWLIST
    all_required_docs = config_vars | allowed_cli_vars | referenced_elsewhere

    for doc_rel in ("docs/en/operations/configuration.md", "docs/jp/operations/configuration.md"):
        doc_path = root / doc_rel
        if not doc_path.exists():
            errors.append(f"missing configuration reference: {doc_rel}")
            continue
        documented = set(DOC_ROW_RE.findall(doc_path.read_text(encoding="utf-8")))

        missing = sorted(all_required_docs - documented)
        if missing:
            errors.append(f"undocumented variable(s) in {doc_rel}: {', '.join(missing)}")

        unused = sorted(documented - all_known_valid)
        if unused:
            errors.append(f"documented but unused variable(s) in {doc_rel}: {', '.join(unused)}")

    return errors


def main(argv: list[str]) -> int:
    root = pathlib.Path(argv[1]) if len(argv) > 1 else pathlib.Path(".")
    errors = check_repo(root.resolve())
    if errors:
        for err in errors:
            print(f"ERROR: {err}", file=sys.stderr)
        return 1
    print("OK: configuration docs, code, compose, and env examples are in sync.")
    return 0


if __name__ == "__main__":
    raise SystemExit(main(sys.argv))
