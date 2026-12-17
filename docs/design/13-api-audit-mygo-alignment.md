# MyGo-AntDesign 逐控件 API 审核（对齐 MyGo 原生，1.0 定稿）

> **版本说明（v1.0 定稿记录，已归档）**：本文对照的是 MyGo v0.11.1（v1.x）的 API 形态；v2 保留了命名与
> 参数顺序约定，但构造函数不再接收 `c *ui.Context`、状态绑定由 `*T` 改为 `*ui.Signal[T]`，差异见
> [15 v2 迁移](15-v2-migration.md)。文中签名与代码示例仅供 v1.x 参考。

> 撰写时间：2026-12-04，基于 ant commit `a341785`、MyGo `v0.11.1`（go.mod 锁定版本）。
> 方法：从 `ui` 包源码提取全部 111 个原生构造函数签名，归纳其 API 风格规则；将 ant 包 144 个构造函数逐个对照，给出判定与 1.0 定稿签名；最后整体收敛为冻结公约。
> 关联文档：《API 易用性优化建议-1.0冻结前》（下称《建议》）。**本文修正《建议》中两处与 MyGo 原生风格冲突的结论（见 §六）。**
> **状态：§五变更清单已全部实施**（commit `52b7fdf`，复查修正 `ee6552d`），拍板结论见 §七；用户迁移表见 `08-migration.md` §6，机器守卫见 `api/ant.txt` + `api/internal.txt`（`make api-check`）。

---

## 一、MyGo 原生 API 的八条风格规则（从源码归纳）

```go
// 规则示例（全部摘自 ui 包源码）
func Button(c *Context, label string) Element              // 命名 = 原生控件名词
func PrimaryButton(c *Context, label string) Element       // 变体 = 独立构造函数
func Checkbox(c *Context, checked *bool, label string)     // 状态指针在前、数据居中
func NumberInput(c *Context, value *float64, lo, hi, step float64)  // 范围/步长是位置参数
func Segmented(c *Context, selected *int, labels ...string)         // 标签列表用变参
func SidebarItem(c *Context, id string, icon *SVG, label string)    // 图标 *SVG 紧邻文本
func Modal(c *Context, open *bool, fn func()) Element      // 内容闭包收尾
func SelectBase[T comparable](c *Context, selected *T) SelectParts[T]  // XxxBase 半托管公开
```

| # | 规则 | 原生证据 |
|---|---|---|
| R1 | **命名 = 原生控件名词**；MyGo 已覆盖的控件沿用其名（`TextInput` / `DateInput` / `TimeInput` / `Rating` / `Spinner` / `Breadcrumbs` / `Column` / `Split`） | 111 个函数 |
| R2 | **参数顺序**：状态指针在前 → 必填数据居中 → 内容闭包收尾 | `Checkbox(checked, label)`、`Modal(open, fn)` |
| R3 | **范围/步长是位置参数**（MyGo 无 Option 机制，一切可选数据也进位置参数或变体构造器） | `NumberInput(value, lo, hi, step)`、`Rating(value, max)`、`Meter(value, lo, hi, levels)`、`DecimalInput(value, lo, hi, step)` |
| R4 | **字符串标签列表用变参** `labels ...string` | `Segmented`、`Tabs`、`AlertDialog(buttons ...string)` |
| R5 | **图标是 `*SVG`**，作为位置参数紧邻其宿主文本 | `SidebarItem(id, icon, label)`、`Icon(s *SVG)` |
| R6 | **内容闭包位置参数**（children 语义） | `Accordion(fn)`、`TreeItem(label, open, children)` |
| R7 | **`XxxBase` 半托管构造器公开**，供自绘视觉复用原生交互 | `SelectBase[T]`、`CheckboxBase`、`TabsBase`、`ToggleBase` |
| R8 | **变体用独立构造函数**（`PrimaryButton`），无 Option 机制 | — |

---

## 二、ant 的偏离模式与判定原则（整体考虑）

ant 在原生之上引入了 Option 层与 antd 语义，不可能也不应该 100% 复刻原生。判定原则：

