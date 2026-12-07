# Security Policy

## Supported versions

| Version | Supported |
| --- | --- |
| Latest release | ✅ |
| Older releases | ❌ (please upgrade) |

## Reporting a vulnerability

Please **do not** open a public issue for security problems. Use GitHub's
[private vulnerability reporting](https://github.com/lishuangquan1987/mygo-antdesign/security/advisories/new)
or contact the repository owner directly.

Include: affected version, reproduction steps, impact assessment, and any suggested fix.
We normally acknowledge within 7 days and, once confirmed, schedule a fix and publish a patch release.

## Scope

This repository is a **desktop / wasm UI widget library** and does not run a network service. Areas of interest:

- Dependency supply chain (`go.sum` is pinned; the library has zero third-party runtime dependencies — QR generation is vendored into `internal/qrcode`, see that directory for origin and license).
- The wasm Gallery preview (XSS / supply-chain risk).
- SVG parsing for icons (`ant/icons_gen.go` constants, parsed by `ant/icon.go`; only the SVG strings bundled in this repository are parsed, plus `ant.SVGIcon` for caller-supplied `*ui.SVG`).
