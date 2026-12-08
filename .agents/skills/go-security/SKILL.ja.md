---
name: go-security
description: Go のセキュリティ衛生を適用する：境界での入力検証、パラメータ化 SQL（文字列連結禁止）、ソースコードではなく環境変数からのシークレット取得、安全な TLS 1.2+/1.3 デフォルト、govulncheck 依存監査、http.Server の安全な制限。信頼できない入力、SQL、TLS、シークレット、依存関係を取り扱う際に使用する。http.Server のタイムアウトやシャットダウンには使用しない（go-http-production を参照）。環境変数設定の読み込みには使用しない（go-config を参照）。
---

# Go セキュリティ

ベースライン: **Go 1.25+**。信頼できない入力を扱う Go サービス向けの多層防御デフォルト。

## ルール

### 1. すべての信頼できない入力をシステム境界で検証し上限を設ける
JSON デコード時は `http.MaxBytesReader`（厳格な場合は `DisallowUnknownFields()` も併用）でサイズを制限し、ドメインロジックへ渡す前に長さ・範囲を検証する。パストラバーサルは `os.Root`（Go 1.24+）または `filepath.Clean` のプレフィックス検証で防ぐ。
*理由:* 上限のないリクエストボディはメモリ枯渇（DoS）を招き、未検証のパスはディレクトリトラバーサルを許すためである。

```go
r.Body = http.MaxBytesReader(w, r.Body, 1<<20) // 1 MiB cap.
dec := json.NewDecoder(r.Body)
dec.DisallowUnknownFields()
```

### 2. 変数を SQL に文字列連結しない — `sqlc` または `pgx` の位置パラメータを使う
ユーザー入力はすべて `$1`, `$2` パラメータ（`sqlc` が自動生成）として渡し、`fmt.Sprintf` で `WHERE` や `IN` 句を組み立ててはならない（動的な `ORDER BY` カラム名は Go の `switch` でホワイトリスト化する）。
*理由:* パラメータ化クエリにより構造的に SQL インジェクションが不可能になるためである。

```go
// Whitelist dynamic sort columns instead of interpolating user input.
var orderCol string
switch sortParam {
case "created_at":
	orderCol = "created_at DESC"
default:
	orderCol = "id ASC"
}
```

### 3. ソースコードにシークレットを含めず、`crypto/tls` で TLS 1.2+ を強制する
認証情報は環境変数やシークレットマウントから読み込み（`go-config` を参照）、トークン比較には `subtle.ConstantTimeCompare`、ランダムトークン生成には `crypto/rand.Text()`（Go 1.24+）を使い、カスタム `tls.Config` には `MinVersion: tls.VersionTLS12` を設定する。
*理由:* ハードコードされたシークレットは Git 履歴に残り、古い TLS バージョンはダウングレード攻撃を許すためである。

```go
cfg := &tls.Config{
	MinVersion: tls.VersionTLS12,
}
```

### 4. CI で `govulncheck ./...` を実行し、`go.sum` をコミットする
リリースおよび定期 CI で `golang.org/x/vuln/cmd/govulncheck` を実行し、到達可能な脆弱性がある場合はビルドを失敗させる。
*理由:* `govulncheck` はコールグラフの到達可能性を解析するため、誤検知に悩まされず実際の露出を修正できるためである。

```bash
go run golang.org/x/vuln/cmd/govulncheck@latest ./...
```

## チェックリスト

- [ ] リクエストボディに `http.MaxBytesReader` で上限を設けている。
- [ ] `fmt.Sprintf` や文字列連結による SQL クエリがゼロである。
- [ ] リポジトリ履歴にハードコードされたシークレット・API キー・秘密鍵がゼロである。
- [ ] カスタム `tls.Config` に `MinVersion: tls.VersionTLS12`（または `TLS13`）が設定されている。
- [ ] `govulncheck ./...` が到達可能な脆弱性ゼロを報告する。

## リファレンス

- [Go Security Defaults and os.Root](references/security-checklist.md)
