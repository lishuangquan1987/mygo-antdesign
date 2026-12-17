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

> Ant Design 设计风格的 [MyGo](https://github.com/egoist/mygo) 原生 UI 控件库：为 `package ui` 提供完整的 antd 视觉、交互与设计 Token，并补齐 antd 有而 MyGo 暂缺的控件。**视觉与交互规范对齐 antd v6.7.2**（逐控件一致性审核台账见 [docs/design/11-antd-audit.md](docs/design/11-antd-audit.md)）。
>
> **免责声明**：本项目是社区驱动的独立开源项目，与 Ant Design 团队、蚂蚁集团及 MyGo 作者无隶属或背书关系。"Ant Design" 名称仅用于说明视觉规范来源；图标来自 `@ant-design/icons`（MIT），许可见 [NOTICE.md](NOTICE.md)。

> ### 两条版本线：按你的 MyGo 版本选择
>
> 本仓库从同一份代码库维护**两条版本线**，分别对应 MyGo 的两代编程模型。按你的应用
> 已经在用的 MyGo 版本选择即可；**v2.x 是当前唯一正常发布的主线，v1.x 是冻结的 legacy
> 维护线**（详见下方「发布模型（方案 A）」）：
>
> | 版本线 | Go import 路径 | MyGo 依赖 | 状态 |
> | --- | --- | --- | --- |
> | **v1.x** | `github.com/lishuangquan1987/mygo-antdesign/ant` | `github.com/egoist/mygo **v0.11.1**`（立即模式：`func(c *ui.Context)`、`*T` 指针绑定、`ui.Local`） | **Legacy 维护线**（最新 `v1.0.2`）；公开 API 冻结；修复通过仅打 tag 的 `v1.x.y` 交付 |
> | **v2.x** | `github.com/lishuangquan1987/mygo-antdesign/v2/ant` | `github.com/egoist/mygo **v1.x**`（保留模式 + 信号：`func()`、`*ui.Signal[T]`；当前 v1.0.0-beta.13） | **当前发布主线**（`v2.0.0-rc.1` 预发布已在 `main`；MyGo 1.0 正式版发布后再打 `v2.0.0`） |
>
> **Go 模块路径规则**：Go 只允许 v2 及以上的模块带 `/vN` 主版本后缀，v1 **不带后缀**。因此
> v1.x 的导入路径是 `.../mygo-antdesign/ant`，v2.x 是 `.../mygo-antdesign/v2/ant`；
> `.../v1/ant` 不是合法的 Go 模块 / 版本组合（`go` 会报错：*major version suffixes …
> are only allowed for v2 or later*）。两者是两个可以分别 `go get` 的独立模块，但依赖不同
> MyGo 引擎，**不能混进同一个二进制**，也不提供兼容适配层。
>
> 两条线的视觉与交互规范都对齐 **Ant Design v6.7.2**。决策记录见
> [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md)（v1 冻结在 MyGo v0.11.1）
> 与 [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md)（v2 迁移到 MyGo v1.x）。
> v2 迁移进度与代码约定见 [docs/design/15](docs/design/15-v2-migration.md)。

> ### 发布模型（方案 A）：只有 v2.x 正常对外发布
>
> **`main`（v2 线，`next/v2` 已于 2026-12-17 合并并删除）是唯一正常发布的主线：v2.x**。
> 新的 GitHub Release、Pages 在线预览、Homebrew/Scoop 清单与预构建安装包只发布 v2.x；
> 发布 workflow 只对 `v2.*` tag 生效，误为 v1 tag 建 GitHub Release 也不会执行任何任务。
> 已有的 v1.0.0 / v1.0.1 / v1.0.2 tag 与 v1.0.0 GitHub Release 作为历史 v1 记录保留。
>
> **在线预览区分**：<https://lishuangquan1987.github.io/mygo-antdesign/> 恒为当前 v2 主线；
> 冻结的 v1 旧版预览归档在 <https://lishuangquan1987.github.io/mygo-antdesign/v1/>
> （每次 v2 发布由最新 `v1.x.y` tag 重建，自带 `/v1/controls/` 静态文档），页面左下角
> 分别标注 `v2 · v…` 与 `v1 旧版 · v…`，两边可互相跳转。
>
> **`release/v1` 是冻结的 legacy 维护分支**（MyGo v0.11.1）。需要发布关键 v1 bug 修复时：
>
> 1. 在 `release/v1` 提交修复并更新 CHANGELOG、跑通该线测试，然后推送新的 **git tag
>    `v1.x.y`**（例如 `v1.0.3`）：`git tag v1.0.3 && git push origin release/v1 v1.0.3`。
> 2. **不要为该 v1 tag 创建 GitHub Release。** Go module 按 git tag 解析版本、不依赖
>    GitHub Release，因此 Go 用户仍能拿到修复：
>    `go get github.com/lishuangquan1987/mygo-antdesign/ant@latest` 会选择最新的 v1.x.y
>    tag（v2 的 tag 属于独立的 `/v2` 模块路径，互不干扰），也可以显式固定
>    `go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2`。
> 3. 只存在于 `release/v1` 分支、**没有打 tag** 的提交不会被 `@latest` 拉取。固定旧 tag 的项目也不会自动升级，需要用户显式执行 `go get ...@latest` 或指定的 `v1.x.y`。
>    若 Go proxy 的 `@latest` 暂时还是旧版本，请直接指定精确 tag，或使用
>    `GOPROXY=https://proxy.golang.org,direct`。
>
> 发布 workflow 已加硬保护：只对 `v2.*` tag 执行，其他 tag 的 Release 全部跳过，因此
> 即使误为 v1 建 GitHub Release 也不会覆盖 v2 的 Pages/Homebrew/Scoop 产物；v1 修复保持
> **仅打 tag**。v1 的变更记录写在 `release/v1` 分支的 CHANGELOG 中。维护者完整命令见
> [docs/design/15 §3.4](docs/design/15-v2-migration.md)。

### 使用 v1.x（MyGo v0.11.1，立即模式）

```bash
go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2
```

你的 `go.mod` 保持 `github.com/egoist/mygo v0.11.1`。v1.x 的 API 已冻结（完整文档见
`release/v1` 分支的 README 与 v1 CHANGELOG）：每个控件接收 `c *ui.Context`，状态用指针，视图每帧重新运行。

```go
import (
    "github.com/lishuangquan1987/mygo-antdesign/ant"
    "github.com/egoist/mygo/ui"
)

name := ""
func view(c *ui.Context) {
    ant.Apply(c, ant.Light())
    ant.TextInput(c, &name, ant.Placeholder("用户名"))
    ant.Button(c, "登录", ant.Primary(), ant.OnClick(func() { submit(name) }))
}
```

请使用 `@v1`（或锁定具体的 `v1.x.y`）；v1.x 不会升级 MyGo 引擎，也不会引入 v2 的信号
API。v1 线继续支持 bug 修复与安全修复。

### 使用 v2.x（MyGo v1.x，保留模式 + 信号）

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.1   # 当前预发布（依赖 MyGo v1.0.0-beta.13）
```

你的 `go.mod` 需要 `github.com/egoist/mygo v1.x`（当前为 `v1.0.0-beta.13`；MyGo 正式
发布 v1.0.0 后升级即可，请复跑视觉检查）。v2 的视图**只运行一次**，状态放在信号里，
控件由事件驱动：

- 构造函数不再接收 `c *ui.Context`；需要窗口服务时在视图/事件处理器里调用 `ui.Current()`；
- `ant.Apply(ant.Light())` 设置主题一次（运行时切换主题可在事件处理器里再次调用）；
- 交互状态用 `ui.NewSignal(初始值)` 创建并传给控件（`ant.TextInput(name, ...)`、
  `ant.Checkbox(checked, "记住我")`、`ant.SwitchWithLabel(on, "同步")`（或 `ant.Switch(on)`）、
  `ant.Select(selected, options)`）；
- 事件是回调（`ant.OnClick(func() { ... })`、`ant.OnChange(...)`），悬停 / 按下 / 禁用等
  视觉状态是样式属性；
- 依赖信号的动态内容用 `ui.Show` / `ui.For` / `ui.Dynamic`。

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
        ant.TextInput(name, ant.Placeholder("用户名"))
        ant.Button("登录", ant.Primary(), ant.OnClick(func() {
            submit(name.Peek())
        }))
    })
}
```

主题、Token、Locale 与控件选项（尺寸、`ControlOption`、变体、数据条目结构体）在概念上
与 v1 相同；完整签名变化与已知差异见 v2 迁移台账。**v2 目前是预发布（`v2.0.0-rc.1`，依赖
MyGo `v1.0.0-beta.13`），在 MyGo 1.0.0 与 `v2.0.0` 正式发布前请勿用于生产环境**，继续用
v1.x 即可。

MyGo 是纯 Go、无 cgo 的桌面 UI 框架。当前主线 v2 基于 MyGo 1.x 的**保留模式 + 信号**（v1.x 线对应 MyGo v0.11.1 的即时模式）。本库在它的 `Theme` / `Base` 之上做「外观与交互」的一层：一套 Token 驱动全部控件，支持切换亮/暗、品牌色与**标准/紧凑**双密度（v2 运行时切换需重建根视图）；所有控件都带**可运行示例**、**单元测试**与**截图基线**，示例由 Gallery 应用统一展示。

![Gallery 组件总览：侧栏目录 + 主题工具条 + 按类别分组的控件卡片](docs/images/home.png)

*组件总览：侧栏按分类列出全部 105 个控件页，顶部工具条切换亮/暗、尺寸与品牌色；卡片按 antd 官网形制分组，MyGo 独有的控件带「MyGo」角标。*

![Gallery 控件页：侧栏 + 实时预览 + 带语法高亮的真实代码](docs/images/gallery.png)

*控件页（Button）：左侧目录高亮当前控件，卡片内是实时预览，点「展开代码」就地显示与预览一一对应的真实示例代码（`ui/editor` 语法高亮，可一键复制）；顶部切换亮/暗、尺寸、品牌色，并支持亮暗 / 密度同屏对比。*

![Gallery 暗色主题（Alert 控件页）](docs/images/gallery-dark.png)

*暗色主题下的同一套目录与卡片（Alert 控件页），一键切换，弹层与代码区同步跟随。*

## 目录

- [特性](#特性)
- [在线预览](#在线预览)
- [本地运行 Gallery](#本地运行-gallery)
- [安装](#安装)
- [快速开始](#快速开始)
- [控件覆盖](#控件覆盖)
- [主题与密度](#主题与密度)
- [开发与测试](#开发与测试)
- [项目结构](#项目结构)
- [文档](#文档)
- [版本与发布](#版本与发布)
- [稳定性](#稳定性)
- [贡献](#贡献)
- [License](#license)

## 特性

- **版本对标**：**v2.x 基于 MyGo v1.x**（当前 `v1.0.0-beta.13`，正式 v1.0.0 后升级并重跑回归再发 `v2.0.0`）；冻结的 legacy **v1.x** 线留在 MyGo v0.11.1（见 [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md) 与 [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md)）。两条线都对齐 **Ant Design v6.7.2**。
- **Ant Design 视觉规范**：颜色、圆角、间距、字号、焦点环、禁用态全部走 Token，不做零散硬编码。
- **144 个控件构造函数**（按 `ant/` 非测试源码中返回 `ui.Element` / `*ui.ListElement` 的导出函数统计，另加 `Message` / `Notify` 消息系列）：126 个换肤/补全控件 + Typography / Divider / 栅格等补充构件，全部在 `ant/` 包内；每个控件只保留一个入口（MyGo 同名控件沿用 MyGo 命名，其余沿用 antd 命名），不设兼容别名。
- **MyGo 全量覆盖**：`package ui` 111 个构造函数逐项审计，同类型控件按 MyGo 命名；覆盖矩阵见 [docs/02 §九](docs/design/02-widget-mapping.md)。
- **双密度**：标准（antd 默认）与紧凑（`Spacing` 4→3、`Radius` 6→4、`FontSize` 14→13），一套代码运行时切换。
- **运行时换肤**：`ant.Apply` 全局、`ant.Sub` 局部；亮/暗、品牌色、密度可任意组合，弹层/菜单/Tooltip 自动跟随。
- **国际化**：`ant.SetLocale` 统一替换全部默认文案（确定 / 取消 / 暂无数据…），默认简体中文。
- **可选跟随系统**：`ant.WithFollowSystem()` 叠加系统强调色、高对比与文字缩放（默认关闭，保证品牌色忠实）。
- **示例即交付物**：**105 个控件示例页**（14 个源分组 / 361 个片段聚合，每控件一页，对照 [docs/10 checklist](docs/design/10-checklist.md) 全覆盖），全部是可编译的真实代码；`go:embed` 提取后与 Gallery 预览一一对应。
- **视觉回归**：4 张 Gallery 级 + 1444 张逐示例截图基线（亮/暗 × 标准/紧凑；弹出类示例先点开触发器，画布按内容自适应），基线平台逐字节比对；CI 另在 Linux / macOS 用像素容差做跨平台粗粒度守卫。
- **细节对齐 antd 6.7.2**：表格、页签、输入焦点环、进度、卡片、弹窗等按 antd Token 校准（见 [docs/09](docs/design/09-antd-parity.md) 与 [docs/11 审核台账](docs/design/11-antd-audit.md)）。
- **纯 Go、零第三方依赖**：无 cgo，可交叉编译到 Windows / macOS / Linux（amd64、arm64）；二维码生成已内化到 `internal/qrcode`（MIT）。

## 在线预览

Gallery 可编译为 WebAssembly 在浏览器中体验：wasm 以 gzip 分发并在浏览器端解压，首次下载约 6.6 MB（已排除仅桌面可用的 native 示例）；受 WebAssembly 单线程与 Go 运行时限制，交互流畅度略低于桌面版，长列表场景建议使用桌面版。

**👉 [https://lishuangquan1987.github.io/mygo-antdesign/](https://lishuangquan1987.github.io/mygo-antdesign/)** —— **v2 主线在线预览**：在浏览器中交互体验绝大多数控件（native 示例仅桌面版）

**👉 [https://lishuangquan1987.github.io/mygo-antdesign/v1/](https://lishuangquan1987.github.io/mygo-antdesign/v1/)** —— **v1 旧版预览归档**：基于 MyGo v0.11.1 的冻结快照，每次 v2 发布由最新 `v1.x.y` tag 重建，与根路径互不覆盖；页面左下角分别显示 `v2 · v…` 与 `v1 旧版 · v…`

**👉 [控件文档（静态页，可被搜索引擎检索）](https://lishuangquan1987.github.io/mygo-antdesign/controls/)** —— 每个控件一页：中英文名、简介、示例代码与截图，附「在线体验」深链

```bash
mygo build -platform web -o dist ./gallery   # 产物在 gallery/dist/web，用任意静态服务器托管
go run ./tools/docsite -out gallery/dist/web   # 生成静态控件文档（controls/、sitemap.xml、robots.txt）
```

> 由 [release.yml](.github/workflows/release.yml) 的 `pages` 任务自动部署（仅 `v2.*` tag）：发布 Release 或在 Actions 页面手动触发（填 v2.* tag）时，预览站用该 tag 的代码重建 v2 根站点，并把最新 `v1.x.y` tag 构建的 v1 快照放到 `/v1/`。页面左下角会显示当前构建版本与版本线（`v2 · v…` / `v1 旧版 · v…`），可用来确认线上是否已更新。

## 本地运行 Gallery

Gallery 是 `gallery/` 下的独立可执行程序，直接展示全部控件与真实代码。

**前置条件**

- Go **1.27.3+**（下限由 `go.mod` 中锁定的 MyGo v1.x 决定）
- 桌面环境：Windows 10+ / macOS 11+ / Linux（X11 或 Wayland）
- 无需安装 cgo 工具链；首次运行会自动下载 Go 依赖

**方式一：直接运行（开发时最常用）**

```bash
git clone https://github.com/lishuangquan1987/mygo-antdesign.git
cd mygo-antdesign

# 编译并启动 Gallery 窗口
go run ./gallery
```

**方式二：构建二进制**

```bash
# Linux / macOS
go build -trimpath -ldflags "-X main.version=$(git describe --tags --always)" -o bin/gallery ./gallery
./bin/gallery

# Windows（PowerShell / cmd）
go build -trimpath -ldflags "-X main.version=dev" -o bin/gallery.exe ./gallery
bin\gallery.exe
```

> 若使用 Make，可执行 `make run`（直接运行）或 `make build`（输出 `bin/gallery`）。也可不克隆仓库直接安装：`go install github.com/lishuangquan1987/mygo-antdesign/v2/gallery@v2.0.0-rc.1`（预发布期需指定 tag，正式版发布后可用 `@latest`）。

**方式三：下载安装包**

到 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) 下载对应平台的归档（`mygo-ant-design-gallery-<版本>-<系统>-<架构>.zip|tar.gz`），解压后运行其中的 `mygo-ant-design-gallery` 可执行文件。安装包由 [Release 工作流](.github/workflows/release.yml) 在发布时自动构建并上传。

> Linux 下若无法弹出窗口，请确认已安装 X11/Wayland 运行库；macOS 首次运行如被 Gatekeeper 拦截，可在「系统设置 → 隐私与安全性」中允许，或执行 `xattr -dr com.apple.quarantine mygo-ant-design-gallery`。

**方式四：包管理器**

```bash
# macOS / Linux
brew install lishuangquan1987/tap/mygo-ant-design-gallery

# Windows（Scoop）
scoop bucket add mygo https://github.com/lishuangquan1987/scoop-bucket
scoop install mygo-ant-design-gallery
```

> 清单由 Release 工作流的 `packaging` 任务依据 `SHA256SUMS` 自动渲染（`tools/pkgmeta`）并上传到 Release 附件，不需要手填 sha256；tap / bucket 仓库的一次性配置见 [packaging/README.md](packaging/README.md)。

## 安装

本库是普通的 Go module，**只导入一个包**就能用全部能力——控件、主题、缺口控件与图标都在 `ant` 里，无需 cgo，可直接交叉编译：

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.1   # 当前预发布
```

```go
import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)
```

需要 **Go 1.27.3+** 与 **MyGo v1.x**（当前为 `github.com/egoist/mygo v1.0.0-beta.13`，正式 v1.0.0 发布后可升级并重跑视觉检查）。如果项目仍在 MyGo **v0.11.1**，请改用 v1.x 线：`go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2`（详见上方「v1.x / v2.x 双线」说明）；两条线不能混进同一个二进制。

| 能力 | v2 示例 |
| --- | --- |
| 主题 | `ant.Apply(ant.Dark())`、`ant.Light(ant.WithDensity(ant.Compact))`、`ant.Sub(ant.Dark())` |
| 控件 | `ant.Button("保存", ant.Primary())`、`ant.Table(cols, rows)`、`ant.Form` |
| 缺口控件 | `ant.Tree(nodes, ant.TreeDefaultExpand())`、`ant.Upload(files, ant.UploadMultiple())` |
| 图标 | `ant.Icon(ant.Close, ant.IconSizeDIP(t.Space(2.5)), ant.IconColor(t.TextMuted))` |

> v1.x 的等价写法以 `c *ui.Context` 为第一个参数，状态用指针绑定（`&name`、`&files`）；v1.x 冻结在 MyGo v0.11.1，API 见上方 v1.x 使用节与 v1 发布线文档。除非特别标注，本文档其余内容介绍当前 v2 API。

> 版本号以 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) 为准；锁定版本时把 tag 固定为 `@v2.x.y` 这样的值。
> 控件、主题、缺口控件与图标都在 `ant` 这一个包里（目录 `ant/` 按职责分文件，没有生成代码或转发层）；`internal/` 下只保留共享 helper。为避开跨包重名，图标常量与控件同名时加了 `Icon` 前缀（`ant.IconCalendar`、`ant.IconUpload`），原 `widgets.Icon`（收 `*ui.SVG`）改名为 `ant.SVGIcon`。

## 快速开始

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

![最小示例效果](docs/images/quickstart.png)

更多用法：主题自定义见 [docs/04](docs/design/04-theme-system.md)，紧凑密度见 [docs/05](docs/design/05-compact-density.md)，v2 迁移（MyGo 1.0 保留模式与信号）见 [docs/15](docs/design/15-v2-migration.md)；v1.x 的迁移指南归档于 [docs/08](docs/design/08-migration.md)。

## 控件覆盖

| 分类 | 主要控件 | 示例 |
| --- | --- | --- |
| 通用 | Button、Typography（Title/Paragraph/Code）、Divider、Link、Space/Flex/Grid | [button](samples/button)、[typography](samples/typography)、[divider](samples/divider)、[layout](samples/layout) |
| 数据录入 | TextInput、TextArea、NumberInput、SearchInput、DateInput、TimeInput、Form、Autocomplete、ColorPicker、Mentions | [input](samples/input) |
| 选择 | Checkbox、Radio、Switch、Slider、Rating、Segmented、Select、Combobox、Toggle | [selectdemo](samples/selectdemo) |
| 数据展示 | Table、Tag、Badge、Avatar、Card、Empty、Result、Skeleton、Statistic、Descriptions、Timeline、List、Image、Meter、Masonry | [display](samples/display)、[table](samples/table) |
| 反馈 | Alert、Modal、Drawer、Message/Notify、Notification、Progress（线形/环形）、Spinner、Tooltip、Popconfirm、Popover、Tour、Watermark | [feedback](samples/feedback) |
| 导航 | Breadcrumbs、Tabs、Dropdown、Pagination、Steps、Sidebar、Anchor | [nav](samples/nav) |
| 复杂缺口 | Tree、TreeSelect、Cascader、Upload、Transfer、Carousel、QRCode | [extrademo](samples/extrademo) |
| 场景 | 紧凑型 IDE 布局（侧栏/标签页/代码区/状态栏） | [ide](samples/ide) |

完整逐项映射（含实现状态与已知限制）见 [docs/02 控件换肤映射](docs/design/02-widget-mapping.md) 与 [docs/03 缺口控件](docs/design/03-gap-widgets.md)。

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

- **v2 提示——运行时切换主题**：v2 的视图只运行一次，视图里的 `ant.Apply` 只设定初始主题。要在运行时切换亮/暗、密度、品牌色或字号，请在事件回调里再次 `ant.Apply(...)` 并重建依赖样式的子树（Gallery 用主题修订信号重建根视图）；完整模式见迁移台账 [docs/design/15](docs/design/15-v2-migration.md)。
- Token → `ui.Theme` 的完整映射见 [docs/04](docs/design/04-theme-system.md)。
- 标准/紧凑的数值规范见 [docs/05](docs/design/05-compact-density.md)。
- 控件内部禁止裸颜色/裸间距，由 `go run ./internal/check` 静态把关。
- 设计 Token 可导出为 CSS Variables / JSON（见 [`tokens/`](tokens/)，`make tokens` 重新生成），方便与设计稿对齐；在线文档页脚与 Release 附件都可下载。

## 开发与测试

所有命令在仓库根目录执行：

```bash
go run ./gallery          # 启动 Gallery（等价 make run）
go build ./...            # 构建全部包
go test ./...             # 单元测试 + 截图基线
go vet ./...              # 静态检查
go run ./internal/check   # 样式铁律：禁止 ant/ 内裸颜色/裸间距
```

> **截图基线在基线平台（Windows，以 `samples/testdata/golden/controls/manifest.json` 记录为准）逐字节比对**：
> 其它平台默认只断言可渲染；设置 `GOLDEN_TOLERANCE=1` 则改用像素容差比对
> （`internal/golden`：单通道差 > 32 才算不同像素、占比 ≤ 25% 通过），用于发现布局坍塌 /
> 空白渲染这类回归——CI 的 `visual` 任务就是这样在 Linux（预装 Noto CJK）与 macOS 上跑的。
> 贡献者在非基线平台改动视觉后，请在基线平台运行 `make baselines` 更新基线，
> 详见 [docs/07](docs/design/07-samples-gallery.md) 第 8 节。

使用 Make（可选）：

```bash
make run        # 运行 Gallery
make build      # 构建 bin/gallery
make test       # go test -count=1 ./...
make check      # gofmt + vet + test + 样式检查
make baselines  # 重新生成截图基线（Gallery 级 + 逐示例）
```

人工核对控件效果（不使用 computer use，直接渲染 PNG）：

```bash
go run ./tools/visualcheck -group 反馈 -theme dark -out .visualcheck
# 输出 .visualcheck/*.png，可直接查看
```

新增控件/示例的流程与 DoD 见 [AGENTS.md](AGENTS.md) 与 [docs/06](docs/design/06-development-plan.md)。

## 项目结构

```
.
├── ant/          # 唯一公开包：控件 + 主题 + 缺口控件 + 图标（按职责分文件）
├── internal/     # 共享度量、样式 helper、截图比对、样式检查、内化二维码
├── samples/      # 真实可编译的示例源码（go:embed 提取片段）+ golden 截图基线
├── gallery/      # 示例展示应用（本地运行入口）
├── tools/      # genicons、tokens、pkgmeta、docsite、package（纯 Go）
└── docs/         # 设计文档、ADR 与截图
```

## 文档

| 文档 | 内容 |
| --- | --- |
| [01 可行性分析](docs/design/01-feasibility.md) | 技术契合度、架构分层、工作量与风险 |
| [02 控件换肤映射](docs/design/02-widget-mapping.md) | MyGo 原生控件 → antd 皮肤的逐项映射与状态（含 MyGo v1.0 全量覆盖审计；v1.x 映射见 v1 发布线） |
| [03 缺口控件](docs/design/03-gap-widgets.md) | antd 有而 MyGo 无的控件：已交付与不移植项 |
| [04 主题系统](docs/design/04-theme-system.md) | Token 映射、运行时切换、全局/局部主题 |
| [05 紧凑密度](docs/design/05-compact-density.md) | 标准/紧凑密度规范与数值表 |
| [06 开发计划](docs/design/06-development-plan.md) | WBS、里程碑、DoD、风险与当前进度 |
| [07 示例与 Gallery](docs/design/07-samples-gallery.md) | 示例结构、覆盖矩阵、截图回归、如何新增示例 |
| [08 迁移指南（v1 归档）](docs/design/08-migration.md) | v1.x 从 MyGo 原生控件迁移的对照表、0.x → 1.0 改名对照与限制 |
| [15 v2 迁移](docs/design/15-v2-migration.md) | v2 迁到 MyGo 1.0（保留模式 + 信号）的约定、进度与遗留项 |
| [09 antd 细节对齐](docs/design/09-antd-parity.md) | 尺寸/间距/状态/交互的逐项审计与仍存在的差异 |
| [10 控件改造清单](docs/design/10-checklist.md) | MyGo 原生控件 + antd 缺口控件的双清单打勾总览 |
| [11 antd 一致性审核](docs/design/11-antd-audit.md) | 对照 antd 6.7.2 的逐控件审核台账 |
| [12 API 易用性建议](docs/design/12-api-usability-1.0.md) / [13 逐控件 API 审核](docs/design/13-api-audit-mygo-alignment.md) / [14 1.0 API 定稿审核](docs/design/14-api-review-1.0.md) | 1.0 冻结前的三轮 API 审核与定稿台账 |
| [FAQ 与排障](docs/guides/faq.md) | 常见问题：平台依赖、字体、Wayland、Gatekeeper、wasm 浏览器要求、状态管理 |
| [教程](docs/tutorial/01-getting-started.md) | 从零写一个带主题的桌面窗口，逐步加入布局、表单与表格 |
| [介绍文章](docs/articles/ant-design-for-go.md) | 「用 Go 写桌面应用，为什么还需要一套 Ant Design」——可直接发布 |
| [awesome-go 投递](docs/meta/awesome-go.md) | 收录门槛对照、当前差距、条目文本与 PR 模板 |
| [CHANGELOG](CHANGELOG.md) | 版本变更记录 |

## 版本与发布

- 遵循 [语义化版本](https://semver.org/lang/zh-CN/)；**当前版本以 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) 为准**（右上角徽章即最新 tag），文档不再手写版本号。
- 发布流程：为 `v2.*` tag 创建 Release → [Release 工作流](.github/workflows/release.yml) 自动为 5 个平台构建 Gallery 安装包并上传到该 Release 附件，同时重新部署 v2 在线预览、`/v1/` 旧版预览归档与静态控件文档；其他 tag（如 `v1.*`）的 Release 会被 workflow 的 `v2.*` 条件整体跳过。Actions 页面只有它一个按钮（填 v2.* tag 可重传安装包 / 重新部署预览），直接 push 到 main 不触发发布；[CI 工作流](.github/workflows/ci.yml) 在 Pull Request 与 push 到 main / release/v1 时运行（格式 / vet / lint / 测试 / 竞态 / 样式铁律）。
- 每个 Release 附带 `SHA256SUMS`，下载后可用 `sha256sum -c SHA256SUMS --ignore-missing` 校验归档完整性。
- Release notes 取自 [CHANGELOG.md](CHANGELOG.md) 对应版本小节，例如 v2 发布：`go run ./tools/releasenotes -tag v2.0.0 -out notes.md && gh release create v2.0.0 --notes-file notes.md`，请勿手写与 CHANGELOG 不一致的说明；v1.x 修复仅打 git tag，不创建 GitHub Release。
- 每个安装包附带 SLSA 构建来源证明：`gh attestation verify <归档文件> --repo lishuangquan1987/mygo-antdesign`。

## 稳定性

- **版本对标**：**v1.x 对标 MyGo v0.11.1**（立即模式，模块路径无 `/vN`，`release/v1` 维护线）与 **v2.x 对标 MyGo v1.x**（保留模式 + 信号，模块路径 `/v2`，`main` 发布线，当前 `v2.0.0-rc.1` 依赖 MyGo `v1.0.0-beta.13`），两条线的视觉与交互规范都对齐 **Ant Design v6.7.2**；见 [ADR 0003](docs/decisions/0003-v1-freezes-on-mygo-v0.11.1.md) 与 [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md)。
- **v1.x**（`release/v1`）自 v1.0 起公开 API **冻结**，遵循语义化版本：只增不删，已有签名与语义不变；确需废弃的符号以 `Deprecated:` 注释标记并至少保留两个次版本。**v2.x** 目前为预发布（`v2.0.0-rc.1`），在 `v2.0.0` 正式发布前签名仍可能调整；两条线的导出面都由 `api/ant.txt` 基线与 apidiff 守卫（CI 的 `make api-check`）。0.x → 1.0 的改名与迁移方法见 [docs/design/08](docs/design/08-migration.md) §6（v1 归档）；v2 迁移见 [docs/design/15](docs/design/15-v2-migration.md)。
- `internal/` 下的包不承诺任何兼容性，请勿导入。
- 第三方来源代码（`internal/qrcode`、`ant/icons_gen.go`）保留原始许可，汇总见 [NOTICE.md](NOTICE.md)。
- **注意**：`release` 事件使用的是 **tag 内的 workflow 文件**。如果某个旧 tag 的工作流版本较老（例如 v0.2.0 之前），它的 Release 构建可能失败；此时基于最新 main 重新打 tag 发布即可。
- 历史版本与变更见 [CHANGELOG.md](CHANGELOG.md) 与 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases)。

## 贡献

欢迎提交 Issue 与 Pull Request：

1. Fork 并新建分支：`git checkout -b feat/your-feature`。第一次参与请先看标有 [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue) 的任务，并遵守 [行为准则](CODE_OF_CONDUCT.md)。
2. 遵守 [AGENTS.md](AGENTS.md) 中的样式铁律与 API 约定；新增控件必须同时补示例、单元测试与截图基线。
3. 提交前运行 `make check`（gofmt / vet / test / 样式检查）与 `go test ./gallery ./samples -count=1`。
4. 提交信息使用 Conventional Commits 前缀（`feat(widgets): ...` / `fix(theme): ...` / `docs: ...` / `ci: ...`），中英文均可。
5. 提交 PR 并描述动机与验证方式；有问题请到 [Discussions](https://github.com/lishuangquan1987/mygo-antdesign/discussions) 提问。

## License

[MIT](LICENSE) © 2026 lishuangquan1987
