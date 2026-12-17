# 用 Go 写桌面应用，为什么还需要一套 Ant Design？

> 给 MyGo 补一层 antd 视觉与 Token 的实践记录。项目：**mygo-antdesign**（MIT），在线体验：<https://lishuangquan1987.github.io/mygo-antdesign/>

Go 的桌面 GUI 一直是个「能做但不好看」的领域。Fyne、Gio、Wails 都能把窗口跑起来，可一旦要把界面做到产品级，你会发现真正缺的不是布局引擎，而是一套**已经被验证过的视觉规范与组件语义**：主色怎么派生 hover / active，输入框聚焦时描边几像素，禁用态的文字该降多少透明度，紧凑模式下行高与圆角怎么一起缩。

Ant Design 把这些答案写成了 Token。这套库做的事，就是把那些 Token 和语义搬到 Go 桌面 UI 上：v2 主线基于 MyGo 1.x 的**保留模式 + 信号**（v1.x 则对应 MyGo v0.11.1 的即时模式）。

## 一、它不是又一个 GUI 框架

先把边界说清楚：

```
你的应用（app state + View）
        │
   ant                ← 唯一公开包：控件 + 主题 + 缺口控件 + 图标（按职责分文件）
        │
   ant.AntToken     ← 唯一真源：颜色 / 圆角 / 字号 / 间距 / 密度
        │
   MyGo ui.Theme      ← 渲染层
        │
   DirectWrite / CoreText / X11 …
```

- **MyGo** 负责窗口、绘制、事件、文本排版；
- **AntToken → ui.Theme** 是唯一的桥接层，控件在构建期通过 `ui.Current().Theme()` 只读主题；
- **ant** 是唯一公开包：控件按职责分文件：与 MyGo 原生控件同名的换肤实现（button.go、input.go…）、antd 有而 MyGo 没有的缺口控件（Transfer、TreeSelect、Cascader、Upload 等）、Token 桥接与图标数据，都在同一个包里，一次 import 即可。

v2 基于 MyGo 1.0 的保留模式：视图只执行一次，状态放在 `View` 外部的信号里，组件内部状态也由控件自己持有信号；写入信号会驱动依赖它的 `ui.Dynamic` / `ui.Memo` 等局部重建：

```go
func View() {
    ant.Apply(ant.Light(ant.WithPrimary(s.Hex("#1677ff"))))

    ant.Button("保存", ant.Primary(), ant.OnClick(app.save))
    ant.TextInput(app.name, ant.Placeholder("项目名称"))
    ant.Table(columns, app.rows, ant.TableVirtualHeightDIP(400))
}
```

没有引入第二套状态模型：响应式句柄仍是 MyGo 的 `*ui.Signal[T]` / `*ui.Set[K]`。主题在运行时切换需要重建根视图（见 v2 迁移台账）。

## 二、三条硬约束，比「多写几个控件」重要

### 1. 颜色与间距只有一个来源

控件里禁止出现 `style.Hex("#1677ff")`、`Padding(12)`。所有颜色来自 `ui.Current().Theme()`（下文记作 `t`），所有间距走 `t.Space(n)` / `t.Rem(n)`。这不是洁癖：只要有一个控件写死颜色，切换暗色主题时它就会「漏网」，而漏网往往出现在最不容易注意的禁用态、空状态。

为了不靠自觉，我把这条做成了静态门禁：

```bash
go run ./internal/check   # 扫描 ant、ant 的裸颜色/裸间距，CI 直接失败
```

### 2. 状态样式集中在一处

hover / pressed / disabled / selected / focus 的色值映射统一放在 `ant/variant.go`。否则每个控件都会长出自己的一套「我觉得禁用应该这样」，几十个控件之后就是几十种灰。

### 3. 视觉回归是像素级的

主题系统最容易的破法不是写错，而是**改了一处、忘了另一处**。所以每个示例在 4 种组合（亮/暗 × 标准/紧凑）下都有一张截图基线（弹出类示例先点开触发器再截，画布随内容伸缩），目前 1444 张，逐字节比对。

这也是这个项目最费工夫的部分：基线在 Windows 生成，跨平台字体栈不同，macOS / Linux 的像素必然不一致。现在非基线平台可以 `GOLDEN_TOLERANCE=1` 走**像素容差**比对（单通道差 > 32 才算不同、占比 ≤ 25% 通过），CI 的 `visual` 任务在 Ubuntu（预装 Noto CJK）与 macOS 上跑它，专门拦「控件没渲染出来 / 布局塌了」这类回归；像素级细节仍以基线平台为准。

## 三、Gallery 就是文档

105 个控件页、361 个可运行示例（桌面 Gallery；Web 预览排除仅桌面可用的 native 分组后为 86 页 / 337 示例），每个示例都是**真实源码**（`go:embed` 从 `samples/` 提取，编译不过就构建失败），在应用里可以：

- 实时切亮/暗、标准/紧凑、三档尺寸、全局字号；
- 并排对比两套主题或两种密度；
- 直接复制示例代码。

在线版本编译成 WebAssembly，静态文档站（<https://lishuangquan1987.github.io/mygo-antdesign/controls/>）把每页的截图与代码都渲染成可被搜索引擎索引的 HTML —— 纯 wasm 的站点抓不到内容，这是我踩过的坑。

