# 管理者リカバリー手順書（Runbook）

すべての有効な RBAC 管理者がロックアウトまたは誤って削除された場合、運用担当者はサーバーバイナリから既存アカウントを直接復旧できます。

## コマンド

`ringi admin:recover` は全環境（`development` / `qa` / `production`）で利用可能であり、環境変数 `RECOVER_ADMIN_CONFIRM=yes` による明示的確認が必須です。

```bash
RECOVER_ADMIN_CONFIRM=yes ringi admin:recover --email operator@company.example
```

## 実行内容

1. 管理者削減系トランザクションと共通の PostgreSQL アドバイザリロック（トランザクションスコープ）を取得します。
2. 対象ユーザーが無効化されている場合、有効化（`is_active = true`）します。
3. 組み込みの `admin` ロールを持たない場合、付与します。
4. 同一トランザクション内で対象メールアドレスの `login_email` ログイン失敗ロックアウト行（`auth_throttles`）を削除し、直ちにサインインできる状態へ復旧します。
5. パスワードの設定・リセット・出力は **一切行いません**。
6. 同一トランザクション内で `audit_events` に `admin.recovered`（`actor_kind = "system"`）を追記します。

このコマンドは **べき等（idempotent）** であり、すでに有効な管理者に対して再実行した場合は `already_recovered: true` を返して余分な変更を行いません。

## 復旧後チェックリスト

1. 対象運用者が通常のパスワード＋必須 2FA でサインインできることを確認します。
2. `audit_events` の `admin.recovered` 行を確認し、インシデント番号等を記録します。
3. 単一障害点を防ぐため、少なくとも 2 名の有効な管理者が割り当てられていることを確認します。