- **P1 同名同义控件**（MyGo 已有对应物）：**名字与参数顺序对齐原生**；可选数据允许从位置参数降为 Option（这是 ant 相对原生唯一的系统性放宽，因为 antd 的 min/max/icon 等是可选语义）。
- **P2 antd 独有控件**（原生无对应）：antd 命名 + Option 风格（`Popconfirm` / `Upload` / `Pagination`…）。
- **P3 增强型控件**（原生有、ant 功能更强，如 `Tabs` 带 icon/disabled）：保持与原生子集兼容的参数顺序，新增数据走 Option 或结构体。
- **P4 数据驱动 vs 闭包驱动**：原生偏好闭包声明式（`Tree(fn)`、`MenuButton(build)`），antd 偏好数据结构（`TreeNode` / `MenuItemData`）。ant 保留数据驱动（更贴 antd 心智），文档写明映射。
- **P5 变体构造 vs Option**：原生用变体构造器，ant 用 Option（antd `type` 语义）。**保留 Option 路线，不再新增变体构造器**；但与原生重名的变体需让位（见 `Link` 冲突）。

判定标记：✅ 与原生一致 / 🔧 调整（改名或参数）/ ⚖️ 有意偏离·保留（antd 语义）/ ❗需拍板。

---

## 三、逐控件审核表

### 3.1 基础输入（20）

| ant 现状（省略 `*ui.Context`） | MyGo 原生对应 | 判定 | 1.0 定稿 |
|---|---|---|---|
| `Input(value *string, opts ...InputOption)` | `TextInput(value *string)` | ❗🔧 | 改名 `TextInput`（AGENTS.md「同类型控件按 MyGo 命名」的存量违例；`TextInputBuffer` 已是原生名，改后成对）。Option 类型名可保留 `InputOption` 或一并改 `TextInputOption`（建议一并改） |
| `TextArea(value, opts)` / `TextAreaBuffer(value, opts)` | `TextArea` / `TextAreaBuffer` | ✅ | 保持 |
| `TextInputBuffer(value *ui.TextBuffer, opts)` | `TextInputBuffer` | ✅ | 保持 |
| `NumberInput(value *float64, opts ...InputOption)` | `NumberInput(value, lo, hi, step)` | ⚖️ | 保留（antd min/max 可选 → Option `NumberRange/NumberStep`）；文档标注与原生 5 位置参数的映射 |
| `DecimalInput(value *string, opts ...ControlOption)` | `DecimalInput(value, lo, hi, step string)` | ⚖️ | 同上保留 |
| `Stepper(value *float64, opts ...ControlOption)` | `Stepper(value, lo, hi, step)` | ⚖️ | 同上保留 |
| `Slider(value *float64, lo, hi float64, opts ...ControlOption)` | `Slider(value, lo, hi)` | ✅ | 保持（lo/hi 位置参数与原生完全一致） |
| `RangeSlider(low, high *float64, opts ...ControlOption)` | `RangeSlider(low, high, lo, hi, step)` | ⚖️ | 保留（范围 Option 化） |
| `DatePicker(date *time.Time, opts ...InputOption)` | `DateInput(date *time.Time)` | ❗🔧 | 改名 `DateInput` |
| `TimePicker(tm *time.Time, opts ...InputOption)` | `TimeInput(tm *time.Time)` | ❗🔧 | 改名 `TimeInput` |
| `DateRangePicker(start, end *time.Time, opts ...InputOption)` | 无（antd range） | ⚖️ | 保持 |
| `SearchField(query *string, opts ...ControlOption)` | `SearchField(query *string)` | ✅ | 保持（**《建议》§2.3 的改名建议撤销**——ant 名即原生名） |
| `SearchInput(query *string, opts ...InputOption)` | 无（antd Input.Search） | ⚖️ | 保持 |
| `Select(selected *string, options []string, opts ...ControlOption)` | `Select(selected, options)` | ✅ | 保持 |
| `SelectOf[T comparable](selected *T, items []SelectItem[T], opts)` | `SelectBase[T]`（半托管） | ✅ | 保持（构建于 `ui.SelectBase`，与原生泛型一致） |
| `SelectMulti(selected *[]string, options []string, opts)` | 无 | ⚖️ | 保持 |
| `SelectSearch(selected *string, options []string, opts)` | 无 | ⚖️ | 保持（《建议》§4.2 改名建议撤销——与原生 SearchField 命名逻辑一致） |
| `SelectGrouped(selected *string, groups []SelectGroup, opts)` | 无 | ⚖️ | 保持 |
| `Combobox(selected *string, options []string, opts)` | `Combobox(selected, options)` | ✅ | 保持 |
| `AutoComplete(value *string, suggestions []string, opts ...ControlOption)` | `Autocomplete(value, suggestions)` | 🔧 | 改名 `Autocomplete`（camelCase 对齐原生；纯拼写） |
| `EditableText(value *string, opts ...ControlOption)` | `EditableText(value)` | ✅ | 保持 |
| `Mentions(value *string, options []string, opts ...ControlOption)` | 无 | ⚖️ | 保持 |
| `TokenField(tokens *[]string, suggestions []string, opts ...ControlOption)` | `TokenField(tokens, suggestions)` | ✅ | 保持 |

