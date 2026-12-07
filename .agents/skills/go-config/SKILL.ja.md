---
name: go-config
description: Go サービスの設定規約を適用する：環境変数ベースの設定構造体、起動時のフェイルファスト検証、デフォルト値の一元管理、設定グローバル変数禁止、ログでのシークレット伏せ字、および Viper のデフォルト不採用。アプリケーション設定の読み込み・検証時に使用する。シークレット保管や TLS 方針には使用しない（go-security を参照）。slog 設定には使用しない（go-logging を参照）。
---

# Go 設定管理

ベースライン: **Go 1.25+**。起動時に検証される明示的な環境変数駆動の設定構造体を採用し、デフォルトとして **Viper は不採用** とする。

## ルール

### 1. 環境変数を明示的な `Config` 構造体へパースし、デフォルトで `viper` を採用しない
`main` で `caarlos0/env/v11`（または標準ライブラリ `os.Getenv` ヘルパー）により明示的な構造体へ読み込み、すべてのデフォルト値を 1 箇所に定義する。`spf13/viper` は使用しない。
*理由:* Viper のグローバル状態、大文字小文字を区別しない暗黙バインディング、複数ソースの優先順位は、本番まで設定ミスを隠蔽するためである。

```go
type Config struct {
	Addr        string        `env:"HTTP_ADDR" envDefault:":8080"`
	DatabaseURL string        `env:"DATABASE_URL,required"`
	Shutdown    time.Duration `env:"SHUTDOWN_TIMEOUT" envDefault:"10s"`
}
```

### 2. プールやリスナーを開く前に起動時フェイルファストで `Config` 全体を検証する
`main` で読み込み直後に `cfg.Validate()` を実行し、不正または欠落フィールドを明示して非ゼロ終了する。サーバ起動前に必ず完了させる。
*理由:* 起動時のフェイルファストにより、不完全な Pod が Liveness チェックを通過して初回リクエストで失敗する事態を防げるためである。

```go
func (c Config) Validate() error {
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if c.Shutdown <= 0 {
		return errors.New("SHUTDOWN_TIMEOUT must be positive")
	}
	return nil
}
```

### 3. `Config`（またはサブ設定）はコンストラクタ経由で渡し、グローバル設定変数を作らない
パッケージレベルの `var Cfg Config` は作らず、各コンポーネントが必要とするサブ構造体やフィールドのみを注入する（`NewServer(cfg.HTTP, ...)`）。
*理由:* グローバル設定は全パッケージをプロセス全体の状態に結合させ、並列単体テストを壊すためである。

### 4. `slog.LogValuer` またはカスタム `Secret` 型でシークレットを伏せ字にする
機密フィールド（`DatabaseURL`、API キー）をラップし、起動時やエラー時の `%v` や `slog` 出力で認証情報がログに出ないようにする。
*理由:* 起動時の設定ダンプはログ基盤への認証情報漏洩の典型的な原因であるためである。

```go
type Secret string

func (Secret) String() string            { return "[REDACTED]" }
func (Secret) LogValue() slog.Value      { return slog.StringValue("[REDACTED]") }
```

## チェックリスト

- [ ] デフォルト値を 1 箇所にまとめた環境変数ベース `Config` 構造体を使用している（`viper` 不使用、グローバル `Cfg` なし）。
- [ ] `main` でサーバ・プール起動前に `cfg.Validate()` をフェイルファストで実行している。
- [ ] サブ設定がコンストラクタ経由で注入されている。
- [ ] シークレットが `LogValue()` / `String()` による伏せ字を実装している。

## リファレンス

- [Twelve-Factor Env Config and Viper Rejection](references/config-principles.md)
