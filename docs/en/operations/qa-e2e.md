# QA Environment & Playwright E2E Runbook

## 1. QA Stack Topology (`compose.qa.yaml`, project `ringi-qa`)

| Service | Host Port | Notes |
|---|---:|---|
| Ringi App (BE + embedded SPA) | `8090` | `APP_ENV=qa`, `TESTDATA_ENABLED=on` |
| PostgreSQL (`ringi_qa` volume) | `5435` | Fully isolated from Dev (`:5434`) |
| Mailpit Web UI | `8026` | Reads 6-digit Email OTP messages |
| Mailpit SMTP | `1026` | Receives SMTP OTP delivery from QA app |

## 2. Lifecycle Commands

```bash
make qa-up      # Build and start isolated ringi-qa stack (waits on /readyz)
make qa-seed    # Run /ringi app:generate-test-data --preset=demo (idempotent US-23 multi-dept seed)
make qa-reset   # Drop ringi_qa DB, restart app (auto-migrate + SeedRBAC), run qa-seed
make test-e2e   # Run all 26 parallel Playwright E2E tests with retries=0 & --fail-on-flaky-tests (:8090)
make qa-down    # Stop and remove ringi-qa containers
```

## 3. Seeded QA & `US-23` Multi-Department Demo Dataset (`--preset=demo`)

Enabled **only** when `TESTDATA_ENABLED=on` (`APP_ENV=production` is doubly blocked by startup config validation and the CLI pre-execution guard). Idempotent: running `make qa-seed` (or `make demo-seed` on Dev) twice creates zero duplicates and leaves passwords untouched.

| Category | Seeded Entities | Roles / Structure | Local/QA Password |
|---|---|---|---|
| QA accounts | Department `QA`, `admin@qa.local`, `applicant@qa.local` | `admin` / `applicant` | `RingiQA-Local-2026!` |
| 5 corporate departments | `PROD` (2 Department Heads: `ren.tanaka` & `yui.watanabe`), `SALES`, `CS`, `FIN`, `AUDIT` | Tiers & upward `reports_to_id` wired | `RingiQA-Local-2026!` |
| 10 personas (14 users) | `kenta.sato`, `misaki.takahashi`, `seiichi.yamamoto`, `daichi.mori`, `ren.tanaka`, `yui.watanabe`, `takumi.kobayashi`, `hiroto.suzuki`, `naoki.shimizu`, `mei.yoshida`, `sora.kato`, `haruka.ito` (`is_finance_approver`), `ayaka.nakamura` (`workflow_admin`), `kenji.fujimoto` (`auditor`) | All 5 built-in RBAC roles covered | `RingiQA-Local-2026!` |
| Catalog & `P1`–`P10` | `EXPENSE`, `PURCHASE`, `LEAVE`, `GENERAL` (`>= ¥100,000` Dept Head rule) + `P1`–`P10` requests, active proxy delegation, and `> 72h` stale reminder | 37 ledger records tracked | — |

These credentials are for the isolated local/CI QA stack only.

## 4. Mailpit OTP Reading & Parallel Workers

- `web/e2e/fixtures.ts` polls `http://localhost:8026/api/v1/search?query=to:<recipient>`.
- `snapshotMessageIDs` captures pre-existing Mailpit message IDs before submitting `/login`, so `waitForOTP` never returns a stale code from an earlier login.
- `loginWithEmailOTP` guards concurrent logins for the same email with a per-email temp-file lock (`os.tmpdir()` `wx` lock), preventing parallel Playwright workers from exhausting the 5-attempt OTP challenge lockout.

## 5. Passkey E2E Status

- **Status: PASSING** (no skips).
- `web/e2e/auth.spec.ts` attaches a Chromium CDP virtual authenticator (`WebAuthn.enable` + `WebAuthn.addVirtualAuthenticator`, `ctap2` / `internal`, resident key + user verification) on `http://localhost:8090`, registers a passkey on a freshly provisioned user, signs out, and completes two-factor sign-in via the Passkey tab.

## 6. E2E Coverage (`web/e2e/` — 13 Spec Files, 26 Tests, `retries: 0`)

- `smoke.spec.ts` — backend-driven WCAG AA deep-vermillion (`#9E2D0D`) `QA ENVIRONMENT` banner, `(QA)` title suffix, login shell.
- `auth.spec.ts` — admin Email OTP login, wrong-OTP rejection + valid retry, Passkey virtual-authenticator register + login.
- `admin-departments.spec.ts` — department create/edit/confirm-delete, tier-label override/reload persistence/reset (`finally` restores defaults).
- `admin-users.spec.ts` — user provision/edit, cancel+confirm revoke sessions, cancel+confirm reset passkeys, confirm deactivate.
- `admin-roles.spec.ts` — custom role create/edit/confirm-delete with permission checkbox.
- `unauthorized.spec.ts` — anonymous redirect to `/login`; non-admin nav hidden and access-denied redirect on `/admin/*` routes.
- `pending-dashboard.spec.ts` — applicant workflow sidebar links and scoped request lists + filter controls.
- `lifecycle-decisions.spec.ts` — compose view with live chain preview panel and unknown request `404` guard.
- `print-view.spec.ts` — undecided/unknown request print unavailable guard (`print-undecided-guard`).
- `delegation-notifications.spec.ts` — sidebar navigation to delegation settings view and form rendering.
- `admin-ops-audit.spec.ts` — operational command dashboard (`/admin`), audit explorer (`/admin/audit`), and embedded docs viewer (`/admin/docs` `JP`/`EN` toggle).
- `i18n-a11y.spec.ts` — live `JA` ↔ `EN` toggle persistence across reload + `<html lang>` sync, keyboard `Escape` modal focus restoration, and desktop vs mobile (`375×812`) responsive drawer checks.
- `persona-matrix.spec.ts` — parallel verification of all 10 `US-23` personas and `P1`–`P10` lifecycle patterns: `¥100,000` threshold chain preview, Product Co-Head supervisory visibility, cross-department `404` IDOR isolation, proxy approval attribution, `> 72h` stale step badge + reminder notification, decided A4 print sheets, and read-only Internal Auditor UTF-8 BOM CSV export.
