# Adding an Email Template

All outbound emails live in `internal/mail/` (standard library only, enforced by the `mail_boundary` `depguard` rule).

## Structure

- `internal/mail/palette.go` — Light brand palette constants mirrored from `web/src/styles/tokens.css` (verified by `TestPaletteMatchesTokensCSS`). Use `ColorInk` (`#1C2321`) and `ColorPine` (`#2F4A3C`) for text to maintain `>= 4.5:1` contrast.
- `internal/mail/templates/layout.html.tmpl` & `layout.txt.tmpl` — Shared header/footer chrome defining `{{block "content" .}}`.
- `internal/mail/templates/<kind>/{ja,en}.{subject,txt,html}.tmpl` — Kind-specific templates.

## Checklist

1. Create `ja` and `en` templates for `subject`, `txt`, and `html` under `internal/mail/templates/<kind>/`.
   - `txt` must be hand-written plain text, not stripped HTML.
   - `subject` must never interpolate untrusted user input.
   - Do not add external URLs (`http://`, `https://`, `data:`), `<a href=...>`, or images.
2. Add a typed data struct and `Render<Kind>` method on `mail.Renderer`, parsing the bundle in `NewRenderer` so bad templates fail startup.
3. Add golden files (`go test ./internal/mail -update`) and security/escaping assertions in `internal/mail/renderer_test.go`.
4. Preview locally in Mailpit (`:8025` dev / `:8026` QA) using:

```sh
ringi dev:send-sample-mail --to dev@example.local --locale ja
```

`SMTPSender` handles all RFC 5322 MIME serialization (`multipart/alternative`, Q-encoded UTF-8 `Subject`, `Date`, `Message-ID`, `quoted-printable`).
