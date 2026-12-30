# AGENTS.md

> 面向 AI 编码助手（Copilot / CodeBuddy / Claude Code 等）的项目指南。
> 修改本仓库代码前请先读完本文件与 `docs/design/06-development-plan.md` 的第 4 节；写控件时另读 `docs/design/07-samples-gallery.md`。

## 1. 项目是什么

`github.com/lishuangquan1987/mygo-antdesign` 是 [MyGo](https://github.com/egoist/mygo) 原生 UI（`package ui`）的 **Ant Design 风格控件库**。视觉与交互规范**对齐 antd v6.7.2**：改视觉/交互前先核对 antd 6.7.2 的实际行为（一致性审核台账见 `docs/design/11-antd-audit.md`）。目标：

1. 为 MyGo 原生控件提供 Ant Design 视觉与交互（换肤）。
2. 用 MyGo 的 Base / Element 补齐 antd 有而 mygo 无的控件。
3. 所有控件共用主题，支持运行时切换亮/暗、品牌色、密度。
4. 提供标准与紧凑两套密度（上位机 / IDE 场景）。
5. 每个控件配可运行示例（不同主题/尺寸/密度/状态），由 Gallery 展示。

当前状态：**`main` 是 v2 主线（预发布 `v2.0.0-rc.2`，基于 MyGo `v1.0.0-beta.19` 的保留模式 + 信号；模块路径 `…/v2/ant`）**；`release/v1` 是冻结的 legacy 维护线（基于 MyGo v0.11.1 的即时模式；审核与定稿台账见 `docs/design/13`、`14`，版本决策见 ADR 0003/0004）。`ant`（唯一包，控件 / 主题 / 缺口控件 / 图标的实现都在其中）、`samples/`、`gallery/` 均已落地（148 个控件构造函数、14 个示例分组 / 390 个示例片段 / 105 个控件页，桌面；Web/WASM 排除 native 为 86 页 / 357 片段）。**v1.x 导出 API 已冻结只增不删**；v2 在 `v2.0.0` 正式发布前仍可调整签名（需说明原因并重生成 `api/` 基线），正式版发布后遵守同样的冻结公约与 R1–R9。先读本文件、`docs/design/06-development-plan.md`（WBS 与进度）与 `docs/design/15-v2-migration.md`（v2 约定）再动手；文档中的「状态」列必须与代码一致，不要写成已完成。

> **v1/v2 不要混写**：`main` 上的代码与文档一律按 v2（`func()` 视图、`*ui.Signal[T]` / `ui.Set[K]`、`style` 属性、`ui.Current()`）编写；v1 的 `c *ui.Context`、`*T` 指针绑定、`ui.Local`、链式样式只属于 `release/v1` 分支与已明确标注「v1 归档」的历史文档。

## 2. 必须遵守的硬规则

### 2.1 样式铁律（违反会导致主题/密度切换失效）

1. **颜色只能来自主题**：控件内部一律用构建期取得并传入的主题（`t := ui.Current().Theme()` 的 `Text`、`TextMuted`、`Surface`、`Border`、`Accent`、`Danger`、`Warning`、`Success`、`Focus`、`Inverse` 等字段），或 `ant/variant.go` 的映射函数与 `ant/palette.go` 的色阶函数（`HoverColor` / `ActiveColor` / `BgColor` / `SelectionBg` …）。禁止在 `ant/` 的控件代码里写裸 `s.Hex("#...")` / `style.Hex`。Token 真源（`ant/preset.go`、`ant/palette.go`）、图标数据（`ant/icons_gen.go`）与下面登记的 `ant-mobile/cssbase.go` 像素基准例外是仅有的豁免。**已登记例外（2026-12-21 确认）**：`ant-mobile/cssbase.go` 集中存放 antd-mobile 组件级固定像素/阴影基准（`dip*`、`pureWhite` 等），由 `internal/check` 整文件豁免；其他 `ant-mobile` 控件仍须走 `MobileToken`，可直接用 `tok.FontSize*` 等表达的字号/颜色不得再写裸字面量。
2. **间距只能走主题度量**：所有 `Padding`/`Gap`/`Margin`/`Size` 用 `t.Space(n)` 或 `t.Rem(n)`，经 `el.Style(s.Padding(...), s.Gap(...))` 这类 `style` 属性传入，禁止裸像素字面量。1px 描边、焦点环宽度等视觉基准例外。
3. **状态样式集中管理**：hover / pressed / disabled / selected / focus 的颜色映射统一放 `ant/variant.go`，不要在每个控件里各写一套分支。
4. **主题单一真源**：控件只读上下文主题（`ui.Current().Theme()`，在构建期读取一次），不直接读 `AntToken`，不自行 `SetTheme`（主题切换由应用/theme 层负责）。

### 2.2 架构边界

- `ant/`：**唯一公开包**（其他模块只能导入它），目录与包名一致，**没有生成代码 / 转发层**——改导出符号不需要任何生成步骤。包内按职责分文件：
  - 与 MyGo 原生控件一一对应的换肤实现：`button.go` / `input.go` / `table.go` / `form.go` …
  - 缺口控件（antd 有 mygo 无）：`tree.go` / `upload.go` / `transfer.go` / `carousel.go` …
  - 主题：`theme.go` / `token.go` / `preset.go` / `bridge.go` / `export.go`，`AntToken` → `ui.Theme` 的唯一桥接层，含 `Apply`（全局）/`Sub`（局部 `ui.Themed`）
  - 图标：`icon.go` / `icons_gen.go`（由 `tools/genicons` 从 antd SVG 生成，勿手改）
  - 状态样式 `variant.go`（hover / pressed / disabled / selected 的颜色映射）
  - 跨类重名约定：图标常量与控件同名时加 `Icon` 前缀（`IconCalendar`、`IconUpload`）；接收 `*ui.SVG` 的构造函数叫 `SVGIcon`，`Icon` 留给 antd 内置图标。
- `internal/`：共享私有 helper（度量、填充色派生、静态检查、内化二维码、golden 比对），**不得依赖 `ant`**（否则循环导入）。
- `samples/`：按分类分组的示例源码（真实可编译代码，`go:embed` 提取片段）；分组注册清单统一在 `samples/alldemos/`（通用分组 `Common()` / `Web()`，桌面构建 `All()` 追加 native，Web/WASM 构建自动排除 native），`gallery/main.go` 调 `alldemos.RegisterAll()`。
- `gallery/`：示例展示应用，遍历注册表渲染；**不硬编码任何控件示例清单**。
- **禁止**跨控件硬编码颜色/间距，禁止控件之间循环依赖。

### 2.3 API 约定

- 函数式选项：`type XxxOption func(*config)`，如 `ant.Button("保存", ant.Primary(), ant.Size(ant.Small))`。
- **Option 体系统一（1.0 冻结公约）**：按钮、选择类、输入类共用一个 `ControlOption`（配置为
  `controlConfig`，只增字段不改语义）。同一语义的选项在所有这些控件上**同名可用**：
  `Size` / `Disabled` / `Loading` / `OnChange` / `Placeholder` / `AllowClear` / `AriaLabel` /
  `Invalid`。**禁止**再为某类控件另起平行的 Option 类型或加 `Control` / `Input` 前缀的同义
  选项（如 `ControlSize` / `InputSize` 均已删除）；新增控件有专属选项时直接加到 `controlConfig`
  并返回 `ControlOption`。Table / Modal / Drawer 等配置量大、语义独立的控件仍用各自的
  `XxxOption`。
- **参数规则**：只把「必要状态」（`*ui.Signal[T]` / `*ui.Set[K]` 信号、`label`、`columns`、`n`、`item` 回调）放位置参数，
  **最多 3 个**；可选的取值范围、步长、外观、行为一律走 Option（如 `NumberInput(v,
  ant.NumberRange(0, 100), ant.NumberStep(5))`、`Meter(72, ant.MeterRange(0, 200))`）。
  新增构造函数若需要第 4 个位置参数，说明该状态其实可选，应做成 Option。
- 控件返回 `ui.Element`，与 MyGo 1.x 组合方式一致。
- 有状态项用 `*ui.Signal[T]` / `*ui.Set[K]` 绑定（切片信号用 `ui.NewSignalFunc`，多选用 `ui.NewSet`）；控件内部自管状态也在控件函数内用 `ui.NewSignal` 创建（不能放在会重复执行的绑定/事件路径里）。v2 视图只运行一次，没有 `ui.Local` / 每帧轮询；v1.x（`release/v1`）才是 `*T` 指针绑定 + `ui.Local`。
- **1.0 冻结公约**（1.0 后新增控件同样遵守；依据 `docs/design/13` §四）：
  1. **原生同名同义控件用原生名与原生参数顺序**（如 `TextInput(v)`、
     `Breadcrumbs` 复数；v1.x 为 `TextInput(c, &v)`、`Rating(c, &n, max)`）；
     可选数据 / 行为降为 Option——这是 ant 对原生唯一的系统性放宽。
  2. **antd 独有控件用 antd 命名 + Option 风格**；原生无对应物时不硬造"原生味"名字。
  3. **位置参数 ≤3**，顺序：状态指针 → 必填数据 → 内容闭包。
  4. **事件回调一律走 Option**（`AnchorOnSelect` / `FloatOnClick` / `TourCurrent`），
     不作为位置参数；**内容闭包**（children 语义，如 `Modal(open, title, body)`、
     `Popover(anchor, open, body)`）保留在位置参数末尾。
  5. **标签 / 条目列表统一切片**（`[]string` / `[]XxxItem`），不随原生变参
     （原生 `Segmented(c, &i, "a", "b")` → ant `Segmented(v, []string{...})`），
     godoc 标注与原生的映射。
  6. **与原生同名但语义不同，godoc 必须显式声明差异**（如 `ToggleGroup`：原生是无选中态
     的开关按钮组，ant 是 antd Radio.Button 单选组）。
- 签名贴近 MyGo 原生（v2 如 `Button(label)`，v1.x 如 `Button(c, label)`），降低迁移成本；导出面受 `make api-check`
  守卫。v1.x 已冻结不做破坏性变更；v2 在 `v2.0.0` 正式发布前可调整（废弃仍走 `Deprecated:` 注释 + 保留两个版本）。
- **可见文案 / 朗读名必须走 `ant.Locale`**（默认文案在 `ant/locale.go`，`ant.SetLocale`
  可整体替换；`internal.Locale` 已迁入 `ant`，`internal/` 不再承载任何公开类型）；
  `internal/check` 会拦截控件代码里的非 ASCII 字符串字面量（排版符号
  `•••` / `…` / `→` 例外，见 allowedLiterals）。
- **语义状态共用 `ant.Status`**（StatusInfo / StatusSuccess / StatusWarning /
  StatusError）：Alert / Message / Notify / 输入校验态不再各自定义裸字符串；
  触发方式用 `ant.Trigger`（TriggerHover / TriggerClick）。
- **选项与 API 细则（1.0 定稿审核后增补，逐控件审核见 `docs/design/14-api-review-1.0.md`）**：
  1. **前缀**：控件专属选项必须 `<控件><属性>`（`DividerText` / `ModalOkText` /
     `TextAreaRows`），禁止 `With*` / `Opt` / `Option` 这类无信息前后缀，选项不得与
     构造函数同名（`PasswordInput()` 曾是选项）。例外：共享 `ControlOption`；按钮
     type 语法糖 `Primary` / `Dashed` / `ButtonText` / `ButtonLink` 与按钮语法糖
     `Danger` / `Ghost` / `Block`；`ThemeOption` 的 `With*` 系列（`WithDensity` /
     `WithPrimary` …，主题级修饰选项，不是控件选项）。
  2. **枚举**：选项名与枚举类型撞车时，类型加 `Kind` 后缀（`ButtonColorKind`，沿用
     `SizeKind` / `TextKind` 先例）；语义状态一律 `ant.Status`，不得另起 `XxxStatus`。
  3. **开关型选项**：默认关 → 无参 `Xxx()`；默认开 → `Xxx(b bool)`；由状态变量驱动、
     与 `Disabled` / `Loading` / `Invalid` 同级的开关保持 bool 形式，不得写成倒置的
     `HideXxx()` / `WithoutXxx()`。
  4. **内容闭包**：无返回值的 children 一律 `func()`（MyGo 惯例）；返回 `ui.Element`
     的构建闭包保持 `func(*ui.Context) ui.Element`。
  5. **尺寸与单位**：尺寸一律 `XxxSize(SizeKind)`；`*Width` / `*Height` / `*Size` /
     `*Gap` 类选项一律主题单位（`t.Space` 倍数），裸 DIP 须加 `DIP` 后缀。图标 /
     二维码 / 虚拟滚动等必须用 DIP 的选项带 `DIP` 后缀（`IconSizeDIP` /
     `QRCodeSizeDIP` / `TableVirtualHeightDIP`）。
  6. **共享选项承诺**：收 `ControlOption` 的控件，`Size` / `Disabled` / `Loading` /
     `OnChange` / `Placeholder` / `AllowClear` / `AriaLabel` / `Invalid` 必须生效；
     确不支持的须在 godoc 标注并登记到 `ant/option_matrix_test.go` 的适用矩阵；
     选择类控件不得另起平行的 `XxxOption` 复制这些同义项。
  7. **状态绑定**：有状态控件必须提供信号绑定（如 `Upload(files, …)`、
     `CollapseActiveKeys(keys)`，类型为 `*ui.Signal[T]` / `*ui.Set[K]`），位置顺序：信号 → 必填数据 → 内容闭包（v1.x 才是 `*T` 指针）。
  8. **nil 契约**：nil 选项一律跳过（统一经 `applyOptions`）；状态信号不可为 nil，
     在包级 godoc 声明一次。
  9. **同名异义**：与原生 `ui.X` 同名但签名或语义不同的控件（`Table` / `Badge` /
     `Combobox` / `Tree` / `Progress` …），godoc 首段必须声明差异。
- `SizeKind` 零值即 `SizeMiddle`（默认档）：新控件配置的 size 字段无需
  「未指定」标记或归一化；显式传 `Small` / `Large` 直接生效。
- **导出 API 兼容守卫（apidiff）**：`api/ant.txt`（公共包 ant）、
  `api/internal.txt`（经 `SizeKind = internal.SizeKind` 别名泄漏进公共面的
  internal 导出符号——实测 ./ant 比对不覆盖 internal 类型字段，须单独建基线）
  与 `api/ant-mobile.txt`（公共包 ant-mobile）
  是导出 API 的基线，CI 的 `API compatibility (apidiff)` job 与 `make api-check`
  会检出**不兼容变更**（删除导出 / 改签名 / 改类型 / 改结构字段）。
  新增导出（函数 / 类型 / 常量）不受影响；有意的破坏性变更（v1.x 已不允许；v2 在 `v2.0.0` 正式发布前允许）：
  运行 `make api-baseline` 重新生成基线，并在 PR 说明中注明变更原因。
  基线由固定版本的 apidiff 生成（版本绑定在 Makefile 的 `APIDIFF`），
  Go 版本必须与 go.mod 一致，否则导出数据格式漂移会误报。

### 2.4 v1.x（`release/v1`）与 v2（`main`）差异速查

| 方面 | v2（`main`，当前主线） | v1.x（`release/v1`，冻结维护） |
| --- | --- | --- |
| MyGo 依赖 | v1.x（当前 `v1.0.0-beta.19`，保留模式 + 信号） | v0.11.1（即时模式） |
| 模块路径 | `github.com/lishuangquan1987/mygo-antdesign/v2/ant` | `github.com/lishuangquan1987/mygo-antdesign/ant` |
| 视图 | `func()`，只运行一次 | `func(c *ui.Context)`，每帧运行 |
| 构造函数 | `ant.Button("保存", …)`，不接收 context | `ant.Button(c, "保存", …)` |
| 主题 | `ant.Apply(ant.Light())` / `ant.Sub(ant.Light())`；运行时切换需重建根视图 | `ant.Apply(c, ant.Light())` / `ant.Sub(c, ant.Light())` |
| 状态绑定 | `*ui.Signal[T]` / `*ui.Set[K]` | `*T` 指针 + `ui.Local` |
| 样式 / 事件 | `.Style(s.X(...))`、`OnClick(fn)` / `OnChange(fn)` 回调、`s.Hover` 等状态属性 | 链式样式方法、`Hovered()`/`Clicked()` 轮询 |
| 文档 | 本文件、README、docs/15 与未标归档的文档 | 已标「v1 归档」的 docs/08 及 docs/12–14 等历史记录 |

> 两条线不能在同一个二进制里混用；v2 的改动只提交到 `main`，v1 的修复只提交到 `release/v1`（并仅打 `v1.x.y` tag）。

## 3. 常用命令

```bash
# 运行 Gallery 示例应用（开发预览）
go run ./gallery

# 构建 Gallery 可执行文件
go build -trimpath -ldflags "-X main.version=dev" -o bin/gallery ./gallery

# 构建全部包
go build ./...

# 测试（含 Gallery 与逐示例截图基线）
go test -count=1 ./...

# 静态一致性检查（CI 门禁）
go run ./internal/check

# 重新生成图标（新增 antd SVG 后；参数为 svg 目录与输出文件）
go run ./tools/genicons <svg目录> ant/icons_gen.go

# API 兼容守卫：检查 ant 包相对基线 api/ant.txt 是否有不兼容变更（CI 门禁）
make api-check        # 或 go run golang.org/x/exp/cmd/apidiff@latest api/ant.txt ./ant

# 有意破坏 API 后重新生成基线（在 PR 说明中注明变更原因）
make api-baseline
```

> 可选：仓库根目录提供 `Makefile`（`make run` / `make build` / `make check` / `make baselines`）；Windows 可用 Git Bash/WSL 或直接执行上面的 go 命令。
>
> 前置：Go 1.27.3+（与 go.mod 下限一致）。

> **Go 版本下限禁止升级（硬规则）**：`main`（v2）与 `release/v1` 的 `go.mod` 必须固定为 **`go 1.27.3`**（与 MyGo `v1.0.0-beta.19` 的 `go.mod` 下限一致），`.github/workflows/ci.yml` 的最低版本矩阵与 `matrix.go` 条件也必须保持 `1.27.3`。**禁止**因 `govulncheck` 告警、标准库漏洞修复或依赖补丁提示而把 `go` 指令升回 `1.27.5`（或任何高于 `1.27.3` 的版本）；如需修复漏洞，优先用不抬高最低 Go 版本的依赖升级或代码规避。`go run ./internal/check` 已加入对应门禁，改动会被 CI 直接拦下；确需变更必须先取得维护者明确同意。

> MyGo 版本同样在 `go.mod` 中锁定（v2 主线当前 `v1.0.0-beta.19`，`release/v1` 线为 `v0.11.1`），勿随意升级，升级需跑全量视觉回归。

## 4. 开发工作流

1. 对照 `docs/design/02-widget-mapping.md` 或 `docs/design/03-gap-widgets.md` 确认控件归属与复杂度。
2. 按 `docs/design/06-development-plan.md` 第 4.3 节 DoD 检查表逐项实现。
3. **立即为该控件写示例**：在 `samples/<分组>/demo.go` 下写真实可编译示例（基础 + 主要变体 + 禁用 + 三档尺寸，见 `docs/design/07-samples-gallery.md` 第 4 节矩阵），并在 `samples/alldemos` 注册（通用分组加到 `Common()`；仅桌面可用的归入 `samples/native`，由 `alldemos_desktop.go` 纳入、Web 自动排除）；不要等到后期补写。
4. 示例（`samples/` / `gallery/`）是展示用应用代码，布局间距与色板/演示色值可直接用字面量；样式铁律（2.1）与 `internal/check` 约束的是库控件包 `ant/` 与 `ant-mobile/`。代码片段用 `// sample:xxx` 标记包起来供 `go:embed` 提取。
5. 生成或更新截图基线 `samples/testdata/golden/`，确保 4 种主题组合（亮/暗 × 标准/紧凑）通过。
6. **按第 5 节完成自测 → 提交 → 推送**；未通过自测不得提交，提交后必须推送。

## 5. 任务收尾：自测 → 提交 → 推送（强制）

> 每完成一个任务（无论大小），必须走完以下流程。这是硬要求，不是可选步骤。
> 判定标准：一个任务 = WBS 中的一个任务 ID（如 B1）或一个独立修复/文档变更。

### 5.1 自测（全部通过才算完成）

按顺序执行，任一失败先修复再继续：

```bash
gofmt -l .                    # 输出为空，否则先 gofmt -w
go vet ./...                  # 无报错
golangci-lint run             # 0 issues（版本必须与 CI 一致：v2.15.0，见 .github/workflows/ci.yml）
go test ./...                 # 全部通过
go run ./internal/check       # 样式铁律静态检查通过
go test ./gallery -run TestGalleryBaselines # 示例截图 diff 通过（改控件/主题/示例时必跑）
```

> `golangci-lint` 版本要与 CI 严格一致（当前 v2.15.0）：不同版本的默认规则集与
> 分析器实现不同，本地宽松/严格的假绿会让 CI 打回。装法（Windows）：
> 下载 GitHub Release 的 `golangci-lint-<版本>-windows-amd64.zip`，把其中的
> `golangci-lint.exe` 放进 `%GOPATH%\bin`（已在 PATH 上）；macOS/Linux 用
> `brew install golangci-lint` 或同样解压到 `$(go env GOPATH)/bin`。
> 也可用 `make lint`（等价于 `golangci-lint run ./...`）。

补充人工确认（按需）：

- [ ] 改了控件：在 Gallery 里目视该控件，确认侧栏可见、示例可切换主题/密度/尺寸。
- [ ] 改了主题或度量：跑一遍 4 种主题组合（亮/暗 × 标准/紧凑）截图，确认无遗漏旧色。
- [ ] 新增控件：确认 `samples/<分组>/demo.go` 示例已写，并在 `samples/alldemos` 注册。
- [ ] 新增依赖：确认为纯 Go、无 cgo，`go.sum` 已更新。

### 5.2 提交

- **一个任务一个提交**，不要把多个无关任务堆进一次提交；也不要一个任务拆成多次碎片提交。
- 先 `git add -A`，再提交；提交前用 `git status` 确认没有误纳入的文件（临时文件、截图大文件等）。
- 提交信息格式：`<type>: <中文描述>`，type 取 `feat` / `fix` / `docs` / `test` / `refactor` / `chore`。
  - 示例：`feat(ant): 实现 Button 六种变体及示例` / `fix(theme): 修正紧凑档焦点环偏移`。

### 5.3 推送

```bash
git push origin main
```

- 提交后**必须立即推送**到远端，不要留到本地积压多个提交。
- 推送失败（如临时 TLS/网络错误）先重试一次；仍失败则如实报告错误，**不要声称已推送成功**。
- 推送后用 `git status` 确认工作区干净、`origin/main` 与本地一致。

### 5.4 收尾顺序

```
实现 → 自测全绿 → git add → git commit → git push → 确认干净 → 报告结果
```

> 未完成自测就提交、或提交后不推送，都视为任务未完成。

## 6. 不要做的事

- 不要 Fork 或修改 MyGo 源码；本库是上层包装。
- 不要引入 cgo 依赖；保持纯 Go 交叉编译能力。
- 不要抬高 Go 最低版本（`go.mod` 的 `go` 指令与 CI 最低版本矩阵固定为 `1.27.3`，见 §3「Go 版本下限禁止升级」）。
- 不要写死任何颜色或间距（见 2.1）。
- 不要伪造纯 Web 概念的同名控件（App / ConfigProvider / Util）。
- 不要跳过截图回归与静态检查直接提交控件代码。
- 不要在 `main`（v2）里写 v1 API（`c *ui.Context` / `*T` 指针绑定 / `ui.Local` / 链式样式），也不要把 v2 代码或信号 API 写进 `release/v1`。
- 不要未自测就提交，或提交后不推送（见第 5 节）。
- 不要在文档中用占位图片 URL（如 example.com）；没有真实资源就用文字说明。

## 7. 关键文档索引

| 文件 | 用途 |
| --- | --- |
| `docs/design/01-feasibility.md` | 可行性、架构分层、风险（立项快照，v1 时期表述） |
| `docs/design/02-widget-mapping.md` | 原生控件 → antd 换肤映射表（v2 基线） |
| `docs/design/03-gap-widgets.md` | 缺口控件实现路径与优先级（0.x 时期清单快照） |
| `docs/design/04-theme-system.md` | Token 映射、运行时切换设计（v2 保留模式重建说明） |
| `docs/design/05-compact-density.md` | 双密度规范与数值表 |
| `docs/design/06-development-plan.md` | WBS、里程碑、时间线、DoD（§11 为历史版本记录） |
| `docs/design/07-samples-gallery.md` | 每控件示例的四维覆盖、Gallery 结构、代码片段与截图联动 |
| `docs/design/08-migration.md` | v1.x 迁移指南（已归档，仅 v1 历史参考） |
| `docs/design/15-v2-migration.md` | **v2 迁移台账**（保留模式 + 信号约定、进度、行为差异、发布模型） |
| `docs/design/10-checklist.md` | MyGo 原生控件 + antd 缺口控件的双清单打勾总览（新增控件先加 `[ ]` 再打勾） |
| `docs/design/11-antd-audit.md` | antd 6.7.2 一致性审核台账（v1.0 时期记录；部分旧结论已被 20 更正；API 示例为 v1 形态） |
| `docs/design/20-ui-ux-audit-v2.md` | v2 全控件 + Gallery 深度 UI/UX 审核：Round 1/2 结果、P0/P1 修复、接受边界、P2 backlog |
| `docs/design/12-api-usability-1.0.md` | 1.0 冻结前的 API 易用性建议（v1.0 定稿记录，已归档） |
| `docs/design/13-api-audit-mygo-alignment.md` | 逐控件 API 审核：对照 MyGo v0.11.1 原生 111 个构造函数（v1.0 定稿记录，已归档） |
| `docs/design/14-api-review-1.0.md` | 1.0 前逐控件通读审核台账（v1.0 定稿记录，已归档；规则 R1–R9 仍适用） |

## 8.功能完成的审核流程

- 互不影响的任务尽可能的采用多个子智能体并行执行以加快速度。

- 每完成一个小功能，先自我审查本次修改的代码是否有 bug，以及实现是否符合目标；确认没有问题后，才能进入独立审核。
- 自我审查通过后，启动一个没有上下文、未参与实现的子智能体，审查本次修改的代码。向它提供任务目标、相关文档、改动范围（包括提交或未提交差异）和验证结果，不传实现过程的上下文。
- 逐一核实子智能体发现的问题。属实就修改；复核后仍属实的意见不可忽略。不属实或超出目标范围的说明理由，不凭意见直接改动。修改后重新执行本流程。
- 审核确认没有问题后，才能开始下一个功能任务。
- 每次完整完成一个小功能后，提交并尝试推送代码（无论推送是否成功），然后进行下一个小功能。

## 9. 代码风格

- 遵循标准 Go 风格（`gofmt` / `go vet`）。
- 中文文档，代码注释用英文或中文均可，保持文件内一致。
- 提交信息用中文，格式：`docs: ...` / `feat(ant): ...` / `fix(ant): ...` / `feat(gallery): ...`。
