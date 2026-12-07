# 08 · 迁移指南：从 MyGo 原生到 mygo-antdesign

本指南面向已使用 MyGo `package ui` 的应用，逐步迁移到 Ant Design 风格的
`mygo-antdesign`。控件是 `ui` 原语的换肤包装或组合，即时模式语义
（view = f(state)、`*T` 受控绑定、`ui.Local`）完全一致。

> 基线：MyGo **v0.10.0**、本库 **v0.1.0**（v0.2 开发中）、Go 1.27.4。
> 文中 API 名均已与代码核对；早期版本里写错的 `ant.Radio[T]`、`ui.Dialog` 等已修正。

## 1. 安装与主题接入

```go
import (
    "github.com/egoist/mygo/ui"

    "github.com/lishuangquan1987/mygo-antdesign/ant"
)

func (app *App) view(c *ui.Context) {
    ant.Apply(c, ant.Light())            // 或 ant.Dark()；token 可运行时替换
    // ... 之后构建的控件全部拿到 antd 主题
}
```

- **全局切换**：`ant.Apply(c, token)` 每帧调用安全，`token` 换成
  `ant.Dark(ant.WithPrimary(ui.Hex("#7c3aed")))` 即整窗变色。
- **局部切换**：`ant.Sub(c, token)` 返回 `ui.Themed` 容器，适合亮暗并排预览、独立主题面板。
- **紧凑密度（上位机 / IDE）**：`ant.WithDensity(ant.Compact)`。
- **主题 API 一览**：
  `ant.Light(opts...)` / `ant.Dark(opts...)`、`ant.Apply(c, *AntToken)`、`ant.Sub(c, *AntToken) ui.Element`；
  Option：`WithPrimary(ui.Color)`、`WithDensity(ant.Density)`、`WithFontSize(float32)`、`WithRadius(float32)`、`WithSpacing(float32)`。
  `WithDensity` 会重置度量，应放在细调 Option **之前**。

## 2. 控件对照表

### 通用组件

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.Button` / `ui.PrimaryButton` / `ui.ButtonBase` | `ant.Button(c, label, opts...)` | `ant.Primary()` / `Danger()` / `Dashed()` / `Text()` / `Link()` / `Size(ant.Large)` / `Loading(true)` / `Disabled(true)` / `Block(true)` / `OnClick(fn)` |
| `ui.Text` / `ui.Textf` | `ant.Title(c, s, ant.H1)` / `ant.Paragraph(c, s, opts...)` / `ant.Code(c, s)` / `ant.TextMuted(c, s)` | `Paragraph` 选项：`Secondary()` / `Delete()` / `Strong()` / `Underline()` / `Italic()` / `Marked()` |
| `ui.Row` / `ui.Column` / `ui.Grid` | `ant.Space(c, opts...)` / `ant.Flex(c, opts...)` / `ant.Grid(c, cols)` | 间距经 `t.Space` 随密度缩放；`Space` 选项：`Gap` / `GapUnits` / `SpaceVertical` / `SpaceAlign` / `SpaceFillWidth`；`Flex`：`FlexColumn` / `FlexJustify` / `FlexAlign` / `FlexGap` / `FlexWrap` / `FlexGrow` / `FlexFill` |
| `ui.Divider` | `ant.Divider(c, opts...)` / `ant.VerticalDivider(c)` | 选项：`DividerDashed()` / `DividerText(s)` / `DividerTextLeft()` / `DividerTextCenter()` / `DividerTextRight()` |
| `ui.Icon`（`ui.ParseSVG` + `ui.Image`） | `ant.Icon(c, ant.Search, ant.IconColor(t.Accent))` | 44 个 outlined 常量；默认跟随文本色 |

### 数据录入

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.TextInput` / `ui.TextArea` | `ant.TextInput(c, *string, opts...)` / `ant.TextArea(c, *string, opts...)` | `Placeholder` / `AriaLabel` / `PasswordInput` / `Disabled` / `InputReadOnly` / `MaxLengthText` / `Rows` / `InputPrefix` / `InputSuffix` / `Size` / `OnChange` / `OnSubmit` |
| `ui.TextInput` 组合 | `ant.SearchInput(c, *string, opts...)` | 回车提交（antd Input.Search） |
| `ui.NumberInput` | `ant.NumberInput(c, *float64, opts...)` | v0.10.0 原语要求 `*float64`；区间/步长走 `NumberRange(lo, hi)` / `NumberStep(step)`（不传为 0–100、步长 1） |
| `ui.Select` | `ant.Select(c, *string, options []string, opts ...ant.ControlOption)` | 高度/字号/圆角对齐 antd |
| `ui.Combobox` | `ant.Combobox(c, *string, options []string, opts ...)` | 输入过滤 + 候选 |
| `ui.Autocomplete` | `ant.Autocomplete(c, *string, suggestions []string, opts ...)` | 保留键入内容 + 候选建议 |
| `ui.DateInput` / `ui.TimeInput` | `ant.DateInput(c, *time.Time, opts...)` / `ant.TimeInput(c, *time.Time, opts...)` | `*time.Time` 受控 |
| `ui.Checkbox` / `ui.CheckboxState` | `ant.Checkbox(c, *bool, label, opts...)` / `ant.CheckboxState(c, *ui.CheckState, label, opts...)` | 三态全选框 |
| `ui.RadioGroup` / `ui.Radio[T]` | `ant.RadioGroup(c, func())` / `ant.Radio(c, *T, value, label, opts...)` | 泛型受控值，选项共用 `ControlOption` |
| `ui.Switch` | `ant.Switch(c, *bool, opts...)` / `ant.SwitchWithLabel(c, *bool, label, opts...)` | — |
| `ui.Slider` / `ui.RangeSlider` | `ant.Slider(c, *float64, lo, hi, opts...)` / `ant.RangeSlider(c, low, high *float64, opts...)` | 双端滑块区间/步长走 `NumberRange(lo, hi)` / `NumberStep(step)` |
| `ui.Rating` | `ant.Rating(c, *int, max int, opts...)` | — |
| `ui.Segmented` | `ant.Segmented(c, *int, labels []string, opts ...ant.ControlOption)` | 支持 `Disabled` / `OnChange` |
| `ui.Toggle` / `ui.ToggleGroup` | `ant.Toggle(c, *bool, label, opts...)` / `ant.ToggleGroup(c, *int, labels, opts...)` | 保持按下的按钮 / 连体状态按钮组，共用 `ControlOption` |
| `ui.ColorWell` / `ui.ColorPicker` | `ant.ColorPicker(c, *ui.Color, opts...)` / `ant.ColorPanel(c, *ui.Color, opts...)` | 色块展开面板 / 常驻面板 |
| `ui.Calendar` / `ui.Form` / `ui.TokenField` | — | 未包装，直接用原生 |

