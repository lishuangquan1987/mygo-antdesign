# 20 · v2 全控件 + Gallery 深度 UI/UX 审核（antd 6.7.2）

> 执行日期：2026-12-24 ~ 2026-12-25。范围：v2 桌面 `ant` 全控件、105 个控件页 / 365 个示例，以及 Gallery 壳层（首页 / 侧栏 / 页头 / 工具条 / 示例卡 / 代码区）。
> 基线提交：`ee8e7e9`。原始审核报告、探针与截图在 `.audit/round1/`、`.audit/round2/`、`.audit/round3/`（gitignore，不入库）；**结论、修复与剩余项以本文为准**。
> 本文是 [11 · antd 6.7.2 一致性审核台账](11-antd-audit.md)（v1.0 时期）的 v2 续篇，并更正其中若干已经过时的结论；未覆盖的旧台账内容仍作历史参考。

## 1. 目标、范围与方法

**目标**：不只看“能不能用”，而是逐控件、逐 Gallery 页检查四件事：

1. 是否遵守 **antd 6.7.2** 的规范（默认值、状态色、尺寸档、ARIA / 键盘交互、动效）；
2. 在合规前提下，UI 细节、交互反馈、动画、层次与审美能否更好；
3. 示例描述 / 页面文案 / 代码片段是否与真实实现一致，是否存在误导；
4. Gallery 壳层在宽 / 窄屏、主题 / 尺寸切换、搜索、对比、代码展开与长内容下是否完整、可读、可操作。

**方法**：

- `ui-ux-pro-max` 本地检索库（无障碍、交互、响应式、对比度、动效等经验条目）作为启发式清单；
- 以 antd 6.7.2 组件文档与 `es/**` 源码为准（不凭记忆；关键结论如 Radio.Button 默认 `outline`、Table size 映射、Title 行高均附源码依据，见 `.audit/round1/`）；
- 使用 MyGo `ui.Tester` 的 **可访问性树**、`AccessByRole` / `AccessAll` 状态断言、**像素探针**（颜色 / 几何 / 中间帧）与 Gallery 离屏截图交叉验证；
- 每个域只读审核 → Lead 汇总 → 按写入范围并行修复 → 同域只读复审。**不以“测试绿”替代视觉 / 可访问性检查**。

**组织方式**：

1. **Round 1 审核**：16 个子智能体（按钮/滑块、排版/主题、布局、文本输入、表单/日期、基础选择、Select 家族、数据展示 1/2、数据/表格/上传、反馈浮层、导航、原生补充、Gallery 壳层、Gallery 示例卡、Gallery 工具条），逐控件页 / 逐 Gallery 页出报告与证据。
2. **Round 1 修复**：Lead 建立 `.audit/round1/findings-index.md` 并拆分互不重叠的写范围；14 个修复任务 + Lead 负责跨域项（`feedback_more.go`、`bridge.go`、`internal/style.go`、`samples/`、`tools/statecapture/`）。每个域只改自己的文件，测试辅助函数加域前缀避免重名。
3. **Round 2 复审**：同一 16 个代理只读复看，逐项核对 P0/P1、回归与新风险。共发现 **4 项新 P1**，再由 Lead 修复并补测试，4 项均闭环后签收。
4. **集成**：全量重拍截图基线、跑全仓测试与静态检查，统一清理文档计数与旧结论。

**不在范围**：`ant-mobile` 的 antd-mobile 规范审核（见 [16-mobile](16-mobile.md)）；真实屏幕阅读器 / 真机触屏的人工验收；RTL 与系统缩放可访问性；MyGo 上游引擎缺陷（仅登记边界）。

## 2. Round 1 规模与分布

共 16 个域，发现 **P0 1 项、P1 63 项、P2 177 项**，另有 P3 4 项、Polish 8 项。

