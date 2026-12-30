# 02 · MyGo 原生控件 → Ant Design 皮肤映射

> 对应需求 3：把 MyGo 自带控件加上 Ant Design 设计。
>
> **核对基线**：MyGo **v1.0.0-beta.19**（`go.mod` 锁定，v2 主线）、Go 1.27.3（固定下限），核对日期 2026-12-17（MyGo 基线于 2026-12-30 升级，见 [15](15-v2-migration.md) §3.6）；MyGo v1.0 新增控件见下表「v1.0 复核」标记。
> 本表只把 `package ui` **实际存在的导出名**作为映射来源；早期草案里写错的 `ui.Dialog`、`ui.Input`、`ui.Tooltip`、`ui.Chart` 等名字已全部修正（见 §八 勘误表）。
>
> **命名规则（1.0 起修订）**：MyGo 与 antd 有同类型控件时，**以 MyGo 原生命名为准，且只保留一个入口**（`TextInput`、`Breadcrumbs`、`Rating`、`Spinner`、`DateInput` / `TimeInput`、`Autocomplete`、`Split*`、`Link`、`CheckboxState`、`Fieldset`；0.x 曾以 antd 命名为准，1.0 定稿时统一改回，决策与逐控件依据见 `13-api-audit-mygo-alignment.md`，迁移表见 `08-migration.md` §6）。无原生对应、仅 antd 有的控件沿用 antd 命名（`Avatar`、`NumberInput`、`Progress`、`RangeSlider`…）。不提供兼容别名（见 §9.1）。
> **入口**：使用者只需 `import "…/mygo-antdesign/ant"` —— 控件、主题、缺口控件与图标都在这一个包里；下表的 `ant.X` 均可直接使用。**全量清单以 §九 覆盖审计为准**，§一~§八 为历史条目，若有冲突以 §九 为准。

## 映射图例

- **换肤方式**
  - `链式` — v0.x/v1 时期在原生控件返回的 Element 上做样式调用；MyGo v1.0 起原生控件改用 style 属性，此列仅记录 v1 时期的换肤方式
  - `Base` — 用对应的 `XxxBase` 重建外观（需要自定义内部结构）
  - `组合` — 用若干基础 Element / 控件拼装
  - `原生` — 不包装，直接使用 MyGo 控件，仅让主题色跟随
- **状态**：`✅` 已在本库实现（`ant/` 包内按控件分文件）；`◻` 已列入计划未实现；`—` 明确不移植/保留原生。

## 一、通用与基础

| MyGo 原生控件 | Ant Design 对应 | 换肤方式 | 本库 API | 状态 | 要点 |
| --- | --- | --- | --- | --- | --- |
| `ui.Button` / `ui.PrimaryButton` | Button | `ButtonBase` | `ant.Button` | ✅ | 五型（default/primary/dashed/text/link）× danger × 三档尺寸 × Loading/Block/OnClick |
| `ui.Text` / `ui.Textf` | Typography | 链式 | `ant.Title` / `Paragraph` / `Code` / `TextMuted` | ✅ | H1–H5、Secondary/Delete/Strong/Underline/Italic/Marked |
| `ui.Icon`（SVG） | Icon | 组合 | `ant.Icon` | ✅ | 44 个 antd outlined 常量，颜色跟随文本色 |
| `ui.Row` / `ui.Column` / `ui.Grid` | Flex / Grid / Space | 链式 | `ant.Space` / `Flex` / `Grid` | ✅ | `Gap` 走 `t.Space(n)`，实现 antd gutter |
| `ui.Divider` | Divider | 组合 | `ant.Divider` / `VerticalDivider` / `DashedVerticalDivider` | ✅ | 原生 `ui.Divider` 只有实线；虚线/带文字/对齐用 `Box` + `BorderWidth` 组合 |
| `ui.Split` / `SplitPercent` / `SplitVertical` / `SplitVerticalPercent` | Splitter | 链式 | `ant.Split` 系列 | ✅ | 分隔条可拖拽，尺寸/百分比两种模式 |
| `ui.Breadcrumbs` | Breadcrumb | 链式 | `ant.Breadcrumbs` | ✅ | `chosen=-1` 表示未选择，最后一项为当前页 |
| `ui.MenuButton` | Dropdown / Menu | 组合 | `ant.Dropdown` | ✅ | `MenuItemData` 声明菜单项、分隔线、危险项 |
| `el.ContextMenu(fn)` | Dropdown（右键触发） | 组合 | `ant.ContextMenu` | ✅ | 右键/菜单键触发，菜单项可设危险色 |
| `ui.Sidebar` / `SidebarSection` / `SidebarItem` | Menu / Layout.Sider | 链式 | `ant.Sidebar` / `SidebarItem` / `SidebarItemWithIcon` / `SidebarSection` | ✅ | 选中项 `t.Selection`，键盘可导航 |
| `ui.Link` | Typography.Link | 链式 | `ant.Link` | ✅ | 主色文字；1.0 起构造函数与原生同名 `Link`，链接按钮变体为 `ButtonLink()` |
| `ui.Toolbar` | Space（紧凑工具条） | 链式 | `ant.Toolbar` | ✅ | 保留 MyGo 溢出/键盘逻辑，套主题面与间距 |
| `ui.Toggle` / `ui.ToggleGroup` | Radio.Button / Segmented | 链式 | `ant.Toggle` / `ToggleGroup` | ✅ | 保持按下的按钮 |
| `ui.SplitButton` / `ui.PrimarySplitButton` | Dropdown.Button | 链式 | `ant.Dropdown(label, items, ant.DropdownButtonStyle(ant.Primary()))` | ✅ | 统一走声明式 Dropdown；`ui.SplitButton` 直接用 MyGo 原生 |
| `ui.PopoverMenuButton` | Dropdown | 链式 | `ant.Dropdown` | ✅ | 统一走声明式 Dropdown |