> `ant.ControlOption` 是按钮、选择类与输入类共用的选项类型：`Size` / `Disabled` / `Loading` /
> `OnChange` / `Placeholder` / `AllowClear` 在 Button、Checkbox、Switch、Slider、Rating、Segmented、
> Select、Combobox、TextInput、TextArea 等所有这些控件上同名可用。

### 数据展示

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.Table` | `ant.Table(c, columns []ant.TableColumn, rows [][]string, opts...)` | `TableSelection(*ui.Selection[int])` 行多选、`TableOnSort(func())` 表头排序 |
| `ui.Tree` / `TreeItem` | `ant.Tree(c, nodes []ant.TreeNode, opts...)` | `ant.OnTreeNodeSelect(func(key string))` |
| `ui.Badge` 组合 | `ant.Badge(c, count int, fn func())` / `ant.BadgeDot(c, fn func())` | 右上角骑角定位（`ui.Overlay` + `AttachTo`） |
| `ui.Avatar` | `ant.Avatar(c, name string, opts...)` | 未传 `AvatarImage(img)` 时显示姓名首字母；`AvatarSize / AvatarSquare / AvatarColor` |
| `Row` / `Column` 组合 | `ant.Card(c, title string, body func(), opts...)` | 选项：`CardExtra(func(*ui.Context))` / `CardActions(func(*ui.Context))` |
| `ui.Image` + 自绘 | `ant.QRCode(c, content string, opts...)` | 码色随主题；`ant.QRCodeSize(px)` |
| `ui.Image` | `ant.Image(c, src, ant.ImageWidth(units), ant.ImagePreview(b))` | 圆角显示 + 点击模态预览 |
| `ui.List` | `ant.List(c, *ui.ListState, n, row, opts...)` | `ListSelected` / `ListSelection` 绑定选中态 |
| `ui.Collapsible` / `ui.Accordion` | `ant.Collapsible(c, label, *bool, fn)` / `ant.Accordion` / `ant.AccordionItem` | 原生折叠动画；antd 风格面板用 `ant.Collapse` |
| `ui.Meter` | `ant.Meter(c, value, opts...)` | 量程 `MeterRange(lo, hi)`，阈值 `MeterLevels(*ui.MeterLevels)` |
| 自建 | `ant.Masonry(c, cols, items)` | 多列瀑布流（按列轮转分配） |
| 自建 | `ant.BorderBeam(c, content)` | 主题色渐变边框（静态） |

### 反馈

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `Row` 组合 | `ant.Alert(c, title string, opts...)` | `AlertTypeOpt(typ)` / `AlertDescription(s)` / `AlertClosable(fn)`；四级别 |
| `ui.Modal` / `ui.AlertDialog` | `ant.Modal(c, open *bool, title string, body func(), opts...)` / `ant.Confirm(c, open *bool, title, message string, opts ...ModalOption)` | Modal 选项：`OkText` / `CancelText` / `OnOk` / `OnCancel` / `HideCancel`；**Confirm 无返回值**，确定行为传 `OnOk(fn)` |
| `c.Toast` / `c.AddToast` | `ant.Message(c, text, ant.MessageType(ant.StatusError))` / `ant.Notify(c, title, description, opts...)`（两者均返回 key，可 `ant.MessageDismiss(c, key)` 关闭） | 操作按钮走 `NotifyAction(text, fn)`；复用 MyGo 底部 toast viewport |
| `ui.Progress` | `ant.Progress(c, value float64, opts...)` / `ant.ProgressCircle(c, value, opts...)` | 线形/环形；`ProgressHideText()`、`ProgressStatusOpt(ProgressSuccess/Error)` |
| `ui.DialogBase` + 右侧锚定 | `ant.Drawer(c, *bool, title, body, opts...)` | `DrawerWidth(units)` / `DrawerClosable(b)` |
| `ui.Spinner` | `ant.Spinner(c, opts...)` | 指示器 + 提示文字；Button 的 Loading 内部也使用它 |
| `ui.Popover` | `ant.Popover(c, anchor, *bool, body)` | 通用锚定气泡（调用方控制开关） |
| `el.ContextMenu(fn)` | `ant.ContextMenu(c, target, items, onSelect)` | 右键/菜单键触发；`ContextMenuItem{Danger}` 危险项 |
| — | `ant.Upload(c, opts...)` | 系统文件对话框 + 原生拖放 + 列表；选项：`UploadMultiple` / `UploadAccept` / `UploadHint` / `UploadOnChange` |

### 导航与布局

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.Breadcrumbs` | `ant.Breadcrumbs(c, []BreadcrumbItem, opts...)` | 纯文字项用 `ant.Breadcrumb("…")`；最后一项是当前页 |
| `ui.Tabs` | `ant.Tabs(c, selected *int, labels ...string)` | — |
| `ui.MenuButton` / `Menu` | `ant.Dropdown(c, label string, items []ant.MenuItemData, opts...)` | `MenuItemData` 声明菜单；`DropdownDisabled(bool)` |
| 自建 | `ant.Pagination(c, current *int, total int, opts...)` | 页码窗口折叠，`OnPageChange(func(page int))` |
| 自建 | `ant.Steps(c, current *int, labels []string)` | 完成/进行/等待三态 |
| `ui.Split` / `SplitPercent` / `SplitVertical*` | `ant.Split` / `SplitterVertical` / `SplitterPercent` / `SplitterVerticalPercent` | 分隔条可拖拽 |
| `ui.Sidebar` / `SidebarItem` / `SidebarSection` | `ant.Sidebar(c, *string, fn, opts...)` / `ant.SidebarItem(c, id, label, ant.SidebarIcon(svg))` / `ant.SidebarSection` | `SidebarWidth(units)` 控宽 |