| 域 | P0 | P1 | P2 | 备注 |
| --- | ---: | ---: | ---: | --- |
| Button / Slider / Rating / FloatButton | 0 | 4 | 8 | |
| Typography / Theme / Divider / Link | 0 | 4 | 7 | |
| Layout（Space/Flex/Affix/Anchor 等） | 0 | 2 | 11 | |
| TextInput / TextArea / Search / EditableText | 0 | 4 | 11 | |
| Forms / Date / Time / Mentions / Autocomplete / ColorPicker | 0 | 6 | 12 | Polish 3 |
| Selection（Checkbox/Radio/Switch/Toggle/Segmented） | 0 | 7 | 6 | |
| Select / Tree / TreeSelect / Cascader / Dropdown | 0 | 5 | 16 | P3 2 |
| 数据展示（Tag/Badge/Avatar/Card/Empty/Result/Skeleton…） | 0 | 3 | 12 | |
| 数据展示高级（Collapse/Descriptions/Timeline/List/Image…） | **1** | 1 | 11 | P0：CollapseGhost 内容全空白 |
| Table / Pagination / Upload / Carousel / QRCode | 0 | 3 | 22 | |
| Feedback（Modal/Confirm/Message/Notification/Tooltip/Tour/Drawer…） | 0 | 8 | 14 | |
| Navigation（Tabs/Steps/Transfer/Sidebar） | 0 | 6 | 15 | Polish 4 |
| Native（EditableText/OTP/FindBar/ShortcutRecorder…） | 0 | 2 | 11 | |
| Gallery 壳层（首页/侧栏/页头） | 0 | 2 | 9 | Polish 4 |
| Gallery 示例卡 / 代码视图 | 0 | 2 | 4 | P3 2 |
| Gallery 工具条（响应式/对比/可访问性） | 0 | 4 | 8 | |
| **合计** | **1** | **63** | **177** | P3 4、Polish 8 |

## 3. P0 / P1 结果

### 3.1 P0（1 项，已修）

| ID | 问题 | 根因与修复 |
| --- | --- | --- |
| D2-P0-01 | `CollapseGhost` 展开后的内容被画成全空白（滚到视口内仍无正文） | `ant/collapse.go` 在 ghost 模式下仍套 `ClipInset` / Overlay 裁剪，把内容裁掉；ghost 改回只保留 `Width(Fill)`，不上 `ClipInset`。有滚动态像素回归测试 `TestDisplay2CollapseGhostPaintsInScrolledHost`；Gallery 亮/暗截图复核。 |

### 3.2 P1（63 项）：**59 项完全关闭，1 项部分关闭，3 项明确接受 / 转后续**

状态：✅ 已关闭；⚠️ 部分关闭或按边界接受（均在 §5 记录）。