### 3.2 选择 / 开关（14）

| ant 现状 | MyGo 原生 | 判定 | 1.0 定稿 |
|---|---|---|---|
| `Checkbox(checked *bool, label string, opts ...ControlOption)` | `Checkbox(checked, label)` | ✅ | 保持 |
| `CheckboxGroup(label string, fn func(), opts ...ControlOption)` | `CheckboxGroup(label, fn)` | ✅ | 保持（逐参数一致） |
| `CheckboxIndeterminate(state *ui.CheckState, label string, opts ...ControlOption)` | `CheckboxState(state *CheckState, label string)` | ❗🔧 | 改名 `CheckboxState`（原生名；三态指针本身即 indeterminate 语义）。替代《建议》§4.3 的「并入 Checkbox」方案 |
| `Radio[T comparable](selected *T, value T, label string, opts ...ControlOption)` | `Radio[T](selected, value, label)` | ✅ | 保持（逐参数一致） |
| `RadioGroup(fn func())` | `RadioGroup(fn)` | ✅ | 保持 |
| `Switch(on *bool, opts ...ControlOption)` | `Switch(on *bool)` | ✅ | 保持 |
| `SwitchWithLabel(on *bool, label string, opts ...ControlOption)` | 无（原生 Checkbox 带标签） | ⚖️ | 保持（**《建议》§2.2 撤回的二次确认**：原生本身就是 `Switch` 与 `Toggle` 并存） |
| `Toggle(on *bool, label string, opts ...ControlOption)` | `Toggle(on, label)` | ✅ | 保持（逐参数一致） |
| `ToggleGroup(selected *int, labels []string, opts ...ControlOption)` | `ToggleGroup(fn func())` | ⚖️❗ | **语义冲突**：原生 ToggleGroup 是闭包组，ant 是 antd Radio.Button 连体组。建议保留 ant 语义 + godoc 显式声明与原生同名控件的语义差异（换肤库对同名词做语义升级需明示） |
| `Segmented(selected *int, labels []string, opts ...ControlOption)` | `Segmented(selected, labels ...string)` | ⚖️ | 保持切片形式（与 ToggleGroup/结构体 items 风格统一）；文档映射变参 ↔ 切片 |
| `Rate(value *int, max int, opts ...ControlOption)` | `Rating(value *int, max int)` | ❗🔧 | 改名 `Rating`（antd 名 Rate vs 原生 Rating；参数完全一致） |
| `Cascader(path *[]string, nodes []CascaderNode, opts ...CascaderOption)` | 无 | ⚖️ | 保持 |
| `TreeSelect(selected *string, nodes []TreeNode, opts ...TreeSelectOption)` | 无 | ⚖️ | 保持 |
| `ColorPicker(color *ui.Color, opts ...ControlOption)` | `ColorPicker(color *ui.Color)` | ✅ | 保持（名与参数一致）；`ColorPanel` ⚖️ antd 保持 |

### 3.3 按钮与操作（8）

