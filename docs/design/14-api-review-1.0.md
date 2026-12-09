# 14 · 1.0 API 逐控件审核与定稿记录

> 目的：在打 `v1.0.0` 之前，对 `ant/` 全部导出 API 做一次逐控件通读，判断每个控件的
> API 设计是否合理，并核对 Gallery / 示例是否体现了最新、最推荐的用法。本文是审核
> 结论与实施台账；由此增补的规则已并入 `AGENTS.md` 2.3「选项与 API 细则」（R1–R9）。
>
> 状态：✅ 已完成（2026-12-04 起，12-07 收尾；12-09 第五轮独立复审见 §5.6）。「状态」列与代码一致，未实施的条目不得写成已完成。

## 一、范围与方法

- 通读 `ant/` 非测试代码 10,448 行 / 51 个文件（140 个导出构造函数 + 约 300 个选项 /
  类型 / 基础 API），逐个与 MyGo v0.11.1 原生 `package ui` 源码对照签名。
- 判定依据：`AGENTS.md` 2.3 的六条冻结公约 + Go API 直觉（命名、参数类型、零值、nil 行为）。
- Gallery / 示例：统计 `samples/` + `gallery/` 对 374 个 `ant.*` 符号的调用覆盖，并抽查用法。
- 每条结论都经二次读源码复核；复核中撤回 2 条、修正 3 条（见 §五）。

## 二、总体判定

| 判定 | 数量（约） | 说明 |
| --- | --- | --- |
| ✅ 合理 | 300（70%） | 与原生签名一致、Option 风格、命名带前缀 |
| ⚠️ 建议改 | 95 | 其中约 60 条同属「控件专属选项无前缀」 |
| ❌ 应改 | 40 | 违反项目自身公约、同名异义未声明、可观察的行为缺陷 |

结论：骨架正确（位置参数、与原生对齐、Option 模式、`Status` / `Trigger` 统一），
问题集中在**选项层命名漂移**与**共享 `ControlOption` 的「同名可用」承诺未兑现**。
Gallery 在编译层面使用最新 API（旧符号已删除），但作为调用者参考有三类问题（§四）。

## 三、新规则（已并入 AGENTS.md 2.3）

| # | 规则 | 解决的系统性问题 |
| --- | --- | --- |
| R1 | 控件专属选项必须 `<控件><属性>`；禁止 `With*` / `Opt` / `Option` 前后缀；选项不得与构造函数同名。例外：共享 `ControlOption`、按钮语法糖（type 语法糖与 `Danger` / `Ghost` / `Block`）与 `ThemeOption` 的 `With*` 系列 | 按钮的 `Text/Color/Variant/Shape/WithIcon`、Modal 的 `OkText/OnOk…`、Paragraph 的 `Type/Delete/Strong…`、Divider 的 `Plain/TextLeft…`、`AlertTypeOpt`、选项 `PasswordInput()` |
| R2 | 选项与枚举类型撞名时类型加 `Kind`；语义状态一律 `ant.Status` | `ButtonColor` 类型 vs 选项；`ResultStatus` / `AlertType` / `ProgressStatus` 与 `Status` 重复 |
| R3 | 默认关 → 无参；默认开 → `(b bool)` | `Ghost()` vs `Block(b)`、`UploadMultiple(true)` vs `UploadPictureCard()` |
| R4 | 无返回值的 children 一律 `func()` | 15 处 `func(*ui.Context)` 与 MyGo 式 `func()` 并存 |
| R5 | 尺寸一律 `XxxSize(SizeKind)`；`*Width/*Height/*Gap` 一律主题单位 | `StepsSizeSmall()`、`CardSmall()`、`SpaceSize` 零值非默认；`TooltipMaxWidth` 等裸 DIP |
| R6 | 收 `ControlOption` 的控件 8 个共享选项必须生效；不支持须标注并入矩阵；选择类不得另起平行 Option | `AriaLabel` 在 Select 家族被忽略；Cascader / TreeSelect / Transfer 复制 `Disabled/Placeholder/OnChange` |
| R7 | 有状态控件必须提供 `*T` 绑定；顺序：状态指针 → 必填数据 → 内容闭包 | `Upload` 文件列表只在库内；`Transfer(c, items, right)` 顺序相反 |
| R8 | nil 选项一律跳过；状态指针不可为 nil 在包级 godoc 声明 | 一半构造函数跳过 nil 选项、另一半 panic |
| R9 | 与原生同名异义的控件 godoc 首段必须声明差异 | `Table` / `Badge` / `Combobox` / `Tree` / `Progress` |

## 四、Gallery / 示例的参考价值