| 域 | P1 结果 | 关键修复 / 变更 |
| --- | --- | --- |
| Button/Slider | P1-01 ✅ P1-02 ✅ **P1-03 ⚠️ 部分** P1-04 ✅ | 紧凑档 RangeSlider 用应用层高度钉住原生 20/28px，消除游离刻度/月牙残影；Slider 焦点手柄 12px + 2.5px 主色 + halo，RangeSlider `FocusWithin` 并抹掉原生括号；**所有 Slider/RangeSlider 示例补实时读数**（`音量：30 · 评分：3` / `当前区间：…`），控件级 hover/focus 值气泡仍留后续；FloatButton square+description 去掉 `SingleLine` + `MinWidth` + 横向 padding，紧凑档 `HELP` 不再截成 `HE…`。 |
| Typography/Theme | 4/4 ✅ | Title H1–H5 用 `FixedLineHeight` 精确落 46/38/32/28/24px；HighContrast 派生文字色加深、焦点环改主色（默认主色对白 4.10:1）、默认主题外 Focus 不变；Link 示例/godoc 改为“系统浏览器打开，应用内路由请用原生 `ui.Link` / OnClick”；Locale 示例 `OnCleanup` 复位 + **Gallery 切页前复位**（Round 2 补），消除离开页面后首个新页仍显示 OK/Cancel。 |
| Layout | 2/2 ✅ | `SpaceCompact` 默认不再强制首项 `Grow`（自然宽）；新增 `SpaceCompactBlock` 专用于输入占满；Example 同步。Anchor 当前项加 `Current(ui.CurrentLocation)`，点击 / 回车都能读屏感知。 |
| TextInput | 4/4 ✅ | TextArea clear 移入框内右上角（Row 内 `Grow` 输入区 + 固定宽 clear）；TextInputBuffer 外层/内层 `Height(Fill)/MinHeight(0)/Overflow(Clip)`，多行 buffer 不再溢出 32px 框；EditableText 重写为常驻铅笔 + 单击/键盘进入、Enter/失焦保存、Esc 取消；`tools/statecapture` 加 `settle()` 推进 `Transition` 后再截图（hover / pressed 像素断言）。 |
| Forms | 5/6 ✅，F06 ⚠️ 接受 | Autocomplete 键入即触发 OnChange（去重）；Mentions ↑↓/Enter/Esc + listbox/option/selected 语义；Inline Form 内 Date/Time/DateRange 改 `Width(Fill)` 不压右侧按钮；FormItem 校验改 touched 门控（首帧不报错、首次值变化后校验，静态错误仍立即）；label→可访问名 / 点标签聚焦 / 错误 RoleAlert / 描述关联，显式 AriaLabel 优先；ColorPicker 尺寸与打开光环；RangeCalendar 按内容宽排布、翻月箭头回位；水平 Form 标签显示冒号。F06 TimeInput 是 MyGo 分段式输入、无 antd 下拉时间面板，按原生边界记录。 |
| Selection | 7/7 ✅ | ToggleGroup 文案改 **outline**（主色描边 + 主色字）；Segmented / ToggleGroup 补 hover / pressed；Checkbox/Radio 焦点环只圈 16px 本体；Switch 紧凑档扩轨宽/缩间隙，轨道文字不裁；RadioGroup 默认横向；SwitchWithLabel 可用可见文案作可访问名，显式 AriaLabel 优先。 |
| Select 家族 | 5/5 ✅ | TreeSelect 弹层内部滚动；SelectMulti 标签 Wrap、触发器随行增高；Cascader/TreeSelect 聚焦主色描边 + 2px 光环；Cascader 重开恢复路径、active 列；暗色浮层用 `BgElevated`；Dropdown 32px/危险/hover、菜单语义；Tree 展开箭头不选中节点；Select clear/arrow 互斥、多选禁用/上限/高度。SEL-11（Tree aria-selected）、SEL-13（Search popup 下边框 3px）定为 P2。 |
| Display 基础 | 3/3 ✅ | `CardBordered(false)` 加阴影；`CardHoverable` 三层阴影过渡；无标题 `CardExtra` 始终右对齐；Result 长标题/副标题换行；Badge processing 1.2s 脉冲；Avatar 方形圆角 / 各档字号；Badge/Avatar 反色恒白；Tag 预设/自定义色示例补齐。 |
| Display 高级 | 1/1 + P0 ✅ | Collapse `Expanded(isOpen)` + 200ms 高度/透明度动效；CollapseGhost 修复；Result/Descriptions 间距与换行；新增独立 Collapsible / Accordion / Masonry / BorderBeam 示例；**Collapsible / Accordion 补 200ms 高度 + 透明度过渡**（Round 2 发现旧文案称有动画但实际硬切，已补实现并加中间帧测试）。List 末行 1px 底边仍为 P2。 |
| Data | 3/3 ✅ | Table 尺寸重新映射（不传 16×16 / Middle 12×8 / Small 8×8 / Large 16×16）并补测试与示例第三张；分页“选项”三只各自独立 page 信号（不再 28 页被钳回 2 页）；Upload 用唯一 Key（空路径也稳定）并修正删除；行 hover / 排序底色 / 选中 hover / 汇总行 / 表头边框 / aria-sort / Pagination disabled 语义。 |
| Feedback | 8/8 ✅ | Modal 窄窗边距 + 长文滚动（footer 固定）；Confirm 默认 416px / 无关闭 / warning 图标；Notification 右上卡片按打开顺序堆叠、关闭上移（含 Dynamic 重建后，Round 2 NEW-01）；Tour 改真模态（DialogBase，Esc / 方向键 / 焦点隔离）；Tooltip 长文 250px 换行、默认延迟 100ms；Drawer 贴边 / 关闭按钮 / 宽度下限 160px；Message 长文换行 + 默认 3s；Alert 带描述度量；Banner 默认 warning；Popconfirm 图标/描述色；Popover 去多余分割线。Mentions / Anchor / FloatButton 由 Lead 补。 |
| Navigation | 5/6 ✅，NAV-P1-06 ⚠️ 部分 | Tabs 居中改逐页签下划线（对齐正确；居中模式无滑动墨条，P2）；Steps title-below / 点状 rail 全连到下一图标；`current==len` 全完成；900px 窄屏不折行；Transfer 固定 200px + 内部滚动；头部改三态全选 + `已选/总数` + 标题右对齐，**全选/反选下拉未做**；Tabs `tablist/tab/aria-selected` + 方向/Home/End，Sidebar menu/menuitem/selected/expanded + 方向键未做（P2）。 |
| Native | 1/2 ✅，NAT-02 ⚠️ 接受 | FindBar 计数 `RoleStatus`，按钮改「上一个/下一个」（Locale 新增 `FindPrevious/FindNext`）；EditableText 已重写；ShortcutRecorder `AriaLabel` 未落到 MyGo 可聚焦内部控件、清空按钮中文界面仍读 "Clear"——MyGo `v1.0.0-beta.14` 上游限制，godoc 写明，测试 SKIP 守卫（上游修复后自动断言）。示例字号由 `Rem(0.86)` 改 12；OTP 初始空与状态一致；Toolbar 文案改“当前不提供溢出收纳”；Buffer 示例改单行输入；FindBar 描述校正。 |
| Gallery 壳层 | 2/2 ✅ | 搜索无结果改中性「搜索结果」页头 + 清空 CTA（不再出现 `Gallery Gallery` / 开发者占位）；侧栏选中项文字按 WCAG 对比度提升（4 品牌 × 亮暗 ≥4.6:1）；宽屏工具条 `Wrap` + `NoShrink`（769–960 / 大尺寸标签不省略）；密度对比用专用 token（标准 32 / 紧凑 24，不受全局尺寸污染）；skip link 首 Tab 直达首卡「复制代码」；分类 `aria-expanded`；当前导航 `aria-current=page`；搜索期间强制展开分类；footer padding 顺序修正（FloatButton 不再压按钮）；展开代码「收起」移入代码区顶部 + 编辑器限高内滚；暗色代码外框与编辑器同底。 |
| Gallery 示例卡 | 2/2 ✅ | FloatButton 页避让修复；Collapsible / Accordion / Masonry / BorderBeam 四个原“共享单卡”页面各补独立示例（追加在注册表末尾，既有示例索引不位移；共享卡改为只映射 Meter / Anchor）；示例说明与实现对齐（ToggleGroup outline、Table 档位、Pagination 500 页、Masonry 轮流、OTP 初始空、Tooltip、EditableText 等）。 |
| Gallery 工具条 | 4/4 ✅ | T-01 标签截断→换行不缩；T-02 密度对比失真→专用 `densityCompareToken`；T-03 搜索空态占位→中性页头 + 移动顶栏同一页名；T-04 123 次 Tab→skip link + `FocusBind`。品牌色色块补 `RoleToggleButton + Checked`、hover 外环、浅色块深色对勾；对比度低的选中项已修。 |

