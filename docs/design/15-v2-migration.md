# 15 · v2 迁移到 MyGo 1.0（工作台账）

> 目标：`next/v2`（2026-12-17 已合并入 `main`）把 `ant` 从 MyGo **v0.11.1（立即模式）** 迁移到 **MyGo v1.0
> （保留模式 + 信号）**；v1 线继续留在 `release/v1`（依赖 MyGo v0.11.1）。
> 本文记录迁移约定、进度与遗留项，状态必须与代码一致。

## 1. 基线与工具

- 依赖：`github.com/egoist/mygo v1.0.0-beta.19`（目前模块代理上最新的 1.x 预发布；
  v1.0 正式版发布后只需升级 `go.mod` 并复跑全量回归）。
- 模块路径：`github.com/lishuangquan1987/mygo-antdesign/v2`（Go 的语义化版本规则要求；
  2026-12-17 已切换：全仓 142 个 Go/go.mod 文件的模块路径与 docs/tutorial 示例统一改为 `/v2`，
  v1.x 保持**无主版本后缀**的 `github.com/lishuangquan1987/mygo-antdesign`）。Go 只允许
  v2 及以上的模块使用 `/vN` 后缀，`/v1` 不是合法模块路径（`go` 报错：*major version
  suffixes … are only allowed for v2 or later*）；因此两条线的导入路径是
  `.../mygo-antdesign/ant`（v1.x）与 `.../mygo-antdesign/v2/ant`（v2.x）。
  当前已在 `main` 打预发布 tag **`v2.0.0-rc.2`**（2026-12-18，打 tag 时依赖 MyGo v1.0.0-beta.13；main 后续已升级至 v1.0.0-beta.19）；
  正式 `v2.0.0` 待 MyGo 1.0 正式版发布、升级依赖并复跑全量回归后再打（预发布 tag 不会被
  `@latest` 当作稳定版）。`v2.0.0-rc.1` 的 tag 树含非 ASCII 基线文件名，无法经模块代理打包，
  已由 `v2.0.0-rc.2` 取代（见 §3.5）。
- 官方工具：`mygo migrate-ui -write .`（MyGo v1.0.0-beta.19）。
  - 已对全仓 124 个 Go 文件执行，机械改写 1 处，剩余手工 TODO 1858 条（迁移后）。
  - **上游工具 bug（已绕开）**：`Theme.Space(n)` 与项目自有的 `ant.Space(c, …)` 同名，
    beta.13 的迁移器按「函数名」查上下文参数，把 `t.Space(2)` 的 `2` 当成 context 丢掉
    （全仓 680 处）。处理：复制 MyGo 源码到临时目录，仅修改
    `internal/uimigrate/migrate.go`——`own`（本包带 context 的函数）只对直接标识符调用
    生效，方法调用不再按同名函数删参；用该修补副本重新从干净基线迁移（`mygo-fixed.exe`）。
    该修补只影响工具、不改 MyGo 模块依赖。
- 迁移文档：`$(go env GOMODCACHE)/github.com/egoist/mygo@v1.0.0-beta.19/docs-zh/ui/migration.md`。

### 升级 MyGo 依赖的检查清单（正式 v1.0.0 发布后照此执行）

`go.mod`、`go install/run .../cmd/mygo@<版本>`、Makefile 的 `MYGO_VERSION` 等多处
都写死了 MyGo 版本，漏改任意一处会出现「本地工具版本 ≠ 依赖版本」的漂移
（`go run ./internal/check` 会校验这些位置一致）：

1. 改 `go.mod` 的 `github.com/egoist/mygo` 版本并 `go mod tidy`；
2. 同步 `Makefile` 的 `MYGO_VERSION`、`.github/workflows/{ci,preview,release}.yml`
   中的 `cmd/mygo@v...`；`go run ./internal/check` 通过即表示无遗漏；
3. `go test ./... -count=1`、`go test -race ./ant ./internal -count=1`、
   `go run ./internal/check`、`go vet ./...`、`mygo vet .` 全绿；
4. 重跑视觉回归（`make baselines` 两次稳定复跑）并按需更新基线；
5. 核对 MyGo 新增导出控件是否已有 ant 封装（见 §1.6 清单的复核方式），
   运行 `go test ./tools/docsite` 确认统计数字与文档一致。

## 2. v2 代码约定（所有控件改写必须遵守）

1. 构造函数不再接收 `c *ui.Context`（迁移器已完成）；内部需要窗口服务时用
   `c := ui.Current()`，只在该控件函数体（视图创建时）或事件处理器里调用。
