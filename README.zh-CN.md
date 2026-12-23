# mygo-antdesign（中文说明）

[![CI](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml/badge.svg)](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/lishuangquan1987/mygo-antdesign?display_name=tag&logo=go)](https://github.com/lishuangquan1987/mygo-antdesign/releases)
[![Go Reference](https://pkg.go.dev/badge/github.com/lishuangquan1987/mygo-antdesign/v2/ant.svg)](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

**中文说明** · [English](README.md)

## 项目简介

**mygo-antdesign** 是面向 [MyGo](https://github.com/egoist/mygo) 原生 UI（`package ui`）的 Ant Design 风格控件库：纯 Go、无 cgo，控件、主题、图标与 antd 独有缺口控件都集中在同一个包里。

- **v2 主线（`main`）**：Go **1.27.3+**（固定下限，不升级）、MyGo **v1.0.0-beta.14**（保留模式 + 信号），桌面 `ant` 对齐 **Ant Design v6.7.2**，移动端 `ant-mobile` 对齐 **Ant Design Mobile v5.43.0**。
- **v1 旧线（`release/v1`）**：Go **1.27.3+**、MyGo **v0.11.1**（即时模式），API 已冻结，仅维护旧项目。

桌面 `ant` 提供 **144 个控件构造函数**、**105 个控件页** 与 **361 个片段聚合**（示例均为可编译源码），并由 **1444 张逐示例截图基线**做视觉回归。Web/WASM 构建自动排除仅桌面可用的 native 示例（86 页 / 337 片段）。

## 版本与在线体验

| | v1 | v2/ant | v2/ant-mobile |
| --- | --- | --- | --- |
| 定位 | 桌面控件旧版维护线 | 桌面控件当前主线 | 移动端控件（Go 包名 `antmobile`），仅属于 v2 |
| 状态 / 分支 | 冻结维护（`release/v1`，最新 `v1.0.2`） | 活跃开发（`main`，最新 tag `v2.0.0-rc.2`） | 活跃开发（`main`，尚未包含在 `v2.0.0-rc.2` tag 中） |
| Go 导入路径 | `github.com/lishuangquan1987/mygo-antdesign/ant` | `github.com/lishuangquan1987/mygo-antdesign/v2/ant` | `github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile` |
| Go / MyGo 版本 | Go 1.27.3+ / MyGo `v0.11.1` | Go 1.27.3+ / MyGo `v1.0.0-beta.14` | Go 1.27.3+ / MyGo `v1.0.0-beta.14` |
| 设计规范 | Ant Design v6.7.2 | Ant Design v6.7.2 | Ant Design Mobile v5.43.0 |
| 在线体验 / 网址 | [v1 在线预览](https://lishuangquan1987.github.io/mygo-antdesign/v1/) | [v2 在线预览](https://lishuangquan1987.github.io/mygo-antdesign/)（支持 `/#/Button` 深链） | 暂未部署线上 WASM 预览，请本地运行（见下文）；上游规范参考：[mobile.ant.design](https://mobile.ant.design) |
| 控件文档 | [v1 静态文档](https://lishuangquan1987.github.io/mygo-antdesign/v1/controls/) · [pkg.go.dev](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/ant) | [v2 静态文档](https://lishuangquan1987.github.io/mygo-antdesign/controls/) · [pkg.go.dev](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant) | [设计与 API 规范](docs/design/16-mobile.md) · [pkg.go.dev](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile) |

注意事项：

- Go 模块路径遵循语义化版本规则：v1 不带 `/v1` 后缀，v2 带 `/v2`。两者是独立 Go 模块，**不能混进同一个二进制**。
- 桌面 `ant` 与移动端 `antmobile` 依赖方向互相隔离：`antmobile` 不依赖 `ant`，两者的主题与控件也不要在同一个视图里混用。它们同属 `/v2` 模块，共用同一个 MyGo 版本。

## 快速开始

### v1 —— MyGo v0.11.1（旧项目维护）

```bash
go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2
```

项目保持 `github.com/egoist/mygo v0.11.1`。视图函数接收 `c *ui.Context` 并每帧执行，状态通过 `*T` 指针绑定。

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

完整 v1 API 与变更记录见 [`release/v1` 分支 README](https://github.com/lishuangquan1987/mygo-antdesign/tree/release/v1)。

### v2/ant —— 桌面端（新项目推荐）

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.2
```

v2 视图 `func()` **只运行一次**：用 `*ui.Signal[T]` / `*ui.Set[K]` 绑定状态，依赖信号动态变化的内容用 `ui.Show` / `ui.For` / `ui.Dynamic` 包裹。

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

![最小示例效果](docs/images/quickstart.png)

本地运行桌面 Gallery：`go run ./gallery`（或 `make run`）。5 个平台的预编译 Gallery 安装包见 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases)。

### v2/ant-mobile —— 移动端（`antmobile`）

`ant-mobile` 已合入 `main`，但尚未包含在 `v2.0.0-rc.2` tag 中；下一个 v2 tag 发布前请用 `@main` 安装：

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile@main
```

面向 375–390px 手机宽度、13px 主字号设计，提供亮 / 暗两套主题（无紧凑密度）。`antmobile.Apply` 需在根视图构建的首行调用（同时安装 Toast / Dialog 宿主）。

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

本地预览方式（暂无线上体验地址）：

- `go run ./gallery-mobile` —— 390×844 手机视口示例浏览器。
- `go run ./habit-mobile` —— 完整的习惯打卡示例应用（见 [habit-mobile/README.md](habit-mobile/README.md)）。

已覆盖 antd-mobile v5.43.0 的 83 个默认导出与 151 个图标常量。构建 Web / 移动端使用 MyGo CLI（如 `mygo build -platform web`）；Android 需要 NDK 与 cgo 环境，iOS 需要 macOS + Xcode。

## 其他

### 主题与换肤

```go
// 全局：亮色 + 品牌色 + 紧凑密度（v2）
ant.Apply(ant.Light(
	ant.WithPrimary(s.Hex("#1677ff")),
	ant.WithDensity(ant.Compact),
))

// 局部：ant.Sub(...) 主题容器包裹子树
```

内置预设：`Light()`、`Dark()`、`HighContrast()`、`WithDensity(Compact)`、`WithFollowSystem()`，以及 `ant.SetLocale(...)` 国际化替换。由于 v2 视图只运行一次，运行时切换主题需在回调中再次调用 `ant.Apply(...)` 并重建样式子树（见 [v2 迁移说明](docs/design/15-v2-migration.md)）。

### 截图

![Gallery 组件总览](docs/images/home.png)

![Gallery 控件页](docs/images/gallery.png)

### 开发与测试

```bash
make run        # 运行 Gallery（go run ./gallery）
make test       # go test -count=1 ./...
make check      # gofmt + vet + lint + test + 样式铁律 + Token 检查
```

### 文档索引

- [入门教程](docs/tutorial/01-getting-started.md) · [常见问题 FAQ](docs/guides/faq.md) · [CHANGELOG](CHANGELOG.md)
- [v2 迁移台账](docs/design/15-v2-migration.md) · [移动端设计规范](docs/design/16-mobile.md) · [主题 Token 映射](docs/design/04-theme-system.md)
- [架构决策 ADR](docs/decisions/) · [Releases 下载](https://github.com/lishuangquan1987/mygo-antdesign/releases)

### 稳定性、贡献与许可

- **v1.x** 公开 API 冻结（只增不删）；**v2.x** 当前为预发布（`v2.0.0-rc.2`），`v2.0.0` 正式发布前签名仍可能调整，导出面均由 CI 中的 apidiff 基线守卫。
- 参与贡献请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 与 [AGENTS.md](AGENTS.md)。本项目是独立开源项目，与蚂蚁集团、Ant Design 团队及 MyGo 作者无隶属或背书关系；图标数据来自 `@ant-design/icons`（MIT，见 [NOTICE.md](NOTICE.md)）。
- 许可证：[MIT](LICENSE) © mygo-antdesign contributors
