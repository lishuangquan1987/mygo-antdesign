# 07 · 控件示例（Samples）与 Gallery 设计

> 对应需求：为**每一个控件**写示例，告诉别人怎么用，并展示不同主题、不同 size 的效果——像 WPF 的 MaterialDesignInXamlToolkit 示例程序那样，让人一眼看到每个控件的全部样子。
>
> 本文区分「已实现」与「规划」。当前实现：**105 个控件示例页**（14 个源分组 / 365 个片段聚合，每控件一页）+ 首页 + Gallery 侧栏（开始入口 / 分类 / 搜索 / 计数）+ 卡片流（代码复制 + `ui/editor` 只读代码视图）+ 控制条（主题 / 尺寸 / 对比 / 品牌色）+ 4 张 Gallery 级基线 + 1460 张逐示例基线（4 组合）。

## 1. 目标与体验参照

WPF 的 Material Design 示例程序之所以经典，是因为它做到了三件事，本库的 Gallery 也要做到：

1. **看得见**：每个控件都有独立展示区，列出它的所有变体、状态、尺寸，不用读文档就知道长什么样。
2. **学得会**：每个示例旁边就是可复制的真实代码，效果与代码一一对应。
3. **验得了**：示例本身就是视觉回归的载体，主题/尺寸一改，全部示例同步变化。

三个硬指标：

- **示例覆盖率**：`ant/` 与 `ant/` 中每个控件至少 1 个示例页；高频控件覆盖全部变体。当前按分类成组（一个分组覆盖多个控件），由 Gallery 侧栏按分组浏览，**视为最终形态**（逐控件拆分不做）。
- **四维展示**：主题（亮/暗/品牌色）× 密度（标准/紧凑）× 尺寸（大/中/小）× 状态（默认/禁用/加载/选中/错误）。**当前：主题与全局尺寸由 Gallery 全局切换（「尺寸」同时决定密度与字号：小=紧凑+12、中=标准+14、大=宽松+16）；工具条另提供亮暗 / 密度并排对比；状态写在示例内部**。
- **代码即示例**：展示的代码片段来自真实源码，不是手写的「示意代码」。

## 2. 为什么 MyGo 能把这件事做得更好

| 能力 | WPF / Web 做法 | MyGo 做法 |
| --- | --- | --- |
| 主题切换 | 切换全局资源字典 / CSS 变量 | `ant.Apply(t)`：`SetTheme` 后重建根视图 |
| **同屏对比亮/暗** | 需两个窗口或复杂逻辑 | `ant.Sub(t)`（内部 `ui.Themed`）——同一屏并排渲染亮色与暗色，弹层/Tooltip 自动跟随 |
| 截图回归 | 额外截图工具 | `ui.NewTester` 无窗口渲染 PNG，同一套示例直接出基线 |
| 代码展示 | 静态文本 | 真实源码 `go:embed` + 标记提取 + `ui/editor` 只读代码视图（语法高亮 + 行号） |
| 局部刷新 | 手动触发渲染 | 状态写入 `*ui.Signal`，依赖它的 `ui.Dynamic` / `ui.Memo` 自动重建 |

**杀手锏是 `ui.Themed`**：可以在一个示例卡片里左右并排渲染同一控件的亮色版与暗色版（或标准与紧凑），这是传统框架需要额外窗口才能做到的。

## 3. 示例数据结构（`samples/registry.go`，已实现）

```go
// Sample 一个示例单元：标题 + 说明 + 可复制的真实代码 + 实时预览。
type Sample struct {
	Title       string
	Description string
	Code        string // 由 go:embed + // sample: 标记提取
	View        func() // 实时预览（v2：无参数，由 Gallery 在主题子树内一次性构建）
	Fill        bool   // 布局型示例撑满可用区域而非居中
	Page        string // 目标控件页名；留空沿用所属分组
}

// WidgetDemo 一个控件的示例集合（或一组控件的示例分组）。
type WidgetDemo struct {
	Name     string   // "Button"
	Package  string   // 统一入口包名 "ant"
	Category Category // CatGeneral / CatLayout / CatNav / CatInput / CatDisplay / CatFeedback / CatOther（对齐 antd 官网 7 大类）
	Summary  string
	Samples  []Sample
}

// 显式注册（Gallery 启动时），不做 init 自动发现。
func Register(d WidgetDemo)
func All() []WidgetDemo
```

