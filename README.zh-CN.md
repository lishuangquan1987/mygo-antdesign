# mygo-antdesign（中文说明）

> 本文是英文 [README](README.md) 的中文补充，内容与英文版同步；API 名、代码与徽章保持英文。

[![CI](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml/badge.svg)](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/ci.yml)
[![Release](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/release.yml/badge.svg)](https://github.com/lishuangquan1987/mygo-antdesign/actions/workflows/release.yml)
[![GitHub Release](https://img.shields.io/github/v/release/lishuangquan1987/mygo-antdesign?display_name=tag&logo=go)](https://github.com/lishuangquan1987/mygo-antdesign/releases)
[![在线预览](https://img.shields.io/badge/%E5%9C%A8%E7%BA%BF%E9%A2%84%E8%A7%88-GitHub%20Pages-0969DA?logo=github)](https://lishuangquan1987.github.io/mygo-antdesign/)
[![Go Reference](https://pkg.go.dev/badge/github.com/lishuangquan1987/mygo-antdesign/v2/ant.svg)](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant)
[![Go Report Card](https://goreportcard.com/badge/github.com/lishuangquan1987/mygo-antdesign)](https://goreportcard.com/report/github.com/lishuangquan1987/mygo-antdesign)
[![License](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)

[English (primary)](README.md) | **中文（补充）** · [在线预览（v2）](https://lishuangquan1987.github.io/mygo-antdesign/) · [v1 旧版预览](https://lishuangquan1987.github.io/mygo-antdesign/v1/) · [控件文档](https://lishuangquan1987.github.io/mygo-antdesign/controls/) · [FAQ](docs/guides/faq.md)

**面向 [MyGo](https://github.com/egoist/mygo) 桌面应用的 Ant Design 风格控件库**：纯 Go、无 cgo，视觉与交互规范对齐 **Ant Design v6.7.2**，提供设计 Token、运行时换肤、144 个控件构造函数、105 个控件页与 361 个可运行示例。

## v1.x 还是 v2.x？

仓库从同一份代码维护两条并行版本线，分别对应 MyGo 的两代编程模型。按你的 MyGo 版本选一条即可——两条线是两个独立 Go 模块，**不能混进同一个二进制**。

| | v1.x | v2.x |
| --- | --- | --- |
| 状态 | **冻结的 legacy 维护线**（最新 `v1.0.2`；修复仅打 `v1.x.y` tag） | **当前发布主线**（`v2.0.0-rc.2` 预发布；MyGo 1.0 正式版后发 `v2.0.0`） |
| Go import | `github.com/lishuangquan1987/mygo-antdesign/ant` | `github.com/lishuangquan1987/mygo-antdesign/v2/ant` |
| MyGo 依赖 | `github.com/egoist/mygo v0.11.1` | `github.com/egoist/mygo v1.x`（当前 `v1.0.0-beta.14`） |
| 编程模型 | 立即模式：视图 `func(c *ui.Context)` 每帧执行；状态用 `*T` 指针 + `ui.Local` | 保留模式 + 信号：视图 `func()` 只执行一次；状态用 `*ui.Signal[T]` / `ui.Set[K]` |
| 典型写法 | `ant.Apply(c, ant.Light())`、`ant.Button(c, "保存", ...)`、`ant.TextInput(c, &name)` | `ant.Apply(ant.Light())`、`ant.Button("保存", ...)`、`ant.TextInput(name)` |
| 文档入口 | `release/v1` 分支的 README 与 CHANGELOG；`/v1/` 预览与 `/v1/controls/` 文档 | 本 README、[入门教程](docs/tutorial/01-getting-started.md)、[v2 迁移台账](docs/design/15-v2-migration.md)；`/` 预览与 `/controls/` 文档 |

- Go 模块路径按语义化版本规则：v1 不带后缀，v2 带 `/v2`（`.../v1/ant` 非法）。两条线都对齐 **Ant Design v6.7.2**；决策见 [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md) 与 [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md)。
- 只有 **v2.x** 会发布 GitHub Release、预构建二进制、在线预览与 Homebrew/Scoop 包；v1 修复仅通过 git tag 交付，维护者步骤见 [docs/design/15 §3.4](docs/design/15-v2-migration.md)。

## 快速开始

### v2.x —— MyGo v1.x（新项目推荐）

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.2
```

需要 **Go 1.27.5+** 与 **MyGo v1.x**（当前 `v1.0.0-beta.14`，正式 `v1.0.0` 发布后升级即可），以及桌面环境。v2 的视图**只运行一次**：用 `ui.NewSignal` / `ui.NewSet` 创建信号并传给控件，依赖信号的动态内容用 `ui.Show` / `ui.For` / `ui.Dynamic`；`ant.Apply(...)` 设置主题，运行时切换主题需再次 `ant.Apply(...)` 并重建依赖样式的子树（见 [docs/design/15](docs/design/15-v2-migration.md)）。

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

### v1.x —— MyGo v0.11.1（旧项目）

```bash
go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2
```

应用保持 `github.com/egoist/mygo v0.11.1`。视图每帧重新执行，控件第一个参数接收 `c *ui.Context`，状态是普通变量并用指针绑定；完整 v1 API 见 `release/v1` 分支 README 与 CHANGELOG。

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

## 特性

- **单一入口**：全部控件、主题、缺口控件与图标都在 `ant` 一个包里。
- **Ant Design v6.7.2 视觉规范**：尺寸、颜色与交互状态对齐 antd v6.7.2，逐控件状态见 [一致性审核](docs/design/11-antd-audit.md)。
- **Token 驱动**：颜色、圆角、间距、字号来自同一套设计 Token；`go run ./internal/check` 禁止 `ant/` 内裸颜色与裸间距。
- **运行时换肤**：亮/暗、品牌色、标准/紧凑双密度可切换；`ant.Sub` 支持局部主题。
- **144 个控件构造函数**：覆盖 MyGo `package ui` 全部常用控件，并补齐 antd 独有控件。
- **105 个控件页**、361 个片段聚合，全部是可编译真实代码（`go:embed` 提取）并在 Gallery 实时渲染。
- **视觉回归**：4 张 Gallery 级 + 1444 张逐示例截图基线（亮/暗 × 标准/紧凑）；基线平台逐字节比对，其他平台像素容差。
- **纯 Go、零第三方运行时依赖**：无 cgo，可交叉编译到 Windows / macOS / Linux（amd64、arm64）。
- **国际化**：`ant.SetLocale` 统一替换全部内置文案，默认简体中文。

## 截图

![Gallery 组件总览：侧栏目录 + 主题工具条 + 按类别分组的控件卡片](docs/images/home.png)

*105 页 Gallery：侧栏目录、主题/密度/尺寸工具条，以及带 `MyGo` 角标的 antd 风格卡片。*

![Gallery 控件页：侧栏 + 实时预览 + 带语法高亮的真实代码](docs/images/gallery.png)

*控件页：实时预览与真实源码并列（`ui/editor` 高亮、一键复制），支持亮暗与密度同屏对比。*

## 主题与密度

```go
// 全局：亮色 + 品牌色 + 紧凑密度
ant.Apply(ant.Light(
	ant.WithPrimary(s.Hex("#1677ff")),
	ant.WithDensity(ant.Compact),
))

// 局部：同一窗口内并排演示亮/暗
left := ant.Sub(ant.Light())
right := ant.Sub(ant.Dark())
```

- 预设：`Light()`、`Dark()`、`HighContrast()`，以及 `WithDensity(Compact)`、`WithFollowSystem()`。
- `ant.SetLocale(...)` 统一替换全部内置文案。
- **v2 运行时切换主题**：v2 视图只运行一次，视图中的 `ant.Apply` 只设定初始主题；运行时切换需在事件回调里再次调用 `ant.Apply(...)` 并重建依赖样式的子树（见 [docs/design/15](docs/design/15-v2-migration.md)）。
- Token 映射见 [docs/design/04](docs/design/04-theme-system.md)，密度规范见 [docs/design/05](docs/design/05-compact-density.md)；设计 Token 可通过 `make tokens` 导出 JSON/CSS。

## 控件覆盖

| 分类 | 主要控件 | 示例 |
| --- | --- | --- |
| 通用 | Button、Typography、Divider、Link、Space/Flex/Grid | [button](samples/button)、[typography](samples/typography)、[divider](samples/divider)、[layout](samples/layout) |
| 数据录入 | TextInput、TextArea、NumberInput、SearchInput、DateInput、TimeInput、Form、Autocomplete、ColorPicker、Mentions | [input](samples/input) |
| 选择 | Checkbox、Radio、Switch、Slider、Rating、Segmented、Select、Combobox、Toggle | [selectdemo](samples/selectdemo) |
| 数据展示 | Table、Tag、Badge、Avatar、Card、Empty、Result、Skeleton、Statistic、Descriptions、Timeline、List、Image、Meter、Masonry | [display](samples/display)、[table](samples/table) |
| 反馈 | Alert、Modal、Drawer、Message/Notify、Notification、Progress、Spinner、Tooltip、Popconfirm、Popover、Tour、Watermark | [feedback](samples/feedback) |
| 导航 | Breadcrumbs、Tabs、Dropdown、Pagination、Steps、Sidebar、Anchor | [nav](samples/nav) |
| 缺口控件 | Tree、TreeSelect、Cascader、Upload、Transfer、Carousel、QRCode | [extrademo](samples/extrademo) |
| 场景 | 紧凑型 IDE 布局（侧栏/标签页/代码区/状态栏） | [ide](samples/ide) |

逐项状态见 [docs/design/02](docs/design/02-widget-mapping.md) 与 [docs/design/03](docs/design/03-gap-widgets.md)。

## 移动端（ant-mobile）

v2 主线提供独立的移动端控件包 ant-mobile/（包名 antmobile），为 MyGo 原生 UI 提供 **Ant Design Mobile v5.43.0** 规范的手机控件：与桌面 ant 包并列共存、互不依赖，视觉按 375–390px 手机宽度、13px 主字号设计，亮 / 暗 2 套主题（不含紧凑密度）。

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

type app struct{}

func (a *app) View() {
	// Apply 需要窗口上下文：在根视图构建首行调用（同时安装 Toast 视口）。
	antmobile.Apply(antmobile.Light())
	antmobile.NavBar("订单详情", antmobile.NavBarBack(true), antmobile.NavBarBackText("返回"))
}

```

- 覆盖 antd-mobile v5.43.0 的 83 个默认导出 + 图标（151 个 antd-mobile-icons 常量），清单由 ant-mobile/inventory_test.go 守卫。
- 亮 / 暗截图基线 8 例 × 2 组合（ant-mobile/golden_test.go，samples/testdata/golden/mobile/）。
- 导出 API 基线 api/ant-mobile.txt（apidiff 守卫）。
- 本地预览：go run ./gallery-mobile（390×844 手机视口示例浏览器）。
- 应用级验证 Demo：`go run ./habit-mobile` —— 一个完整的习惯打卡 App（六个内置主题、每天 / 每周 / 每月提醒、天 / 月 / 年曲线图、日历上的每日打卡标记；见 [habit-mobile/README.md](habit-mobile/README.md)）。
- 设计规范、API 公约与实施台账见 [docs/design/16-mobile.md](docs/design/16-mobile.md)。桌面 ant 与移动 antmobile 不可混用（依赖方向互相隔离）。
## 在线预览、Gallery 与安装包

| | |
| --- | --- |
| 在线预览（v2，wasm） | <https://lishuangquan1987.github.io/mygo-antdesign/> —— 支持 `/#/Button` 这类深链 |
| v1 旧版预览（wasm） | <https://lishuangquan1987.github.io/mygo-antdesign/v1/> —— 冻结的 v1 归档快照 |
| 静态控件文档 | `/controls/`（v2）与 `/v1/controls/`（v1），每个控件一页，含截图与代码 |
| 本地运行 | `go run ./gallery` 或 `make run` |
| 安装包与包管理器 | [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases)（5 平台）、Homebrew tap、Scoop bucket |

wasm 构建排除仅桌面可用的 native 示例：86 页 / 337 示例，桌面全量为 **105 / 361**；这些示例的截图与代码仍收录在静态文档中。

## 项目结构

```
ant/           # 唯一公开包：控件、主题、缺口控件、图标
internal/      # 共享度量、截图比对、样式检查、内化二维码
samples/       # 可编译示例源码（go:embed）+ 截图基线
gallery/       # Gallery 应用（桌面入口，也可编译为 wasm）
tools/         # genicons、tokens、pkgmeta、docsite、package、releasenotes、visualcheck
tokens/        # 导出的设计 Token（JSON + CSS）
docs/          # 设计文档、ADR、教程、FAQ、文章
```

## 开发与测试

```bash
make run        # 运行 Gallery
make test       # go test -count=1 ./...
make check      # gofmt + vet + lint + test + 样式铁律 + Token 检查
make baselines  # 重新生成截图基线（仅基线平台）
make docsite    # 生成静态控件文档
```

CI 门禁包括：`gofmt`、`go vet`、`golangci-lint`、单元测试、核心包 `-race`、覆盖率、样式铁律、Token 新鲜度，以及跨平台视觉检查（Windows 逐字节、Linux/macOS 像素容差）。详见 [docs/design/07 §8](docs/design/07-samples-gallery.md)。

## 稳定性

- **v1.x**（`release/v1`）自 v1.0 起公开 API **冻结**：只增不删，已有签名与语义不变；废弃符号保留 `Deprecated:` 注释至少两个次版本。
- **v2.x** 当前为预发布（`v2.0.0-rc.2`），`v2.0.0` 正式发布前签名仍可能调整；两条线的导出面均由 `api/ant.txt` 与 apidiff 守卫（`make api-check`）。
- 补丁版本不改变公开 API；`internal/` 不承诺兼容性。归档决策记录在 [docs/decisions](docs/decisions/)。

## 文档

### v2.x（当前主线）

| 文档 | 内容 |
| --- | --- |
| [README](README.md) | 本文件：v1/v2 对比、快速开始、主题、覆盖 |
| [入门教程](docs/tutorial/01-getting-started.md) | 从零写一个带主题的窗口，逐步加入布局、表单与表格（CI 编译） |
| [FAQ](docs/guides/faq.md) | 平台依赖、字体、Wayland、Gatekeeper、wasm、状态管理 |
| [v2 迁移台账](docs/design/15-v2-migration.md) | MyGo 1.x 保留模式 + 信号的迁移约定与进度 |
| [控件映射](docs/design/02-widget-mapping.md) / [缺口控件](docs/design/03-gap-widgets.md) | 逐控件对应、覆盖审计与已知差距 |
| [主题系统](docs/design/04-theme-system.md) / [紧凑密度](docs/design/05-compact-density.md) | Token → `ui.Theme` 映射；标准/紧凑规范 |
| [示例与 Gallery](docs/design/07-samples-gallery.md) | 示例结构、截图回归、新增示例流程 |
| [介绍文章](docs/articles/ant-design-for-go.md) | 「用 Go 写桌面应用，为什么还需要 Ant Design」 |
| [API 参考](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant) | pkg.go.dev（v2 包） |
| [静态控件文档](https://lishuangquan1987.github.io/mygo-antdesign/controls/) | 每个控件一页，可检索，含截图与代码 |

### v1.x（legacy 归档）

| 文档 | 内容 |
| --- | --- |
| `release/v1` 分支 README 与 CHANGELOG | 完整 v1.x API 参考、用法与变更记录 |
| [迁移指南（v1 归档）](docs/design/08-migration.md) | v1 从 MyGo 原生控件迁移、0.x → 1.0 改名对照 |
| [API 审核 12–14](docs/design/12-api-usability-1.0.md) | v1.0 API 易用性、MyGo 对齐与定稿审核记录（[13](docs/design/13-api-audit-mygo-alignment.md)、[14](docs/design/14-api-review-1.0.md)） |
| [API 参考](https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/ant) | pkg.go.dev（v1 包） |
| [静态控件文档（v1）](https://lishuangquan1987.github.io/mygo-antdesign/v1/controls/) | 冻结的 v1 控件页与预览 |

共享文档：[docs/decisions](docs/decisions/)（ADR）、[CHANGELOG.md](CHANGELOG.md)、[CONTRIBUTING.md](CONTRIBUTING.md)、[AGENTS.md](AGENTS.md)。

## 贡献

欢迎提交 Issue 与 Pull Request。第一次参与可先看 [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue)，阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 与 [AGENTS.md](AGENTS.md)，提交前运行 `make check`。请遵守[行为准则](CODE_OF_CONDUCT.md)；安全问题走 [SECURITY.md](SECURITY.md)。

## 免责声明与 License

本项目是独立开源项目，与 Ant Design 团队、蚂蚁集团及 MyGo 作者无隶属或背书关系。“Ant Design” 是蚂蚁集团的商标，此处仅用于说明视觉规范来源；图标来自 `@ant-design/icons`（MIT），详见 [NOTICE.md](NOTICE.md)。

[MIT](LICENSE) © mygo-antdesign contributors
