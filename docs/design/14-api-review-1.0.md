# 14 · 1.0 API 逐控件审核与定稿记录

> **版本说明（v1.0 定稿记录，已归档）**：本文的逐控件审核针对 v1.x（MyGo v0.11.1 即时模式），
> 其中的 `c *ui.Context` / `*T` 绑定 / `ui.Local` 为 v1 签名；由此增补的规则（R1–R9）仍适用于 v2，
> 但 v2 位置参数改为信号（`*ui.Signal[T]` / `*ui.Set[K]`）、构造函数不接收 context，迁移见
> [15 v2 迁移](15-v2-migration.md)。

> 目的：在打 `v1.0.0` 之前，对 `ant/` 全部导出 API 做一次逐控件通读，判断每个控件的
> API 设计是否合理，并核对 Gallery / 示例是否体现了最新、最推荐的用法。本文是审核
> 结论与实施台账；由此增补的规则已并入 `AGENTS.md` 2.3「选项与 API 细则」（R1–R9）。
>
> 状态：✅ 已完成（2026-12-04 起，12-07 收尾；12-09 第五轮独立复审见 §5.6，
> 同日第六轮并行分组全检见 §5.7、Gallery 逐页视觉全检见 §5.8）。「状态」列与代码一致，未实施的条目不得写成已完成。
> 12-11 打 tag 前最终摸查见 §5.15（触屏可达性 / R5 漏网 / 色板补全）。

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
`PopconfirmOnCancel` / `PopconfirmOpen(*bool)`、`DrawerOnClose` / `DrawerPlacement`、
`Alert` 的关闭状态绑定、`Skeleton` 的 `loading` 包装形态、`BadgeShowZero`、
`TableDefaultSort`、
`TableColumn.WidthDIP`（现为裸 DIP 字段，改名属破坏性变更）、`EnLocale()`、
`Carousel` 独立的上一张 / 下一张文案、`SVGIcon` 接收 `IconOption`、
`ButtonSVGIcon(*ui.SVG)`、`applyOptions` 泛型化、`ant.Locale` 的
`FloatButtonLabel` 默认朗读名与 `SelectRow` 行复选朗读键、`ContextMenuItem`
补 `Icon` / `Disabled` / `Separator` 字段（统一菜单条目模型）、
`MarkdownExtensions` 转发常用常量。

### 5.7 发版前第六轮全量复核（2026-12-09，并行分组复审）

第五轮之后、打 tag 之前再做一次全量「全检」：8 个并行审核分组覆盖 `ant/`
全部 51 个非测试文件（约 10,500 行），每条结论经主审读源码二次验证后才实施；
重点视角是**调用者易学性（godoc 是否可照抄）、冗余 API（同一件事双入口、
死导出）、行为缺陷（godoc 声称与实现相反）**。本轮判定为合理的条目同样
记录在案，避免下一轮重复提出。