> 与早期草案的差异：`View` 为 `func()`（v2 保留模式下由 Gallery 在主题子树内一次性构建）；`WidgetDemo` 没有 `Variants` 字段；注册清单集中在 `samples/alldemos`（`gallery/main.go` 调用 `alldemos.RegisterAll()`），不是每个控件包 `init()` 自动注册。`Category` 决定 Gallery 侧栏的分类分组。

## 4. 示例覆盖矩阵（Sample DoD）与现状

一个控件的示例页应覆盖下表的行 × 列，至少做到「基础 + 主要变体 + 禁用态 + 三档尺寸」：

| 维度 | 必须展示的内容 | 现状 |
| --- | --- | --- |
| **用法** | 基础用法 → 进阶用法（事件/绑定）→ 组合用法 | ✅ 多数示例有 |
| **变体** | 控件自身的 type/variant（如 Button：primary/default/dashed/text/link/danger） | ✅ 高频控件覆盖 |
| **状态** | default / hover / pressed / **disabled** / **loading** / selected / error | ✅ 固定态展示 |
| **尺寸** | large / middle / small（`ant.Size(...)`） | ✅ 示例内展示 |
| **密度** | 标准 / 紧凑 | ✅ 由「尺寸」联动；另有「对比：密度」并排 |
| **主题** | 亮 / 暗 / 自定义品牌色 | ✅ 顶部亮/暗切换 + 「对比：亮暗」并排 |

以 Button 为例，当前示例页（`samples/button/demo.go`）包含：

- 基础按钮（点击计数，演示 `Clicked()` / `ant.OnClick`）
- 五种 type 变体并排
- 三种 size 并排
- 危险、禁用、加载态
- 并排对比由 Gallery 顶部「对比」开关提供（单栏 / 亮暗 / 密度；不是 Button 示例独有），总览页只保留主题、尺寸与品牌色（总览页没有示例卡片可对比）

尚未覆盖：文字 + 图标按钮、与 Popconfirm 组合的危险操作确认。

### 4.1 示例分组 → 控件页（105 页，桌面口径）

源分组 14 个、片段 365 个；`samples/pages.go` 按「分组|片段标题 → 控件页名」映射表聚合为 **每控件一页**（同控件的多个片段合并，一个片段演示多个控件时展开为多页、共享同一代码与预览）。页名对齐 antd 官网英文控件名，MyGo 命名优先（TextInput / DateInput / TimeInput / Autocomplete / Rating …）。

| 源分组 | 片段 | 展开的控件页 |
| --- | --- | --- |
| `samples/button` | 12 | Button（基础 / 类型 / 颜色与变体 / 图标 / 图标位置 / 尺寸 / 禁用 / 加载中 / 危险 / 幽灵 / Block / 自动插入空格） |
| `samples/theme` | 6 | 主题与本地化：Sub / HighContrast / WithFollowSystem / PresetColor / SetLocale / WithoutFocusRing（1.0 新增分组） |
| `samples/typography` | 6 | Title / Paragraph / Code / CodeBlock / Keyboard / TextMuted |
| `samples/divider` | 6 | Divider / VerticalDivider（水平 / 垂直 / 虚线 / 点线 / 带文字 / 对齐） |
| `samples/layout` | 32 | Space / SpaceCompact / Flex / Grid / Row·Col / Split 四兄弟 / Affix |
| `samples/input` | 56 | TextInput / TextArea / PasswordInput / SearchInput / NumberInput / DecimalInput / DateInput / TimeInput / Form / Autocomplete / Combobox / ColorPicker / ColorPanel / Mentions / Link / TokenField / EditableText / Calendar / TextInputBuffer / TextAreaBuffer |
| `samples/selectdemo` | 42 | Checkbox / CheckboxGroup / Radio / Switch / Slider / RangeSlider / Rating / Segmented / Select 家族 / Toggle / ToggleGroup |
| `samples/display` | 54 | Tag / Badge / Avatar / Card / Empty / Result / Skeleton / Statistic / Descriptions / Timeline / Collapse / List / Image / Collapsible / Accordion / Anchor / Masonry / BorderBeam |
| `samples/table` | 5 | Table / TableOf（行选择 / 排序 / 分页 / 自定义单元格 / 虚拟化） |
| `samples/feedback` | 38 | Alert / Modal / Confirm / Message / Notify / Notification / Progress / ProgressCircle / Spinner / Tooltip / Popconfirm / Popover / ContextMenu / Watermark / Tour / Drawer |
| `samples/nav` | 36 | Breadcrumbs / Tabs / Dropdown / Pagination / Steps / Sidebar / Affix |
| `samples/extrademo` | 41 | Tree / Cascader / TreeSelect / Upload / Transfer / Carousel / QRCode（含 Table / Tag / Badge 等控件的缺口用法片段） |
| `samples/native` | 17 | 原生补充（无 antd 对应物）：Toolbar / GridView / Scroll 三兄弟 / RichText / SVGIcon / FindBar / BackButton / ForwardButton / DiffView / Markdown / Meter |
| `samples/ide` | 1 | IDE 风格（应用级示例） |

