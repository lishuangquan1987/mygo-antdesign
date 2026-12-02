# FAQ 与排障

按「安装 / 运行 → 平台 → 主题与样式 → 状态与 API → 在线预览 → 贡献」归类。没找到答案？请到 [Discussions](https://github.com/lishuangquan1987/mygo-antdesign/discussions) 提问，或提 [Issue](https://github.com/lishuangquan1987/mygo-antdesign/issues/new/choose)。

## 安装与运行

**Q：怎么安装？有 cgo 依赖吗？**
没有。这是一个普通 Go module：`go get github.com/lishuangquan1987/mygo-antdesign/internal/widgets@latest`，按需再拉 `theme` / `extra` / `icon`。无 cgo，可直接交叉编译到 Windows / macOS / Linux（amd64、arm64）。

**Q：需要哪个 Go 版本？**
Go 1.27.3+（下限由依赖 MyGo v0.11.1 的 `go.mod` 决定）。CI 同时测最低版本与最新稳定版。

**Q：要导入几个包？**
一个就够：`import "github.com/lishuangquan1987/mygo-antdesign/ant"`。控件（`ant.Button`）、主题（`ant.Apply` / `ant.Light`）、缺口控件（`ant.Tree` / `ant.Upload`）、图标（`ant.Close` / `ant.Icon`）都在这个包里，`go get …/ant@latest` 一条命令即可。

实现包（`widgets` / `theme` / `extra` / `icon`）全部位于 `internal/` 下，Go 的 internal 规则保证**外部模块无法直接导入**——对外只有 `ant` 一个包。跨包重名的图标常量加了 `Icon` 前缀（`ant.IconCalendar`、`ant.IconUpload`），原 `widgets.Icon`（收 `*ui.SVG`）改名为 `ant.SVGIcon`。

**Q：和 `github.com/egoist/mygo` 的版本有什么关系？**
本库基于 MyGo 的 `ui` 包 API，`go.mod` 锁定了经过验证的 MyGo 版本（当前 v0.11.1）。如果你的项目依赖了更老或更新的 MyGo，请以本库 `go.mod` 为准（`go mod tidy` 会取两者中较高的版本）；跨大版本可能出现 API 不兼容，欢迎提 Issue。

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
根布局前调用 `theme.Apply(c, theme.Light(theme.WithPrimary(ui.Hex("#1677ff")), theme.WithDensity(theme.Compact)))`。同一窗口内并排不同主题用 `theme.Sub(c, theme.Dark())` 得到一棵子树。运行时切换只需换传入的 Token。

**Q：能自动跟随系统亮暗吗？**
`theme.WithFollowSystem()` 会叠加系统强调色、高对比与文字缩放，**默认关闭**以保证品牌色忠实；系统亮暗的自动切换依赖 MyGo 暴露系统外观 API（见 [ADR 0002](../decisions/0002-apply-does-not-follow-system-accent-by-default.md)），目前请自行读取系统设置后选择 `Light()` / `Dark()`。

**Q：为什么控件里不能写 `ui.Hex(...)`、`Padding(12)`？**
「样式铁律」：颜色只读 `c.Theme()`、间距只用 `t.Space(n)` / `t.Rem(n)`，否则主题切换会出现"漏网"的硬编码。`go run ./internal/check` 是 CI 门禁，会直接报错。

**Q：颜色 / 字号 / 圆角怎么自定义到 antd Token 级别？**
`theme.AntToken` 的字段都可直接改（见 [docs/04](../design/04-theme-system.md) 的 Token → `ui.Theme` 映射表），再用 `theme.Apply` 应用。

**Q：文案能换成英文吗？**
可以。`ant.SetLocale(...)` 替换全部默认文案（确定 / 取消 / 暂无数据 / 共 N 条…），见 `internal.Locale`。

## 状态与 API

**Q：输入框每帧被清空？**
你把状态变量定义在 `ui.View` 回调里面了。即时模式每帧重新调用 `View`，局部变量会被重建。把状态放到 `View` 外（闭包变量或结构体字段），组件内部的小状态用 `ui.Local(el, key, init)`。详见 [教程 §0](../tutorial/01-getting-started.md#0-核心概念view--fstate)。

**Q：构造函数为什么有的用位置参数、有的用 `Option`？**
约定：**必要状态**（如 `&value`、`label`、`columns`）走位置参数，**可选外观/行为**走 `Option`（`ant.Primary()`、`ant.OnClick(...)`）。0.x 期间可能调整，破坏性变更记录在 CHANGELOG「变更」小节。

**Q：0.x 版本能用于生产吗？**
可以，但请锁定版本（`@v0.x.y`）并在升级前看 CHANGELOG。补丁版本不改公开 API；`internal/` 不承诺兼容。

**Q：有性能基准吗？**
有。`go test -bench . ./widgets ./extra ./icon` 包含 Select 1k 行、Input、Skeleton、图标解析等基准。

## 在线预览与文档

**Q：在线预览需要什么浏览器？**
wasm 以 gzip 分发并在浏览器端用 `DecompressionStream` 解压：Chrome / Edge 80+、Firefox 113+、Safari 16.4+。首次加载约 5.3 MB（加载页显示进度条与已下载 MB），之后走浏览器缓存。

**Q：在线预览为什么没有「原生补全」这类示例？**
它们依赖系统对话框、托盘等桌面能力，wasm 无法运行。构建时用 `WEB_EXCLUDE_NATIVE=true`（Release 默认）排除：gzip 7.0 MB → 5.3 MB（-24%）。这些控件的截图与示例代码在[静态文档页](https://lishuangquan1987.github.io/mygo-antdesign/controls/)里完整可查。

**Q：还能再减小 wasm 吗？**
已实测：`-ldflags "-s -w"` 无变化（MyGo 的 web 构建已剥离符号，29.98 MB → 29.98 MB）；TinyGo 暂不可行（Go 运行时/反射与 MyGo 的渲染管线依赖标准库行为，编译通过也无法保证渲染一致）。剩下的体积主要是 Go 运行时与全部 99 页示例代码，进一步缩减需按页拆包，收益与复杂度不划算。

**Q：页面左下角的 `v0.x.y` 是什么？**
当前部署的构建版本，用来确认线上是不是刚发布的版本。发布 Release 或手动触发部署后会同步更新。

**Q：预览和安装包会版本不一致吗？**
不会。同一个 Release 工作流既上传安装包也重新部署预览站，且都基于同一个 tag 的代码。

**Q：为什么静态文档页里的截图是亮色的？**
静态页取的是 Windows 基线平台的「亮色 × 标准」截图；暗色 / 紧凑效果请点「在浏览器中交互体验」切换查看。

## 贡献

**Q：新增一个控件要做什么？**
实现（遵守样式铁律）+ `samples/` 示例（`// sample:xxx` 标记，代码即示例）+ 单元测试 + 截图基线，四者缺一不可，详见 [AGENTS.md](../../AGENTS.md) 与 [docs/07](../design/07-samples-gallery.md)。

**Q：我不是 Windows，改了视觉怎么更新截图基线？**
基线在 Windows 逐字节比对（`samples/testdata/golden/controls/manifest.json` 记录平台）；其他平台默认只渲染不比对，设 `GOLDEN_TOLERANCE=1` 可做像素容差比对（发现布局坍塌 / 空白渲染这类粗粒度回归，CI 的 `visual` 任务已默认开启）。像素级基线仍请在 Windows 上运行 `make baselines` 更新并提交 PNG，或在 PR 里说明由维护者重拍。

**Q：提交 PR 前要跑什么？**
`make check`（gofmt / vet / lint / test / 样式铁律）。首次参与请先看 [`good first issue`](https://github.com/lishuangquan1987/mygo-antdesign/labels/good%20first%20issue)。