| 类别 | 发现 | 处理 | 状态 |
| --- | --- | --- | --- |
| 行为缺陷 | `Cascader` / `TreeSelect` 触发器点击只置开浮层、永不收起（`SelectMulti` / `Popconfirm` / `ColorPicker` 均 toggle） | 改为 `*open = !*open`，补 toggle 回归测试 | ✅ |
| 行为缺陷 | `ModalOnCancel` 的 godoc 声称四条路径（取消按钮 / 关闭按钮 / 遮罩 / Esc），后两条实际不触发：原生只置 `*open=false`，ant 层未读 `Dismissed()` | 补 `dialog.Dismissed()` 分支；`Esc` 回归测试验证 | ✅ |
| 行为缺陷 | `TextCopyable` 的复制按钮渲染在文本**下一行行首**（build 在 row 外创建文本，MyGo 元素创建即挂父节点）；每个 Copyable 用户都会遇到 | `withCopyAction` 改收构建闭包，文本在 row 内创建、按钮同行末尾；回归测试断言同行 | ✅ |
| 行为缺陷 | `CarouselAutoplay`「悬停暂停」实为挂起截止期：移出后第一帧立即补翻一页 | 悬停时清空截止期，移出后重新起算；回归测试（悬停 30 帧不翻页 + 移出不立即翻） | ✅ |
| 行为缺陷 | `AllowClear` godoc 声称「悬停出现」，`TextInput` / `TextArea` / `Select` 家族实为有值即常显（`SelectMulti` / `NumberInput` / `Cascader` 又有门控）——同一共享选项在家族内行为分裂 | `TextInput` / `TextArea` / `Select` 家族补 `Hovered()` 门控，对齐 godoc 与多数派；两处测试补悬停步骤 | ✅ |
| 行为缺陷 | 禁用态视觉：MyGo 对 `flagDisabled` 元素默认叠 50% 淡出（paint.go:396）；`Checkbox` 族 / `Slider` / `RangeSlider` / `Segmented` / `ToggleGroup` / `Rating` 星级未关，显式 antd 禁用色被再洗一层（Rating 与自身注释「不整体淡出」相反） | 六处补 `DimDisabled(false)`（对齐同文件 `Radio` / `Button` 先例） | ✅ |
| 行为缺陷 | `TableBordered` 表头单元格间无竖线（仅表体画），bordered 模式表头与表体列分隔断裂 | 表头 cell 补 `ci > 0` 左竖线（首列由 header 外框补齐） | ✅ |
| 行为缺陷 | Table 虚拟滚动路径的行分隔线用 `t.Border`，全量路径用 `colorSplit`——开关限高后分隔线变色 | 虚拟路径统一 `internal.SplitColor(t)` | ✅ |
| 行为缺陷 | `TableSelectionOf` 误配 `Table` 且 rows 为空时 `len(nil)==0==len(rows)`，校验漏网不 panic（数据变非空后才炸或静默失效） | 判据改 `cfg.keys == nil`（TableOf 注入非 nil keys，Table 永不注入），空表当场报错 | ✅ |
| 行为缺陷 | `Progress` / `ProgressCircle` 百分比文字不钳制：value=150 显示「150%」（godoc 称按 0/100 截断） | 两处文字补 min/max 钳制 | ✅ |
| 行为缺陷 | `SpaceCompact` 单子项被裁成「只留左侧圆角」 | 补单子项分支保持完整圆角（与 joinPos switch 对齐） | ✅ |
| 行为缺陷 | `OnSubmit` 传给 `Combobox` / `Autocomplete` / `SelectSearch` 被静默忽略（三者都是可键入控件；原生 Enter 未命中候选时仍有 Submitted 边沿） | `comboboxCore` / `SelectSearch` 接通（choose 路径的原生清零保证互斥不双发）；回归测试 + godoc 标注 | ✅ |
| 行为缺陷 | `TextInputBuffer` 的 `Placeholder`：godoc 与矩阵声称生效、实现未接线（`TextAreaBuffer` 已接） | 补同款接线；godoc / 矩阵同步 | ✅ |
| 视觉缺陷 | `Progress` 线形 success/error 徽标的勾叉色用 `t.Surface`——暗色下是深色、与 `alertGlyph` 的 white 画法不一致 | 改为固定 `white` | ✅ |
| 无障碍 | 表格行复选框朗读名与表头全选框共用「全选」，读屏无法区分行与表头、也无法区分不同行 | 试以行首单元格内容作朗读名会让 Tester 的「按文字定位」与行文本歧义（TestTableSelection 退化），回滚；改为登记 1.0 后经 `ant.Locale` 增加独立的行复选朗读键 | ✅（登记） |
| godoc 失实 | `StepsPercent` 仍描述被替换的旧实现（图标底部横条），实为外圈环形进度 | 改为环形进度描述 | ✅ |
| godoc 失实 | `SidebarSection`「标题 45% 文字色」只对不可折叠分组成立，可折叠分区实为 colorText | 补两种形态的区分说明 | ✅ |
| godoc 失实 | `DateInput` / `TimeInput` 把 `InputReadOnly` / `OnSubmit` 列入「生效」——实为空操作（原生日期框是 coreButton：ReadOnly 只影响朗读、Enter 无 Submitted） | 从「生效」清单移入「暂不生效」，注明原因 | ✅ |
| godoc 失实 | `AlertBanner`「上下内边距收紧」与实现（内边距不变，只清圆角描边）矛盾 | 对齐实现 | ✅ |
| godoc 失实 | `List` godoc「统一加横向内边距」与实现（只有垂直 12px 0）矛盾 | 改为「垂直 12、水平 0」 | ✅ |
| godoc 失实 | `cellPad` 注释「antd middle 12/16」与默认档实际 16/16 对不上 | 更正为 antd 无 size 的 16/16 | ✅ |
| godoc 失实 | `TableColumn.ID` 声称用于「布局」（ant 无按 ID 布局） | 删「/ 布局」，只留排序语义 | ✅ |
| godoc 失实 | `avatarBuild`「字号 = 尺寸档字号」实为仅 Large 换大号 | 对齐实现 | ✅ |
| godoc 失实 | `OnClick` godoc 以「v0.10.0 只有 Clicked()」为由解释上升沿实现（v0.11.1 已有 `Element.OnClick`） | 更新陈述为「沿用 v0.10.0 时代引入的方案，行为与原生等价」 | ✅ |
| godoc 失实 | `ButtonAutoInsertSpace`「描边 / 实底 / 填充」漏了 dashed（`isUnBorderedVariant` 只排除 text/link） | 改为「非文字 / 链接变体」 | ✅ |
| godoc 失实 | `controlConfig` 字段注释把 Slider 列入 numberBounds 使用者（其区间是位置参数） | 修正并注明 | ✅ |
| godoc 失实 | `cssColor` godoc「alpha 三位小数」与实现（两位）自相矛盾 | 改为两位 | ✅ |
| godoc 失实 | `ExportTokens`「与运行时严格一致」在 WithFollowSystem 下不成立（导出不叠加桌面偏好） | 补括号说明 | ✅ |
| godoc 失实 | `MarkdownSyntax`「默认 CommonMark」失实（parser.Default = GFM + 脚注 + 数学 + 告示 + 提及 + 引用），且引用的常量名 `ExtGFM` / `ExtFootnote` 不存在（实为 `GFM` / `ExtFootnotes`）；「无需另导入 parser」也未兑现（常量留在 parser 包） | godoc 如实改写；samples/native 的「默认只有 CommonMark」注释同步修正 | ✅ |
| godoc 失实 | `GridViewHeightDIP`「0 表示随内容」不成立（原生把 0 直传 `cell.Height`，格子钉成 0 高） | 如实写「0 会钉成 0 高」 | ✅ |
| godoc 失实 | `Calendar` 注释把原生方法名 `Grow` 误写 `Grou` | 更正 | ✅ |
| godoc 失实 | `VerticalDivider` 接收全部 `DividerOption` 但 6 个选项静默忽略且无标注；`Divider` 与原生同名异义（原生按父容器自动横/竖）未声明 | 补生效范围标注 + R9 差异声明 | ✅ |
| godoc 失实 | `FormItemRules` / `FormItemDepends` 需同时传 `FormItemValue` 才执行（否则静默不校验）未标注；`FormItemErrorText` 会覆盖 Rules 文案的优先级未声明 | 三处补优先级 / 前置条件说明 | ✅ |
| godoc 失实 | `ColorPanel` 未按 R6 标注共享选项生效面（矩阵已登记） | 补标注 | ✅ |
| godoc 失实 | `TextArea` / `SearchInput` / `NumberInput` / `SelectGrouped` / `SelectOf` 五个构造函数未按 R6 标注不支持的共享选项 | 补「Loading / OnClick 不生效」 | ✅ |
| godoc 失实 | `control.go` 的 `ControlOption` godoc 声称含 `Warning`，但 `Warning` 的适用范围（仅输入类 / 选择类）无处可查，多数控件 godoc 的不生效清单漏列 | 各控件 godoc 的生效清单改为显式列出含 Warning 与否 | ✅（部分：受影响的构造函数 godoc 已列） |
| 样例失实 | samples/nav 的 DropdownDelay 示例把「关闭延迟」说成「弹出延迟」且标错 antd prop 名（mouseEnterDelay）；StepsError 示例漏了「仅当前步生效」约束 | 描述 / 注释 / 按钮文案修正 | ✅ |
| 冗余 | `SelectionBgHover` 全仓库零调用（映射体系唯一只写不读的导出，`SelectionBg` 有 9 处调用） | 取消导出（1.0 前死导出清理先例）；api 基线重生成 | ✅ |
| 冗余 | `CodeEditorBuffer` 死导出：不出现在任何 ant 函数签名、无调用场景 | 取消导出；api 基线重生成 | ✅ |
| 冗余 | `DropdownDisabled()` 与 `DropdownButtonStyle(Disabled(true))` 双入口且后者不抑制弹出（只改外观） | godoc 声明正确入口（禁用请用 DropdownDisabled） | ✅ |
| 易学性 | Tabs 的公开 API 在 nav.go、实现拆在 tabs.go（读者找不到 API 所在） | API 块平移进 tabs.go（同包移动，导出面不变） | ✅ |
| 易学性 | `TableSelection` 与 `TableSelectionOf` 同传时 keySel 恒优先、TableSelection 静默失效且无文档 | 两侧 godoc 声明「同传以 TableSelectionOf 为准」 | ✅ |
| 易学性 | Table 排序缓存在「行数不变而内容更新」时不失效（同长度数据替换不重排） | godoc 声明该限制与触发方式 | ✅ |
| 易学性 | `ContextMenuItem`（ID + 汇总回调）与 `MenuItem`（Label + 逐项 OnSelect）两套菜单条目模型不能互通 | 登记 1.0 后统一候选（ContextMenuItem 补字段属只增） | ✅（登记） |
| 易学性 | `AnchorItem` / `ContextMenuItem` 的标识字段叫 `ID` 而非公约的 `Key`（改名属破坏性变更） | 登记 v2 统一；1.0 后新增条目统一用 Key | ✅（登记） |
| 易学性 | FloatButton 默认纯图标形态无朗读名 | godoc 补「建议配 FloatTooltip」；`Locale.FloatButtonLabel` 列入 1.0 后候选 | ✅（godoc） |
| 命名 | `PaginationQuickJumper`（丢 Show）与 `PaginationShowTotal`（保留 Show）、`PaginationPageSize`（语义化）三种处理并存 | 冻结前不改名（改名属破坏性变更且三选项各有理据）；登记 v2 检讨 | ✅（登记） |
| 命名 | `TreeOnSelect(fn func(key string))` 参数名与「回调参数叫 id」的公约表述冲突（仓库实际按「参数名镜像数据字段名」：Key 字段→key、ID 字段→id） | 以镜像规则为准，在公约表述中澄清（doc.go 的条目字段约定不变） | ✅（裁定） |

