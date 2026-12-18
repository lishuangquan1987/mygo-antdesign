# 08 · 迁移指南：从 MyGo 原生到 mygo-antdesign

> **已归档（v1.x / MyGo v0.11 即时模式）**：本文记录 v1.0 的 `*ui.Context` / `*T` 受控绑定 / `ui.Local`
> 口径，与 v2 代码不再对应。v2（MyGo 1.0 保留模式 + 信号、模块路径 `/v2`）的迁移请见
> [15 · v2 迁移到 MyGo 1.0](15-v2-migration.md)。

本指南面向已使用 MyGo `package ui` 的应用，逐步迁移到 Ant Design 风格的
`mygo-antdesign`。控件是 `ui` 原语的换肤包装或组合，即时模式语义
（view = f(state)、`*T` 受控绑定、`ui.Local`）完全一致。

> 基线：MyGo **v0.11.1**、本库 **v1.0.0**（API 已冻结）、Go 1.27.3。
> 文中 API 名均已与代码核对（1.0 前的改名对照见 §6）。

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
  `ant.Light(opts...)` / `ant.Dark(opts...)` / `ant.HighContrast(opts...)`（`ant.Default` 是 `Light` 的别名）、
  `ant.Apply(c, *AntToken)`、`ant.Sub(c, *AntToken) ui.Element`；
  Option（类型 `ThemeOption`）：`WithPrimary(ui.Color)`、`WithDensity(ant.Density)`、`WithFontSize(px)`、
  `WithRadius(px)`、`WithSpacing(px)`、`WithFollowSystem()`（跟随系统品牌色 / 高对比 / 字号）、
  `WithTextInverse(ui.Color)`、`WithoutFocusRing()`。
  `WithDensity` 会重置度量，应放在细调 Option **之前**。
- **本地化**：`ant.SetLocale(l)` 整体替换默认文案（取 `ant.DefaultLocale()` 局部修改后再设回），
  `ant.CurrentLocale()` 返回当前生效的副本。

## 2. 控件对照表