## 二、数据录入

| MyGo 原生控件 | Ant Design 对应 | 换肤方式 | 本库 API | 状态 | 要点 |
| --- | --- | --- | --- | --- | --- |
| `ui.TextInput` / `ui.TextArea` | Input / Input.TextArea | `TextInputBase` | `ant.TextInput` / `TextArea` | ✅ | 描边 `t.Border`、聚焦环 `t.Focus`、占位符 `t.TextMuted`、前后缀、密码、字数 |
| `ui.TextInput` + 搜索图标 | Input.Search | 组合 | `ant.SearchInput` | ✅ | 回车提交，`OnSubmit` 回调 |
| `ui.NumberInput` | InputNumber | 组合 | `ant.NumberInput` | ✅ | 绑定 `*ui.Signal[float64]` + 范围 + 步进 |
| `ui.DecimalInput` | InputNumber（金额） | 组合 | `ant.DecimalInput` | ✅ | 绑定 `*ui.Signal[string]`，金额/精度场景不被浮点舍入 |
| `ui.SearchField` | Input.Search | — | — | ❌ 已删除 | 与 `ant.SearchInput` 重复（1.0 定稿：一个概念只留一个入口，用 `SearchInput`；原生 SearchField 直接用 `ui.SearchField`） |
| `ui.Select` | Select | 链式 | `ant.Select` | ✅ | 高度/字号/圆角对齐 antd |
| `ui.Combobox` | Select（showSearch） | 链式 | `ant.Combobox` | ✅ | 输入过滤 + 候选 |
| `ui.Autocomplete` | AutoComplete | 链式 | `ant.Autocomplete` | ✅ | 保留用户输入 + 候选 |
| `ui.Checkbox` / `CheckboxGroup` | Checkbox | `CheckboxBase` | `ant.Checkbox` / `CheckboxGroup` | ✅ | 8px 标签间距；`CheckboxGroup` 已按 MyGo 命名补齐 |
| `ui.CheckboxState` | Checkbox（indeterminate） | `CheckboxStateBase` | `ant.CheckboxState` | ✅ | 全选/半选三态 |
| `ui.Radio` / `ui.RadioGroup` | Radio / Radio.Group | `RadioBase` | `ant.Radio` / `ant.RadioGroup` | ✅ | 单项 `ant.Radio[T]` 与容器 `RadioGroup` 均已包装 |
| `ui.Switch` | Switch | 链式 | `ant.Switch` / `SwitchWithLabel` | ✅ | 轨道色 `t.Accent` |
| `ui.Slider` / `RangeSlider` | Slider | 链式 | `ant.Slider` / `ant.RangeSlider`（带刻度用 `NumberStep` / `SliderMarks`） | ✅ | 双端区间 + 带刻度 |
| `ui.Stepper` | InputNumber（步进器） | — | — | ❌ 已删除 | 与 `ant.NumberInput` 重复（1.0 定稿：数值步进统一用 `NumberInput` + `NumberStep`）；**不是** antd Steps |
| `ui.Rating` | Rate | 链式 | `ant.Rating` | ✅ | 选中色 `t.Warning`（antd 星色） |
| `ui.ColorWell` / `ui.ColorPicker` | ColorPicker | 链式 | `ant.ColorPicker` / `ColorPanel` | ✅ | 色块展开面板 / 常驻面板（`ui.ColorWell` 场景同样用 `ant.ColorPicker`） |
| `ui.Calendar` | Calendar | 组合 | `ant.Calendar` | ✅ | 月历浏览/选择；`ant.DateInput` 覆盖字段场景 |
| `ui.DateInput` | DatePicker | 组合 | `ant.DateInput` | ✅ | 绑定 `*ui.Signal[time.Time]` |
| `ui.TimeInput` | TimePicker | 组合 | `ant.TimeInput` | ✅ | 分段输入，12/24h 随区域 |
| `ui.Form` / `Field` / `Fieldset` | Form | 链式 | `ant.Form` / `FormItem` / `FormGroup` | ✅ | 标签对齐、必填标记、帮助/错误文字 |
| `ui.TokenField` | Select（tags）/ Mentions 近似 | 组合 | `ant.TokenField` | ✅ | 标签输入 + 候选建议 |
| `ui.EditableText` | Typography（editable） | 链式 | `ant.EditableText` | ✅ | 原位重命名 |
| `ui.Segmented` | Segmented | 链式 | `ant.Segmented` | ✅ | 支持 `ControlOption`（Disabled/OnChange） |
| `ui.FindBar` | 无直接对应 | 原生 | — | — | 编辑器内查找栏，antd 无同类，保留原生 |

## 三、数据展示