**判定为合理、保留不改的条目**（避免为改而改）：

- `Default()` 是 `Light` 的显式别名：CHANGELOG 已记载其动机（与 Go 零值习惯
  区分），保留；1.0 后可在文档中自证场景。
- `PresetName` 便捷拼接在 tools/tokens 有可替代写法但自有其「文件名 / CSS
  类名」场景并有测试守卫，保留。
- `DropdownButtonStyle(Disabled(true))` 只改按钮外观不抑制弹出——经 godoc
  声明正确入口后视为已解释行为，不改实现（从按钮样式提取 Disabled 同步到
  cfg.disabled 会引入隐式联动，两个语义明确分开更可学）。
- `Float*` 双入口（`FloatPrimary` 语法糖与 `FloatType` 枚举）维持第三轮判定。
- Markdown 的「别名只完成签名的一半」现状如实文档化：常量转发列入 1.0 后
  候选，冻结前不再扩导出面。

**验证**：新增 `ant/review6_regression_test.go`（Cascader / TreeSelect 触发器
toggle、Modal Esc 触发 OnCancel、Copyable 按钮与文本同行、Carousel 悬停暂停
恢复、SelectSearch 的 OnSubmit、禁用淡出关闭的控件可断言）；两处 Select
清除测试补悬停前置。`make api-check` 的两处有意删除（`SelectionBgHover` /
`CodeEditorBuffer`）已重生成基线。

### 5.8 Gallery 逐页视觉全检（2026-12-09，1:1 全覆盖）

第六轮 API 复核之后对 Gallery 做**逐页视觉审查**：目标是每个页面、每种主题都按
1:1 原图单独审读（上一轮台账里的「4 项缩略图误判」说明缩略图不可靠），找出瑕疵并
对照 antd 6.7.2 判断对齐情况。

**方法**：新增 `gallery/audit_full_test.go`（visual-audit 工作流 C-2 的全覆盖模式），
每页输出亮 / 暗逐屏滚动（步进 = 视口高 − 粘性页头 183px − 40px 重叠，共 1053 张）
+ 紧凑档顶部 + 展开代码区（顶部与滚到操作条两张）+ 900×600 窄窗口顶 / 底；
101 页分 20 组并行审读，每张图单独打开；可疑处裁剪放大 4–8 倍留证据。
子代理的每条发现都由主审看证据图 / 查 antd 源码复核后才动手；修复后再按
「应已修复」清单分组独立复验一遍（46 个改动页面），复验抓到 8 处修复引入的
回归并当场修正。

| 类别 | 发现（已核实） | 处理 | 状态 |
| --- | --- | --- | --- |
| 布局 | Badge / BadgeDot 用窗口级 `ui.Overlay`，不随滚动容器裁剪：滚出视口的徽标浮在粘性页头上、被边缘避让钳到视口底边叠在一起 | 改画在锚点的 DrawOver 里（随滚动裁剪、无边缘避让），另留一个透明的绝对定位文本节点供朗读 / 测试定位 | ✅ |
| 布局 | 行内表单每个字段独占一行且多出空行：`FormItem` 的字段容器建在 inline 分支之前，空的 FillWidth 列留在 Wrap 行里 | 容器移到 inline 分支之后 | ✅ |
| 布局 | `ant.SidebarItem` 的选中 / 悬停底色越过右缘分割线 4px（FillWidth 按父容器全宽解析，Margin 约束不住） | 去掉 FillWidth，由 Column 交叉轴拉伸取宽 | ✅ |
| 布局 | Gallery：代码区长行被右缘硬裁切；代码区灰带里再嵌一块编辑器白块；侧栏自动滚动把选中项贴到搜索框下沿；分类头箭头与文字贴在一起；紧凑档侧栏把长条目截成省略号；滚到底时悬浮按钮压住最后一张卡的操作条 | 代码视图开 SoftWrap、底色与编辑器统一；选中项居中滚入；分类头加 Gap；侧栏最小宽 232；底部安全区 96px | ✅ |
| antd 不对齐 | Table：表头内边距不随 `TableSize` 变化（小 / 大档表头与表体错位 8px）；空数据占位靠左且为正文色；带边框线用 colorBorder（antd 为 colorBorderSecondary）；非带边框表头缺 `th::before` 分隔线；排序箭头只有 antd 一半大 | 逐项对齐 | ✅ |
| antd 不对齐 | QRCode：暗色反色（antd 固定白底黑码，反色码部分软件无法识别）、无面板描边 / 圆角、默认 96、码点因非整数缩放发虚 | antd 面板样式、黑白固定、默认 160、按模块整数像素 2× 超采样生成位图 | ✅ |
| antd 不对齐 | Anchor：左侧不是连续轨道而是每项一段深灰短条；非激活标题偏灰；字号 12.6 | 列级 DrawOver 画连续 colorSplit 轨道 + 激活墨条；标题 colorText 14px；链接高 36 / 内边距 16 | ✅ |
| antd 不对齐 | Tree：选中文字主色（antd 6 为 colorText）、胶囊只有文字高、根节点缩进 17px（antd 36） | 按源码修正（台账 11 第 144 行的旧结论作废） | ✅ |
| antd 不对齐 | Steps：自定义图标 14px（antd 24）；出错步连接线位置相反（antd 按下一步状态着色）；等待态数字 / 副标题偏深；紧凑档连接线消失（0.75px） | 逐项修正 | ✅ |
| antd 不对齐 | Slider / RangeSlider 带刻度时轨道上没有刻度圆点，刻度文字 12px 偏深 | 补 `.ant-slider-dot`（8px、激活描边 colorPrimaryBorder）；文字 14px、已激活为正文色 | ✅ |
| antd 不对齐 | 禁用态被 MyGo 50% 自动淡出再洗一层：Combobox / Autocomplete / SelectSearch / SearchInput 按钮 / Toggle；Radio 禁用选中误用白底；Toggle 未选中禁用底为白 | 关闭自动淡出、按 antd 禁用 token 取色 | ✅ |
| antd 不对齐 | SelectMulti 标签 20px / 12px（antd 24 / 14，小档 16 / 12）、箭头与移除图标 65% 灰、触发器比单选高 2px；SelectSearch 占位 65% 灰 | 逐项对齐 | ✅ |
| antd 不对齐 | Card：头部高度随 extra 变化、小号内边距 16（antd 12）、extra 与标题不居中 | min-height 56 / 38、内边距 12、extra 包居中 Row | ✅ |
| antd 不对齐 | Collapse / Collapsible / Accordion：展开的内容区缺 1px 顶边线、圆角 6（antd 8） | 对齐 | ✅ |
| antd 不对齐 | Descriptions：标签无冒号、带边框标签色浅、格线 colorBorder、单元格内边距按 small 档 | colon、colorTextSecondary、colorSplit、16/24 | ✅ |
| antd 不对齐 | Tag 预设色（cyan / gold）用混色近似、偏灰；Rating 星距 4（antd 8）；NumberInput 步进按钮常驻（antd 悬停 / 聚焦才显示）；Pagination 选项间距 / 快跳宽度 / 总数色；Statistic 前后缀 14（antd 24）；Spinner 横向 + 次要色（antd 纵向 + 主色）；Alert 带描述内边距 8/12（antd 12/16）；Upload 移除按钮常驻、圆角 6、缩略图图标灰；Transfer 操作按钮无激活态、面板 176×160、头部样式、空态位置、禁用底；Skeleton 条高 12 / 头像 32 / 宽度规则；Tabs 竖向分隔线偏深；Segmented 容器圆角 8、选中块描边 / 加粗；Timeline 待办节点断线、灰色节点过深；FloatButton 方形带文字为横向胶囊；Switch 禁用把手带阴影；Avatar 强制顶边对齐；Paragraph 复制图标被推到行尾且双重减淡；ContextMenu 触发行不撑满 | 逐项对齐 antd 6.7.2 源码 | ✅ |
| 示例 | ColorPicker 示例硬编码亮色主色；Sidebar 示例高度不足 / 居中不一致；Tabs 卡片示例描述与画面不符；RichText 描述「不同颜色」但无颜色；CodeEditor 紧凑档裁掉末行；Empty「默认形态」实为自定义插画；Accordion 无展开态；Collapse 按钮组贴面板；DropdownDelay / StepsError 描述失实 | 逐项修正示例 | ✅ |