**P1 统计**：63 = 59 完全关闭 + 1 部分（Slider 值反馈：示例读数已补，控件 Tooltip 留后续）+ 3 接受/后续（F06 TimeInput 原生边界、NAT-02 上游限制、NAV-P1-06 全选/反选下拉）。

### 3.3 Round 2 新发现并修复（4 项新 P1）

| ID / 域 | 问题 | 修复与回归 |
| --- | --- | --- |
| NEW-01（Feedback） | Notification 注册表只在首次看到某 `open` 信号时注册 `ui.Watch`；通知子树经 `ui.Dynamic` 重建后旧 Watch 被清理，重建后的卡片关闭时 `rev` 不再推进，后续通知不上移。Gallery 的 Notification 示例正好是 Dynamic + 同一 open，真实触发。 | `ant/feedback_more.go` 改为**每次构建都注册 Watch**（靠作用域清理）；`TestNotificationStackSurvivesDynamicRebuild`：Dynamic 重建第一条后关闭 A，断言 B 上移。反馈代理复跑多次重建 / 开关循环均正确。 |
| P1-04 残留（Type） | Locale 示例的 `OnCleanup` 晚于新页子树构建（Dynamic 先建新后清旧），切页后的第一个新页（如 Popconfirm）仍显示 OK/Cancel。 | `gallery/app.go` 的 `pageColumn` → `DynamicOn` 回调开头先 `ant.SetLocale(ant.DefaultLocale())`；`TestGalleryLeavingLocaleDemoDoesNotLeakIntoNextPage`（Theme 打开英文 → 切 Popconfirm → 按钮为确定/取消，无 OK/Cancel）。 |
| F-05b（Forms） | FormItem 无条件 `LabelledBy(labelText)` 会覆盖自带可见文案控件（Checkbox「我已阅读并同意」、Radio、SwitchWithLabel）的本名，读屏名与屏幕文字不一致（WCAG 2.5.3）。 | `buildScope` 增加共享 `selfNamed *bool`；Checkbox / CheckboxState / CheckboxGroup / Radio / Toggle / SwitchWithLabel 在 label 非空时标真；FormItem 对这类内容改用 `RoleGroup + Label`（同 MyGo `ui.Field` 的 namesItself 语义）。`TestUXFormsSelfNamedControlKeepsOwnLabel`；复审核对 Checkbox/Radio/Switch 本名保留、FormItem group 名正确、AriaLabel 优先仍成立。 |
| G2-P1-01（Gallery 壳层） | 侧栏「大」尺寸封顶 280px 后，首页卡片算法仍按 minCol=210 算，1280 宽首页从 3 列变 4 列（约 214px），「大文本缓…」等被截断。 | `gallery/home.go::overviewCardWidth` 在 `t.FontSize > 14` 时按字号同比放大 `minCol`（16px → 240px）；1280 大尺寸回到 3 列（约 290px），1440 → 4 列 / 253.8px，960 → 2 列 / 282.5px。`TestGalleryOverviewLargeKeepsReadableCardWidth` 断言首行 3 列、单卡 ≥240px。 |