- 编译层面是最新的（旧符号已删除）。参考层面的问题：
  1. **非推荐用法**：`AvatarColor(ant.GeekblueColor)`（仅亮色常量）、`ant.MessageType("success")`
     裸字符串、`InputError()` 与 `Invalid(true)` 混用、8 处空回调、`TablePagination(3, page, nil)`、
     示例 13 处 + Gallery 28 处 `internal.*` 调用（调用者拷贝后无法编译）、示例 52 处裸像素 `Gap(N)`。
  2. **Gallery 自身**：`app.go` 自绘 `segmented()` 而不用 `ant.Segmented`。
  3. **新 API 无示例**：9 个构造函数零调用（`Dismiss` / `DismissAll` / `DiffView` / `ScrollBoth` /
     `BackButton` / `ForwardButton` 可补；`Video` / `WebView` / `NativeView` 需平台资源）；
     38 个用户面选项零调用（`MessageKey` / `TableOnSort` / `SetLocale` / `HighContrast` …）。
- 守卫：新增示例覆盖测试——每个导出构造函数必须有示例（白名单仅平台资源控件），
  用户面选项必须有示例（底层色阶 / 导出工具函数另列白名单）。

## 五、逐控件改名与修复台账

状态：◻ 待实施 / ✅ 已实施 / ↩ 撤回。

### 5.1 改名（R1 / R2）

状态：✅ 已实施（提交「1.0 定稿第二轮改名」）/ ◻ 待实施（归入后续步骤）。

