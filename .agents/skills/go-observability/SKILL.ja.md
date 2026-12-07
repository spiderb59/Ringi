---
name: go-observability
description: 統合された Go オブザーバビリティを適用する：slog + OpenTelemetry トレース + Prometheus RED メトリクス、エンドツーエンドのリクエスト／トレース ID 相関、pgx トレーサフック、本番環境での認証・管理ポート配下の pprof、およびメトリクス／ヘルスエンドポイントの分離。トレース・メトリクス・プロファイリング導入時に使用する。基本的な slog 設定には使用しない（go-logging を参照）。/healthz + /readyz プローブには使用しない（go-http-production を参照）。
---

# Go オブザーバビリティ

ベースライン: **Go 1.25+**。`log/slog` ログ、OpenTelemetry トレース、Prometheus RED メトリクスを統合する。

## ルール

### 1. `slog` ログ、HTTP リクエスト、OpenTelemetry トレースをエンドツーエンドで相関させる
`slog.Handler` ラッパ内で `trace.SpanFromContext(ctx).SpanContext()` から `trace_id` と `span_id`（および `request_id`）を抽出し、すべてのログ行がトレースへ直接リンクされるようにする。
*理由:* 相関 ID により、運用者が 500 エラーのログ行から該当する遅延 DB スパンへ時刻推測なしで即座に辿れるためである。

```go
func extractTraceAttrs(ctx context.Context) []slog.Attr {
	sc := trace.SpanFromContext(ctx).SpanContext()
	if !sc.IsValid() {
		return nil
	}
	return []slog.Attr{
		slog.String("trace_id", sc.TraceID().String()),
		slog.String("span_id", sc.SpanID().String()),
	}
}
```

### 2. `pgxpool` に `QueryTracer` フックを組み込む
`main` で `pgxpool.Config.ConnConfig.Tracer` に `pgx.QueryTracer`（`otelpgx.NewTracer()` など）を設定し、SQL スパンとスロークエリの所要時間がトレースに自動記録されるようにする。
*理由:* Web サービスで最も多いボトルネックは DB レイテンシであり、すべてのリクエストトレースで可視化されるべきであるためである。

```go
cfg.ConnConfig.Tracer = otelpgx.NewTracer()
```

### 3. ルートテンプレート単位で Prometheus RED メトリクス（Rate, Errors, Duration）を出力する
HTTP リクエスト数（`http_requests_total`）とレイテンシヒストグラム（`http_request_duration_seconds`）を、`method`、`route`（生 URL ではなく `/api/v1/orders/:id` のようなマッチパターン）、`status_class`（`2xx`/`4xx`/`5xx`）ラベルで記録する。
*理由:* 生の URL パスやエラー文字列をラベルにすると、Prometheus のカーディナリティ爆発を引き起こすためである。

### 4. `/metrics` と `net/http/pprof` は分離された内部／管理リスナーまたは認証配下で公開する
Prometheus の `/metrics` と `net/http/pprof` は内部管理ポート（`127.0.0.1:9090` やクラスタ内部ネットワーク）にバインドするか認証ミドルウェアで保護し、パブリックインターネット向け mux に `pprof` を公開しない。
*理由:* `pprof` はヒープ内容・ゴルーチンスタック・CPU プロファイルを露出するため、攻撃の手がかりや高負荷 DoS の標的になるためである。

## チェックリスト

- [ ] アクティブなスパンがあるとき `slog` レコードに `trace_id`/`span_id` が含まれる。
- [ ] `pgxpool` に `QueryTracer`（`otelpgx`）が設定されている。
- [ ] Prometheus RED メトリクスがラベルに生 ID ではなくルートテンプレートを使っている。
- [ ] `/metrics` と `pprof` が内部ポートに分離されているか認証保護されている。

## リファレンス

- [OTel Shutdown and Cardinality Guardrails](references/observability-setup.md)