2. 所有样式走 `github.com/egoist/mygo/style`（建议别名 `s`）：`el.Style(s.X(...), …)`；
   不再有链式样式方法（`.Background` / `.Border` / `.Padding` …）。
3. 交互状态用样式属性：`s.Hover(s.Background(...))`、`s.Pressed(...)`、
   `s.Disabled(...)`、`s.Focused(...)`；不再轮询 `Hovered()` / `Pressed()`。
4. 事件用 `.OnClick(func(){ … })`、`OnChange`、`OnSubmit`、`OnHover` 等；
   不再轮询 `Clicked()` / `Changed()` / `Submitted()`。`Disabled` / `Loading` 守卫在
   回调内判断（`if !guard { … }`），避免禁用态仍触发回调。
5. 有状态绑定（输入、勾选、选择、开关、滑块、分页、当前步、侧栏选中……）改为
   `*ui.Signal[T]`（`ui.NewSignal(initial)` 由调用方创建并持有）。控件内部自管状态
   （折叠展开、分页页码、分隔条位置、轮播当前页等）用控件函数内创建的
   `ui.NewSignal` 代替 `ui.Local`；不能在绑定/事件处理器的再次执行路径中创建信号。
6. 旧 `ui.Selection` / `ListState` / `GridState` / `ui.List(c, &state, n, row)` 等
   使用 MyGo 1.0 的数据驱动签名（`ui.List(items, key, row)`，`.Select(sig)` /
   `.SelectMany(set)`）；按需改写控件 API 并在 godoc 记录。
7. 颜色、间距仍遵守 AGENTS.md 2.1 样式铁律：只能来自主题 / `internal` helper / 色板；
   用 `s.` 的属性函数写。主题切换的完整动态性（`s.Palette` / `s.Dynamic`）在基础
   可运行后再统一推进，当前先保持与 v1 相同的取值。
8. 中文注释保留；删掉迁移器留下的 `// TODO(mygo 1.0): …` 注释并真正实现或用 v2 文档
   说明替代；不再保留批量 TODO。
9. 不改 MyGo 依赖源码；不改 `release/v1` 分支；不修改自己负责范围外的文件。

## 3. 进度（非测试源码）

- [x] `internal/popup.go`（`PopupPanel` 改为 `Style(s.Padding… s.Shadow…)`）
- [x] `ant/` 全部 51 个非测试源码文件（含 `theme.go` / `button.go` / `control.go` /
  `trigger.go` / `icon.go` 与 5 个并行分组）：**`go build ./ant` 通过，非测试源码
  `TODO(mygo 1.0)` 计数 0**（2026-12-17）
- [x] `samples/` 14 个 `demo.go`：逐一改写为 `func()` 视图 + `ui.NewSignal`/`ui.NewSet`；
  全部示例包 `go build` 通过，`samples/*/demo.go` 的 `TODO(mygo 1.0)` 为 0（2026-12-17）
- [x] `ant/*_test.go`（4 组并行迁移）：全部测试编译通过；`go test ./ant -count=1` **全绿**
  （含 4 个 theme/form 测试按 v2 语义改为 `c.Theme()` 具体值、`NewTesterWith` 偏好、信号依赖）
- [x] `samples/` 根测试（`golden_test.go` / `all_test.go` / `animated_test.go` / `pages_test.go`）
  与 `samples/button`、`samples/typography`、`tools/visualcheck`：编译通过，非截图测试全过；
  骨架动画改为断言持续动画（v2 的 `SkeletonActive` 真正运行无限呼吸）
- [x] `gallery/` 源码迁移：`go build ./gallery`、`GOOS=js GOARCH=wasm go build ./gallery` 通过；
  状态信号化、主题/密度/品牌/字号通过 `ui.Watch + themeRev + DynamicOn` 重建根生效；25 项仓外冒烟全过
- [x] `tools/docsite` 与 `docs/tutorial`：v2 构造器统计口径（139）与 coverage 守卫修正，
  教程示例改 v2；`go test ./tools/docsite ./docs/tutorial` 通过
- [x] 模块路径 `/v2` 切换（见 §1）；`go build ./...` 通过
- [x] `gallery/*_test.go` 迁移（10 个文件）：编译 0 错误；22 项非基线测试 PASS；
  审计截图/结构测试在临时目录全量跑通；Gallery 4 张基线重生成并二次稳定复跑
- [x] API 基线 v2（`api/ant.txt`、`api/internal.txt`，固定版 apidiff 重新生成）与
  CHANGELOG `[2.0.0]`、`mygo.json` 2.0.0
