# Changelog

All notable changes to `@plugin/smtp` will be documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [0.1.0] - 2026-05-20

### Added
- Initial release: SMTP email dispatcher wrapping `github.com/wneessen/go-mail`.
- Go server adapter implementing the plugin `EmailSender` surface for `notifications.ChannelDispatcher` usage (see `manifest.toml`).
- Auto-registers via `init()` against `@plugin/smtp`.

### Vendor SDK pin
- `github.com/wneessen/go-mail` v0.6.2
