# MyGo-AntDesign API 易用性优化建议（1.0 冻结前）

> **版本说明（v1.0 定稿记录，已归档）**：本文记录的是 v1.x（MyGo v0.11.1 即时模式）冻结前的 API 收敛过程，
> 其中的 `*T` 指针绑定、`c *ui.Context`、`ui.Local` 均为 v1 形态。v2（MyGo 1.0 保留模式 + 信号）的签名
> 变化见 [15 v2 迁移](15-v2-migration.md)。

> 撰写时间：2026-12-04，基于 commit `9ecf54c` 的完整导出 API 面扫描。
> 背景：项目即将发布 1.0 并冻结 API，本文列出 Option 体系统一之外的全部 API 改进建议。
> 每条建议标注：现状（基于实际代码）→ 问题 → 建议 → 改造成本与风险评估。
> **1.0 冻结后除新增外一切破坏性变更成本都极高，本文所有"收敛/统一"类建议都应在 1.0 前完成。**
> **实施状态（2026-12-04）**：本文全部建议（含 N1–N12）已随 `52b7fdf` / `ee6552d` 实施，落地形式以 `13-api-audit-mygo-alignment.md` 的定稿为准（§十五记录了与 MyGo 原生风格冲突处的修正）。**开篇拆出的「Option 体系统一」也已实施**：`ButtonOption` / `ControlOption` / `TextInputOption` 合并为一个 `ControlOption`（50 个构造函数共用），`OnChanged` → `OnChange`、`ControlSize` / `InputSize` → `Size` 等 14 个重复入口删除，对照表见 `08-migration.md` §6（v1 归档）。至此本文无开放项。

---

## 目录