> 片段数按各分组 `demo.go` 的 `Code:` 字段统计；控件页聚合关系以 `samples/pages.go` 为准。

## 5. Gallery 应用的界面结构

### 5.1 当前实现（`gallery/app.go`，对齐 ant.design/components）

```
┌────────────────────────────────────────────────────────────────┐
│ TopBar: [亮|暗] [标准|紧凑] [品牌色■ ■ ■ ■] [亮暗对比]             │
├────────────┬───────────────────────────────────────────────────┤
│ 组件总览    │ 组件总览（默认落地页，分类分区 + 卡片栅格）            │
│ 通用 4     │ 通用 4                                             │
│  ▸ 按钮    │ [▣ 按钮 Button] [▣ 浮动按钮 FloatButton] …           │
│  ▸ 排版    │ 布局 9 / 导航 7 / 数据录入 18 / …                   │
│ 布局 9     │ （点击卡片进入对应控件页）                           │
│  ...      │ ┌───────────────────────────────────────────────┐ │
│ 其他 3     │ │ 01. 基础用法                                   │ │
│           │ │ 说明文字…                                      │ │
│           │ │ [保存]  ← 实时控件                             │ │
│           │ │            [复制代码] [展开代码 ▾ / 收起代码]    │ │
│           │ └───────────────────────────────────────────────┘ │
│           │ ... 其余示例卡片（代码默认折叠，展开时懒加载）…        │
└────────────┴───────────────────────────────────────────────────┘
```

- **左侧**：「组件总览」首页入口 + 搜索框 + 按分类分组的控件页列表（每控件一行：中文名 + 英文名，对齐 antd 官网双语形制；分类标题行尾显示控件数量）。
- **中部**：组件总览（标题 + 按分类分区的组件卡片栅格：图标 + 中文名 + 英文名，MyGo 独有控件带「MyGo」角标）或控件页的示例卡片流，每张卡片 = 序号标题 + 描述 + 实时预览 + 可展开的 `ui/editor` 只读代码视图（默认折叠、展开时才构建，性能友好），右上角「复制代码」。
- **顶部控制条**：主题（亮/暗）、尺寸（小/中/大，同时决定密度与字号）、对比（单栏 / 亮暗 / 密度）、4 个品牌色块。分组在窄宽 / 大尺寸下会整组换行，标签不缩略。
- **并排对比模式**：`ant.Sub` 两栏（上下排列）——亮暗对比（亮色 / 暗色）或密度对比（标准 32px / 紧凑 24px 控件高度，不受全局尺寸影响），携带当前品牌色。

控制条只改 `Gallery` 的 app state，view 函数是 state 的函数，下一帧全部示例自动重绘——**不需要逐个刷新示例**。

### 5.2 实现状态