| 现名 | 改为 | 状态 |
| --- | --- | --- |
| `Text()`（按钮） | `ButtonText()` | ✅ |
| `Color` / `Variant` / `Shape` 选项；类型 `ButtonColor` / `ButtonVariant` / `ButtonShape` / `ButtonIconPlacement` | 选项 `ButtonColor` / `ButtonVariant` / `ButtonShape` / `ButtonIconPlacement`；类型加 `Kind` 后缀 | ✅ |
| `WithIcon` | `ButtonIcon` | ✅ |
| 常量 `DefaultButton` / `PrimaryType` / `DashedType` / `TextType` / `LinkType` | `TypeDefault` / `TypePrimary` / `TypeDashed` / `TypeText` / `TypeLink`（第三轮取消导出，见本表末尾） | ✅ |
| `Block(b)` | `Block()` | ✅ |
| 选项 `PasswordInput()` | 构造函数 `PasswordInput(c, &v, opts...)` | ✅ |
| `Rows` / `ShowCount` / `MaxLengthText` | `TextAreaRows` / `TextAreaShowCount` / `InputMaxLength` | ✅ |
| `InputError()` | 删除（≡ `Invalid(true)`） | ✅ |
| `MaxCount` | `SelectMaxCount` | ✅ |
| `AlertTypeOpt`；别名 `AlertType` 与 `AlertInfo…AlertError` | `AlertType(s Status)`；删除别名与常量 | ✅ |
| `ProgressStatusOpt`；类型 `ProgressStatus` | `ProgressStatus(s Status)`；删除类型 | ✅ |
| `NotificationType(AlertType)` | 收 `Status` | ✅ |
| `OkText` / `CancelText` / `OnOk` / `OnCancel` / `HideCancel` | `ModalOkText` / `ModalCancelText` / `ModalOnOk` / `ModalOnCancel` / `ModalHideCancel` | ✅ |
| `AlertClosable(fn)` | `AlertClosable()` + `AlertOnClose(fn)` | ✅ |
| `Popconfirm(c, trigger, opts...)` | `Popconfirm(c, message, trigger, opts...)` | ✅ |
| `ContextMenu(c, target, items, onSelect)` | `ContextMenu(c, target, items, opts...)` + `ContextMenuOnSelect(fn)` | ✅ |
| `Anchor(c, items, active)` | `Anchor(c, active, items, opts...)` | ✅ |
| `FloatButtonOffset`；`FloatCircle` / `FloatSquare` | `FloatOffset`；`FloatShapeCircle` / `FloatShapeSquare` | ✅ |
| `ProgressShowText()`（空操作） | 删除 | ✅ |
| `Result(c, ResultStatus, …)`；`ResultStatus` / `ResultSuccess…` | `Result(c, Status, …)`；删除类型与常量 | ✅ |
| `SkeletonAvatar(b)` / `SkeletonActive(b)` / `DescriptionsBordered(b)` / `CollapseAccordion(b)` | 无参版本 | ✅ |
| `CardSmall()` | `CardSize(SizeKind)` | ✅ |
| `TagClosable(fn)` | `TagClosable()` + `TagOnClose(fn)` | ✅ |
| 类型 `TagColor` 及常量 | 取消导出 | ✅ |
| `EmptyImage` / `EmptyFooter` / `ResultExtra` / `CardExtra` / `CardActions(fn func(*ui.Context))` | `fn func()` | ✅（含 Tooltip / Popover anchor、ContextMenu target、InputPrefix / InputSuffix、TableSummary、Masonry / Carousel 子项） |
| `CollapseDefaultOpen(keys ...string)` | `keys []string` | ✅ |
| `Type` / `Secondary` / `Delete` / `Strong` / `Underline` / `Italic` / `Marked` / `Copyable` / `Ellipsis` | `TextType` / `TextSecondary` / `TextDelete` / `TextStrong` / `TextUnderline` / `TextItalic` / `TextMarked` / `TextCopyable` / `TextEllipsis` | ✅ |
| `CopyText(s)` | `TextCopyContent(s)` | ✅ |
| `TextOption` | `TypographyOption` | ✅ |
| `Plain` / `TextLeft` / `TextCenter` / `TextRight` | `DividerPlain` / `DividerTextLeft` / `DividerTextCenter` / `DividerTextRight` | ✅ |
| `DividerVariantOf` | 删除（`DashedDivider` / `DottedDivider` 已覆盖；二者第三轮改名 `DividerDashed` / `DividerDotted`） | ✅ |
| 类型 `SpaceSize`；`Gap(SpaceSize)` / `GapUnits` | 删除类型；`SpaceSize(SizeKind)` / `SpaceGap(units)` | ✅ |
| `FlexColumn()` | `FlexVertical()` | ✅ |
| `Grid(c, cols)` | `Grid(c, opts ...GridOption)` + `GridColumns(n)` | ✅ |
| `FormLayoutInline()` / `FormLayoutHorizontal(w)` | `FormLayout(FormLayoutKind)` + `FormLabelWidth(units)` | ✅ |
| `FormItemError(s)`；`FormRule.PatternHint` | `FormItemErrorText(s)`；删除 `PatternHint` | ✅ |
| `OnPageChange` | `PaginationOnChange` | ✅ |
| `StepsSizeSmall()`；`StepsStatusError()` | `StepsSize(SizeKind)`；`StepsStatus(st StepStatus)` | ✅ |
| `SidebarIcon(*ui.SVG)` | `SidebarIcon(name string)` + `SidebarSVGIcon(*ui.SVG)` | ✅ |
| `DropdownButton(opts)` | `DropdownButtonStyle(opts)` | ✅ |
| `MenuItemData` | `MenuItem` | ✅ |
| Cascader / TreeSelect / Transfer 的 7 个平行选项 | 三控件改收 `...ControlOption`，删除复制选项 | ✅ |
| `Transfer(c, items, right)` | `Transfer(c, right, items, opts...)` | ✅ |
| `Upload(c, opts...)` + `UploadInitial(names...)` | `Upload(c, files *[]UploadFile, opts...)` | ✅ |
| `UploadExtensions(exts...)` / `UploadAccept` / `UploadPicker` / `UploadMultiple(true)` | `UploadExtensions([]string)` / `UploadAcceptHint` / `UploadOpenDialog` / `UploadMultiple()` | ✅ |
| `OnTreeNodeSelect` | `TreeOnSelect` | ✅ |
| `CascaderNode` | 增加 `Value string` | ✅ |
| `Carousel(pages []func(*ui.Context))` | `[]func()`；新增 `CarouselCurrent` / `CarouselOnChange` | ✅ |
| `Link(..., opts ...LinkOption)` + `LinkDisabled()` | `opts ...ControlOption` | ✅ |
| `GridMinWidth` / `GridHeight` / `GridOption` | `GridViewMinWidth` / `GridViewHeight` / `GridViewOption` | ✅ |
| `EditorDiffState` | `DiffViewState` | ✅ |
| `MarkdownExtensions(e parser.Extensions)` | 别名类型 `MarkdownExtensions` + 选项 `MarkdownSyntax` | ✅ |
| `Option`（AntToken 选项类型） | `ThemeOption` | ✅ |
| `WithColor`（IconOption） | `IconColor` | ✅ |
| `Icon(c, svg, size, opts)` | `Icon(c, svg, opts ...IconOption)` + `IconSize(n)` | ✅ |
| 死导出 `BlueHover…GoldActive`、`PurpleColor` / `CyanColor`、`YellowColor`、`ErrorBgFilledHover`、`CSSVarName` / `CSSColor` / `CSSNumber` | 取消导出 | ✅ |
| `Locale = internal.Locale` | 迁入 `ant/locale.go` | ✅ |
| `SearchField` / `Stepper`（与 `SearchInput` / `NumberInput` 重复） | 删除（Gallery 审查后用户决定：无用的重复控件不保留） | ✅ |
| **第三轮命名收敛（Gallery 审查后）** | — | — |
| `IconSize` / `AffixTop` / `AffixBottom` / `TooltipMaxWidth` / `GridViewMinWidth` / `GridViewHeight` / `TableVirtual` / `QRCodeSize` | `IconSizeDIP` / `AffixTopDIP` / `AffixBottomDIP` / `TooltipMaxWidthDIP` / `GridViewMinWidthDIP` / `GridViewHeightDIP` / `TableVirtualHeightDIP` / `QRCodeSizeDIP`（参数名 `dip`） | ✅ R5：裸 DIP 的选项带 `DIP` 后缀 |
| `AutoInsertSpace` | `ButtonAutoInsertSpace` | ✅ R1：按钮专属选项带控件前缀 |
| `DashedDivider` / `DottedDivider` | `DividerDashed` / `DividerDotted` | ✅ R1：分割线专属选项带控件前缀 |
| 类型 `ButtonType` 与常量 `TypeDefault` / `TypePrimary` / `TypeDashed` / `TypeText` / `TypeLink` | 取消导出（包内 `buttonType` / `typeDefault` …） | ✅ 死导出：没有任何公开选项接收（上面一行「常量统一 `Type<值>`」的定名随之作废） |
| 类型 `DividerVariant` 与常量 `DividerSolid` / `DividerDashed` / `DividerDotted` | 取消导出（包内 `dividerVariant` / `dividerSolid` …） | ✅ 死导出：变体只经 `DividerDashed()` / `DividerDotted()` 设置 |
| `Dismiss` / `DismissAll` | `MessageDismiss` / `MessageDismissAll` | ✅ 动词带上作用对象，与 `MessageKey` 同族 |
| `BreadcrumbCrumb` | `Breadcrumb` | ✅ 与 `Tab(label)` / `Step(title)` 的条目便捷构造一致 |
| `Export` | `ExportTokens` | ✅ 与 `ExportCSS` / `ThemeName` / `PresetName` 同族 |
| `Anchor(c, active *int, items, opts...)` | `Anchor(c, active *string, items, opts...)`（当前锚点的 `AnchorItem.ID`） | ✅ 状态与 `AnchorOnSelect(fn func(id string))` 回调同一类型（此前状态是下标、回调是 ID） |
| `RemoteImageOptions` / `RichTextEditorOptions` 改单数 | — | ↩ 复核撤回：是 MyGo 子包结构体选项别名，复数正确 |
| `SwitchWithLabel` 的 `AriaLabel` 语义 | — | ↩ 复核撤回：`AriaLabel` 仍作用于轨道朗读名，与 `Switch` 一致 |