| MyGo 原生控件 | Ant Design 对应 | 换肤方式 | 本库 API | 状态 | 要点 |
| --- | --- | --- | --- | --- | --- |
| `ui.Table` | Table | 链式 | `ant.Table` | ✅ | 列定义、表头排序（数字列按数值、其余按字符串）、行多选 |
| `ui.List` | List（虚拟列表） | 链式 | `ant.List` | ✅ | 虚拟滚动 + 行分隔线 + 选中/多选 |
| `ui.Tree` / `TreeItem` | Tree | 链式/组合 | `ant.Tree` | ✅ | 声明式节点树 + 展开状态 |
| `ui.Outline` / `OutlineTable` | Tree / Anchor（近似） | 原生 | — | — | 高级原生用法，不包装；ant.Anchor 覆盖目录场景 |
| `ui.GridView` | List（grid）/ Image.Preview | 链式 | `ant.GridView` | ✅ | 等宽网格 + 虚拟滚动，间距随主题 |
| `ui.Avatar` | Avatar | 组合 | `ant.Avatar(name, opts...)` | ✅ | 圆形/方形、三档尺寸、`AvatarImage(img)` 可选图片 |
| `ui.Badge` | Badge（计数/红点） | 组合 | `ant.Badge` / `BadgeDot` | ✅ | ⚠️ 原生 `ui.Badge` 是文本胶囊；计数与右上角骑角是自建（`ui.Overlay` + `AttachTo`） |
| `ui.Progress` | Progress（线形） | 链式 | `ant.Progress` + `ProgressCircle` | ✅ | 百分比文字可隐藏；环形/仪表盘为 antd 补充 |
| `ui.Meter` | Progress（仪表/电平） | 链式 | `ant.Meter` | ✅ | 按阈值变色（`ui.MeterLevels`） |
| `ui.Image` | Image（圆角/预览） | 链式 | `ant.Image` | ✅ | 宽度可调 + 点击模态预览 |
| `ui.Collapsible` | Collapse（单项） | 链式 | `ant.Collapsible` | ✅ | 原生展开/收起动画 |
| `ui.Accordion` / `AccordionItem` | Collapse | 链式 | `ant.Accordion` / `AccordionItem` | ✅ | 手风琴分区 |
| `ui.Tabs` | Tabs | 链式 | `ant.Tabs` | ✅ | 下划线/卡片风格，选中线 `t.Accent` |
| `ui.Stepper`（数字） | — | — | — | — | 见 §二；antd Steps 对应的是 `ant.Steps`（自建缺口控件） |
| `ui.Timeline`（**动画类型**） | — | — | — | — | ⚠️ 这是动效时间轴类型，不是 antd Timeline；antd 时间轴尚未实现 |
| `ui.Popover` | Popover | 组合 | `ant.Popover` / `ant.Popconfirm` | ✅ | 通用锚定气泡 + 气泡确认 |

| `ui.TooltipBase`（元素方法 `el.Tooltip(...)`） | Tooltip | Base | `ant.Tooltip` | ✅ | 反色气泡 + 悬停/聚焦触发 |
| `ui.RichText` | Typography（富文本） | 原生 | — | — | span 级富文本，保留原生 |
| `ui/chart.Plot` 等 | 图表 | 原生 | — | — | 子包 `ui/chart`，保留原生 |
| `ui/editor.View` / `editor.DiffView` | 代码编辑器 / Diff | 原生 | — | — | 子包 `ui/editor`；Gallery 的代码视图后续可换用它 |
| `ui/markdown.View` / `Stream` | Markdown | 原生 | — | — | 子包 `ui/markdown` |
| `ui/richtext.Editor` | RichText | 原生 | — | — | 子包 `ui/richtext` |

## 四、反馈与浮层

| MyGo 原生控件 | Ant Design 对应 | 换肤方式 | 本库 API | 状态 | 要点 |
| --- | --- | --- | --- | --- | --- |
| `ui.Modal` | Modal | `DialogBase` | `ant.Modal` | ✅ | 遮罩、居中卡片、页脚按钮顺序 |
| `ui.AlertDialog` | Modal.confirm / Popconfirm | `DialogBase` | `ant.Confirm` | ✅ | 返回被点按钮下标；`Confirm` 无返回值，只回调 `onOk` |
| `c.Toast` / `c.AddToast` / `Toast{Type}` | Message / Notification | `ToastViewportBase` | `ant.Message` / `MessageTypeTyped` / `Notify` | ✅ | 复用 MyGo 底部 toast viewport；**不是**顶部居中/右上角独立浮层 |
| `ui.Spinner` | Spin | 链式 | `ant.Spinner` | ✅ | 指示器 + 提示文字 |
| `ui.Overlay` + 绝对定位 | Drawer | 组合 | `ant.Drawer` | ✅ | `DialogBase` 右侧锚定 + 遮罩/标题栏 |
| `el.Sticky()` / `Top()`（元素方法） | Affix | 原生 | `ant.Affix` | ✅ | 吸顶包装 |
| `ui.DialogBase` | Modal / Drawer 底座 | Base | `ant.Modal` 内部 | ✅ | `DialogBase(c, open, fn(backdrop, panel))` |
| `ui.Alert`（不存在） | Alert | 组合 | `ant.Alert` | ✅ | 四级别 + 可关闭 + 描述，纯组合，不是原生控件 |
| `ui.FindBar` | 无 | 原生 | — | — | 保留 |
| `ui.Drop` / `DataDragOver` / `DragOver` | Upload | 组合 | `ant.Upload` | ✅ | 桌面语义：系统文件对话框 + 原生拖放 + 列表 |
| `Inspector`（调试浮层） | 无 | 原生 | — | — | 非公开控件，不包装 |

