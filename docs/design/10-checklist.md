# 10 · 控件改造清单（Checklist）

> 两个清单：**① MyGo 原生控件**（换肤/包装改造）、**② antd 有而 MyGo 没有的缺口控件**（自建）。
> 完成改造的打勾（`[x]`）。打勾标准：有实现 + 单元测试 + `samples/` 示例 + 截图基线（或属于 🧱 无需包装的底座/布局原语，已作出结论）。
>
> 核对基线：MyGo **v1.0.0-beta.19**（v2 主线 `go.mod` 锁定）、本库 v2 主线，核对日期 2026-12-17（MyGo v1.0 新增控件见 §1.6；MyGo 基线于 2026-12-30 升级，见 [15](15-v2-migration.md) §3.6）。
> 详细说明见 [02 映射表 §九](02-widget-mapping.md) 与 [03 缺口控件](03-gap-widgets.md)。

## 一、MyGo 原生控件清单（换肤/包装改造）

### 1.1 通用与基础

- [x] `ui.Button` → `ant.Button`（五型 × danger × 三档尺寸 × Loading/Block）
- [x] `ui.PrimaryButton` → `ant.Button(label, ant.Primary())`
- [x] `ui.Text` / `ui.Textf` → `ant.Title` / `Paragraph` / `Code` / `TextMuted`
- [x] `ui.RichText` → `ant.RichText`
- [x] `ui.Icon` → `ant.Icon`（44 个 antd 图标）/ `ant.SVGIcon`（预解析 `*ui.SVG`）
- [x] `ui.Link` → `ant.Link`
- [x] `ui.Divider` → `ant.Divider` / `ant.VerticalDivider`（虚线 / 点线用 `ant.DividerDashed()` / `ant.DividerDotted()`）
- [x] `ui.Row` / `ui.Column` / `ui.Grid` / `ui.Box` / `ui.Spacer` → `ant.Space` / `Flex` / `Grid`
- [x] `ui.Scroll` / `ui.ScrollBoth` / `ui.ScrollHorizontal` → `ant.Scroll` / `ScrollBoth` / `ScrollHorizontal`
- [x] `ui.Split` / `ui.SplitPercent` / `ui.SplitVertical` / `ui.SplitVerticalPercent` → `ant.Split*` 系列
- [x] `ui.Toolbar` → `ant.Toolbar`
- [x] `ui.Breadcrumbs` → `ant.Breadcrumbs([]BreadcrumbItem, opts...)`（纯文字项 `ant.Breadcrumb`）
- [x] `ui.MenuButton` / `ui.PopoverMenuButton` → `ant.Dropdown` / `ant.DropdownButtonStyle`
- [x] `ui.SplitButton` / `ui.PrimarySplitButton` → `ant.Dropdown(label, items, ant.DropdownButtonStyle(ant.Primary()))`
- [x] `ui.BackButton` / `ui.ForwardButton` → `ant.BackButton` / `ForwardButton`
- [x] `ui.AlertDialog` → `ant.Modal` / `ant.Confirm`
- [x] `ui.FindBar` → `ant.FindBar`
- [x] `ui.Modal` → `ant.Modal`（头/体/脚 antd 内边距 + 打开缩放淡入动效）
- [x] `ui.Popover` → `ant.Popover`
- [x] `ui.Toggle` / `ui.ToggleGroup` → `ant.Toggle` / `ToggleGroup`（`ToggleBase` 直接用 `ui.ToggleBase`）
- [x] `ui.Spinner` → `ant.Spinner`
- [x] `ui.Overlay` / `ui.Themed` — 🧱 渲染/主题底座，无需包装

### 1.2 数据录入

