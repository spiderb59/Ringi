---
name: go-project-layout
description: 段階的な Go モジュール構成（D1）を適用する：フラットから始め、非公開化には internal/、実際のバイナリがある場合のみ cmd/、デフォルトで pkg/ なし、パッケージ依存をドメインへ向ける、1 ファイル 1 関心事、薄い main（エントリ・ディスパッチ・配線）、ライブラリは main をインポートしない。Go モジュールのスキャフォールドやパッケージ整理時に使用する。インターフェース境界には使用しない（go-interfaces-and-design を参照）。Docker ビルド構成には使用しない（go-docker-delivery を参照）。
---

# Go プロジェクト構成

ベースライン: **Go 1.25+**。ハウス決定 **D1**: `go.dev/doc/modules/layout` に従う段階的構成を採用し、`golang-standards/project-layout` は生成しない。

## ルール

### 1. モジュールルートはフラットから始め、複雑さが増した時点でディレクトリを分割する
小規模なツールやサービスではリポジトリルートに `go.mod`、`main.go`、ドメインファイルを配置し、境界が曖昧になったりファイルが増えたりした段階でのみサブパッケージへ分割する。
*理由:* 早すぎるディレクトリ階層化は、境界が定まる前に空フォルダや循環インポートの摩擦を生むためである。

```text
order-service/
├── go.mod
├── main.go
├── order.go
└── order_test.go
```

### 2. 非公開アプリケーションパッケージは `internal/` に置き、デフォルトで `pkg/` を作らない
プロジェクトがルート単体を超えたら非公開のドメイン／ストア／HTTP パッケージを `internal/` 配下へ移動する。デフォルトで `pkg/` ディレクトリは作成しない。
*理由:* Go コンパイラは `internal/` の非公開性を強制するが、`pkg/` はコンパイラ保護のない非標準慣習で階層を増やすだけであるためである。

```text
order-service/
├── go.mod
├── cmd/api/main.go
├── internal/
│   ├── order/
│   ├── store/
│   └── httpapi/
└── migrations/
```

### 3. `cmd/<binary>/main.go` は実際の実行バイナリが存在する場合のみ追加する
`main` は薄く保つ（設定読み込み、依存配線、サーバ／ワーカー起動、シグナル処理のみ）。`internal/` 配下のライブラリパッケージは `cmd/` や `main` に依存してはならない。
*理由:* 配線（`cmd/`）と振る舞い（`internal/`）を分離することで、プロセスを起動せずにパッケージをテストできるためである。

```go
// cmd/api/main.go
package main

import "os"

func main() {
	os.Exit(run())
}
```

### 4. パッケージは技術レイヤの固定観念ではなくドメイン機能単位で編成する
`internal/models`、`internal/controllers`、`internal/utils` ではなく、`internal/order`、`internal/billing`、`internal/postgres` のように命名する。
*理由:* 機能単位でまとめることで、関連する型・SQL・テストが一箇所に凝集し、1 機能が 5 フォルダに分散するのを防げるためである。

### 5. 1 パッケージ 1 つの関心事とし、依存はドメインに向かって一方向にする
トランスポート（`httpapi`）と永続化（`store`）はドメインパッケージをインポートし、ドメインはどちらもインポートしない。アダプタ同士は互いにインポートせず（`main` が配線する）、循環インポートを回避策で誤魔化さない。パッケージに分割した後は（分割の *時期* は引き続きルール 1 が決める）、この依存グラフが関心の分離である。sqlc 生成型やデータベースタグをドメインに持ち込まない方法は、引き続き `go-sqlc-workflow` ルール 4 と D2 が規定し、本ルールはそれらを上書きしない。
*理由:* 一方向の依存グラフにより、HTTP や DB なしでドメインをテストでき、循環が構造的に起こり得なくなるためである。

```text
httpapi ──▶ auth ◀── store      (auth = domain; imports neither)
   └──────── wired together only in cmd/api/main.go
```

### 6. パッケージ内では 1 ファイル 1 つの関心事にする
Go ではファイルは自由に分けられる。`net/http` が `server.go`、`client.go`、`cookie.go` と分けるように、ファイルを章として使う。インターフェース定義、DTO、フローごとのハンドラ、ヘルパーを、同時に書いたというだけで 1 ファイルに同居させない。確認方法: ファイルの関心事を「〜と〜」なしの 1 句で言えること。`_test.go` も同じ規則に従う。ファイルが肥大化し続けることは、このテストを再確認する合図であり、原則そのものではない。
*理由:* レビュアーやエージェントはファイル名で探索するため、関心事ごとのファイルにより差分が局所化し、寄せ集めファイルを防げるためである。

```text
internal/httpapi/
├── routes.go            ├── auth_login.go      ├── auth_login_test.go
├── dto.go               ├── auth_otp.go        ├── auth_otp_test.go
└── errors.go            └── profile.go         └── profile_test.go
```

### 7. `main` はエントリ・ディスパッチ・配線・終了だけに保つ
ルール 3 の拡張: `main` は引数の解析、サブコマンドのディスパッチ、依存の配線、終了のみを行う。サブコマンドの実装（`serve.go`、`migrate.go`）やインフラのセットアップ（プール、マイグレーション実行）は、`package main` 内の別ファイルまたは内部パッケージに置く。「main が配線する」とは配線のみを指し、ロジックを含まない。
*理由:* サブコマンド本体やセットアップまで抱えた `main` は、テストもできず、配線図としても読めないためである。

```go
func main() { os.Exit(run(os.Args[1:])) }

func run(args []string) int {
	if len(args) == 0 {
		return 2
	}
	switch args[0] {
	case "serve":
		return serve(args[1:]) // serve.go
	case "migrate":
		return migrate(args[1:]) // migrate.go
	default:
		return 2
	}
}
```

## チェックリスト

- [ ] `pkg/`、`src/`、`golang-standards/project-layout` 由来の定型ディレクトリが存在しない。
- [ ] 非公開パッケージは `internal/` にあり、`cmd/<bin>/` は実バイナリ分のみ存在する。
- [ ] `main` は配線とライフサイクルのみを担い、ドメインロジックはライブラリパッケージにある。
- [ ] パッケージ名が `models`/`utils`/`common` ではなくドメイン・機能名になっている。
- [ ] ドメインパッケージがトランスポートも永続化もインポートせず、アダプタ同士もインポートしていない。
- [ ] すべてのファイル（および `_test.go`）の関心事を「〜と〜」なしの 1 句で言える。
- [ ] `main.go` はディスパッチと配線のみで、サブコマンド本体は別ファイルまたは内部パッケージにある。

## リファレンス

- [Addressing the project-layout Myth](references/layout-guide.md)