另：Round 2 发现 Collapsible / Accordion 旧文案称“带 200ms 展开动画”但实际硬切（P2 级文案失真）；本轮已在 `ant/native.go::collapsiblePanel` 补同 Collapse 的 `MotionMid + Opacity/Size + Enter/Exit`，并加 `TestDisplay2CollapsibleAnimatesClose` 中间帧断言，文案现在属实。

**Round 2 签收**：16/16 个域均无未决 P0/P1；4 项新 P1 与 1 项 P2 文案/动效在签收前闭环。所有域仍保留 P2 清单（§6）。

## 4. 行为 / API 变更与有意取舍

**新增导出 API（均为兼容新增）**：

- `ant.SpaceCompactBlock(opts ...ControlOption) ui.Element`：用于把输入框 / 选择器等占满宽度；`SpaceCompact` 默认回到自然宽（修复被撑成两端）。
- `ant.Locale.FindPrevious` / `ant.Locale.FindNext`：FindBar 上一处 / 下一处，默认「上一个 / 下一个」。
- `internal.HighContrast(t *ui.Theme) bool`（internal 助手，供桥接判定高对比预设）。
- 因此控件构造函数口径由 **144 → 145**；`README` / `README.zh-CN` / 文档计数与 `api/ant.txt`、`api/internal.txt`、`api/ant-mobile.txt` 基线已重新生成。`api/ant-mobile.txt` 只是工具生成顺序差异，无新增 API。**未引入新依赖，未改 Go / MyGo 版本。**

**行为语义（有意向 antd 对齐，已有测试更新）**：

- FormItem 校验：首帧不报必填，首次值变化（含清空）后进入 touched 并校验；静态 `FormItemErrorText` 仍立即显示。`touched` 是 FormItem 局部信号，整棵 FormItem 被 `ui.Dynamic` 重建会重置（P2 边界）。
- Autocomplete：键入即 OnChange；Combobox 仍仅候选落定触发。外部 signal 重置后的 `notified` 同步是已知 P2。
- Steps `current == len(items)` 表示全部完成；`> len` 仍夹到末位（保留原 clamp 测试）。
- Radio.Button 系：`ToggleGroup` 按默认 **outline**；单按钮 `Toggle` 是主色实底 + 反色文字（单按钮开关，非连体组）。