### 缺口控件（extra/）

| antd 组件 | 本库 API |
| --- | --- |
| Tree | `ant.Tree(c, nodes, ant.TreeOnSelect(fn))` |
| TreeSelect | `ant.TreeSelect(c, *string, nodes, opts ...ant.ControlOption)`（`Placeholder` / `Disabled` / `AllowClear` / `AriaLabel` / `Invalid` / `OnChange`） |
| Cascader | `ant.Cascader(c, *[]string, nodes, opts ...ant.ControlOption)`（同上；`CascaderNode.Value` 可把路径值与显示文字分离） |
| Transfer | `ant.Transfer(c, right *[]string, items []ant.TransferItem, ant.TransferTitles(l, r), ant.TransferSearchable(), ant.Disabled(true), ant.OnChange(fn))` |
| Carousel | `ant.Carousel(c, pages []func(*ui.Context), ant.CarouselHeight(h))` |
| Upload | `ant.Upload(c, opts...)` |
| QRCode | `ant.QRCode(c, content, ant.QRCodeSize(px))` |

## 3. 事件回调差异

MyGo 原语是帧内查询（`el.Clicked()` / `el.Changed()`）；antd 包装层补齐了 React 风格回调：

- `ant.Button(..., ant.OnClick(fn))`：内部用 `ui.Local` 上升沿实现，一次点击只触发一次。
- `ant.OnChange(fn)`（按钮 / 选择类 / 输入类通用）与输入框的 `ant.OnSubmit(fn)`：语义是「本帧发生变化」/ 按下 Enter。
- 有状态值仍由调用方持有（`*string` / `*bool` / `*time.Time` / `*[]string`），与 MyGo 的受控绑定一致。
- **没有** 通用 `onClick` 属性：`ui.Modal` 的确定/取消用 `ModalOption`，`ant.Pagination` / `ant.Steps` 用各自的回调。

## 4. 已知差异与限制

