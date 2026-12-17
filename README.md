# mygo-antdesign

**Ant Design for Go desktop applications.** A themed widget library for [MyGo](https://github.com/egoist/mygo)'s native UI — **v1.x on MyGo v0.11.1** (immediate mode), **v2.x on MyGo v1.x** (retained mode + signals) — with visual and interaction specs aligned with **Ant Design v6.7.2** (parity audit in [docs/design/11-antd-audit.md](docs/design/11-antd-audit.md)), design tokens, runtime theming, and 105 documented control pages, built on pure Go with no cgo.

[![CI](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml/badge.svg)](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/lishuangquan1987/mygo-antdesign?display_name=tag&logo=go)](https://github.com/lishuangquan1987/mygo-antdesign/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/lishuangquan1987/mygo-antdesign/v2/ant.svg)](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant)
[![Go Report Card](https://goreportcard.com/badge/github.com/lishuangquan1987/mygo-antdesign)](https://goreportcard.com/report/github.com/lishuangquan1987/mygo-antdesign)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**English** · [中文说明](README.zh-CN.md) · [Live demo (v2)](https://lishuangquan1987.github.io/mygo-antdesign/) · [v1 legacy demo](https://lishuangquan1987.github.io/mygo-antdesign/v1/) · [Widget docs](https://lishuangquan1987.github.io/mygo-antdesign/controls/) · [FAQ](docs/guides/faq.md) · [Discussions](https://github.com/lishuangquan1987/mygo-antdesign/discussions)

> ### Two release lines: choose by MyGo version
>
> This repository maintains **two parallel lines** from the same code base, one for each MyGo
> programming model. Pick the line that matches the MyGo version your app already uses;
> **v2.x is the active release line, v1.x is a frozen legacy maintenance line** (see
> *Release model* below):
>
> | Line | Go import | MyGo requirement | Status |
> | --- | --- | --- | --- |
> | **v1.x** | `github.com/lishuangquan1987/mygo-antdesign/ant` | `github.com/egoist/mygo **v0.11.1**` (immediate mode: `func(c *ui.Context)`, `*T` bindings, `ui.Local`) | **Legacy maintenance** (latest `v1.0.2`); public API frozen; fixes via tag-only `v1.x.y` |
> | **v2.x** | `github.com/lishuangquan1987/mygo-antdesign/v2/ant` | `github.com/egoist/mygo **v1.x**` (retained mode + signals: `func()`, `*ui.Signal[T]`; currently v1.0.0-beta.13) | **Active release line** (`v2.0.0-rc.1` pre-release on `main`; final `v2.0.0` after MyGo 1.0 GA) |
>
> **Go module paths** follow Go's semantic import versioning: v2 or later carries a `/vN` suffix,
> v1 does not. The v1.x import is `.../mygo-antdesign/ant` and the v2.x import is
> `.../mygo-antdesign/v2/ant`; a `.../v1/ant` path is not a valid Go module/version pair
> (`go` rejects major-version suffixes for v1: *"major version suffixes ... are only allowed
> for v2 or later"*). Both are separate Go modules that can be required side by side; their
> `ant` packages still cannot be imported into one binary because they need different MyGo engines.
>
> Both lines align their visuals and interaction specs with **Ant Design v6.7.2**. The
> decision records are [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md) (v1
> freezes on MyGo v0.11.1) and [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md)
> (v2 migrates to MyGo v1.x). There is no compatibility shim between the two engines.
> v2 migration progress and conventions are tracked in [docs/design/15](docs/design/15-v2-migration.md).

> ### Release model (Plan A): only v2.x is actively released
>
> **`main` (the merged v2 line; `next/v2` was merged on 2026-12-17 and removed) is the only
> active release line: v2.x.** New GitHub Releases, the Pages site, Homebrew/Scoop manifests
> and prebuilt binaries are published for v2.x only; the release workflow only runs for
> `v2.*` tags, so any GitHub Release created for a v1 tag is a no-op. The existing
> v1.0.0/v1.0.1/v1.0.2 tags and the v1.0.0 GitHub Release stay as historical v1 records.
>
> **Online previews:** <https://lishuangquan1987.github.io/mygo-antdesign/> is always the
> active v2 build; the frozen v1 legacy preview is archived at
> <https://lishuangquan1987.github.io/mygo-antdesign/v1/> (rebuilt from the latest `v1.x.y`
> tag on each v2 release, with its own `/v1/controls/` docs).
>
> **`release/v1` is a frozen legacy maintenance branch** for MyGo v0.11.1. When a critical
> v1 bug fix is needed:
>
> 1. Commit the fix and CHANGELOG update on `release/v1`, run its tests, then push a new
>    **git tag `v1.x.y`** (e.g. `v1.0.3`): `git tag v1.0.3 && git push origin release/v1 v1.0.3`.
> 2. **Do not create a GitHub Release for the v1 tag.** Go modules resolve versions from git
>    tags, not GitHub Releases, so Go users still get the fix:
>    `go get github.com/lishuangquan1987/mygo-antdesign/ant@latest` selects the newest
>    v1.x.y tag (v2 tags belong to the separate `/v2` module path and never interfere), or
>    pin it with a specific `v1.x.y` tag (currently `v1.0.2`).
> 3. Bug fixes that exist only as commits on `release/v1` **without a tag** are not picked up
>    by `@latest`. Projects pinned to an older tag stay pinned until they explicitly upgrade
>    with `go get ...@latest` or a newer `v1.x.y` tag. If Go proxy briefly returns an older `@latest`, request
>    the exact tag or use `GOPROXY=https://proxy.golang.org,direct`.
>
> As a hard guard, the release workflow only runs on `v2.*` tags and skips every job for any
> other tag, so a v1 GitHub Release can never overwrite v2's Pages/Homebrew/Scoop artifacts;
> v1 fixes therefore stay **tag-only**. v1 release notes live in the `release/v1` branch
> CHANGELOG. Details and maintainer commands: [docs/design/15 §3.4](docs/design/15-v2-migration.md).

### Using v1.x (MyGo v0.11.1, immediate mode)

```bash
go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2
```

`go.mod` of your app keeps `github.com/egoist/mygo v0.11.1`. The v1.x API is frozen (its full
documentation lives in the `release/v1` branch README and v1 changelog): every widget takes
`c *ui.Context`, state is a pointer, and the view runs on every frame.

```go
import (
    "github.com/lishuangquan1987/mygo-antdesign/ant"
    "github.com/egoist/mygo/ui"
)

name := ""
func view(c *ui.Context) {
    ant.Apply(c, ant.Light())
    ant.TextInput(c, &name, ant.Placeholder("Name"))
    ant.Button(c, "Sign in", ant.Primary(), ant.OnClick(func() { submit(name) }))
}
```

Use `@v1` (or a pinned `v1.x.y`) and read the v1 changelog; v1.x never upgrades MyGo and
never adopts the v2 signal API. v1 remains supported for bug fixes and security fixes.

### Using v2.x (MyGo v1.x, retained mode + signals)

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.1   # current pre-release (targets MyGo v1.0.0-beta.13)
```

`go.mod` of your app requires `github.com/egoist/mygo v1.x` (currently
`v1.0.0-beta.13`; bump to `v1.0.0` once MyGo publishes it and re-run your visual checks).
In v2 a view runs **once**, state lives in signals, and widgets are event-driven:

- constructors no longer take `c *ui.Context`; call `ui.Current()` inside the view/handler
  when you need the window context;
- `ant.Apply(ant.Light())` sets the theme once (or from a handler when switching themes);
- interactive state is `ui.NewSignal(initial)` and is passed to widgets
  (`ant.TextInput(name, ...)`, `ant.Checkbox(checked, "Remember me")`,
  `ant.SwitchWithLabel(on, "Sync")` (or `ant.Switch(on)`), `ant.Select(selected, options)`);
- events are callbacks (`ant.OnClick(func() { ... })`, `ant.OnChange(...)`), and visual
  states are style attributes (`hover`, `pressed`, `disabled`);
- use `ui.Show` / `ui.For` / `ui.Dynamic` for content that depends on signals.

```go
import (
    "github.com/egoist/mygo/ui"
    s "github.com/egoist/mygo/style"
    "github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func view() {
    name := ui.NewSignal("")
    ant.Apply(ant.Light())
    ui.Column().Style(s.Padding(16), s.Gap(8)).Children(func() {
        ant.TextInput(name, ant.Placeholder("Name"))
        ant.Button("Sign in", ant.Primary(), ant.OnClick(func() {
            submit(name.Peek())
        }))
    })
}
```

The theme, token, locale, and control options (sizes, `ControlOption`, variants, data
item structs) stay conceptually the same as v1; see the v2 migration ledger for the
complete signature list and known differences. **v2 is currently a pre-release
(`v2.0.0-rc.1`, targeting MyGo `v1.0.0-beta.13`) and not ready for production until MyGo
1.0.0 and `v2.0.0` are final**; until then use v1.x.

---

## Highlights

- **Version alignment.** **v2.x targets MyGo v1.x** (currently `v1.0.0-beta.13`, upgraded to the final v1.0 release and re-run through the full regression suite before tagging v2.0.0); the frozen legacy **v1.x** line stays on MyGo v0.11.1 (see [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md) and [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md)). Both lines follow **Ant Design v6.7.2**.
- **One import.** Everything lives in `ant`: widgets, theming, gap widgets, and icons. No alias, no multi-package setup.
- **Ant Design v6.7.2 parity.** Widget visuals, sizes and interaction states follow antd v6.7.2; every control is tracked in the [parity audit](docs/design/11-antd-audit.md).
- **Token-driven visuals.** Colors, radii, spacing, type scale, focus ring and disabled states come from a single design-token source — never hard-coded per widget (`go run ./internal/check` enforces this in CI).
- **Runtime theming.** Light/dark, brand color, and standard/compact density can be switched while the app runs; `ant.Sub` themes a subtree (side-by-side previews, embedded panels).
- **144 control constructors** (counted as exported functions in `ant/` returning `ui.Element` / `*ui.ListElement`, plus the `Message` / `Notify` family; 126 themed / complementary widgets plus Typography extras such as keyboard / code blocks, all in `ant/`), covering MyGo's `package ui` surface plus the antd widgets MyGo does not ship.
- **105 widget pages** with **361 runnable examples** — every snippet is real, compilable source extracted with `go:embed`, and rendered live in the Gallery.
- **Pixel regression in CI.** 4 Gallery baselines + **1444 per-sample screenshot baselines** (light/dark × standard/compact; popups opened, canvas fitted to the sample). Byte-exact on the baseline platform; pixel-tolerance on Linux/macOS.
- **Design tokens for designers.** Four presets exported as JSON and CSS custom properties (`make tokens`), shipped as a release asset.
- **Pure Go, zero third-party runtime deps.** No cgo; cross-compiles to Windows, macOS and Linux (amd64/arm64).
- **i18n built in.** `ant.SetLocale` replaces every default string (OK/cancel/no data/page counts).

## Screenshots

![Gallery overview: sidebar with every control page, theme toolbar, control cards grouped by category](docs/images/home.png)

*Component overview: the sidebar lists all 105 control pages by category; the toolbar switches light/dark, size and brand color; cards follow antd's component gallery, with a `MyGo` badge on controls antd does not have.*

![Gallery control page (Button): sidebar, live preview and syntax-highlighted example code](docs/images/gallery.png)

*A control page (Button): the sidebar highlights the current control, each card holds a live preview, and "展开代码" expands the exact source that produced it (`ui/editor` syntax highlighting, one-click copy). The toolbar switches light/dark, size and brand color, with side-by-side light/dark and density compare modes.*

![Gallery in dark mode (Alert control page)](docs/images/gallery-dark.png)

*The same catalog and cards in dark mode (Alert page): one click switches the theme, and popups and code areas follow.*

> Screenshots are rendered by the headless `ui.Tester` at 2× pixel density (`WRITE_DOCS_SCREENSHOTS=1 go test ./gallery -run TestWriteDocsScreenshots`), so they always match the current Gallery.

## Architecture

```
your app (state + View)
        │
   ant   (one package, one directory; files grouped by role)
     ├─ button.go, input.go, table.go …   themed widgets
     ├─ theme.go, token.go, preset.go …   design tokens → ui.Theme bridge
     ├─ tree.go, upload.go, transfer.go …  gap widgets (Tree, Upload, Transfer, …)
     └─ icon.go, icons_gen.go             antd outlined icons
        │
   MyGo ui.Theme  →  DirectWrite / CoreText / X11 / wasm
```

`ant` is a single real package (about 650 exported symbols) — no generated facade, no re-export step; what you read in `ant/` is the implementation. Only shared helpers (`internal/`) stay outside it, so `ant` is the only package you can import.

## Install

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.1   # current pre-release
```

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)
```

Requires **Go 1.27.3+** and **MyGo v1.x** (currently `github.com/egoist/mygo v1.0.0-beta.13`; bump to `v1.0.0` when published) plus a desktop session for the app itself. Pin a tag for reproducible builds. If your app is still on MyGo **v0.11.1**, use the v1.x line instead: `go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2` (see *Using v1.x* above). The two lines cannot be mixed in one binary.

| Capability | v2 Example |
| --- | --- |
| Theming | `ant.Apply(ant.Dark())`, `ant.Light(ant.WithDensity(ant.Compact))`, `ant.Sub(ant.Dark())` |
| Widgets | `ant.Button("Save", ant.Primary())`, `ant.Table(cols, rows)` |
| Gap widgets | `ant.Tree(nodes, ant.TreeDefaultExpand())`, `ant.Upload(files, ant.UploadMultiple())` |
| Icons | `ant.Icon(ant.Close, ant.IconSizeDIP(t.Space(2.5)), ant.IconColor(t.TextMuted))` |

> v1.x equivalents take `c *ui.Context` as the first argument and bind state with pointers (`&name`, `&files`); they are frozen on MyGo v0.11.1 and documented in the v1 release line. Everything from *Quick start* onward uses the current v2 API unless marked otherwise.

> Widgets, theming, gap widgets and icons all live in the one `ant` package (files are grouped by role). Names that would collide are resolved explicitly: icon constants sharing a widget name gain an `Icon` prefix (`ant.IconCalendar`, `ant.IconUpload`), and the old `widgets.Icon` (which takes `*ui.SVG`) is exposed as `ant.SVGIcon`.

## Quick start

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

func main() {
	name := ui.NewSignal("")
	remember := ui.NewSignal(false)

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Hello mygo-antdesign",
			Content: ui.View(func() {
				// One line to apply the theme: light preset + custom brand color.
				ant.Apply(ant.Light(ant.WithPrimary(s.RGB(0x16, 0x77, 0xff))))

				// Spacing always comes from theme metrics, so density scales everything.
				t := ui.Current().Theme()
				col := ui.Column().Style(s.Gap(t.Space(3)), s.Padding(t.Space(6)))
				col.Children(func() {
					ant.Title("登录", ant.H2)
					ant.TextInput(name, ant.Placeholder("用户名"))
					ant.Checkbox(remember, "记住我")
					ant.Button("登录", ant.Primary(), ant.OnClick(func() {
						fmt.Println("登录：", name.Peek(), remember.Peek())
					}))
				})
			}),
		})
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

![Minimal example](docs/images/quickstart.png)

## Theming

```go
// Global: light + brand color + compact density.
ant.Apply(ant.Light(
	ant.WithPrimary(s.Hex("#1677ff")),
	ant.WithDensity(ant.Compact),
))

// Local: two themes side by side in one window.
left := ant.Sub(ant.Light())
right := ant.Sub(ant.Dark())
```

- Presets: `Light()`, `Dark()`, `HighContrast()`, and `WithDensity(Compact)` (spacing 4→3, radius 6→4, font size 14→13).
- `ant.SetLocale(...)` replaces all built-in strings.
- `WithFollowSystem()` opts into OS accent color, high contrast and text scaling (off by default so the antd palette stays faithful).
- **v2 note — runtime theme changes:** a v2 view runs once, so `ant.Apply` inside the view sets the starting theme. To switch light/dark, density, brand color or font size at runtime, call `ant.Apply(...)` from the event handler and rebuild the styled subtree (the Gallery increments a revision signal and rebuilds its root); see the migration ledger for the pattern.
- Full token → `ui.Theme` mapping: [docs/design/04](docs/design/04-theme-system.md); density spec: [docs/design/05](docs/design/05-compact-density.md).

## Design tokens

```bash
make tokens   # → tokens/{light,dark}-{standard,compact}.json + tokens.css
```

```css
:root, .ant-light-standard {
  --ant-color-primary: #1677ff;
  --ant-color-text: rgba(0, 0, 0, 0.88);
  --ant-border-radius: 6;
}
```

The export is field-for-field identical to the Go presets; CI fails if `tokens/` goes stale. Each release ships `mygo-ant-design-tokens-<version>.zip`, and the static docs site exposes the same files under `/tokens/`.

## Widget coverage

| Category | Controls | Examples |
| --- | --- | --- |
| General | Button, Typography (Title/Paragraph/Code), Divider, Link, Space/Flex/Grid | [button](samples/button), [typography](samples/typography), [divider](samples/divider), [layout](samples/layout) |
| Data entry | TextInput, TextArea, NumberInput, SearchInput, DateInput, TimeInput, Form, Autocomplete, ColorPicker, Mentions | [input](samples/input) |
| Selection | Checkbox, Radio, Switch, Slider, Rating, Segmented, Select, Combobox, Toggle | [selectdemo](samples/selectdemo) |
| Data display | Table, Tag, Badge, Avatar, Card, Empty, Result, Skeleton, Statistic, Descriptions, Timeline, List, Image, Meter, Masonry | [display](samples/display), [table](samples/table) |
| Feedback | Alert, Modal, Drawer, Message/Notify, Notification, Progress, Spinner, Tooltip, Popconfirm, Popover, Tour, Watermark | [feedback](samples/feedback) |
| Navigation | Breadcrumbs, Tabs, Dropdown, Pagination, Steps, Sidebar, Anchor | [nav](samples/nav) |
| Gap widgets | Tree, TreeSelect, Cascader, Upload, Transfer, Carousel, QRCode | [extrademo](samples/extrademo) |
| Scenario | Compact IDE layout (sidebar / tabs / code / status bar) | [ide](samples/ide) |

Per-widget status and known deviations: [docs/design/02](docs/design/02-widget-mapping.md) and [docs/design/03](docs/design/03-gap-widgets.md).

## Gallery, live demo and docs

The Gallery (`gallery/`) is a desktop app that renders every example live next to its source, with theme/density/size/font-size switches and side-by-side comparison.

| | |
| --- | --- |
| Live demo (wasm, v2) | <https://lishuangquan1987.github.io/mygo-antdesign/> — ~6.6 MB gzipped, deep links like `/#/Button` |
| v1 legacy demo (wasm) | <https://lishuangquan1987.github.io/mygo-antdesign/v1/> — frozen v1 archive (MyGo v0.11.1), rebuilt from the latest `v1.x.y` tag |
| Static widget docs | <https://lishuangquan1987.github.io/mygo-antdesign/controls/> (v2) / `/v1/controls/` (v1) — one indexable page per widget with screenshots and code |
| Run locally | `go run ./gallery` (or `make run`) |
| Prebuilt binaries | [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) — 5 platforms, `SHA256SUMS`, SLSA provenance |
| Package managers | `brew install lishuangquan1987/tap/mygo-ant-design-gallery` / `scoop bucket add mygo …` |

The wasm build excludes desktop-only (`native`) examples to keep the first load small (86 widget pages / 337 examples vs **105 / 361** on desktop); their screenshots and code stay available on the static docs site.

## Project layout

```
ant/           the only importable package: themed widgets, design tokens, gap widgets, icons
internal/
  …            shared metrics / style helpers, golden comparison, style checker, vendored qrcode
samples/       compilable example sources (go:embed fragments) + testdata/golden baselines
gallery/       the Gallery app (desktop entry, also built to wasm)
tools/         dev commands: genicons, tokens, pkgmeta, docsite, package, releasenotes, visualcheck
packaging/     Homebrew formula / Scoop manifest templates
tokens/        exported design tokens (JSON + CSS variables)
docs/          design docs, ADRs, tutorial, guides, articles, project meta
```

## Development

```bash
make run        # run the Gallery
make test       # go test -count=1 ./...
make check      # gofmt + vet + lint + test + style rules + token check
make lint       # golangci-lint (same config as CI)
make baselines  # regenerate screenshot baselines (baseline platform only)
make docsite    # build the static widget docs
make tokens     # regenerate tokens/ after theme changes
```

What CI enforces: `gofmt`, `go vet`, `golangci-lint`, `actionlint`, unit tests, `-race` on core packages, coverage (currently **92%** of `ant` + `internal`, counting the sample-rendering tests), the style rule checker (no raw colors/spacing in `ant/`), design-token freshness, a cross-platform visual job (Linux with Noto CJK + macOS, pixel tolerance), and cross-builds for Windows/macOS.

Screenshot baselines are generated on Windows and compared byte-exactly there; other platforms use a pixel-tolerance guard (`GOLDEN_TOLERANCE=1`, `GOLDEN_DIFF_DELTA` / `GOLDEN_DIFF_RATIO`). See [docs/design/07 §8](docs/design/07-samples-gallery.md).

## Versioning and stability

- **Version alignment:** **v1.x targets MyGo v0.11.1** (immediate-mode `ui` engine, module path without `/vN`; `release/v1` maintenance line) and **v2.x targets MyGo v1.x** (retained mode + signals, module path `.../v2`; `main` release line, currently `v2.0.0-rc.1` on MyGo `v1.0.0-beta.13`); both align visuals/interaction specs with **Ant Design v6.7.2** — see [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md) and [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md).
- **v1.x** (`release/v1`) has had its public API **frozen** since v1.0 and follows semantic versioning: additions only, no removals, no signature or behavior changes; deprecated symbols keep a `Deprecated:` note for at least two minor releases. **v2.x** is currently pre-release (`v2.0.0-rc.1`); signatures may still change before `v2.0.0`, and both lines' export surfaces are guarded by `api/ant.txt` + apidiff (`make api-check` in CI). The 0.x → 1.0 renames are in [docs/design/08](docs/design/08-migration.md) §6 (v1 archive); v2 migration is tracked in [docs/design/15](docs/design/15-v2-migration.md).
- Patch releases do not change public API. `internal/` is not covered by any compatibility promise.
- Archival decisions are recorded as ADRs in [docs/decisions](docs/decisions/).

## Contributing

Contributions are welcome. Start with a [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue), read [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md) (conventions, API rules, definition of done), and run `make check` before opening a PR. Please follow our [Code of Conduct](CODE_OF_CONDUCT.md); security reports go through [SECURITY.md](SECURITY.md).

## Documentation

| Document | Contents |
| --- | --- |
| [docs/design](docs/design/) | Design docs 01–15: feasibility, widget mapping, gap widgets, theming, density, plan, samples, antd parity, checklist, audit ledgers, API reviews, and [v2 migration](docs/design/15-v2-migration.md) (v1.0-era records such as 08 and 12–14 are marked as v1 archive) |
| [docs/guides/faq.md](docs/guides/faq.md) | Platform setup, fonts, Wayland, Gatekeeper, wasm requirements, state management |
| [docs/tutorial](docs/tutorial/01-getting-started.md) | Build a themed window from scratch, step by step (compiled in CI) |
| [docs/articles](docs/articles/ant-design-for-go.md) | “Why Go desktop apps need Ant Design” — long-form article |
| [docs/decisions](docs/decisions/) | ADRs |
| [CHANGELOG.md](CHANGELOG.md) | Release notes |

## Disclaimer

This is an independent, unofficial project. It is **not affiliated with, endorsed by, or sponsored by** Ant Design, Ant Group, or the MyGo maintainers. “Ant Design” is a trademark of Ant Group; the name is used here only to describe visual compatibility. Icon data derives from `@ant-design/icons` (MIT) — see [NOTICE.md](NOTICE.md).

## License

[MIT](LICENSE) © mygo-antdesign contributors