**已知但不阻断的边界**：

- HighContrast 预设下焦点环改用 `Primary`；默认主色 #1677ff 对白 4.10:1，正常；若调用方 `HighContrast(WithPrimary(#faad14))` 这类浅主色，焦点环可能 <3:1（P2，已记录）。
- ShortcutRecorder 与 TimeInput 是 MyGo 原生能力边界，不在 ant 层硬造替代控件。
- Tooltip / Slider 值气泡等需浮层锚点 / 上溢的交互留后续；本轮已用示例实时读数缓解无法读值的问题。

## 5. 已接受 / 转后续的高优先项

| 项 | 状态 | 说明 / 后续建议 |
| --- | --- | --- |
| Button P1-03 Slider / RangeSlider 值反馈 | **部分** | 示例（滑动条与评分、双滑块范围、滑块刻度、滑轨禁用、固定步长、范围刻度与步长、范围滑块禁用）均加实时读数，用户可读到当前值；控件级 hover/focus/drag Tooltip 尚未实现——需 `Overlay` 锚定与上溢方案，单列后续任务（勿在 DrawOver 里上画气泡压到邻居）。 |
| Forms F06 TimeInput 时间面板 | **接受** | antd TimePicker 有下拉面板；本库是 MyGo 原生 12/24 小时分段输入。godoc / 页面简介已明确“非 antd 下拉时间面板”，不在 v2 假造。 |
| Navigation NAV-P1-06 Transfer 全选/反选下拉 | **部分/后续** | 三态全选、已选/总数、标题右对齐已做；`header-dropdown` 的全选/反选菜单未做（需新增 Locale 字段与菜单，留后续）。 |
| Native NAT-02 ShortcutRecorder 可访问名 | **接受（上游）** | `AriaLabel` 未落到 MyGo 内部可聚焦控件、中文界面清空按钮读英文 "Clear"；ant 层无解。`godoc` 写明，`ant/uiux_native_test.go` 以 SKIP 守卫，上游修后自动断言。 |
| HighContrast + 自定义浅主色 | **P2** | 默认 HighContrast 焦点 4.10:1 已修；浅色品牌主色下仍可能不足 3:1，建议按对比度回退。 |
| Collapsible/Accordion 的展开动画 | **已在本轮补** | Round 2 新发现文案失实；现已加 200ms 高度/透明度动效与测试（不再是后续）。 |

## 6. P2 清单（未全清，按域留后续）

> 177 项 P2 不是全部已修。本轮修复了与 P1/核心体验直接相关且位于写范围内的 P2（如 Segmented hover、Checkbox/Radio 焦点、Table 行 hover/aria-sort、Collapse 动效、ColorPicker 尺寸、Drawer 宽度下限、Toolbar 选中对比度、代码区展开体验等）；下面按域列出已知剩余 / 边界。**不把 P2 清零当作发布阻断条件**，但它们是下一轮 polish 的输入。