| 能力 | 状态 | 说明 |
| --- | --- | --- |
| 组件总览（分类分区 + 组件卡片栅格） | ✅ | 对齐 ant.design/components 形制；侧栏「组件总览」进入，默认落地页 |
| **每控件一页** | ✅ | `samples/pages.go` 把 14 组 / 365 片段聚合为 105 个控件页（页名对齐 antd 官网；MyGo 独有控件归「原生补充」分组并注明无 antd 对应物） |
| 侧栏按 `Category` 分组 | ✅ | 7 个分类（通用/布局/导航/数据录入/数据展示/反馈/其他，对齐 antd 官网） |
| 侧栏搜索 / 过滤 | ✅ | 匹配控件名、简介与分类名 |
| 分类计数（每分类控件数） | ✅ | 分类标题行尾显示控件数量 |
| 全局尺寸切换（大/中/小） | ✅ | 顶部「尺寸」同时决定密度与字号（小=紧凑+12 / 中=标准+14 / 大=宽松+16），并经 `ant.WithSpacing/WithRadius/WithFontSize` 统一缩放 |
| 标准/紧凑并排 | ✅ | 顶部「对比：密度」，专用 token 固定标准 32px / 紧凑 24px，不叠全局尺寸 |
| 亮/暗并排 | ✅ | 顶部「对比：亮暗」 |
| 代码复制按钮 | ✅ | `c.WriteClipboard` |
| 代码高亮（`ui/editor` 只读） | ✅ | `ui/editor` 只读视图（语法高亮 + 行号 + 复制；「展开代码」时按需构建） |
| 逐示例截图 | ✅ | 1460 张（4 组合 × 365 示例，`samples/testdata/golden/controls/`，含平台 manifest；画布为容器白底 + 16px 内边距，宽 480 起、高 360 起，内容放不下时按内容加宽 / 加高；弹出类示例截图前先点开触发器，见 §8） |

### 5.3 本地构建与运行

```bash
# 直接运行（开发预览；需要桌面环境）
go run ./gallery

# 构建可执行文件（版本号通过 ldflags 注入，会显示在启动日志中）
go build -trimpath -ldflags "-X main.version=v0.3.0" -o bin/gallery ./gallery
./bin/gallery                 # Linux / macOS
bin\gallery.exe               # Windows（go build -o bin/gallery.exe ...）

# 可选：Make 封装
make run                      # go run ./gallery
make build                    # 输出 bin/gallery

# 无窗口渲染示例截图（人工核对控件效果，不依赖 computer use）
go run ./tools/visualcheck -group 反馈 -theme dark -out .visualcheck

# 重新生成截图基线（Gallery 级 + 逐示例）
go test ./gallery ./samples -count=1 -run 'TestGalleryBaselines|TestControlScreenshots'
```

前置：Go 1.27.3+、桌面环境（Windows 10+/macOS 11+/X11 或 Wayland）；无需 cgo。发布时 CI 会为 5 个平台构建 Gallery 安装包并附加到对应 Release（见 `.github/workflows/release.yml`）。

## 6. 代码片段如何保证「真实不过时」

| 方案 | 做法 | 评价 |
| --- | --- | --- |
| A 手写字符串 | 在 Sample 里写一段代码文本 | 简单，但代码与实际实现会漂移 ❌ |
| **B `go:embed` 真实源码（已采用）** | 示例代码写在 `samples/<分组>/demo.go` 的真实 `.go` 文件里，用 `// sample:basic … // /sample` 标记片段，`go:embed` 读取后由 `samples.Extract` 按标记提取 | 示例即源码，永不漂移 ✅ |
| C AST 提取 | 用 `go/ast` 提取函数体 | 精确但复杂，维护成本高 |

实际写法：

```go
//go:embed demo.go
var demoSrc string

func Demo() samples.WidgetDemo {
	return samples.WidgetDemo{
		Name: "Button", Package: "widgets", Category: samples.CatGeneral,
		Samples: []samples.Sample{{
			Title: "基础用法",
			Code:  samples.Extract(demoSrc, "basic"), // // sample:basic … // /sample
			View:  Basic,
		}},
	}
}

// sample:basic
func Basic() { /* 真实可编译示例 */ }
// /sample
```

`Extract` 在缺少开始/结束标记或片段为空时返回注释提示而不是空串，便于发现遗漏。

## 7. 目录结构与注册表（实际）