- [x] CI / 发布 / Pages / Homebrew / Scoop 双线改造（ADR 0004 方案 A；`release.yml` 硬守卫
  `v2.*`，v1 归档预览在 `/v1/`，CI push 分支为 `main` 与 `release/v1`）
- [x] README（英/中）v1/v2 使用说明与 MyGo 版本对照（含 v2 Quick start、Install、Theming 改造）
- [x] 全量视觉基线重生成（v2 基线）与两次稳定复跑：逐示例 1412 张两次独立渲染
  逐字节一致后替换；Gallery 4 张与 docs/images 重生成；RemoteImage 截图固定为
  不可达地址的占位图，消除外网/调度时序漂移

### 3.0 收尾自测记录（2026-12-17，next/v2；该分支随后合并入 main）

- `gofmt -l .`：空；`go vet ./...`：通过；`golangci-lint run`（v2.15.0）：**0 issues**
- `go run ./internal/check`：样式铁律通过；`go run ./tools/tokens -out tokens -check`：6 个文件最新
- `go test -count=1 ./...`：**全绿**（ant / docs/tutorial / gallery / internal / samples /
  samples/button / samples/typography / tools/docsite / tools/package / tools/pkgmeta / tools/tokens）
- `go build ./...`、`GOOS=js GOARCH=wasm go build ./gallery`：通过
- 固定版 apidiff 对 `api/ant.txt`、`api/internal.txt`：无不兼容变更
- 环境限制：本机 `go test -race` 因缺 cgo `stddef.h` 无法运行；Windows 下 Makefile 的
  `/tmp` 路径不适用（CI Ubuntu 正常），`make api-check` 用等价直接命令验证

### 3.1 已确认的 v2 行为差异（相对 v1，需写入迁移指南）

- 选择类 `AllowClear` 恒为「有值即显示清除按钮」（不再依赖悬停/焦点轮询；
  `selectClearVisible` 恒 true），触屏同样可达。
- 控件的 `options / groups / nodes / suggestions / items` 等切片参数是创建时静态数据；
  调用方原地改切片不会刷新控件，需要 `ui.Dynamic` 重建或后续改为信号入参。
- `OnChange` 只在值真正变化时触发；`Segmented` / `ToggleGroup` 重复点击已选项不再回调。
- `FormItem` 错误/帮助文案由 `ui.NewMemo` + `ui.Show` 实时更新；子控件（输入 / 选择 /
  取色 / 日期等）的校验描边通过 `formItemInvalidState.live` + 元素 `Invalid` 状态 /
  `s.Dynamic` 实时跟随，校验通过后恢复常规描边。
- `Breadcrumbs` 的 `Href` 统一经 `c.OpenURL`（`c.Router()` 已移除）；站内跳转由调用方
  在条目 `OnClick` 中使用自己的 router；`BreadcrumbItem.Menu` 改为真正的悬停菜单。
- `Link` 同样 `OnClick → cfg.onClick → c.OpenURL(url)`；站内路由请用原生 `ui.Link` 或自建。
- `Table`/`List`/`Tree` 改为 MyGo 1.0 数据驱动；Table 私有分页器不依赖 nav 的 Pagination。
- `GridView` 改为泛型数据驱动（旧 `ui.GridState` 选择能力不保留）；`FindBar` 自绘 ant 外观；
  `Modal` 的 `OnCancel` 只在用户取消（按钮 / 遮罩 / Esc）时触发，程序化 `open.Set(false)` 不触发。
- `Carousel` 箭头贴齐页面内缘（原半出边缘在新 Tester 下中心不可点）；`CollapseActiveKeys`
  需整个替换切片信号；`Tabs/Steps/Pagination/Sidebar/Split` 等受控状态改收 `*ui.Signal`。
- `Col(span)` 每列最多占行宽的 span/24（antd Col 语义）：单独的 `Col(12)` 是半行、两个 `Col(6)`
  各占四分之一，不再随兄弟列之和放大成整行；需要整行请传 `Col(24)`（2026-12-21 起）。

### 3.2 视觉基线与已知差异（v2 相对 v1）

迁移后 v2 渲染与 v1 基线的差异（2026-12-17 全量 1412 张对比）按根因归类：

