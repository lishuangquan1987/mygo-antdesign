# mygo-antdesign

**Ant Design-style widgets for [MyGo](https://github.com/egoist/mygo) desktop apps.** Pure Go, no cgo, aligned with **Ant Design v6.7.2**: design tokens, runtime theming, 144 control constructors, 105 documented control pages, and 361 runnable examples.

[![CI](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml/badge.svg)](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/lishuangquan1987/mygo-antdesign?display_name=tag&logo=go)](https://github.com/lishuangquan1987/mygo-antdesign/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/lishuangquan1987/mygo-antdesign/v2/ant.svg)](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant)
[![Go Report Card](https://goreportcard.com/badge/github.com/lishuangquan1987/mygo-antdesign)](https://goreportcard.com/report/github.com/lishuangquan1987/mygo-antdesign)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**English** · [中文说明](README.zh-CN.md) · [Live demo (v2)](https://lishuangquan1987.github.io/mygo-antdesign/) · [v1 legacy demo](https://lishuangquan1987.github.io/mygo-antdesign/v1/) · [Widget docs](https://lishuangquan1987.github.io/mygo-antdesign/controls/) · [FAQ](docs/guides/faq.md) · [Discussions](https://github.com/lishuangquan1987/mygo-antdesign/discussions)

## v1.x or v2.x?

Two parallel lines from one code base, matching the two MyGo generations. Pick the line that matches your MyGo version — they are separate Go modules and **cannot be mixed in one binary**.

| | v1.x | v2.x |
| --- | --- | --- |
| Status | **Frozen legacy maintenance** (latest `v1.0.2`; fixes via tag-only `v1.x.y` tags) | **Active release line** (`v2.0.0-rc.2` pre-release; final `v2.0.0` after MyGo 1.0 GA) |
| Go import | `github.com/lishuangquan1987/mygo-antdesign/ant` | `github.com/lishuangquan1987/mygo-antdesign/v2/ant` |
| MyGo requirement | `github.com/egoist/mygo v0.11.1` | `github.com/egoist/mygo v1.x` (currently `v1.0.0-beta.14`) |
| Programming model | Immediate mode: the view `func(c *ui.Context)` runs every frame; state is `*T` pointers + `ui.Local` | Retained mode + signals: the view `func()` runs once; state is `*ui.Signal[T]` / `ui.Set[K]` |
| Typical call | `ant.Apply(c, ant.Light())`, `ant.Button(c, "Save", ...)`, `ant.TextInput(c, &name)` | `ant.Apply(ant.Light())`, `ant.Button("Save", ...)`, `ant.TextInput(name)` |
| Where to read | `release/v1` branch README & CHANGELOG; `/v1/` demo and `/v1/controls/` docs | This README, [tutorial](docs/tutorial/01-getting-started.md), [v2 migration](docs/design/15-v2-migration.md); `/` demo and `/controls/` docs |

- Go module paths follow semantic import versioning: v1 has no suffix, v2 carries `/v2` (`.../v1/ant` is invalid). Both lines align with **Ant Design v6.7.2**; decisions are in [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md) and [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md).
- Only **v2.x** receives GitHub Releases, prebuilt binaries, Pages updates and Homebrew/Scoop packages. v1 bug fixes are delivered as git tags only; maintainer steps are in [docs/design/15 §3.4](docs/design/15-v2-migration.md).

## Quick start

### v2.x — MyGo v1.x (recommended for new projects)

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.2
```

Requires **Go 1.27.5+** and **MyGo v1.x** (currently `v1.0.0-beta.14`; bump to `v1.0.0` when released), plus a desktop session. A v2 view runs **once**: create signals with `ui.NewSignal` / `ui.NewSet`, pass them to widgets, and use `ui.Show` / `ui.For` / `ui.Dynamic` for signal-dependent content. `ant.Apply(...)` sets the theme; to switch themes at runtime, call `ant.Apply(...)` again and rebuild the styled subtree (see [docs/design/15](docs/design/15-v2-migration.md)).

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
				// ui.Untrack: one-shot read on purpose — the view is built once (v2).
				t := ui.Untrack(ui.Current().Theme)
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

### v1.x — MyGo v0.11.1 (legacy projects)

```bash
go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2
```

Your app keeps `github.com/egoist/mygo v0.11.1`. The view runs on every frame, widgets take `c *ui.Context` first, and state is plain variables bound by pointer; the full v1 API is documented in the `release/v1` branch README and CHANGELOG.

```go
package main

import (
	"fmt"
	"log"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)

func main() {
	name := ""
	remember := false

	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "Hello mygo-antdesign (v1.x)",
			Content: ui.View(func(c *ui.Context) {
				ant.Apply(c, ant.Light(ant.WithPrimary(ui.RGB(0x16, 0x77, 0xff))))

				t := c.Theme()
				col := ui.Column(c).Gap(t.Space(3)).Padding(t.Space(6))
				col.Children(func() {
					ant.Title(c, "登录", ant.H2)
					ant.TextInput(c, &name, ant.Placeholder("用户名"))
					ant.Checkbox(c, &remember, "记住我")
					ant.Button(c, "登录", ant.Primary(), ant.OnClick(func() {
						fmt.Println("登录：", name, remember)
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

## Highlights

- **One import.** All widgets, theming, gap widgets and icons live in the single `ant` package.
- **Ant Design v6.7.2 parity.** Sizes, colors and interaction states follow antd v6.7.2; per-control status is tracked in the [parity audit](docs/design/11-antd-audit.md).
- **Token-driven.** Colors, radii, spacing and type scale come from one design-token source; `go run ./internal/check` rejects raw colors and spacing in `ant/`.
- **Runtime theming.** Light/dark, brand color and standard/compact density; `ant.Sub` themes a subtree.
- **144 control constructors** covering MyGo's `package ui` surface plus antd-only widgets.
- **105 widget pages** with **361 runnable examples** — real compilable code extracted with `go:embed` and rendered live in the Gallery.
- **Pixel regression in CI.** 4 Gallery baselines + **1444 per-sample screenshot baselines** (light/dark × standard/compact).
- **Pure Go, zero third-party runtime deps.** No cgo; cross-compiles to Windows, macOS and Linux (amd64/arm64).
- **i18n built in.** `ant.SetLocale` replaces every built-in string.

## Screenshots

![Gallery overview: sidebar with every control page, theme toolbar, control cards grouped by category](docs/images/home.png)

*The 105-page Gallery: sidebar, theme/density/size toolbar, and antd-style cards with a `MyGo` badge for controls antd does not ship.*

![Gallery control page (Button): sidebar, live preview and syntax-highlighted example code](docs/images/gallery.png)

*A control page: live preview next to its exact source (`ui/editor` highlighting, one-click copy), plus light/dark and density compare modes.*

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

- Presets: `Light()`, `Dark()`, `HighContrast()`, plus `WithDensity(Compact)` and `WithFollowSystem()`.
- `ant.SetLocale(...)` replaces all built-in strings.
- **v2 runtime theme changes:** a v2 view runs once, so `ant.Apply` inside the view sets the starting theme. To switch at runtime, call `ant.Apply(...)` from a handler and rebuild the styled subtree (see [docs/design/15](docs/design/15-v2-migration.md)).
- Token mapping: [docs/design/04](docs/design/04-theme-system.md); density spec: [docs/design/05](docs/design/05-compact-density.md). Design tokens also export to JSON/CSS via `make tokens`.

## Widget coverage

| Category | Controls | Examples |
| --- | --- | --- |
| General | Button, Typography, Divider, Link, Space/Flex/Grid | [button](samples/button), [typography](samples/typography), [divider](samples/divider), [layout](samples/layout) |
| Data entry | TextInput, TextArea, NumberInput, SearchInput, DateInput, TimeInput, Form, Autocomplete, ColorPicker, Mentions | [input](samples/input) |
| Selection | Checkbox, Radio, Switch, Slider, Rating, Segmented, Select, Combobox, Toggle | [selectdemo](samples/selectdemo) |
| Data display | Table, Tag, Badge, Avatar, Card, Empty, Result, Skeleton, Statistic, Descriptions, Timeline, List, Image, Meter, Masonry | [display](samples/display), [table](samples/table) |
| Feedback | Alert, Modal, Drawer, Message/Notify, Notification, Progress, Spinner, Tooltip, Popconfirm, Popover, Tour, Watermark | [feedback](samples/feedback) |
| Navigation | Breadcrumbs, Tabs, Dropdown, Pagination, Steps, Sidebar, Anchor | [nav](samples/nav) |
| Gap widgets | Tree, TreeSelect, Cascader, Upload, Transfer, Carousel, QRCode | [extrademo](samples/extrademo) |
| Scenario | Compact IDE layout (sidebar / tabs / code / status bar) | [ide](samples/ide) |

Per-widget status: [docs/design/02](docs/design/02-widget-mapping.md) and [docs/design/03](docs/design/03-gap-widgets.md).

## Mobile (ant-mobile)

The v2 main line ships a separate mobile widget package ant-mobile/ (Go package antmobile) providing **Ant Design Mobile v5.43.0**-styled widgets for MyGo native UI: it coexists with the desktop ant package without depending on it, is designed for 375–390px phone widths at a 13px base font, and ships light / dark themes (no compact density).

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile
```

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

type app struct{}

func main() {
	g := &app{}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "Demo",
			Width:   390,
			Height:  844,
			Content: ui.View(g.View),
		})
	})
	mygo.App.Run()
}

func (a *app) View() {
	// Apply needs the window context: call it on the first line of the root
	// view build (it also installs the Toast viewport).
	antmobile.Apply(antmobile.Light())
	antmobile.NavBar("Orders", antmobile.NavBarBack(true))
}

```

- Covers the 83 default exports of antd-mobile v5.43.0 plus icons (151 antd-mobile-icons constants), guarded by ant-mobile/inventory_test.go.
- Light / dark screenshot baselines: 8 scenes x 2 combos (ant-mobile/golden_test.go, samples/testdata/golden/mobile/).
- Export API baseline api/ant-mobile.txt (apidiff-guarded).
- Local preview: go run ./gallery-mobile (a 390x844 phone-viewport sample browser).
- App-level validation demo: `go run ./habit-mobile` — a small habit check-in app (six built-in themes, timed reminders, day/month/year line charts, calendar marked with each day's check-ins; see [habit-mobile/README.md](habit-mobile/README.md)).
- Design spec, API conventions and the implementation ledger live in [docs/design/16-mobile.md](docs/design/16-mobile.md). Desktop ant and mobile antmobile must not be mixed (they are mutually isolated by design).
## Gallery, live demo and packages

| | |
| --- | --- |
| Live demo (v2, wasm) | <https://lishuangquan1987.github.io/mygo-antdesign/> — deep links like `/#/Button` |
| v1 legacy demo (wasm) | <https://lishuangquan1987.github.io/mygo-antdesign/v1/> — frozen v1 archive |
| Static widget docs | `/controls/` (v2) and `/v1/controls/` (v1) — one page per widget with screenshots and code |
| Run locally | `go run ./gallery` or `make run` |
| Binaries & packages | [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) (5 platforms), Homebrew tap and Scoop bucket |

The wasm build excludes desktop-only (`native`) examples: 86 widget pages / 337 examples vs **105 / 361** on desktop; their screenshots and code remain on the static docs site.

## Project layout

```
ant/           the only importable package: widgets, tokens, gap widgets, icons
internal/      shared metrics, golden comparison, style checker, vendored qrcode
samples/       compilable example sources (go:embed) + golden baselines
gallery/       Gallery app (desktop entry, also built to wasm)
tools/         genicons, tokens, pkgmeta, docsite, package, releasenotes, visualcheck
tokens/        exported design tokens (JSON + CSS variables)
docs/          design docs, ADRs, tutorial, guides, articles, project meta
```

## Development

```bash
make run        # run the Gallery
make test       # go test -count=1 ./...
make check      # gofmt + vet + lint + test + style rules + token check
make baselines  # regenerate screenshot baselines (baseline platform only)
make docsite    # build the static widget docs
```

What CI enforces: `gofmt`, `go vet`, `golangci-lint`, unit tests, `-race` on core packages, coverage, the style-rule checker, token freshness, and cross-platform visual checks (byte-exact on Windows, pixel tolerance on Linux/macOS). See [docs/design/07 §8](docs/design/07-samples-gallery.md).

## Versioning and stability

- **v1.x** (`release/v1`) is API-frozen since v1.0: additions only, no signature or behavior changes; deprecated symbols keep a `Deprecated:` note for at least two minor releases.
- **v2.x** is currently pre-release (`v2.0.0-rc.2`); signatures may still change before `v2.0.0`. Both lines' export surfaces are guarded by `api/ant.txt` + apidiff (`make api-check`).
- Patch releases do not change public API; `internal/` is not covered by any compatibility promise. Archival decisions are recorded in [docs/decisions](docs/decisions/).

## Documentation

### v2.x (current)

| Document | Contents |
| --- | --- |
| [README](README.md) | This file: v1/v2 overview, quick starts, theming, coverage |
| [Tutorial](docs/tutorial/01-getting-started.md) | Build a themed window step by step (compiled in CI) |
| [FAQ](docs/guides/faq.md) | Platform setup, fonts, Wayland, Gatekeeper, wasm, state management |
| [v2 migration](docs/design/15-v2-migration.md) | MyGo 1.x retained-mode + signal migration ledger and conventions |
| [Widget mapping](docs/design/02-widget-mapping.md) / [Gap widgets](docs/design/03-gap-widgets.md) | Per-control mapping, coverage audit and known gaps |
| [Theme](docs/design/04-theme-system.md) / [Density](docs/design/05-compact-density.md) | Token → `ui.Theme` mapping; standard/compact specs |
| [Samples & Gallery](docs/design/07-samples-gallery.md) | Demo structure, screenshot regression, how to add examples |
| [Article](docs/articles/ant-design-for-go.md) | “Why Go desktop apps need Ant Design” |
| [API reference](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant) | pkg.go.dev for the v2 package |
| [Static widget docs](https://lishuangquan1987.github.io/mygo-antdesign/controls/) | One searchable page per widget with screenshots and code |

### v1.x (legacy, archived)

| Document | Contents |
| --- | --- |
| `release/v1` README & CHANGELOG | Full v1.x API reference, usage and release notes |
| [Migration guide (v1 archive)](docs/design/08-migration.md) | v1 migration from native MyGo widgets and 0.x → 1.0 renames |
| [API reviews 12–14](docs/design/12-api-usability-1.0.md) | v1.0 API usability, alignment and final review records ([13](docs/design/13-api-audit-mygo-alignment.md), [14](docs/design/14-api-review-1.0.md)) |
| [API reference](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/ant) | pkg.go.dev for the v1 package |
| [Static widget docs (v1)](https://lishuangquan1987.github.io/mygo-antdesign/v1/controls/) | Frozen v1 widget pages and demo |

Shared project docs: [docs/decisions](docs/decisions/) (ADRs), [CHANGELOG.md](CHANGELOG.md), [CONTRIBUTING.md](CONTRIBUTING.md), [AGENTS.md](AGENTS.md).

## Contributing

Contributions are welcome. Start with a [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue), read [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md), and run `make check` before opening a PR. Follow our [Code of Conduct](CODE_OF_CONDUCT.md); security reports go through [SECURITY.md](SECURITY.md).

## Disclaimer

This is an independent, unofficial project. It is **not affiliated with, endorsed by, or sponsored by** Ant Design, Ant Group, or the MyGo maintainers. “Ant Design” is a trademark of Ant Group; the name is used only to describe visual compatibility. Icon data derives from `@ant-design/icons` (MIT) — see [NOTICE.md](NOTICE.md).

## License

[MIT](LICENSE) © mygo-antdesign contributors