1. [参数模式统一](#一参数模式统一)
2. [重复 / 冗余入口收敛](#二重复--冗余入口收敛)
3. [Item 数据结构与选择模型的 key 化](#三item-数据结构与选择模型的-key-化)
4. [命名一致性问题](#四命名一致性问题)
5. [公共 API 中 internal 类型的边界](#五公共-api-中-internal-类型的边界)
6. [泛型 API 的收口](#六泛型-api-的收口)
7. [行为契约的显式化](#七行为契约的显式化)
8. [主题 / Token API 细节](#八主题--token-api-细节)
9. [1.0 兼容性保障机制](#九10-兼容性保障机制)
10. [不建议改动的部分](#十不建议改动的部分)
11. [优先级总表](#十一优先级总表)

---

## 一、参数模式统一

### 1.1 回调不应作为位置参数（高优先级）

**现状**：回调函数在多数控件中通过 Option 传入（`OnChange`、`TableOnPageChange` 等，这是正确的模式），但仍有一批控件把回调或闭包放在位置参数里：

```go
func Anchor(c, items []AnchorItem, active *int, onSelect func(id string), ...)   // onSelect 位置参数
func Popover(c, anchor func(*ui.Context), open *bool, body func())               // 3 个闭包位置参数
func Tooltip(c, text string, anchor func(*ui.Context), ...)                      // anchor 闭包位置参数
func Watermark(c, text string, content func())                                   // content 闭包
func BorderBeam(c, content func())
func Accordion(c, fn func()) / AccordionItem(c, title, open *bool, fn func())
```

**问题**：用户需要记住"哪个控件的回调在哪一位"。上轮修复已把 `Popconfirm` 统一成 `trigger + opts` 模式，但同类控件没有跟进。

**建议**：确立一条 1.0 参数顺序公约并全库执行——

> **位置参数只保留两类：必填的状态指针（`*string`/`*bool`/`*int`）和必填的数据（列表/文本）；一切回调与闭包走 Option。**

改造示例（以 Popover 为参照，它已经接近公约形态）：

```go
// 现状
ant.Tooltip(c, "提示文字", func(c *ui.Context) ui.Element { return btn }, ...)
// 建议：anchor 移入 Option
ant.Tooltip(c, "提示文字", ant.AnchorEl(func(c *ui.Context) ui.Element { return btn }), ...)
```

**成本**：中。涉及 8–10 个控件签名 + samples/docs 全量更新，有统计守卫和示例库兜底。
**风险**：低——全是签名变化，无行为变化，一次性做完。

### 1.2 `Markdown` 是唯一的 struct 指针配置（高优先级）

```go
func Markdown(c *ui.Context, src string, o *MarkdownOptions) ui.Element
```

全库 144 个构造函数中，其余全部走 `opts ...XxxOption`，只有 Markdown 用 struct 指针传配置，且传 `nil` 与传空 struct 行为是否一致需要用户自己猜。

**建议**：改为 `func Markdown(c, src string, opts ...MarkdownOption)`，`MarkdownOptions` 结构保留为 `MarkdownDefaults()` 之类的显式批量入口（如确有批量配置场景）。

**成本**：低。单文件 + 一处调用方。

### 1.3 零散的数值位置参数收进 Option（低优先级）

- `Icon(c, svgData string, size float32, ...)`：size 是可选语义，应进 Option（`IconSize(20)`）；
- `Title(c, s string, level TitleLevel)`：level 可进 Option（`ant.H2()`），也可保留——若保留需在文档写明"level 是必填语义"。

---

## 二、重复 / 冗余入口收敛

**原则：1.0 冻结后每一个导出函数都是永久承诺。重复入口现在删一个，未来就少维护一个兼容别名。**

### 2.1 Splitter 四函数合并（高优先级）

```go
func Splitter(c, size *float32, first, second func()) ui.Element
func SplitterPercent(c, p *float32, first, second func()) ui.Element
func SplitterVertical(c, size *float32, first, second func()) ui.Element
func SplitterVerticalPercent(c, p *float32, first, second func()) ui.Element
```

2×2 组合（像素/百分比 × 水平/垂直）= 4 个入口，是全库重复度最高的一组。

**建议**：合并为一个入口：

```go
func Splitter(c, size *float32, first, second func(), opts ...SplitterOption) ui.Element
// ant.Vertical() —— 方向；ant.Percent() —— size 按 0–100 百分比解释
ant.Splitter(c, &size, left, right)                     // 默认水平、像素
ant.Splitter(c, &p, top, bottom, ant.Vertical(), ant.Percent())
```

4 → 1，冻结面缩小 3 个函数。

### 2.2 Switch / Toggle 语义重叠（高优先级）

```go
func Switch(c, on *bool, opts ...ControlOption) ui.Element
func SwitchWithLabel(c, on *bool, label string, opts ...ControlOption) ui.Element
func Toggle(c, on *bool, label string, opts ...ControlOption) ui.Element
func ToggleGroup(c, selected *int, labels []string, opts ...ControlOption) ui.Element
```

`SwitchWithLabel(c, &on, "开启通知")` 与 `Toggle(c, &on, "开启通知")` 是同一个东西。antd 语义里只有 Switch（ToggleGroup 对应的是 Segmented/Button 组）。

**建议**：删除 `Toggle`（保留 `SwitchWithLabel`），`ToggleGroup` 改名 `SegmentedGroup` 或并入 `Segmented` 的多标签用法。**1.0 后这两个名字都要永久保留，现在必须二选一。**

### 2.3 SearchField / SearchInput 二选一（中优先级）

```go
func SearchField(c, query *string, opts ...ControlOption) ui.Element
func SearchInput(c, query *string, opts ...InputOption) ui.Element
```

同为搜索框，Option 类型还不同。保留 `SearchInput`（与 `Input` 家族的 Option 类型一致），删除 `SearchField`。

### 2.4 Badge 三函数收敛（中优先级）

```go
func Badge(c, count int, fn func(), opts ...BadgeOption) ui.Element
func BadgeDot(c, fn func()) ui.Element
func BadgeStatus(c, kind BadgeStatusKind, text string) ui.Element
```

**建议**：`BadgeDot` → `Badge(c, 0, fn, ant.BadgeAsDot())`；`BadgeStatus` 因参数结构差异较大（count→kind+text），可保留，但至少把 Dot 收进去。4 → 3。

### 2.5 Message / MessageTypeTyped 不对称（中优先级）

```go
func Message(c, text string, opts ...MessageOption)
func MessageTypeTyped(c, typ, text string)          // 指定类型要绕道这里
// 对比：Notify(c, title, description, opts ...NotifyOption) 类型走 Option
```

**建议**：类型统一走 Option：`ant.Message(c, "已保存", ant.StatusSuccess())`，删除 `MessageTypeTyped`（保留 `StatusInfo` 等常量）。

---

## 三、Item 数据结构与选择模型的 key 化

这是**改动面最大、也最值得在 1.0 前做最后决策**的一组。antd v5 的列表类控件普遍以 `key` 标识条目，而本库目前是"下标 / 字符串 / 自带 Key 字段"三种模型并存。

### 3.1 Item 结构字段命名不一致（高优先级）

| 结构 | 标识字段 | 显示字段 | 备注 |
|---|---|---|---|
| `AnchorItem` | `ID string` | `Label string` | 用 ID 不用 Key |
| `TransferItem` | `Key string` | `Label string` | ✔ 与 antd 一致 |
| `TreeNode` | `Key string`（留空用 Label） | `Label string` | ✔ |
| `TabItem` | **无 Key（按下标）** | `Label string` | — |
| `StepItem` | **无 Key（按下标）** | `Title string` | 显示字段还叫 Title 不叫 Label |
| `MenuItemData` | **无 Key** | `Label string`，回调 `OnSelect func()` 不带标识 | — |
| `TourStep` | 无 Key（按下标） | `Title` | — |

**建议**：1.0 前统一为：

1. 一切条目标识字段统一叫 `Key`（`AnchorItem.ID` → `Key`）；
2. 一切显示文字统一叫 `Label`（`StepItem.Title` 是 antd 官方字段名，可保留但应在约定文档写明例外）；
3. 条目回调统一带 Key：`MenuItemData.OnSelect func()` → `MenuItemData` 所在菜单的回调收 `func(key string)`，或 MenuItemData 增加 Key。

### 3.2 下标型选择控件考虑 key 化（需权衡，可保持现状）

`Tabs(selected *int)`、`Steps(current *int)`、`Segmented(selected *int)`、`ToggleGroup(selected *int)`、`Sidebar(selected *string)`（id 字符串）：

- **下标模型的问题**：条目增删/重排后，持久化在调用方状态里的 current 值会指向错误条目；动态标签页（可关闭）场景尤其脆弱。
- **key 模型的成本**：所有 Item 结构加 Key 字段、所有选择指针从 `*int` 变 `*string`，波及 5+ 控件和全部示例。

**建议**：两种可行路线，1.0 前必须定一个——

- **路线 A（推荐）**：保持 `*int` 下标为主，但在 Tabs 的 `TabItem` 增加 `Key string`，并提供 `TabsOnClose` 等回调按 Key 报告；文档明确"下标是持久化语义"仅适用于静态条目。
- **路线 B**：全部改 `*string` key 选择，与 antd v5 完全对齐，改动量大但一劳永逸。

不建议 1.0 后再决定——那意味着两套模型并存。

### 3.3 Table 分页复合 Option 与单粒度 Option 并存（低优先级）

```go
func TablePageSize(pageSize int) TableOption
func TableCurrent(current *int) TableOption
func TableOnPageChange(fn func(page int)) TableOption
func TablePagination(pageSize int, current *int, onPageChange func(page int)) TableOption  // 三合一
```

`TablePagination` 是前三个的复合糖。可以保留（常用组合），但文档应写明"复合版本与单粒度版本不可混用时的优先级"（当前实现是后设置者覆盖，需确认并在文档注明）。

---

## 四、命名一致性问题

### 4.1 回调 Option 命名后缀不统一（中优先级，可与 Option 统一一并做）

- `TableOnSort`、`TableOnPageChange`、`UploadOnChange`：**XxxOnYyy**（控件前缀 + On）
- `DropdownOnOpenChange` 类似；但 `Message` 的 `Dismiss` 是动词式全局函数——这个是合理的（fire-and-forget 语义）
- 建议公约：**控件级回调 Option 一律 `控件名 + On + 事件`**；全局动词函数仅限 Message/Notify/Dismiss 这类无控件实例的场景。

### 4.2 `SelectSearch` 命名（低优先级）

`SelectSearch(c, selected, options)` 是"可搜索的 Select"。按本库其他修饰命名惯例（`SelectMulti`、`SelectGrouped`），叫 `SelectSearchable` 或 `SelectWithSearch` 更明确。`SelectSearch` 容易被误读为"搜索结果选择器"。低优先级，但 1.0 后不可改。

### 4.3 `CheckboxIndeterminate` 命名（低优先级）

```go
func CheckboxIndeterminate(c, state *ui.CheckState, label string, opts ...) ui.Element
```

函数名描述的是**能力**而非控件（antd 是 Checkbox 的 indeterminate 属性）。可改为 `Checkbox(c, state *ui.CheckState, ...)` 复用主入口（CheckState 三态本身就是 indeterminate 的载体），减少一个入口。

---

## 五、公共 API 中 internal 类型的边界

### 5.1 `Locale = internal.Locale` 类型别名泄漏（高优先级）

```go
type Locale = internal.Locale   // ant 包导出的类型别名
func SetLocale(l Locale)
```

公共 API `SetLocale` 的参数类型直接绑定到 `internal.Locale` 结构。这意味着：

1. **1.0 冻结后 internal.Locale 的每一个字段都事实上成为冻结 API**（加字段尚可，改字段名/类型即破坏兼容）；
2. 用户用 `internal.Locale` 构造自定义文案时，需要 import internal 包（同 module 内可行，但语义上是"私有"的）。

**建议**（二选一）：

- **路线 A**：把 `Locale` 提升到 `locale` 子包或 ant 包内的正式文件，作为一等公共类型并冻结其字段；
- **路线 B**：`SetLocale` 收窄为 `SetLocale(l map[string]string)` 或 key-value patch 式 API（`ant.SetLocale(internal.Locale{Close: "关闭", ...})` 保持现状但文档承诺字段冻结）。

无论选哪条，**必须在 1.0 文档中明确 Locale 字段属于冻结面**——这是当前最容易被动破坏的隐性承诺。

### 5.2 通过别名导出的第三方类型清单需冻结确认（低优先级）

```go
type ChartAxes = chart.Axes
type CodeEditorState = editor.State
type MarkdownOptions = markdown.Options
type Locale = internal.Locale
```

这些别名意味着子包的字段也进入冻结面。建议在 1.0 文档中列一张"别名透传类型"清单，明确其字段同样受冻结承诺约束（或者声明透传类型不冻结、由子包自己的版本策略管理）。

---

## 六、泛型 API 的收口

### 6.1 泛型与非泛型的主次关系要写明（高优先级，纯文档）

当前并存的组合：

| 数据类型 | 特化入口 | 泛型入口 |
|---|---|---|
| string 单选 | `Select(c, *string, []string)` | `SelectOf[string]` |
| 字符串表格 | `Table(c, cols, [][]string)` | `TableOf[string]` |
| 多选 | `SelectMulti(c, *[]string, []string)` | （无泛型版） |
| 单选组 | `Radio[T]`（只有泛型版） | — |

**建议**：不需要删入口，但 1.0 文档必须写明：

- `Select`/`Table` 是 `SelectOf[string]`/`TableOf[string]` 的易用特化，行为完全一致（且 SelectOf 末尾注入的 syncFn 保证回调读到新值这一细节要写进泛型入口的文档）；
- 新增复杂控件优先做泛型主入口 + string 特化，而不是反向。

### 6.2 泛型化机会盘点（中优先级，按需采纳）

仍以 `*[]string` / `*string` 为状态的控件，实际业务常配自定义结构：

- `SelectMulti(c, selected *[]string, options []string)` → 可加 `SelectMultiOf[T comparable]`（items []SelectItem[T]）；
- `Cascader(c, path *[]string, nodes []CascaderNode)` → path 是纯字符串路径，泛型收益低，**建议保持现状**；
- `Transfer`（right *[]string）→ 可加 key 泛型版，收益中等；
- `TokenField`（tokens *[]string）→ 保持现状即可。

**建议**：1.0 前只补 `SelectMultiOf`（与 SelectOf 成对，Select 家族才算完整），其余按 1.0 后新增处理——新增不破坏冻结。

---

## 七、行为契约的显式化

以下不是签名问题，而是 1.0 承诺里必须写进文档的**行为契约**（当前靠注释和实现细节承载）：

1. **状态指针回写时序**：`*selected` 在用户回调执行前完成回写（SelectOf 的 syncFn 已保证），文档要写明"onChange 内读取状态指针必然是新值"——这是调用方代码正确性的依据。
2. **nil 状态指针的行为**：传 `nil` 状态指针（如 `Modal(c, nil, ...)`）是 panic 还是只读展示？建议逐控件审计后统一为 panic（fail fast），并写明。
3. **fire-and-forget 家族**：`Message`/`Notify`/`Confirm` 返回 void 是有意设计（非即时模式受控组件），文档要与其他受控控件明确区分，避免用户误以为返回值缺失是 bug。
4. **Dismiss 的 key 契约**：`Dismiss(c, key)` 中 key 为空串时关闭什么（当前实现是最早的 toast？需确认），必须在文档写明；同时 `Message`/`Notify` 不传 key 时自动分配单调 ID，返回值不回传 ID——若用户需要"关掉我刚发的提示"，当前 API 做不到，可考虑 `Message` 返回 `string`（key）——**这个改动 1.0 前做成本极低，1.0 后是破坏性变更**。
5. **并发契约**：formItemState 已加锁；但 Locale/SetLocale 的并发安全（运行中切换语言是否生效、是否需要重启）应在文档写明。

---

## 八、主题 / Token API 细节

### 8.1 `XxxName` 系列函数（低优先级）

```go
func DensityName(d Density) string
func ThemeName(t *AntToken) string
func PresetName(t *AntToken) string
```

三个"取名字"函数用途单一（调试/文档展示）。可保留，但建议统一前缀或收进 `String()` 方法：`Density` 本身是 string 类型，加 `(d Density) String()` 零成本；`ThemeName`/`PresetName` 建议改名 `TokenThemeName`/`TokenPresetName` 以明确是 Token 的查询方法。

### 8.2 颜色派生函数的暴露面（低优先级）

```go
func ActiveColor(t *ui.Theme, base ui.Color) ui.Color
func HoverColor / BgColor / BgHoverColor / BorderColor / HoverLightColor / SelectionBg / SelectionBgHover / ErrorBgFilledHover(...)
```

这些是内部派生算法的溢出（供高级用户自绘控件用）。1.0 前建议：

1. 全部加文档注释标明"派生算法，随主题版本演进"；
2. `ErrorBgFilledHover(t, danger)` 命名与参数关系不直观（danger 是什么色的 base？），可考虑收进 `Token.DangerHover()` 等 token 方法；若不动签名则至少补注释。

---

## 九、1.0 兼容性保障机制

**API 冻结的承诺必须机器执行，不能靠自觉：**

1. **导出面快照守卫**：CI 中用 [apidiff](https://pkg.go.dev/golang.org/x/exp/cmd/apidiff)（对比 v1.0.0 tag 与 HEAD）或直接对 `go doc ./ant` 输出做 golden 文件比对（项目已有 `TestDocsStatsUpToDate` 的守卫基建，加一个 `TestExportedAPISurface` 很自然）。任何导出签名变化 → CI fail，强制人工确认。
2. **废弃流程入文档**：1.0 前可以随手删（如本文建议的收敛项）；1.0 后重命名必须走"新增名字 + 旧名字保留并加 `// Deprecated:` 注释 → 至少一个大版本后删除"的流程。写入 AGENTS.md 与贡献文档。
3. **API 约定文档化**（`docs/design/` 新增一篇）：把隐性约定显式化——状态指针回写、位置参数公约（见 §1.1）、Option 命名公约、Item Key 字段约定、fire-and-forget 家族清单、别名透传类型清单（§5.2）。
4. **1.0 Release Notes 附破坏性清单**：把 v0.x → 1.0 的全部签名变化（本轮修复 + 本文建议）列成迁移表，方便存量用户升级。

---

## 十、不建议改动的部分

这些是已经做对的设计，1.0 文档中应作为**稳定承诺**明示，防止未来好心"优化"反而破坏：

1. **指针回写模式**（`ant.Checkbox(c, &checked, ...)`）：与即时模式 UI 天然契合，是这个库的身份特征；
2. **Option 函数值组合**（`ant.Button(c, "保存", ant.Primary(), ant.Danger())`）：比 struct 字面量更贴 antd 组合直觉；
3. **字符串枚举类型**（`ButtonType string` 等）：可读、可自定义扩展；
4. **单入口原则**（每控件一个 antd 命名入口、不设兼容别名）：在 1.0 前保持；1.0 后按 §九-2 的废弃流程执行；
5. **`Apply` / `Sub` 的主题作用域设计**（token 全局 + 子树覆盖）：模型清晰，保持。

---

## 十一、优先级总表

| # | 建议 | 优先级 | 类型 | 改动面 |
|---|---|---|---|---|
| 1.1 | 回调移出位置参数，确立参数顺序公约 | 🔴 高 | 破坏性 | 8–10 控件 |
| 1.2 | Markdown 改 Option 风格 | 🔴 高 | 破坏性 | 1 控件 |
| 2.1 | Splitter 四合一 | 🔴 高 | 破坏性 | 4 → 1 |
| 2.2 | Switch/Toggle 二选一 | 🔴 高 | 破坏性 | 删 1–2 |
| 5.1 | Locale 类型边界定型 | 🔴 高 | 承诺冻结 | 决策为主 |
| 3.1 | Item 字段统一 Key/Label | 🔴 高 | 破坏性 | 6 结构 |
| 3.2 | 选择模型 key 化路线决策（A/B） | 🔴 高 | 决策 | 视路线 |
| 7.4 | Message/Notify 返回 key | 🔴 高 | 破坏性(小) | 2 函数 |
| 九-1 | apidiff / 导出面快照守卫 | 🔴 高 | 机制 | 新增 CI |
| 2.3 | SearchField/SearchInput 二选一 | 🟡 中 | 破坏性 | 删 1 |
| 2.4 | BadgeDot 并入 Badge | 🟡 中 | 破坏性 | 删 1 |
| 2.5 | Message 类型走 Option | 🟡 中 | 破坏性 | 1 函数 |
| 4.1 | 回调 Option 命名公约 | 🟡 中 | 规范 | 文档+抽查 |
| 6.1 | 泛型/特化主次文档化 | 🟡 中 | 文档 | 文档 |
| 6.2 | SelectMultiOf 补齐 | 🟡 中 | 新增 | 1 控件 |
| 七 | 行为契约文档化（nil/时序/Dismiss/并发） | 🟡 中 | 文档 | 文档 |
| 1.3 | Icon size、Title level 收进 Option | 🟢 低 | 破坏性 | 2 控件 |
| 3.3 | TablePagination 优先级文档化 | 🟢 低 | 文档 | 文档 |
| 4.2 | SelectSearch 改名 | 🟢 低 | 破坏性 | 1 控件 |
| 4.3 | CheckboxIndeterminate 并入 Checkbox | 🟢 低 | 破坏性 | 删 1 |
| 5.2 | 别名透传类型清单 | 🟢 低 | 文档 | 文档 |
| 8.1 | XxxName 系列 | 🟢 低 | 破坏性(小) | 3 函数 |
| 8.2 | 颜色派生函数注释/收口 | 🟢 低 | 文档 | 注释 |

> 建议的落地顺序：先做"决策类"（3.2、5.1），再做"收敛类"（1.x、2.x、3.1、4.x、7.4），最后建机制（九）并写 1.0 迁移表。全部破坏性项应在**同一个 1.0-pre 版本**中一次性完成，让用户只经历一次迁移。

---

## 十二、逐条代码审核结论（2026-12-04，基于 commit `9ecf54c` 复核）

对第一至十一章共 23 条建议逐条对照代码核实。结论：**20 条成立**（部分有补充证据），**2 条修正**，**1 条撤回**。

### 12.1 需修正的条目

**① §1.1「回调不应作为位置参数」——修正：范围收窄**

逐个核实后，位置参数里的闭包分两类，性质完全不同：

| 闭包类型 | 实例 | 核实结论 |
|---|---|---|
| **事件回调**（真问题） | `Anchor(c, items, active, onSelect func(id string))`、`BackTop(c, onClick func(), opts...)` | ✔ 确属不一致，应移入 Option（`AnchorOnSelect` / `FloatOnClick` 已存在，BackTop 可复用） |
| **内容闭包**（不是问题） | `Accordion(fn)`、`Collapsible(label, open, fn)`、`Watermark(content)`、`BorderBeam(content)`、`Popover(anchor, open, body)`、`Tooltip(text, anchor)`、`FormItem(label, fn)`、`Carousel(pages []func)`、`SpaceCompact(items ...func)` | ✘ 这些是**必填子内容**，与 `Modal(body)` / `Card(title, body)` 的位置参数模式完全一致，不应移入 Option |

**修正后的公约**：*事件回调一律走 Option；内容闭包作为必填数据允许位置参数（children 语义）*。原文档把 Tooltip/Popover 的 anchor 等列入整改清单是误判，实际整改面从 8–10 个控件缩小为 **2 个**（Anchor、BackTop）。

**② §2.2「Switch/Toggle 二选一」——撤回**

核实代码（`ant/segmented.go:82`、`ant/switch.go:106`）：`Toggle` 是**保持按下的按钮**（编辑器工具条 B/I 场景，选中态主色浅底），`SwitchWithLabel` 是**开关轨道 + 旁边文字**，二者语义与视觉完全不同，**不应合并删除**。同理原文档中"ToggleGroup 改名 SegmentedGroup 或并入 Segmented"也不成立：`ToggleGroup` 映射 **antd Radio.Button 组**（连体按钮），`Segmented` 映射 **antd Segmented**，是两个不同的 antd 控件，都应保留。

**修正后的建议**：保留全部四个入口，仅在 1.0 约定文档中写明三者的映射关系（Toggle→工具条按压钮、Switch→antd Switch、ToggleGroup→antd Radio.Button、Segmented→antd Segmented），并在各自 godoc 强调区别（`Toggle` 的注释已具备，`SwitchWithLabel` 补一句即可）。

**③ §2.3「SearchField/SearchInput 二选一」——降级为命名澄清**

核实代码（`ant/native.go:92`、`ant/input.go:404`）：两者并非重复——`SearchField` 是 MyGo 原生 `SearchField` 原语的薄封装（**原生视觉**，无提交按钮），`SearchInput` 是 **antd Input.Search 形态**（主色提交按钮 + `OnSubmit` 回调）。功能定位不同，**不删**。

**修正后的建议**：问题只剩命名易误导（`Field` 听起来比 `Input` 更"antd 化"，实际相反）。两个方案二选一：`SearchField` → `NativeSearchField`（与 `NativeView` 命名呼应），或维持现名但 godoc 强化（现有注释已写明区别，可再加一句"antd 形态请用 SearchInput"）。

### 12.2 核实成立且证据更强的条目

- **§2.5**：`MessageType(typ Status) MessageOption` **已存在**（`ant/feedback.go:314`），`MessageTypeTyped` 是纯冗余糖，可直接删除，改动比预想更小。
- **§5.1**：ant 包已导出 `SetLocale` / `CurrentLocale` / `DefaultLocale` 三个函数 + `Locale = internal.Locale` 别名——**三个函数和全部字段一并进入冻结面**，比原文档表述的范围更大。
- **§7.4**：核实 MyGo `Context.CloseToast(id)` 的契约——**id 为空串时关闭全部 toast 并触发其 OnClose**。即 `Dismiss(c, "")` = 全部关闭，该契约可直接文档化（见新建议 N4）。
- **§3.3**：核实 `TablePagination` 是三字段的合并便捷形式（`ant/table.go:115`），混用单粒度 Option 时按传入顺序**后者覆盖**，符合标准 Option 语义，文档化即可（见新建议 N5）。
- **§4.1**：抽查 `TableOnSort` / `TableOnPageChange` / `StepsOnChange` / `FloatOnClick` / `TagClosable` 均已遵循「控件名 + On + 事件」公约，仅 `TagClosable`（关闭使能与回调合一）是合并语义例外——公约文档化时列出例外清单。

### 12.3 逐条结论总表

| 条目 | 结论 | 备注 |
|---|---|---|
| 1.1 回调位置参数 | ✅ 修正后成立 | 整改面缩至 Anchor / BackTop 两个 |
| 1.2 Markdown struct 指针 | ✅ 成立 | 全库唯一 |
| 1.3 Icon size / Title level | ✅ 成立 | |
| 2.1 Splitter 四合一 | ✅ 成立 | 签名核实 |
| 2.2 Switch/Toggle 二选一 | ❌ 撤回 | 语义不同 + ToggleGroup≠Segmented |
| 2.3 SearchField/SearchInput | 🔶 降级 | 功能不同，仅命名澄清 |
| 2.4 BadgeDot 并入 | ✅ 成立 | |
| 2.5 Message 类型走 Option | ✅ 成立（更强） | MessageType Option 已存在 |
| 3.1 Item 字段统一 | ✅ 成立 | 逐结构核实 |
| 3.2 选择模型决策 | ✅ 成立 | 下标（Tabs/Steps/Segmented/ToggleGroup）与 id（Sidebar）并存 |
| 3.3 TablePagination 优先级 | ✅ 成立 | 后者覆盖已核实 |
| 4.1 回调命名公约 | ✅ 成立 | TagClosable 列例外 |
| 4.2 SelectSearch | ✅ 成立 | |
| 4.3 CheckboxIndeterminate | ✅ 成立 | CheckboxGroup 是分组容器，与建议不冲突 |
| 5.1 Locale 边界 | ✅ 成立（更强） | 3 个函数 + 全字段均入冻结面 |
| 5.2 别名透传清单 | ✅ 成立 | 共 5 个别名 |
| 6.1 泛型主次文档化 | ✅ 成立 | |
| 6.2 SelectMultiOf 补齐 | ✅ 成立 | |
| 7.1–7.5 行为契约 | ✅ 成立 | 7.4 有 CloseToast 契约新证据 |
| 8.1 XxxName 系列 | ✅ 成立 | 位于 export.go |
| 8.2 颜色派生函数 | ✅ 成立 | |
| 九 保障机制 | ✅ 成立 | |
| 十 不建议改动 | ✅ 成立 | |

---

## 十三、补充建议（第二轮全量代码审读新增）

以下 7 条是逐条审核之外，重新通读全部代码后新发现的 API 稳定性 / 易用性建议：

### N1. 事件回调 vs 内容闭包的区分公约写入约定文档（🔴 高，修订 §1.1 的产物）

§12.1-① 确认了两类闭包的区分后，这条公约本身比"全移 Option"更值得冻结：

- **事件回调** → Option（`OnChange` / `AnchorOnSelect` / `FloatOnClick`…）
- **内容闭包**（children 语义）→ 位置参数，且**放在最后**（opts 之前的最后一个参数）

这条要写进 `AGENTS.md` 2.3 与 `docs/design/` 的 API 约定文档，是 1.0 后新增控件不走样的关键。

### N2. 图标 API 双轨表示统一（🟡 中）

当前图标有两条表示轨道：

| 入口 | 表示 | 用途 |
|---|---|---|
| `Icon(c, svgData string, size)`、`Button.WithIcon(svg string)` | **字符串**（包内常量，`parseSVG` 有缓存） | antd 内置图标 |
| `SVGIcon(c, svg *ui.SVG)`、`SidebarItemWithIcon(c, id, label, svg *ui.SVG)` | **预解析 `*ui.SVG`**（"Parse it once, not in the view"） | 用户自备 SVG |

问题：用户想在 Button 里用自备 SVG（已 `ui.ParseSVG` 的对象）做不到——`WithIcon` 只收 string。建议（二选一）：`WithIcon` 增加收 `*ui.SVG` 的姊妹 Option（`WithSVGIcon`），或全库统一为 string 轨道 + 提供 `ant.IconOf(svg *ui.SVG)` 兜底。至少在 godoc 写明"包内图标用常量、自备 SVG 用 SVGIcon"的使用边界。

### N3. godoc 全覆盖 + 导出注释守卫（🟡 中）

扫描全部导出函数：**仅 `Select` 一处缺直接 godoc**（注释块挂在上方 `SelectGroup` 结构前，`go doc` 里 Select 本体无文档）。1.0 前做一次全量 godoc 补齐（成本低），并把 golangci-lint 的 `revive` `exported` 规则开启防回退——1.0 后文档注释和签名一样属于承诺。

### N4. Dismiss 契约文档化 + `DismissAll`（🟡 中，§7.4 的落地形态）

已核实：`Dismiss(c, "")` 关闭全部 toast。建议：① 在 `Dismiss` godoc 写明空串契约；② 增加 `DismissAll(c)` 显式入口（一行糖）——空串魔法值 1.0 前补上糖，1.0 后就只能靠文档了。

### N5. Option 覆盖顺序契约文档化（🟡 中）

已核实 `TablePagination` 与单粒度 Option 混用时按**传入顺序后者覆盖**（标准 Option 语义）。这条隐式契约要写进 API 约定文档：「同一字段的多个 Option 按传入顺序生效、最后者胜出」，用户组合 Option 时的可预期性依据。

### N6. Locale 占位符契约显式化（🟡 中）

`internal/locale.go` 注明「字段值可含 fmt 占位符（如 %d）」——自定义 Locale 的用户必须知道**哪些字段是模板字段**（如 `ItemCountFormat` 含 %d），否则运行期文案缺占位符或格式错乱。建议：在 `SetLocale` godoc 与约定文档列出全部含占位符的字段清单，或约定"含 Format 后缀的字段必含占位符"并守卫。

### N7. `CurrentLocale` / `DefaultLocale` 纳入冻结面清单（🟢 低，§5.1 补充）

§5.1 决策 Locale 边界时，同步把 `SetLocale` / `CurrentLocale` / `DefaultLocale` 三个函数一并列入 1.0 冻结面清单（尤其 `DefaultLocale()` 返回内置默认文案，是"重置语言"的入口，签名与返回值一旦变更即是破坏）。

### N8. `Select` 补 godoc（🟢 低，即刻可做）

§N3 扫描的唯一漏网：`Select` 的文档注释挂在 `SelectGroup` 之前，函数本体缺 godoc。拆开即可（注释分两段，一段给 SelectGroup、一段给 Select）。

### 补充建议优先级总表

| # | 建议 | 优先级 | 类型 |
|---|---|---|---|
| N1 | 事件回调/内容闭包区分公约入文档 | 🔴 高 | 文档 |
| N2 | 图标双轨统一或边界文档化 | 🟡 中 | 破坏性(小)/文档 |
| N3 | godoc 全覆盖 + revive exported 守卫 | 🟡 中 | 机制 |
| N4 | Dismiss 空串契约 + DismissAll | 🟡 中 | 文档 + 新增 |
| N5 | Option 覆盖顺序契约 | 🟡 中 | 文档 |
| N6 | Locale 占位符字段清单 | 🟡 中 | 文档 |
| N7 | Locale 三函数入冻结面清单 | 🟢 低 | 文档 |
| N8 | Select 补 godoc | 🟢 低 | 修复 |

---

## 十四、第三轮审读：守卫强化与新发现（2026-12-04，基于 commit `a341785`）

### 14.1 全面确认结论

- **仓库状态**：工作区干净，最新提交 `a341785`（ci: apidiff internal 基线），CI run 47233415999 **8 个 job 全部 success**（其中 macOS Build 首跑因 runner 波动被取消，重跑失败 job 后通过，非代码问题）。
- **apidiff 守卫**：自比对通过；模拟破坏可精确检出；已在 CI 生效（job 名 `API compatibility (apidiff)`）。
- **前两轮 23 + 8 条建议**：除第十二章已修正/撤回的 3 条外，其余经复核无失效；AGENTS.md 已声明对齐 antd v6.7.2（commit `57545e3`）。

### 14.2 重要发现：apidiff 守卫的 internal 盲区（已修复）

**实测发现**（这不是建议，是已落地的修复）：`apidiff api/ant.txt ./ant` **不覆盖** internal 包导出类型的字段——把 `internal.Locale.ItemCountFormat` 重命名为 `ItemCountFormatX`（含用法同步修改，包正常编译）后，`./ant` 比对**无任何报警（exit=0）**。而 `Locale = internal.Locale` 是公共别名（§5.1），其全部字段属于冻结面。

**修复**（commit `a341785`）：新增第二个基线 `api/internal.txt`（`apidiff -allow-internal -w` 生成），`make api-check` 同时比对 ant 与 internal 两个包。实测重命名同一字段后，internal 基线可精确检出：

```
Incompatible changes:
- Locale.ItemCountFormat: removed
Compatible changes:
- Locale.ItemCountFormatX: added
```

至此 §5.1 的「Locale 字段冻结」承诺从纸面约定升级为 CI 机器执行。AGENTS.md §2.3 与 CHANGELOG 已同步更新。

### 14.3 新增建议（第三轮）

#### N9. 垂直分割线与 Affix 家族收敛（🟡 中）

核实代码后确认存在与 §2.1 Splitter 同型的收敛机会：

```go
func DashedVerticalDivider(c *ui.Context) ui.Element        // = VerticalDivider + dashed
func DottedVerticalDivider(c *ui.Context) ui.Element        // = VerticalDivider + dotted
func DividerVariantOf(v DividerVariant) DividerOption       // ← 已存在！
func Affix(c *ui.Context, top float32, fn func()) ui.Element
func AffixBottom(c *ui.Context, bottom float32, fn func()) ui.Element
```

**建议**：删除 `DashedVerticalDivider` / `DottedVerticalDivider`（用 `VerticalDivider(c, ant.DividerVariantOf(ant.DividerDashed))` 表达）；`AffixBottom` 收进 `Affix(c, opts...)` + `Bottom(float32)` Option（`top` 位置参数也可一并进 Option）。净减 2 个冻结面函数。

#### N10. pkg.go.dev 可运行示例（Example 函数）（🟡 中）

当前文档体系（docsite、samples、Gallery）都在仓库内，但 **pkg.go.dev 上 godoc 无示例**——Go 用户的第一个查阅入口是 pkg.go.dev。建议新增 `ant/example_test.go`（`ExampleButton` / `ExampleSelectOf` / `ExampleTableOf` 等标准 Example 函数），pkg.go.dev 会直接展示可编译代码。注意与 samples 片段的重复维护问题：让 Example 直接调用 samples 已注册的 demo（或反向由守卫比对），避免同一控件两份示例漂移。

#### N11. 范围类参数的钳制契约文档化（🟢 低）

核实代码：`Stepper` 对超界值自动 clamp（`numberBounds()` + `math.Max/Min`）；Pagination 的每页条数不在预设时自动并入预设集并排序。这类「非法输入自动归位」的行为是隐性契约，建议写入约定文档：「数值范围类参数（lo/hi、pageSize、进度值）统一自动钳制到合法区间，不 panic 不返回错误」——1.0 后该契约就是稳定承诺。

#### N12. `Dismiss` 与 fire-and-forget 家族的返回值补齐（🟡 中，§7.4 的完整形态）

§7.4 建议 `Message`/`Notify` 返回 key；本轮补充核实：`MessageKey` / `NotifyKey` Option 与 `Dismiss(c, key)` 已存在（commit `cdfd81e` 引入），只差「发出去时拿到 key」这最后一环——`Message(c, "已保存")` → `key := ant.Message(c, "已保存")`（返回 `string`），用户即可 `Dismiss(c, key)` 精确关闭/更新单条提示。**1.0 前补上成本一行、收益明显；1.0 后是破坏性变更。**

### 14.4 守卫机制现状小结

| 基线 | 覆盖 | 生成方式 |
|---|---|---|
| `api/ant.txt` | ant 包全部导出符号（144 构造函数 + Option + 类型 + 图标常量） | `apidiff -w`（固定版本） |
| `api/internal.txt` | internal 导出符号——**经 `Locale`/`SizeKind` 等别名泄漏进公共面的部分**（实测 ant 基线不覆盖其字段） | `apidiff -allow-internal -w` |

| # | 建议 | 优先级 | 类型 |
|---|---|---|---|
| N9 | Dashed/DottedVerticalDivider + AffixBottom 收敛 | 🟡 中 | 破坏性 |
| N10 | pkg.go.dev Example 函数 | 🟡 中 | 文档 |
| N11 | 范围钳制契约文档化 | 🟢 低 | 文档 |
| N12 | Message/Notify 返回 key | 🟡 中 | 破坏性(小) |

---

## 十五、与《逐控件 API 审核》的冲突修正（2026-12-04）

后续完成了对 MyGo 原生（v0.11.1）111 个构造函数的全量对照审核（见《mygo-antdesign-逐控件API审核-对齐MyGo原生.md》），项目确定「API 风格与 MyGo 原生保持一致」为 1.0 定稿方向。据此本文三处结论被修正：

1. **§2.1 Splitter「四合一」→ 撤销，改为改名对齐**：原生本身就是 `Split` / `SplitPercent` / `SplitVertical` / `SplitVerticalPercent` 四函数家族，合并会破坏原生一致性；定稿方案 = 四个函数改名去掉 "ter"。
2. **§2.3 SearchField 改名 → 撤销**：`ant.SearchField(c, &query)` 与原生 `SearchField(c, &query)` 名与参数完全一致，保留原名（保留其与 `SearchInput` 的功能区分）。
3. **§2.2 Toggle 撤回的再确认**：原生同时存在 `Switch(on)` 与 `Toggle(on, label)`，ant 的并存正是原生风格的映射。

其余章节结论不受影响；逐控件定稿签名、完整改名清单（约 15 个符号）与六条冻结公约以审核文档 §四、§五为准。