- [x] `ui.TextInput` / `ui.TextArea` → `ant.TextInput` / `TextArea`
- [x] `ui.TextInputBuffer` / `ui.TextAreaBuffer` → `ant.TextInputBuffer` / `TextAreaBuffer`
- [x] `ui.NumberInput` → `ant.NumberInput`
- [x] `ui.DecimalInput` → `ant.DecimalInput`
- [x] `ui.SearchField` → 不包装（与 `ant.SearchInput` 重复，1.0 定稿删除）
- [x] `ui.Select` → `ant.Select`（`ui.SelectBase` 自绘）
- [x] `ui.Combobox` → `ant.Combobox`（`ui.ComboboxBase` 自绘）
- [x] `ui.Autocomplete` → `ant.Autocomplete`
- [x] `ui.Checkbox` → `ant.Checkbox`
- [x] `ui.CheckboxGroup` → `ant.CheckboxGroup`
- [x] `ui.CheckboxState` → `ant.CheckboxState`
- [x] `ui.RadioGroup` → `ant.RadioGroup` / `ant.Radio[T]`
- [x] `ui.Switch` → `ant.Switch` / `SwitchWithLabel`（自绘 44×22）
- [x] `ui.Slider` → `ant.Slider`
- [x] `ui.StepSlider` → `ant.Slider(v, ant.NumberRange(lo, hi), ant.NumberStep(n), ant.SliderMarks(…))`（区间默认 0–100，由 NumberRange / NumberStep / SliderMarks 组合）
- [x] `ui.RangeSlider` → `ant.RangeSlider`
- [x] `ui.Stepper` → 不包装（与 `ant.NumberInput` 重复，1.0 定稿删除）
- [x] `ui.Rating` → `ant.Rating`
- [x] `ui.ColorWell` / `ui.ColorPicker` → `ant.ColorPicker` / `ColorPanel`
- [x] `ui.Calendar` → `ant.Calendar`
- [x] `ui.DateInput` → `ant.DateInput`
- [x] `ui.TimeInput` → `ant.TimeInput`
- [x] `ui.Form` / `ui.Field` / `ui.Fieldset` → `ant.Form` / `FormItem` / `ant.Fieldset`
- [x] `ui.TokenField` → `ant.TokenField`
- [x] `ui.EditableText` → `ant.EditableText`
- [x] `ui.Segmented` → `ant.Segmented`
- [x] `ui.Tabs` → `ant.Tabs`（自绘 antd 下划线页签）

### 1.3 数据展示与导航

- [x] `ui.Table` → `ant.Table`（自绘 antd 表格，数值列按数值排序）
- [x] `ui.List` → `ant.List`
- [x] `ui.Tree` / `ui.TreeItem` → `ant.Tree`
- [x] `ui.GridView` → `ant.GridView`
- [x] `ui.Avatar` → `ant.Avatar(name, opts...)`
- [x] `ui.Badge` → `ant.Badge` / `BadgeDot`（计数骑角为自建）
- [x] `ui.Progress` → `ant.Progress` + `ProgressCircle`
- [x] `ui.Meter` → `ant.Meter`
- [x] `ui.Image` → `ant.Image`
- [x] `ui.Video` → `ant.Video`
- [x] `ui.WebView` → `ant.WebView`
- [x] `ui.NativeView` → `ant.NativeView`
- [x] `ui.Sidebar` / `ui.SidebarItem` / `ui.SidebarSection` → `ant.Sidebar` 系列
- [x] `ui.Accordion` / `ui.AccordionItem` → `ant.Accordion` 系列
- [x] `ui.Collapsible` → `ant.Collapsible`

### 1.4 Base 底座（🧱 无外观，按设计直接使用 `ui.*Base`，不重复包装）

- [x] `CheckboxBase` / `CheckboxStateBase` / `SwitchBase` / `SliderBase` / `SegmentedBase` / `TabsBase` / `TreeBase` / `ButtonBase` / `TextInputBase` / `TextAreaBase` / `TextInputBufferBase` / `TextAreaBufferBase` / `ComboboxBase` / `AccordionBase` / `CollapsibleBase` / `SelectBase` / `SelectBaseOpen` / `MenuBase` / `ContextMenuBase` / `PopoverBase` / `TooltipBase` / `DialogBase` / `ToastBase` / `ToastViewportBase` — 已在自绘实现中直接使用（如 Button/Pagination/Select/Combobox/Drawer/Tooltip）

### 1.5 MyGo UI 子包适配

- [x] `ui/markdown` → `ant.Markdown`
- [x] `ui/editor` → `ant.CodeEditor` / `ant.DiffView`（Gallery 代码视图已使用）
- [x] `ui/chart` → `ant.ChartPlot`
- [x] `ui/richtext` → `ant.RichTextEditor`
- [x] `ui/netimage` → `ant.RemoteImage`
- [x] `ui/video` → `ant.OpenVideo`（配合 `ant.Video`）

### 1.6 MyGo v1.0 新增控件（2026-12-17 复核补齐）

