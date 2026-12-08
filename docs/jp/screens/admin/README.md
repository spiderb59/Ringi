# 管理者画面設計 — Ringi

## 1. フラグ制御付き System Dev Tools API 基盤（`QA Foundation` → `U7` で画面統合）

- **バックエンド制御（`ADR-017`, `ADR-018`）**:
  - `/api/v1/admin/dev-tools/testdata/*`（`POST /generate`、`GET /jobs/{jobId}`、`GET /batches`、`DELETE /batches/{batchId}`）は `TESTDATA_ENABLED=on` かつ `admin` ロールの双方を必須とする。
  - `TESTDATA_ENABLED` がオフ（開発・本番の既定値）の場合、すべてのエンドポイントは `404 Not Found` を返し、画面上にも生成コントロールは一切表示されない。
- **後続ユニットで実装する管理画面（`U2`〜`U7`）**:
  - 部門管理、ユーザー・2FA 管理、RBAC 管理（`U2`）、申請種別・承認ルート設定（`U3`）、実運用型システム管理者ダッシュボード、監査エクスプローラ、埋め込み日英設計ドキュメントビューア、および System Dev Tools パネル（`U7`）。