- `ant.Table` 以 `[][]string` 持有全部行数据，但内部走 `ui.Table` 的可见行回调，虚拟滚动仍由 MyGo 提供；排序对数字列（含千分位逗号与 `%` 后缀）按数值比较，其余按字符串比较。
- `ant.Upload` 的文件对话框调用 `mygo.Dialog.Open`，会阻塞至对话框关闭；无窗口（Tester）环境下不要点击拖放区。
- `ant.Confirm` 基于 `ui.AlertDialog`，**返回被点按钮下标（0 起），`ant.Confirm` 本身不返回值**，只回调 `onOk`。
- `ant.Message` / `Notify` 复用 MyGo 底部 toast viewport，无法做到 antd 的顶部居中 / 右上角独立浮层。
- 颜色/间距铁律：包装层所有取值来自 `c.Theme()` 与 `t.Space/Rem`，运行时换肤自动生效；应用侧不要对 antd 控件硬编码颜色。
- 缺口控件已全部落地（见 03）；`Outline` / `GridView` 维持原生，分裂按钮由 `Dropdown` + `DropdownButton` 组合、带刻度滑块由 `Slider` + `NumberStep` / `NumberMarks` 组合。语义简化：`Tour` 不高亮目标、`Watermark` 为窗口级、`Masonry` 无高度测量、`BorderBeam` 无旋转动画。

## 5. 迁移步骤建议

1. `go get github.com/lishuangquan1987/mygo-antdesign@v0.1.0`（v0.2 发布后可用 `@v0.2.0`）。
2. 在根视图首行加 `ant.Apply(c, ant.Light())`。
3. 逐控件替换（对照第 2 节）：先静态展示类（Title/Paragraph/Card），
   再交互类（Button/Input），最后容器类（Space/Flex/Grid）。
4. 需要紧凑密度时给 token 加 `ant.WithDensity(ant.Compact)`，其余代码零改动。
5. 用 Gallery（`go run ./gallery`）核对目标控件的视觉与交互，并参考 `samples/` 下的可编译示例。

## 6. v0.x → 1.0 改名对照（对齐 MyGo 原生命名）

1.0 起控件命名与 MyGo `package ui` 原生保持一致（决策依据见
`docs/design/13-api-audit-mygo-alignment.md`）。从 v0.7.x 升级按下表替换：

| v0.7.x | 1.0 | 说明 |
| --- | --- | --- |
| `ant.Splitter` / `SplitterPercent` / `SplitterVertical` / `SplitterVerticalPercent` | `ant.Split` / `SplitPercent` / `SplitVertical` / `SplitVerticalPercent` | 原生即此四函数 |
| `ant.Input` + `ant.InputOption` | `ant.TextInput`（`opts ...ControlOption`） | 原生 `TextInput`；`InputReadOnly` / `InputPrefix` / `InputSuffix` 等 Input 前缀的非重复选项名不变 |
| `ant.ButtonOption` / `ant.InputOption` / `ant.ControlOption` | 统一为 `ant.ControlOption` | 按钮、选择类、输入类共用一个选项类型；`[]ButtonOption{}` / `[]TextInputOption{}` 改为 `[]ControlOption{}` |
| `ant.ControlSize` / `ant.InputSize` | `ant.Size` | 同一语义只留最短名 |
| `ant.ControlDisabled` / `ant.InputDisabled` | `ant.Disabled` | 同上 |
| `ant.ControlLoading` | `ant.Loading` | 同上 |
| `ant.OnChanged(fn)` | `ant.OnChange(fn)` | 与选择类 / 按钮同名 |
| `ant.ControlPlaceholder` / `ant.PlaceholderText` | `ant.Placeholder` | 对齐 antd prop 名 |
| `ant.ControlAllowClear` / `ant.InputAllowClear` | `ant.AllowClear()` | 同上 |
| `ant.InputNumberRange` / `ant.InputNumberStep` | `ant.NumberRange` / `ant.NumberStep` | 同上 |
| `ant.ControlLabel` / `ant.InputLabel` | `ant.AriaLabel` | 本就是无障碍标签 |
| `ant.ControlInvalid` / `ant.ControlMaxCount` | `ant.Invalid` / `ant.SelectMaxCount` | `Control` 前缀在统一后失去区分作用；多选上限加控件前缀 |
| `ant.DatePicker` / `ant.TimePicker` | `ant.DateInput` / `ant.TimeInput` | 原生名 |
| `ant.Rate` | `ant.Rating` | 原生名 |
| `ant.Spin` / `SpinTip` / `SpinCenter` / `SpinOption` | `ant.Spinner` / `SpinnerTip` / `SpinnerCenter` / `SpinnerOption` | 原生名 |
| `ant.Hyperlink` | `ant.Link` | 原生名；`Link` 现收 `ControlOption`，禁用用 `ant.Disabled(true)`（`LinkOption` / `LinkDisabled` 已删除） |
| `ant.Button(c, "x", ant.Link())` | `ant.Button(c, "x", ant.ButtonLink())` | 链接按钮变体让位给 `Link` 构造函数 |
| `ant.AutoComplete` | `ant.Autocomplete` | 原生拼写 |
| `ant.CheckboxIndeterminate` | `ant.CheckboxState` | 原生名（`*ui.CheckState` 三态指针） |
| `ant.FormGroup` | `ant.Fieldset` | 原生名 |
| `ant.Breadcrumb` + `BreadcrumbOption` / `BreadcrumbSeparator` / `BreadcrumbOnClick` | `ant.Breadcrumbs` + `BreadcrumbsOption` / `BreadcrumbsSeparator` / `BreadcrumbsOnClick` | 原生复数；`BreadcrumbItem` 不变，便捷构造 `BreadcrumbCrumb` 后于第三轮改名 `Breadcrumb` |
| `ant.SidebarItemWithIcon(c, id, label, svg)` | `ant.SidebarItem(c, id, label, ant.SidebarIcon(ant.Home))` | 单入口 + Option；`SidebarIcon` 收图标常量名，自定义 SVG 用 `SidebarSVGIcon(*ui.SVG)` |
| `ant.DashedVerticalDivider(c)` / `DottedVerticalDivider(c)` | `ant.VerticalDivider(c, ant.DividerDashed())` / `ant.DividerDotted()` | 冗余变体构造函数；变体选项 `DashedDivider()` / `DottedDivider()` 后于第三轮改名 `DividerDashed()` / `DividerDotted()` |
| `ant.Affix(c, top, fn)` / `ant.AffixBottom(c, bottom, fn)` | `ant.Affix(c, fn, ant.AffixTop(top))` / `ant.Affix(c, fn, ant.AffixBottom(bottom))` | 偏移量进 Option |
| `ant.Anchor(c, items, &active, onSelect)` | `ant.Anchor(c, &active, items, ant.AnchorOnSelect(onSelect))` | 事件回调进 Option；状态指针按公约放在首位 |
| `ant.BackTop(c, onClick)` | `ant.BackTop(c, ant.FloatOnClick(onClick))` | 同上 |
| `ant.Tour(c, &open, steps, &cur)` | `ant.Tour(c, &open, steps, ant.TourCurrent(&cur))` | 位置参数 ≤3 |
| `ant.MessageTypeTyped(c, typ, text)` | `ant.Message(c, text, ant.MessageType(ant.StatusError))` | 冗余糖 |
| `ant.Markdown(c, src, opts)`（`*MarkdownOptions`） | `ant.Markdown(c, src, ant.MarkdownOnLink(fn))` | Option 风格；逐字段 Option 持续补充 |