- [x] `ui.DateRangeInput` → `ant.DateRangeInput`（单框 + 双月范围日历，选项同 DateInput）
- [x] `ui.RangeCalendar` → `ant.RangeCalendar`（`RangeCalendarMonths` / `RangeCalendarOnChoose`）
- [x] `ui.OneTimeCodeInput` → `ant.OneTimeCodeInput`（位数 / 分组 / 字母数字 / 掩码 / 自定义字符 / 完成与提交回调）
- [x] `ui.ShortcutRecorder` → `ant.ShortcutRecorder`（占位 / 无障碍名 / 校验 / 录制状态回调）
- [x] `ui.PreviewCard` → `ant.PreviewCard`（受控开关 / 延迟 / 关闭延迟 / 方位）
- [x] `ui.MultiSelect` → `ant.SelectMulti`（多选标签形态；原生常开勾选列表的行为由 `SelectMulti` 覆盖）
- [x] `ui.ScrollView` → `ant.Scroll` / `ScrollBoth` / `ScrollHorizontal`
- [x] `ui.ProgressBar` → `ant.Progress`
- [x] `ui.ToolbarOverflow` → 在 `ant.Toolbar` 闭包内直接调用 `ui.ToolbarOverflow`（`ui.Toolbar` 自动收纳溢出项）
- [x] `ui.Spans` → `ant.RichText` 内部复用 `ui.Spans`
- [x] `ui.TabPanels` / `ui.Themed` / `ui.ZStack` → `ant.Tabs`（内容面板由调用方按 selected 切换，godoc 说明）/ `ant.Apply`、`Sub` / 布局直接用 `ui` 原语

## 二、antd 有而 MyGo 没有的控件清单（缺口控件自建）

### 2.1 通用与数据展示

- [x] **Alert** 提示条（四级别 + 描述 + 可关闭）
- [x] **Card** 卡片（头部 extra / 底部 actions）
- [x] **Tag** 标签（7 色系 + 可关闭）
- [x] **Badge** 计数/红点（右上角骑角，原生 `ui.Badge` 只是文本胶囊）
- [x] **Empty** 空状态
- [x] **Result** 结果页（四态）
- [x] **Skeleton** 骨架屏
- [x] **Statistic** 统计数值（趋势色）
- [x] **Descriptions** 描述列表
- [x] **Timeline** 时间轴（节点色）
- [x] **Collapse** 折叠面板（含手风琴）
- [x] **QRCode** 二维码（码色随主题）
- [x] **Carousel** 走马灯
- [x] **Image 预览**（点击放大模态）
- [x] **Progress 环形**（`ant.ProgressCircle`，状态色）
- [x] **Masonry** 瀑布流
- [x] **BorderBeam** 边框流光

### 2.2 导航

- [x] **Pagination** 分页器（窗口折叠 + 翻页箭头）
- [x] **Steps** 步骤条（三态）
- [x] **Anchor** 锚点目录
- [x] **Tour** 引导（简化版步骤卡片）
- [x] **FloatButton** 悬浮按钮

### 2.3 数据录入

- [x] **Cascader** 级联选择
- [x] **TreeSelect** 树形下拉
- [x] **Transfer** 穿梭框
- [x] **Upload** 上传（拖放区 + 文件列表）
- [x] **Mentions** 提及（@ 触发候选）
- [x] **Popconfirm** 气泡确认

### 2.4 反馈

- [x] **Tooltip** 文字提示（反色气泡）
- [x] **Modal.confirm** → `ant.Confirm`
- [x] **Message** 轻提示（toast viewport）
- [x] **Notification** 通知（右上角独立浮层）
- [x] **Watermark** 水印
- [x] **Spin** 容器加载（`ui.Spinner` → `ant.Spinner` + 提示文字）
- [x] **Drawer** 抽屉（打开滑入动效）

## 三、明确不移植（保持 ☐，不纳入完成统计）

- [ ] **App / ConfigProvider / Util** — 纯 Web 概念，桌面原生 UI 无对应物（AGENTS.md §6 禁止伪造）
- [ ] **Pro 组件**（ProTable / ProForm 等）— 超出 v0.x 范围（docs/06 §10）
- [ ] **`ui/mobile`** — 移动端专用控件（BottomBar/Sheet/PageView 等），桌面库不包装；规划由独立包 `ant-mobile` 按 antd-mobile 规范封装，见 [16 移动端](16-mobile.md)
- [ ] **`ui/shader`** — GPU 着色器绘制能力，非控件
- [ ] **系统亮暗自动跟随** — MyGo `ui` 未暴露系统外观 API（ADR 0002 上游限制）

## 统计

| 清单 | 总数 | 已完成 | 完成率 |
| --- | --- | --- | --- |
| MyGo 原生控件（根包 111 个构造函数 = 89 个换肤/包装 + 22 个 Base 底座结论） | 111 | 111 | **100%** |
| MyGo UI 子包适配（markdown / editor / chart / richtext / netimage / video） | 6 包 7 入口 | 6 包 7 入口 | **100%** |
| antd 缺口控件 | 35 | 35 | **100%** |

> 勾选规则重申：`[x]` = 改造完成（实现 + 单测 + 示例 + 基线，或 🧱 已决策不包装/直接使用）；`[ ]` = 待办或不移植。
> 新增控件时：先在本清单加行 `[ ]`，完成改造后改 `[x]`，并同步 [02 §九](02-widget-mapping.md) / [03](03-gap-widgets.md)。
