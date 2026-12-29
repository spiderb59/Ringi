---
screen_id: ADM-DOC-01
routes:
  - /admin/docs
components:
  - web/src/views/admin/DesignDocsView.vue
  - web/src/components/docs/MermaidDiagram.vue
  - web/src/composables/useDesignDocs.ts
  - web/src/utils/markdown.ts
permissions:
  - admin:docs
operations:
  - listAdminDocs
  - getAdminDocContent
testids:
  - design-docs-view
  - docs-lang-jp
  - docs-lang-en
  - docs-content
  - mermaid-diagram
  - nav-admin-docs
i18n_prefix: docsViewer
audit_events: []
---

# `ADM-DOC-01` 設計ドキュメントビューアー

## 1. 概要

Go バイナリに `//go:embed` で同梱された日英リビング設計ドキュメント（`docs/jp/` および `docs/en/`：アーキテクチャ図・DB スキーマ・運用手順書・画面設計書）を、管理コンソール内から読み取り専用で閲覧・言語切替（`JP` / `EN`）できる画面です。

## 2. アクセス条件・遷移

| 項目 | 内容 |
| --- | --- |
| ルート | `/admin/docs` |
| 認証要件 | 認証済み |
| 必要権限 | `admin:docs` |
| 遷移元 | サイドバー `nav-admin-docs` |
| 遷移先 | 同一画面（ドキュメント選択・`JP` / `EN` 切替） |

## 3. 画面レイアウト

`AuthenticatedShell`（`SYS-01`）内にヘッダー（`JP` / `EN` トグルボタングループ `docs-lang-jp`, `docs-lang-en`）と、左カラムのファイルナビゲーション一覧＋右カラムのドキュメント本文ビュー（`docs-content`、`900px` 以下では1カラム積層）を配置します。

## 4. 項目定義

| 項目名 | 種別 | `mode` | 必須 | 初期値 | 制約・バリデーション | `data-testid` | i18n キー |
| --- | --- | --- | --- | --- | --- | --- | --- |
| 日本語ドキュメント選択 | `button` | both | — | UI ロケール連動 | `lang=jp`、`aria-pressed` 付与 | `docs-lang-jp` | — (`JP`) |
| 英語ドキュメント選択 | `button` | both | — | UI ロケール連動 | `lang=en`、`aria-pressed` 付与 | `docs-lang-en` | — (`EN`) |
| ドキュメント一覧 | `nav` | both | — | 先頭ファイルを自動選択 | 埋め込み `.md` パス一覧（`aria-current`） | — | `docsViewer.title` |
| ドキュメント本文 | `pre` | both | — | 先頭ファイル内容 | 読み取り専用 Markdown テキスト | `docs-content` | `docsViewer.empty` |

## 5. アクション定義

| 操作 | トリガー | `mode` | 事前条件 | 実行内容 | 成功時 | 失敗時 |
| --- | --- | --- | --- | --- | --- | --- |
| 一覧取得 | 初期表示 / 言語切替 | both | `admin:docs` 保持 | `listAdminDocs` → 先頭を `getAdminDocContent` | 一覧と先頭本文を表示 | エラーパネル＋エラートースト表示 |
| ファイル選択 | 左ナビ内ボタン | both | `admin:docs` 保持 | `getAdminDocContent` | `docs-content` を選択ファイルへ更新 | ローカライズ済みエラートースト表示 |
| 言語切替（`JP` / `EN`） | `docs-lang-jp` / `docs-lang-en` | both | `admin:docs` 保持 | `lang` を更新し一覧再取得 | 対象言語ツリーを表示 | エラーパネル表示 |

## 6. API マッピング

| `operationId` | メソッド / パス | リクエスト | レスポンス | 主なエラーコード |
| --- | --- | --- | --- | --- |
| `listAdminDocs` | `GET /api/v1/admin/docs` | `lang` (`jp` \| `en`) | `200 OK` (`DocListResponse`) | `400`, `401`, `403`, `429` |
| `getAdminDocContent` | `GET /api/v1/admin/docs/content` | `lang`, `path` | `200 OK` (`DocContentResponse`) | `400`, `401`, `403`, `404`, `429` |

## 7. 画面状態

| 状態 | 表示内容 | 操作可否 |
| --- | --- | --- |
| 読込中 | `workflow.loading`（`aria-busy="true"`） | 言語切替可 |
| 未選択 / 空 | `docsViewer.empty` | 一覧選択可 |
| 読込エラー | `role="alert"` エラーパネル＋再試行ボタン | 再試行可 |
| 本文表示中 | 左ナビの選択項目を強調表示し右ペインに `docs-content` を描画 | ファイル切替・言語切替可 |

## 8. メッセージ一覧

| 種別 | i18n キー | 条件 |
| --- | --- | --- |
| 空状態 | `docsViewer.empty` | 本文未選択または一覧が空の場合 |

## 9. 権限・セキュリティ

- `admin:docs` 権限保持者のみアクセス可能（読み取り専用 `GET` エンドポイントのみ）。
- バックエンドの `docs.FS` リーダーは `lang` ホワイトリスト（`en` / `jp`）、パストラバーサル（`..`, バックスラッシュ, 先頭 `/`）、および `.md` 以外の拡張子を厳格に拒否します。

## 10. i18n・アクセシビリティ

- 言語切替ボタングループに `role="group"` と `:aria-pressed`、選択中ファイルに `:aria-current` を付与。
- `docsViewer.*` キーを `ja.json` / `en.json` で対称管理。

## 11. テストトレーサビリティ

| テスト種別 | ファイル | 検証内容 |
| --- | --- | --- |
| Go エンドポイント | `internal/endpoint/ops_audit_postgres_test.go` | `en`/`jp` 一覧・本文取得・パストラバーサル拒否・RBAC `403` |
| Playwright E2E | `web/e2e/admin-ops-audit.spec.ts`, `web/e2e/persona-matrix.spec.ts` | `/admin/docs` での `JP` ↔ `EN` 切替と本文表示検証 |

## 12. 制約・改訂履歴

### 制約事項

- バイナリビルド時点の埋め込みドキュメントを読み取り専用で表示します（ランタイム編集不可）。

### 改訂履歴

| 日付 | コミット | 内容 |
| --- | --- | --- |
| 2026-12-29 | `U10-C1` | 初版作成（Unit 7 実装との完全同期） |