### 5.2 行为缺陷修复

| 位置 | 问题 | 修法 | 状态 |
| --- | --- | --- | --- |
| Select / SelectMulti / SelectSearch / Combobox / Cascader / ColorPicker | 从不读 `cfg.label`，`AriaLabel` 失效 | 朗读名优先 `cfg.label` | ✅ |
| `internal.Locale.SelectSearchLabel` | 默认值是示例文案「城市选择」 | 改通用名「搜索选择」 | ✅ |
| `controlBorder` | 不读 `status`，`InputWarning` 对 Select 家族无效 | 回退读取 `cfg.status` | ✅ |
| `select_multi.go` 悬停描边 | 传 `""` 丢失错误态 | 传 `cfg.inputStatus()` | ✅ |
| `NumberInput` | 未传 `NumberRange` 时按 0–100 截断 | 仅 NumberInput 未设区间时不限制（Slider / Stepper 的默认不变） | ✅ |
| `TablePagination` | 回调作位置参数且整体覆盖拆分选项 | 删除 | ✅ |
| `TableSelectionOf` | 误配 `ant.Table` 时越界 panic | 校验并提示「仅限 TableOf」 | ✅ |
| `TablePageSize` | 无 `TableCurrent` 时静默只显示首页 | `current==nil` 时忽略 | ✅ |
| `TableOnSort` | 首帧与行数变化时也触发 | 仅排序态变化时触发 | ✅ |
| `TableSelection` godoc | 「再点取消」与实现不符 | 改为实际语义 | ✅ |
| `Combobox` godoc | 写「输入过滤」但不过滤 | 改 godoc，与 `Autocomplete` 互相说明 | ✅ |
| `Mentions` | 只转发 3 个共享选项 | 转发全部 | ✅ |
| `Confirm` | 不返回 `ui.Element` | 透传 `Modal` 返回值 | ✅ |
| `Upload` | 列表模式移除按钮朗读名文件名为空 | 传入文件名 | ✅ |
| `Collapse` | 无状态绑定 / onChange | 新增 `CollapseActiveKeys` + `CollapseOnChange` | ✅ |
| nil 选项处理 | 一半跳过一半 panic | 抽公共 `applyOptions` | ✅ |
| godoc 失实 | `RadioGroupItem` / `RangeSliderDouble` / `ImageEl` 幽灵名、Table 写 v5、Masonry 算法、BackTop 重复段、preset.go `apply` 注释、control.go 列表缺项、同名异义差异声明 | 逐条修正 | ✅（Table / Badge / Combobox / Tree / Breadcrumbs / RangeSlider / Tabs / Image 已声明原生差异；doc.go 声明 nil 契约；`option_matrix_test.go` 登记共享选项适用矩阵） |