| ant 现状 | MyGo 原生 | 判定 | 1.0 定稿 |
|---|---|---|---|
| `Button(label string, opts ...ButtonOption)` | `Button(label)` + `PrimaryButton(label)` 变体 | ⚖️ | 保持 Option 路线（antd type 语义）；不再新增变体构造器（P5） |
| `ButtonOption Link()`（按钮变体） | — | 🔗❗ | 若 `Hyperlink` 改名 `Link`（见下），此变体必须先改名 `ButtonLink()`，否则包级重名 |
| `Hyperlink(label, url string, opts ...LinkOption)` | `Link(label, url)` | ❗🔧 | 改名 `Link`（已核实包内无 Link 图标常量冲突，唯一障碍是 Button 变体联动改名）。`LinkDisabled()` Option 同步改 `HyperlinkDisabled`→`LinkDisabled`（注意与 ButtonOption.Link 不混淆，类型已不同） |
| `BackButton(r *ui.Router)` / `ForwardButton(r *ui.Router)` | `BackButton(r)` / `ForwardButton(r)` | ✅ | 保持 |
| `FloatButton(opts ...FloatButtonOption)` | 无 | ⚖️ | 保持 |
| `BackTop(onClick func(), opts ...FloatButtonOption)` | 无 | 🔧 | `onClick` 移入 Option（`FloatOnClick` 已存在）——《建议》§1.1 修正版落地 |
| `SpaceCompact(items ...func(*ui.Context))` | 无 | ⚖️ | 保持（内容闭包收尾，符合 R6） |
| `Icon(svgData string, size float32, opts ...IconOption)` / `SVGIcon(svg *ui.SVG)` | `Icon(s *SVG)` | ⚖️ | 保持 string 缓存轨道（svgCache 已实现，性能无忧）；`SVGIcon` 即原生 `Icon(*SVG)` 的对位入口（《建议》N2 维持） |

### 3.4 容器 / 布局（20）

| ant 现状 | MyGo 原生 | 判定 | 1.0 定稿 |
|---|---|---|---|
| `Accordion(fn func())` / `AccordionItem(title string, open *bool, fn func())` | `Accordion(fn)` / `AccordionItem(title, open, fn)` | ✅ | 保持 |
| `Splitter(size *float32, first, second func())` + `SplitterPercent` / `SplitterVertical` / `SplitterVerticalPercent` | `Split` / `SplitPercent` / `SplitVertical` / `SplitVerticalPercent` | ❗🔧 | **全部改名去掉 "ter"**。原生本身就是这四个函数——**《建议》§2.1 的「四合一」方案撤销**，改为改名对齐（合并反而破坏原生一致性） |
| `Collapsible(label string, open *bool, fn func())` | `Collapsible(label, open, fn)` | ✅ | 保持 |
| `Collapse(items []CollapseItem, opts ...CollapseOption)` | 无 | ⚖️ | 保持（antd Collapse 多面板数据驱动；与 Collapsible 语义不同层） |
| `Divider(opts ...DividerOption)` / `VerticalDivider(opts ...DividerOption)` | `Divider(c)` | ⚖️ | 保持（antd 分割线带文字/变体）；`DashedVerticalDivider` / `DottedVerticalDivider` 🔧 按《建议》N9 删除（`DividerVariantOf` 已存在） |
| `Row(opts ...RowOption)` / `Col(span int, opts ...ColOption)` | `Row(c)` / `Column(c)` | ⚖️ | 保持（antd Grid 语义 Col；`Column` 名让位 antd） |
| `Grid(cols int)` | `Grid(c)`（列数由布局属性） | ⚖️ | 保持 |
| `Flex(opts ...FlexOption)` / `Space(opts ...SpaceOption)` | 无 | ⚖️ | 保持 |
| `Form(fn func(), opts ...FormOption)` | `Form(fn)` | ✅ | 保持 |
| `FormItem(label string, fn func(), opts ...FormItemOption)` | `Field(label, fn)` | ⚖️ | 保持 antd `Form.Item` 命名；文档映射原生 `Field` |
| `FormGroup(legend string, fn func())` | `Fieldset(legend, fn)` | ❗🔧 | 改名 `Fieldset`（原生名直白且无 antd 对应名；FormGroup 是自造词） |
| `Card(title string, body func(), opts ...CardOption)` | 无 | ⚖️ | 保持（3 位置参数合规） |
| `Tabs(selected *int, items []TabItem, opts ...TabsOption)` | `Tabs(selected, labels ...string)` | ⚖️ | 保持结构体 items（需要 icon/disabled，P3）；文档映射 |
| `Affix(top float32, fn func())` / `AffixBottom(bottom float32, fn func())` | 无 | 🔧 | 按《建议》N9：`Affix(c, first, second, opts...)` + `Bottom(float32)` Option，删 `AffixBottom` |
| `Toolbar(fn func())` | `Toolbar(fn)` | ✅ | 保持 |
| `Scroll` / `ScrollBoth` / `ScrollHorizontal` | 同名 | ✅ | 保持 |
| `GridView(s *ui.GridState, n int, item func(i int), opts ...GridOption)` | `GridView(s, n, minWidth, height, item)` | ⚖️ | 保持（尺寸 Option 化） |
| `List(state *ui.ListState, n int, row func(int), opts ...ListOption)` | 无（原生 Outline/Table） | ⚖️ | 保持 |
| `Masonry(cols int, items []func(*ui.Context))` | 无 | ⚖️ | 保持 |
| `Watermark(text string, content func())` | 无 | ⚖️ | 保持 |
| `Popover(anchor func(*ui.Context) ui.Element, open *bool, body func())` | `Popover(anchor Element, open *bool, fn func())` | ⚖️ | 保持（anchor 用闭包以支持即时模式动态构建；原生收静态 Element——差异需 godoc 注明） |