### 通用组件

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.Button` / `ui.PrimaryButton` / `ui.ButtonBase` | `ant.Button(c, label, opts...)` | 共享 `Disabled(true)` / `Loading(true)` / `Size(ant.Large)` / `OnClick(fn)`；按钮语法糖 `Primary()` / `Dashed()` / `ButtonText()` / `ButtonLink()` / `Danger()` / `Ghost()` / `Block()`；外观 `ButtonColor` / `ButtonVariant` / `ButtonShape` / `ButtonIcon` / `ButtonIconPlacement` |
| `ui.Text` / `ui.Textf` | `ant.Title(c, s, ant.H2, opts...)` / `ant.Paragraph(c, s, opts...)` / `ant.Code(c, s)` / `ant.CodeBlock(c, src)` / `ant.Keyboard(c, s)` / `ant.TextMuted(c, s)` | `Title` 与 `Paragraph` 共用（`TypographyOption`）：`TextSecondary()` / `TextDelete()` / `TextStrong()` / `TextUnderline()` / `TextItalic()` / `TextMarked()` / `TextCopyable()` / `TextEllipsis(n)` / `TextType(k)` / `TextDanger()` … |
| `ui.Row` / `ui.Column` / `ui.Grid` | `ant.Space(c, opts...)` / `ant.Flex(c, opts...)` / `ant.Grid(c, ant.GridColumns(n))` / `ant.Row(c)` + `ant.Col(c, span)` | 间距经 `t.Space` 随密度缩放；`Space` 选项：`SpaceSize` / `SpaceGap` / `SpaceVertical()` / `SpaceAlign` / `SpaceFillWidth()` / `SpaceWrap()`，连体输入组用 `ant.SpaceCompact(c, a, b)`；`Flex`：`FlexVertical()` / `FlexJustify` / `FlexAlign` / `FlexGap` / `FlexWrap()` / `FlexGrow` / `FlexFill()` |
| `ui.Divider` | `ant.Divider(c, opts...)` / `ant.VerticalDivider(c, opts...)` | 选项：`DividerDashed()` / `DividerDotted()` / `DividerText(s)` / `DividerPlain()` / `DividerTextLeft()` / `DividerTextCenter()` / `DividerTextRight()` / `DividerSize` |
| `ui.Icon`（`ui.ParseSVG` + `ui.Image`） | `ant.Icon(c, ant.Search, ant.IconColor(t.Accent))` / `ant.SVGIcon(c, svg)` | 44 个 outlined 常量（与控件同名的加 `Icon` 前缀，如 `IconCalendar`）；自备 `*ui.SVG` 用 `SVGIcon`；尺寸 `IconSizeDIP(dip)` |

### 数据录入

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.TextInput` / `ui.TextArea` | `ant.TextInput(c, *string, opts...)` / `ant.TextArea(c, *string, opts...)` / `ant.PasswordInput(c, *string, opts...)` | 共享 `Placeholder` / `AriaLabel` / `Disabled` / `OnChange` / `OnSubmit` / `AllowClear()` / `Invalid(true)` / `Size`；专属 `InputReadOnly()` / `InputMaxLength(n)` / `Warning()`（输入类与选择类通用的警告态） / `InputPrefix(fn)` / `InputSuffix(fn)` / `InputAddonBefore(s)` / `InputAddonAfter(s)`；TextArea 另有 `TextAreaRows(n)` / `TextAreaShowCount()`。大文本用 `TextInputBuffer` / `TextAreaBuffer`（`*ui.TextBuffer`） |
| `ui.TextInput` 组合 | `ant.SearchInput(c, *string, opts...)` | 回车提交（antd Input.Search），可用 `OnSubmit` |
| `ui.NumberInput` | `ant.NumberInput(c, *float64, opts...)` / `ant.DecimalInput(c, *string, opts...)` | 区间 / 步长走 `NumberRange(lo, hi)` / `NumberStep(step)`（不传区间则不限制）；`DecimalInput` 用 `DecimalBounds(lo, hi, step)` |
| `ui.Select` | `ant.Select(c, *string, options []string, opts ...ControlOption)` | 同族：`SelectMulti`（`*[]string`，`SelectMultiMaxCount(n)`）/ `SelectSearch` / `SelectGrouped`（`[]SelectGroup`）/ `SelectOf[T]`（`[]SelectItem[T]`）；共享 `Disabled` / `Placeholder` / `OnChange` / `AriaLabel` / `Invalid` 全部生效 |
| `ui.Combobox` | `ant.Combobox(c, *string, options []string, opts ...ControlOption)` | 可输入 + 候选（**不**按键入过滤，要过滤用 `Autocomplete`） |
| `ui.Autocomplete` | `ant.Autocomplete(c, *string, suggestions []string, opts ...)` | 保留键入内容 + 按输入过滤的候选建议（包含即命中，不区分大小写） |
| `ui.Mentions` / `ui.TokenField` | `ant.Mentions(c, *string, options []string, opts...)` / `ant.TokenField(c, *[]string, suggestions, opts...)` | `@` 提及 / 标签输入 |
| `ui.DateInput` / `ui.TimeInput` | `ant.DateInput(c, *time.Time, opts...)` / `ant.TimeInput(c, *time.Time, opts...)` / `ant.DateRangePicker(c, &start, &end, opts...)` | `*time.Time` 受控 |
| `ui.Checkbox` / `ui.CheckboxState` | `ant.Checkbox(c, *bool, label, opts...)` / `ant.CheckboxState(c, *ui.CheckState, label, opts...)` / `ant.CheckboxGroup(c, label, fn, opts...)` | 三态全选框 / 多选组 |
| `ui.RadioGroup` / `ui.Radio[T]` | `ant.RadioGroup(c, func())` / `ant.Radio(c, *T, value, label, opts...)` | 泛型受控值，选项共用 `ControlOption` |
| `ui.Switch` | `ant.Switch(c, *bool, opts...)` / `ant.SwitchWithLabel(c, *bool, label, opts...)` | `SwitchCheckedChildren(s)` / `SwitchUncheckedChildren(s)` |
| `ui.Slider` / `ui.RangeSlider` / `ui.StepSlider` | `ant.Slider(c, *float64, opts...)` / `ant.RangeSlider(c, &low, &high, opts...)` | 取值区间默认 0–100，改用 `NumberRange(lo, hi)`；步长 / 刻度走 `NumberStep(step)` / `SliderMarks(map[float64]string)` |
| `ui.Rating` | `ant.Rating(c, *int, opts...)` | 满分默认 5，改用 `RatingMax(n)` |
| `ui.Segmented` | `ant.Segmented(c, *int, labels []string, opts ...ControlOption)` | 支持 `Disabled` / `OnChange` / `Size` |
| `ui.Toggle` / `ui.ToggleGroup` | `ant.Toggle(c, *bool, label, opts...)` / `ant.ToggleGroup(c, *int, labels, opts...)` | `Toggle` 是保持按下的按钮；**`ToggleGroup` 与原生语义不同**：原生是无选中态的开关按钮组，ant 是 antd `Radio.Button` 式的单选组 |
| `ui.ColorWell` / `ui.ColorPicker` | `ant.ColorPicker(c, *ui.Color, opts...)` / `ant.ColorPanel(c, *ui.Color, opts...)` | 色块展开面板 / 常驻面板 |
| `ui.Calendar` / `ui.Form` | `ant.Calendar(c, *time.Time, opts...)` / `ant.Form(c, fn, opts...)` + `ant.FormItem(c, label, fn, opts...)` | 表单布局 `FormLayout(ant.FormLayoutHorizontal)` / `FormLabelWidth(units)`；校验 `FormItemRules` / `FormItemRequired()` / `FormItemErrorText` / `FormItemHelp` / `FormItemDepends` |
| —（antd Typography editable） | `ant.EditableText(c, *string, opts...)` | 原位编辑文本 |

