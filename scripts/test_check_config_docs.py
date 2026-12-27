"""Unit tests for scripts/check_config_docs.py."""

from __future__ import annotations

import pathlib
import sys
import tempfile
import unittest

sys.path.insert(0, str(pathlib.Path(__file__).resolve().parent))
import check_config_docs  # noqa: E402


def _write(root: pathlib.Path, rel: str, content: str) -> None:
    target = root / rel
    target.parent.mkdir(parents=True, exist_ok=True)
    target.write_text(content, encoding="utf-8")


class CheckConfigDocsTest(unittest.TestCase):
    def _seed_minimal(self, root: pathlib.Path) -> None:
        _write(
            root,
            "internal/config/config.go",
            'package config\nimport "os"\nfunc f() { _ = os.Getenv("FOO_BAR") }\n',
        )
        _write(root, ".env.example", "# FOO_BAR=1\n")
        _write(root, "compose.yaml", '      FOO_BAR: "${FOO_BAR:-1}"\n')
        doc = "| Variable |\n|---|\n| `FOO_BAR` |\n"
        _write(root, "docs/en/operations/configuration.md", doc)
        _write(root, "docs/jp/operations/configuration.md", doc)

    def test_clean_repo_passes(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            self._seed_minimal(root)
            self.assertEqual(check_config_docs.check_repo(root), [])

    def test_undocumented_code_var_fails(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            self._seed_minimal(root)
            _write(
                root,
                "internal/config/config.go",
                'package config\nimport "os"\nfunc f() { _ = os.Getenv("FOO_BAR"); _ = os.Getenv("NEW_VAR") }\n',
            )
            errs = check_config_docs.check_repo(root)
            self.assertTrue(any("NEW_VAR" in e and "undocumented" in e for e in errs), errs)

    def test_documented_but_unused_fails(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            self._seed_minimal(root)
            doc = "| Variable |\n|---|\n| `FOO_BAR` |\n| `STALE_VAR` |\n"
            _write(root, "docs/en/operations/configuration.md", doc)
            errs = check_config_docs.check_repo(root)
            self.assertTrue(any("STALE_VAR" in e and "unused" in e for e in errs), errs)

    def test_getenv_outside_config_fails(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            self._seed_minimal(root)
            _write(
                root,
                "cmd/ringi/other.go",
                'package main\nimport "os"\nfunc g() { _ = os.Getenv("SNEAKY_VAR") }\n',
            )
            errs = check_config_docs.check_repo(root)
            self.assertTrue(any("SNEAKY_VAR" in e and "outside internal/config" in e for e in errs), errs)

    def test_allowlisted_cli_input_passes(self) -> None:
        with tempfile.TemporaryDirectory() as tmp:
            root = pathlib.Path(tmp)
            self._seed_minimal(root)
            _write(
                root,
                "cmd/ringi/admin_recover.go",
                'package main\nimport "os"\nfunc g() { _ = os.Getenv("RECOVER_ADMIN_CONFIRM") }\n',
            )
            doc = "| Variable |\n|---|\n| `FOO_BAR` |\n| `RECOVER_ADMIN_CONFIRM` |\n"
            _write(root, "docs/en/operations/configuration.md", doc)
            _write(root, "docs/jp/operations/configuration.md", doc)
            self.assertEqual(check_config_docs.check_repo(root), [])


if __name__ == "__main__":
    unittest.main()