**子代理结论经复核被驳回的项**（避免下一轮重复提出）：暗色选中底 #15325B
（4 个审查组都报「偏亮」）——antd 6.7.2 暗色主题明确把 `colorPrimaryBg` 覆盖为
`colorPrimaryBorder`，本库正确；Radio 内点 6px（antd 6 为 `radioSize − (4+1)×2`）；
Image 圆角（02 / 08 文档记录的设计）；GridGap 默认 12、Space 默认 middle、
SearchInput 主色按钮、Watermark 不旋转、SVGIcon 示例底边对齐（标签成行）均属
有意设计。

**复验抓到并已修正的回归**：Steps 连接线改按下一步取色后缺 process 分支（通向
当前步的线变灰）；Skeleton 百分比宽度用了 `BasisPercent`（Column 内作用于高度、
宽度塌缩）；Card extra 贴顶、分隔线盒多 3px；SelectMulti 触发器偏高 2px、小档
标签字太挤；Transfer 空态未居中；Toggle 未选中禁用底色；Accordion 内容区缺
顶边线。**回退**：DecimalInput 禁用态套 antd 配色的尝试落在原生容器上（通栏灰条），
恢复原生外观。

**登记为已知差异（本轮不改）**：Watermark 不旋转 / 字号 12.6（antd −22°、16px）；
TimeInput 无时钟后缀图标（原生自绘）；TextArea 行高按 1.7rem 偏高；DecimalInput /
TokenField / BackButton 的几何沿用原生；GridView / Scroll / Calendar 示例的
预览区比例；Theme 示例 06 固定亮色；BorderBeam 渐变过渡色。NumberInput 步进
按钮改为悬停 / 聚焦显示后，逐示例基线曾出现一次与悬停态相关的抖动，重生成后连续
两次稳定，后续若再抖动优先排查 Tester 的指针 / 焦点残留。

**验证**：全部 101 页截图重生成后复验通过；受影响的 549 张逐示例基线与 4 张
Gallery 级基线重生成；`gofmt` / `go vet` / `go test ./...` / `internal/check` 全绿。

### 5.9 提示类 API 一行化（2026-12-10，打 tag 前最后一轮）

> 用户反馈：弹提示的 API 太复杂，应该一行弹出（`ant.Notify(c, "这是一个错误")`），
> 不应把可选细节做成必填位置参数逼调用者拼凑。逐构造函数全量排查后，提示家族有
> 3 处违反项目自身公约「可选数据一律走 Option」（对照 `Alert` 的正确形态
> `Alert(c, title, opts...) + AlertDescription`），已统一修正（破坏性变更，
> 赶在 v1.0.0 打 tag 之前）：

| 构造函数 | 旧签名 | 新签名 | 新 Option | 状态 |
| --- | --- | --- | --- | --- |
| `Notify` | `Notify(c, title, description string, opts...)` | `Notify(c, title string, opts...)` | `NotifyDescription(s)` | ✅ |
| `Notification` | `Notification(c, open *bool, title, description string, opts...)` | `Notification(c, open *bool, title string, opts...)` | `NotificationDescription(s)` | ✅ |
| `Confirm` | `Confirm(c, open *bool, title, message string, opts...ModalOption)` | `Confirm(c, open *bool, title string, opts...ModalOption)` | `ConfirmContent(s)`（复用 `modalConfig.content` 字段，`Modal` 不使用） | ✅ |

- 现在三种提示都支持最小一行调用：`ant.Notify(c, "这是一个错误", ant.NotifyType(ant.StatusError))`、
  `ant.Confirm(c, &open, "确定删除？")`、`ant.Notification(c, &app.showNotice, "部署完成")`。
- `Message`（本就只收 text）、`Modal`（body 闭包是内容本体）、`Tooltip` / `Popconfirm`
  （单文案 + 触发器）、`Alert`（已是 Option 形态）无需改动。
- 其余全部构造函数按「状态指针 → 必填数据 → 内容闭收尾，可选数据走 Option」复核一遍：
  `Title(c, s, level)` 的 level 是变体选择符（`ant.H1…H5`，一行即可）、`Rating` / `Meter`
  等与原生位置参数对齐（R1 冻结公约），均判定合规不改。
