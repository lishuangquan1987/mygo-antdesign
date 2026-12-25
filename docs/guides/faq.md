# FAQ 与排障

按「安装 / 运行 → 平台 → 主题与样式 → 状态与 API → 在线预览 → 贡献」归类。没找到答案？请到 [Discussions](https://github.com/lishuangquan1987/mygo-antdesign/discussions) 提问，或提 [Issue](https://github.com/lishuangquan1987/mygo-antdesign/issues/new/choose)。

> **版本说明**：本仓库维护两条线——当前主线 **v2（MyGo v1.x 保留模式 + 信号，模块路径 `/v2/ant`，`main` 分支）** 与冻结的 legacy **v1.x（MyGo v0.11.1 即时模式，模块路径 `/ant`，`release/v1` 分支，仅打 tag 修复）**。除特别标注外，本文介绍 v2；两条线不能混进同一个二进制，选择与差异见 README 顶部双线说明与 [v2 迁移台账](../design/15-v2-migration.md)。

## 安装与运行

**Q：怎么安装？有 cgo 依赖吗？**
没有。这是一个普通 Go module，当前主线 v2：

```bash
go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.2  # 预发布期需指定 tag；正式版后可 @latest
```

只需这一个包。无 cgo，可直接交叉编译到 Windows / macOS / Linux（amd64、arm64）。仍在使用 MyGo v0.11.1 的旧项目请用 v1.x：`go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2`。

**Q：需要哪个 Go 版本？**
Go 1.27.3+。`main`（v2）的 `go.mod` 依赖 MyGo `v1.0.0-beta.14`；`release/v1` 线仍锁定 MyGo `v0.11.1`。Go 最低版本下限固定为 **1.27.3**，不因 `govulncheck` 或标准库漏洞修复而抬高（见 `AGENTS.md` §3 与 `internal/check` 门禁）。CI 同时测最低版本与最新稳定版。

**Q：要导入几个包？**
一个就够：`import "github.com/lishuangquan1987/mygo-antdesign/v2/ant"`。控件（`ant.Button`）、主题（`ant.Apply` / `ant.Light`）、缺口控件（`ant.Tree` / `ant.Upload`）、图标（`ant.Close` / `ant.Icon`）都在这个包里。v1.x 的导入路径是不带 `/v2` 的 `github.com/lishuangquan1987/mygo-antdesign/ant`。

实现与控件同在 `ant/` 一个包里（文件按职责分组：主题、换肤控件、缺口控件、图标），没有生成代码或转发层；只有度量、截图比对等共享 helper 位于 `internal/`，Go 的 internal 规则保证**外部模块无法直接导入**——对外只有 `ant` 一个包。跨包重名的图标常量加了 `Icon` 前缀（`ant.IconCalendar`、`ant.IconUpload`），接收 `*ui.SVG` 的图标构造函数名为 `ant.SVGIcon`（`ant.Icon` 留给内置图标常量）。

**Q：和 `github.com/egoist/mygo` 的版本有什么关系？**
本库是 MyGo 的上层封装，两条线对应两代 MyGo 引擎，**不能混用**：

- **v2.x（`main`，当前主线）**：要求 `github.com/egoist/mygo v1.x`（当前 `v1.0.0-beta.14`；MyGo 正式版 v1.0.0 发布后升级并重跑全量回归再发 `v2.0.0`）。
- **v1.x（`release/v1`，冻结维护）**：要求 `github.com/egoist/mygo v0.11.1`。

跨大版本 API 不兼容（v1 的 `func(c *ui.Context)` / 指针绑定 / `ui.Local` 在 v2 已改为 `func()` / `*ui.Signal[T]` / 样式属性）；请按项目的 MyGo 版本选线，不要在同一 `go.mod` 里混用两套 `ant`。

**Q：`go run ./gallery` 报缺少 X11 / Wayland 库？**
Linux 上 MyGo 原生窗口需要系统图形库。Debian/Ubuntu：`sudo apt install libx11-dev libxkbcommon-dev libwayland-dev`（运行时至少需要 `libx11-6`、`libwayland-client0`、`libxkbcommon0`）。无桌面的服务器可以跑单元测试（CI 在无显示器的 ubuntu-latest 上运行），但无法打开窗口。

**Q：Linux 上中文显示成方块？**
系统缺少 CJK 字体。安装 `fonts-noto-cjk`（Debian/Ubuntu）或 `noto-fonts-cjk`（Arch）即可，MyGo 使用系统字体栈。

**Q：macOS 提示"无法打开，因为无法验证开发者"？**
系统设置 → 隐私与安全性 → 允许，或执行 `xattr -dr com.apple.quarantine <可执行文件>`。这是未签名二进制的正常提示，Release 附件未做公证。

**Q：Release 附件怎么校验完整性？**
每个 Release 附带 `SHA256SUMS`：`sha256sum -c SHA256SUMS --ignore-missing`（macOS 用 `shasum -a 256 -c`）。

## 主题与样式

**Q：怎么切换暗色 / 紧凑密度 / 品牌色？**
在构建根视图前调用 `ant.Apply(ant.Light(ant.WithPrimary(s.Hex("#1677ff")), ant.WithDensity(ant.Compact)))`。同一窗口内并排不同主题用 `ant.Sub(ant.Dark())` 得到一棵子树。v2 视图只执行一次，运行时切换主题需要在事件回调里再次 `ant.Apply(...)` 并重建根视图（Gallery 用主题修订信号重建；见 [v2 迁移台账](../design/15-v2-migration.md)）。

**Q：能自动跟随系统亮暗吗？**
`ant.WithFollowSystem()` 会叠加系统强调色、高对比与文字缩放，**默认关闭**以保证品牌色忠实；系统亮暗的自动切换依赖 MyGo 暴露系统外观 API（见 [ADR 0002](../decisions/0002-apply-does-not-follow-system-accent-by-default.md)），目前请自行读取系统设置后选择 `Light()` / `Dark()`。

**Q：为什么控件里不能写 `style.Hex(...)`、`Padding(12)`？**
「样式铁律」：颜色只读主题（构建期 `t := ui.Current().Theme()`，控件内部经主题 / 派生 helper 取色）、间距只用 `t.Space(n)` / `t.Rem(n)`、样式经 `.Style(s.X(...))` 传入，否则主题切换会出现"漏网"的硬编码。`go run ./internal/check` 是 CI 门禁，会直接报错。

**Q：颜色 / 字号 / 圆角怎么自定义到 antd Token 级别？**
`ant.AntToken` 的字段都可直接改（见 [docs/04](../design/04-theme-system.md) 的 Token → `ui.Theme` 映射表），再用 `ant.Apply` 应用。

**Q：文案能换成英文吗？**
可以。`ant.SetLocale(ant.Locale{...})` 替换全部默认文案（确定 / 取消 / 暂无数据 / 共 N 条…）：先 `l := ant.DefaultLocale()` 取默认值、局部修改后再设回；`ant.CurrentLocale()` 返回当前生效的副本。

## 状态与 API

**Q：视图里的状态为什么不更新，或者输入框内容被重置？**
v2 的 `ui.View(func() { ... })` **只运行一次**，直接写在视图里的局部变量不会驱动刷新，需要用 `ui.NewSignal(初始值)` / `ui.NewSet(...)` 作为状态：

- 信号要在视图函数顶层或视图外创建（由调用方持有）；**不要**在每个会重复执行的 `ui.Dynamic` / `ui.Show` / 事件回调内部现场 `NewSignal`，否则重建时会创建新信号、丢掉原值。
- 视图里直接写的 `if` / `for` 只会计算一次；随信号变化的内容要用 `ui.Show` / `ui.Dynamic` / `ui.For`。
- 有状态控件把信号传进去即可（`ant.TextInput(name)`、`ant.Checkbox(checked, "记住我")`）；v2 没有 `ui.Local`，也不再每帧轮询视图。

v1.x（即时模式）是另一套模型：视图每帧重新执行，状态放 `View` 外，组件内部小状态用 `ui.Local(el, key, init)`（见 [v1 归档迁移指南](../design/08-migration.md)）。v2 的示例见 [入门教程](../tutorial/01-getting-started.md) §0。

**Q：构造函数为什么有的用位置参数、有的用 `Option`？**
约定：**必要状态**（如 `*ui.Signal[T]` / `*ui.Set[K]` 信号、`label`、`columns`）走位置参数（最多 3 个，顺序：信号 → 必填数据 → 内容闭包），**可选外观 / 行为一律走 `Option`**（`ant.Primary()`、`ant.OnClick(...)`）；按钮、选择类、输入类共用同一个 `ControlOption`，同义选项（`Size` / `Disabled` / `Loading` / `OnChange` / `Placeholder` / `AllowClear` / `AriaLabel` / `Invalid`）在所有这些控件上同名可用。v1.x 的位置参数是 `c *ui.Context` 加 `*T` 指针，其余约定相同。

**Q：API 稳定吗？能用于生产吗？**
按版本线区分：

- **v1.x（`release/v1`）**：自 v1.0 起公开 API **冻结**，只增不删、签名与语义不变；废弃以 `Deprecated:` 注释标记并至少保留两个次版本；v1 生产可用。
- **v2.x（`main`，当前主线）**：目前是预发布 `v2.0.0-rc.2`，依赖 MyGo `v1.0.0-beta.14`；在 MyGo 1.0.0 与 `v2.0.0` 正式发布前签名仍可能调整，**暂不建议用于生产**。导出面由 `api/ant.txt` 基线与 apidiff（`make api-check`）在 CI 中守卫；正式版发布后按与 v1 相同的语义化版本规则维护。

`internal/` 在任何版本都不承诺兼容。

**Q：有性能基准吗？**
有。`go test -bench . ./ant` 包含 Select 1k 行、Table 1k 行（含虚拟滚动）、Input、Skeleton、图标 SVG 解析等基准。

## 在线预览与文档

**Q：在线预览需要什么浏览器？**
wasm 以 gzip 分发并在浏览器端用 `DecompressionStream` 解压：Chrome / Edge 80+、Firefox 113+、Safari 16.4+。首次加载约 6.6 MB（加载页显示进度条与已下载 MB），之后走浏览器缓存。

**Q：在线预览为什么没有「原生补充」这类示例？**
它们依赖系统对话框、托盘等桌面能力，wasm 无法运行。示例分组统一由 `samples/alldemos` 维护：桌面构建通过 `alldemos_desktop.go` 纳入 native 分组，Web/WASM 构建使用 `alldemos_web.go`（`js && wasm` 构建标签）自动排除，无需手工开关。这些控件的截图与示例代码仍完整收录在[静态文档页](https://lishuangquan1987.github.io/mygo-antdesign/controls/)（静态文档按桌面注册表生成全部 105 页）。

**Q：还能再减小 wasm 吗？**
已实测：`-ldflags "-s -w"` 无变化（MyGo 的 web 构建已剥离符号，29.98 MB → 29.98 MB）；TinyGo 暂不可行（Go 运行时/反射与 MyGo 的渲染管线依赖标准库行为，编译通过也无法保证渲染一致）。剩下的体积主要是 Go 运行时与 Web 端 86 个控件页 / 356 个示例的示例代码（native 分组已在 Web 构建排除），进一步缩减需按页拆包，收益与复杂度不划算。

**Q：页面左下角的版本号是什么？**
当前部署的构建版本（Release 的 tag），用来确认线上是不是刚发布的版本。发布 Release 或手动触发部署后会同步更新。

**Q：预览和安装包会版本不一致吗？**
不会。同一个 Release 工作流既上传安装包也重新部署预览站，且都基于同一个 tag 的代码。v1 旧版预览归档在 `/v1/`，由最新 `v1.x.y` tag 重建，与 v2 根路径互不覆盖。

**Q：为什么静态文档页里的截图是亮色的？**
静态页取的是 Windows 基线平台的「亮色 × 标准」截图；暗色 / 紧凑效果请点「在浏览器中交互体验」切换查看。

## 贡献

**Q：新增一个控件要做什么？**
实现（遵守样式铁律 + v2 信号约定，见 [AGENTS.md](../../AGENTS.md) 与 [docs/15](../design/15-v2-migration.md)）+ `samples/` 示例（`// sample:xxx` 标记，代码即示例）+ 单元测试 + 截图基线，四者缺一不可，详见 [docs/07](../design/07-samples-gallery.md)。新示例在 `samples/alldemos` 注册（通用分组放 `Common()`，仅桌面可用的归入 `samples/native`）。

**Q：我不是 Windows，改了视觉怎么更新截图基线？**
基线在 Windows 逐字节比对（`samples/testdata/golden/controls/manifest.json` 记录平台）；其他平台默认只渲染不比对，设 `GOLDEN_TOLERANCE=1` 可做像素容差比对（发现布局坍塌 / 空白渲染这类粗粒度回归，CI 的 `visual` 任务已默认开启）。像素级基线仍请在 Windows 上运行 `make baselines` 更新并提交 PNG，或在 PR 里说明由维护者重拍。

**Q：提交 PR 前要跑什么？**
`make check`（gofmt / vet / lint / test / 样式铁律）。首次参与请先看 [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue)。
