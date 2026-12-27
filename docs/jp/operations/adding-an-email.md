# メールテンプレートの追加手順

すべての送信メールは `internal/mail/` に配置します（標準ライブラリのみ使用可能。`depguard` の `mail_boundary` ルールで強制）。

## 構成

- `internal/mail/palette.go` — `web/src/styles/tokens.css` のライトパレットを反映した定数（`TestPaletteMatchesTokensCSS` でドリフト検証）。コントラスト比 `>= 4.5:1` を維持するため、テキストには `ColorInk`（`#1C2321`）と `ColorPine`（`#2F4A3C`）を使用します。
- `internal/mail/templates/layout.html.tmpl`・`layout.txt.tmpl` — `{{block "content" .}}` を備えた共通ヘッダー／フッター。
- `internal/mail/templates/<kind>/{ja,en}.{subject,txt,html}.tmpl` — 種別ごとのテンプレート。

## 手順チェックリスト

1. `internal/mail/templates/<kind>/` 配下に `ja`・`en` それぞれの `subject`、`txt`、`html` テンプレートを作成します。
   - `txt` は HTML の除去ではなく、手書きのプレーンテキストにします。
   - `subject` には信頼できないユーザー入力を含めないでください。
   - 外部 URL（`http://`、`https://`、`data:`）、`<a href=...>`、画像は含めないでください。
2. `mail.Renderer` に型付きデータ構造体と `Render<Kind>` メソッドを追加し、`NewRenderer` 内で起動時パースして不正テンプレートを即座に検出します。
3. `go test ./internal/mail -update` でゴールデンファイルを生成し、`internal/mail/renderer_test.go` にエスケープおよび不変条件テストを追加します。
4. Mailpit（Dev `:8025` / QA `:8026`）で表示確認します。

```sh
ringi dev:send-sample-mail --to dev@example.local --locale ja
```

RFC 5322 MIME シリアライズ（`multipart/alternative`、Q エンコード UTF-8 `Subject`、`Date`、`Message-ID`、`quoted-printable`）はすべて `SMTPSender` が担当します。