- 迁移：`Notify(c, a, b, ...)` → `Notify(c, a, ant.NotifyDescription(b), ...)`；
  `Confirm(c, open, t, m, ...)` → `Confirm(c, open, t, ant.ConfirmContent(m), ...)`；
  `Notification(c, open, t, d, ...)` → `Notification(c, open, t, ant.NotificationDescription(d), ...)`。
  已同步：samples、ant 测试与 godoc 示例、`08-migration.md` §反馈表、API 基线
  （`make api-baseline`）。

### 5.10 全量 API 终检：简洁性与可定制性（2026-12-10）

> 用户要求：所有控件 API 全检——对调用者简洁（隐藏细节、一行达到示例效果），
> 同时保留灵活可定制。方法：重新通读 139 个构造函数签名 + 全部数据结构体 +
> 选项清单，按「状态指针 → 必填数据 → 内容闭包收尾；可选数据走 Option；数据
> 结构体字段留空给合理默认」逐项判定。

**已修复（4 处）**：

| 问题 | 修复 | 依据 |
| --- | --- | --- |
| `TransferItem.Key` 必填，否则选中集合 key 冲突 | `Transfer` 入口把留空的 Key 回退为 Label（拷贝，不改调用方切片）；godoc 补充约定说明 | 与 `TreeNode.Key` / `CollapseItem.Key` / `TableColumn.ID` 的既有约定对齐 |
| `AnchorItem.ID` 必填，最简目录也要写 ID | `Anchor` 入口把留空的 ID 回退为 Label | 与 `ContextMenuItem.ID` 的既有约定对齐 |
| `Modal` 面板宽度写死 130 单位，antd `width` 无法表达 | 新增 `ModalWidth(units)`；最大宽度取 `max(width, 160)`，传大宽度不被钳回 | antd Modal width prop；R5 主题单位 |
| `Confirm` 确认按钮恒为主色，删除类确认框无危险色 | 新增 `ConfirmDanger()`（OK 按钮 Danger 变体）；示例（删除项目）与 godoc 同步 | antd Modal.confirm okButtonProps danger；与 `PopconfirmDanger()` 命名一致 |

**复核后判定合规、不改的项**：

- 数据结构体（`TreeNode` / `CascaderNode` / `TableColumn` / `CollapseItem` /
  `ContextMenuItem` / `StepItem` / `TabItem` / `BreadcrumbItem` / `TimelineItem` /
  `DescriptionItem` / `MenuItem` / `UploadFile`）均带字段默认回退 + 便捷构造
  （`Tab` / `Breadcrumb` / `Step`），符合 P4 数据驱动公约。
- 裸 DIP 选项（`TooltipMaxWidthDIP` / `QRCodeSizeDIP` / `TableVirtualHeightDIP` /
  `GridViewMinWidthDIP` / `GridViewHeightDIP` / `AffixTopDIP` / `AffixBottomDIP` /
  `IconSizeDIP`）均有「该量无 SizeKind 档位」的豁免说明，符合 R5。
- `Popconfirm` 的 trigger 为 `func(*ui.Context) ui.Element`（其余 anchor 为
  `func()`）：实现须读取触发器元素的 `Clicked()` 开合气泡，属必要约束，godoc
  已声明差异，保留。
- `Title(c, s, level)` 的 level 是变体选择符（`ant.H1…H5` 一行即可）；`Rating` /
  `Meter` 等位置参数与 MyGo 原生冻结公约对齐；`Result` 的 status 是语义数据。
- `Message` / `Notify` / `Notification` / `Confirm` / `Alert` 经 §5.9 一行化后
  全部满足「一行达到示例效果 + Option 定制」。

**记录**：本轮样例视觉变化（modal 示例新增「宽对话框」按钮、confirm 示例确认
按钮转危险色）影响的 8 张逐示例基线（反馈-02-模态对话框 / 反馈-19-确认对话，
各 4 组亮暗密度）需在基线平台（Windows）重新生成；Linux 端按 manifest 平台
跳过比对，`make baselines` 在 Windows 执行即可。

#### 5.10.1 复查补记（同日）

用户要求复查本轮改动，逐文件审 diff 后发现并修正 2 个问题：

| 问题 | 修正 |
| --- | --- |
| **`ModalWidth` 单位换算缺陷**：实现把参数当成 DIP 直接使用（`width = cfg.width`），而文档与 `DrawerWidth` 的约定是主题单位。结果 `ModalWidth(180)` 实际只有 180px，比默认的 520px 还窄（示例标题却写着「宽对话框」） | 改为 `t.Space(cfg.width)`，与 `DrawerWidth` 同一换算；新增回归测试 `TestModalWidthUsesThemeUnits`（断言 180 单位比默认宽 200px、标题左移 100px；还原旧代码实测该测试失败） |
| **API 基线漏收新符号**：`api/ant.txt` 未收录 `ModalWidth` / `ConfirmDanger`（`api-check` 只拦破坏性变更，新增漏收不会报错） | 重新 `make api-baseline`，并逐符号确认 5 个新导出（`ModalWidth` / `ConfirmDanger` / `ConfirmContent` / `NotifyDescription` / `NotificationDescription`）均已收录 |

另补 `TestConfirmContentAndDanger`（正文渲染 + 默认确定按钮为主色 + `ConfirmDanger` 后为危险色），
此前这两个选项只有 samples 在用、没有专门断言。

### 5.11 可选参数一律降为 Option（2026-12-10，打 tag 前）

> 用户要求：把可选的参数弄成 Option，未指定就用默认值，让调用者觉得简单；
> 特殊与定制需求通过 Option 表达。判定标准：**调用者不传也有合理默认值的参数，
> 不应做成必填位置参数**。逐个复核 131 个控件构造函数后改造 7 个（破坏性变更，
> 赶在 v1.0.0 打 tag 之前）：

| 构造函数 | 旧签名 | 新签名 | 默认值 | 定制选项 |
| --- | --- | --- | --- | --- |
| `Slider` | `Slider(c, value, lo, hi, opts...)` | `Slider(c, value, opts...)` | 区间 0–100（antd min / max 默认值） | `NumberRange(lo, hi)`（共享选项，原已存在） |
| `Rating` | `Rating(c, value, max, opts...)` | `Rating(c, value, opts...)` | 满分 5（antd count 默认值） | `RatingMax(n)` |
| `Collapsible` | `Collapsible(c, label, open, fn)` | `Collapsible(c, label, fn, opts...)` | 展开状态由控件自己保存，初始收起 | `CollapsibleDefaultOpen()` / `CollapsibleOpen(*bool)`（受控） |
| `AccordionItem` | `AccordionItem(c, title, open, fn)` | `AccordionItem(c, title, fn, opts...)` | 同上，各项独立 | 同 `Collapsible` |
| `SidebarSection` | `SidebarSection(c, title, open *bool, fn)`（`nil` 表示不可折叠） | `SidebarSection(c, title, fn, opts...)` | 不可折叠的分组标题（原 `nil` 的含义） | `SidebarSectionCollapsible()`（可折叠，状态由控件保存）/ `SidebarSectionOpen(*bool)`（受控） |
| `Split` / `SplitVertical` | `(c, size *float32, first, second)` | `(c, first, second, opts...)` | 分隔条位置由控件自己保存（初始左栏 50 主题单位 = 标准密度 200 DIP / 上栏 25 主题单位 = 100 DIP） | `SplitSizeDIP(*float32)`（初名 `SplitSize`，§5.15 按 R5 补 `DIP` 后缀） |
| `SplitPercent` / `SplitVerticalPercent` | `(c, p *float32, first, second)` | `(c, first, second, opts...)` | 分隔条位置由控件自己保存（初始 50%） | `SplitRatio(*float32)` |