## 五、MyGo 特有、Ant Design 无对应（保留原生外观）

以下能力没有 antd 对应物，不做「antd 化」，只保证主题色/圆角/焦点环一致：

- **绘图与动效**：`ui.Canvas`（`NewCanvas`）、`ui.Painter`、`ui.Path`、`el.AnimateTo(...)`、`ui.Motion`、`ui.ElementTransition`、`ui.Keyframe`、`ui.Placement`、`ui.Transition`、`ui.Timeline`（时间轴类型）。
- **编辑器与文档**：`ui/editor`（`View` / `DiffView`）、`ui/markdown`（`View` / `Stream`）、`ui/richtext`（`Editor`）、`ui/chart`（`Plot`）、`ui/shader`。
- **原生视图**：`ui.WebView`、`ui.NativeView`、`ui.Video`。
- **窗口与历史**：`ui.BackButton` / `ui.ForwardButton`（历史按钮）、`ui.TitleBar`、窗口/标题栏 API。
- **工具栏与输入法**：`ui.Toolbar`、`ui.Key` / `ui.KeyCode` / `ui.Modifiers`、IME、拖放、触摸。
- **无障碍**：`ui.AccessInfo`、`ui.Role`、`el.Label(...)`、`el.AccessRole(...)`。
- **测试与记录**：`ui.NewTester`、`ui.NewRecorder`、`ui.Render`。

> 策略：**保持 MyGo 原生实现 + 主题配色同步**，不伪造不存在的 antd 组件。

## 六、换肤统一范式

所有换肤控件遵循同一模板（以 Button 为例，与 `ant/button.go` 一致）：

```go
// 真实实现的结构示意（v2）：状态色集中在 ant/variant.go 的映射函数，
// 颜色/间距全部来自构建期读取的主题（v1.x 为接收 c *ui.Context + 链式样式）。
func Button(label string, opts ...ControlOption) ui.Element {
	cfg := &controlConfig{ /* 默认: outlined / default / middle */ }
	applyOptions(cfg, opts)
	t := ui.Current().Theme()                 // 唯一颜色与度量来源
	p := buttonPalette2(t, variant, color, cfg.ghost) // 状态集中映射
	el := ui.ButtonBase()                     // 复用交互底座（焦点/键盘/无障碍）
	el.Style(
		style.Height(internal.ControlHeight(t, cfg.size)),
		style.Padding(0, internal.ButtonPaddingX(t, cfg.size)),
		style.Radius(internal.ControlRadius(t, cfg.size)),
		style.Background(p.Bg),
		style.BorderWidth(p.BorderWidth),
		style.BorderColor(p.Border),
	)
	// 交互态交给样式状态（s.Hover / s.Pressed / s.Disabled），不再轮询
	el.Children(func() { /* 图标 + 文本 label */ })
	return el
}
```

要点（与 `AGENTS.md` 2.1 一致）：

1. **禁止字面颜色**：所有颜色经 `t` 取，不写 `style.Hex("#...")`（`internal/check` 会失败）。
2. **禁止字面间距**：所有 `Padding` / `Gap` / `Margin` / `Size` / `Width` / `Height` 经 `t.Space(n)` / `t.Rem(n)`（0 与 1px 描边豁免）。
3. **状态集中映射**：hover / pressed / disabled 在 `ant/variant.go` 统一派生，不在每个控件里各写分支。
4. **签名贴近原生**：`ant.Button("保存", ant.Primary())`，降低迁移成本；有状态值用 `*ui.Signal[T]` / `*ui.Set[K]`（v1.x 才是 `ant.Button(c, "保存", …)` + `*T`）。

## 七、覆盖度小结（2026-11-27 快照）

> 本节是 1.0 定稿前的历史快照，控件名与计数（144 / 99 / 102）均为当时状态；**当前**导出面以 §九 与
> `docs/design/14-api-review-1.0.md` 为准：148 个控件构造函数（截至 Round 269 新增 `TreeSelectChecked` 等；早先 2026-12-25 全控件审核与 Round 3 新增 `SpaceCompactGrowFirst` / `MeterLabel` 等后为 147；见 [20](20-ui-ux-audit-v2.md)）（v2 口径：返回 `ui.Element` /
> `*ui.ListElement` 的导出函数 + `Message` / `Notify` 消息系列；见 `tools/docsite/constructors_test.go`），
> 旧名 → 1.0 名的对照见 `08-migration.md` §6。