- **已修复到逐字节/接近一致**：Alert/Tour/Notification/FindBar 的 `ui.Show` 父级挂载
  （此前留下空 host 子项导致 Column 多出 gap/顶部偏移）、Pagination 快跳输入被原生最小宽度
  撑宽（480→640px）、小档 TextInput 上下描边被内层遮住、SelectMulti 禁用态灰底、
  Drawer 面板缺少 4px 外围内距、List 行 `RowStyle` 被 `SelectionColor` 重置（行高 22→antd 46）。
- **MyGo 1.0 原生控件/渲染差异（上层不改依赖）**：`Calendar` / `DatePicker` 弹层高度（+7px 与行高微差）、
  `ColorPicker` 面板高度（+8px）、`Image`/SVG 预览缩略图栅格化、`GridView` 默认布局、
  `Tooltip` 阴影/文字度量、弹层阴影绘制、`Markdown`/`ChartPlot`/`RichTextEditor`/`CodeEditor`
  的光栅化微差。这些随 MyGo 1.0 正式版可能再收敛；v2 基线以当前锁定版本为准。
- **交互/步骤差异**：`选择控件/多选与可搜索` 的 v1 基线呈现的位置与 v2 Tester 的
  `combo:0` 命中选择器/弹层阴影范围不同（v2 弹层宽度仍与触发器对齐，见 Tester 探针）；
  `Button/加载中`、`反馈/进度条` 等状态截图因 v2 输入步骤推进 16ms 与动画时钟语义略变。
- **v2 有意行为差异**：选择/输入类 AllowClear 有值恒显（部分旧示例无 hover 时多出 ×）、
  骨架动画真正运行、Carousel 箭头贴内缘、Modal 确认态等。

基线重生成规则：`samples/testdata/golden/controls` 按新代码全量重渲染（GOLDEN_OUT），两次
独立渲染逐字节比对一致后替换并保留 `manifest.json`；文件名由 `internal/golden.ControlFile`
统一生成 ASCII 名；Gallery 级 4 张基线在 `samples/testdata/golden`（与逐示例基线同目录，`gallery-*.png` + `manifest.json`）。
旧基线只在 `release/v1` 保留，两分支各自比对各自基线。

#### 3.3 控件完整性复核（2026-12-17，v2.0.0-rc.1 之后）

- 导出 API 逐项对照 v1：144 个构造函数、全部 Option 构造函数与示例（14 分组 / 361 片段 /
  105 控件页）两线一一对应；仅 `GridView` / `List` / 信号绑定等按 MyGo 1.0 数据驱动签名
  重构，无缺失控件。
  （2026-12-25 全控件 UI/UX 审核与 Round 3 后为 148 个构造函数 / 390 片段 / 105 页，见 [20](20-ui-ux-audit-v2.md)。）
- **MyGo v1.0 新增控件复核补齐（对照当时 v1.0.0-beta.14 导出面；beta.19 复核见 §3.6）**：补齐 5 个 v1.0 才有原生对应物的
  控件封装与示例——`DateRangeInput`、`RangeCalendar`、`OneTimeCodeInput`、
  `ShortcutRecorder`、`PreviewCard`（均带 godoc、选项、单测、Gallery 页与 4 组合截图基线）；
  其余 v1.0 新原语（`MultiSelect` / `ScrollView` / `ProgressBar` / `ToolbarOverflow` / `Spans` /
  `TabPanels` / `Themed`）已由既有 antd 形态入口或 `ui` 原语覆盖（见 `docs/design/10-checklist.md` §1.6）。
- 补齐 v2 唯一剩余的校验响应缺口：`FormItem` 配合 `FormItemValue` / `FormItemRules` 时，
  子控件描边随校验结果实时切换（此前仅错误文案实时、描边停留创建时快照），新增回归测试
  `TestFormItemInvalidBorderReactive`（覆盖 TextInput 与 Select 双向切换）。
- **生产健壮性加固**：`ant.SetLocale` / `CurrentLocale` 改为原子指针整份替换（并发读写无竞争）；
  `QRCode` 位图缓存从无界 `sync.Map` 改为 64 条 FIFO 上限（含失败结果负缓存，避免动态内容常驻
  内存）；`SpaceCompact` 的构建期圆角状态改为原子读写，与其余构建期栈同一并发契约。
- 其余 §3.1 差异均为 v2 保留模式 / MyGo 1.0 的既定 API 语义（静态切片需 `ui.Dynamic`
  重建、`AllowClear` 有值即显、`Href` 走 `c.OpenURL`、`GridView` 选择用原生 `ui.GridView`），
  已在 godoc 与本文说明。

## 3.4 发布模型（方案 A：v2.x 唯一正常发布，v1.x legacy tag-only 维护）