| 域 | 主要剩余 P2 / 边界 |
| --- | --- |
| Button / Slider | 值气泡（见上）；RangeSlider 组内聚焦时两颗手柄同亮（MyGo 不暴露具体 knob）；无 200/300ms 过渡；marks 不支持点击；Rating 焦点语义；暗色 defaultShadow 未做像素对照；FloatButton 长 description 撑宽而非 40px 内换行。 |
| Typography / Theme / Divider | 省略号无溢出 Tooltip；两行省略示例 1280 下不溢出；HighContrast+浅主色（见 §5）；Divider 点线亮色可见性待对照；预设指向 4.17:1 亮色注释对比度；`ant/preset.go` 等过期注释。 |
| Layout | Anchor 墨条无过渡动画；Split 分隔条 1px / hover 主色与 antd 2px / 浅蓝阶（MyGo 引擎 `split.go` 上游）；Split 读屏名仍 "Divider"；`SpaceCompactBlock` 首项若误放非输入控件仍会被 Grow 撑宽（godoc 已警告，可后续加显式 grow 参数）。 |
| TextInput | SearchInput clear 不触发 OnSubmit；DecimalInput 仍是 MyGo 原生 `−/+` 按钮（禁用态像可点）；Password 单眼图标；showCount 单行不显示；校验态 hover 无变化；TextArea 行高；DateRangeInput 仅 1 示例；`States` 已拆独立信号。 |
| Forms / 日期 | Autocomplete 外部 reset 后旧 notified 未同步（重新键入同文本可能漏一次 OnChange）；Mentions `expanded` 挂外层 group、无 `aria-activedescendant`；FormItem touched 为局部信号、整棵 Dynamic 重建会丢失；静态错误字段 `AccessInfo.Invalid=false`；显式 AriaLabel 字段失去点击标签聚焦（取舍）。 |
| Selection | CheckboxGroup 示例启用/禁用项仍共用 `agree`（会串联）；Switch 带文字示例全禁用且与“开关禁用”重复；Toggle/ToggleGroup 无 Size 示例；Segmented 无 300ms thumb 滑动；Toggle 无 pressed 态。 |
| Select 家族 | SEL-11 Tree aria-selected 未暴露；SEL-12 Tree/Cascader/TreeSelect 缺方向键导航（Tab+Enter 可用）；SEL-13 SelectSearch popup 顶边盖触发器 3px 下边框；SEL-19 Cascader 列宽/高度/分隔线未完全对齐；SEL-21 TreeSelect 父分支不可选；SEL-18/20/22/23 示例注释、覆盖、打开淡化、可访问名。 |
| Display 基础 | SkeletonActive 是透明度呼吸而非 antd 渐变扫光；Skeleton 段落间距/圆角；Result 留白偏紧；CardActions 非等宽；Badge 白字默认对比度（与 antd 默认一致）；Tag 示例孤立关闭叉 / 状态标签重复。 |
| Display 高级 | List 末行多 1px 底边；Timeline 仍是 v5 形态（pending 空心点 / Title/Description 堆叠）；Image 缩略图无 hover 遮罩、预览无组图切换；Meter 无可访问名称；`Descriptions` 的个别主题像素、其余 P2 未逐项重审。 |
| Data | 第三次点击取消排序（回调签名限制）；Carousel 箭头/自动播放进度点；Upload disabled/进度/错误态；Pagination 省略号静态；Table 树形箭头不可展开；QRCode 状态/颜色；Carousel 行高等。 |
| Feedback | Tour 末步按钮替换后焦点丢失 / 仍为右下卡片（无目标镂空）；Notification registry 按 `*ui.Context` 不清理 + 高度估算；Tooltip 无箭头；Mentions a11y 细节；Modal bodyMax 打开后改窗高不重算；Alert 默认图标 16 vs 14 未确认。 |
| Navigation | Tabs 居中改逐页签下划线后无滑动墨条（P1-01 的代价）；Steps hover 作用于当前步（未排除 active）；Tabs 仍是每个 tab 可 Tab 聚焦（无 roving tabindex）；Sidebar 无上下方向键 / Home/End；Transfer 全选/反选下拉、搜索框样式、操作按钮圆角/描边、行 ellipsis/行级 Disabled；Breadcrumb 示例注释。 |
| Native | EditableText 的 AriaLabel 挂在不可聚焦根 Row / 编辑态 TextField 未命名；未改动 Enter 保持编辑态（有意，但文案需注明）；IDE 代码区比例字体、文件树无 hover；ShortcutRecorder 示例全宽居中且缺录制/校验态；CodeEditor / RichTextEditor 只有只读示例；Scroll 示例无边界提示；NAT-06 基础示例排第二等。 |
| Gallery 壳层 / 工具条 | 触控目标：390 顶栏亮/暗 36×28、搜索清空 16×16、Drawer 关闭 24×24；对比模式部分 pane 无高度上限（Table/Upload）；品牌色只有可访问名，无可见名称/HEX Tooltip；skip link 常显 + 侧栏翻页滚动位置的观感为已知取舍；T-11 等。 |
| Gallery 示例卡 / 代码 | 示例覆盖缺口：10 页支持 Size 仍无尺寸示例（TextArea、Autocomplete、ColorPicker、Mentions、Toggle、ToggleGroup、Cascader、TreeSelect、TextInputBuffer、DateRangeInput），2 页无 Disabled 示例；26 页单示例、47 页 ≤2；ColorPicker 仍有两张“取色块”同名近似；代码片段无 `package/import` 头（按 docs/07 已说明复制到已导入 `ant`/`style`/`ui` 的 Go 文件，不再声称整文件可独立编译）；亮色代码注释对比度 4.17:1；展开后的“收起代码”随外层下滚会离开视口（代码内滚时仍在）。 |