```
samples/
├── registry.go              # WidgetDemo / Sample / Category / Register / All
├── extract.go               # // sample: 标记提取
├── button/demo.go           # 每个分组一个 demo.go（go:embed 自身）
├── typography/  divider/  layout/  input/  selectdemo/  ide/
├── display/  table/  feedback/  nav/  extrademo/
└── testdata/golden/         # 截图基线（真实生成，非占位；Go testdata 约定）
    ├── gallery-light-standard.png
    ├── gallery-dark-standard.png
    ├── gallery-light-compact.png
    ├── gallery-dark-compact-largefont.png
    ├── manifest.json        # 平台清单（goos/goarch）
    ├── controls/            # 逐示例基线（1460 张 + manifest.json）
    └── mobile/              # 移动端亮/暗基线（8 例 × 2 组合 + manifest.json）
samples/alldemos/
├── alldemos.go              # 通用 13 个分组（Common / Web）+ RegisterAll
├── alldemos_desktop.go      # 桌面构建：通用 + native
└── alldemos_web.go          # Web/WASM 构建：仅通用（排除 native）
gallery/
├── main.go                  # 入口 + 调 samples/alldemos 注册全部分组
├── app.go                   # 侧栏 + 卡片流 + 控制条 + 并排对比
└── app_test.go              # 渲染/交互测试 + 基线生成与比对
tools/
└── visualcheck/main.go      # 把某个示例分组的每个示例按主题渲染成 PNG（人工核对）
```

**人工核对控件效果（不依赖 computer use）**：

```bash
# 渲染「数据展示」分组在亮色下的每个示例，输出到 .visualcheck/
go run ./tools/visualcheck -group 数据展示 -theme light
# 暗色 / 紧凑密度
go run ./tools/visualcheck -group 数据展示 -theme dark
go run ./tools/visualcheck -group 数据展示 -theme compact
```

`visualcheck` 直接复用 Gallery 注册的示例 `View`，用 `ui.NewTester` 无窗口
渲染 PNG，所以看到的与 Gallery 中一致；配合 `samples/all_test.go`（校验全部
示例的代码片段提取与亮/暗渲染）可覆盖「效果 + 代码」两方面。

**新增示例的步骤**：

1. 在 `samples/<分组>/demo.go` 写示例函数，用 `// sample:<name>` … `// /sample` 包住需要展示的代码。
2. 在 `Demo()` 里追加 `samples.Sample{Title, Description, Code: samples.Extract(demoSrc, "<name>"), View: fn}`。
3. 若是新分组：通用分组在 `samples/alldemos/alldemos.go` 的 `Common()` 里追加 `samples.Register` 对应的 `Demo()`（`gallery/main.go` 只调用 `alldemos.RegisterAll()`）；仅桌面可用的放 `samples/native`，由 `alldemos_desktop.go` 纳入、Web 构建自动排除。
4. 跑 `go test ./gallery -run TestGalleryBaselines`：基线不存在时生成、存在时比对；预期视觉变化则删除旧 PNG 重新生成。
5. 在 README / 本文档的分组表里补一行。

## 8. 截图生成与文档联动（实际）

1. `gallery/app_test.go` 的 `TestGalleryBaselines` 用 `ui.NewTester` 渲染 **4 种组合**：
   `light-standard`、`dark-standard`、`light-compact`、`dark-compact-largefont`（均为 960×640；第 4 张覆盖暗色 + 紧凑 + 大字号）。
