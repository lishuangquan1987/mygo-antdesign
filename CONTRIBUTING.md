# Contributing

Thanks for your interest in mygo-antdesign! Please read the [README](README.md) and [AGENTS.md](AGENTS.md) first — the latter is the authoritative source for the style rules and API conventions (currently in Chinese; PRs translating it are welcome).

## Requirements

- Go **1.27.3+**. `main` (v2.x) pins MyGo **v1.0.0-beta.14**; the frozen `release/v1` branch pins MyGo **v0.11.1**. The minimum Go version (`go 1.27.3` in `go.mod` and the CI matrix) is intentionally fixed — do not raise it (see `AGENTS.md` §3).
- No cgo toolchain needed.
- Screenshot baselines are **generated** on the baseline platform (Windows — see `samples/testdata/golden/controls/manifest.json`) and rendered on Linux/macOS; other platforms compare with a pixel-tolerance guard.

## Local checks

Run from the repository root before opening a PR:

```bash
make check              # gofmt + vet + lint + test + style rules + token check
```

or individually:

```bash
go build ./...
go vet ./...
go test -count=1 ./...
golangci-lint run       # config in .golangci.yml
go run ./internal/check # style rule: no raw colors/spacing in ant/
go run ./tools/tokens -out tokens -check
```

If you changed a widget's visuals, regenerate the affected baselines on the baseline platform:

```bash
make baselines
```

## Definition of done (new widget or example)

1. Follow the functional-option convention (`AGENTS.md` §2.3): at most three positional arguments; ranges, steps, appearance and behavior go through options.
2. Colors and spacing come from tokens only — `go run ./internal/check` must pass.
3. Light/dark and standard/compact screenshots look correct.
4. Keyboard accessible; interactive elements without visible text need a `Label`.
5. Add the example to `samples/<group>/demo.go`, register it in `samples/alldemos` (shared groups in `alldemos.go`; desktop-only groups are pulled in by `alldemos_desktop.go` only), and let the baseline be generated on the baseline platform.
6. User-visible default strings belong in `ant.Locale` (`ant/locale.go`), never hard-coded in a widget.

## API stability and deprecation

The repository has two release lines with different stability states:

- **v2.x (`main`, active):** currently pre-release `v2.0.0-rc.2` (MyGo `v1.0.0-beta.14`). Signatures may still change before `v2.0.0`; the export surface is guarded by `api/ant.txt` + `api/internal.txt` and `make api-check` (apidiff). Intentional changes regenerate the baselines with `make api-baseline` and must explain why in the PR.
- **v1.x (`release/v1`, frozen legacy):** public API frozen since v1.0 — no breaking changes in 1.x, additions only.

Changes follow these rules:

1. **No breaking changes in 1.x**: exported symbols are never removed and existing signatures or semantics do not change. Additions are always welcome; new widgets follow the same conventions in `AGENTS.md` §2.3.
2. **Deprecation before removal**: mark the old API with `// Deprecated: use xxx` and keep it for at least two minor releases; removal happens only in a major version. `go vet` reports deprecated calls.
3. New parameters on exported constructors are added as **functional options** — existing signatures are not changed. The `api/ant.txt` baseline and `make api-check` (apidiff) guard the export surface in CI.
4. The 0.x → 1.0 renames are documented in [docs/design/08](docs/design/08-migration.md) §6 (v1 archive; the names still apply in v2). The v2 migration ledger is [docs/design/15](docs/design/15-v2-migration.md).

## Commit messages

[Conventional Commits](https://www.conventionalcommits.org/), one topic per commit, e.g. `feat(ant): …`, `fix(gallery): …`, `docs: …`. Chinese or English is fine.

## Reporting issues

- Bugs: use the issue template and include a minimal reproduction plus a screenshot.
- Visual differences: attach the PNG produced by `go run ./tools/visualcheck -group <group>`.