**跨域浏览器 / 可访问性说明**：所有视觉与可访问性验证均基于 `ui.Tester` / 离屏截图 / 像素与几何探针，未做真实屏幕阅读器、触屏、RTL 或非 100% 缩放的逐项人工验收；带环境的端到端检查仍应以 Gallery 实际窗口与 CI 的跨平台容差基线补充。

## 7. 验证

本轮最终自测（2026-12-25，Windows / Go 1.27.3）：

- `gofmt -l`（所有跟踪的 `.go`）无输出；
- `go vet ./...` 无报错；
- `go test ./... -count=1` 全部通过（含 `ant`、`ant-mobile`、`samples`、`gallery`、`tools`、各示例包；1460 张逐示例基线与 4 张 Gallery 级基线逐字节通过）；
- `go run ./internal/check`：样式铁律检查通过；
- `go test ./gallery -run '^TestGalleryBaselines$' -count=1`：PASS（4 张）；
- `golangci-lint run ./...`（v2.15.0，与 CI 一致）：**0 issues**；
- API：`api/ant.txt` / `api/internal.txt` / `api/ant-mobile.txt` 用固定版本 apidiff 重新生成；`apidiff` 对照输出无 `Incompatible changes`。

**基线更新**：

- 逐示例 4 组合基线：`samples/testdata/golden/controls/` 由 1444 → **1460** 张（新增 4 个独立示例 = 16 张；全量重拍，696+ 张因有意视觉修复变化，含 Slider 示例读数 28 张）。
- Gallery 级 4 张：`gallery-light-standard.png`、`gallery-dark-standard.png`、`gallery-light-compact.png`、`gallery-dark-compact-largefont.png` 重拍；均通过二次比对。
- 截图基线生成方式（无专门脚本）：缺失的 Gallery 基线由 `go test ./gallery -run TestGalleryBaselines` 自动生成；逐示例可用 `GOLDEN_ONLY='滑动条与评分,双滑块范围,…' go test ./samples -run '^TestControlScreenshots$'` 局部重拍，或 `GOLDEN_OUT` 全量到临时目录后核对替换。

**新增回归测试（主要在 `ant/uiux_*_test.go`、`gallery/uiux_*.go`）**：覆盖各域 P1/P2 修复、焦点可见性、像素 / 几何断言、A11y 角色/名称/状态、Notification 重建、FormItem 自名、Gallery 搜索空态、工具条换行、密度对比、skip link、Locale 切页、大尺寸首页列宽、代码展开/收起等。另有 `tools/statecapture/main_test.go` 验证过渡态推进。

## 8. 证据索引

- Round 1 报告：`.audit/round1/audit-{button,type,layout,textinput,forms,selection,select,display1,display2,data,feedback,navigation,native,gallery-shell,gallery-cards,gallery-toolbar}.md`；索引 `.audit/round1/findings-index.md`。
- Round 2 复审：`.audit/round2/<domain>/`（多数含 `verdict.md`、探针日志、复拍截图；Gallery 壳层 Round 3 复验在 `.audit/round3/gallery-shell/`）。
- 修复后截图 / 探针：各域 `.audit/audit-*/`（Round 1 修复）、`.audit/round2/*/shots`。这些目录均被 `.gitignore` 忽略，**不作为发布产物提交**；关键结论已固化到本文与测试。
- 关联文档：[11 · antd 6.7.2 审核台账](11-antd-audit.md)、[07 · 示例与 Gallery](07-samples-gallery.md)、[16 · 移动端](16-mobile.md)、[06 · 开发计划](06-development-plan.md)。