### 3.5 反馈（15）

| ant 现状 | MyGo 原生 | 判定 | 1.0 定稿 |
|---|---|---|---|
| `Alert(title string, opts ...AlertOption)` | 无 | ⚖️ | 保持 |
| `Modal(open *bool, title string, body func(), opts ...ModalOption)` | `Modal(open *bool, fn func())` | ⚖️ | 保持（antd Modal 有 title；3 位置参数合规） |
| `Confirm(open *bool, title, message string, opts ...ModalOption)` | `AlertDialog(open, title, message, buttons ...string) int` | ⚖️ | 保持（受控指针模式 vs 原生返回 index 的即发模式，两种范式并存合理）；文档映射 |
| `Drawer(open *bool, title string, body func(), opts ...DrawerOption)` | 无 | ⚖️ | 保持 |
| `Message(text string, opts ...MessageOption)` / `Notify(title, description, opts ...NotifyOption)` / `Notification(open *bool, title, description, opts ...NotifyOption)` | 无（原生 ToastBase 体系） | ⚖️ | 保持；`MessageTypeTyped` 🔧 删除（`MessageType(Status)` Option 已存在，《建议》§2.5）；`Message`/`Notify` 🔧 返回 key（《建议》N12/§7.4） |
| `Dismiss(c, key string)` | 无 | ⚖️ | 保持 + `DismissAll`（《建议》N4） |
| `Spin(opts ...SpinOption)` | `Spinner(c)` | ❗🔧 | 改名 `Spinner`（antd 名 Spin vs 原生 Spinner；ant 仅换肤无语义增益，按 P1 对齐） |
| `Progress(value float64, opts ...ProgressOption)` | `Progress(value)` | ✅ | 保持 |
| `ProgressCircle(value float64, opts ...ProgressOption)` | 无 | ⚖️ | 保持 |
| `Skeleton(opts ...SkeletonOption)` | 无 | ⚖️ | 保持 |
| `Popconfirm(trigger func(*ui.Context) ui.Element, opts ...PopconfirmOption)` | 无 | ⚖️ | 保持 |
| `Tooltip(text string, anchor func(*ui.Context) ui.Element, opts ...TooltipOption)` | `TooltipBase(anchor Element, fn)` | ⚖️ | 保持（同 Popover 理由） |
| `Tour(open *bool, steps []TourStep, current *int, opts ...TourOption)` | 无 | 🔧 | 4 位置参数违反 AGENTS ≤3 规则：`current` 移入 Option（`TourCurrent(*int)`） |
| `Empty(opts ...EmptyOption)` | 无 | ⚖️ | 保持 |
| `QRCode(content string, opts ...QRCodeOption)` | 无 | ⚖️ | 保持 |

### 3.6 导航（11）