2026-12-17 确认采用方案 A（替代 ADR 0004 中「双发布线都出 GitHub Release」的早期设想）：

- **`main`（`next/v2` 已于 2026-12-17 合并并删除远端分支）是唯一正常发布主线：v2.x**。
  后续 GitHub Release、Pages 在线预览、Homebrew/Scoop 清单与预构建安装包只发布 v2.x；
  已有的 v1.0.0 / v1.0.1 tag 与 v1.0.0 GitHub Release 作为历史记录保留。
- **`release/v1` 是冻结的 legacy 维护分支**（MyGo v0.11.1）：只在必要时修关键 bug，仍然
  维护该分支的 CHANGELOG、测试与源码；不再做常规功能发布。
- **v1 修复的交付方式是「仅打 git tag」**（例如 `v1.0.2`），**不创建 GitHub Release**：

  ```bash
  # 维护者：在 release/v1 修复并自测、更新 CHANGELOG 后
  git checkout release/v1
  git tag v1.0.2                  # tag 落在 release/v1 的修复提交上
  git push origin release/v1 v1.0.2
  # 不要为 v1.0.2 创建 GitHub Release
  ```

  Go module 按 git tag 解析版本，不依赖 GitHub Release：用户执行
  `go get github.com/lishuangquan1987/mygo-antdesign/ant@latest` 会选择最新的 v1.x.y tag；
  也可显式固定 `go get github.com/lishuangquan1987/mygo-antdesign/ant@v1.0.2`。v2 的 tag
  属于独立的 `/v2` 模块路径，v1 的 `@latest` 不会命中 v2。若 Go proxy 的 `@latest` 短暂
  滞后，可指定精确 tag 或 `GOPROXY=https://proxy.golang.org,direct`。
- **只有分支提交、没有 tag 不会被 `@latest` 拉取**；已固定 `v1.0.1` 的项目也不会自动升级，
  需要用户执行 `go get ...@latest` 或 `@v1.0.2` 后 `go mod tidy`。
- **发布 workflow 已有硬隔离**：`release.yml` 所有任务限定 `v2.*` tag，其他 tag 的 Release
  会整体跳过；因此即使误为 v1 创建 GitHub Release，也不会构建/覆盖 v2 的 Pages / Homebrew /
  Scoop 产物。v1 修复仍保持 tag-only，变更记录在 `release/v1` 的 CHANGELOG。
- **在线预览区分 v1 / v2**：根路径 `/` 恒为 v2 主线；v1 旧版预览归档在 `/v1/`（含
  `/v1/controls/` 静态文档），由 Pages 任务在每次 v2 发布时从最新 `v1.x.y` tag 用 v1 源码
  与 mygo v0.11.1 重建只读快照（加载页由 `tools/pages/v1_archive.py` 生成，带 `/v1` 前缀与
  `v1 旧版` 标识；v2 加载页标注 `v2` 并链接到 `/v1/`）。
- v1 模块路径始终是 `github.com/lishuangquan1987/mygo-antdesign`（无 `/v1` 后缀；详见 §1）。
  若未来要允许 v1 也发 GitHub Release，需先补齐 ADR 0004 第 5 条的双线发布 workflow 隔离
  （v1 不部署 Pages/包管理器或使用版本化路径/包名）。

### 3.5 v2.0.0-rc.1 之后的收尾修复

- **模块可下载性**：1412 张逐示例截图基线原为中文文件名，Go 模块 zip 拒绝非 ASCII
  路径，`proxy.golang.org` 打包 v1.0.1 / v2.0.0-rc.1 均失败。已全部重命名为
  `internal/golden.ControlFile` 生成的 ASCII 名（`<分组 slug>-<序号>-<组合>.png`），
  `samples` 测试与 `tools/docsite` 共用该函数；`internal/check` 新增模块路径校验。
  由于 `v2.0.0-rc.1` 标签已指向旧的含中文文件名提交（且预发布代理无法打包），
  改以当前 `main` 重新发布 **`v2.0.0-rc.2`**（并补 `.gitattributes` 将
  `samples/testdata` 标为 `export-ignore`）；`go get .../v2/ant@v2.0.0-rc.2` 可正常经
  goproxy.cn / proxy.golang.org 下载，`v2.0.0-rc.1` 保留为历史标签不再修复。
- **跨平台视觉回归**：`internal/golden.CrossPlatformAutoHeight` 允许自适应画布高度差
  （≤128px，差异按底色补齐计入占比），修复 Linux / macOS 上逐示例截图「尺寸不同」误报。