### 5.3 示例与 Gallery

| 项 | 状态 |
| --- | --- |
| 修正非推荐用法（仅亮色常量、裸字符串状态、`InputError`、空回调、合并式分页、`internal.*`、裸像素间距） | ✅ |
| Gallery 改用 `ant.Segmented`；`ui.Hex` 改主题色 | ✅（`ant.Segmented`；品牌色块与强调底上的纯白图标保留 `ui.Hex`，它们不是主题色） |
| 补齐新 API 示例（反馈 key/关闭、TableOf、拆分分页、TableOnSort、主题页、原生补充、FormItemDepends、DropdownDelay、StepsError 等） | ✅（新增「主题与本地化」分组：Sub / HighContrast / WithFollowSystem / PresetColor / SetLocale / WithoutFocusRing / WithTextInverse；其余分组补 MessageKey / Dismiss / NotifyKey / FloatType / AvatarImage / BadgeColor / SkeletonActive / CollapseActiveKeys / SidebarSVGIcon / DropdownDelay / StepsError / CarouselCurrent / TableOf + TableSelectionOf / TableOnSort / RowAlign / FlexGrow / GridGap / DividerTextCenter / TextType / BackButton / ForwardButton / DiffView / ScrollBoth / MarkdownSyntax / MeterRange 等） |
| 示例覆盖守卫测试 | ✅（`tools/docsite/coverage_test.go`：解析 ant/ 导出面，构造函数与 Option 型导出必须在 samples/ 或 gallery/ 有用法；白名单仅 Video / WebView / NativeView 与 MarkdownLinkMenu；控件页 102 → 100、示例 317 → 351） |
| 重新生成截图基线（含此前过期的 24 张） | ✅ 24 张过期基线已于 2026-12-04 重生成（`01ab14d`） |

### 5.4 定稿收尾审核（第三轮，2026-12-07）

对导出面做自动化复核（`go doc -all` 解析 437 个导出函数 / 105 个导出类型），
逐条对照 R1–R9；另记录 MyGo 版本决策。

| 检查项 | 结果 | 处理 | 状态 |
| --- | --- | --- | --- |
| R1 选项前缀 | 无 `With*` / `Opt*` / `*Option` 命名的控件选项；`With*` 仅 `ThemeOption` 系列（例外） | — | ✅ |
| 位置参数 ≤3（不含隐式 `c`） | 139 个构造函数全部满足 | — | ✅ |
| R3 开关形态 | `FormItemRequired` / `TableBordered` / `PaginationQuickJumper` / `TransferSearchable` 默认关却为 `(b bool)`（antd 默认均为 false，调用方全部传 `true`） | 改为无参；示例 / 测试 / 教程同步 | ✅ |
| R5 单位 | `*Width` / `*Height` / `*Size` / `*Gap` 均为主题单位或带 `DIP` 后缀；`FloatOffset(right, bottom)` 为主题单位（godoc 已注明） | — | ✅ |
| R6 共享选项承诺 | `Transfer` godoc 声明 `Disabled` / `AriaLabel` 可用，实现不读取（矩阵登记为 ✗） | 实现 `Disabled`（整体禁用）与 `AriaLabel`；矩阵改为 ✓；新增「禁用穿梭框」示例 | ✅ |
| R9 同名异义声明 | `Icon` / `Modal` / `Segmented` / `Avatar` / `List` 首段未写与原生 `ui.*` 的映射 | 补写映射说明 | ✅ |
| antd v6 命名对照（`docs/design/11` §3） | `FloatContent` 对应 antd 6 的 `description`；Statistic 倒计时与 Transfer 自定义操作列两项「待审核」无结论 | `FloatContent` → `FloatDescription`；另两项记为有记录的差异（📝） | ✅ |
| Gallery 逐页审查（100 页 × 亮 / 暗，无头截图） | 23 项发现（高 0 / 中 10 / 低 13）；逐项核实后 4 项为缩略图误判或有意设计，其余修正：Switch 暗色把手、Slider / RangeSlider 刻度定位、SelectSearch 箭头、Collapsible / Accordion 头部约定、Descriptions 默认布局、Card 操作栏分隔线、FloatButton 示例内联（新增 `FloatInline()`）、水印示例高度、FindBar / 标题 / 说明文案 | 见 CHANGELOG「Gallery 100 页逐页截图审查后的修正」；受影响的 84 张基线重生成 | ✅ |
| godoc 完整性 | `Select` 注释错挂到 `SelectGroup`；`SpaceCompact` 无注释；`TextInput` 首词写成 `Input` | 修正 | ✅ |
| 包级 godoc | 示例 `Disabled()` 编译不过；未写稳定性承诺 | 改为 `Disabled(true)`；补共享选项一览与 1.0 稳定性承诺 | ✅ |
| apidiff 基线 | 与代码同步 | 本轮改名后 `make api-baseline` 重生成 | ✅ |