| ant 现状 | MyGo 原生 | 判定 | 1.0 定稿 |
|---|---|---|---|
| `Anchor(items []AnchorItem, active *int, onSelect func(id string), opts ...AnchorOption)` | 无 | 🔧 | `onSelect` 移入 Option `AnchorOnSelect(func(id string))`（《建议》§1.1 修正版落地） |
| `Breadcrumb(items []BreadcrumbItem, opts ...BreadcrumbOption)` | `Breadcrumbs(items []string, chosen *int)` | ❗⚖️ | 二选一拍板：改名 `Breadcrumbs`（对齐原生复数）或保留 `Breadcrumb`（antd 单数惯例）。**建议改名**——原生复数指其"多段"语义，与 antd 无语义冲突 |
| `ContextMenu(target func(*ui.Context), items []ContextMenuItem, ...)` | `ContextMenuBase(target Element, open *bool)` | ⚖️ | 保持 |
| `Dropdown(label string, items []MenuItemData, opts ...DropdownOption)` | `MenuButton(label, build func(m *Menu))` | ⚖️ | 保持（数据驱动 P4；文档映射 builder 模式） |
| `Pagination(current *int, total int, opts ...PaginationOption)` | 无 | ⚖️ | 保持 |
| `Sidebar(selected *string, fn func(), opts ...SidebarOption)` | `Sidebar(selected, fn)` | ✅ | 保持 |
| `SidebarItem(id, label string)` + `SidebarItemWithIcon(id, label string, svg *ui.SVG)` | `SidebarItem(id string, icon *SVG, label string)` | ❗🔧 | 收敛为一个入口：`SidebarItem(c, id, label, opts...)` + `SidebarIcon(*ui.SVG)` Option，删除 `SidebarItemWithIcon`（原生图标虽是位置参数，但可选图标在 ant 属 Option 化范围，见 P1 放宽原则） |
| `SidebarSection(title string, open *bool, fn func())` | `SidebarSection(title, open, fn)` | ✅ | 保持 |
| `Steps(current *int, items []StepItem, opts ...StepsOption)` | 无 | ⚖️ | 保持（3 位置参数合规） |
| `Breadcrumb` 外的导航辅助（`BackButton` 等） | — | ✅ | 已在 3.3 |

### 3.7 数据展示（30+）

| ant 现状 | MyGo 原生 | 判定 | 1.0 定稿 |
|---|---|---|---|
| `Avatar(name string, opts ...AvatarOption)` | `Avatar(name string, image *Bitmap)` | ⚖️ | 保持（image 可选 → Option，P1 放宽原则的典型） |
| `Badge(count int, fn func(), opts ...BadgeOption)` + `BadgeDot` / `BadgeStatus` | `Badge(text string)` | ⚖️ + 🔧 | Badge 语义不同（antd 徽标数 vs 原生文本徽章）保留；`BadgeDot` 按《建议》§2.4 并入 |
| `Table(columns []TableColumn, rows [][]string, opts ...TableOption)` / `TableOf[T]` | `Table(s *ListState, columns, n, cell func(row,col))` | ⚖️ | 保持（数据驱动重设计是本库核心价值；`TableOf` 泛型行结构含 Key 已解决动态数据问题）；文档映射原生 state 驱动 |
| `Timeline(items []TimelineItem, opts ...TimelineOption)` / `Descriptions(items, opts)` / `Statistic(title string, value float64, opts)` / `Tag(text string, opts ...TagOption)` | 无 | ⚖️ | 保持 |
| `Image(src ui.ImageSource, opts ...ImageOption)` | `Image(src ImageSource)` | ✅ | 保持 |
| `Video(p *ui.VideoPlayer)` / `OpenVideo(path string)` | `Video(p)` | ✅ | 保持 |
| `Markdown(src string, o *MarkdownOptions)` | 无 | 🔧 | 改 `opts ...MarkdownOption`（《建议》§1.2） |
| `ChartPlot(axes ChartAxes, build func(area ui.Element))` | 无 | ⚖️ | 保持 |
| `Code(s string)` / `CodeBlock(src string)` / `Keyboard(s string)` | 无 | ⚖️ | 保持 |
| `Paragraph(s string, opts ...TextOption)` / `TextMuted(s string)` / `Title(s string, level TitleLevel)` | `Text(s string)` | ⚖️ | 保持（**纯文本用原生 `ui.Text`**——换肤库定位：Typography 增强走 ant，基础文本原生直用；文档明示） |
| `Meter(value float64, opts ...MeterOption)` | `Meter(value, lo, hi, levels)` | ⚖️ | 保持（antd min/max 可选） |
| `Tree(nodes []TreeNode, opts ...TreeOption)` | `Tree(fn)` + `TreeItem(label, open, children)` | ⚖️ | 保持（数据驱动 P4；闭包式需求可用原生 `ui.Tree` + ant 皮） |
| `Transfer(items []TransferItem, right *[]string, opts ...TransferOption)` / `Upload(opts ...UploadOption)` | 无 | ⚖️ | 保持 |
| `Calendar(date *time.Time, opts ...ControlOption)` | `Calendar(date *time.Time)` | ✅ | 保持 |
| `Carousel(pages []func(*ui.Context), opts ...CarouselOption)` | 无 | ⚖️ | 保持 |
| `ColorPanel(color *ui.Color, opts ...ControlOption)` | `ColorWell(color *ui.Color)` | ⚖️ | 保持（antd 色板 vs 原生取色器井，语义不同层） |
| `WebView(v ui.NativeWebView)` / `NativeView(v ui.PlatformView)` | 同名 | ✅ | 保持 |
| `FindBar(open *bool, query *string, opts ...FindBarOption)` | `FindBar(open, query, matches int, current *int)` | ⚖️ | 保持（matches/current Option 化；原生 5 位置参数 vs AGENTS ≤3 规则，ant 方案合规且等价） |
| `CodeEditor(st *CodeEditorState)` / `DiffView(st *EditorDiffState)` | 无 | ⚖️ | 保持 |
| `Rating` → 见 3.2 `Rate` | — | — | — |