## 四、设计 Token 不再是「只存在于代码里」

设计师要数值、前端要对齐，所以 Token 可以导出了：

```bash
make tokens    # tokens/light-standard.json、dark-*.json、tokens.css
```

```css
:root, .ant-light-standard {
  --ant-color-primary: #1677ff;
  --ant-color-text: rgba(0, 0, 0, 0.88);
  --ant-border-radius: 6;
}
.ant-dark-compact { --ant-border-radius: 4; --ant-font-size: 13; }
```

导出结果与 `ant.Light()` / `Dark()` / `WithDensity(Compact)` 逐字段一致，CI 会校验仓库里的 `tokens/` 没有过期。

## 五、和 Fyne / Gio 怎么选

| | mygo-antdesign | Fyne | Gio |
| --- | --- | --- | --- |
| 范式 | 保留模式（一次性视图 + 信号驱动重建） | 保留式（Widget 树 + 绑定） | 即时模式（低层） |
| 视觉基准 | Ant Design Token（antd 6 默认值） | Material 风格 | 自绘，无内置设计系统 |
| 控件数量 | 144 个构造函数 / 105 页示例（每个控件只有一个 antd 命名的入口；MyGo 独有控件集中在「原生补充」分组） | 较多，Material 语义 | 少，需自建 |
| 主题能力 | 运行时切亮暗 / 品牌色 / 双密度 + Token 导出 | 主题（Theme 接口） | 自行实现 |
| cgo | 无 | 无（移动端除外） | 无 |
| 适合 | 后台工具、上位机、IDE 风格应用 | 通用跨端（含移动） | 自绘要求高的场景 |

如果你的应用长得像「管理后台」，需要表格、表单校验、抽屉、密集的工具栏，还要支持紧凑模式，那 antd 的语义能省掉大量设计决策；如果你要的是移动端一致体验或完全自定义的视觉，Fyne / Gio 更合适。

## 六、快速开始

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.1  # 预发布期指定 tag；正式版后可 @latest
```

```go
package main

import (
	"github.com/egoist/mygo"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
)

type App struct {
	name  *ui.Signal[string]
	saved *ui.Signal[string]
}

func (a *App) View() {
	ant.Apply(ant.Light())
	c := ui.Current()

	col := ui.Column().Style(s.Padding(c.Theme().Space(6)), s.Gap(c.Theme().Space(3)))
	col.Children(func() {
		ant.TextInput(a.name, ant.Placeholder("项目名称"))
		ant.Button("保存", ant.Primary(), ant.OnClick(func() { a.saved.Set(a.name.Get()) }))
		ui.Dynamic(func() {
			if v := a.saved.Get(); v != "" {
				ant.Alert("已保存："+v, ant.AlertType(ant.StatusSuccess))
			}
		})
	})
}

func main() {
	app := &App{
		name:  ui.NewSignal(""),
		saved: ui.NewSignal(""),
	}
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title:   "mygo-antdesign demo",
			Width:   640,
			Height:  400,
			Content: ui.View(app.View),
		})
	})
	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
```

更多：[入门教程](../tutorial/01-getting-started.md)（3 个可编译程序）、[FAQ](../guides/faq.md)（Linux 字体 / Wayland / wasm 浏览器要求）、[v2 迁移台账](../design/15-v2-migration.md)（v1.x 从 MyGo 原生控件迁移的旧指南已归档于 [docs/08](../design/08-migration.md)）。

## 七、现状与坦白

- **稳定性**：v1.x 自 v1.0 起公开 API 已冻结（只增不删，废弃至少保留两个次版本）；v2.x 目前为预发布 `v2.0.0-rc.1`（依赖 MyGo `v1.0.0-beta.13`），在 MyGo 1.0 与 `v2.0.0` 正式发布前签名仍可能调整。两条线的导出面都由 apidiff 基线在 CI 中守卫；v1 的 0.x → 1.0 改名对照见已归档的 [迁移指南](../design/08-migration.md) §6，v2 迁到 MyGo 1.0 的约定见 [v2 迁移台账](../design/15-v2-migration.md)。
- 测试覆盖率约 92%（`ant` + `internal`，计入示例渲染测试），`gofmt` / `vet` / `golangci-lint` / 样式铁律 / 截图基线 / 竞态检测全部在 CI 里。
- 短板：英文文档还在补（README 有英文版，Godoc 注释以中文为主）；跨平台基线目前是容差守卫，不是逐字节。
- 不做的事：不 Fork MyGo、不引入 cgo、不伪造 Web 概念的同名控件（App / ConfigProvider）。

如果你正在用 Go 写「不像玩具」的桌面界面，欢迎试试，也欢迎从 [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue) 开始。

- 仓库：<https://github.com/lishuangquan1987/mygo-antdesign>
- 在线体验（wasm，约 6.6 MB）：<https://lishuangquan1987.github.io/mygo-antdesign/>
- 静态控件文档：<https://lishuangquan1987.github.io/mygo-antdesign/controls/>
- pkg.go.dev（v2）：<https://pkg.go.dev/github.com/lishuangquan1987/mygo-antdesign/v2/ant>