依据与判定：

- 改造前 `Slider` 的全部 9 处调用都要重复写区间（多为 `0, 100`），`Rating` 的 5 处都要写 `5`；
  折叠类与分隔面板则要求调用方先声明一个状态字段再传指针——这些都是「为了达到示例
  效果而做的拼凑」。形态向 `Collapse` 看齐（不传 `CollapseActiveKeys` 时展开状态由
  库内保存，需要时再受控）。
- **顺带修复 `NumberStep` 对 `Slider` 不生效**：godoc 此前声明「Slider 的步长固定连续，
  不读取本选项」，而 Gallery 的「固定步长」示例却传了 `ant.NumberStep(10)` 并声称
  「按 step 吸附」——典型的「传了被静默忽略」。框架提供了公开的 `Element.Step(n)`
  （输入阶段吸附，回调读到的是吸附后的值），现已在 Slider 中接上，示例所述成立。
- `AccordionItem` 与 `Collapsible` 共用 `CollapsibleOption`：`AccordionItem` 不在
  `Accordion` 内时本就退化为 `Collapsible`，共用选项比再加一组同义选项更简单；
  这是 R1（选项带控件前缀）的一处有意例外。
- 分隔面板非受控时外包一层同向容器来承载库内状态（框架要求位置指针非 nil，且只有
  `ui.Local(元素, key, 初始值)` 一种跨帧状态机制）。受控时仍直接返回分隔面板本身。
  100 个 Gallery 页面改造前后的像素对比：Split / Slider / Rating / Layout 页完全一致，
  多出的容器没有改变任何布局。

**复核后不改的项**（可选参数降为 Option 会让调用更啰嗦，或本就是调用方的状态）：

- `Title(c, s, level)`、`Result(c, status, title)`：级别 / 状态是用哪个控件的「变体
  选择符」，且默认值并非主流用法（36 处 `Title` 调用中只有 2 处用 H1），改为 Option
  后每处都要多包一层，调用者并没有更简单。
- `Modal` / `Drawer` / `Confirm` / `Notification` / `Popover` / `Tour` / `FindBar` 的
  `open`、`Checkbox` / `Switch` / `Select` 等的值指针：必须由调用方读写（按钮打开
  对话框、读取选中值），属于调用方的状态。
- `List` / `GridView` 的 state：MyGo 原生同名同参的转发，保持零改动迁移。

新增回归测试：`TestSliderDefaultsAndOptions`、`TestRatingDefaultMax`、
`TestCollapsibleOwnState`、`TestAccordionItemsOwnState`、`TestSidebarSectionCollapsible`、
`TestSplitterKeepsOwnState`（覆盖默认值、库内状态跨帧保存、受控绑定与各项状态互不干扰）。
受影响的逐示例基线（Slider / Rating / Collapsible / Accordion / Sidebar / Split 系列）
需在基线平台（Windows）重新生成。

### 5.12 全量 API 复审：共享选项逐格对账（2026-12-10，打 tag 前）

**方法**（不凭印象，全部可复现）：

1. 导出全部 139 个构造函数与 308 个选项的签名，逐个核对位置参数个数、顺序
   （状态指针 → 必填数据 → 内容闭包）与「可选数据是否已降为 Option」。
2. 脚本扫描全部配置结构体，查找「有选项写入、渲染从不读取」的死字段：0 个。
3. 适用矩阵（`option_matrix_test.go`）的 41 行 × 9 列逐格与实现、godoc 对账，
   共更正 19 个 ✗ 格（AriaLabel ×10、AllowClear ×5、Invalid ×3、Placeholder ×1）。
4. README / 设计文档 / 快速上手中的 `ant.X(...)` 调用逐个比对参数个数：无过期签名。
5. 全部构造函数与选项在 Gallery 中的覆盖：139 / 139、308 / 308。
6. 100 个 Gallery 页面改动前后像素对比：除有意新增 / 修改的示例外逐页一致。

**发现并修复**（共同特征：选项传了被静默忽略，调用者需要记住「哪个选项对哪个
控件无效」——正是「让调用者拼凑」）：

| 类别 | 控件 | 处理 |
| --- | --- | --- |
| `AriaLabel` 被忽略 | Link、Checkbox、CheckboxState、CheckboxGroup、Radio、Segmented、Toggle、ToggleGroup | 接上朗读名 |
| `AriaLabel` 声明可用但实现漏接 | ColorPanel | 补接（矩阵测试逐格验证时发现） |
| `AllowClear` 被忽略 | SelectSearch、Combobox、Autocomplete、TextInputBuffer、TextAreaBuffer | 悬停出清除按钮；可键入下拉的触发器外框统一为 Select 同款结构 |
| `Placeholder` 被忽略 | TokenField | 补接（显示在标签后的输入位） |
| `Invalid` / `Warning` 被忽略 | DateInput、TimeInput、DateRangePicker | 语义色静态描边 |
| 必须成对传的选项 | `TablePageSize` 不配 `TableCurrent` 时静默不分页 | 单独传入即分页，页码库内保存 |
| 冗余且易踩空的选项 | `StepsError(i)` 仅当 i 为当前步时生效 | 移除，统一为 `StepsStatus` + `StepItem.Status` |
| 缺可定制项 | Tag 只支持 7 个预设色 | 新增 `TagColor(ui.Color)` |
| godoc 未声明生效范围 | Mentions、PasswordInput、CheckboxState、CheckboxGroup、Radio、Calendar、EditableText | 补齐 |
| Gallery 从未展示 | `timelinepending` / `stepperrange` 两个片段写了但未注册 | 清理重复片段，相关示例改写 |

新增回归测试（`ant/api_audit_test.go`）：`TestTablePageSizeAlonePaginates`、
`TestTypingDropdownsAllowClear`、`TestBufferInputsAllowClear`、
`TestDateInputsInvalidBorder`、`TestTagColorCustomFill`、`TestTokenFieldPlaceholder`。

**复核后不改的项**：