- MyGo v0.10.0 的 `ui` 包共 **102 个返回 `Element` 的构造函数**（含 `Base` 与布局原语），`docs/ui/` 下 **88 篇** 组件/主题文档。
- 当时本库已包装绝大多数原生控件与 Base 原语，提供 **144 个控件构造函数**：
  - 换肤 / 补全控件 99 个（`ant/`）：Button / Typography（4）/ Divider（3）/ Space·Flex·Grid / Input·TextArea·SearchInput·NumberInputV / Checkbox·CheckboxAll·RadioGroup·Switch·SwitchWithLabel·Slider·RangeSliderDouble·Rate·Segmented / Select·Combobox / DatePicker·TimePicker / Table / Tag·Badge·BadgeDot·AvatarEl·Card / Empty·Result·Skeleton·Statistic·Descriptions·Timeline·List·Drawer·ImageEl·ColorPicker·ColorPanel / Breadcrumb·Tabs·Dropdown·Pagination·Steps·Sidebar·SidebarItem·SidebarItemWithIcon·SidebarSection / Alert·Modal·Message·MessageTypeTyped·Notify·ProgressLine·Confirm·Spin·Tooltip·Popconfirm·Collapse·Form·FormItem·FormGroup·Splitter·SplitterVertical·SplitterPercent·SplitterVerticalPercent·AutoComplete·ProgressCircle·Toggle·ToggleGroup·Affix·Hyperlink·DecimalInput·SearchField·Stepper·Calendar·TokenField·EditableText·Meter·Collapsible·Accordion·AccordionItem·Popover·ContextMenu / Watermark·Mentions·Tour·Notification·FloatButton·Anchor·BorderBeam·Masonry；
  - 缺口控件 7 个（`ant/`）：Tree / Upload / Transfer / Carousel / QRCode / Cascader / TreeSelect；
  - 另有 `ant.Icon` + 44 个图标常量。
- 仍**未覆盖**的原生控件（约 60 个）与 antd 缺口控件（约 25 个）统一列在 [03 缺口控件](03-gap-widgets.md)，按优先级推进。
- 早期草案中的「55 个可直接换肤、12 个需 Base、15 个特有」是**估算**，不是当前完成度；以本节计数为准。

## 八、勘误表（早期文档 → 正确 API）

| 早期写法 | 正确写法（当前 v2 口径） | 说明 |
| --- | --- | --- |
| `ui.Dialog` | `ui.Modal` / `ui.DialogBase` | 对话框原语叫 Modal |
| `ui.Input` | `ui.TextInput` | 单行输入 |
| `ui.Tooltip` | `el.Tooltip(...)` / `ui.TooltipBase` | Tooltip 是元素方法 + Base |
| `ui.ContextMenu` | `el.ContextMenu(fn)` / `ui.ContextMenuBase` | 元素方法 + Base |
| `ui.Sticky` | `el.Sticky().Top(0)` | 元素方法 |
| `ui.Inspector` | —（非公开控件） | 调试浮层，不包装 |
| `ui.Navigation` | `ui.Router` / `ui.Sidebar` | 导航由路由 + 侧栏组成 |
| `ui.DragAndDrop` | `ui.Drop` / `ui.DragOver` / `ui.DataDragOver` | 拖放 API |
| `ui.Chart` | `ui/chart.Plot` 等 | 子包 |
| `ui.CodeEditor` | `ui/editor.View` | 子包 |
| `ui.DiffViewer` | `ui/editor.DiffView` | 子包 |
| `ui.RichTextEditor` | `ui/richtext.Editor` | 子包 |
| `ui.Markdown` | `ui/markdown.View` / `Stream` | 子包 |
| `ui.Drawing` / `ui.Painter` | `ui.Canvas`（`ui.NewCanvas`）/ `ui.Painter` | 绘图原语 |
| `ui.Shader` | `ui/shader` + `ui.ShaderInput` | 子包 + 类型 |
| `ui.Windows` | 应用层 `mygo.Window` / `ui.TitleBar` | 窗口不是控件 |
| `ui.HistoryButtons` | `ui.BackButton` / `ui.ForwardButton` | 历史按钮 |
| `ui.Keyboard` | `ui.Key` / `ui.KeyCode` / `ui.Modifiers` | 键盘类型 |
| `ui.Accessibility` | `ui.AccessInfo` / `ui.Role` / `el.Label(...)` | 无障碍 API |
| `ant.Pagination` | `ant.Pagination` | 实现于 ant/nav.go |
| `ant.Radio[T]` | `ant.Radio(v, value, label, opts...)`（`v` 为 `*ui.Signal[T]`） | 泛型包装已实现（此前误记为未暴露） |

## 九、全量覆盖审计（MyGo v1.0.0-beta.19 · `package ui`）

> 起因：review 发现「文档只覆盖常用控件，MyGo `package ui` 实际导出 111 个控件构造函数（含 Base 底座与布局原语），存在遗漏」。
> 本节最初按 MyGo v0.10.0 建立，已随 v1.0 复核补充，当前基线为 MyGo **v1.0.0-beta.19**（v2 主线）；表中的本库入口均为 **v2 签名**（`c *ui.Context` / `*T` 指针属于 v1.x，见 `release/v1`）。
> 本节以 `go doc`/源码导出名为准逐项核对，作为后续开发的**唯一覆盖清单**；新增/修改控件时必须同步本表状态。

### 9.1 命名约定（本项目强制）

