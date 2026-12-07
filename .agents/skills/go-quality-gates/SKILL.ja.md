---
name: go-quality-gates
description: Go の品質ゲート（D7）を適用する：厳選した golangci-lint v2 リンターセット、go vet、staticcheck、gofmt チェック、プッシュ前ゲート順序、CI ワークフロー、および go.mod・Dockerfile・CI 間の Go バージョン同期。リンター設定、CI パイプライン、プッシュ前チェック時に使用する。テスト設計には使用しない（go-testing を参照）。脆弱性スキャン方針には使用しない（go-security を参照）。
---

# Go 品質ゲート

ベースライン: **Go 1.25+**。ハウス決定 **D7**: `go vet` -> `golangci-lint` -> `go test -race`。

## ルール

### 1. プッシュ前ゲートを厳密な順序で実行する：`gofmt` -> `go vet` -> `golangci-lint` -> `go test -race`
vet、lint、race チェックのいずれかが失敗した状態でプッシュ・マージしてはならない。race テストの前に高速な静的チェックを実行する。
*理由:* 順序付きゲートにより、race 検出ビルドに時間をかける前に構文やフォーマットの問題を即座に検出できるためである。

```bash
test -z "$(gofmt -l .)"
go vet ./...
golangci-lint run ./...
go test -race ./...
```

### 2. `enable-all` ではなく厳選した `golangci-lint` v2 設定を固定する
シグナルの高いリンター（`errcheck`, `errorlint`, `exhaustive`, `gocritic`, `govet`, `ineffassign`, `nilerr`, `revive`, `staticcheck`, `unused`, `bodyclose`, `sqlclosecheck`, `contextcheck`）のみ有効化し、アップグレード時に壊れる `enable-all` は避ける。
*理由:* 厳選されたリンターはノイズの多いスタイル変更なしに実際のバグ（未ラップエラー、HTTP ボディリーク、nil エラー返却）を検出できるためである。

```yaml
version: "2"
linters:
  default: none
  enable:
    - bodyclose
    - contextcheck
    - errcheck
    - errorlint
    - govet
    - ineffassign
    - nilerr
    - revive
    - sqlclosecheck
    - staticcheck
    - unused
```

### 3. すべてのローカルゲートを GitHub Actions CI にミラーする
すべてのプッシュとプルリクエストで `golangci-lint-action` と `go test -race ./...` を実行する。`sqlc` を使用している場合は乖離チェックも追加する（`go-sqlc-workflow` を参照）。
*理由:* ローカルフックは `--no-verify` で迂回できるため、CI が迂回不能なマージゲートになるためである。

```yaml
- uses: actions/setup-go@v5
  with:
    go-version-file: go.mod
- run: go vet ./... && go test -race ./...
```

### 4. `go.mod`、`Dockerfile`、CI 間で Go バージョンを同期させる
CI の `actions/setup-go` は `go-version-file: go.mod` を参照させ、`Dockerfile` の `golang:<version>` ベースイメージタグと一致させる（`scripts/check_go_version.py` で検証する）。
*理由:* バージョン乖離は「ローカルでは動くが Docker/CI で落ちる」ツールチェーン不整合を引き起こすためである。

## チェックリスト

- [ ] `gofmt -l .` の出力が空である。
- [ ] `go vet ./...` と `golangci-lint run ./...` がエラーゼロで通る。
- [ ] `go test -race ./...` がクリーンに通る。
- [ ] `go.mod`、`Dockerfile`、`.github/workflows/*.yml` で Go マイナーバージョンが一致している。

## リファレンス

- [Curated Linter Rationale and CI Workflow](references/linters-and-ci.md)
- [Go Version Sync Checker](scripts/check_go_version.py)
