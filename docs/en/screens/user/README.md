# User Screen Designs — Ringi

## 1. Root Shell, Login Entry Shell & Backend-Truth QA Banner (`/`)

- **QA Environment Banner (`ADR-016`)**:
  - Driven exclusively by `GET /api/v1/meta` (`environment === "qa"`), never by a frontend build flag.
  - Renders a full-width top vermillion (`--color-status-alert: #D9481C`) landmark bar with high-contrast white text, distinct warning glyph + `"QA ENVIRONMENT"` label (never colour alone), and appends `" (QA)"` to `document.title`.
  - Completely absent when connected to `development` or `production`.
- **Login Entry Shell (`/`)**:
  - Displays the Ringi editorial header (`Fraunces` + `Plus Jakarta Sans`), `JA` / `EN` locale switcher, live system status card, and the Sign-In form shell (`data-testid="login-shell"`) wired to full two-factor authentication in Unit 2.
