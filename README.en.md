# mygo-antdesign

[English] | **[中文](README.md)** · [Live demo](https://lishuangquan1987.github.io/mygo-antdesign/) · [Component docs](https://lishuangquan1987.github.io/mygo-antdesign/controls/)

[![CI](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml/badge.svg)](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml)
[![GitHub Release](https://img.shields.io/github/v/release/lishuangquan1987/mygo-antdesign?display_name=tag&logo=go)](https://github.com/lishuangquan1987/mygo-antdesign/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/lishuangquan1987/mygo-antdesign.svg)](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign)
[![Go Report Card](https://goreportcard.com/badge/github.com/lishuangquan1987/mygo-antdesign)](https://goreportcard.com/report/github.com/lishuangquan1987/mygo-antdesign)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

> An [Ant Design](https://ant.design)-styled widget library for [MyGo](https://github.com/egoist/mygo)'s native UI (`package ui`): antd visuals, interaction and design tokens on top of MyGo's `Theme` / `Base`, plus the widgets antd has that MyGo lacks.

MyGo is a pure-Go, cgo-free desktop UI framework (immediate mode, `view = f(state)`). This library is the "look & feel" layer on top of it: one token set drives every widget, with **runtime** switching of light/dark, brand color and standard/compact density. Every widget ships with a **runnable example**, **unit tests** and **screenshot baselines**; the Gallery app shows them all.

![Gallery: sidebar + live preview + real code + theme switch](docs/images/gallery.png)

*Gallery: one page per widget (99 pages), live preview, copyable real code (`ui/editor` highlighting), light/dark, density, size and brand color switching with side-by-side compare.*

## Highlights

- **Ant Design fidelity**: colors, radii, spacing, font sizes, focus rings and disabled states all come from tokens — no scattered hard-coded values (enforced by a static check in CI).
- **157 widget constructors**: `widgets/` (package `ant`) 150 + `extra/` 7 complex gap widgets (Tree, TreeSelect, Cascader, Upload, Transfer, Carousel, QRCode).
- **Full MyGo `ui` coverage**: all 111 constructors audited and mapped; see [docs/02 §9](docs/02-widget-mapping.md).
- **Dual density**: standard (antd default) and compact (`Spacing` 4→3, `Radius` 6→4, `FontSize` 14→13), switchable at runtime.
- **Runtime theming**: `theme.Apply` globally, `theme.Sub` per subtree; popups, menus and tooltips follow automatically.
- **i18n**: `ant.SetLocale` replaces every default string; Simplified Chinese by default.
- **Examples are the deliverable**: 99 widget pages / 291 code fragments extracted from real source via `go:embed`.
- **Visual regression**: 3 Gallery-level + 1132 per-example screenshot baselines (light/dark × standard/compact) compared byte-for-byte in CI.
- **Pure Go, zero third-party dependencies**: cross-compile to Windows / macOS / Linux (amd64, arm64); QR code generation is vendored under `internal/qrcode` (MIT).

## Live demo & docs

- **Live demo (wasm)**: <https://lishuangquan1987.github.io/mygo-antdesign/> — interactive, ~5.3 MB gzipped on first load (desktop-only native demos excluded), deep links like `/#/Button`.
- **Static component docs**: <https://lishuangquan1987.github.io/mygo-antdesign/controls/> — one page per widget with code and screenshots (search-engine friendly).

Both are rebuilt and deployed from the same tag as the installers whenever a Release is published or the Release workflow is triggered manually.

## Install

One import is enough — widgets, theming, gap widgets and icons all live in `ant`:

```bash
go get github.com/lishuangquan1987/mygo-antdesign/ant@latest
```

```go
import (
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/ant"
)
```

| What | Example |
| --- | --- |
| Theming | `ant.Apply(c, ant.Dark())`, `ant.Light(ant.WithDensity(ant.Compact))`, `ant.Sub(c, ant.Dark())` |
| Widgets | `ant.Button(c, "Save", ant.Primary())`, `ant.Table(c, cols, rows)` |
| Gap widgets | `ant.Tree(c, nodes, ant.TreeDefaultExpand())`, `ant.Upload(c, ant.UploadMultiple(true))` |
| Icons | `ant.Icon(c, ant.Close, ant.Space(2.5), ant.WithColor(t.TextMuted))` |

> The four source packages (`widgets` / `theme` / `extra` / `icon`) remain importable; the facade only aliases or forwards their exported symbols, so both styles mix freely. Icon constants that clash with a widget name are prefixed (`ant.IconCalendar`, `ant.IconUpload`), and `widgets.Icon` (which takes `*ui.SVG`) is exposed as `ant.SVGIcon`.
> Requires Go 1.27.3+ (floor set by the MyGo dependency). Pin a tag (`@v0.6.0`) for reproducible builds; see [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases).

## Quick start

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
			Title: "Hello mygo-antdesign",
			Content: ui.View(func(c *ui.Context) {
				// One line to apply the theme: light preset + custom brand color.
				ant.Apply(c, ant.Light(ant.WithPrimary(ui.RGB(0x16, 0x77, 0xff))))

				// Spacing always comes from theme metrics, so density switching scales everything.
				t := c.Theme()
				col := ui.Column(c).Gap(t.Space(3)).Padding(t.Space(6))
				col.Children(func() {
					ant.Title(c, "Sign in", ant.H2)
					ant.Input(c, &name, ant.PlaceholderText("Username"))
					ant.Checkbox(c, &remember, "Remember me")
					ant.Button(c, "Sign in", ant.Primary(), ant.OnClick(func() {
						fmt.Println("sign in:", name, remember)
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

Run the Gallery locally: `go run ./gallery` (needs a desktop session; Linux requires X11 or Wayland). Or install it directly: `go install github.com/lishuangquan1987/mygo-antdesign/gallery@latest`. Prebuilt packages for 5 platforms are attached to every Release (`SHA256SUMS` included).

## Widget coverage

| Category | Widgets (selection) |
| --- | --- |
| General | Button, Typography (Title/Paragraph/Code), Divider, Space/Flex/Grid, Splitter, FloatButton |
| Data entry | Input, TextArea, NumberInput, SearchField, DatePicker, TimePicker, Form (rules), AutoComplete, ColorPicker, Mentions, Upload, Transfer, Cascader, TreeSelect |
| Selection | Checkbox, Radio, Switch, Slider, Rate, Segmented, Select (multi/search), Combobox |
| Display | Table (sort/pagination/virtual/selection/summary), Tag, Badge, Avatar, Card, Empty, Result, Skeleton, Statistic, Descriptions, Timeline, List, Tree, Carousel, QRCode |
| Feedback | Alert, Modal, Drawer, Message, Notification, Progress, Spin, Tooltip, Popconfirm, Popover, Tour, Watermark |
| Navigation | Breadcrumb, Tabs, Dropdown, Pagination, Steps, Sidebar, Anchor |
| Scene | Compact IDE layout (sidebar / tabs / code area / status bar) |

Full mapping: [docs/02 widget mapping](docs/02-widget-mapping.md), [docs/03 gap widgets](docs/03-gap-widgets.md), [docs/10 checklist](docs/10-checklist.md).

## Theming

```go
// Global: light + brand color + compact density
theme.Apply(c, theme.Light(
	theme.WithPrimary(ui.Hex("#1677ff")),
	theme.WithDensity(theme.Compact),
))

// Local: show light and dark side by side in one window
left := theme.Sub(c, theme.Light())
right := theme.Sub(c, theme.Dark())
```

Token → `ui.Theme` mapping: [docs/04](docs/04-theme-system.md). Density spec: [docs/05](docs/05-compact-density.md). Hard-coded colors or spacing inside `widgets/` / `extra/` fail CI (`go run ./internal/check`).

## Development

```bash
go run ./gallery          # run the Gallery (same as `make run`)
make check                # gofmt + vet + golangci-lint + tests + style check
make baselines            # regenerate screenshot baselines (Windows is the baseline platform)
go run ./scripts/docsite -out gallery/dist/web   # generate static component docs
```

Screenshot baselines are compared byte-for-byte only on the baseline platform (Windows; see `samples/golden/controls/manifest.json`). On other platforms tests only assert that widgets render. See [docs/07 §8](docs/07-samples-gallery.md).

## Project layout

```
ant/        single entry package (generated): widgets + theme + extra + icon
theme/      token definitions, light/dark presets, AntToken → ui.Theme bridge
widgets/    antd-styled widgets (package ant)
extra/      complex gap widgets: Tree, TreeSelect, Cascader, Upload, Transfer, Carousel, QRCode
icon/       44 antd outlined icons as SVG constants + renderer
samples/    runnable example sources (fragments extracted with go:embed) + golden screenshots
gallery/    the Gallery app (local entry point, also built to wasm for the live demo)
internal/   shared metrics, state mapping, vendored qrcode, style checker
scripts/    genfacade, genicons, tokens, pkgmeta, docsite (static docs), package (release packaging)
docs/       design docs, ADRs, FAQ, tutorial, screenshots
```

## Documentation

| Doc | Contents |
| --- | --- |
| [Tutorial](docs/tutorial/01-getting-started.md) | Zero to a themed app with forms and tables (code blocks are compiled in CI) |
| [FAQ](docs/faq.md) | Platform deps, fonts, Wayland, Gatekeeper, wasm browser support, state management |
| [01 Feasibility](docs/01-feasibility.md) | Technical fit, architecture, effort and risks |
| [02 Widget mapping](docs/02-widget-mapping.md) | MyGo native widgets → antd skin, item by item |
| [03 Gap widgets](docs/03-gap-widgets.md) | Widgets antd has that MyGo lacks |
| [04 Theme system](docs/04-theme-system.md) | Token mapping, runtime switching, global/sub themes |
| [05 Compact density](docs/05-compact-density.md) | Standard vs compact numbers |
| [06 Development plan](docs/06-development-plan.md) | WBS, milestones, definition of done |
| [07 Samples & Gallery](docs/07-samples-gallery.md) | Example structure, screenshot regression, how to add examples |
| [08 Migration guide](docs/08-migration.md) | Moving from MyGo native widgets |
| [09 antd parity](docs/09-antd-parity.md) | Per-widget audit against antd v5 |
| [10 Checklist](docs/10-checklist.md) | Tick-list of all widgets |
| [CHANGELOG](CHANGELOG.md) | Release history |

Docs are written in Chinese first; the code, examples and API comments are the shared source of truth.

## Releases & stability

- [Semantic versioning](https://semver.org/). The latest tag is shown on the badge above; docs never hard-code a version.
- Publishing a Release (or triggering the Release workflow manually with a tag) builds installers for 5 platforms **and** redeploys the live demo and static docs from the same tag. Every Release carries `SHA256SUMS`.
- **0.x**: public APIs of `theme`, `widgets` and `extra` may change before 1.0; every breaking change is listed under "变更" in the CHANGELOG with migration notes. Patch releases only fix bugs. `internal/` has no compatibility promise.

## Contributing

Pull requests are welcome — see [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue) for starters, read [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md) for the API conventions and the "style iron rules", and follow our [Code of Conduct](CODE_OF_CONDUCT.md). New widgets need implementation + example + unit test + screenshot baseline. Commit messages follow Conventional Commits (`feat(widgets): ...`, `fix(theme): ...`); Chinese or English are both fine.

## Disclaimer

This is an independent, community-driven project. It is not affiliated with or endorsed by the Ant Design team, Ant Group, or the MyGo authors. "Ant Design" is used only to describe the visual specification the widgets follow. Icons come from `@ant-design/icons` (MIT); see [NOTICE.md](NOTICE.md).

## License

[MIT](LICENSE) © 2026 lishuangquan1987
