---
name: go-vue-spa-integration
description: Vue SPA と Go API の統合規約を適用する：Vite 開発プロキシ、//go:embed による本番配信、SPA フォールバックルーティング（非 API -> index.html、/api/* -> JSON 404）、開発専用の CORS 方針、Bearer トークンより httpOnly Cookie + CSRF 認証、および OpenAPI から TypeScript 型生成。Vue フロントエンドを Go/Echo バックエンドに統合・埋め込む際に使用する。Echo の API ルーティング詳細には使用しない（go-echo を参照）。Docker ビルドステージには使用しない（go-docker-delivery を参照）。
---

# Go + Vue SPA 統合

ベースライン: **Go 1.25+**、**Echo v5**（または `net/http`）、および **Vue 3 + Vite**。

## ルール

### 1. 開発時は Vite で `/api` をプロキシし、本番は `//go:embed` で `dist/` を埋め込む
開発時は `vite.config.ts` で `server.proxy` を設定し、本番はビルド済み `web/dist` を `//go:embed all:dist` で Go バイナリへ埋め込んで単一バイナリとして配信する。
*理由:* 開発時（Vite プロキシ）と本番（`go:embed`）の双方で同一オリジン配信とすることで、分離デプロイの乖離やクロスオリジンの問題を排除できるためである。

```go
//go:embed all:dist
var distFS embed.FS

func spaFS() fs.FS {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return sub
}
```

### 2. 未知の `/api/*` パスは JSON `404`、非 API パスは `index.html` へルーティングする
`spaFS()` から静的アセットを配信し、ファイルが存在しない場合でも `/api/` で始まるパスには `404` JSON（`{"error":"not found"}`）を返し、それ以外のパスには Vue Router のヒストリモード用に `200 OK` で `index.html` を返す。
*理由:* 存在しない `/api/*` に `index.html` を返すと、バックエンドのパス誤りがフロントエンドの HTML パースエラーとして隠蔽されてしまうためである。

```go
func registerSPA(e *echo.Echo, fsys fs.FS) {
	fileServer := http.FileServer(http.FS(fsys))
	e.GET("/*", func(c *echo.Context) error {
		p := strings.TrimPrefix(c.Request().URL.Path, "/")
		if strings.HasPrefix(p, "api/") || p == "api" {
			return echo.NewHTTPError(http.StatusNotFound, "not found")
		}
		if _, err := fs.Stat(fsys, p); err == nil {
			fileServer.ServeHTTP(c.Response(), c.Request())
			return nil
		}
		return c.FileFS("index.html", fsys)
	})
}
```

### 3. 同一オリジン配信では CORS を開発専用（または無効）に保つ
本番環境では Vue SPA と `/api` が同一オリジンから配信されるため、本番でワイルドカード CORS（`*`）を有効にせず、開発時は Vite のプロキシを利用する。
*理由:* 同一オリジン構成ではクロスオリジンリクエスト自体が不要になり、攻撃対象領域を縮小できるためである。

### 4. `localStorage` の Bearer トークンではなく `httpOnly` + `Secure` + `SameSite=Lax` Cookie と CSRF 対策を使う
セッション／認証トークンは `localStorage` ではなく `httpOnly` Cookie に保存し、`SameSite=Lax` と状態変更リクエスト（`POST`/`PUT`/`PATCH`/`DELETE`）に対する CSRF トークン／ヘッダ検証を組み合わせる。
*理由:* XSS 脆弱性があると `localStorage` の Bearer トークンは窃取されるが、`httpOnly` Cookie は JavaScript から読み取れないためである。

### 5. `api/openapi.yaml` から TypeScript の型を生成する
CI やビルドスクリプトで `openapi-typescript api/openapi.yaml -o web/src/api/schema.d.ts` を実行し、Vue コンポーネントが Go API コントラクトに対して型チェックされるようにする。
*理由:* バックエンドとフロントエンドのペイロード不整合を本番ブラウザではなくコンパイル時に検出できるためである。

## チェックリスト

- [ ] `vite.config.ts` がローカル開発時に `/api` を Go へプロキシしている。
- [ ] 本番バイナリが `//go:embed all:dist` で `dist/` を埋め込んでいる。
- [ ] 未知の `/api/*` ルートが JSON `404` を返し、未知の非 API ルートが `index.html` を返している。
- [ ] 本番にワイルドカード CORS がなく、認証に `httpOnly` Cookie + CSRF を使用している。
- [ ] TypeScript の API 型が `api/openapi.yaml` から生成されている。

## リファレンス

- [Vite Proxy, Cookie Auth, and Asset Caching](references/vue-spa-guide.md)
