# lazuli-plugin-smtp

Lazuli `@plugin/smtp` adapter — production SMTP email delivery via
[`github.com/wneessen/go-mail`](https://github.com/wneessen/go-mail).
Replaces the stdlib `net/smtp` wire shipped in-tree at
`runtime/go/lazuli/email/smtp.go`, which can't produce RFC-compliant
`multipart/alternative` HTML email.

## Status

- **Go server adapter** — wraps `wneessen/go-mail` v0.6+ for the
  in-plugin `EmailSender` contract (`SendEmail`, `SendEmailBatch`).
  Self-registers via `init()` against `@plugin/smtp`.
- Hoists to `notifications.EmailSender` once that framework slot
  lands (see [`hostpoint-complete-roadmap-2026-05-18.md`](https://github.com/lazuli-lang/lazuli-ops/blob/main/docs/proposals/hostpoint-complete-roadmap-2026-05-18.md)
  §2.3 + §3 caveat).

## Usage

In `Lazurite.toml`:

```toml
[plugins]
"@plugin/smtp" = { module = "github.com/lazuli-lang/lazuli-plugin-smtp", version = "v0.1.0" }
```

Set env vars at runtime:

```bash
SMTP_HOST=smtp.example.com
SMTP_PORT=587                                # 587 = STARTTLS, 465 = TLS, 25 = plain
SMTP_USERNAME=apikey                         # provider-specific
SMTP_PASSWORD=...
SMTP_TLS_MODE=opportunistic                  # none|opportunistic|mandatory; default opportunistic
SMTP_FROM_DEFAULT=noreply@example.com        # fallback when EmailMessage.From is empty
```

In Go (handler code, until the framework `notifications.EmailSender`
binding lands):

```go
sender, err := lazuli.ResolveTyped[smtp.EmailSender]("@plugin/smtp")
if err != nil { return err }
return sender.SendEmail(ctx, smtp.EmailMessage{
    From:     "billing@hostpoint.app",
    To:       []string{user.Email},
    Subject:  "Your booking is confirmed",
    TextBody: "Plain-text version.",
    HTMLBody: "<html><body><strong>HTML</strong> version.</body></html>",
    Headers:  map[string]string{"X-Booking-ID": booking.ID},
})
```

## What it does

- **`SendEmail`** — single message. Multipart `text/plain` +
  `text/html` alternative when both bodies are set; single-part
  otherwise. Custom `Headers` are added as general headers.
- **`SendEmailBatch`** — dials once, sends N on one connection
  (for digest delivery). Returns per-message errors plus a
  connection-level error.

## Wire-thin discipline

~170 LOC total split across `adapter.go` (public surface, 88 LOC)
and `client.go` (env parsing + message construction + client
factory, 81 LOC). NO retry, NO circuit-breaker, NO template engine
— those live upstream. The plugin only translates Lazuli's
in-plugin `EmailMessage` to `go-mail`'s `*Msg`.

## Development

```bash
go mod tidy
go vet ./...
go test ./...

# integration smoke against MailHog
docker-compose up -d
INTEGRATION=1 go test -run TestSmoke ./...
docker-compose down
```

MailHog runs on port `1025` (SMTP) + `8025` (HTTP UI + API at
http://localhost:8025).

## License

MIT — see [LICENSE](LICENSE).