- **MyGo 1.x 合规**：`mygo vet .` 351 → 0；一次性 `c.Theme()` / `c.Preferences()` 读取
  包 `ui.Untrack`；`samples/table` 用 `ui.NewSet(0)`；`samples/native` 返回/前进位置
  文本改为信号绑定；CI / Makefile 增加 `mygo vet .`。
- **`ModalOnCancel` 语义**：程序化 `open.Set(false)` 不再触发取消回调（内部代理信号
  区分用户关闭与受控关闭），有回归测试 `TestModalProgrammaticCloseNoCancel`。

### 3.6 MyGo v1.0.0-beta.19 升级（2026-12-30）

- **升级范围**：`github.com/egoist/mygo` 由 `v1.0.0-beta.14` 升至 `v1.0.0-beta.19`；
  `go.mod` / `go.sum`、`Makefile` 的 `MYGO_VERSION` 与 CI / preview / release 工作流中的
  `mygo@...` 同步。`go` 指令仍固定为 **1.27.3**，未升 Go 下限；`release/v1` 不动。
- **上游契约变化及生产代码适配**：
  - beta.16 起 `ui.NumberInput(...).Element` 为 `*ui.NumberInputElement`（提供 `Input`
    / `Decrease` / `Increase` 部件），beta.19 `ui.TimeInput(...).Element` 为
    `*ui.TimeInputElement`；`DecimalInput` 与 TimeInput 的 `buildField` 改取 `.Element`，
    继续作为 `ui.Element` 组合，不改变本地原型外观或公开选项。
    `DecimalInput` 的原生方步进按钮本轮未改用这些访问器重做，godoc 已从“上游无法
    改写”改为明确的后续对齐待办（保留原生布局与默认 Label，不扩大改造范围）。
  - beta.15 起 `MarkdownOptions.OnLink` 为 `func(url string) bool`（`false` 表示交回内置
    打开行为）。公开 `ant.MarkdownOnLink(func(string))` 签名保留，内部仍在本层替代默认
    打开；需要“处理后再交回默认”时直接使用 `ant.MarkdownOptions`（即
    `ui/markdown.Options` 别名）的返回 bool 契约。
  - beta.19 的浮层退场会先清内部焦点：Select / TreeSelect 的选项 choose 关闭浮层后把
    焦点交回调用方触发器；`TreeSelectShowSearch`、`Cascader` 的叶子提交、
    `TimeInput`（原生与 12 小时自绘字段、点击与确认 / 取消 / 键盘关闭）也统一归回
    字段焦点，避免 Form 的 `OnFocusLeave` 把正常选择误报成失焦校验；保持原有
    OnChange 与关闭语义。
  - 第二轮独立审查补齐“面板内获焦后按 Esc”路径：Select / SelectMulti / TreeSelect
    三形态 / Cascader / TimeInput 的面板 OnKey 在层默认 dismiss 之前先归回触发
    字段再关闭（TimeInput NeedConfirm 同时丢弃草稿）；不覆盖外部点击（那是真实
    失焦，应按当前值校验）。新增的 `TestFormBlur*` 回归覆盖点击提交、12 小时字段、
    确认/取消、此刻、树/选项获焦后的 Esc、页脚按钮 Esc 等路径；第三轮仅指出页脚
    Esc 用例未先改草稿，已补改草稿 / 丢弃与重开选中断言，第三轮无 P1/P2。
- **移动端 beta.19 调度适配**：
  - Popup 打开分支改为先 `alive.Set(true)` 再 `visited.Set(true)`：让 ticket layer 先挂载，
    内容层随后接管；否则 beta.19 的 Show 调度会使 `visited` 先唤醒内容层、焦点归还记录
    落到随即卸载的内容节点，关闭后无法归还触发元素。测试覆盖的场景焦点归还恢复。
  - VirtualInput 根 `OnFocus` 只在 `in==true` 时写 `focused`，新增根
    `OnFocusLeave` 清 `focused`，并去掉清除按钮上的 `OnFocus`（保留 `KeepFocus`）。
    beta.19 会先刷新根 `OnFocus(false)` 的写值，旧写法会在 Enter 到达前卸载清除按钮；
    改后清除仍可点击 / Enter，清除后焦点回输入框，离开整个输入才隐藏按钮。
