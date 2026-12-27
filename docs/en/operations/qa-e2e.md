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
make qa-seed    # Run /ringi app:generate-test-data --all (idempotent)
make qa-reset   # Drop ringi_qa DB, restart app (auto-migrate + SeedRBAC), run qa-seed
make test-e2e   # cd web && npx playwright test (targets :8090; throws on :8080)
make qa-down    # Stop and remove ringi-qa containers
```

## 3. Seeded QA Accounts (`qa-accounts` Journey)

Registered **only** when `TESTDATA_ENABLED=on` (production refuses `TESTDATA_ENABLED=on` at startup). Idempotent: running `make qa-seed` twice creates zero duplicates and leaves passwords untouched.

| Entity | Identifier | Role / Tier | QA-Only Password |
|---|---|---|---|
| Department | Code `QA` (`QA部門` / `QA`) | Active | — |
| Admin | `admin@qa.local` | `admin` / `department_head` | `RingiQA-Local-2026!` |
| Applicant | `applicant@qa.local` | `applicant` / `employee` | `RingiQA-Local-2026!` |

These credentials are for the isolated local/CI QA stack only.

## 4. Mailpit OTP Reading & Parallel Workers

- `web/e2e/fixtures.ts` polls `http://localhost:8026/api/v1/search?query=to:<recipient>`.
- `snapshotMessageIDs` captures pre-existing Mailpit message IDs before submitting `/login`, so `waitForOTP` never returns a stale code from an earlier login.
- `loginWithEmailOTP` guards concurrent logins for the same email with a per-email temp-file lock (`os.tmpdir()` `wx` lock), preventing parallel Playwright workers from exhausting the 5-attempt OTP challenge lockout.

## 5. Passkey E2E Status

- **Status: PASSING** (no skips).
- `web/e2e/auth.spec.ts` attaches a Chromium CDP virtual authenticator (`WebAuthn.enable` + `WebAuthn.addVirtualAuthenticator`, `ctap2` / `internal`, resident key + user verification) on `http://localhost:8090`, registers a passkey on a freshly provisioned user, signs out, and completes two-factor sign-in via the Passkey tab.

## 6. E2E Coverage (`web/e2e/`)

- `smoke.spec.ts` — backend-driven vermillion `QA ENVIRONMENT` banner, `(QA)` title suffix, login shell.
- `auth.spec.ts` — admin Email OTP login, wrong-OTP rejection + valid retry, Passkey virtual-authenticator register + login.
- `admin-departments.spec.ts` — department create/edit/confirm-delete, tier-label override/reload persistence/reset (`finally` restores defaults).
- `admin-users.spec.ts` — user provision/edit, cancel+confirm revoke sessions, cancel+confirm reset passkeys, confirm deactivate.
- `admin-roles.spec.ts` — custom role create/edit/confirm-delete with permission checkbox.
- `unauthorized.spec.ts` — anonymous redirect to `/login`; non-admin nav hidden and redirect to `/account/security` on all three `/admin/*` routes.
