# 画面設計書 作成規約（Conventions）

## 1. 言語と正本ルール

- **日本語（`docs/jp/screens/`）を先に作成**し、英語（`docs/en/screens/`）を同一構成で同期します。
- `docs/jp/screens/` と `docs/en/screens/` の相対パス・YAML フロントマター・見出し階層は完全に一致させます（`make lint` の日英パリティ検査と `scripts/check_screen_docs.py` で検証）。

## 2. ファイル構成・命名規則

- **1画面1ファイル**（共通シェル2件 + 業務画面10件 = 12件）。
- 作成画面と編集画面（例: `ADM-DEP-02`, `ADM-USR-02`, `ADM-ROL-02`）は **同一ドキュメントで共有**し、項目定義・アクション表に `mode` 列（`create` / `edit` / `both`）を設けて差分を明記します。
- ファイル名: `<画面ID>-<英語ケバブ名>.md`（例: `auth/AUTH-01-login.md`）。

## 3. YAML フロントマター規約

すべての画面設計書は以下の必須キーを持つ YAML フロントマターで開始します。

```yaml
---
screen_id: AUTH-01
routes:
  - /login
components:
  - web/src/views/LoginView.vue
permissions: []
operations:
  - login
testids:
  - login-shell
  - login-submit
i18n_prefix: auth
audit_events:
  - auth.challenge_issued
  - auth.login_failed
---
```

- `screen_id`: 一意の画面ID（`SYS-01` 等）
- `routes`: 画面が担当する全ルート（リポジトリ内で一意）
- `components`: 主要 Vue コンポーネント／ビュー／コンポーザブルの相対パス
- `permissions`: ルーター `meta.permissions` と一致する権限コード配列（不要な場合は `[]`）
- `operations`: `api/openapi.yaml` の `operationId` 配列
- `testids`: 実装に実在する `data-testid` 配列
- `i18n_prefix`: `web/src/i18n/{ja,en}.json` に実在するキー接頭辞
- `audit_events`: バックエンドが実際に出力する監査イベント名配列

## 4. 自動チェッカー（`D1` から lint / CI で必須化）

標準ライブラリのみで実装する `scripts/check_screen_docs.py` が以下を検証し、不整合がある場合は失敗します。

1. `routes` が全画面設計書間で一意であること。
2. `permissions` が Vue Router の `meta.permissions` と一致すること。
3. `operations` の全 `operationId` が `api/openapi.yaml` に実在すること。
4. `testids` の全 `data-testid` が `web/src/` に実在すること。
5. `i18n_prefix` および本文参照の i18n キーが `web/src/i18n/{ja,en}.json` に実在すること。
6. `audit_events` の全イベント名がバックエンド実装に実在すること。
7. `docs/jp/screens/` と `docs/en/screens/` のフロントマター・見出し構造が一致すること。

## 5. スクリーンショット規約（`D6` で自動化）

- **生成コマンド**: `make docs-screens`（Playwright）
- **ビューポート**: 固定（標準 `1280×800`）
- **データ**: シード済み QA 環境（`make qa-seed`）
- **対象状態**: **デフォルト状態**と**バリデーションエラー状態のみ**（過剰なバリエーションは撮らない）
- **言語**: 日本語（`ja`）と英語（`en`）の両方を取得し、対応する `images/` 配下に配置
