# ユーザー画面設計 — Ringi

## 1. ルートシェル・ログインシェルおよびバックエンド連動 QA バナー（`/`）

- **QA 環境バナー（`ADR-016`）**:
  - フロントエンドのビルドフラグではなく、`GET /api/v1/meta` が返すサーバー実環境（`environment === "qa"`）のみを根拠に表示する。
  - 画面最上部に朱色（`--color-status-alert: #D9481C`）＋高コントラスト白文字＋警告アイコン＋`"QA ENVIRONMENT"` テキスト（色だけに依存しない）を常時表示し、`document.title` 末尾に `" (QA)"` を付与する。
  - `development` および `production` 接続時は一切表示されない。
- **ログインエントリーシェル（`/`）**:
  - Ringi ヘッダー（`Fraunces` + `Plus Jakarta Sans`）、`JA` / `EN` 言語切替、システム稼働ステータス、およびサインイン画面シェル（`data-testid="login-shell"`、Unit 2 で必須 2FA 認証と接続）を表示する。