### 3.8 与原生逐参数一致的控件（✅ 名单，冻结时原样承诺）

`Checkbox` `CheckboxGroup` `Radio[T]` `RadioGroup` `Switch` `Toggle` `Collapsible` `Accordion` `AccordionItem` `Form` `Toolbar` `Sidebar` `SidebarSection` `Slider`（含 lo/hi）`Select` `Combobox` `TokenField` `SearchField` `EditableText` `Calendar` `Image` `Video` `Progress` `ColorPicker` `Scroll` 系列 `BackButton`/`ForwardButton` `WebView`/`NativeView` `Table`（泛型 `SelectOf` 与 `SelectBase[T]` 同构）——共 27 个，**这些是风格的锚点**。

---

## 四、整体定稿：六条冻结公约（并入 AGENTS.md 2.3）

1. **原生同名同义控件**：用原生名与原生参数顺序；可选数据/行为降为 Option（ant 对原生唯一的系统性放宽）。
2. **antd 独有控件**：antd 命名 + Option 风格；原生无对应不硬造原生味名字。
3. **位置参数 ≤3**（已有规则维持）：状态指针 → 必填数据 → 内容闭包。
4. **事件回调一律 Option；内容闭包位置参数收尾**（《建议》N1）。
5. **标签列表统一切片** `[]string` / `[]XxxItem`（不随原生变参；与结构体 items 风格自洽），文档标注与原生变参的映射。
6. **同名词语义升级必须 godoc 显式声明**（如 `ToggleGroup`：原生=闭包组，ant=antd Radio.Button 组），防止用户按原生心智误用。

---

## 五、1.0 定稿变更清单（改名/迁移表）

| 现名 | 定稿名 | 依据 | 联动 |
|---|---|---|---|
| `Splitter` / `SplitterPercent` / `SplitterVertical` / `SplitterVerticalPercent` | `Split` / `SplitPercent` / `SplitVertical` / `SplitVerticalPercent` | 原生 R1 | samples/gallery 全量替换 |
| `Input` | `TextInput` | 原生 R1 | `InputOption`→建议同步 `TextInputOption`；`SearchInput` 保留（antd Input.Search 语义） |
| `DatePicker` / `TimePicker` | `DateInput` / `TimeInput` | 原生 R1 | 无 |
| `Rate` | `Rating` | 原生 R1 | 无 |
| `Spin` | `Spinner` | 原生 R1 | `SpinTip`/`SpinCenter`→`SpinnerTip`/`SpinnerCenter` |
| `Hyperlink` | `Link` | 原生 R1 | **先**将 ButtonOption `Link()` 改 `ButtonLink()`（包级重名冲突） |
| `AutoComplete` | `Autocomplete` | 原生拼写 | 无 |
| `CheckboxIndeterminate` | `CheckboxState` | 原生 R1 | 无 |
| `FormGroup` | `Fieldset` | 原生 R1 | 无 |
| `Breadcrumb` | `Breadcrumbs` | 原生 R1（复数） | ❗需拍板 |
| `Anchor` 参数 | `onSelect` → `AnchorOnSelect` Option | AGENTS ≤3 + 回调公约 | 无 |
| `BackTop` 参数 | `onClick` → 复用 `FloatOnClick` | 同上 | 无 |
| `Tour` 参数 | `current *int` → `TourCurrent` Option | AGENTS ≤3 | 无 |
| `SidebarItemWithIcon` | 删除 → `SidebarItem(c, id, label, opts...)` + `SidebarIcon(*ui.SVG)` | 原生单入口 R5 + P1 | 无 |
| `DashedVerticalDivider` / `DottedVerticalDivider` | 删除 → `VerticalDivider(c, ant.DashedDivider())` / `ant.DottedDivider()`（二者后于第三轮改名 `DividerDashed()` / `DividerDotted()`） | 《建议》N9 | 无 |
| `AffixBottom(c, bottom, fn)` | 改为 `Affix(c, fn, opts...)` + `AffixTop(top)` / `AffixBottom(bottom)` Option（实施定名，与原生 `AffixBottom` 名义一致） | 《建议》N9 | 无 |
| `MessageTypeTyped` | 删除（`MessageType(Status)` 已存在） | 《建议》§2.5 | 无 |
| `Markdown` 参数 | `*MarkdownOptions` → `opts ...MarkdownOption` | 《建议》§1.2 | 无 |
| `Message` / `Notify` 返回值 | `void` → `string`（key） | 《建议》N12/§7.4 | 无 |
| `ButtonOption` / `ControlOption` / `TextInputOption` | 统一为 `ControlOption`；`OnChanged` → `OnChange`，`ControlSize` / `InputSize` → `Size` 等 14 个重复入口删除 | 《建议》开篇拆出项（1.0 前最后一项） | 对照表 `08` §6；`Invalid` 在输入框上与 `InputError()` 等价 |