2. 输出到 `samples/testdata/golden/gallery-<组合>.png`，与基线**逐字节**比对；不一致即失败（预期改动需删文件重建）。
3. **跨平台策略**：`samples/testdata/golden/manifest.json` 记录基线生成平台（`goos`/`goarch`）。基线平台逐字节比对；其它平台默认只渲染不比对，设置 `GOLDEN_TOLERANCE=1` 时改用**像素容差**比对（`internal/golden`）：单通道差 > `GOLDEN_DIFF_DELTA`（默认 32）才算「不同像素」，不同像素占比 ≤ `GOLDEN_DIFF_RATIO`（默认 0.25）即通过。它发现的是布局坍塌 / 空白渲染 / 控件丢失这类粗粒度回归；像素级回归仍以基线平台的逐字节比对为准。CI 的 `visual` 任务在 Ubuntu（预装 `fonts-noto-cjk`）与 nightly 的 macOS 视觉任务开启该模式（含 Gallery 级、逐示例与移动端基线），差异占比会打印在日志里，便于按平台校准阈值。
4. 文档引用真实截图：`docs/images/home.png`（组件总览）、`gallery.png`（Button 页，亮色，展开代码）、`gallery-dark.png`（Alert 页，暗色）、`quickstart.png`（README 最小示例），由 `gallery/screenshot_test.go` 的 `TestWriteDocsScreenshots` 生成（`WRITE_DOCS_SCREENSHOTS=1`），**不进 CI**：每张图用独立的 `Gallery`（避免上一张的侧栏选中 / 滚动 / 展开状态带到下一张），注册清单复用 `registerAllDemos`，与 `main.go` 一致；用 `Tester.SetScale(2)` 以 2 倍像素密度渲染（1280×800 DIP → 2560×1600 PNG），README 在高分屏上缩放显示时文字仍清晰。`tools/docsite` 会把 `gallery.png` 复制为在线预览站的 `og-image.png`。
5. CI 中跑 `go test ./gallery`，示例或主题一变，截图 diff 立即暴露（基线平台逐字节；Linux / macOS 由 `visual` 任务做容差守卫）。
6. **逐示例基线**（`samples/golden_test.go` 的 `TestControlScreenshots`，365 示例 × 4 组合 = 1460 张，也是 `tools/docsite` 静态控件页的示例截图；移动端另有 `ant-mobile/golden_test.go` 的 `TestMobileScreenshots`，8 例 × 亮/暗 2 组合 = 16 张，基线在 `samples/testdata/golden/mobile/`，同样按 manifest 平台逐字节比对、其它平台 `GOLDEN_TOLERANCE=1` 容差）：
   - **画布按内容自适应**：先在 480×2400 的洋红底探针画布上量内容外接矩形——宽碰到画布右边缘就按 160 加宽（上限 1200），高超过 328 就按内容加高（上限 1600，8 的倍数）。此前固定 480×360，「四种结果页」「按钮颜色与变体」等 12 个示例被裁掉一半。
   - **铺满 / 固定定位的示例保持 480×360**：`Fill` 示例、遮罩铺满全窗的对话框、贴底边的悬浮按钮（把探针画布减半再量一次，底边随画布上移同样的距离即为固定定位）、贴两侧的走马灯箭头（加到最宽仍「放不下」即退回）。
   - **弹出类示例先点开触发器**（`controlInteractions` 表，54 个示例）：对话框 / 抽屉 / 轻提示 / 通知 / 气泡 / 引导 / 下拉 / 日期 / 取色 / 自动补全 / 提及 / 图片预览 / 折叠与树的展开。步骤是 `click:文案`、`hover:文案`（Tooltip 要 `wait:800`，复用 MyGo 的 0.6s 延迟）、`right:文案`、`combo:N` / `popup:N` / `field:N`（按角色点第 N 个无名触发器）、`type:文本`、`wait:毫秒`；找不到目标直接失败，文案改名后不会悄悄退回「只有触发器」。个别示例用 `controlForceCanvas` 固定宽度：模态对话框 520 宽要 640，通知 / 轻提示卡片会盖住同一行其余按钮的要 960。
   - **固定时钟**（`ui.TesterOptions{Now}`）：加载指示器、骨架呼吸在固定时刻的像素是确定的，含动画的示例不再排除；MyGo 轻提示同屏最多 3 条（`toastLimit`），「Notify 通知样式」先点「信息」让它被挤出。
   - `tools/docsite` 从 PNG 头读实际尺寸写进 `<img width height>`，不再写死 480×360。

