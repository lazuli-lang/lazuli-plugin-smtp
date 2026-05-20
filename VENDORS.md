# `@plugin/smtp` vendor matrix

| Vendor | Auth | Submit port + TLS mode | Features supported | Bounce/complaint webhooks | Limitations | Cost model |
|--------|------|------------------------|--------------------|----------------------------|-------------|------------|
| SendGrid | API key as SMTP password, usually `apikey` as username | 587 STARTTLS, 465 TLS | SendEmail, SendEmailBatch, HTML/text alternative, custom headers | Supported by provider webhooks outside this adapter | SMTP send only; webhook ingestion is app-owned | provider plan plus email volume |
| Postmark | server token as SMTP password | 587 STARTTLS, 25 STARTTLS where allowed | SendEmail, SendEmailBatch, HTML/text alternative, custom headers | Supported by provider webhooks outside this adapter | Transactional email focus; broadcast features are provider-side | provider plan plus email volume |
| Mailgun | SMTP user/pass | 587 STARTTLS, 465 TLS | SendEmail, SendEmailBatch, HTML/text alternative, custom headers | Supported by provider webhooks outside this adapter | Domain verification and regional endpoints are provider-side | provider plan plus email volume |
| AWS SES | SES SMTP credentials | 587 STARTTLS, 465 TLS | SendEmail, SendEmailBatch, HTML/text alternative, custom headers | SNS-based bounces and complaints outside this adapter | Sandbox exit and identity verification required before production send | metered per-message plus data transfer |
| Self-hosted (Postfix, Mailcow) | SMTP user/pass | 25 plain or STARTTLS, 587 STARTTLS, 465 TLS | SendEmail, SendEmailBatch, HTML/text alternative, custom headers | Depends on local MTA integration | Deliverability, reputation, DKIM, SPF, DMARC, and abuse handling are operator-owned | self-hosted infra cost |

## Setup notes

- **SendGrid**: set `SMTP_USERNAME=apikey` and use the API key as `SMTP_PASSWORD`.
- **Postmark**: use the server token as `SMTP_PASSWORD`; keep streams and bounce routing in Postmark.
- **Mailgun**: use the domain SMTP credentials and the regional SMTP host for your domain.
- **AWS SES**: generate SES SMTP credentials; IAM access keys are not the SMTP password.
- **Self-hosted**: MailHog is the local smoke-test target from the README; production Postfix/Mailcow needs SPF, DKIM, DMARC, and bounce processing configured outside the adapter.

## Switching vendors

The adapter is vendor-agnostic at the contract level. Switch vendor by:

1. Update `.env`: `SMTP_HOST`, `SMTP_PORT`, `SMTP_USERNAME`, and `SMTP_PASSWORD`.
2. Optionally update `SMTP_TLS_MODE` (`none`, `opportunistic`, or `mandatory`) and `SMTP_FROM_DEFAULT`.
3. No code change required.