- **测试适配（不放宽既有行为契约）**：
  - beta.15 移除 `Element.Access` / `Tester.Access`：相关测试改用
    `AccessAll` / `AccessByRole` / `AccessNamed` 与 `ui.AccessInfo` 字段
    （Selected / Checked / Mixed / Disabled / Bounds、排序方向等）；不再存在旧结构体
    字段读取。树内复选框仍被 `RoleTreeItem` 的 presentational 边界挡住，beta.19 重新
    实测确认这一既有边界仍在，注释不再把它当作 beta.14 独有。
  - Descriptions 的 ValueContent 语义比较忽略临时节点 `AccessInfo.ID` / `ParentID`；
    FormItem extra 的 texts 期望包含输入框当前值；Table 筛选行可见性先从 TextField 的
    `AccessInfo.Value` 排除查询框文字。三者均对应 beta.15 起更完整暴露的语义数据。
  - Popup 无动效路径的两个目标帧断言不再要求 `FrameRequested==false`，但仍在 afterClose
    后断言无动画 / 无 timer / 无后续帧请求（beta.19 在 instant 退场或初始 open=true 的
    退场目标帧允许一次收束绘制，下一帧即可静止）；不掩盖循环请求。
  - TimeInput 的 3 组紧凑密度整图 hash 随新字形更新：关闭 `0xd436e59d`、默认面板
    `0xb28b5a58`、ShowNow `0x6b6c70c3`；非紧凑标准 hash 不变。
- **视觉基线**：覆盖 `samples/testdata/golden/controls/` 30 张（TimeInput compact 的
  input-20/21/30；Slider 刻度 extra-11 / select-16 / select-27；DecimalInput 的
  extra-16 / input-36 / input-56）与 `samples/testdata/golden/mobile/` 2 张
  （switch 示例 `group-410f-01-{light,dark}`）。像素核对：
  TimeInput / Slider 仅为刻度或文字字形小差异（TimeInput compact `14:30` 的 112 像素
  子像素变化、几何不变）；DecimalInput 标准档几何不变、仅 +/- 字形差，紧凑档原生宽度
  按 beta.16+ 上游随密度缩放由 141 → 113 DIP，控件完整未坍塌；移动 Switch 仅圆钮
  61/81 像素抗锯齿差异，位置尺寸不变。这些是接受的 MyGo 渲染 / 密度度量变化，不修改
  控件去追逐旧像素。
- **beta.19 的 mygo vet 信号检查**：升级后 beta.19 的 `mygo vet .` 从旧版通过变为报
  35 条（beta.18 起覆盖 Show 分支、stores 与更新的回调）；逐条修正后为 0，未关闭检查：
  - 确属控件内部模型镜像的状态改用 `OwnedWrite()`（Form 自适应标签列聚合、
    RangeSlider 焦点 / 活动柄 / 键盘焦点并保留镜像 Effect、
    ImageViewer rows 计数、DatePickerView 年份边界、Tabs stretchExtra、Toast 内容
    镜像字段）；不把调用方受控信号改成 OwnedWrite。
  - DatePickerView 初始越界静默夹取仍同步生效：改为一次同步执行的 `ui.Watch` apply
    写外部 `value`，之后不再写；Anchor 的 DrawOver 直接 `Peek` Animated 值，Effect
    只读动画值并 Repaint；Step / Switch 在已由外层 Dynamic/Effect 订阅的闭包内改 `Peek`；
    Table 展开按钮的 Label 改用响应式函数读取 `expandSet.Has(idx)`（过滤后只剩
    已展开父行时外层 Dynamic 不一定订阅该父行，不能用 `PeekHas` 捕获一次），并加
    `TestUIUXTableFilteredExpandLabelFollowsSet` 回归；Table 初始方向读取用
    `ui.Untrack`。
  - `EditableText` 展示态原为构建时 `value.Get()` 一次（beta.19 vet 同时指出）：改为
    响应式 `ui.Text(func() string { ... value.Get() ... })`，并新增
    `TestEditableTextFollowsExternalValue` 覆盖外部更新文本与可访问名。
  - golangci-lint 报出的 3 个未使用 Access 旧常量已删（测试迁移遗留）。
- **导出面与验证**：apidiff 对 `api/ant.txt` 与 `api/ant-mobile.txt` 无输出（无导出变更）；
  `api/internal.txt` 仅列出既有基线兼容新增 `EaseOutCSS`、`PanelShadows`（非本次新增，
  未改基线）。最终 `go build` / vet / lint / test / Gallery 等门禁结果见 §425 的最终验证
  记录。

## 4. 并行分组的负责范围（仅非测试源码，写入前同步）