### 5.5 发版前第四轮复核（2026-12-07）

以 `go doc -all` 的完整导出面（438 函数 / 105 类型）逐条重跑 R1 / R3，并通读用户面文档
（`08-migration.md` §1–5 仍停留在 v0.1 的 API）与 `Notify` 的实际渲染路径：

| 检查项 | 结果 | 处理 | 状态 |
| --- | --- | --- | --- |
| R3 开关形态（全部单 `bool` 参数的选项） | 上一轮只查了「所有调用处都传 true」的 4 个；按「默认值」逐个复核后仍有 3 个默认关却为 `(b bool)`：`InputReadOnly` / `DropdownDisabled` / `PaginationDisabled` | 改为无参；示例 / 测试 / 文档同步 | ✅ |
| R1 选项前缀（`ControlOption` 内的控件专属选项） | `AddonBefore` / `AddonAfter` 是唯一一组无控件前缀的输入专属选项（同族的 `InputPrefix` / `InputSuffix` / `InputMaxLength` 均有前缀） | 改名 `InputAddonBefore` / `InputAddonAfter` | ✅ |
| 导出面噪音 | `Loc()` godoc 自述「包内使用」且返回全局指针（可绕过 `SetLocale` 的线程契约）；`Sprintf` 是 `fmt.Sprintf` 的无意义包装 | 取消导出（包内 `loc()` / `sprintf()`） | ✅ |
| `Notify` 的描述与操作按钮 | `antToastViewport` 覆盖 MyGo 默认 toast 外观时只画 `Title`，`Notify(c, title, description, NotifyAction(...))` 的描述与按钮被静默丢弃（截图基线只含按钮，未暴露） | viewport 补画描述（次要文字色）与文字按钮（点击执行 `OnAction` 并关闭）；新增渲染测试 `TestNotifyRendersDescriptionAndAction` | ✅ |
| 文档跟随 API | `08-migration.md` §1–5 为 v0.1 时代的用法（`Text()` / `Block(true)` / `Gap` / `AlertTypeOpt` / `OkText` / `Upload(c, opts...)` / `MenuItemData` / `OnPageChange` / `Confirm 无返回值` 等 60 余处）；`01` / `02` / `06` / `07` / `10` / 文章页 / `antd-demo-*` 的计数与名称过期 | §1–5 按当前 API 重写，§6 补第四轮对照；各处计数与名称同步 | ✅ |

**MyGo 版本决策**：v1.0 发布基于 MyGo **v0.11.1**（Go 模块代理 `@latest` 的解析结果，
即最新稳定版）。MyGo 于 2026-12-07 发布 `v1.0.0-beta.1~3`，其 1.0 把 `ui` 引擎从立即
模式整体替换为「保留模式 + 信号」（`ui.Button(c, …)` → `ui.Button(…)`、`*T` 指针绑定 →
`*ui.Signal[T]`、样式方法 → `style` 属性、`ui.Local` / `Hovered()` / `Clicked()` 移除）。
用 `mygo migrate-ui` 对本仓库干跑：119 个文件、1,589 处需人工决策（241 处 `ui.Local`、
约 700 处样式属性、67 处 `Hovered()`、36 处依赖状态的 `if`），等于重写全部控件、
Gallery、示例与截图基线，且 beta 仍可能变动。经确认：**v1.0 先在 v0.11.1 上冻结 API，
待 MyGo 1.0 正式版发布后再评估基于新引擎的 v2**。

### 5.6 发版前第五轮全量复核（2026-12-09，独立复审）

前四轮之后再做一次独立的全量复核：`go doc -all` 导出面（约 440 函数 / 105 类型）
逐条对照 R1–R9，`ant/` 51 个非测试文件按 5 组逐行通读，行为类结论用 `ui.Tester`
探针复现后才动手。每条结论都经主审读源码二次确认；未采纳的建议与理由一并记录。