> `ant.ControlOption` 是按钮、选择类与输入类共用的选项类型：`Size` / `Disabled` / `Loading` /
> `OnChange` / `Placeholder` / `AllowClear` / `AriaLabel` / `Invalid` 在 Button、Checkbox、Switch、Slider、Rating、Segmented、
> Select、Combobox、TextInput、TextArea 等所有这些控件上同名可用（适用矩阵见 `ant/option_matrix_test.go`）。
> 位置参数最多 3 个，顺序：状态指针 → 必填数据 → 内容闭包；事件回调一律走 Option。

### 数据展示

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.Table` | `ant.Table(c, columns []ant.TableColumn, rows [][]string, opts...)` / `ant.TableOf[T](c, cols, rows []ant.TableRow[T], opts...)` | 与原生 `ui.Table` 的差异：原生是虚拟化 + 单元格回调，`ant.Table` 直接接收字符串二维切片并自绘 antd 样式。`TableSelection(*ui.Selection[int])` 行多选、`TableSelectionOf`（`TableOf` 用）、`TableOnSort(func(col string, desc bool))` 表头排序、`TableCurrent` / `TablePageSize` / `TableOnPageChange` 分页、`TableBordered()` / `TableSize` / `TableSummary` / `TableRender`；`TableVirtualHeightDIP(dip)` 大数据虚拟化 |
| `ui.Tree` / `TreeItem` | `ant.Tree(c, nodes []ant.TreeNode, opts...)` | `ant.TreeOnSelect(func(key string))`、`TreeSelected(*string)`、`TreeDefaultExpand()`、`TreeAllExpanded(*bool)` |
| `ui.Badge` 组合 | `ant.Badge(c, count, fn func(), opts...)` / `ant.BadgeDot(c, fn, opts...)` / `ant.BadgeStatus(c, kind, text)` | 右上角骑角定位；`BadgeOverflow(n)` / `BadgeColor`（红点同样可用） |
| `ui.Avatar` | `ant.Avatar(c, name string, opts...)` | 未传 `AvatarImage(img)` 时显示姓名首字母；`AvatarSize` / `AvatarSquare()` / `AvatarColor` |
| `Row` / `Column` 组合 | `ant.Card(c, title string, body func(), opts...)` | 选项：`CardExtra(func())` / `CardActions(func())` / `CardBordered(b)` / `CardHoverable()` / `CardSize(ant.Small)` |
| `ui.Image` + 自绘 | `ant.QRCode(c, content string, opts...)` | 码色随主题；`ant.QRCodeSizeDIP(dip)` |
| `ui.Image` | `ant.Image(c, src, ant.ImageWidth(units), ant.ImagePreview(b))` / `ant.RemoteImage(c, url, opts...)` | 圆角显示 + 点击模态预览；网络图走 `RemoteImage` |
| `ui.List` | `ant.List(c, *ui.ListState, n, row func(int), opts...)` | `ListSelected(*int)` / `ListSelection(*ui.Selection[int])` 绑定选中态 |
| `ui.Collapsible` / `ui.Accordion` | `ant.Collapsible(c, label, fn, opts...)` / `ant.Accordion(c, fn)` + `ant.AccordionItem(c, title, fn, opts...)` | 展开状态默认由控件自己保存，初始展开用 `CollapsibleDefaultOpen()`，受控用 `CollapsibleOpen(*bool)`；原生折叠动画；antd 风格面板用 `ant.Collapse(c, []CollapseItem, opts...)`（`CollapseActiveKeys(*[]string)` / `CollapseOnChange` / `CollapseAccordion()` / `CollapseGhost()` / `CollapseDefaultOpen(keys)`） |
| `ui.Meter` | `ant.Meter(c, value, opts...)` | 量程 `MeterRange(lo, hi)`，阈值 `MeterLevels(*ui.MeterLevels)` |
| 自建 | `ant.Descriptions(c, []DescriptionItem, opts...)` / `ant.Statistic(c, title, value, opts...)` / `ant.Timeline(c, []TimelineItem, opts...)` / `ant.Tag(c, text, opts...)` / `ant.Empty(c, opts...)` / `ant.Result(c, ant.Status, title, opts...)` / `ant.Skeleton(c, opts...)` | antd 数据展示族：`DescriptionsBordered()` / `DescriptionsColumns(n)`；`StatisticPrecision` / `StatisticPrefix` / `StatisticSuffix` / `StatisticFormatter` / `StatisticTrendUp()`；`TagClosable()` + `TagOnClose(fn)`、`TagPrimary()` 等预设色；`SkeletonAvatar()` / `SkeletonActive()` / `SkeletonRows(n)` |
| 自建 | `ant.Masonry(c, cols, items []func())` | 多列瀑布流（按列轮转分配） |
| 自建 | `ant.BorderBeam(c, content)` | 主题色渐变边框（静态） |

### 反馈

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `Row` 组合 | `ant.Alert(c, title string, opts...)` | `AlertType(ant.StatusWarning)` / `AlertDescription(s)` / `AlertClosable()` + `AlertOnClose(fn)` / `AlertShowIcon(b)`（默认显示）/ `AlertBanner()`；语义状态统一用 `ant.Status` |
| `ui.Modal` / `ui.AlertDialog` | `ant.Modal(c, *bool, title, body func(), opts...)` / `ant.Confirm(c, *bool, title, opts ...ModalOption)` | Modal 选项：`ModalOkText` / `ModalCancelText` / `ModalOnOk` / `ModalOnCancel` / `ModalShowCancel(false)` / `ModalWidth(units)`；`Confirm` 只给标题即可弹出，补充说明用 `ConfirmContent(s)`、危险确认按钮用 `ConfirmDanger()`，确定行为传 `ModalOnOk(fn)` |
| `c.Toast` / `c.AddToast` | `ant.Message(c, text, ant.MessageType(ant.StatusError))` / `ant.Notify(c, title, opts...)` / `ant.Notification(c, *bool, title, opts...)` | `Message` 与 `Notify` 都在窗口顶部居中自动消失（`Notify` 一行提示直接给文案；补充说明 `NotifyDescription(s)`、操作按钮 `NotifyAction(text, fn)`），二者均返回 key，可 `ant.MessageDismiss(c, key)` 精确关闭、`MessageKey` / `NotifyKey` 就地更新、`MessageDismissAll(c)` 全关；`Notification` 是右上角卡片（受控开关，描述用 `NotificationDescription(s)`、自动关闭 `NotificationDuration(d)`、底部操作按钮 `NotificationAction(text, fn)`；默认常驻） |
| `ui.Progress` | `ant.Progress(c, value, opts...)` / `ant.ProgressCircle(c, value, opts...)` | 线形 / 环形；`ProgressShowText(false)`、`ProgressStatus(ant.StatusSuccess)` |
| `ui.DialogBase` + 右侧锚定 | `ant.Drawer(c, *bool, title, body, opts...)` | `DrawerWidth(units)` / `DrawerClosable(b)`（默认可关闭） |
| `ui.Spinner` | `ant.Spinner(c, opts...)` | 指示器 + 提示文字（`SpinnerTip` / `SpinnerCenter()`）；Button 的 Loading 内部也使用它 |
| `ui.Popover` | `ant.Popover(c, anchor func(), *bool, body func())` / `ant.Tooltip(c, text, anchor func(), opts...)` / `ant.Popconfirm(c, message, trigger, opts...)` | 通用锚定气泡（调用方控制开关）/ 文字提示 / 确认气泡；`PopconfirmTitle` / `PopconfirmOkText` / `PopconfirmCancelText` / `PopconfirmOnConfirm(fn)` / `PopconfirmDanger()` |
| `el.ContextMenu(fn)` | `ant.ContextMenu(c, target func(), items []ant.ContextMenuItem, opts...)` | 右键 / 菜单键触发；`ant.ContextMenuOnSelect(fn)`；`ContextMenuItem{Danger}` 危险项 |
| — | `ant.Tour(c, *bool, steps []ant.TourStep, opts...)` / `ant.Watermark(c, text, content)` / `ant.FloatButton(c, opts...)` / `ant.BackTop(c, opts...)` | 漫游指引（`TourCurrent(*int)` / `TourFinishText` / `TourSkipText`）、水印、悬浮按钮（`FloatIcon` / `FloatType` / `FloatShape` / `FloatDescription` / `FloatTooltip` / `FloatOnClick(fn)` / `FloatOffset` / `FloatPrimary()` / `FloatDisabled()` / `FloatInline()`） |
| — | `ant.Upload(c, &files, opts...)` | 系统文件对话框 + 原生拖放 + 列表；`files []ant.UploadFile` 由调用方持有；选项：`UploadMultiple()` / `UploadExtensions([]string)` / `UploadAcceptHint(s)` / `UploadMaxCount(n)` / `UploadHint(s)` / `UploadOnChange(fn)` / `UploadOpenDialog(fn)` / `UploadPictureCard()` |

### 导航与布局

| MyGo 原生 | antd 风格 | 说明 |
| --- | --- | --- |
| `ui.Breadcrumbs` | `ant.Breadcrumbs(c, []BreadcrumbItem, opts...)` | 纯文字项用 `ant.Breadcrumb("…")`；最后一项是当前页；`BreadcrumbsSeparator` / `BreadcrumbsOnClick(fn)` |
| `ui.Tabs` | `ant.Tabs(c, selected *int, items []ant.TabItem, opts...)` | 纯文字页签用 `ant.Tab("…")`；`TabsCard()` / `TabsCentered()` / `TabsVertical()` / `TabsWrap()` / `TabsSize` / `TabsOnChange(fn)` |
| `ui.MenuButton` / `Menu` | `ant.Dropdown(c, label string, items []ant.MenuItem, opts...)` | `MenuItem{Label, Icon, Danger, Disabled, Separator, OnSelect}` 声明菜单；`DropdownDisabled()` / `DropdownTrigger(ant.TriggerClick)` / `DropdownDelay(d)` / `DropdownButtonStyle(opts...)`（分裂按钮：按钮部分外观） |
| 自建 | `ant.Pagination(c, current *int, total int, opts...)` | 页码窗口折叠；`PaginationOnChange(func(page int))` / `PaginationPageSize(n)`（初值，之后控件自管，同 `TablePageSize`） / `PaginationShowTotal()` / `PaginationQuickJumper()` / `PaginationDisabled()` |
| 自建 | `ant.Steps(c, current *int, items []ant.StepItem, opts...)` | 纯文字步骤用 `ant.Step("…")`；完成 / 进行 / 等待三态；`StepsVertical()` / `StepsSize` / `StepsDot()` / `StepsStatus`（任意一步的状态用 `StepItem.Status`）/ `StepsOnChange(fn)` / `StepsClickable()` / `StepsPercent(p)` |
| 自建 | `ant.Anchor(c, active *string, items []ant.AnchorItem, opts...)` | 锚点导航；`AnchorOnSelect(fn func(id string))`、`AnchorWidth(units)` |
| 自建 | `ant.Affix(c, fn, ant.AffixTopDIP(dip))` / `ant.FloatButton(c, opts...)` | 固钉 / 悬浮按钮（`BackTop` 是 `FloatButton` 的回到顶部预设） |
| `ui.Split` / `SplitPercent` / `SplitVertical*` | `ant.Split(c, first, second, opts...)` / `SplitVertical` / `SplitPercent` / `SplitVerticalPercent` | 分隔条可拖拽；位置默认由控件自己保存，受控用 `SplitSizeDIP(*float32)`（尺寸，裸 DIP）/ `SplitRatio(*float32)`（百分比） |
| `ui.Sidebar` / `SidebarItem` / `SidebarSection` | `ant.Sidebar(c, *string, fn, opts...)` / `ant.SidebarItem(c, id, label, ant.SidebarIcon(ant.Home))` / `ant.SidebarSection` | `SidebarWidth(units)` 控宽；分区默认是不可折叠的分组，可折叠用 `SidebarSectionCollapsible()`（状态由控件保存）或 `SidebarSectionOpen(*bool)`（受控）；自定义 SVG 用 `SidebarSVGIcon(*ui.SVG)` |

### 缺口控件（antd 有、MyGo 无）

| antd 组件 | 本库 API |
| --- | --- |
| Tree | `ant.Tree(c, nodes, ant.TreeOnSelect(fn))`；`TreeSelected(*string)` / `TreeDefaultExpand()` / `TreeAllExpanded(*bool)` |
| TreeSelect | `ant.TreeSelect(c, *string, nodes, opts ...ant.ControlOption)`（`Placeholder` / `Disabled` / `AllowClear` / `AriaLabel` / `Invalid` / `OnChange`） |
| Cascader | `ant.Cascader(c, *[]string, nodes, opts ...ant.ControlOption)`（同上；`CascaderNode.Value` 可把路径值与显示文字分离） |
| Transfer | `ant.Transfer(c, right *[]string, items []ant.TransferItem, ant.TransferTitles(l, r), ant.TransferSearchable(), ant.Disabled(true), ant.OnChange(fn))` |
| Carousel | `ant.Carousel(c, pages []func(), ant.CarouselHeight(units))`；`CarouselArrows()` / `CarouselAutoplay(d)` / `CarouselCurrent(*int)` / `CarouselDots(b)` / `CarouselOnChange(fn)` |
| Upload | `ant.Upload(c, &files, opts...)`（见「反馈」表） |
| QRCode | `ant.QRCode(c, content, ant.QRCodeSizeDIP(dip))` |
| Collapse / Descriptions / Statistic / Timeline / Result / Empty / Skeleton / Tag / Segmented / FloatButton / Tour / Watermark | 见「数据展示」「反馈」表 |

## 3. 事件回调差异

MyGo 原语是帧内查询（`el.Clicked()` / `el.Changed()`）；antd 包装层补齐了 React 风格回调：

- `ant.Button(..., ant.OnClick(fn))`：内部用 `ui.Local` 上升沿实现，一次点击只触发一次。
- `ant.OnChange(fn)`（按钮 / 选择类 / 输入类通用）与输入框的 `ant.OnSubmit(fn)`：语义是「本帧发生变化」/ 按下 Enter。
- 控件专属回调一律走 Option（1.0 冻结公约）：`PaginationOnChange` / `TableOnSort` / `TableOnPageChange` /
  `TreeOnSelect` / `AnchorOnSelect` / `TabsOnChange` / `StepsOnChange` / `CollapseOnChange` / `CarouselOnChange` /
  `ContextMenuOnSelect` / `ModalOnOk` / `ModalOnCancel` / `PopconfirmOnConfirm` / `TagOnClose` / `AlertOnClose` /
  `UploadOnChange` / `FloatOnClick` …；回调签名与状态指针同型（如 `Anchor` 的 `*string` 与 `AnchorOnSelect(func(id string))`）。
- 有状态值仍由调用方持有（`*string` / `*bool` / `*time.Time` / `*[]string`），与 MyGo 的受控绑定一致；
  状态指针不可为 nil（构建时 panic）。
- **没有** 通用 `onClick` 属性：`ant.Modal` 的确定 / 取消用 `ModalOnOk` / `ModalOnCancel`。

## 4. 已知差异与限制

- `ant.Table` 以 `[][]string` 持有全部行数据并自绘 antd 样式（泛型行用 `TableOf[T]`）；需要数十万行虚拟化时用
  `TableVirtualHeightDIP` 或原生 `ui.Table`。排序对数字列（含千分位逗号与 `%` 后缀）按数值比较，其余按字符串比较，
  `TableColumn.Comparator` 可自定义。
- `ant.Upload` 的文件对话框调用 `mygo.Dialog.Open`，会阻塞至对话框关闭；无窗口（Tester）环境下不要点击拖放区，
  测试可经 `UploadOpenDialog(fn)` 注入文件名。
- `ant.Confirm` 与 `ant.Modal` 同一套自绘样式，返回 `ui.Element`，确定行为经 `ModalOnOk(fn)` 回调。
- `ant.Message` / `ant.Notify` 复用 MyGo 的 toast 通道，由 `ant.Apply` 安装的 viewport 渲染为 antd message 样式
  （顶部居中）；`ant.Notification` 是独立的右上角常驻卡片。
- 颜色/间距铁律：包装层所有取值来自 `c.Theme()` 与 `t.Space/Rem`，运行时换肤自动生效；应用侧不要对 antd 控件硬编码颜色。
- 缺口控件已全部落地（见 03）；`Outline` / `GridView` 维持原生，分裂按钮由 `Dropdown` + `DropdownButtonStyle` 组合、
  带刻度滑块由 `Slider` + `NumberStep` / `SliderMarks` 组合。语义简化：`Tour` 不高亮目标、`Watermark` 为窗口级、
  `Masonry` 无高度测量、`BorderBeam` 无旋转动画。
- `Video` / `WebView` / `NativeView` 需要平台资源，Gallery 的 wasm 在线预览不含这些示例（静态文档页仍有代码与截图）。

## 5. 迁移步骤建议

1. `go get github.com/lishuangquan1987/mygo-antdesign/ant@latest`（或固定 `@v1.0.0`）。
2. 在根视图首行加 `ant.Apply(c, ant.Light())`。
3. 逐控件替换（对照第 2 节）：先静态展示类（Title/Paragraph/Card），
   再交互类（Button/TextInput），最后容器类（Space/Flex/Grid）。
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
| `ant.ControlInvalid` / `ant.ControlMaxCount` | `ant.Invalid` / `ant.SelectMultiMaxCount` | `Control` 前缀在统一后失去区分作用；多选上限加控件前缀 |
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
| `ant.MaxCount(n)` | `ant.SelectMultiMaxCount(n)` | 带控件前缀（第五轮定稿：只对 SelectMulti 生效，前缀写全） |
| `ant.AlertTypeOpt(t)`；`ant.AlertInfo` / `AlertSuccess` / `AlertWarning` / `AlertError` | `ant.AlertType(t)`；`ant.StatusInfo` / `StatusSuccess` / `StatusWarning` / `StatusError` | 去掉 `Opt` 后缀；状态枚举统一 `Status` |
| `ant.AlertClosable(fn)` | `ant.AlertClosable(), ant.AlertOnClose(fn)` | 开关与回调拆分 |
| `ant.ProgressStatusOpt(s)`；`ant.ProgressNormal` / `ProgressSuccess` / `ProgressError`；`ant.ProgressShowText()` | `ant.ProgressStatus(s)`；`ant.StatusInfo` / `StatusSuccess` / `StatusError`；（删除，默认即显示） | 同上 |
| `ant.OkText` / `CancelText` / `OnOk` / `OnCancel` / `HideCancel` | `ant.ModalOkText` / `ModalCancelText` / `ModalOnOk` / `ModalOnCancel` / `ModalShowCancel(false)` | 带控件前缀（`HideCancel()` 于第五轮改为 bool 形态） |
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

**冻结前第四轮复核（2026-12-07，发版前最后一次自动化对照）**：补齐上一轮漏检的 3 个默认关的
`bool` 开关与 1 组无控件前缀的输入选项，并取消 2 个「包内使用」却导出的 helper（台账见
`docs/design/14-api-review-1.0.md` §5.5）：

| 旧 | 新 | 说明 |
| --- | --- | --- |
| `ant.InputReadOnly(true)` | `ant.InputReadOnly()` | antd `readOnly` 默认 false（R3） |
| `ant.DropdownDisabled(true)` / `ant.PaginationDisabled(true)` | `ant.DropdownDisabled()` / `ant.PaginationDisabled()` | 默认 false 的开关一律无参，与 `FloatDisabled()` 同形（R3） |
| `ant.AddonBefore(s)` / `ant.AddonAfter(s)` | `ant.InputAddonBefore(s)` / `ant.InputAddonAfter(s)` | 输入框专属选项带控件前缀，与 `InputPrefix` / `InputSuffix` 同族（R1） |
| `ant.Loc()` / `ant.Sprintf(...)` | 取消导出（包内 `loc()` / `sprintf()`） | godoc 自述「包内使用」；调用方用 `CurrentLocale()` / `DefaultLocale()` |