新增能力：`Message` / `Notify` 现返回 key（配合 `MessageDismiss` 精确关闭）；`MessageDismissAll(c)` 关闭全部提示（二者原名 `Dismiss` / `DismissAll`，第三轮改名）。

### 6.2 逐控件审核后的改名（1.0 定稿第二轮）

通读全部控件代码后，按 AGENTS.md 2.3 新增的选项规则（控件专属选项带前缀、
禁 `With*` / `Opt` 后缀、语义状态统一 `Status` 等，审核记录见
`docs/design/14-api-review-1.0.md`）再做一轮改名。从上一轮（`52b7fdf` /
`c100beb` 之后）的 main 升级按下表替换：

| 旧 | 新 | 说明 |
| --- | --- | --- |
| `ant.Button(c, "x", ant.Text())` | `ant.ButtonText()` | 裸名 `Text` 与排版文本混淆 |
| 按钮选项 `ant.Color(v)` / `ant.Variant(v)` / `ant.Shape(v)` / `ant.IconPlacement(p)` / `ant.WithIcon(s)` / `ant.Block(true)` | `ant.ButtonColor(v)` / `ant.ButtonVariant(v)` / `ant.ButtonShape(v)` / `ant.ButtonIconPlacement(p)` / `ant.ButtonIcon(s)` / `ant.Block()` | 控件专属选项带控件前缀；枚举类型 `ButtonColor` / `ButtonVariant` / `ButtonShape` / `ButtonIconPlacement` 相应改名为 `…Kind` |
| `ant.DefaultButton` / `PrimaryType` / `DashedType` / `TextType` / `LinkType` | `ant.TypeDefault` / `TypePrimary` / `TypeDashed` / `TypeText` / `TypeLink` | 常量统一 `Type<值>` |
| `ant.TextInput(c, &v, ant.PasswordInput())` | `ant.PasswordInput(c, &v, opts...)` | 读作构造函数的选项升格为构造函数 |
| `ant.Rows(n)` / `ant.ShowCount()` / `ant.MaxLengthText(n)` | `ant.TextAreaRows(n)` / `ant.TextAreaShowCount()` / `ant.InputMaxLength(n)` | 带控件前缀 |
| `ant.InputError()` | `ant.Invalid(true)` | 重复入口删除 |
| `ant.MaxCount(n)` | `ant.SelectMaxCount(n)` | 带控件前缀 |
| `ant.AlertTypeOpt(t)`；`ant.AlertInfo` / `AlertSuccess` / `AlertWarning` / `AlertError` | `ant.AlertType(t)`；`ant.StatusInfo` / `StatusSuccess` / `StatusWarning` / `StatusError` | 去掉 `Opt` 后缀；状态枚举统一 `Status` |
| `ant.AlertClosable(fn)` | `ant.AlertClosable(), ant.AlertOnClose(fn)` | 开关与回调拆分 |
| `ant.ProgressStatusOpt(s)`；`ant.ProgressNormal` / `ProgressSuccess` / `ProgressError`；`ant.ProgressShowText()` | `ant.ProgressStatus(s)`；`ant.StatusInfo` / `StatusSuccess` / `StatusError`；（删除，默认即显示） | 同上 |
| `ant.OkText` / `CancelText` / `OnOk` / `OnCancel` / `HideCancel` | `ant.ModalOkText` / `ModalCancelText` / `ModalOnOk` / `ModalOnCancel` / `ModalHideCancel` | 带控件前缀 |
| `ant.NotificationType(ant.AlertSuccess)` | `ant.NotificationType(ant.StatusSuccess)` | 状态枚举统一 |
| `ant.Popconfirm(c, trigger, ant.PopconfirmMessage("…"), …)` | `ant.Popconfirm(c, "…", trigger, …)` | 必填正文回到位置参数（与 `Tooltip(c, text, anchor)` 同序） |
| `ant.ContextMenu(c, target, items, fn)` | `ant.ContextMenu(c, target, items, ant.ContextMenuOnSelect(fn))` | 事件回调进 Option |
| `ant.Anchor(c, items, &active, …)` | `ant.Anchor(c, &active, items, …)` | 状态指针前置 |
| `ant.FloatButtonOffset(r, b)`；`ant.FloatCircle` / `FloatSquare` | `ant.FloatOffset(r, b)`；`ant.FloatShapeCircle` / `FloatShapeSquare` | 同族前缀统一 |
| `ant.Result(c, ant.ResultSuccess, …)`；`ResultStatus` / `ResultSuccess` / `ResultInfo` / `ResultWarning` / `ResultError` | `ant.Result(c, ant.StatusSuccess, …)`；`ant.Status…` | 状态枚举统一 |
| `ant.SkeletonAvatar(true)` / `SkeletonActive(true)` / `DescriptionsBordered(true)` / `CollapseAccordion(true)` | 无参版本 | 默认关的开关一律无参 |
| `ant.CardSmall()` | `ant.CardSize(ant.Small)` | 尺寸统一 `XxxSize(SizeKind)` |
| `ant.TagClosable(fn)` | `ant.TagClosable(), ant.TagOnClose(fn)` | 开关与回调拆分；`TagColor` 类型取消导出 |
| 排版选项 `ant.Secondary()` / `Type(k)` / `Delete()` / `Strong()` / `Underline()` / `Italic()` / `Marked()` / `Copyable()` / `CopyText(s)` / `Ellipsis(n)`；类型 `TextOption` | `ant.TextSecondary()` / `TextType(k)` / `TextDelete()` / `TextStrong()` / `TextUnderline()` / `TextItalic()` / `TextMarked()` / `TextCopyable()` / `TextCopyContent(s)` / `TextEllipsis(n)`；`TypographyOption` | 裸名（`ant.Type` / `ant.Delete`）污染包命名空间 |
| 分割线 `ant.Plain()` / `TextLeft()` / `TextCenter()` / `TextRight()`；`DividerVariantOf(v)` | `ant.DividerPlain()` / `DividerTextLeft()` / `DividerTextCenter()` / `DividerTextRight()`；（删除，用 `DividerDashed()` / `DividerDotted()`，当时名为 `DashedDivider()` / `DottedDivider()`，第三轮改名） | 带控件前缀 |
| `ant.Space(c, ant.Gap(ant.SpaceSmall))`；类型 `SpaceSize` 及常量；`ant.GapUnits(n)` | `ant.SpaceSize(ant.Small)`；`ant.SpaceGap(n)` | 复用 `SizeKind`（零值即默认） |
| `ant.FlexColumn()` | `ant.FlexVertical()` | 与 `SpaceVertical` 同词 |
| `ant.Grid(c, 3)` | `ant.Grid(c, ant.GridColumns(3))`（可选 `ant.GridGap(units)`） | 对齐原生 `ui.Grid(c)`，列数进 Option |
| `ant.FormLayoutInline()` / `ant.FormLayoutHorizontal(w)` | `ant.FormLayout(ant.FormLayoutInline)` / `ant.FormLayout(ant.FormLayoutHorizontal), ant.FormLabelWidth(w)` | 三态布局用一个枚举 |
| `ant.FormItemError(s)`；`FormRule.PatternHint` | `ant.FormItemErrorText(s)`；`FormRule.Message` | 选项名像取值器；重复字段删除 |
| `ant.OnPageChange(fn)` | `ant.PaginationOnChange(fn)` | 带控件前缀 |
| `ant.StepsSizeSmall()`；`ant.StepsStatusError()` | `ant.StepsSize(ant.Small)`；`ant.StepsStatus(ant.StepError)` | 尺寸统一；名字像常量的选项改枚举 setter |
| `ant.SidebarIcon(svg *ui.SVG)` | `ant.SidebarIcon(ant.Home)`（内置图标）/ `ant.SidebarSVGIcon(svg)` | 与 `TabItem.Icon` 等同一约定 |
| `ant.DropdownButton(opts)`；`ant.MenuItemData` | `ant.DropdownButtonStyle(opts)`；`ant.MenuItem` | 选项不得像构造函数 |
| `ant.OnTreeNodeSelect(fn)` | `ant.TreeOnSelect(fn)` | 前缀约定 |
| `ant.UploadAccept(s)` / `UploadPicker(fn)` / `UploadExtensions("a", "b")` / `UploadMultiple(true)` | `ant.UploadAcceptHint(s)` / `UploadOpenDialog(fn)` / `UploadExtensions([]string{"a", "b"})` / `UploadMultiple()` | 名字如实；列表走切片；开关无参 |
| `ant.GridMinWidth(w)` / `GridHeight(h)`（GridView 的选项） | `ant.GridViewMinWidth(w)` / `ant.GridViewHeight(h)` | 前缀指向正确控件 |
| `ant.EditorDiffState`；`ant.MarkdownExtensions(e)` | `ant.DiffViewState`；`ant.MarkdownSyntax(e)`（`MarkdownExtensions` 现为类型别名） | 别名随构造函数命名；避免再导入 parser 包 |
| `ant.SpaceCompact(c, func(c *ui.Context) { … })` | `ant.SpaceCompact(c, func() { … })` | 无返回值的子项闭包统一 `func()` |
| `ant.Confirm(...)`（无返回值） | 返回 `ui.Element`，可继续组合 | 构造函数都返回元素 |
| `ant.Icon(c, svg, size, ant.WithColor(col))` | `ant.Icon(c, svg, ant.IconSize(size), ant.IconColor(col))`（默认 16 DIP 可省略 `IconSize`） | 外观走 Option；修正"默认 16 却必填"的文档矛盾 |
| `ant.Option`（AntToken 的选项类型） | `ant.ThemeOption` | 包内唯一无主语前缀的选项类型 |
| `ant.BlueHover` / `BlueActive` / `RedHover` / `RedActive` / `GreenHover` / `GreenActive` / `GoldHover` / `GoldActive` / `PurpleColor` / `GeekblueColor` / `CyanColor` / `YellowColor` | 取消导出；用 `ant.HoverColor(t, base)` / `ant.PresetColor(t, ant.PresetXxx)` 按当前主题取值 | 仅亮色常量在暗色主题下取错基色，且多数全仓零使用 |
| `ant.ErrorBgFilledHover` / `CSSVarName` / `CSSColor` / `CSSNumber` | 取消导出（包内使用） | 不是面向调用者的 API |
| `ant.Locale = internal.Locale`（别名） | `ant.Locale` 为 `ant` 包内定义的类型，`internal/` 不再承载公开类型 | apidiff 对 `./ant` 看不穿别名；`api/internal.txt` 现只覆盖 `SizeKind` |
| Cascader / TreeSelect / Transfer 的 `CascaderDisabled` / `CascaderPlaceholder` / `CascaderOnChange`、`TreeSelectDisabled` / `TreeSelectPlaceholder` / `TreeSelectOnSelect`、`TransferOnChange` | 三个控件改收 `...ControlOption`：用共享的 `Disabled` / `Placeholder` / `OnChange`（回调里读状态指针）；`TransferTitles` / `TransferSearchable` 保留 | 选择类控件不再另起平行 Option（R6） |
| `ant.Transfer(c, items, right, …)` | `ant.Transfer(c, &right, items, …)` | 状态指针前置（R7） |
| `ant.Upload(c, opts...)` + `ant.UploadInitial(names...)` | `ant.Upload(c, &files, opts...)`（`files []ant.UploadFile` 由调用方持有，预置初值即回填） | antd fileList 绑定（R7） |
| `ant.CascaderNode{Label, Children}` | 增加 `Value string`（路径存 Value，显示用 Label；留空时仍用 Label） | antd value / label 语义，支持本地化 |
| `ant.Carousel(c, []func(*ui.Context){…}, ant.CarouselArrows(true), ant.CarouselHeight(80))` | `ant.Carousel(c, []func(){…}, ant.CarouselArrows(), ant.CarouselHeight(units))`；新增 `CarouselCurrent(*int)` / `CarouselOnChange(fn)` | 闭包 `func()`、开关无参、高度改主题单位、页码可绑定 |
| `Collapse` 无状态绑定 | 新增 `CollapseActiveKeys(*[]string)`（受控展开集）与 `CollapseOnChange(fn)` | antd activeKey / onChange |
| `Tooltip` / `Popover` 的 anchor、`ContextMenu` 的 target、`InputPrefix` / `InputSuffix`、`CardExtra` / `CardActions`、`EmptyImage` / `EmptyFooter`、`ResultExtra`、`TableSummary`、`Masonry` / `Carousel` 的子项 | 闭包由 `func(c *ui.Context)` 改为 `func()`（直接使用外层 `c`） | 无返回值的 children 统一 `func()`（R4） |