| 类别 | 发现 | 处理 | 状态 |
| --- | --- | --- | --- |
| 内存泄漏 | `palette.go` 的 `scaleCache` 以 `*ui.Theme` 指针为键，`Apply` / `Sub` 每帧生成新主题指针，缓存每帧新增条目且永不回收 | 改为按亮 / 暗预建的两张静态索引表（去掉热路径互斥锁）；`TestScaleOfIsThemeInstanceIndependent` 守卫 | ✅ |
| 必然 panic | `DecimalInput` 不传 `DecimalBounds` 时步长为空，原生 `ui.DecimalInput` 要求正小数 | 缺省步长 1；godoc 写明 lo / hi 空串才表示不限制 | ✅ |
| 行为缺陷 | `Select` 清除按钮同帧触发两次 `OnChange`；`SelectOf` 清除后泛型值不归零、触发器回弹旧选项 | 清除只清值，回调统一走末尾的值变化块；`sync` 对空 Label 写回零值 | ✅ |
| 行为缺陷 | `TreeSelect` 点击分支 = 选中分支 + 关闭浮层，godoc 示例中的二级节点难以点到 | 分支点击只展开 / 折叠，叶子才选中（高亮改用内部状态） | ✅ |
| 行为缺陷 | `SelectSearch` 的 `*selected` 只在首帧读取，程序化改值不生效；`Transfer` 的 `*right` 同样只在首帧读取 | 记录上一帧的值，外部改值即同步 | ✅ |
| 行为缺陷 | `Dropdown` 点击触发模式用内部 `OnClick` 开合，调用方经 `DropdownButtonStyle` 传入的 `OnClick` 会覆盖它（菜单永远打不开） | 直接读取触发器的点击边沿，不占用 `OnClick` | ✅ |
| 行为缺陷 | `SwitchWithLabel` 在 Loading 态点击文字仍切换；`NumberInput` 清除把值置 0（区间不含 0 时越界）、校验态只在悬停可见、不响应 `OnSubmit`；`PasswordInput` 的内置眼睛按钮恒覆盖调用方的 `InputSuffix`；`TableBordered` + `TableRender` 丢单元格竖线；`Markdown` 不跳过 nil 选项；`StepsStatus` 的三个取值是静默空操作 | 逐项修正并补回归测试 | ✅ |
| 共享选项静默失效 | `Link` 忽略 `OnClick`；`Slider` / `RangeSlider` / `DecimalInput` / `Calendar` / `TokenField` / `EditableText` 忽略 `AriaLabel`；两个 Buffer 输入框忽略 `Placeholder`、校验态只在悬停可见 | 全部接通（原生元素支持 `Label` / `Placeholder`） | ✅ |
| R6 矩阵 | 适用矩阵只登记 20 / 37 个收 `ControlOption` 的构造函数，且 6 格与实现相反（Switch·Loading、SearchInput·AllowClear、ColorPicker·OnChange 实为生效；Slider·AriaLabel、Rating·Size 实为不生效；Rating·AriaLabel 实为生效）；约 30 个控件的 godoc 未标注不生效的共享选项 | 矩阵补齐 37 行、增加 `OnClick` 列、修正 6 格；新增「漏登记即失败」守卫（解析源码比对）；每个构造函数 godoc 写明生效范围 | ✅ |
| R3 形态 | `ModalHideCancel()` / `ProgressHideText()` 是默认开属性的倒置形态 | `ModalShowCancel(b bool)` / `ProgressShowText(b bool)`；AGENTS.md R3 增补「不得写成倒置的 Hide / Without 形态」 | ✅ |
| R3 判定 | `Invalid(b bool)` 默认关却带 bool | **保留**：它与 `Disabled` / `Loading` 同为由状态变量驱动的开关，`Invalid(app.hasErr)` 比条件传参更顺手；R3 文本改为明文豁免 | ✅（规则） |
| R1 前缀 | `InputWarning` 带 `Input` 前缀，但 Select / Cascader / TreeSelect 触发器同样读取 | 改名 `Warning()`，与 `Invalid(true)` 配对 | ✅ |
| R1 前缀 | `SelectMaxCount` 只被 `SelectMulti` 读取，`Select` 的 godoc 却把它列为专属选项 | 改名 `SelectMultiMaxCount`，godoc 移到 `SelectMulti` | ✅ |
| 命名 | `TourOkText` 设置的是最后一步的「完成」按钮（antd Tour 没有 ok 按钮） | 改名 `TourFinishText` | ✅ |
| 枚举完整性 | `TextKind` 的 `disabled` 取值未导出，`TextType` 无法表达禁用态 | 导出 `TextKindDisabled` | ✅ |
| 死代码 | `controlConfig.typ` / `buttonType` 及 5 个常量只写不读；`controlPlaceholder()` 与 `placeholder()` 逐字相同；`tableConfig.emptySet` 只写不读 | 删除 | ✅ |
| 内部重复 | 27 处收 `ControlOption` 的构造函数手写 nil 跳过循环而未走 `applyOptions` | 已迁移 input / select / checkbox / segmented / switch / slider / combobox / media 等 20 余处；其余 `XxxOption` 类型因 `applyOptions` 只服务 `controlConfig` 暂保持（泛型化留待 v2 纯重构） | ✅（部分） |
| 图标 | `More` 的子元素带硬编码 `fill="#333"`（暗色下几乎不可见）；`tools/genicons` 写出 `package icon`（按文档命令重新生成会得到无法编译的文件），且不剥离子元素填充色 | 修正常量；生成器改为 `package ant` 并剥离 `fill="#…"`；新增守卫测试断言所有图标常量不含硬编码填充色 | ✅ |
| godoc 失实 | 约 40 处：`Card` 示例实参顺序错、`TableRender` / `TableOf` 示例调用不存在的 `ant.Text`、`Popover` / `Drawer` / `Tour` 示例用局部变量保存 open、`ModalOnOk` 关闭顺序、`TextCopyable` 出现时机、`BorderBeam` / `Masonry` 冒称 antd 组件、`ColorPicker` / `Row` / `Spinner` / `DecimalInput` 未声明与原生同名的差异、`Combobox` 族 `OnChange` 只在选中候选时触发、`Tabs` 不渲染内容面板、`Pagination` 的 `total` 含义、`NumberRange` / `NumberStep` 对 Slider 不适用、`FormItem` 不存在的「三档尺寸」等 | 逐条修正；`doc.go` 补记事件命名 / 条目字段 / 返回值形态 / 枚举前缀例外的约定 | ✅ |
| apidiff | 本轮 5 处改名 + 1 处常量值修正为有意的不兼容变更 | `make api-baseline` 同步；与旧基线比对确认不兼容项仅此 6 条 | ✅ |

