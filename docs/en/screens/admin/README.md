# Admin Screen Designs — Ringi

## 1. Gated System Dev Tools API Surface (`QA Foundation` → UI in `U7`)

- **Backend gating (`ADR-017`, `ADR-018`)**:
  - `/api/v1/admin/dev-tools/testdata/*` (`POST /generate`, `GET /jobs/{jobId}`, `GET /batches`, `DELETE /batches/{batchId}`) requires both `TESTDATA_ENABLED=on` and the `admin` role.
  - When `TESTDATA_ENABLED` is off (default in dev and production), all dev-tools endpoints answer `404 Not Found` and the UI exposes zero generation controls.
- **Upcoming Admin Screens (`U2`–`U7`)**:
  - Departments, Users & 2FA Controls, Managed RBAC (`U2`), Request Types & Chain Builder (`U3`), Actionable System Manager Operational Dashboard, Audit Explorer, Embedded Bilingual Design Docs Viewer, and Dev Tools Panel (`U7`).