- `Popconfirm(c, message, trigger func(*ui.Context) ui.Element)` 与 `Tooltip` / `Popover`
  的 `anchor func()` 形态不同：实现需要读取触发器自身的 `Clicked()`，而框架的容器
  元素不会感知子元素的点击（已实测），`func()` 形态无法开合气泡；godoc 已写明原因。
- `RemoteImage` / `RichTextEditor` 的结构体选项（`RemoteImageOptions`）：MyGo 原生
  同名同参的转发，按「原生同名控件用原生签名」的冻结公约保留。
- `DecimalInput` 的 Size / Placeholder / Invalid、日期类的 Placeholder / AllowClear、
  Calendar 的 Size：原生 `ui.DecimalInput` / `ui.DateInput` 没有对应入口（日期框的
  文字由原生按日期格式绘制），保持 godoc 与矩阵的「不生效」声明。
- `Notify`（顶部自动消失）与 `Notification`（右上角、受控关闭）并存：分别对应
  「命令式一行提示」与「受控常驻卡片」两种调用形态，位置与生命周期都不同，
  合并会让其中一个场景变复杂；godoc 互相指明了分工。

**仍待基线平台处理**：新增的「日期校验态」等示例的逐示例截图基线需在 Windows
基线平台 `make baselines` 生成（Linux 按 manifest 跳过比对）。

### 5.13 第七轮：API 易用性逐控件复审（2026-12-10，打 tag 前）

**方法**（全部可复现）：

1. `go doc -all ./ant` 导出全部 **142 个构造函数**（补上此前脚本漏掉的 3 个泛型
   构造函数 `Radio` / `SelectOf` / `TableOf`）与 **281 个选项函数**，按 Option 类型
   分组逐条核对签名与 godoc。
2. 每个控件按五个维度过一遍：位置参数是否 ≤3 且符合「状态指针 → 必填数据 →
   内容闭包」、可选数据是否已降为 Option、同族控件签名是否一致、默认值是否符合
   antd、选项名是否为 `<控件><属性>`。
3. 反查上一轮 19 处「补齐」是否真的落地（`grep` 调用点 + 全量测试 + 矩阵逐格）。
4. 100 个 Gallery 页面改动前后像素对比，确认只有有意修改的示例发生变化。

**发现并修复**（共同特征仍是「调用方要为常规效果多做一步」）：

| 问题 | 控件 | 处理 |
| --- | --- | --- |
| 标题不能设置文本属性（复制 / 省略 / 语义色），而 Paragraph 可以 | Title | 接受 `...TypographyOption`，与 Paragraph 共用同一构建函数 |
| 气泡没有标题位，调用方要在内容里手写加粗标题 + 分隔线 | Popover | 新增 `PopoverTitle(s)`（600 字重 + 1px 分隔线） |
| 预设色标签要两步拼装：`TagColor(PresetColor(t, PresetPurple))` | Tag | 新增 `TagPreset(Preset)`，一行取色板预设色（`TagColor` 继续用于任意色值） |
| 红点不能换色（「在线」只能显示危险色） | BadgeDot | 接受 `...BadgeOption`，`BadgeColor` 生效 |
| 同一个概念两种签名：`TablePageSize(int)` 自管，`PaginationPageSize(*int)` 要调用方持有状态 | Pagination | 改为 `PaginationPageSize(int)`（初值，之后控件自管），与 `TablePageSize` 一致 |
| `id` 必填且不回流，与 `AnchorItem.ID` / `TransferItem.Key` / `TreeNode.Key` 的约定不一致 | SidebarItem | `id` 留空回退 `label` |

**复核后不改**：

- `Popover(c, anchor, open, body)` 的参数顺序：`AGENTS.md` 的参数规则明确把
  「内容闭包」保留在位置参数末尾，`Popover` 是其中列出的既有形态；改动收益小于
  迁移成本。
- `Accordion` 仍只有一种外观：antd 的 `ghost` / 无边框由 `Collapse` 的选项覆盖，
  不为闭包形态重复加一套选项。
- `Loading` 仍只对 Button / Switch 生效：原生 Select / 输入类没有加载指示入口，
  godoc 与适用矩阵继续声明「不生效」。
- `TagPreset` 覆盖 7 组色板（蓝 / 红 / 绿 / 金 / 紫 / 幻蓝 / 青）；antd 其余预设
  （orange / lime / volcano）不在本库色板内，需要时用 `TagColor` 给色值。
- `BadgeDot` 不并入 `Badge`：合并要引入 `BadgeAsDot` 变体并破坏现有调用（4 处示例 +
  外部代码），改为让它接受 `BadgeOption`（`BadgeColor` 生效）即可覆盖「状态点」用法。
- `Masonry` / `Watermark` / `Toolbar` / `Fieldset` 不加选项：薄封装，现有参数已够用。

**新增回归测试**（`ant/api_audit_test.go`）：`TestPaginationPageSizeOwnState`、
`TestTitleTypographyOptions`、`TestPopoverTitle`、`TestTagPresetFill`、
`TestBadgeDotColor`、`TestSidebarItemIDFallback`；同时把
`TestTypingDropdownsAllowClear` 扩为多帧检查（可键入控件的输入缓冲可能把清除后的
值写回），`TestDateInputsInvalidBorder` 补上 `Warning` 的警告色断言。

### 5.14 第八轮：回归复查与状态键审计（2026-12-11，打 tag 前）

**方法**：

1. 机械扫描 Gallery 与 `ant/` 中全部 347 个 `ui.Local` 状态键，查重复键。
2. 扫描所有 Option 应用循环，确认 nil 防护完整（4 处遍历「候选项字符串」的非
   Option 循环为误报）。
3. 用探针实测「同页两个自管状态控件」是否串台（Collapsible / Accordion / Table）。
4. 统计 16 个 Example 函数的输出断言情况。
5. 扫描 README / 设计文档中文稿片段里的 `ant.X(...)` 调用。

**发现并修复**：

- 上一轮（§5.13）重命名步骤条示例时，`StepsStatusDemo` 与 `StepsItemStatusDemo`
  两个独立示例都用了 `ant.sample.nav.stepserr` 作为当前步状态键——点击一个会同步
  改动另一个。已分别改为 `ant.sample.nav.stepsstatus` /
  `ant.sample.nav.stepsitemstatus`。全仓库其余 346 个状态键无重复。
- 新增 `TestUncontrolledStateIsolation`：同页两个 Collapsible / Accordion 各自开合，
  验证库内自管状态按宿主元素隔离（探针实测 Table 分页同样隔离）。

**复核后不改**：

- 16 个 `Example*` 函数无 `// Output:` 注释：UI 控件绘制到画布、没有 stdout，
  这些 Example 用于编译校验与 godoc 展示，`go test` 执行它们验证不 panic 即可。
- 文档稿中出现的 `ant.Xxx`（如迁移对照表的旧 API 名、已删除符号）是刻意记录的
  历史，不是过期签名；现行 API 的文档片段参数个数全部匹配。