> 改名清单共涉及 **约 15 个导出符号**，全部应在**同一个 1.0-pre 版本**完成（配合 `make api-baseline` 更新基线并在 CHANGELOG 给出迁移表）。

---

## 六、对《建议》文档的修正（以本文为准）

1. **§2.1 Splitter「四合一」→ 改为「改名对齐」**：原生 MyGo 本身就是 `Split` 四函数家族（R1），合并会破坏原生一致性。定稿 = 改名，不合并。
2. **§2.3 SearchField「改名 NativeSearchField」→ 撤销**：`ant.SearchField(c, &query)` 与原生 `SearchField(c, &query)` 名与参完全一致，保留原名。
3. **§2.2 Toggle 撤回的再确认**：原生同时存在 `Switch(on)` 与 `Toggle(on, label)`，ant 的并存是原生风格的正确映射。
4. **§3.2 选择模型**：维持结论，但补充证据——原生 `Segmented(selected *int, labels ...string)` 同为下标模型，ant 的 `*int` 选择与原生一致，路线 A（保下标）进一步坐实。

---

## 七、需拍板事项汇总

| # | 决策点 | 选项 | 本文倾向 |
|---|---|---|---|
| Q1 | 改名清单（§五）整体执行？ | A. 全部改名对齐原生 / B. 保留 antd 名 + 映射表文档 | **A**（用户已明确"风格跟 MyGo 原生保持一致"） |
| Q2 | `Breadcrumb` → `Breadcrumbs`？ | 改名 / 保留 antd 单数 | 改名（原生复数无语义冲突） |
| Q3 | `ToggleGroup` 同名不同义的处理 | A. 保留 + godoc 声明语义差异 / B. 改名避开（如 `ButtonGroup`） | A（antd Radio.Button 是标准语义，改名反而丢失 antd 对应） |
| Q4 | `InputOption` 是否随 `TextInput` 改名 | 同步改 / 保留 | 同步改（一次到位） |
| Q5 | 范围参数（NumberInput/DecimalInput/Stepper/RangeSlider/Meter）Option 化 vs 原生位置参数 | 保留 Option / 对齐原生位置参数 | 保留 Option（antd min/max 是可选语义，位置参数会强迫每次填 0-100；已在 AGENTS.md 有 `NumberRange` 示例约定） |

**拍板结果（2026-12-04）**：Q1 = A（全部改名）；Q2 = 改名 `Breadcrumbs`；Q3 = A（`ToggleGroup` 保留 + godoc 声明）；Q4 = 同步改 `TextInputOption`；Q5 = 保留 Option 化。全部按此实施。

**实施时与清单的两处差异**：`Affix` 的吸底 Option 定名 `AffixBottom`（清单原写 `Bottom`）；分割线变体用既有 `DashedDivider()` / `DottedDivider()`（清单原写 `DividerVariantOf`；二者后于第三轮改名 `DividerDashed()` / `DividerDotted()`）。`Markdown` 的 Options 含 `sync.Map` 不可按值拷贝，故未提供整份覆盖入口，只提供 `MarkdownOnLink` / `MarkdownLinkMenu` / `MarkdownExtensions` 逐字段 Option。