1. **同类型控件以 MyGo 原生命名为准，只保留一个入口（1.0 冻结公约，见 AGENTS.md 2.3）**：`ui.TextInput` → `ant.TextInput(v, opts...)`、`ui.Breadcrumbs` → `ant.Breadcrumbs([]BreadcrumbItem, opts...)`、`ui.Rating` → `ant.Rating(v, ant.RatingMax(max))`、`ui.Spinner` → `ant.Spinner()`、`ui.DateInput` / `ui.TimeInput` → `ant.DateInput` / `ant.TimeInput`、`ui.Split*` → `ant.Split*`、`ui.Link` → `ant.Link(label, url)`、`ui.Autocomplete` → `ant.Autocomplete`、`ui.CheckboxState` → `ant.CheckboxState`、`ui.Fieldset` → `ant.Fieldset`。可选数据 / 行为降为 Option（原生无 Option）。原生无对应、仅 antd 有的控件沿用 antd 命名：`ui.Avatar` → `ant.Avatar`、`ui.NumberInput` → `ant.NumberInput`、`ui.Progress` → `ant.Progress`、`ui.RangeSlider` → `ant.RangeSlider`。
2. **不保留兼容别名**：1.0 定稿移除了 0.x 的 antd 命名入口——`Input` / `InputOption`、`DatePicker` / `TimePicker`、`Rate`、`Spin*`、`Hyperlink`、`AutoComplete`、`CheckboxIndeterminate`、`FormGroup`、`Breadcrumb*`、`Splitter*`、`SidebarItemWithIcon`、`DashedVerticalDivider` / `DottedVerticalDivider`、`MessageTypeTyped`、`Affix(c, top, fn)` 旧签名、`Tour` 的 `current` 位置参数、`Markdown` 的 `*MarkdownOptions` 参数（完整对照见 `08-migration.md` §6）；更早（0.7 起）移除的 MyGo 旧别名：`TabsItems`、`StepsItems`、`AvatarEl` / `AvatarStyled`、`NumberInputV`、`ProgressLine`、`PrimaryButton`、`CheckboxAll`、`RangeSliderDouble`、`ImageEl`、`ColorWell`、`MenuButton` / `PopoverMenuButton`、`AlertDialog`、`ToggleBase`、`SplitButton` / `PrimarySplitButton`、`StepSlider`；纯文字项用便捷构造 `ant.Tab("…")` / `ant.Step("…")` / `ant.Breadcrumb("…")`，分裂按钮用 `Dropdown` + `DropdownButtonStyle`，带刻度滑块用 `Slider` + `NumberStep` / `SliderMarks`。
3. 仅 antd 有、MyGo 没有的缺口控件（`Tabs` 以外的 `Collapse`、`Carousel`、`QRCode`、`Transfer`…）保持 antd 命名（见 `ant/`）。
4. `XxxBase` 是「无外观底座」，本项目一般不重复包装；需要自绘时直接使用 `ui.XxxBase` 并套主题（见 🧱 行）。

### 9.2 覆盖矩阵

图例：✅ 已包装（同名或别名）｜🧱 无外观底座/布局原语，不单独包装｜⏳ 已列入计划待补｜➖ MyGo/平台专属，仅保留原生。

#### 通用与基础

| MyGo 构造函数 | 本库入口 | 状态 | 说明 |
| --- | --- | --- | --- |
| `Button` | `ant.Button` | ✅ | 五型 × danger × 三档尺寸 |
| `PrimaryButton` | `ant.Button(…, ant.Primary())` | ✅ | 无独立入口，等价 Primary() 选项 |
| `Text` / `Textf` | `ant.Title` / `Paragraph` / `Code` / `TextMuted` | ✅ | 排版族 |
| `RichText` | `ant.RichText` | ✅ | 本轮补齐，统一字号/正文色 |
| `Icon` | `ant.Icon` / `ant.SVGIcon` | ✅ | 44 个 antd 图标常量；预解析 `*ui.SVG` 走 `ant.SVGIcon` |
| `Link` | `ant.Link(label, url)` | ✅ | 1.0 起与原生同名；链接按钮变体改 `ButtonLink()` |
| `Divider` | `ant.Divider` / `VerticalDivider` | ✅ | 含虚线/带文字变体 |
| `Row` / `Column` / `Grid` / `Box` / `Spacer` | `ant.Space` / `Flex` / `Grid` | ✅ | 布局原语，按 antd 语义包装 |
| `Scroll` / `ScrollBoth` / `ScrollHorizontal` | `ant.Scroll` / `ScrollBoth` / `ScrollHorizontal` | ✅ | 本轮补齐，直接透传 |
| `Split` / `SplitPercent` / `SplitVertical` / `SplitVerticalPercent` | `ant.Split` / `ant.SplitPercent` / `ant.SplitVertical` / `ant.SplitVerticalPercent` | ✅ | 1.0 起与原生同名（原 `Splitter*`） |
| `Toolbar` | `ant.Toolbar` | ✅ | 本轮补齐：主题面 + 间距 |
| `Overlay` / `Themed` | — | 🧱 | 渲染/主题底座 |
| `Breadcrumbs` | `ant.Breadcrumbs([]BreadcrumbItem, opts...)` | ✅ | 纯文字项用 `ant.Breadcrumb("…")` |
| `MenuButton` / `PopoverMenuButton` | `ant.Dropdown` / `ant.DropdownButtonStyle` | ✅ | 统一走声明式 Dropdown，不再保留独立入口 |
| `SplitButton` / `PrimarySplitButton` | `ant.Dropdown(label, items, ant.DropdownButtonStyle(...))` | ✅ | 统一走声明式 Dropdown（antd Dropdown.Button） |
| `ContextMenuBase` / `MenuBase` / `PopoverBase` / `TooltipBase` / `DialogBase` | — | 🧱 | 自绘底座，直接用 `ui.*` + 主题 |
| `BackButton` / `ForwardButton` | `ant.BackButton` / `ForwardButton` | ✅ | 本轮补齐，配合 `ui.Router` |
| `AlertDialog` | `ant.Modal` / `ant.Confirm` | ✅ | 无独立入口，统一走 antd Modal |
| `FindBar` | `ant.FindBar` | ✅ | 本轮补齐，编辑器查找栏 |
| `Toggle` / `ToggleGroup` | `ant.Toggle` / `ToggleGroup` | ✅ | 保持按下的按钮（`ToggleBase` 直接用 `ui.ToggleBase`） |

