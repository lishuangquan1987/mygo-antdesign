# mygo-antdesign

[![CI](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml/badge.svg)](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/lishuangquan1987/mygo-antdesign?display_name=tag&logo=go)](https://github.com/lishuangquan1987/mygo-antdesign/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/lishuangquan1987/mygo-antdesign/v2/ant.svg)](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[中文说明](README.zh-CN.md) · **English**

## Overview

**mygo-antdesign** is an Ant Design-style widget library for [MyGo](https://github.com/egoist/mygo)'s native UI (`package ui`). Pure Go, no cgo; all widgets, themes, icons, and extra antd-only widgets live in a single package.

- **v2 line (`main`)**: Go **1.27.3+** (pinned floor, do not bump), MyGo **v1.0.0-beta.14** (retained mode + signals), aligned with **Ant Design v6.7.2** (desktop `ant`) and **Ant Design Mobile v5.43.0** (`ant-mobile`).
- **v1 line (`release/v1`)**: Go **1.27.3+**, MyGo **v0.11.1** (immediate mode), frozen legacy maintenance for existing projects.

On desktop, `ant` ships **147 control constructors** and **105 widget pages** covering all **105 documented control pages**, with **389 runnable examples** and CI-guarded **1556 per-sample screenshot baselines**. Web/WASM builds exclude desktop-only native examples (86 pages / 356 examples).

## Versions and live demos

| | v1 | v2/ant | v2/ant-mobile |
| --- | --- | --- | --- |
| What it is | Desktop widgets, legacy line | Desktop widgets, active main line | Mobile widgets (package `antmobile`), v2-only |
| Status / branch | Frozen maintenance (`release/v1`, latest `v1.0.2`) | Active development (`main`, latest tag `v2.0.0-rc.2`) | Active development (`main`, not yet in `v2.0.0-rc.2`) |
| Go import | `github.com/lishuangquan1987/mygo-antdesign/ant` | `github.com/lishuangquan1987/mygo-antdesign/v2/ant` | `github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile` |
| Go / MyGo | Go 1.27.3+ / MyGo `v0.11.1` | Go 1.27.3+ / MyGo `v1.0.0-beta.14` | Go 1.27.3+ / MyGo `v1.0.0-beta.14` |
| Design spec | Ant Design v6.7.2 | Ant Design v6.7.2 | Ant Design Mobile v5.43.0 |
| Live demo | [v1 online demo](https://lishuangquan1987.github.io/mygo-antdesign/v1/) | [v2 online demo](https://lishuangquan1987.github.io/mygo-antdesign/) (deep links like `/#/Button`) | Not deployed to GitHub Pages yet; run locally (see below). Upstream reference: [mobile.ant.design](https://mobile.ant.design) |
| Widget docs | [v1 static docs](https://lishuangquan1987.github.io/mygo-antdesign/v1/controls/) · [pkg.go.dev](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/ant) | [v2 static docs](https://lishuangquan1987.github.io/mygo-antdesign/controls/) · [pkg.go.dev](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant) | [Design & API conventions](docs/design/16-mobile.md) · [pkg.go.dev](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile) |

Notes:

- Go semantic import versioning: v1 has no `/v1` suffix, v2 carries `/v2`. They are separate Go modules and **cannot be mixed in one binary**.
- `ant` (desktop) and `antmobile` (mobile) are mutually isolated by design: `antmobile` does not import `ant`, and their themes/widgets must not be mixed in one view. Both share the same `/v2` Go module and MyGo version.

## Quick start

### v1 — MyGo v0.11.1 (legacy projects)

```bash
go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2
```

Keep `github.com/egoist/mygo v0.11.1` in your app. Views take `c *ui.Context` and run every frame; state is bound by pointer.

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

Full v1 API reference and changelog live on the [`release/v1` branch](https://github.com/lishuangquan1987/mygo-antdesign/tree/release/v1).

### v2/ant — desktop (recommended for new projects)

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.2
```

A v2 view `func()` runs **once**: bind state with `*ui.Signal[T]` / `*ui.Set[K]` and wrap signal-dependent content in `ui.Show` / `ui.For` / `ui.Dynamic`.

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

Run the local desktop Gallery: `go run ./gallery` (or `make run`). Prebuilt Gallery binaries for 5 platforms are on [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases).

### v2/ant-mobile — mobile (`antmobile`)

`ant-mobile` is merged on `main` but not yet tagged in `v2.0.0-rc.2`; install from `@main` until the next v2 tag is released:

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile@main
```

Designed for 375–390px phone widths, 13px base font, light/dark themes (no compact density). Call `antmobile.Apply` as the first line of the root view build (it also installs the Toast/Dialog hosts).

```go
package main

import (
	"log"

	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
)

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:  "Hello ant-mobile",
			Width:  390,
			Height: 844,
			Content: ui.View(func() {
				antmobile.Apply(antmobile.Light())
				ui.Column().Style(s.AlignSelf(s.Stretch)).Children(func() {
					antmobile.NavBar("订单", antmobile.NavBarBack(true))
					antmobile.List([]antmobile.ListItem{
						{Title: "订单 001", Extra: "已完成", Arrow: true},
						{Title: "订单 002", Extra: "配送中", Arrow: true},
					}, antmobile.ListCard(true))
					antmobile.Button("确认收货",
						antmobile.ButtonColor(antmobile.ColorPrimary),
						antmobile.ButtonBlock())
				})
			}),
		})
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
```

Local previews (no hosted online demo yet):

- `go run ./gallery-mobile` — 390×844 phone-viewport widget browser.
- `go run ./habit-mobile` — full habit-tracker demo app (see [habit-mobile/README.md](habit-mobile/README.md)).

Covers the 83 default exports of antd-mobile v5.43.0 plus 151 icon constants. Build for mobile/web with MyGo's CLI (e.g. `mygo build -platform web`); Android requires NDK/cgo and iOS requires macOS + Xcode.

## Other

### Theming

```go
// Global: light + brand color + compact density (v2).
ant.Apply(ant.Light(
	ant.WithPrimary(s.Hex("#1677ff")),
	ant.WithDensity(ant.Compact),
))

// Local: theme a subtree with ant.Sub(...).Children(func() { ... }).
```

Presets: `Light()`, `Dark()`, `HighContrast()`, `WithDensity(Compact)`, `WithFollowSystem()`, and `ant.SetLocale(...)` for i18n. Because v2 views run once, switching theme at runtime requires calling `ant.Apply(...)` again and rebuilding the styled subtree (see [v2 migration](docs/design/15-v2-migration.md)).

### Screenshots

![Gallery overview](docs/images/home.png)

![Gallery control page](docs/images/gallery.png)

### Development

```bash
make run        # run the Gallery (go run ./gallery)
make test       # go test -count=1 ./...
make check      # gofmt + vet + lint + test + style rules + token check
```

### Documentation

- [Tutorial](docs/tutorial/01-getting-started.md) · [FAQ](docs/guides/faq.md) · [CHANGELOG](CHANGELOG.md)
- [v2 migration guide](docs/design/15-v2-migration.md) · [Mobile spec](docs/design/16-mobile.md) · [Theme tokens](docs/design/04-theme-system.md)
- [Decisions (ADRs)](docs/decisions/) · [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases)

### Stability, contributing and license

- **v1.x** public API is frozen (additions only). **v2.x** is pre-release (`v2.0.0-rc.2`) and signatures may still change before `v2.0.0`; both are guarded by apidiff baselines in CI.
- Contributions: see [CONTRIBUTING.md](CONTRIBUTING.md) and [AGENTS.md](AGENTS.md). This is an independent, unofficial project — not affiliated with Ant Group or the MyGo maintainers. Icon data derives from `@ant-design/icons` (MIT, see [NOTICE.md](NOTICE.md)).
- License: [MIT](LICENSE) © mygo-antdesign contributors.