| 分组 | 文件 |
| --- | --- |
| lead | `theme.go` `bridge.go` `control.go` `variant.go` `trigger.go` `icon.go` `button.go` `locale.go` `token.go` `preset.go` `palette.go` `export.go` `qrcode.go` `doc.go` |
| input-picker | `input.go` `picker.go` `native.go` `media.go` `subpackages.go` `typography.go` |
| layout-nav | `layout.go` `nav.go` `steps.go` `tabs.go` `form.go` `collapse.go` `divider.go` |
| data-display | `table.go` `display.go` `data.go` `list.go` `tree.go` `upload.go` `transfer.go` `carousel.go` |
| selection | `checkbox.go` `segmented.go` `switch.go` `select_multi.go` `combobox.go` `select_search.go` `slider.go` `cascader.go` `treeselect.go` `select.go` |
| feedback-overlay | `feedback.go` `feedback_more.go` `overlay.go` `drawer.go` `native_skins.go` |

## 5. 已知跨文件影响（完成后记录）

- `controlConfig` 的选项仍为静态值；`OnChange` 等回调由控件在事件处理器中调用
  `cfg.onChg()`。动态值（信号/函数选项）作为后续增强。
- `selectClearVisible` 改为恒 `true`（有值即显示清除按钮），不再依赖悬停/焦点轮询。
- `triggerBox` 改为动态读取：`triggerBox(t *ui.Theme, text func() string, isPlaceholder func() bool, cfg *controlConfig, onClear func())`，供 Cascader / TreeSelect 传读取选中值信号的闭包；清除按钮用 `ui.Show` 在有值且未禁用时出现。
- 主要绑定签名（v2，`*T` → `*ui.Signal[T]`）：`TextInput / TextArea / PasswordInput / SearchInput / Select / SelectSearch / Autocomplete / Combobox / Cascader / TreeSelect / Mentions` 用 `*ui.Signal[string]`；`SelectMulti / TokenField / Transfer` 用 `*ui.Signal[[]string]`（Transfer 右侧列表）；`Upload` 用 `*ui.Signal[[]UploadFile]`；`Checkbox / Switch` 用 `*ui.Signal[bool]`；`Slider / RangeSlider` 用 `*ui.Signal[float64]`；`Rating / Segmented / ToggleGroup / Tabs / Steps / Pagination / CarouselCurrent` 用 `*ui.Signal[int]`；`Sidebar / TreeSelected / Anchor / CollapseActiveKeys` 用字符串/字符串切片信号；`DateInput / TimeInput / DateRangePicker` 用时间/日期范围信号；`Modal / Drawer / Notification / Tour / Popover / Confirm / FindBar` 的 open 用 `*ui.Signal[bool]`。
- `Table` 保留 `Table(columns, rows, opts...)` 数据参数（内部用信号与 `ui.Dynamic` 重建），`TableCurrent(*ui.Signal[int])`、`TableSelection(*ui.Set[int])`、`TableSelectionOf(*ui.Set[string])`；`TableOf` / `TableRender` 保留。table.go 的私有分页器与行复选框不依赖 nav.go / checkbox.go 私有 helper（避免跨组签名互锁）。
- `List` 改为泛型数据驱动 `List[T, K, V](items V, key func(T) K, row func(T, ui.ListRow), opts ...ListOption) *ui.ListElement[T, K]`；`ListSelected` / `ListSelection` 接受 `*ui.Signal[K]` / `*ui.Set[K]`（泛型选项）。
- `Tree(nodes []TreeNode, opts ...TreeOption)` 保留数据参数，新增 `TreeSelected(*ui.Signal[string])`、`TreeExpanded(*ui.Set[string])`，`TreeOnSelect(func(key string))`、`TreeAllExpanded(*ui.Signal[bool])` 保留并改收信号。
- `Pagination(current *ui.Signal[int], total int, opts...)` 内部用 `Select(curSig, labels)` / `TextInput(jumpSig, ...)`（信号首参），`Tabs / Sidebar / Collapse` 签名见上。
- Breadcrumbs / 链接跳转：`c.Router()` 在 MyGo 1.0 已移除；v2 先以 `c.OpenURL` 打开 Href，条目 `OnClick` 优先；站内路由跳转由调用方自己持有 router 并在 OnClick 里 Push（godoc 注明）。
- `FormItem` 校验错误文案用 `ui.NewMemo` + `ui.Show` 实时更新；`FormItemValue` 提供取值函数时，构建上下文把实时校验结果挂为 `live`，子控件经元素 `Invalid` 状态 / `s.Dynamic` 使描边同步刷新；无取值函数时保持创建期快照（与 v1 一致）。