> 早期文档写的 `docs/screenshots/<widget>-<variant>-<theme>-<density>.png` 形式已被逐示例基线取代；当前是 4 张 Gallery 级基线 + 1460 张逐示例基线，均带平台属性。并排对比模式包含加载动画（`ui.Spinner`），不进逐字节基线，由交互测试覆盖。
>
> 重建基线：删除 `samples/testdata/golden/*.png` 与 `manifest.json` 后跑 `go test ./gallery -run TestGalleryBaselines`（会在当前平台生成新基线）。
>
> 时间相关的示例（Calendar）统一把受控日期固定在过去月份：`ui.Calendar` 会给「今天」描边，
> 若示例展示当前月份，截图基线会随日期漂移（每天都要重拍）。
>
> 在非基线平台自检：`GOLDEN_TOLERANCE=1 go test ./gallery ./samples ./ant-mobile -run 'TestGalleryBaselines|TestControlScreenshots|TestMobileScreenshots' -v`（日志会打印每张图的差异占比，可据此调整 `GOLDEN_DIFF_DELTA` / `GOLDEN_DIFF_RATIO`）。

## 9. 编写规范

1. 每个示例必须有 Title、Description、Code（真实源码）、View（实时预览）。
2. 代码是从真实可编译示例中截取的源码片段（`// sample:` 标记），不依赖示例框架内部状态；片段不含 `package` / `import` 头，复制到已导入 `ant` / `style` / `ui` 的 Go 文件即可使用，复制按钮复制的是原始片段而不是整文件。
3. 覆盖第 4 节矩阵（至少基础 + 主要变体 + 禁用 + 三档尺寸）；当前缺口见 [20 v2 UI/UX 深度审核](20-ui-ux-audit-v2.md)（P2，后续示例补齐）。
4. 严守样式铁律（见 `AGENTS.md` 2.1）：示例本身也只读主题、只用 `t.Space` / `t.Rem`。
5. 在注册表登记，Gallery 侧栏可见。
6. 生成 4 组合截图（亮/暗 × 标准/紧凑）并通过 diff。
7. 示例中的交互要有明确反馈（如点击计数变化），让人看出控件是「活的」。

## 10. 分阶段交付（状态）

| 阶段 | 交付 | 状态 |
| --- | --- | --- |
| M1 | Gallery 框架（侧栏/控制条/并排对比/代码视图）+ 基础控件示例 | ✅ |
| M2 | 随控件开发同步补齐全部换肤控件的示例 | ✅ 105 个控件页（14 组 / 365 片段聚合），每控件一页 |
| M3 | 全控件示例的四维覆盖审计 + 紧凑并排 + 截图基线全量生成 | ✅ 四维展示（主题/尺寸联动密度与字号/品牌色/状态）、亮暗与密度并排、1460 张逐示例基线 |
| M4 | 缺口控件示例 + 文档嵌图 + 发布 | ✅ 缺口示例齐备；文档嵌图自动化见 docs/06 §10 |

## 11. 工作量补充估算

| 项 | 估算（人日） | 状态 |
| --- | --- | --- |
| Gallery 框架（侧栏、控制条、并排对比、代码视图、搜索） | 6 | ✅ 全部完成 |
| 示例注册表 + `go:embed` 片段提取工具 | 2 | ✅ |
| 全控件示例编写（约 70 个控件 × 0.3） | 21 | ✅ 105 个控件页（14 组 / 365 片段聚合），对照 docs/10 checklist 全覆盖 |
| 截图生成与文档嵌图联动 | 4 | ✅ Gallery 级 4 张 + 逐示例 1460 张基线 + README / 文档嵌图 |
| **小计** | **约 33 人日** | |

> 这部分工作并入 `06-development-plan.md` 的 WS-F，并计入每个控件的 DoD。示例不必等控件全部完成才写——**每个控件完成时立即配示例**，避免后期补写遗漏。

## 12. wasm 窄屏适配（手机浏览）

Gallery 编译为 wasm 后在手机浏览器浏览时自动切换到窄屏布局，桌面与宽窗口的
视觉和交互**完全不变**。

- **断点**：`gallery/app.go` 的 `narrowBreakpoint = 768`（antd `md`）。由
  `c.Size()` 取 DIP 视口宽度判断；MyGo 浏览器后端已按 DPR 缩放 canvas 并监听
  resize，浏览器也忽略 `WindowOptions.MinWidth/MinHeight`，因此后端无需改动。
  桌面窗口 `MinWidth=960`，永远走宽屏分支。