#### 数据录入

| MyGo 构造函数 | 本库入口 | 状态 | 说明 |
| --- | --- | --- | --- |
| `TextInput` / `TextArea` | `ant.TextInput` / `TextArea` | ✅ | 自绘外框，聚焦环 1px 主色 + 2px 阴影 |
| `TextInputBase` / `TextAreaBase` / `TextAreaBufferBase` / `TextInputBufferBase` | — | 🧱 | 无外观底座 |
| `TextInputBuffer` / `TextAreaBuffer` | `ant.TextInputBuffer` / `TextAreaBuffer` | ✅ | 本轮补齐：复用 Input/TextArea 外框与焦点环，内部索引化编辑 |
| `NumberInput` | `ant.NumberInput` | ✅ | 绑定 `*ui.Signal[float64]`，范围 / 步长走选项 |
| `DecimalInput` | `ant.DecimalInput` | ✅ | 金额/精度场景 |
| `SearchField` | — | ❌ 已删除 | 与 SearchInput 重复，用 `ant.SearchInput` |
| `Select` | `ant.Select` | ✅ | `SelectBase` 自绘：32px/11px 内边距/箭头/32px 选项 |
| `Combobox` | `ant.Combobox` | ✅ | `ComboboxBase` 自绘输入框 + 候选面板 |
| `Autocomplete` | `ant.Autocomplete` | ✅ | 透传原生交互 |
| `Checkbox` | `ant.Checkbox` | ✅ | 8px 间距 + 标签可点 |
| `CheckboxGroup` | `ant.CheckboxGroup` | ✅ | 本轮补齐 |
| `CheckboxState` | `ant.CheckboxState(state, label)`（`state` 为 `*ui.Signal[ui.CheckState]`） | ✅ | 三态复选框（全选 / 半选） |
| `CheckboxBase` / `CheckboxStateBase` | — | 🧱 | 无外观底座 |
| `RadioGroup` / `Radio` | `ant.RadioGroup` / `Radio[T]` | ✅ | 泛型受控值 |
| `Switch` / `SwitchBase` | `ant.Switch` / `SwitchBase` | ✅/🧱 | 自绘 44×22 轨道 |
| `Slider` / `SliderBase` | `ant.Slider` / `SliderBase` | ✅/🧱 | 主题化滑块 |
| `StepSlider` | `ant.Slider` + `ant.NumberStep` / `ant.SliderMarks` | ✅ | 带刻度滑块由 NumberStep / SliderMarks 组合（`StepSlider` 入口已删除） |
| `RangeSlider` | `ant.RangeSlider` | ✅ | 双端滑块，区间 / 步长走 NumberRange / NumberStep |
| `Stepper` | — | ❌ 已删除 | 与 NumberInput 重复，用 `ant.NumberInput` + `NumberStep`；不是 antd Steps |
| `Rating` | `ant.Rating` | ✅ | 自绘 antd 星级 |
| `ColorWell` / `ColorPicker` | `ant.ColorPicker` / `ColorPanel` | ✅ | 统一用 antd 触发器形态的 ColorPicker |
| `Calendar` | `ant.Calendar` | ✅ | 月历浏览/选择 |
| `RangeCalendar`（v1.0 新增） | `ant.RangeCalendar` | ✅ | 常驻范围日历（1–3 个月），`RangeCalendarMonths` / `RangeCalendarOnChoose`；v1.0 复核补齐 |
| `DateInput` / `TimeInput` | `ant.DateInput` / `ant.TimeInput` | ✅ | 1.0 起与原生同名（原 `DatePicker` / `TimePicker`） |
| `DateRangeInput`（v1.0 新增） | `ant.DateRangeInput` | ✅ | 单框 + 双月范围日历；v1.0 复核补齐 |
| `OneTimeCodeInput`（v1.0 新增） | `ant.OneTimeCodeInput` | ✅ | 验证码方格输入：分组 / 字母数字 / 掩码 / 完成与提交回调；v1.0 复核补齐 |
| `ShortcutRecorder`（v1.0 新增） | `ant.ShortcutRecorder` | ✅ | 快捷键录制：占位 / 校验 / 录制状态回调；v1.0 复核补齐 |
| `MultiSelect`（v1.0 新增） | `ant.SelectMulti` | ✅ | antd 多选标签形态（MyGo 原生多选为常开勾选列表，交互等价按 antd 语义覆盖） |
| `Form` / `Field` / `Fieldset` | `ant.Form` / `FormItem` / `ant.Fieldset` | ✅ | 纵向标签 + 必填星号 |
| `TokenField` | `ant.TokenField` | ✅ | 标签输入 + 候选 |
| `EditableText` | `ant.EditableText` | ✅ | 原位重命名 |
| `Segmented` / `SegmentedBase` | `ant.Segmented` / `SegmentedBase` | ✅/🧱 | 主题化分段 |
| `Tabs` / `TabsBase` | `ant.Tabs` / `TabsBase` | ✅/🧱 | 自绘 antd 下划线页签 |

#### 数据展示

