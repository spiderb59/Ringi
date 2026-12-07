---
name: go-logging
description: 標準ライブラリ log/slog による構造化ロギング（D6）を適用する：コンテナでは stderr への JSON 出力、フォーマット文字列ではなく構造化属性、エラーの slog 属性出力、コンテキスト対応ロギング（InfoContext/ErrorContext）、zap/zerolog 非採用。ロガー設定やログ出力実装時に使用する。エラーの 1 回処理原則には使用しない（go-error-handling を参照）。OpenTelemetry/Prometheus 設定には使用しない（go-observability を参照）。
---

# Go ロギング

ベースライン: **Go 1.25+**。ハウス決定 **D6**: `log/slog` のみを使用し、コンテナでは `os.Stderr` へ構造化 JSON を出力する。

## ルール

### 1. コンテナ環境では `os.Stderr` に出力する JSON ハンドラの `log/slog` を使う
`main` で `slog.New(slog.NewJSONHandler(os.Stderr, opts))` を初期化してコンポーネントへ注入する（または `main` で 1 度だけ `slog.SetDefault` を呼ぶ）。`zap`、`zerolog`、`logrus`、`fmt.Println` は使用しない。
*理由:* 標準ライブラリの `log/slog` はサードパーティ依存やアダプタなしで機械解析可能な JSON を `stderr` に出力できるためである。

```go
logger := slog.New(slog.NewJSONHandler(os.Stderr, &slog.HandlerOptions{
	Level: slog.LevelInfo,
}))
slog.SetDefault(logger)
```

### 2. `fmt.Sprintf` ではなく静的なメッセージと構造化 `slog` 属性を出力する
メッセージ文字列は静的定数（`"order created"`）に保ち、動的な値は型付きの `slog.String`、`slog.Int`、`slog.Duration` 属性として渡す。
*理由:* 静的メッセージによりログ基盤がイベントを適切に集約し、正規表現パースなしでフィールドを索引化できるためである。

```go
logger.InfoContext(ctx, "order created",
	slog.String("order_id", orderID),
	slog.Int64("total_cents", total),
)
```

### 3. エラーはメッセージに埋め込まず構造化属性として出力する
エラーは `slog.Any("err", err)`（伏せ字境界では `slog.String("err", err.Error())`）で渡し、`go-error-handling` の原則（ログ出力と return の併用禁止）に従う。
*理由:* エラーを専用フィールドに分けることでメッセージの検索性を保ち、二重ログを防げるためである。

```go
if err := worker.Run(ctx); err != nil {
	logger.ErrorContext(ctx, "worker stopped with error", slog.Any("err", err))
}
```

### 4. `InfoContext`/`ErrorContext` を使い、適切なログレベルを選択する
高頻度の診断には `Debug`、通常のライフサイクル／リクエスト節目には `Info`、縮退しつつ回復可能な状態には `Warn`、対処が必要な失敗には `Error` を使用する。
*理由:* コンテキスト対応メソッドにより、カスタム `slog.Handler` ラッパがトレース ID やリクエスト ID を自動付与できるためである。

## チェックリスト

- [ ] ロガーが `os.Stderr` に JSON 出力する `log/slog` である（`zap`/`zerolog`/`fmt.Println` 不使用）。
- [ ] ログメッセージが静的文字列であり、変数は型付き `slog.Attr` として渡されている。
- [ ] エラーが `fmt.Sprintf` ではなく `slog.Any("err", err)` として渡されている。
- [ ] `ctx` がスコープにある場合、`*Context` メソッド（`InfoContext`, `ErrorContext`）を使用している。

## リファレンス

- [Structured slog Handlers and Context Enrichment](references/slog-patterns.md)