### 5.15 打 tag 前最终摸查（2026-12-11）

**方法**：机械扫描 + 人工复核，全部可复现。

1. AST 解析 `ant/` 全部导出符号与签名，按 R1–R9 逐条跑规则检查（选项前缀 /
   位置参数个数 / 单 bool 开关 / 裸 DIP 后缀 / 回调签名）。
2. 对 antd 6.7.2 的 Input / Select / InputNumber / DatePicker 源码逐个核对
   `allowClear` 的显示条件（`genAllowClearStyle` 与 Select 样式的
   `&:hover, &:focus-within` + `@media(hover:none)`）。
3. 用官方色板算法（`@ant-design/colors@7.2.1` 的 `generate`）重算 7 组预设色，
   与 `ant/palette.go` 逐值对照。
4. 390×844（iPhone 视口）逐页渲染 Gallery 全部 101 页，检测示例卡片内容是否被
   右缘裁切（卡片右内缘 6px 内出现内容、左内缘同行为底色）。
5. `GOOS=js GOARCH=wasm` 交叉编译 Gallery 验证构建（31.5 MB 未压缩，gzip 后
   与文档口径一致）。
6. MyGo v0.11.1 源码级核对触屏路径：`TouchGesture`（移动即 pan，不点击）、
   web 后端 `Preferences().NoHover = matchMedia("(hover: none)")`。

| 类别 | 发现 | 处理 | 状态 |
| --- | --- | --- | --- |
| 触屏可达性 | `AllowClear` 的清除按钮被悬停门控：手机（MyGo 在触屏上不产生悬停态）上永远不出现；键盘 Tab 聚焦时也不显示 | 输入类（TextInput / TextArea / NumberInput / 两个缓冲输入）改为有值即显示（antd `genAllowClearStyle` 本就无悬停门控）；选择类（Select / SelectMulti / SelectSearch / Combobox / Autocomplete / Cascader / TreeSelect）改为「悬停 ∨ 持有焦点 ∨ 设备不能悬停」三条件之一（对齐 antd Select 样式的 `&:hover, &:focus-within` + `@media(hover:none)`），新增 `selectClearVisible`；`ant/allowclear_test.go` 三个回归测试（输入类恒显 + 触屏可见 + 键盘焦点可见） | ✅ |
| R5 漏网 | `SplitSize(*float32)` 的单位是裸 DIP，违反「裸 DIP 须带 DIP 后缀」（与 AffixTopDIP / IconSizeDIP 同类）；初始值也以 DIP 硬编码，紧凑密度下偏大 | 改名 `SplitSizeDIP`，同步示例 / 测试 / 迁移表 / CHANGELOG；初始值改用主题单位（50 / 25 单位：标准密度 200 / 100 DIP，紧凑 150 / 75 DIP） | ✅ |
| 色板缺失 | `TagMagenta` 用「预设紫 + 危险色」混色近似洋红（此前台账 11 已记录该近似）；`ButtonColorKind` 缺 antd 6.7.2 Button color 枚举中的 `magenta` | `palette.go` 新增官方洋红色板（`generate("#EB2F96")` 亮暗两套；已先用官方算法逐值验证既有 blue / gold / cyan 色板，再以同法生成洋红）；`PresetMagenta` 常量、`ColorMagenta` 按钮色、`TagMagenta` 改走官方色板；预设色示例补「洋红」色块 | ✅ |
| wasm 手机端 | 390px 宽下 9/101 页首屏有内容被卡片右缘裁切（Transfer 双栏、宽表格、Flex 按钮行等固有宽度超出屏宽），手机上无法看到完整内容；此前「wasm 窄屏适配」只做了导航布局 | 窄屏（<768px）时示例预览套 `ui.ScrollBoth`（antd 文档 demo 预览区同为 overflow: auto）：宿主 `MinWidth` 取预览视口宽防压窄（表格等靠 Grow 分配宽度的示例布局不变，实测表头间距不缩），超出部分横向滚动；预览滚动位置按「页名 \| 序号」保存在 Gallery 上（同页同名示例的 ScrollState 句柄冲突已避开）；`TestNarrowPreviewScrolls`（横向拖动滚预览、竖向拖动仍滚页面）与 `TestNarrowPreviewKeepsFullWidth`（表格不被压窄）固化行为 | ✅ |
| wasm 深链 | 总览页卡片点击进入控件页不更新 URL hash（wasm 分享出去的链接落在总览而非该控件页） | `overviewCard` 点击时同步 `writeHashPage`（与侧栏导航项一致，桌面为 no-op） | ✅ |
| godoc 示例守卫 | `Example*` 的输出断言此前靠人工保证（§5.14 第 4 条只是统计） | 新增 `TestGodocExamplesRun`：解析 example_test.go，断言每个 Example 的函数体内带 `// Output:` 注释（go/doc 识别的正是体内末尾位置），防止新示例退化为无断言的空壳 | ✅ |
| 文档符号校验 | 机械扫描 30 个 Markdown 中全部 `ant.Xxx` 引用（存在性 + 参数个数） | 命中项均为刻意的旧名历史记录（迁移对照表、冻结前提案稿 12 / 13、台账引用 Gallery 旧用法作反例、CHANGELOG 的「已更正」记录）；现行 API 的文档片段无过期签名 | ✅ |
| 基线核对 | 本轮改动前遗留的 21 个失配基线逐张人工比对（并排 2× 放大图） | 均为此前几轮 API 改动的预期变化（模态宽度 / 确认危险色 / 标题文本选项 / 气泡标题 / 标签预设色 / 分隔面板改造 / 侧栏图标回退 / Markdown 语法 / 自动补全 / 多选 / 徽标色 / 图片预览 / 级联选择 / 输入校验态），加上本轮洋红色板与 AllowClear 显示条件的视觉变化；全部重生成后连续两次全量通过 | ✅ |
| 时序噪声 | `输入框-20-日期校验态` 的 dark-compact 组合曾出现单像素抖动（#272738 vs #272727），复现 6 次中 0 次 | 视为一次性渲染噪声（本机偶发，非代码路径）；重生成后全量两跑无复发。若 CI 再现，优先排查 Tester 的指针 / 焦点残留（台账 §5.8 已有同类记录） | ✅（观察） |

**复核后不改**：

- 基线文件名按「分组-序号-标题」命名，`输入框` 分组新增「日期校验态」等示例后，
  序号后移产生的是新命名的基线文件（git 状态与磁盘完全对账：152 个新文件、
  0 个丢失 / 0 个悬空），当时认为不需要清理；**v1.0.1 复核更正**：旧的 37 个标题 × 4
  组合共 148 张文件其实仍留在目录里（只是不再被引用），已在 v1.0.1 删除，见 CHANGELOG。
- `08-migration.md` 中的 `ant.Home` 是概念性示意（「首页」面包屑），非导出符号。