**第三轮命名收敛（Gallery 审查后）**：按 R1（控件专属选项带控件前缀）、R5（裸 DIP 的选项带
`DIP` 后缀、参数名 `dip`）、死导出与「状态 / 回调类型一致」再做一轮改名，从上一轮之后的 main
升级按末尾各行替换（台账见 `docs/design/14-api-review-1.0.md` §5.1）：

| 旧 | 新 | 说明 |
| --- | --- | --- |
| `ant.IconSize(n)` / `AffixTop(n)` / `AffixBottom(n)` / `TooltipMaxWidth(n)` / `GridViewMinWidth(n)` / `GridViewHeight(n)` / `TableVirtual(n)` / `QRCodeSize(n)` | `ant.IconSizeDIP(n)` / `AffixTopDIP(n)` / `AffixBottomDIP(n)` / `TooltipMaxWidthDIP(n)` / `GridViewMinWidthDIP(n)` / `GridViewHeightDIP(n)` / `TableVirtualHeightDIP(n)` / `QRCodeSizeDIP(n)` | 裸 DIP 的选项带 `DIP` 后缀（R5），参数名统一 `dip`；`TableVirtual` 同时补上 `Height` 说明是主体限高 |
| `ant.AutoInsertSpace(b)` | `ant.ButtonAutoInsertSpace(b)` | 按钮专属选项带控件前缀（R1） |
| `ant.DashedDivider()` / `ant.DottedDivider()` | `ant.DividerDashed()` / `ant.DividerDotted()` | 分割线专属选项带控件前缀（R1） |
| 常量 `ant.TypeDefault` / `TypePrimary` / `TypeDashed` / `TypeText` / `TypeLink`；类型 `ButtonType` | 取消导出（包内 `typeDefault` 等） | 没有任何公开选项接收，type 只经 `Primary` / `Dashed` / `ButtonText` / `ButtonLink` 语法糖设置（死导出） |
| 常量 `ant.DividerSolid` / `DividerDashed` / `DividerDotted`；类型 `DividerVariant` | 取消导出（包内 `dividerSolid` 等） | 同上；变体只经 `DividerDashed()` / `DividerDotted()` 设置 |
| `ant.Dismiss(c, key)` / `ant.DismissAll(c)` | `ant.MessageDismiss(c, key)` / `ant.MessageDismissAll(c)` | 动词带上作用对象，与 `MessageKey` 同族 |
| `ant.BreadcrumbCrumb(title)` | `ant.Breadcrumb(title)` | 与 `Tab(label)` / `Step(title)` 的条目便捷构造一致 |
| `ant.Export(t)` | `ant.ExportTokens(t)` | 与 `ExportCSS` / `ThemeName` / `PresetName` 同族，动词带上对象 |
| `ant.Anchor(c, &active, items, …)`（`active *int` 下标） | `ant.Anchor(c, &active, items, …)`（`active *string`，为当前锚点的 `AnchorItem.ID`） | 状态与 `AnchorOnSelect(fn func(id string))` 回调同一类型；`ui.Local(host, key, func() string { return "intro" })` |

**定稿收尾审核（冻结前最后一轮，2026-12-07）**：自动化复核 R1–R9 后仅剩 4 个开关型选项
形态不符（R3：默认关的开关应为无参），调用处删掉 `true` 即可（台账见 `docs/design/14-api-review-1.0.md` §5.4）：

| 旧 | 新 | 说明 |
| --- | --- | --- |
| `ant.FormItemRequired(true)` | `ant.FormItemRequired()` | antd `required` 默认 false（R3） |
| `ant.TableBordered(true)` | `ant.TableBordered()` | antd `bordered` 默认 false（R3） |
| `ant.PaginationQuickJumper(true)` | `ant.PaginationQuickJumper()` | antd `showQuickJumper` 默认 false（R3） |
| `ant.TransferSearchable(true)` | `ant.TransferSearchable()` | antd `showSearch` 默认 false（R3） |
| `ant.FloatContent(s)` | `ant.FloatDescription(s)` | 对齐 antd 6 FloatButton 的 `description`（v5 曾叫 content） |
