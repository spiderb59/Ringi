# 画面設計書インデックス（Screen Design Docs Index）

本ディレクトリは、Ringi `v1.0.0` の全画面（全22画面 + 共通シェル2種 = 全24設計書）を対象とする **画面設計書（日本語正本・英語ミラー）** を管理します。
規約は [CONVENTIONS.md](./CONVENTIONS.md)、テンプレートは [TEMPLATE.md](./TEMPLATE.md) を参照してください。すべての設計書は `scripts/check_screen_docs.py`（`make lint` および CI）により実装コード・OpenAPI・ルーター権限・`data-testid`・i18n・監査イベントと自動照合されます。

## 画面一覧（全24設計書：22画面 + 共通シェル2種）

| 画面ID | 画面名 | ルート | 必要権限 | 種別 | 設計書ファイル | 状態 |
| --- | --- | --- | --- | --- | --- | --- |
| `SYS-01` | 認証済み共通シェル | `/*`（認証後レイアウト） | 認証済み | 共通シェル | [system/SYS-01-authenticated-shell.md](./system/SYS-01-authenticated-shell.md) | 完了（`D2` / `U10`） |
| `SYS-02` | 未認証共通シェル | `/login`, `/login/2fa` | なし | 共通シェル | [system/SYS-02-centered-auth-shell.md](./system/SYS-02-centered-auth-shell.md) | 完了（`D2`） |
| `AUTH-01` | サインイン | `/login` | なし | 利用者 | [auth/AUTH-01-login.md](./auth/AUTH-01-login.md) | 完了（`D1`） |
| `AUTH-02` | 二要素認証（OTP / パスキー） | `/login/2fa` | 事前認証（`preauth`） | 利用者 | [auth/AUTH-02-two-factor.md](./auth/AUTH-02-two-factor.md) | 完了（`D2`） |
| `ACCT-01` | アカウントとセキュリティ | `/account/security` | 認証済み | 利用者 | [account/ACCT-01-account-security.md](./account/ACCT-01-account-security.md) | 完了（`D2`） |
| `ACCT-02` | 代理承認設定 | `/account/delegations` | 認証済み | 利用者 | [account/ACCT-02-delegation-settings.md](./account/ACCT-02-delegation-settings.md) | 完了（`U6` / `U10`） |
| `USR-WF-01` | 承認待ちダッシュボード | `/pending` | `steps:act_assigned` | 利用者 | [user/USR-WF-01-pending-dashboard.md](./user/USR-WF-01-pending-dashboard.md) | 完了（`U5`） |
| `USR-WF-02` | 申請一覧（自分／参考共有／部署） | `/requests`, `/requests/watched`, `/requests/department` | `requests:read_own` / `requests:read_department_subordinates` | 利用者 | [user/USR-WF-02-requests-list.md](./user/USR-WF-02-requests-list.md) | 完了（`U5`） |
| `USR-WF-03` | 申請作成・編集・再提出 | `/requests/new`, `/requests/:id/edit` | `requests:create` | 利用者 | [user/USR-WF-03-request-compose.md](./user/USR-WF-03-request-compose.md) | 完了（`U5`） |
| `USR-WF-04` | 申請詳細・タイムライン | `/requests/:id` | 認証済み（IDOR） | 利用者 | [user/USR-WF-04-request-detail.md](./user/USR-WF-04-request-detail.md) | 完了（`U5`） |
| `USR-WF-05` | 稟議書印刷ビュー | `/requests/:id/print` | 認証済み（決裁済み） | 利用者 | [user/USR-WF-05-request-print.md](./user/USR-WF-05-request-print.md) | 完了（`U5`） |
| `ADM-OPS-01` | 運用コマンドダッシュボード | `/admin` | `admin:dashboard` | 管理 | [admin/ADM-OPS-01-ops-dashboard.md](./admin/ADM-OPS-01-ops-dashboard.md) | 完了（`U7` / `U10`） |
| `ADM-AUD-01` | 監査ログエクスプローラー | `/admin/audit` | `audit:read` | 管理 | [admin/ADM-AUD-01-audit-explorer.md](./admin/ADM-AUD-01-audit-explorer.md) | 完了（`U7` / `U10`） |
| `ADM-DOC-01` | 設計ドキュメントビューアー | `/admin/docs` | `admin:docs` | 管理 | [admin/ADM-DOC-01-design-docs.md](./admin/ADM-DOC-01-design-docs.md) | 完了（`U7` / `U10`） |
| `ADM-DEP-01` | 部署一覧 | `/admin/departments` | `departments:manage` | 管理 | [admin/ADM-DEP-01-departments-list.md](./admin/ADM-DEP-01-departments-list.md) | 完了（`D3`） |
| `ADM-DEP-02` | 部署作成・編集 | `/admin/departments/new`, `/admin/departments/:id/edit` | `departments:manage` | 管理（共用・`mode` 列） | [admin/ADM-DEP-02-department-edit.md](./admin/ADM-DEP-02-department-edit.md) | 完了（`D3`） |
| `ADM-DEP-03` | 階層ラベル設定 | `/admin/departments/tier-labels` | `departments:manage` | 管理 | [admin/ADM-DEP-03-tier-labels.md](./admin/ADM-DEP-03-tier-labels.md) | 完了（`D3`） |
| `ADM-USR-01` | ユーザー一覧 | `/admin/users` | `users:manage` / `rbac:manage` / `users:manage_2fa` | 管理 | [admin/ADM-USR-01-users-list.md](./admin/ADM-USR-01-users-list.md) | 完了（`D4`） |
| `ADM-USR-02` | ユーザー作成・編集 | `/admin/users/new`, `/admin/users/:id/edit` | `users:manage` / `rbac:manage` / `users:manage_2fa` | 管理（共用・`mode` 列） | [admin/ADM-USR-02-user-edit.md](./admin/ADM-USR-02-user-edit.md) | 完了（`D4`） |
| `ADM-ROL-01` | ロール一覧 | `/admin/roles` | `rbac:manage` | 管理 | [admin/ADM-ROL-01-roles-list.md](./admin/ADM-ROL-01-roles-list.md) | 完了（`D5`） |
| `ADM-ROL-02` | ロール作成・編集 | `/admin/roles/new`, `/admin/roles/:id/edit` | `rbac:manage` | 管理（共用・`mode` 列） | [admin/ADM-ROL-02-role-edit.md](./admin/ADM-ROL-02-role-edit.md) | 完了（`D5`） |
| `ADM-CAT-01` | 申請種別一覧 | `/admin/request-types` | `catalog:manage` | 管理 | [admin/ADM-CAT-01-request-types-list.md](./admin/ADM-CAT-01-request-types-list.md) | 完了（`U3`） |
| `ADM-CAT-02` | 申請種別作成・編集 | `/admin/request-types/new`, `/admin/request-types/:id/edit` | `catalog:manage` | 管理（共用・`mode` 列） | [admin/ADM-CAT-02-request-type-edit.md](./admin/ADM-CAT-02-request-type-edit.md) | 完了（`U3`） |
| `ADM-CAT-03` | 承認経路ビルダー | `/admin/request-types/:id/chain` | `catalog:manage` | 管理 | [admin/ADM-CAT-03-chain-builder.md](./admin/ADM-CAT-03-chain-builder.md) | 完了（`U3`） |
