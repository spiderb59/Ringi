---
name: go-docker-delivery
description: 本番向けの Go Docker デリバリ規約を適用する：BuildKit モジュールキャッシュマウント付きマルチステージビルド、CGO_ENABLED=0 静的バイナリ、CA 証明書と非 root ユーザーを備えた distroless/scratch ランタイム、-trimpath と -ldflags によるバージョン埋め込み、および docker-compose 開発スタック（app + postgres）。Go の Dockerfile や compose 開発環境の作成時に使用する。CI での Go バージョン同期チェックには使用しない（go-quality-gates を参照）。Vue ビルドの同梱には使用しない（go-vue-spa-integration を参照）。
---

# Go Docker デリバリ

ベースライン: **Go 1.25+** および Docker BuildKit。最小限で再現可能かつ非 root の静的コンテナイメージを生成する。

## ルール

### 1. BuildKit キャッシュマウントと `CGO_ENABLED=0` を備えたマルチステージ `Dockerfile` を使う
レイヤキャッシュのため先に `go.mod`/`go.sum` をコピーし、`--mount=type=cache,target=/go/pkg/mod` と `/root/.cache/go-build` をマウントして `CGO_ENABLED=0`（および `-trimpath` + `-ldflags="-s -w -X main.version=${VERSION}"`）でコンパイルする。
*理由:* キャッシュマウントにより再ビルドが大幅に高速化され、`-trimpath` がローカルパスを除去し、`CGO_ENABLED=0` により自己完結型の静的バイナリが得られるためである。

```dockerfile
FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
ARG VERSION=dev
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${VERSION}" -o /out/app ./cmd/api
```

### 2. `gcr.io/distroless/static-debian12:nonroot`（または CA 証明書＋非 root UID 付きの `scratch`）で実行する
本番環境に `golang:` SDK イメージやシェル入り `alpine` を出荷してはならない。`distroless/static-debian12:nonroot`（CA 証明書と `nonroot:nonroot` を内蔵）に `/out/app` のみをコピーする。
*理由:* Distroless はシェルやパッケージマネージャを排除し、イメージサイズを約 20 MB に抑えて OS レベルの CVE を削減するためである。

```dockerfile
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/app /app
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app"]
```

### 3. `postgres` ヘルスチェック付きの `compose.yaml` ローカル開発スタックを用意する
`app` サービスと `postgres:17-alpine` を組み合わせ、`pg_isready` による `condition: service_healthy` と永続化用の名前付きボリュームを設定する。
*理由:* ヘルスチェック待ちにより、Postgres 初期化中の起動時クラッシュループを防げるためである。

### 4. `.git`、`tmp/`、ローカル `.env` を除外する `.dockerignore` を配置する
ビルドコンテキストを小さく保ち、イメージレイヤへのシークレットや `.git` の混入を防ぐ。
*理由:* `.git` をコピーすると毎コミットで Docker キャッシュが無効化され、コンテキスト転送も肥大化するためである。

## チェックリスト

- [ ] マルチステージ `Dockerfile` が `CGO_ENABLED=0`、`-trimpath`、`-ldflags`、BuildKit キャッシュマウントを使用している。
- [ ] ランタイムステージが `distroless/static-debian12:nonroot`（または `scratch` + `ca-certificates` + 非 root ユーザー）である。
- [ ] `compose.yaml` が `app` を `postgres` の `service_healthy` に依存させている。
- [ ] `.dockerignore` が `.git`、`.env`、ビルド成果物を除外している。

## リファレンス

- [Compose Dev Stack and Scratch CA Certs](references/docker-compose.md)