- **布局**：窄屏不渲染固定侧栏，内容占满宽度；顶栏左侧汉堡按钮（`ant.Menu`
  图标）唤出 `ant.Drawer`，抽屉从右侧滑入、遮罩关闭、点导航项后自动收起。
  抽屉内容由 `drawerSidebarBody` 复用宽屏侧栏的品牌/搜索/分类目录/统计，
  不套内层滚动容器（抽屉自身已有 Scroll，避免双滚动条）。根容器读取
  `c.SafeArea()` 作为内边距，避开刘海 / 状态栏（顶）与手势条（底）。
- **触控目标**（Apple HIG / Material 的 44px 标准，antd mobile 文档控件
  36–44px）：汉堡按钮 44×44；抽屉内导航项 44px、分类头 36px（触屏版
  `navItem`/`categoryHead` 的 touch 参数，桌面侧栏不受影响）；工具条分段
  控件一律 `ant.Size(ant.Large)`（项高 36px）；品牌色色板 36px + 8px 间距；
  卡片操作按钮升为默认档（32px，桌面 Small 24px）。
- **工具条**：宽屏为可换行的分组 `Row`（主题 / 尺寸 / 对比，第二行品牌色）；769–960px
  或「大」尺寸空间不足时整组换行，标签 `NoShrink` 不省略，竖线随组换行。窄屏为两行
  （尺寸+对比 / 品牌色），亮暗切换收进顶栏（手机上最常用的操作一键直达，又少占一行）
  ——分段控件 Large 档保证触控目标。
- **卡片内边距**：窄屏把标题区 / 预览区 / 操作条 / 代码区的水平内边距从
  32px 收紧到 16px（`demoCard` / `codeView` 的 narrow 分支），预览视口
  宽度多出 32px；总览页内边距从 40px 收紧到 16px。
- **总览卡片**：`overviewCardWidth` 在窄屏不再预留固定侧栏的 `Space(64)`，
  否则手机上卡片会被挤成只剩图标的一条，中文名/英文名全部裁掉；同时列宽
  下限从 210px 降到 160px 走**两列**、卡片高度 120→72px——单列时 7 张
  「通用」卡片就占满一屏，两列后一屏能看全一个分类。点卡片进入控件页时
  同步 wasm 深链的 URL hash（与侧栏导航项一致，桌面为 no-op）。
- **示例预览**：窄屏下预览放进 `ui.ScrollBoth`（antd 文档 demo 预览区同为
  overflow: auto）：宿主 `MinWidth` 取预览视口宽（表格等靠 Grow 分配宽度的示例
  布局不变），Transfer 双栏、宽表格这类固有宽度超出屏宽的内容改为横向滚动，
  不再被卡片右缘裁切；预览的滚动位置按「页名 | 序号」保存在 Gallery 上。
  宽屏不渲染该容器，布局与像素零变化。
- **状态**：抽屉开关 `Gallery.navOpen`；搜索词、分类折叠、选中页等状态仍
  存在 `Gallery` 上，宽窄屏切换不丢失。
- **深链与浏览器返回**：`applyHashPage` 统一解析 `#/页名`（首帧深链直达 +
  后续 hash 变化），`webhash_wasm.go` 的 `watchHashPage` 监听 `hashchange`
  并调用 `Context.Invalidate` 请求重绘——浏览器返回 / 前进（手机上还有返回
  手势）只改 hash、不重载页面，不监听的话看起来「没反应」。自己 `writeHashPage`
  写的 hash 也会触发回调，由「页面是否变化」过滤掉，不会自触发循环。
  桌面构建这两个函数是 no-op。
- **实测核对**（真实 Edge + 未压缩 31 MB wasm，`#mygo` 嵌入容器固定 390×844
  视口）：总览页两列卡片、内容页两行工具条、Transfer 预览横向滚动、
  `#/Table` 深链与同文档 hash 切换（等价返回键）均正确渲染，页面右内缘
  逐像素检查无裁切。
- **测试**：`gallery/narrow_test.go` 覆盖窄屏顶栏、抽屉开关与导航切页、
  宽屏布局不变、767/768 断点边界、超宽示例的横向滚动（拖动滚预览、
  竖向拖动仍滚页面）、表格不被压窄、触控目标尺寸（44/36/32px 阈值）、
  顶栏亮暗切换、工具条两行紧凑排布与卡片内边距收紧。