**判定为合理、保留不改的条目**（避免为改而改）：

- `Notify`（顶部居中、自动消失、可带描述与操作按钮）与 `Notification`（右上角、受控、
  静态卡片）分工不同：前者是「丰富的 Message」，后者对应 antd notification 的受控形态；
  只在 godoc 写明各自不支持的能力。`Message` 只有命令式与 antd 一致。
- `StatisticTrendUp()` / `StatisticTrendDown()`、`DividerTextLeft / Center / Right` 这类
  互斥的无参开关与 `TextType` + `Text*()` 语法糖并存，是既有的渐进式入口，不再收敛为枚举。
- `Float*` 选项前缀（控件名为 `FloatButton`）是第三轮的有意决定；`StepStatus`
  （wait / process / finish / error 是生命周期状态）与 `TimelineColor`（颜色预设）
  不并入 `ant.Status`，只在 godoc 写明理由。
- `CollapseDefaultOpen` / `CollapseActiveKeys`、`TreeDefaultExpand` / `TreeAllExpanded`
  分别是非受控初值与受控绑定（对应 antd `defaultActiveKey` / `activeKey`），不冗余；
  后者的简化语义（单一布尔而非逐节点 Key）已在 godoc 写明。
- `ListSelected` / `ListSelection` 等价于直接设置 `ui.ListState` 字段，作为便捷入口保留并注明。
- `Popconfirm` 的 trigger 须返回 `ui.Element`（与 `Tooltip` 的 `func()` 不同）：MyGo 的
  `Clicked()` 不冒泡到包裹容器，实现必须拿到触发器元素本身；godoc 已写明原因与约束。
- `RowWrap()` 保持默认不换行（antd 默认换行）：改默认值会影响既有布局与基线，
  作为有意差异写入 godoc；`AlertShowIcon` 同理（本库默认显示图标）。
- `RowGutter` / `SpaceGap` / `FlexGap` / `GridGap` 四种叫法各自跟随 antd 的 prop 名
  （Row 用 `gutter`），规律写入 `doc.go`。

**留给 1.0 后「只增不删」的候选项**（本轮不做，避免冻结前继续扩张导出面）：
`TagColor(ui.Color)` 自定义标签色、`BadgeDot` 收选项、`PopconfirmOnCancel` /
`PopconfirmOpen(*bool)`、`DrawerOnClose` / `DrawerPlacement`、`Alert` 的关闭状态绑定、
`Skeleton` 的 `loading` 包装形态、`BadgeShowZero`、`TableDefaultSort`、
`TableColumn.WidthDIP`（现为裸 DIP 字段，改名属破坏性变更）、`EnLocale()`、
`Carousel` 独立的上一张 / 下一张文案、`SVGIcon` 接收 `IconOption`、
`ButtonSVGIcon(*ui.SVG)`、`applyOptions` 泛型化。