| MyGo 构造函数 | 本库入口 | 状态 | 说明 |
| --- | --- | --- | --- |
| `Table` | `ant.Table` | ✅ | 自绘 antd 表格 |
| `List` | `ant.List` | ✅ | 虚拟滚动 + 行状态 |
| `Tree` / `TreeItem` / `TreeBase` | `ant.Tree` / 🧱 | ✅ | 声明式节点树 |
| `Accordion` / `AccordionItem` / `AccordionBase` | `ant.Accordion` 系列 | ✅/🧱 | 折叠面板 |
| `Collapsible` / `CollapsibleBase` | `ant.Collapsible` 系列 | ✅/🧱 | 单项折叠 |
| `GridView` | `ant.GridView` | ✅ | 本轮补齐：等宽网格 + 虚拟滚动 |
| `Avatar` | `ant.Avatar(name, opts...)` | ✅ | 尺寸 / 形状 / 颜色 / 图片走 AvatarOption |
| `Badge` | `ant.Badge` / `BadgeDot`（另有 `ant.Tag`） | ✅ | ⚠️ 原生 `ui.Badge` 是文本胶囊；计数骑角为自建 |
| `Progress` | `ant.Progress` + `ProgressCircle` | ✅ | 线形；环形为 antd 补充 |
| `Meter` | `ant.Meter` | ✅ | 阈值变色电平条 |
| `Image` | `ant.Image` | ✅ | 圆角 + 点击模态预览 |
| `RichText` | `ant.RichText` | ✅ | 见通用 |
| `Icon` | `ant.Icon` / `ant.SVGIcon` | ✅ | 见通用 |
| `Video` / `WebView` / `NativeView` | `ant.Video` / `WebView` / `NativeView` | ✅ | 本轮补齐；按主题圆角裁切 |
| `Sidebar` / `SidebarItem` / `SidebarSection` | `ant.Sidebar` 系列 | ✅ | 菜单导航 |
| `ToastBase` / `ToastViewportBase` | — | 🧱 | 由 `ant.Message` / `Notify` 覆盖 |
| `Spinner` | `ant.Spinner` | ✅ | 自绘 antd 指示器 |
| `PreviewCard`（v1.0 新增） | `ant.PreviewCard` | ✅ | 悬停 / 聚焦延迟弹出的可交互预览卡片；v1.0 复核补齐 |

#### 平台/子包范围

| 项 | 状态 | 说明 |
| --- | --- | --- |
| `ui/markdown` | ✅ | `ant.Markdown`（`MarkdownOptions` 别名） |
| `ui/editor` | ✅ | `ant.CodeEditor` / `DiffView`（`CodeEditorState` / `DiffViewState` 别名） |
| `ui/chart` | ✅ | `ant.ChartPlot`（`ChartAxes` / `ChartTick` 别名） |
| `ui/richtext` | ✅ | `ant.RichTextEditor`（`RichTextDocument` / `RichTextEditorOptions` 别名） |
| `ui/netimage` | ✅ | `ant.RemoteImage`（`RemoteImageOptions` 别名） |
| `ui/video` | ✅ | `ant.OpenVideo` + `ant.Video` |
| `ui/mobile` | ➖ | 移动端专用（BottomBar/Drawer/Sheet/PageView 等），桌面包 `ant` 不包装；规划由独立包 `ant-mobile` 按 antd-mobile 规范封装，见 [16 移动端](16-mobile.md) |
| `ui/shader` | ➖ | 自定义 GPU 着色器绘制，非控件；需要时直接用 `ui/shader` |
| `ui.Inspector`、`ui.Outline`、`ui.Drawing`、`ui.Diff` 等（文档主题/平台能力） | ➖ | MyGo 平台专属或调试工具，antd 无对应，保留原生 |

### 9.3 已落地的补齐批次（以下为历史记录：文件名与目录沿用当时的布局；实现现已位于 `ant/`。）



- 第九轮：新增 `widgets/mygo_names.go`（历史记录；0.7 起其中与 antd 重名的入口已按 §9.1 移除，只保留无 antd 对应物的换肤入口：`CheckboxGroup`、`Toolbar`、`GridView`、`FindBar`、`BackButton` / `ForwardButton`、`RichText`、`SVGIcon`、`Scroll*`、`Video` / `WebView` / `NativeView`、`SplitButton` / `PrimarySplitButton`、`StepSlider`、大文本输入）。
- 第十轮：`TextInputBuffer` / `TextAreaBuffer`（复用 Input/TextArea 外框）；新增 `widgets/native_packages.go` 适配 `ui/markdown`、`ui/editor`、`ui/chart`、`ui/richtext`、`ui/netimage`、`ui/video`；`samples/native` 增加 Markdown 示例。
- 第十一轮：为 `CodeEditor`、`ChartPlot`、`RichTextEditor`、`RemoteImage` 补独立示例（`samples/native` 共 10 个）；RemoteImage 依赖网络，逐示例基线将其 URL 固定为不可达本地端口并配合固定时钟截图（确定呈现占位态，纳入逐字节基线），真实下载/淡入路径由 `samples/animated_test.go` 用本地 httptest 覆盖（`animated` 名单只用于动画冒烟，不是基线排除表）。
- 测试：`widgets/mygo_names_test.go`、`widgets/native_packages_test.go` 覆盖别名渲染、SplitButton 点击、GridView、CheckboxGroup、TextBuffer、Markdown、ChartPlot。
- 根包 `package ui` 已无 ⏳ 项；`XxxBase` 按设计以 🧱 直接使用 `ui.*Base`；子包覆盖状态见 9.2 平台/子包表。
