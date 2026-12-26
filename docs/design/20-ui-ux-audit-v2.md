# 20 · v2 全控件 + Gallery 深度 UI/UX 审核（antd 6.7.2）

> 执行日期：2026-12-24 ~ 2026-12-25（Round 3 追加至 2026-12-25）。范围：v2 桌面 `ant` 全控件、**105 个控件页 / 389 个示例**，以及 Gallery 壳层（首页 / 侧栏 / 页头 / 工具条 / 示例卡 / 代码区）。
> 基线提交：Round 1/2 起点 `ee8e7e9`，Round 3 起点 `f8963ca`。原始审核报告、探针与截图在 `.audit/round1/`、`.audit/round2/`、`.audit/round3/`（gitignore，不入库）；**§4–§8 是 Round 1/2 当时的历史记录，最终状态与 Round 3 结果以 §9 为准**。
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
5. **Round 3（P2 清零）**：用户指出 NumberInput 截图问题并要求“未解决项全部解决”；14 个域并行修复仍开放的 P2（并补做原接受边界 TimeInput 面板、ShortcutRecorder 自绘等），2 个域只读盘点 Gallery 示例覆盖并转交修复；随后追加“动效重点对齐 antd”。结果见 §9。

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

### 3.2 Round 1/2 P1（63 项，历史）：**59 项完全关闭，1 项部分关闭，3 项明确接受 / 转后续**

> Round 3 已关闭其中的 ⚠️ 项（Slider 值气泡、TimeInput 面板、Transfer 全选/反选下拉、ShortcutRecorder 自绘、HighContrast 浅主色焦点），详见 §9.3；下表保留 Round 1/2 当时状态。

状态：✅ 已关闭；⚠️ 部分关闭或按边界接受（均在 §5 记录）。

| 域 | P1 结果 | 关键修复 / 变更 |
| --- | --- | --- |
| Button/Slider | P1-01 ✅ P1-02 ✅ **P1-03 ⚠️ 部分** P1-04 ✅ | 紧凑档 RangeSlider 用应用层高度钉住原生 20/28px，消除游离刻度/月牙残影；Slider 焦点手柄 12px + 2.5px 主色 + halo，RangeSlider `FocusWithin` 并抹掉原生括号；**所有 Slider/RangeSlider 示例补实时读数**（`音量：30 · 评分：3` / `当前区间：…`），控件级 hover/focus 值气泡仍留后续；FloatButton square+description 去掉 `SingleLine` + `MinWidth` + 横向 padding，紧凑档 `HELP` 不再截成 `HE…`。 |
| Typography/Theme | 4/4 ✅ | Title H1–H5 用 `FixedLineHeight` 精确落 46/38/32/28/24px；HighContrast 派生文字色加深、焦点环改主色（默认主色对白 4.10:1）、默认主题外 Focus 不变；Link 示例/godoc 改为“系统浏览器打开，应用内路由请用原生 `ui.Link` / OnClick”；Locale 示例 `OnCleanup` 复位 + **Gallery 切页前复位**（Round 2 补），消除离开页面后首个新页仍显示 OK/Cancel。 |
| Layout | 2/2 ✅ | `SpaceCompact` 默认不再强制首项 `Grow`（自然宽）；新增 `SpaceCompactGrowFirst`（`SpaceCompactBlock` 保留为兼容别名并标 `Deprecated:`）用于输入占满；Example 同步。Anchor 当前项加 `Current(ui.CurrentLocation)`，点击 / 回车都能读屏感知。 |
| TextInput | 4/4 ✅ | TextArea clear 移入框内右上角（Row 内 `Grow` 输入区 + 固定宽 clear）；TextInputBuffer 外层/内层 `Height(Fill)/MinHeight(0)/Overflow(Clip)`，多行 buffer 不再溢出 32px 框；EditableText 重写为常驻铅笔 + 单击/键盘进入、Enter/失焦保存、Esc 取消；`tools/statecapture` 加 `settle()` 推进 `Transition` 后再截图（hover / pressed 像素断言）。 |
| Forms | 5/6 ✅，F06 ⚠️ 接受 | Autocomplete 键入即触发 OnChange（去重）；Mentions ↑↓/Enter/Esc + listbox/option/selected 语义；Inline Form 内 Date/Time/DateRange 改 `Width(Fill)` 不压右侧按钮；FormItem 校验改 touched 门控（首帧不报错、首次值变化后校验，静态错误仍立即）；label→可访问名 / 点标签聚焦 / 错误 RoleAlert / 描述关联，显式 AriaLabel 优先；ColorPicker 尺寸与打开光环；RangeCalendar 按内容宽排布、翻月箭头回位；水平 Form 标签显示冒号。F06 TimeInput 是 MyGo 分段式输入、无 antd 下拉时间面板，按原生边界记录。 |
| Selection | 7/7 ✅ | ToggleGroup 文案改 **outline**（主色描边 + 主色字）；Segmented / ToggleGroup 补 hover / pressed；Checkbox/Radio 焦点环只圈 16px 本体；Switch 紧凑档扩轨宽/缩间隙，轨道文字不裁；RadioGroup 默认横向；SwitchWithLabel 可用可见文案作可访问名，显式 AriaLabel 优先。 |
| Select 家族 | 5/5 ✅ | TreeSelect 弹层内部滚动；SelectMulti 标签 Wrap、触发器随行增高；Cascader/TreeSelect 聚焦主色描边 + 2px 光环；Cascader 重开恢复路径、active 列；暗色浮层用 `BgElevated`；Dropdown 32px/危险/hover、菜单语义；Tree 展开箭头不选中节点；Select clear/arrow 互斥、多选禁用/上限/高度。SEL-11（Tree aria-selected）、SEL-13（Search popup 下边框 3px）定为 P2。 |
| Display 基础 | 3/3 ✅ | `CardBordered(false)` 加阴影；`CardHoverable` 三层阴影过渡；无标题 `CardExtra` 始终右对齐；Result 长标题/副标题换行；Badge processing 1.2s 脉冲（曲线已由 Round 89 §97 对齐 CSS ease-in-out）；Avatar 方形圆角 / 各档字号；Badge/Avatar 反色恒白；Tag 预设/自定义色示例补齐。 |
| Display 高级 | 1/1 + P0 ✅ | Collapse `Expanded(isOpen)` + 200ms 高度/透明度动效；CollapseGhost 修复；Result/Descriptions 间距与换行；新增独立 Collapsible / Accordion / Masonry / BorderBeam 示例；**Collapsible / Accordion 补 200ms 高度 + 透明度过渡**（Round 2 发现旧文案称有动画但实际硬切，已补实现并加中间帧测试）。List 末行 1px 底边仍为 P2。 |
| Data | 3/3 ✅ | Table 尺寸重新映射（不传 16×16 / Middle 12×8 / Small 8×8 / Large 16×16）并补测试与示例第三张；分页“选项”三只各自独立 page 信号（不再 28 页被钳回 2 页）；Upload 用唯一 Key（空路径也稳定）并修正删除；行 hover / 排序底色 / 选中 hover / 汇总行 / 表头边框 / aria-sort / Pagination disabled 语义。 |
| Feedback | 8/8 ✅ | Modal 窄窗边距 + 长文滚动（footer 固定）；Confirm 默认 416px / 无关闭 / warning 图标；Notification 默认 stack（最新在顶、>3 条折叠缩放/裁切、悬停展开，Round 11 对齐；含 Dynamic 重建后的重排，Round 2 NEW-01）；Tour 改真模态（DialogBase，Esc / 方向键 / 焦点隔离）；Tooltip 长文 250px 换行、默认延迟 100ms；Drawer 贴边 / 关闭按钮 / 宽度下限 160px；Message 长文换行 + 默认 3s；Alert 带描述度量；Banner 默认 warning；Popconfirm 图标/描述色；Popover 去多余分割线。Mentions / Anchor / FloatButton 由 Lead 补。 |
| Navigation | 5/6 ✅，NAV-P1-06 ⚠️ 部分 | Tabs 居中改逐页签下划线（对齐正确；居中模式无滑动墨条，P2）；Steps title-below / 点状 rail 全连到下一图标；`current==len` 全完成；900px 窄屏不折行；Transfer 固定 200px + 内部滚动；头部改三态全选 + `已选/总数` + 标题右对齐，**全选/反选下拉未做**；Tabs `tablist/tab/aria-selected` + 方向/Home/End，Sidebar menu/menuitem/selected/expanded + 方向键未做（P2）。 |
| Native | 1/2 ✅，NAT-02 ⚠️ 接受 | FindBar 计数 `RoleStatus`，按钮改「上一个/下一个」（Locale 新增 `FindPrevious/FindNext`）；EditableText 已重写；ShortcutRecorder `AriaLabel` 未落到 MyGo 可聚焦内部控件、清空按钮中文界面仍读 "Clear"——MyGo `v1.0.0-beta.14` 上游限制，godoc 写明，测试 SKIP 守卫（上游修复后自动断言）。示例字号由 `Rem(0.86)` 改 12；OTP 初始空与状态一致；Toolbar 文案改“当前不提供溢出收纳”；Buffer 示例改单行输入；FindBar 描述校正。 |
| Gallery 壳层 | 2/2 ✅ | 搜索无结果改中性「搜索结果」页头 + 清空 CTA（不再出现 `Gallery Gallery` / 开发者占位）；侧栏选中项文字按 WCAG 对比度提升（4 品牌 × 亮暗 ≥4.6:1）；宽屏工具条 `Wrap` + `NoShrink`（769–960 / 大尺寸标签不省略）；密度对比用专用 token（标准 32 / 紧凑 24，不受全局尺寸污染）；skip link 首 Tab 直达首卡「复制代码」；分类 `aria-expanded`；当前导航 `aria-current=page`；搜索期间强制展开分类；footer padding 顺序修正（FloatButton 不再压按钮）；展开代码「收起」移入代码区顶部 + 编辑器限高内滚；暗色代码外框与编辑器同底。 |
| Gallery 示例卡 | 2/2 ✅ | FloatButton 页避让修复；Collapsible / Accordion / Masonry / BorderBeam 四个原“共享单卡”页面各补独立示例（追加在注册表末尾，既有示例索引不位移；共享卡改为只映射 Meter / Anchor）；示例说明与实现对齐（ToggleGroup outline、Table 档位、Pagination 500 页、Masonry 轮流、OTP 初始空、Tooltip、EditableText 等）。 |
| Gallery 工具条 | 4/4 ✅ | T-01 标签截断→换行不缩；T-02 密度对比失真→专用 `densityCompareToken`；T-03 搜索空态占位→中性页头 + 移动顶栏同一页名；T-04 123 次 Tab→skip link + `FocusBind`。品牌色色块补 `RoleToggleButton + Checked`、hover 外环、浅色块深色对勾；对比度低的选中项已修。 |

**P1 统计（Round 1/2 当时）**：63 = 59 完全关闭 + 1 部分（Slider 值反馈：示例读数已补，控件 Tooltip 留后续）+ 3 接受/后续（F06 TimeInput 原生边界、NAT-02 上游限制、NAV-P1-06 全选/反选下拉）。Round 3 已将上述 4 项全部解决（§9.3）。

### 3.3 Round 2 新发现并修复（4 项新 P1）

| ID / 域 | 问题 | 修复与回归 |
| --- | --- | --- |
| NEW-01（Feedback） | Notification 注册表只在首次看到某 `open` 信号时注册 `ui.Watch`；通知子树经 `ui.Dynamic` 重建后旧 Watch 被清理，重建后的卡片关闭时 `rev` 不再推进，后续通知不上移。Gallery 的 Notification 示例正好是 Dynamic + 同一 open，真实触发。 | `ant/feedback_more.go` 改为**每次构建都注册 Watch**（靠作用域清理）；`TestNotificationStackSurvivesDynamicRebuild`：Dynamic 重建第一条后关闭 A，断言 B 上移。反馈代理复跑多次重建 / 开关循环均正确。 |
| P1-04 残留（Type） | Locale 示例的 `OnCleanup` 晚于新页子树构建（Dynamic 先建新后清旧），切页后的第一个新页（如 Popconfirm）仍显示 OK/Cancel。 | `gallery/app.go` 的 `pageColumn` → `DynamicOn` 回调开头先 `ant.SetLocale(ant.DefaultLocale())`；`TestGalleryLeavingLocaleDemoDoesNotLeakIntoNextPage`（Theme 打开英文 → 切 Popconfirm → 按钮为确定/取消，无 OK/Cancel）。 |
| F-05b（Forms） | FormItem 无条件 `LabelledBy(labelText)` 会覆盖自带可见文案控件（Checkbox「我已阅读并同意」、Radio、SwitchWithLabel）的本名，读屏名与屏幕文字不一致（WCAG 2.5.3）。 | `buildScope` 增加共享 `selfNamed *bool`；Checkbox / CheckboxState / CheckboxGroup / Radio / Toggle / SwitchWithLabel 在 label 非空时标真；FormItem 对这类内容改用 `RoleGroup + Label`（同 MyGo `ui.Field` 的 namesItself 语义）。`TestUXFormsSelfNamedControlKeepsOwnLabel`；复审核对 Checkbox/Radio/Switch 本名保留、FormItem group 名正确、AriaLabel 优先仍成立。 |
| G2-P1-01（Gallery 壳层） | 侧栏「大」尺寸封顶 280px 后，首页卡片算法仍按 minCol=210 算，1280 宽首页从 3 列变 4 列（约 214px），「大文本缓…」等被截断。 | `gallery/home.go::overviewCardWidth` 在 `t.FontSize > 14` 时按字号同比放大 `minCol`（16px → 240px）；1280 大尺寸回到 3 列（约 290px），1440 → 4 列 / 253.8px，960 → 2 列 / 282.5px。`TestGalleryOverviewLargeKeepsReadableCardWidth` 断言首行 3 列、单卡 ≥240px。 |

另：Round 2 发现 Collapsible / Accordion 旧文案称“带 200ms 展开动画”但实际硬切（P2 级文案失真）；本轮已在 `ant/native.go::collapsiblePanel` 补同 Collapse 的 `MotionMid + Opacity/Size + Enter/Exit`，并加 `TestDisplay2CollapsibleAnimatesClose` 中间帧断言，文案现在属实。

**Round 2 签收**：16/16 个域均无未决 P0/P1；4 项新 P1 与 1 项 P2 文案/动效在签收前闭环。所有域仍保留 P2 清单（§6）。

## 4. Round 1/2 行为 / API 变更与有意取舍（历史；Round 3 见 §9.1）

> 本章记录 Round 1/2 当时新增的 API 与取舍；Round 3 又新增了一批 API 并改变若干行为，**当前完整清单以 §9.1 为准**。

**新增导出 API（均为兼容新增）**：

- `ant.SpaceCompactGrowFirst(items ...func()) ui.Element`：撑满可用宽度且仅首项 `Grow`，用于「输入框 + 按钮」等组合；`ant.SpaceCompactBlock(items ...func())` 保留为兼容别名并标 `Deprecated:`（同行为）。`SpaceCompact` 默认回到自然宽（修复被撑成两端）。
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

## 5. Round 1/2 已接受 / 转后续的高优先项（历史；Round 3 关闭结果见 §9.3）

| 项 | 状态 | 说明 / 后续建议 |
| --- | --- | --- |
| Button P1-03 Slider / RangeSlider 值反馈 | **部分** | 示例（滑动条与评分、双滑块范围、滑块刻度、滑轨禁用、固定步长、范围刻度与步长、范围滑块禁用）均加实时读数，用户可读到当前值；控件级 hover/focus/drag Tooltip 尚未实现——需 `Overlay` 锚定与上溢方案，单列后续任务（勿在 DrawOver 里上画气泡压到邻居）。 |
| Forms F06 TimeInput 时间面板 | **接受** | antd TimePicker 有下拉面板；本库是 MyGo 原生 12/24 小时分段输入。godoc / 页面简介已明确“非 antd 下拉时间面板”，不在 v2 假造。 |
| Navigation NAV-P1-06 Transfer 全选/反选下拉 | **部分/后续** | 三态全选、已选/总数、标题右对齐已做；`header-dropdown` 的全选/反选菜单未做（需新增 Locale 字段与菜单，留后续）。 |
| Native NAT-02 ShortcutRecorder 可访问名 | **接受（上游）** | `AriaLabel` 未落到 MyGo 内部可聚焦控件、中文界面清空按钮读英文 "Clear"；ant 层无解。`godoc` 写明，`ant/uiux_native_test.go` 以 SKIP 守卫，上游修后自动断言。 |
| HighContrast + 自定义浅主色 | **P2** | 默认 HighContrast 焦点 4.10:1 已修；浅色品牌主色下仍可能不足 3:1，建议按对比度回退。 |
| Collapsible/Accordion 的展开动画 | **已在本轮补** | Round 2 新发现文案失实；现已加 200ms 高度/透明度动效与测试（不再是后续）。 |

## 6. Round 1/2 P2 清单（历史；Round 3 清零与剩余边界见 §9.4）

> 下表是 Round 1/2 当时的 P2 剩余；**Round 3 已逐域修复并给出证据，最终已关闭项与真正剩余/上游边界见 §9.4**。历史文字中“未全清/留后续”不表示当前状态。

| 域 | 主要剩余 P2 / 边界 |
| --- | --- |
| Button / Slider | 值气泡（见上）；RangeSlider 组内聚焦时两颗手柄同亮（MyGo 不暴露具体 knob）；无 200/300ms 过渡；marks 不支持点击；Rating 焦点语义；暗色 defaultShadow 未做像素对照；FloatButton 长 description 撑宽而非 40px 内换行。 |
| Typography / Theme / Divider | 省略号无溢出 Tooltip；两行省略示例 1280 下不溢出；HighContrast+浅主色（见 §5）；Divider 点线亮色可见性待对照；预设指向 4.17:1 亮色注释对比度；`ant/preset.go` 等过期注释。 |
| Layout | Anchor 墨条 300ms 过渡（`feedback_more.go`，由 feedback 域处理）；Split 分隔条 1px / hover 主色与 antd 2px / `controlItemBgHover → Active → ActiveHover`（MyGo 引擎 `split.go` 上游，无宽度/颜色 API）；Split 读屏名仍 "Divider"（MyGo 硬编码，BLOCKED-UPSTREAM）；`SpaceCompactGrowFirst` 的首项须为输入类（godoc 已明示），纯按钮组应使用 `SpaceCompact`。 |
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

## 7. Round 1/2 验证（历史；最终验证见 §9.5）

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

## 8. Round 1/2 证据索引（Round 3 证据见 §9.6）

- Round 1 报告：`.audit/round1/audit-{button,type,layout,textinput,forms,selection,select,display1,display2,data,feedback,navigation,native,gallery-shell,gallery-cards,gallery-toolbar}.md`；索引 `.audit/round1/findings-index.md`。
- Round 2 复审：`.audit/round2/<domain>/`（多数含 `verdict.md`、探针日志、复拍截图；Gallery 壳层 Round 3 复验在 `.audit/round3/gallery-shell/`）。
- 修复后截图 / 探针：各域 `.audit/audit-*/`（Round 1 修复）、`.audit/round2/*/shots`。这些目录均被 `.gitignore` 忽略，**不作为发布产物提交**；关键结论已固化到本文与测试。
- 关联文档：[11 · antd 6.7.2 审核台账](11-antd-audit.md)、[07 · 示例与 Gallery](07-samples-gallery.md)、[16 · 移动端](16-mobile.md)、[06 · 开发计划](06-development-plan.md)。

## 9. Round 3：P2 清零、NumberInput 与动效对齐（2026-12-25，最终状态）

### 9.0 触发与范围

- 用户截图指出 **NumberInput** 默认态无上下步进箭头、Small 框只剩括号状边框、箭头游离；并要求把 Round 1/2 仍未解决的 P2 “全部解决”。随后补充“**动画方面重点与 ant design 对齐**”。
- 14 个域并行修复 P2（另 2 个 Gallery 只读盘点域、1 个动效审计域），统一在 `f8963ca` 之上的工作区完成；所有证据在 `.audit/round3/`（不提交）。
- 动效：以“**对齐 antd 6.7.2 的进入/退出曲线与关键流程动效**”为目标；`audit-motion` 先完成源码级审计（见 §9.7），高优先级项已在最终冻结前落地（结果见 §9.8）。若某些项确受 MyGo 引擎/API 限制，登记在 §9.4，不夸大。

### 9.1 Round 3 新增 API（均为兼容新增）

| 类别 | 新增 | 说明 |
| --- | --- | --- |
| 布局 | `SpaceCompactGrowFirst(items ...func()) ui.Element` | 撑满且只让首项 `Grow`，用于「输入 + 按钮」；旧 `SpaceCompactBlock` 保留为 `Deprecated:` 兼容别名。 |
| 展示 | `CardActionsEach(items ...func()) CardOption`、`ImageGroup(items []ui.ImageSource, opts ...ImageOption) ui.Element`、`MeterLabel(s string) MeterOption` | 卡片 actions 等宽、组图共享预览与左右切换、Meter 自定义朗读名。 |
| 输入 | `SearchEnterButton() ControlOption`、`InputShowCount() ControlOption` | SearchInput 主色实底 Enter 按钮；单行 TextInput 框内字数 `n / max`。 |
| 选择 | `ToggleGroupSolid() ControlOption`、`TransferItem.Disabled bool` | Radio.Button 实底样式；穿梭框行级禁用。 |
| 数据 | `TableOnSortClear(func(col string)) TableOption`、`TableExpandable(children func(row int) []int, expanded *ui.Set[int]) TableOption`、`UploadStatus`（`UploadDone`/`UploadUploading`/`UploadError`）、`UploadFile.Status/Percent/Error`、`UploadDisabled()`、`UploadOnReject(func([]UploadFile))`、`QRCodeStatusKind`（`QRCodeActive/Loading/Expired/Scanned`）、`QRCodeColor/QRCodeBgColor/QRCodeBordered/QRCodeStatus/QRCodeOnRefresh` | 第三次点击取消排序、树形表格、上传进度/错误/禁用/拒绝、二维码状态与配色。 |
| Locale | `QRCodeExpired/QRCodeScanned/QRCodeRefresh/UploadError`、`NumberIncrease/NumberDecrease`、`TableExpand/TableCollapse`、`TransferSelectAll/TransferDeselectAll/TransferSelectInvert/TransferSelectMenu` | 默认中文；选择类旧自定义 Locale 字段为空时回退默认值。 |

- **构造口径**：144（Round1 前）→ 145（Round1）→ **147**（Round3 新增 `SpaceCompactGrowFirst`、`ImageGroup`、`CardActionsEach`、`MeterLabel`、`TableExpandable` 等按 `tools/docsite/constructors_test.go` 口径计入；实际以 `tools/docsite` 统计与 `api/ant.txt` 为准）。
- **示例口径**：105 页 / 365 片段 → **105 页 / 389 片段**（Round 3 新增示例都归入既有页面，页数不变；Web/WASM 口径 86/341 → **86/356**）；逐示例基线与 4 张 Gallery 基线全量重拍（**1556** 张，`tools/docsite` stats 测试通过）。
- `api/ant.txt`、`api/internal.txt`、`api/ant-mobile.txt` 用固定版本 apidiff 重新生成；没有删除或改签名。

### 9.2 Round 3 行为变化与设计取舍

- **NumberInput**：enabled 时步进按钮**常显**（与 antd 6.7.2 默认 `handleVisible="auto"` 不同，是为可发现性有意采用）；disabled / readonly 隐藏。步进按钮有 `NumberIncrease/NumberDecrease` 朗读名，可 Tab 聚焦、Enter 步进。外框内输入区 `MinWidth(0)/MinHeight(0)`、高度扣描边；Small/Middle/Large 与紧凑密度都不再溢出。修复根因是 MyGo `ui.TextInput` 基础样式带 `MinWidth(80)/MinHeight(28)`，而外框固定 90px。
- **SearchInput**：默认改为白底描边的 icon-only 按钮（antd 默认），`SearchEnterButton()` 切主色实底；`AllowClear` 清除也触发 `OnSubmit`。单行 `InputShowCount()`；Password 二态显示用 Eye + 斜线绘制（MyGo 无 EyeInvisible 图标）；Input status 悬停走语义 hover 色；TextArea 行高按 antd 1.5715。
- **TimeInput**：在原生 12/24 小时分段编辑之上增加**右侧时钟按钮 + HH/MM 两列面板**（listbox/option、选中/active descendant、↑↓/→/Enter/Esc、点击小时保持/点击分钟提交并关闭）；原分段键入与 ↑↓ 步进保持。Disabled/ReadOnly 不出按钮；零值以当天承载。
- **ShortcutRecorder**：改为 **ant 自绘**（不再只是 MyGo 原生控件）：可聚焦 ButtonBase 接受 AriaLabel，清空/取消走 Locale，录制组合键、校验拒绝（Danger/保持录制）、Esc 取消、Delete 清空、失焦结束。NAT-02 上游限制解除。
- **EditableText**：Enter 总是退出（未改动不写回、不触发 OnChange）；AriaLabel 落可聚焦按钮，编辑态 TextField 继承命名。
- **Mentions a11y**：`TextInput` 提供包内 `captureTextInput`，Mentions 把 `Expanded` / `ActiveDescendant` 挂在真正持焦点的内层 TextField（此前挂外层包装，读屏看不到）；listbox/option/selected 与高亮项 active descendant 生效。
- **SEL-13 SelectSearch 弹层**：因 MyGo `ComboboxBase` 的 `anchorTo` 未导出且 `Popup` 固定以输入元素为锚，ant 层把 SelectSearch 输入撑满外框（高度=外框、内边距移到输入、右端箭头/清除按钮改为绝对定位叠加），使弹层与外框同宽、顶部在外框底 +4，不再压住 3px 底边框；有 `TestUIUXTooltip...` 之外不影响其它弹层。Small/Middle/Large 与紧凑一致。**残余**：左缘相对外框约有 4px 缩进（MyGo popup 定位内部），无 expose API 可调。
- **Select 家族**：Tree 接 `ui.TreeBase(...).Select`（aria-selected + 方向键/Home/End/←→ 等）；TreeSelect 父分支可选中，点 switcher 仅展开；Cascader 列宽 111/高 180/边框/键盘；trigger 打开后已选文案淡化。旧测试 `TestTreeSelectBranchExpandsWithoutSelecting` 改名 `TestTreeSelectParentSelectableAndSwitcherExpands`。
- **Breadcrumb**：末项若配置 Href/OnClick/Menu 也按 antd 渲染为可交互链接（当前正文色、可聚焦/展开菜单）；未配置交互的末项仍为纯文本。链接加 `margin-inline: -4px` 抵消 4px 内边距，首项文字与内容左缘对齐、文字末到分隔符为 8px。
- **Form**：`AutoComplete/Combobox` 外部 reset 后同步 `notified`（reset→重新键入/点选同名候选都能再触发 OnChange）；FormItem `touched` 提升到 `formConfig.touched`（按 label 复用，Dynamic 无关重建不丢错误；同一 Form 同 label 共享，整 Form 重建重置）；静态 `FormItemErrorText` 使字段 `AccessInfo.Invalid=true`；显式 AriaLabel 字段点击标签仍聚焦（隐藏命名标签覆盖读屏名，可见标签不改名）。
- **Table**：`TableOnSortClear` 让第三次点击取消排序时不误报 OnSort；`TableExpandable`（`expanded=nil` 自管、受控 Set、箭头展开/收起、逐级缩进、隐藏后代）；空态走 `Empty`；分页省略号悬停双箭头 ±5 页；表头全选 HitSlop 32×32 但可见框仍 32×16；`TableExpandable + TablePageSize` 组合**未实现**（godoc 注明）。
- **Upload / QRCode / Carousel / Pagination**：Upload 行内 uploading 进度/error/disabled/picker Filters/OnReject；QRCode 状态覆盖层/颜色/bg/bordered/onRefresh；Carousel 32px hit 箭头（16px 透明 chevron）、当前点 24px、16→24 自动进度、hover 暂停、dots 不占行；Pagination 省略号交互与 `AccessSelected`。
- **Feedback**：Tour 末步/方向键后焦点回当前主按钮；Notification 注册表引用计数 + 卸载清理、卡片实测高度变化重排、默认 4.5s（显式 0 常驻；hover 暂停未做，**已由 §13 关闭**）；Tooltip 箭头；ContextMenu 度量；Watermark 16px/-22° 奇偶错位；Anchor 墨条 300ms；FloatButton 长 description 固定 40px 换行；Modal bodyMax 随窗高重算；Alert 默认图标 14；Drawer 关闭按钮 36×36（项目触控口径取舍，antd 为 24）。
- **Navigation**：Tabs 居中恢复全局墨条 300ms（基于本帧 tab 几何求差，resize 对齐）、roving tabindex；Steps 当前步 hover 不变；Sidebar RoleMenu + FocusGroup 方向键/Home/End/循环 + 缩进重算；Transfer 头部全选/取消全选/反选（只作用可见未禁用）、行级 Disabled、标准 TextInput 搜索（放大镜前缀+AllowClear+32px）、24×24 操作按钮、行高/ellipsis/空态。
- **Display**：Badge 对比自适应；Tag 高 21/padding 7/关闭 icon 距 3；Avatar image Label；SkeletonActive 1.4s 无限渐变扫光（ReduceMotion 静态）+ 间距/圆角；Result 48/32 留白；Timeline 6.x 三列 + pending 主色旋转；Descriptions bordered 无冒号；Image hover/focus 遮罩 + 预览工具条 + `ImageGroup` 组图；List 末行不再有底边（改为非首行顶线）。
- **Native**：IDE 等宽字体/常量 hover；ChartPlot Fill；PreviewCard 受控打开示例；Scroll 边界提示；OTP/FindBar 新示例；RemoteImage 256 解码；`MeterLabel` + 示例文字不只靠颜色；Link disabled 不可聚焦/NotAllowed。
- **Gallery**：390 顶栏 36 高；搜索清空 24/36；769 工具条不越界；T-11 对比 pane 同高 174 + pane 内滚；品牌色 Tooltip 名称 #HEX（390 常显）；搜索清空回原页；抽屉深页不自动滚；gutter 24/16；面包屑可点；IDE 标题单一；skip link 首个 Tab 且 FocusVisible 才显示；侧栏翻页滚动；sticky 收起代码条；亮色代码注释 #57606a 对比 5.86:1。
- **Round 3 示例**：新增三档尺寸（ColorPicker/Cascader/TreeSelect/TextArea/Autocomplete/Mentions/DateRange/TextInputBuffer）、Rating 尺寸、Selection 变体、Native 9 例、Upload 状态/禁用、QRCode 状态配色、ImageGroup、Table 树形/排序取消回调等；ColorPicker 两张「取色块」重名消除（extrademo 改「取色块三档尺寸」）；新增 `pageOverrides` 与 pageSummary 同步。

### 9.3 Round 3 对原高优先项 / 接受边界的关闭结果

| 原项 | Round 3 结果 |
| --- | --- |
| Button P1-03 Slider/RangeSlider 值反馈 | **已关闭**：控件级值气泡（悬停/按下/FocusVisible；RangeSlider 只活动柄显示气泡与 halo）；200/300ms 过渡；marks 点击；Rating 语义与三档尺寸 15/20/25px；Button 阴影 token。RangeSlider 精确“哪只 knob 有焦点”仍为近似（见 §9.4）。 |
| Forms F06 TimeInput 面板 | **已关闭**：时钟按钮 + HH/MM 两列面板（见 §9.2）；不再是“非 antd 面板”的接受边界。 |
| Navigation NAV-P1-06 Transfer 全选/反选 | **已关闭**：头部下拉全选/取消全选/反选 + 只作用可见未禁用项；新增 4 个 Locale 字段。 |
| Native NAT-02 ShortcutRecorder | **已关闭**：ant 层自绘，AriaLabel 落可聚焦按钮、Clear/Cancel 走 Locale、录制/校验/清空/Esc 全有测试。 |
| HighContrast + 浅自定义主色焦点 | **已关闭**：按对比度回退 `out.Text`；#faad14 等浅主色 <3:1 时回退，默认 #1677ff 保持。 |
| Collapsible/Accordion | 之前已补 200ms 内容区动画；Round 3 追加 header 颜色 300ms + 箭头 Right 旋转 90° 的 Pose 300ms 对齐（已落地并有测试）。 |

### 9.4 Round 3 P2 逐域最终状态与真正剩余

| 域 | 本轮关闭（代表项） | 仍剩余 / 上游边界 |
| --- | --- | --- |
| Button / Slider / Rating | 值气泡、过渡、marks、Rating 语义+Size、阴影、disabled/hover、FloatButton 长描述（feedback 域） | RangeSlider Tab 到高柄不改值时活动柄不切换（MyGo 引擎消费 Tab、`FocusWithin` 仅 bool，无 focused 子节点 API）；值气泡画在 DrawOver、贴顶可能裁剪；Rating 每星一个 Tab 站（同 rc-rate） |
| Typography / Theme / Divider | Ellipsis 截断才出 Tooltip、两行省略示例真溢出、浅主色焦点回退、点线 2px、CodeBlock 行高、注释清理 | 示例代码在 Gallery 编辑器亮色注释对比度由 Gallery 主题单独修；其余视觉/语义以回执为准 |
| Layout | SpaceCompactGrowFirst 明确首项 Grow；Anchor 墨条 300ms（feedback）；示例同步 | **Splitter**：MyGo `ui/split.go` 只有 1px colorBorder、hover 主色、读屏名硬编码 "Divider"，无宽度/颜色 API（BLOCKED-UPSTREAM，SKIP 守卫）；`SpaceCompactGrowFirst` 首项须为输入类 |
| TextInput | NumberInput 常显/框内/键盘/紧凑；Search 形态+EnterButton+clear→OnSubmit；showCount；Password 二态；clear hover；TextArea 行高；status hover；输入圆角 | **DecimalInput −/+**：MyGo `ui/number.go` 原生按钮不读外层 disabled、英文 Decrease/Increase，ant 仅统一灰显（BLOCKED-UPSTREAM）；单行输入字号 Small 仍 14（共享 `ControlFont`，改会影响全库）；占位符 `colorTextPlaceholder .25` 对比偏低（antd token 一致性取舍） |
| Forms / 日期 / Mentions / ColorPicker | reset notified、touched、静态错误 Invalid、AriaLabel 标签聚焦、TimeInput 面板、Mentions a11y 内层接线 | ColorPicker F11 仍是 MyGo 原生面板结构（接受边界；F12/F15 已修）；ColorPicker 另有 themed fixes 见 media；其余回执若有残余以 `.audit/round3/forms/` 为准 |
| Selection | CheckboxGroup 独立信号；Switch 可交互/加载；Toggle/ToggleGroup Size 与 pressed；Segmented 300ms thumb；色阶函数传 token bug；`ToggleGroupSolid`；Radio 示例 | 无已知未决 P2（以 selection 回执） |
| Select / Tree / TreeSelect / Cascader / Dropdown | SEL-11 aria-selected；SEL-12 键盘；SEL-21 父分支可选；SEL-19 列宽/高/分隔；SEL-22 打开淡化；SEL-18/20/23 示例与命名 | SEL-13 为 ant workaround（左缘 ~4px 缩进，无上游 anchor API）；Cascader 选项内部焦点方向键有限（trigger 上完整）；AllowClear/Invalid 示例覆盖少；TreeSelect parent+switcher 语义与 antd 默认有取舍 |
| Display 基础 / 高级 | Badge/Tag/Avatar/Card 残余；Skeleton 扫光/间距/圆角；Result 留白；Timeline 6.x；Descriptions；Image 遮罩/预览/ImageGroup；List 末行底边；示例去重 | 无已知阻断；Descriptions“个别主题像素”无可复现项；Image 组图仅在示例/组图 API 中支持，非通用全局预览 |
| Data | Table 第三次取消/树形/空态；Pagination 省略号；Carousel 箭头/点/进度/行高；Upload 状态/禁用/拒绝；QRCode 状态/颜色 | Table P2-07 实心 caret 图标缺（`icons_gen.go` 无 CaretUp/Down）；`TableExpandable + TablePageSize` 未支持；QRCode `icon`/`errorLevel`/`type` 未做；Table total 语义为文档化取舍 |
| Feedback / Overlay | Tour 焦点；Notification registry/高度/默认 4.5s；Tooltip 箭头；ContextMenu 度量；Watermark；Anchor 墨条；FloatButton 40px 换行；Modal bodyMax；Alert 图标；Drawer 关闭 36；Tour 末步；Mentions 已接线 | **Tour 目标镂空/锚点**：`TourStep` 无 target/placement 字段（BLOCKED-UPSTREAM，需新增公开 API）；Notification hover 暂停计时未做（**已由 §13 关闭**）；Message/Notify 走 MyGo Toast 无独立入场曲线 |
| Navigation | Tabs 墨条+roving；Steps hover；Sidebar FocusGroup/键；Transfer 下拉/行禁/搜索/按钮/行高；Breadcrumb 末项+对齐 | 无已知未决 P2（Breadcrumb 末项为 Round3 lead 修改；见 §9.2） |
| Native | EditableText AriaLabel/Enter；ShortcutRecorder 自绘；IDE 等宽/hover；CodeEditor/RTE 可编辑示例；Scroll 边界；MeterLabel a11y/不只靠色；ChartPlot 宽；PreviewCard；RemoteImage | DecimalInput 同 TextInput 域 BLOCKED-UPSTREAM；RemoteImage loaded 态受无外网环境限制；真实桌面窗口/读屏器未验收 |
| Gallery 壳层 / 工具条 / 示例卡 | T-05b/T-06/T-07/T-11、769 换行、搜索/gutter/抽屉/面包屑/IDE 标题/skip link/侧栏滚动/GC-03/GC-08、品牌色等 | SH-P2-03 固定页头高度（769×600 仍高）结构性未改；GC-02 仍有少量单示例页（以当前页面统计为准）；GC-06 示例无 import 按 docs/07 文档边界关闭；占位符/Empty 说明色对比偏低仍未统一提升；`T-12` docs 已部分更新，最终见 §9.5 |
| 动效（新增） | 缓动补齐；Popup/Tooltip/Modal/Drawer enter+exit；TimeInput 面板 slide；Radio/Checkbox；Collapse/Collapsible 箭头；Upload 列表/图片卡片 Enter/Exit（见 §9.8） | Progress 轨道过渡受静态 value API 限制未做（**已由 §14 关闭**）；slide 的 placement 说明见 **§15 更正**；Upload 进度条 / Carousel / Tour / Notification / Message / Tabs 换行 / Rating 颜色过渡未做（后续 §10–§13 已关闭）；ReduceMotion 下 colors/opacity 仍平滑（MyGo 限制） |

### 9.5 最终验证（2026-12-25 收尾，Windows / Go 1.27.3）

- `go test ./ant -count=1`：**PASS**（最终全量运行中 11.4s；含新增 `uiux_motion_test.go`、`uiux_r3_lead_test.go`）。
- `go test ./... -count=1`：**全部通过**（ant / ant-mobile / docs tutorial / gallery / gallery-mobile / habit-mobile / internal… / samples / tools…）。含 1556 张逐示例基线、4 张 Gallery 级基线、`tools/docsite` stats/coverage。
- `go test ./gallery -run '^TestGalleryBaselines$' -count=1`：4 张 PASS（删除旧图自动重生成后二次比对）。
- `go test ./tools/docsite -run 'TestDocsStatsUpToDate|TestSamplesCoverExportedAPI' -count=1`：**PASS**（147 构造 / 105 页 / 389 片段 / 1556 基线 / Web 86 页 356 示例）。
- `gofmt -l ant internal samples gallery tools`：空；`go vet ./...`：无输出；`golangci-lint run ./...`（v2.15.0）：**0 issues**；`go run ./internal/check`：通过（无裸色/裸间距，Locale 合规）；`git diff --check`：无输出。
- API：固定 apidiff 重新生成 `api/ant.txt` / `api/internal.txt` / `api/ant-mobile.txt`；不带 `-w` 的比对无任何输出（无 `Incompatible changes`；仅预期的新增导出）。
- 基线：`samples/testdata/golden/controls/` = **1556** PNG（389×4）+ manifest（windows/amd64）；`gallery-light-standard.png`、`gallery-dark-standard.png`、`gallery-light-compact.png`、`gallery-dark-compact-largefont.png` 4 张重拍并 PASS。
- 失败过的两项已修复：`TestPageOverridesValid`（反馈「可交互进度条」改名导致 stale override）与 `TestDemoViewsRenderAllThemes`（Timeline pending / Skeleton 无限动画登记 allowlist）；同时纠正统计为 **105 页 / 86 Web 页**（此前短暂误算 106/87，原因是 stale override 把示例落到默认分组「反馈」）。

### 9.6 Round 3 证据索引

- 逐域回执：`.audit/round3/{button,type,layout,textinput,select,forms,selection,display1,display2,data,native,feedback,navigation,gallery-shell,gallery-cards,gallery-toolbar}/…`（`report.md` / `receipt.md` / `verdict.md` / `*.log`；feedback 另有 `.audit/audit-feedback/`）。
- NumberInput 探针：`.audit/numprobe/`；SEL-13 探针：`.audit/sel13probe/main.go`；动效审计见 §9.7。
- 完整交接（含恢复步骤、命令、未完成清单）：仓库根 `handoff.md`。

### 9.7 动效对齐审计发现（Round 3 追加；以最终实现为准）

只读审计基于 antd 6.7.2 源码（`.audit/audit-display1/antd-pkg/package/es`），初始 **0 文件改动**；随后按优先级实现，最终改动/测试以提交前代码为准。初始发现（供复核是否关闭）：

- `internal/motion.go` 缺 `EaseOutCirc(0.08,0.82,0.17,1)`、`EaseInQuint(0.755,0.05,0.855,0.06)`、`EaseInBack(0.71,-0.46,0.88,0.6)`；浮层 `/PopupPanel`/`PopupPanelSlide`/Tooltip 需 enter/exit 分曲线（zoom-big: enter EaseOutCirc / exit EaseInOutCirc 200ms；zoom-big-fast: 100ms；slide-up/down: enter EaseOutQuint / exit EaseInQuint 200ms；MyGo `ui.Transition` 支持 `ExitDuration/ExitEase/ExitDelay`）。
- Modal/Confirm：mask 200ms linear；面板 enter 300ms EaseOutCirc / exit 200ms EaseInOutCirc、scale 0.2→1；Drawer：mask 300ms、面板 300ms CSS default ease、opacity .7→1；TimeInput 面板应 slide 而非 zoom（DateInput 用原生选择层，无自绘面板）；Radio 内点 300ms EaseInOutCirc scale 0→1+opacity；Collapse/Collapsible 箭头 300ms 旋转；Progress 轨道 300ms / active 条纹 2.4s、Checkbox box 300ms/勾 delay 100ms/exit 100ms EaseInBack、Carousel dot 300ms、Upload 列表项 300ms、Tour/Notification（200ms/600ms）。
- **MyGo 能力边界**：`ui/transition.go` 支持 Exit（见源码 `:35-41`、`:61-73`、`:1204-1210`、`:1587-1600`），旧文档“关闭即卸载无退场”过时；DialogBase/PopoverBase 的真实 exit 中帧已在 Round 3 测试中验证（见 §9.8）。`ReduceMotion` 只让 Pose/Position/Size 直达，colors/opacity/radius/shadows 仍平滑，与 antd `genNoMotionStyle` 有差异（循环动画仍需控件自行判断）。
- 已对齐不必动：Switch 200ms EaseInOutCSS、Segmented 300ms thumb/200ms item、Tabs 线型墨条 300ms EaseCSS、Collapse 内容 200ms、Skeleton 1.4s+ReduceMotion、Slider 200/300ms AnimateTo、Button 200ms EaseInOut、Rating 缩放 200ms。

### 9.8 动效落地结果（最终）

**已实现（`ant/uiux_motion_test.go` 5 组回归 + `go test ./ant -count=1` 通过）**：

- `internal/motion.go`：新增 `EaseOutCirc`、`EaseInBack`、`EaseInQuint` 与 `MotionZoomIn(200ms/EaseOutCirc)`、`MotionZoomFastIn(100ms/EaseOutCirc)`、`MotionSlideIn(200ms/EaseOutQuint)`、`MotionCollapse(300ms/EaseCSS)`。
- `internal/popup.go`：`PopupPanel` 入场 200ms EaseOutCirc / 退场 200ms EaseInOutCirc；`PopupPanelSlide` 入场 200ms EaseOutQuint / 退场 200ms EaseInQuint。当时写的 `originBottom` 原点开关在 §15 复核中被删除（实测由 MyGo 按定位结果自动取锚点边）。
- `ant/overlay.go`：Tooltip 改 zoom-big-fast（100ms，入场 EaseOutCirc / 退场 EaseInOutCirc）。
- `ant/feedback.go`：Modal/Confirm 遮罩 200ms linear；面板入场 300ms EaseOutCirc、退场 200ms EaseInOutCirc，scale 0.2→1。
- `ant/drawer.go`：遮罩 300ms EaseCSS；面板 300ms EaseCSS，X 位移 + opacity 0.7→1（退场回 0.7）。
- `ant/picker.go`：**TimeInput（TimePicker 风格）面板** 由 zoom-big 改走 `PopupPanelSlide`（slide-up/down，与 antd date/time picker 一致）。注：`DateInput` 本身是 MyGo 原生选择层，没有自绘面板。
- `ant/checkbox.go`：Checkbox 方块 300ms EaseCSS；勾入场 200ms EaseOutBack + 100ms delay、退场 100ms EaseInBack；半选点 100ms EaseInBack；Radio 内点 300ms EaseInOutCirc、scale(0)→1 + opacity 0→1。
- `ant/collapse.go` + `ant/native.go`：Collapse/Collapsible 的 header 颜色 300ms；箭头统一 `Right` + Rotate 0/90° + Pose 300ms（替换 Down/Right 硬切换）。
- `ant/upload.go`：Upload 列表项 Enter/Exit（Collapse + Opacity，300ms EaseCSS）；图片卡片 Enter/Exit（300ms EaseInOutCirc，Size + Opacity）。

回归测试覆盖：Popover 入场中间帧 + 退场全程（Tester 可观察退出中间帧与 ghost 清理）、Modal 入场/退场中间帧、Drawer 150ms 中间帧与退场、Collapse/Collapsible 箭头 220ms 中间帧与 90° 终态、Upload list/picture 增删中间帧。由此确认 **MyGo beta.14 的 `Exit` 在 PopoverBase/DialogBase 上真实可播放**，“关闭即卸载无退场”的旧说法作废。

**未实现 / 保留**：

- Progress 轨道过渡：`Progress(value float64)` 是静态位置参数，v2 单次视图无信号绑定；`ui.Dynamic` 重建会丢节点身份，直接加过渡不会触发；需 API 变更（信号绑定/内部动画值）后续做。**（已由 §14 的 `ProgressValue` 关闭）**
- slide 的 **placement 感知**：当时的结论是“只按 `originBottom` 补了原点、11 处传 false”。**§15 复核更正**：该参数在 Transition 中不生效，实际像素证明 MyGo 已按真实侧别取锚点边；本轮删除了误导性的参数与显式原点并补上下翻转的逐帧回归。
- Upload 进度条过渡、Carousel 250/300ms 收口、Tour/Notification/Message 入场、Tabs 换行/卡片下划线、Rating 颜色过渡未动（见 §9.7）。
- 静态基线影响：Modal/Drawer/Popup/Tooltip/Checkbox/Radio/Upload 的 settled 终态与改动前一致；**Collapse/Collapsible 默认展开态的箭头形状由 Down 改为 Right 旋转 90°**，相关逐示例基线随本轮全量重拍更新。
- MyGo `ReduceMotion` 仅让 Pose/Position/Size 立即到位，colors/opacity/radius/shadows 仍会平滑过渡（antd `genNoMotionStyle` 会全禁）；循环动画均已由控件自行判断 `Preferences.ReduceMotion`。属引擎限制，登记后续。

## 10. Round 4：点击 Wave 与交互环动画（2026-12-25，本轮进行中）

### 10.1 缺口定位

前轮把键盘 `:focus-visible` 3px 焦点环、颜色/尺寸过渡、浮层进出场当成“动效对齐”的大部分，但漏了 antd 每次 **click** 都触发的 `_util/wave`：`box-shadow: 0 0 0 0 currentcolor` → `0 0 0 6px currentcolor`、`opacity .2 → 0`，阴影 400ms + 透明度 2s，均 `motionEaseOutCirc`（`_util/wave/style.js:15-31`）。Checkbox / Radio 图标本体的 `wave-quick` 两段都是 300ms `motionEaseInOut`。这正是“点击后周围有一圈边框动画”的来源；焦点环只属于键盘 focus-visible，不能替代鼠标点击反馈。

### 10.2 本轮实现

- 新增 `ant/wave.go`（未导出 API）：用 `DrawOver` 按 `Painter.Now` 逐帧画外扩环，不占布局、不切圆角盒/Transition；颜色在触发时按 antd `getTargetWaveColor` 规则取目标 border → background 的首个有效色，透明/纯白不算，回退 `colorPrimary`。常规版 6px / 400ms `motionEaseOutCirc` + 2s 淡出；quick 版 300ms `motionEaseInOut`。`ReduceMotion` 下不启动；无外观上的残余像素。
- 接入 antd 6.7.2 实际使用 Wave 的桌面控件：`Button`（`text`/`link` 不挂；`disabled`/`loading` 不播）、`FloatButton`、`Checkbox`/`CheckboxState`/`CheckboxGroup`、`Radio`、`Switch`、`Toggle`/`ToggleGroup`（Radio.Button 为整颗按钮、普通版时长）、`Steps`（可点击且非禁用项，仅图标本体）。`Checkbox` 只在勾选后（WaveEffect 对 unchecked input 提前 return）播 quick，取消勾选不播；已选 `Radio`/Radio.Button 重复点击仍播，拖出取消不播。`Tag` 的 antd Wave 只在传入 `onClick` 时启用，本库当时 `Tag` 没有 onClick API，故无边（**已由 §17 的 `TagOnClick` 与 Wave 补齐**）；`Segmented` 不在 antd Wave 范围，不加。
- 环色取点击后的最终状态色：Button / FloatButton / Switch / 复选与单选 / Toggle 族按 :hover 后的边框或底色，Steps 按点击后新状态的 filled icon color 或 outlined border。`Steps` 的 `current` 变化会整段重建 `ui.Dynamic`，故 Wave 状态挂在稳定 host 上、触发时保存目标盒；否则点击刚发生环就被卸载。
- 点击波在键盘 Enter/Space 激活时同样触发（与 DOM click 一致），不会抢键盘焦点环的绘制（face 控件把 Wave 与 FocusRing 合并在一个 DrawOver 里）。`tools/statecapture` 的点击后截图改为等待 Wave 结束，`-focus` 图不再混入瞬时环。

### 10.3 回归与视觉复核

- 新增 `ant/uiux_wave_test.go`：Button 的 0px→约5px→400ms 6px→2.1s 完全消失/无帧请求/回调只一次、主色蓝调；text/link/disabled/loading 不播；Checkbox 勾选 quick 300ms、取消无波；已选 Radio 重复点击与改选；Switch、ToggleGroup、Toggle、FloatButton 的普通时长；Steps 横/竖/标题置底三布局跨重建；Enter 键盘激活与 ReduceMotion。
- 逐帧探针 `.audit/waveprobe/`（gitignored）在 100ms 目视确认：主/默认/禁用态 Button、Checkbox、Radio、Switch、Toggle、ToggleGroup 圆角、Steps 圆形图标、FloatButton 的环均居中扩散、无布局位移、无遮住文字。源对比：`.audit/audit-display1/antd-pkg/package/es/_util/wave/{style,useWave,WaveEffect,util}.js`、`button/Button.js`、`checkbox/Checkbox.js`、`radio/radio.js`、`switch/index.js`、`steps/index.js`、`tag/index.js`。
- 94 张逐示例基线因 popup 示例在 `click` 后 300ms 捕获，落在 Wave 2s 淡出期内而更新（7 个 feedback 等分组 × 4 主题组合）；1556 张总数不变，Gallery 基线无变化。是否保留这 300ms 的即时反馈可视作截图语义；当前基线保持真实点击 300ms 状态。

### 10.4 本轮结束时的剩余动效（下一轮继续）

仍沿用 §9.8 的保留项，本轮未扩大宣称：Progress 轨道（静态 value 无信号 API）、slide 的 placement 感知、Upload 进度条过渡、Carousel 250/300ms、Tour/Notification/Message 入场、Tabs 换行/卡片下划线、Rating 颜色过渡，以及 MyGo `ReduceMotion` 对 colors/opacity/radius/shadows 仍平滑的引擎边界。本轮只关闭“点击波纹缺口”，**不将整体目标标为完成**。

### 10.5 本轮验证（2026-12-25）

- `go test ./... -count=1`：全绿（含 ant 8.7s、samples 43.9s、gallery 8.6s、docs/tutorial 64.3s、tools/docsite 19.7s；1556 张逐示例基线重拍后二次比对 PASS）。
- `go test ./ant -run '^TestUIUXClickWave' -count=1 -v`：PASS（7 个顶层测试 + 各控件子测试，覆盖 400ms 0→6px 几何、2s 清除、quick 300ms、Steps 三布局重建等）。`go test ./ant -count=1` PASS。
- `go test ./gallery -count=1` PASS（4 张 Gallery 基线未变）；`go test ./tools/statecapture -count=1` PASS。
- `gofmt -l ant internal samples gallery tools` 空；`go vet ./...` 无输出；`go run ./internal/check` 通过；`golangci-lint run ./...` v2.15.0 **0 issues**；`git diff --check` 无输出。
- 未新增/修改公开 API（`ant/wave.go` 全部未导出），因此不需要重生成 API 基线；构造数 / 控件页 / 示例 / 基线总数均不变。

## 11. 后续动效收口：Rating / Tabs / Carousel / Tour（2026-12-25，goal round 2）

### 11.1 对照来源与落地

- **Rating 颜色**（`rate/style/index.js:18,32`：`star-first/second` 的 `transition: all motionDurationMid`，CSS 默认 `ease`）：每颗星用 `ui.AnimateColorTo` 在 `antdYellow` 与 `internal.FillSecondary`（colorFillContent）间做 200ms 过渡；悬停预览、点击选值、清零都走同一动画。星标缩放也由原先的 `MotionMid`（EaseInOut）改为 antd 实际的 200ms EaseCSS。修复了此前 `painted` 颜色硬切。
- **Tabs 换行 / 卡片下划线**（`tabs/style/index.js:23,188,253-256,546,744-752,813`）：线型换行页签的逐项墨条、竖向页签右侧 2px 指示条改为常驻并用 300ms EaseCSS 做颜色交叉过渡；卡片页签原来 `ui.Show` 硬切的 1px 遮线改为常驻 opacity 300ms 过渡（旧项渐隐/新项渐显，等价于 antd border-bottom-color→colorBgContainer 的 300ms 过渡）。**如实边界**：换行/竖向是逐项交叉淡出，不是 antd 单一 ink-bar 的几何 width/left 或 height/top 滑动；非换行水平线型页签仍保留既有真实几何墨条 300ms。
- **Carousel 收口**（`carousel/style/index.js:200,232,251-254,337-340` + arrows 的 `opacity motionDurationSlow`）：指示点宽度加 300ms Size 过渡（旧点 24→16、新点 16→24），点内轨道色 300ms Colors；箭头 hover `.4→1` 改为 300ms（原 200ms）。自动播放的 `dotProgress` 保留原 16→24 间隔进度，现有 `TestCarouselDotsAndProgress` 通过。严格 antd 6 的 `autoplay={{dotDuration:true}}` 对象选项与 ::after 进度分层未改 API（`CarouselAutoplay(d)` 属既有 Go 设计）。
- **Tour 入场/退场**（`ant/tour/index.js:99 animated:true` + Trigger zoom-big 200ms）：DialogBase 的面板加 zoom-big 200ms（scale .8→1 + opacity，入 EaseOutCirc / 出 EaseInOutCirc），退出经 ghost 层播完再清理。对照 `@rc-component/tour@2.4.0/es/Mask.js`，遮罩本身无 fade，故**不加**遮罩过渡。

### 11.2 回归证据

- 新增 `ant/uiux_motion_r4_test.go`（7 个顶层测试）：Rating 80ms 中间色 `(249,222,52)` 介于灰 `(240,240,240)` 与黄 `(250,219,20)`；Tabs 卡片底边 `(240,240,240)→(243,243,243)→(255,255,255)`、换行下划线 80ms 中间蓝 `(105,168,255)`、竖向指示条同上；Carousel 指示点 80ms `old=19.6/new=20.4`、300ms 后为 16/24；箭头 hover 80ms 有中间帧；Tour 打开/关闭均有中间帧且 ghost 清理后回到关闭前像素。
- 既有 `TestCarouselDotsAndProgress` / `TestCarouselAutoplay` / `Tour|Feedback` / `TestUIUXRatingSemanticsSizeAndFocus` 全部通过；`go test ./ant -count=1` PASS。`samples` 的 1556 张逐示例基线二次比对 PASS（静态终态无变，不重拍）。

### 11.3 本轮后仍保留（下一轮继续）

- **（已由 §14 以 `ProgressValue` 关闭）** Progress 轨道过渡：原静态位置参数无信号绑定，见 §14。
- **（已由 §15 更正并关闭）** slide 的 placement 感知：旧记录写的“固定 `originBottom=false` 不切原点”是误判，实际由 MyGo 自动锚点按翻转结果选择。
- **（已由 §12 关闭）** Upload 进度条：本轮探针发现 `Percent` 改变时 `ui.For` 把同 key 的整行重建（`Animating=true`，行 Enter 过渡重播），不能只在内层加 Width Transition；需先改用 `ui.ForStore` 保持行身份（或引入逐文件动画状态）再接 300ms EaseInOutCirc。
- **Notification 卡片 enter/exit 已由 §12 关闭**；Message/Notify 仍受 MyGo Toast 底座限制。Notification 的 rc CSS 对照：300ms `translateX(64px)+opacity`、曲线 cubic-bezier(.22,1,.36,1)，列表高度 600ms（见 §12.3 的剩余细分）。
- MyGo `ReduceMotion` 对 colors/opacity/radius/shadows 仍平滑（Pose/Position/Size 已遵循 ReduceMotion，自动播放 loops 已由控件自行判断）——引擎边界。整体目标保持 active。
- **目标 rev.2 追加**：用户补充“交互等方面”与“还有要有一种精致感”。后续除了上列动效，还需继续做交互细节、跨控件一致性与精细度审查；本文件 §11 只代表动效部分收口，不代表整个 goal 已完成。

## 12. Round 3：Upload 行身份 + Notification Motion（2026-12-25，goal round 3）

### 12.1 落地

- **Upload 行身份（`ant/upload.go`）**：列表和图片卡片的 `ui.For` 改为 `ui.ForStore`，`Percent` / `Status` / `Error` 变化只刷新 `ui.Dynamic` 绑定及行内控件，不重建整行、不重播 300ms Enter。列表进度条使用每行持久的 `ui.Animated`：初值直接到位，Percent 改变后 300ms EaseInOutCirc 移动；宽度在布局后由 `bar.Size().Get().Width × pctAnim/100` 计算，随主题/窗口宽度自动回算。错误→红实线、上传中→虚线、完成→灰线由动态 border 状态映射；错误态不挂主色 hover。移除按钮/卡片点击从 Store 当前值取文件，避免闭包旧值。图片卡片只更新百分比/错误文案，不重播整卡动画。
- **Notification Motion（`ant/feedback_more.go`）**：对照 `@rc-component/notification@2.1.1/assets/index.css`（antd 6.7.2 依赖 `~2.1.1`，经 unpkg 查阅）：topRight notice enter 从 `translateX(64px)+opacity:0` 到 `0 / 1`，leave 回到 `+64px / 0`，300ms `cubic-bezier(.22,1,.36,1)`（新增 `internal.EaseOutQuintCSS` 以区别于 antd 旧 token 的 `0.23,1,.32,1`）。`ui.Show` 立即卸载改为单行 `ui.For` + `s.Enter/s.Exit`，靠 MyGo ghost 层保留到退场结束再卸载。卡片同时开启 300ms Position，向后卡片在通知增减时跟随上移/下移而不是瞬移。
- **对照依据**：`@rc-component/notification@2.1.1` 的 `assets/index.css` / `es/Notification.js` / `es/Notifications.js`；unpkg meta 列表确认 antd 6.7.2 依赖版本；`@rc-component/tour@2.4.0/es/Mask.js` 确认 Tour 遮罩无 fade（§11 已同步）。

### 12.2 回归与证据

- 新增 4 个测试（`ant/uiux_motion_r4_test.go`，该文件现 11 个顶层测试）：`TestUIUXMotionUploadProgress`（初始 45% 填充宽 219px → 80ms 258px → 70% 终态 342px；Percent 更新前后移除按钮 bounds 完全相同；Animating 等断言）；`TestUIUXMotionUploadPictureKeepsRow`（Percent 更新/错误态切换都不 Animating、bounds 不变）；`TestUIUXMotionNotificationEnterExit`（打开/关闭均有 100ms 中间帧，ghost 结束后回得到关闭前像素）；`TestUIUXMotionNotificationStackGlide`（第二条 top：147.6 → 80ms 54.4 → 终态44.0，确认是过渡不是跳变）。
- `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 张静态基线无变）。完整门禁见下轮提交日志。

### 12.3 仍未关闭

- Progress 轨道（`Progress(value float64)` 静态参数无信号 API）**已由 §14 关闭**；placement 感知 slide **已由 §15 更正并关闭**（删除无效的 originBottom 与显式原点，补上下翻转回归）。
- Notification 的 **stack 收拢缩放/裁切**与 rc-notification 的列表高度 `600ms + 200ms delay` 近似未全接：当前以卡片 300ms Position 平滑补位；Message/Notify 仍由 MyGo Toast 限制。
- MyGo ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界。
- “精致感”与交互层面的逐控件审查仍未完成；整体 goal 保持 active。

## 13. Round 4：Notification 悬停暂停计时（2026-12-25，goal round 4）

### 13.1 对照与实现

- antd 6.7.2 `es/notification/useNotification.js:55` 的 `pauseOnHover` 默认是 `true`；`@rc-component/notification@2.1.1` 的 `es/Notification.js` 把鼠标进入/离开挂到 notice 根元素，`es/hooks/useNoticeTimer.js` 用 `passTimeRef` 累计已用时间：`onPause` 先把当前这段 raf 时间并入累计再停表，`onResume` 从已用时间继续走剩余时长，而不是重新计满一轮。
- `ant/feedback_more.go` 新增未导出 `notifTimer`，把既有基于 `c.After` 的一次性计时改为可暂停的剩余时长计时：每轮打开/重开用完整 duration 调 `reset`；指针进入卡片时以 `c.Now()` 扣掉已用时间并取消当前 timer；移到卡片内其它子元素时 MyGo 的祖先悬停链不会触发离开；移出后只安排剩余时长。`NotificationDuration` 的 godoc 已删除“悬停不会暂停”的简化说明。显式 `NotificationDuration(0)` 仍不建计时器。

### 13.2 回归与证据

- 新增 `ant/uiux_feedback_test.go::TestUIUXNotificationHoverPausesAndResumesTimer`：2s 通知先走过 800ms → 指针进入标题悬停 3s 仍不关闭 → 在卡片内移到描述再等 2s 仍不关闭 → 移出后 700ms 尚未关闭、再 450ms（已超过剩余约 1.2s）关闭。
- 既有 `TestNotificationDurationAndAction`、`TestNotificationActionReopenRestartsDuration`（操作按钮重开重新计满）、`TestUIUXNotificationDefaultDuration`、堆叠与 motion 回归全部通过。
- 静态基线：`feedback-17-light-standard.png` / `feedback-17-dark-standard.png` 两张预期更新（总数仍 1556）。原因：卡片现在必须接收悬停事件才能暂停计时，于是参与指针命中；`反馈/水印、引导与通知` 截图在点击“显示通知”后指针停在通知与背后按钮的重叠边缘，新卡片截获悬停，背后按钮的蓝色 hover 边框消失（差异仅按钮顶边 x112–199 / y16–23，112 像素）；compact 两张保持逐字节一致。其余 1554 张通过，重跑 `TestControlScreenshots` PASS。

### 13.3 仍保留

- Progress 轨道过渡**已由 §14 关闭**；placement 感知 slide **已由 §15 更正并关闭**；Notification stack 的 600ms 列表高度/收拢裁切；Message/Notify 的 Toast 底座；ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界。
- 逐控件的“交互 / 精致感”审查仍未完成；整体 goal 保持 active，本轮不宣称结项。Notification 的 `pauseOnHover` 关闭选项当时未提供，**已由 §16 的 `NotificationPauseOnHover(false)` 补齐**。

## 14. Round 5：Progress 动态值、宽度与状态色过渡（2026-12-25，goal round 5）

### 14.1 对照与 API

- antd 6.7.2 `es/progress/style/index.js:100-106` 的线形 `track`：`transition: all 300ms motionEaseInOutCirc`，`Line.js` 设 `width: ${percent}%`。同一 `all` 也过渡 `background: colorPrimary` → `colorSuccess` / `colorError`。v6 线形是 div 轨道（不是 rc-progress SVG）；`@rc-component/progress@1.1.0` 只用于 Circle：`Circle/util.js` 的 `stroke-dashoffset`/`stroke-dasharray`/`stroke` 都是 `.3s ease`（`useTransitionDuration` 把时长钉在 300ms）。
- 新增兼容导出 **`func ProgressValue(v *ui.Signal[float64]) ProgressOption`**（`ant/feedback.go`，已重新生成 `api/ant.txt`）。传 Signal 后信号即 0–100 值来源并忽略位置参数 `value`（示例写 `ant.Progress(0, ant.ProgressValue(value))`）；未传时仍走原来的静态路径、不建动画节点。`Progress` 与 `ProgressCircle` 共用该选项。

### 14.2 落地

- **线形**：信号变化时由持久的 `ui.Animated` 推动填充宽度（`track.Size().Get().Width × pctAnim/100`）；同时用 `ui.AnimateColorTo` 在 accent / success / danger 间走 300ms EaseInOutCirc。尾部百分比和 success/error 徽标由 `ui.Dynamic` 按目标值即时更新（success icon、100% 文字替换、0–100 钳制同静态路径）。`samples/feedback/demo.go::ProgressDemo` 的线形/环形两条都不再 `ui.Dynamic` 整块重建，拖动滑块能连续看到 300ms 过渡。
- **环形**：Canvas 自绘（同 Rating 星标需显式 `Repaint`），`pctAnim` 驱动弧长、`colorAnim` 驱动 stroke 色，时长 300ms EaseCSS；`ui.Effect` 订阅这两个动画值并 `box.Repaint()`，中心文字/勾叉仍按目标值即时更新。静态调用保持原路径；`ProgressStatus` 显式 success/error 与自动 ≥100 success 均生效。
- **边界**：绑定 `ProgressValue(nil)` 不在接口契约内（signal 不可为 nil）；未做 antd `Progress` 的 `steps` / `percentPosition` / `loading` 条纹等未移植维度；ReduceMotion 对 colors/opacity 的 MyGo 引擎边界仍在。placement 感知 slide 已在 §15 复核并关闭；Notification stack 600ms 等保留项不变。

### 14.3 回归与证据

- 新增 `ant/uiux_progress_motion_test.go` 3 组（instrumented `ui.NewTester`，精确主色像素）：线形 20% 填充宽 **85px → 80ms 154px → 70% 303px**（文字在 `Set(70)` 后即 70%、settle 后不请求帧）；自动 success 时取样点轨道色在 80ms **既非 accent 也非 success 绿**，再等 300ms 后为 success（失败/成功徽标随目标值切换）；环形主色像素 **20%=389 → 80ms 1066 → 70%=1323**，100 时 100% 文字换成勾图标，最终无动画请求。
- `go test ./ant` 全绿；既有 `TestProgressLine`、`TestProgressCircle`、`TestFeedbackFollowsThemeAndDensity` 通过；全量逐示例截图 `TestControlScreenshots` PASS、1556 张静态基线**无变**（静态路径未动；ProgressDemo 初始 68 的最终像素与旧版一致）。

## 15. Round 6：placement 感知 slide 的实测更正与清理（2026-12-25，goal round 6）

### 15.1 对照与复核

- antd 6.7.2 `es/dropdown/dropdown.js:90-104` 按请求 placement 选 `slide-up`（bottom*）或 `slide-down`（top*）；`es/style/motion/slide.js` 的 `slideUpIn` 是 scaleY(.8)→1、`transformOrigin: 0% 0%`，`slideDownIn` 是 `100% 100%`；`es/select/style/dropdown.js:52-74` 也把 bottomLeft 映到 slideUpIn、topLeft/topRight 映到 slideDownIn。即原点必须跟**实际**贴在锚点的哪一侧走。
- 用真实 `ui.PopoverBase` 浮层（上方放大内容盒、锚点分别在顶部与底部）复核：顶部锚点 `AttachedPlacement().Side == SideBottom (1)`，底部空间不足会翻成 `SideTop (2)`。把原 `originBottom` 传 `false` 与 `true` 的逐帧主色内容盒边界完全一致：下方时初始 `(25,35)-(142,176)` → 终态 `(25,35)-(142,186)`（**顶边固定 35**，底边展开）；翻上方时初始 `(25,112)-(142,216)` → 终态 `(25,87)-(142,216)`（**底边固定 216**，顶边展开）。两个方向的内容宽度都保持 118px，说明只做 scaleY。故旧参数在 Transition 的 Pose 插值中未生效，实际原点已由 MyGo 的 attached-origin 按翻面结果自动算出；§9.8/§11.3/§12.3 里“仍固定 false、翻上方不从底边展开”的旧结论是误判。

### 15.2 改动

- `internal.PopupPanelSlide` 删除误导性的 `originBottom bool` 参数与 `s.Enter/s.Exit` 里的显式 `OriginX/OriginY`，只保留容器外观、200ms 入场 EaseOutQuint / 退场 EaseInQuint、Opacity 与 `ScaleY(0.8)`。原点交给 MyGo 对 `AttachedPlacement` 浮层的自动锚点（贴锚点侧固定，向锚点收拢）。11 处调用（cascader / combobox / nav×2 / picker / select / select_multi / select_search / transfer / treeselect）全部去掉第三个 `false`；公开 `ant` API 无变化，`api/internal.txt` 因内部 helper 签名清理已重生（内部包、非公开 API；原因与证据即本节）。`api/ant.txt` 本轮未变。
- 新增 `ant/uiux_slide_placement_test.go::TestUIUXMotionSlideFollowsAttachedPlacement`，对上述两个方向逐帧断言：真实 `Side`；入场 t=0 内容盒比终态短、顶/底哪边固定、方向与 `SideBottom/SideTop` 一致；宽度不变（仅纵向缩放）；80ms 有中间帧；380ms 已静止。**没有把旧参数设为 `true` 当作替代，而是删掉死参数根因。**

### 15.3 仍保留

- Notification stack 的 600ms 列表高度/收拢裁切与 200ms delay 仅部分近似；Message/Notify 的 MyGo Toast 底座无独立入场曲线；ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界；Progress 的 steps/percentPosition/loading 等未移植维度。
- 退场沿用既有 MyGo 浮层 ghost 路径，本轮只回归入场原点；逐控件的“交互 / 精致感”审查仍未完成，整体 goal 保持 active。

## 16. Round 7：NotificationPauseOnHover 开关（2026-12-25，goal round 7）

### 16.1 对照与 API

- antd 6.7.2 `es/notification/useNotification.js:55` 的 `pauseOnHover` 默认 `true`，并原始传给 `useRcNotification`；`@rc-component/notification@2.1.1` 的 `useNoticeTimer` 在 false/true 时切换是否暂停已用时间。上一轮已实现默认冻结/续跑，但 Go 侧没有关闭入口；antd 的 API 允许显式 `pauseOnHover: false` 后仍照常计时。
- `ant/feedback_more.go` 新增兼容导出 **`func NotificationPauseOnHover(b bool) NotificationOption`**；`notificationConfig.pauseOnHover` 默认 `true`（默认开启故用 bool 选项，符合仓库选项约定）。计时仍由 `notifTimer` 管理：`PauseOnHover(false)` 时 `card.OnHover` 不调用 `timer.hover`，到 `NotificationDuration` 仍自动把 `open` 写回 false；`true` 与默认一样冻结并续跑。即使 false 仍挂 `OnHover` 回调，卡片保持与真实通知 DOM 一致的悬停命中、不会把指针漏给背后的按钮。`NotificationDuration(0)` 仍无常驻计时可暂停。`samples/feedback/demo.go::GuideDemo` 的 5s 通知显式带 `NotificationPauseOnHover(true)`；`api/ant.txt` 已重生。

### 16.2 回归与证据

- 新增 `ant/uiux_feedback_test.go::TestUIUXNotificationPauseOnHoverOption` 两个子例（1.2s 通知，指针进入标题后等 1.5s）：`disabled=false` 时 open 到点变 false；`enabled=true` 时仍暂停、open 保持 true。既有 `TestUIUXNotificationHoverPausesAndResumesTimer`（默认暂停与剩余时长续跑）、`TestNotificationActionReopenRestartsDuration`、`TestUIUXNotificationDefaultDuration`、堆叠与 motion 回归全部通过。
- `go test ./ant -count=1` PASS；`TestControlScreenshots` PASS，1556 张静态基线无变（选项不改变默认外观/初始截图）。`api/ant.txt` 新增该选项导出，`api/internal.txt` 本轮不变。

### 16.3 仍保留 / 新记录边界

- Notification stack 的 600ms 列表高度/收拢裁切与 200ms delay 仍只是部分近似；Message/Notify 的 MyGo Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress 的 `steps`/`percentPosition`/`loading` 等未移植维度仍在。
- **本轮排查中另发现的 MyGo ghost 边界（未修）**：用真实 `Select` 按 Esc 关闭，退场首帧起选项文本已从画面/文本树消失，只面板壳仍缩放淡出；`Tester.Animating()` 在关闭后 380ms/1380ms 仍为 true，到 6380ms 才停（最小自绘 `PopupPanelSlide` 探针在关闭后 400ms 已静止，但内容子树同样随关闭被移除）。这说明退出时内容保持需 MyGo 层 ghost 保留子树，或为所有浮层另建持久内容包装；不在上层控件本轮安全修复范围，待后续评估。逐控件的“交互 / 精致感”审查仍未完成，整体 goal 保持 active。

## 17. Round 8：TagOnClick 与点击 Wave（2026-12-25，goal round 8）

### 17.1 对照与实现

- antd 6.7.2 `es/tag/index.js:159`：`isNeedWave = isFunction(restProps.onClick) || children?.type === 'a'`；为真时第 187 行用 `<Wave component="Tag">` 包住整颗标签。Wave 是默认 slow 版（6px / 400ms EaseOutCirc，2s 淡出），不像 Checkbox/Radio 走 quick。普通无点击 Tag 不挂 Wave；关闭图标是独立 click 目标，antd 第 106 行 `stopPropagation`。
- `ant/display.go` 新增兼容导出 **`func TagOnClick(fn func()) TagOption`**（`tagConfig.onClick`）；仅当回调非 nil 时给标签本体 `attachClickWave`（圆角 `ControlRadius(t, Small)`、波色取 `pal.Border` 并按 `validWaveColor` 回退到 `t.Accent`，对应 antd `getTargetWaveColor` 的 border→background→primary 顺序），并在 `el.OnClick` 中先 `wave.start()` 再运行回调。无 `TagOnClick` 的标签路径完全不变。
- `samples/display/demo.go::Tags` 的「默认」标签带 `TagOnClick`，点击后下方 `ui.Dynamic` 显示「已点选：默认」；初始画面与旧基线一致。`api/ant.txt` 已重生。

### 17.2 回归与证据

- 新增 `ant/uiux_wave_tag_test.go`：`TestUIUXClickWaveTag`（Tag 64×21；点击 96ms 外围扩 5px、400ms 扩到 6px、2.2s 后 0 环像素且不请求帧，回调只触发 1 次）；`TestTagOnClickCloseDoesNotBubble`（点文字只触发 `TagOnClick`；点 × 只触发 `TagOnClose`，不触发标签本体回调）。
- `go test ./ant -count=1`、`TestControlScreenshots`（1556 张）全绿且静态基线无变；既有 Wave 全套（Button/FloatButton/Checkbox/Radio/Switch/Steps 排除项）和 Tag 示例均通过。

### 17.3 仍保留 / 尝试记录

- Notification stack 600ms 列表高度/收拢裁切、Message/Notify Toast 底座、ReduceMotion 引擎边界、Progress 的 `steps`/`percentPosition`/`loading` 等、MyGo ghost 退场内容子树边界，以及逐控件“交互/精致感”审查仍在；整体 goal 保持 active。
- **已回退的试验**：尝试在 `PopupPanel`/`PopupPanelSlide` 内加带同周期 `Exit(opacity .9999)` 的透明内容包装来保住 ghost 退场子树——探针中确实能让内容继续绘制（红盒退场首帧仍有完整边界），但 MyGo 以“当前父节点”决定新节点归属，直接 `sel.Item(...)` / 子构造器仍挂到原根，导致 40 张弹出示例最终内边距/布局变化（如 Select 下拉 padding 4 被绕过）。因此已 `git restore` 该试验、未提交。若续作要修 ghost，必须同时重构各调用点的 children 构造上下文（而非只改 helper），并重拍受影响基线；不要直接复活这个半成品。

## 18. Round 9：ProgressActive 扫光状态（2026-12-25，goal round 9）

### 18.1 对照与实现

- antd 6.7.2 `es/progress/style/index.js:5-20,86-98`：线形 `status-active` 时 `.ant-progress-track:after` 使用 `genAntProgressActive` 关键帧——0–20% 为 `translateX(-100%) scaleX(0)`、opacity `.1→.5`；20%→100% 在 `motionEaseOutQuint` 下走到 `translateX(0) scaleX(1)`、opacity 0。`progressActiveMotionDuration=2.4s`（同文件 282 行），infinite。`progress.js:59-64` 把显式 `active` 保留为 active，即使 value≥100 也不自动切 success；`background: colorBgContainer`（`style.Palette.Background`）。
- `ant/feedback.go` 新增兼容导出 **`func ProgressActive() ProgressOption`**（`progressStatusActive Status = "active"` 显式设置 `statusSet`）。线形 `Progress` 的填充盒（静态宽度或 `ProgressValue` 的 Animated 宽度两种路径）挂 `progressActiveStripe` DrawOver：从首次绘制起算每 2.4s 一周期；只在前 20% 不画，之后 `e=EaseOutQuint((phase-.2)/.8)`，在填充圆角 `Clip` 内叠加 `Background.Alpha(.5*(1-e))`，矩形取 `X=r.X-r.W*(1-e)/2, W=r.W*e`（等价于 CSS 的 translateX(-100%)+scaleX(e) 左侧展开）。回调调用 `p.AnimationFrame()` 无限循环；`p.ReduceMotion()` 时不画且不请求帧。`ProgressCircle` 不画条纹（antd 的 active 规则仅 line track::after），传选项只作为显式 active 状态。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressDemo` 线形进度使用 `ProgressActive()`，拖动滑块时扫光随填充盒持续循环；该示例的静态截图相位为 0（无高光），基线哈希不变。

### 18.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressActiveStripe`：静态 60% active 的填充取样点初始为主色 `#1677ff`；600ms 后为 `#5ea1ff`（严格介于主色与容器色 `#ffffff` 之间）；再 1.8s（整一周期）回到主色起点；`FrameRequested()` 为 true 证明 infinite 扫光在走帧；ReduceMotion 分支 `FrameRequested()` false 且填充存在。既有静态/`ProgressValue` 线宽、色过渡、环形回归全过。
- `go test ./ant -count=1`、既有 1556 张静态截图基线不变；文档站 API 覆盖用例随新选项同步（示例已真实调用）。`samples/typography/typography_test.go` 的 infiniteMotion 白名单登记 `Feedback/可交互进度条`（ProgressActive 的 2.4s 无限扫光）；其余示例仍受“持续请求帧即失败”的守卫。

### 18.3 仍保留

- Notification stack 的 600ms 高度/裁切细节、Message/Notify Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress 的 `steps`/`percentPosition` 等未移植维度、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 19. Round 10：ProgressSteps 分段进度（2026-12-25，goal round 10）

### 19.1 对照与实现

- antd 6.7.2 `es/progress/Steps.js` + `progress/style/index.js:219-245`：`steps` 时 line progress 改为 n 个独立 `.ant-progress-steps-item`，每段默认宽 14px、高 8px、间隔 2px（`progressStepMarginInlineEnd = marginXXS/2`）、无圆角；`current = customRounding(steps × percent /100)`（默认 `Math.round`），索引 `i <= current-1` 点亮为 `defaultColor`，其余 `remainingColor=colorFillSecondary`。`steps-item` 的 `transition: all 300ms`（CSS 默认 ease）；`steps` 不会进入 continuous track 的 active `::after` 扫光。
- `ant/feedback.go` 新增兼容导出 **`func ProgressSteps(n int) ProgressOption`**：n>0 时改渲染 n 段 `t.Space(3.5) × h`（14×8 标准档）的方段，间距 `t.Space(0.5)`（2px），余段 `internal.FillSecondary(t)`（colorFillSecondary）。静态值直接按 `round(n × clamp(value)/100)` 点亮；配 `ProgressValue` 时每段用 `ui.AnimateColorTo` 在点亮/未点亮色间做 300ms EaseCSS 过渡。状态色仍走既有 default/success/error 语义，分段模式不叠加 `ProgressActive` 的 continuous 扫光；n≤0 回退连续线形。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressStatusDemo` 增加 `ant.Progress(60, ant.ProgressSteps(7))`（`round(7×0.6)=4` 段点亮，亮 4 段/余 3 段）；`feedback-05-*` 四张基线已重拍，总数仍 1556。

### 19.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressSteps`：5 段 60% 点亮前 3 段（单段纯主色连续宽 14px）；第 4 段初始非主色，`ProgressValue.Set(80)`（`round(4)=4` 应点亮索引 0–3）后 80ms 为 `#5399fb`（主色 `#1677ff` 过渡途中），再 300ms 到主色；最终不请求帧。60/80% 文字即时更新。既有 Progress（静态/动态线宽、状态色、环形、active 扫光）与全部 ant 回归通过。
- `go test ./ant -count=1`；`TestControlScreenshots`（`feedback-05-*` 预期更新后）1556 张通过；示例/API 覆盖与文档站门禁通过。

### 19.3 仍保留

- Notification stack 的 600ms 高度/裁切细节、Message/Notify Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress 的 `percentPosition` 等未移植维度、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 20. Round 11：Notification 默认 stack 折叠、缩放裁切与悬停展开（2026-12-25，goal round 11）

### 20.1 对照与实现

- antd 6.7.2 `es/notification/useNotification.js:22-24,80-101` 的 `DEFAULT_STACK_CONFIG={offset:8}` 会传给 rc-notification，`useStackConfig` 保留该默认，所以 **stack 默认开启**；`@rc-component/notification@2.1.1` 的 `hooks/useStack.js` 默认 `threshold=3`，`NotificationList/index.js:109-126` 的 `expanded = stackEnabled && (listHovering || keys.length <= threshold)`。此前本库一直按旧版线性列表渲染、旧卡在顶部，属于行为差异，不只是“尾部动画细节”。
- rc `useListPosition/index.js` 从 `configList`（最旧→最新）反序遍历：`getIndex` 返回 `keys.length-index-1`，index 0 是最新、位于 y=0（顶部）；折叠时旧卡 `y = 前一张底 + offset(8) - 自身高`，展开时按列表顺序自上而下留 16px gap。CSS `notification/style/index.js:122-133` 折叠且悬停时 `expanded`：最新以外的 index 1/2 分别 scale `.94`/`.88`（`1-min(index,2)*0.06`），index 0 不裁切、旧卡 `clip-path:inset(50% -50% -50% -50%)` 只露下半部，index≥threshold 的旧卡 opacity 0 且 pointer-events:none；notice transition 300ms `cubic-bezier(.22,1,.36,1)`，作用于 transform/inset/clip-path/opacity。antd 的列表内容容器高度下降另有 600ms delay 200ms 的过渡（本轮未做该容器层，见 20.3）。
- `ant/feedback_more.go` 的 `notifRegistry.layout` 按活跃（open）通知重算：活跃数≤3 或任一条 hover 时展开，最新在顶、旧卡按 gap 向下排；>3 且未 hover 时折叠，offset 取 `t.Space(2)`（8px），index 1/2/≥3 的 scale 对齐 `.94`/`.88` 并封顶 `.88`，旧卡 `ClipInset` 只露下半部，超过 threshold 的最旧卡隐藏且 `HitTest` 不接收指针。hover 用 registry 的任一活跃卡 `hover` 状态驱动（`setHover` 递增 `rev`），触发展开/离开收拢，均走既有 300ms EaseOutQuintCSS 过渡（新增 `ClipInset:true`、`Shadow:true`）。
- 隐藏卡在 MyGo 中 `Opacity(0)` 仍会绘制独立 boxShadow，且 `ClipInset` 不遮阴影；因此隐藏时同时把 `style.Shadow` 归零（随 300ms Shadow 过渡）并整盒 `ClipInset(100%)`。退场中的卡使用最后一次布局缓存（`entry.last`），避免关闭隐藏卡时 `open=false` 把布局回退成可见状态；修复了 5→4 条关闭隐藏旧卡时阴影多一层的泄漏。
- 既有回归按 antd 正确顺序更新预期：`TestNotificationStacksAndMovesUp`、`TestNotificationStackSurvivesDynamicRebuild`、`TestUIUXMotionNotificationStackGlide`（关闭最新通知，旧通知上移）；`TestUIUXNotificationRegistryCleansAfterUnmount` 与 `TestUIUXNotificationHeightChangeReflows`（最新通知长高后旧卡下移）。新增 `ant/uiux_notification_stack_test.go::TestUIUXNotificationDefaultStackCollapse`。

### 20.2 回归与证据

- 新测试用 5 条默认时长 0 的通知（900×860、Light）：折叠稳态最新标题宽 302px、y≈44；index 1 宽 283.88 = 302×.94、y≈56.1；index 2 宽 265.76 = 302×.88、y≈68.1；index≥3 同样 .88 但被隐藏。折叠稳态 `FrameRequested()==false`；关闭最旧隐藏卡 400ms 后文本树移除且与关闭前**逐字节截图像素完全一致**（证明隐藏卡的 opacity/阴影都被隐藏）。悬停最新卡后 100ms 图像既不同于折叠也不同于展开（300ms 过渡有中间帧），500ms 后四条剩余通知宽度全部为 302、标题 y≈44/147.6/251.2/354.8，`Animating()==false`；指针移出 100ms 时为收拢途中，再 400ms 后与折叠原图逐字节一致。
- 既有 Notification 默认时长、hover 暂停/恢复、`NotificationPauseOnHover(false/true)`、操作重开、Dynamic 重建、堆叠上移/高度回流与退场 ghost 测试全部 PASS；`go test ./ant -count=1` PASS，1556 张静态截图基线未变（示例只展示单条通知，不影响 settled golden）。`gofmt`/`go vet`/`internal/check`/`golangci-lint`/全量 `go test ./...` 证据见收尾记录。

### 20.3 仍保留 / 边界

- 已对齐 antd 默认 stack 的 offset 8/threshold 3、折叠/展开、最新在顶、缩放/裁切/隐藏、300ms 过渡与 hover 展开；**未**暴露 antd 的 `stack` 配置面（`stack:false`、自定义 threshold/offset），也**未**复刻列表内容容器 `height 600ms delay 200ms` 这一容器层（当前每张卡独立 300ms 位移动画）。Message/Notify 的 Toast 底座、ReduceMotion 对 colors/opacity/radius/shadows 的引擎边界、Progress `percentPosition` 等未移植维度、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 21. Round 12：ProgressPercentPosition 数值位置与 ProgressHeight（2026-12-25，goal round 12）

### 21.1 对照与实现

- antd 6.7.2 `es/progress/progress.js:38-45,92-116,139-155`：`percentPosition` 默认解构为 `align='end'`、`type='outer'`；`Line.js:42-...,145-155` 把 `progressInfo` 作为 rail 后的子节点（outer）或放进填充 track 内（inner）。`progress/style/index.js:124-152`：outer + start 用 `order:-1` 放到轨道前，outer + center 用 `-body-layout-bottom` 改为 `flex-direction:column; align-items:center; gap:marginXXS(4px)`（DOM 仍 rail 在前、数值在下）；inner 的 `indicator-inner` 是白色（`colorWhite`）、`paddingInline:paddingXXS(4px)`、宽 100% 的 flex，`align=start/center/end` 对应 `justify-content:start/center/end`。`track` 的 `min-width:max-content` 保证低进度时百分比仍完整；`progress.js:101-107` 的 inner 始终走百分比 Text 分支（即使 success / error，不切状态徽标）。antd 6.7.2 的 Progress 源码/d.ts **没有 `loading` 属性**，旧台账中的 `loading` 条目不再列为缺口。
- `ant/feedback.go` 新增兼容导出：
  - `type ProgressAlignKind` + `ProgressAlignStart/Center/End`；
  - `type ProgressPositionKind` + `ProgressPositionOuter/Inner`；
  - `func ProgressPercentPosition(align ProgressAlignKind, placement ProgressPositionKind) ProgressOption`；
  - `func ProgressHeight(units float32) ProgressOption`（主题单位，默认 2=8px；对应 antd size 的线形高度子集，文档给出的 inner 示例用 20px 高）。
  `ProgressPercentPosition` 保持默认 end+outer 像素不变；start outer 把数值放左、轨道在右；center outer 用全宽 Column 把数值放轨道下方居中（gap 4px）；inner 把白色百分比放进填充轨道，start/center/end 沿填充区对齐并加 4px 横向 padding；填充轨道用 MyGo `ui.ShapeText` 实测标签宽度 + 8px padding 作为 `MinWidth`，保证 0%/100% 不被零宽轨道裁掉。Dynamic 的 `ProgressHeight` 用于连续与分段轨道；Circle 忽略高度/对齐（但 inner 时 antd 共享 Text 分支让它 success 也显示百分比，本库同步该文字行为）。`ProgressSteps` 的 inner 只强制百分比文字、不改变分段轨道后的布局。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressDemo` 追加两条示例：`center+outer`（条下居中 60%）与 `start+inner + ProgressHeight(5)`（蓝条内左对齐白色 60%）；`feedback-04-*` 四张基线已预期更新，总数仍 1556。

### 21.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressPercentPosition`：480×180、内容区 432px、padding 24；start outer 数值 x=24、填充从 62 开始；center outer 数值 y=36 位于填充底 32 下方、中心 240 对齐进度区中心 240；inner center 填充宽 51%、文字中心 134.2 vs 填充中心 134.0，轨道高 20，白色文字像素 108；inner start 文字 x=28（填充左界+4），inner end 右界对齐填充右界−4；inner success 显示 100%、Circle inner success 显示 100%；percent=0 的 inner center 仍显示 0% 且文字宽 19px、填充扩到能容纳文字。
- 新增 `TestUIUXProgressPercentPositionDynamic`：`ProgressValue` 20→70，文字即时变 70%，内嵌填充中心 20%=67.0 → 80ms=101.5（中间帧）→ 终态 175.0，300ms 后不再请求帧。既有 Progress 线宽/状态色/Circle/Active/Steps 测试全部 PASS；`go test ./ant -count=1` PASS，`feedback-04-*` 更新后 1556 张静态基线全部通过，文档/示例/API 覆盖与全量门禁通过。

### 21.3 仍保留 / 边界

- 本轮补齐 percentPosition 的四组线形位置 + 可加高轨道；未实现 antd `format` 自定义模板、success 分段、`railColor/strokeColor` 自定义色板与 `size` 的小/任意档完整面，这些仍属未移植的 Progress 维度。旧台账所列 `loading` 不是 antd 6.7.2 的 API，已从缺口清单删除。Notification 自定义 stack 配置/600ms 容器高度、Message/Toast、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 22. Round 13：ProgressFormat 自定义进度文字（2026-12-25，goal round 13）

### 22.1 对照与实现

- antd 6.7.2 `es/progress/progress.js:93-116`：`format(percent, successPercent)` 存在时 `progressInfo` 始终走 Text 分支（即使 status 为 success / exception，也不切实心勾/叉）；默认格式是 `${percent}%`。`progress/style/index.js:37-56` 的 `.indicator` 默认 `colorText`，外层 `status-exception` / `status-success` 分别把文字色改成 `colorError` / `colorSuccess`；inner 的 `.indicator-inner { color: colorWhite }` 优先级更高。Circle 的 `.circle .indicator { color: circleTextColor }` 在后续样式覆盖状态色；Steps 不套用 inner 白色/布局样式。
- `ant/feedback.go` 新增兼容导出 **`func ProgressFormat(fn func(int) string) ProgressOption`**。Go 简化为单参数：fn 收到本库既有规则下钳制并四舍五入的 0–100 整数，返回完整文案（不再传 antd 的 successPercent）。默认 `"%d%%"`；传 nil 恢复默认。传了模板时：线形外置文字即使自动 success（value≥100）或显式 error 也显示模板文字，文字颜色取 `progressIndicatorColor` 对应的主题 Success / Danger / Text；inner 仍为白色；Steps inner 只强制文字并使用状态色；Circle 显示模板文字且保持 circle 文字色。
- inner 的最小宽度实测从默认 `"%d%%"` 改为实际模板输出（`progressText` → `ui.ShapeText` + 8px padding），所以 `format` 返回较长文案时，0% 也会按文字宽度扩展填充轨道而不裁字。`ProgressValue` 动态改变目标值时，`ui.Dynamic` 立即用新值调用模板重建文案（所以模板应保持轻量、幂等）。
- `samples/feedback/demo.go::ProgressDemo` 追加 `ant.Progress(68, ant.ProgressFormat(func(p int) string { return fmt.Sprintf("%d / 100", p) }))`，四张 `feedback-04-*` 基线已预期更新，总数仍 1556。`api/ant.txt` 已重生。

### 22.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressFormat`：68.4 的模板收到 68 并只显示 `68 pts`（不残留默认 `68%`）；100 的 success 显示 `done 100` 且文字矩形内纯 success 主题色像素 32 个；error 显示 `bad 68` 且纯 danger 主题色像素 77 个（不再夹杂状态徽标）；inner center 0% 的自定义 `0 points remaining` 宽 115.9px、填充包围盒宽 123px 且文字完整落在填充内；Circle success 的 `done 100` 显示文字；ProgressValue 20→70 时文案立即由 `20 pts` 变 `70 pts`，400ms 后无动画帧。既有 Progress 对齐/高度/动态/Circle/Active/Steps 回归全部 PASS。
- `go test ./ant -count=1`；`feedback-04-*` 更新后 1556 张静态基线、Gallery、文档站、API 覆盖与全量 `go test ./...` 通过（收尾记录见提交说明）。

### 22.3 仍保留 / 边界

- 未移植 antd `format` 的第二参数 `successPercent`（本库没有 success 并行进度）；Progress 的 success 分段、`railColor/strokeColor` 自定义色板与完整 `size` 档仍留待后续。Notification 自定义 stack 配置/600ms 容器高度、Message/Toast、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 23. Round 14：Message / Notify Toast 入场与退场 Motion（2026-12-25，goal round 14）

### 23.1 对照与实现

- antd 6.7.2 `es/message/PureList.js` 的 Message 直接复用 `@rc-component/notification` 的 `NotificationList placement="top"`（`stack:false`），并非无 Motion 的独立静态提示。`@rc-component/notification@2.1.1 assets/index.css` 的 `.rc-notification-top` 进入/出现从 `translateY(-64px)+opacity 0` 到原位，退场从原位回到 `translateY(-64px)+opacity 0`；antd `notification/style/notification.js` 的 `genNotificationItemMotionStyle` 以 `motionDurationMid=200ms`、`motionEaseInOut`（`cubic-bezier(.645,.045,.355,1)`）过渡 `transform/inset/clip-path/opacity`，覆盖 rc 资源里的 300ms/Quint 默认值。Message 2 秒/3 秒计时仍与 Motion 独立，退场期间保留 ghost。
- `ant/feedback.go::antToastViewport` 的 `msg.Root.Style(...)` 增加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200ms, Ease: internal.EaseAntdInOut}, Pose: true, Opacity: true})` 与 `style.Enter/Exit(style.Pose(style.Transform{Y: -t.Space(16)}), style.Opacity(0))`。标准档 `t.Space(16)=64px`，曲线用 `EaseAntdInOut`；`Pose` 移动由 MyGo 的 `Pose` 过渡负责（ReducedMotion 下遵循既有引擎策略），`Opacity` 同步。`entering/leaving` 都作用于 MyGo `For` 行的根，故退出时自动保留 ghost 到 200ms 再卸载。Message 与 Notify 共用该 root，两者同时补齐；无公开 API 变化，也不改静态外观/示例截图。

### 23.2 回归与证据

- 新增 `ant/uiux_message_motion_test.go`：
  - `TestUIUXMessageMotion`：点击后 `Animating()==true`；入场首帧标题 y≈−53.7（低于稳态 8.0）、采样中间帧 y≈6.0 位于两端之间且与首帧/稳态像素都不同；300ms 后静止、文案仍在；2 秒后默认 3s 的 Message 仍显示；`MessageDismissAll` 后立即 `Animating()==true`，退场中间帧与起点不同，再 200ms 后文案从文本树移除、居中提示区域与入场前逐像素一致。
  - `TestUIUXNotifyMotion`：Notify 同样验证入场的上落中间帧、标题与描述到终态、退场中帧、200ms 后 ghost 卸载且区域无残留。残留断言只看居中提示区域（点击按钮自身的 hover/focus 像素不计）。
- 既有 `TestUIUXMessageWrapsAndDefaultsToThreeSeconds`（默认3s、长文换行）、`TestMessageNotifyReturnKey`、`TestNotifyRendersDescriptionAndAction` 等 Message/Notify 回归全部 PASS；`go test ./ant -count=1` PASS；静态 1556 张基线预期无变化。全量 `go test ./...`、`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查收尾通过（见提交说明）。

### 23.3 仍保留 / 边界

- 本轮关闭“Message/Notify Toast 无独立入场曲线”这一项；仍有 Notification 自定义 stack 配置与 600ms 容器高度、Progress success 分段/自定义色板/完整 size 档、ReduceMotion 对 colors/opacity/radius/shadows 的 MyGo 引擎边界、MyGo ghost 退场内容子树边界，以及逐控件“交互 / 精致感”审查；整体 goal 保持 active。

## 24. Round 15：ProgressStrokeColor / ProgressRailColor 自定义色（2026-12-25，goal round 15）

### 24.1 对照与实现

- antd 6.7.2 `es/progress/Line.js` 的 `strokeColor` 把颜色写到 track 的内联 `background`（覆盖 CSS 的 default/success/exception 状态色），`railColor` 是未完成 rail 的 `backgroundColor`；`Circle.js` 从 `getStrokeColor` 取弧线 stroke 并支持 railColor；Steps 的每段用相同 strokeColor（数组）与 `mergedRailColor=railColor ?? trailColor`。`progress.js:48-54,99-116` 的 `strokeColorIsBright` 仅在调用方显式给非数组颜色时计算，line+inner 会加 `indicator-bright`，CSS 把内嵌文字从 white 改成 `rgba(0,0,0,.45)`，确保浅色轨道可读。`strokeLinecap`、渐变/数组/Done 分段等不在本轮范围。
- `ant/feedback.go` 新增兼容导出：
  - `func ProgressStrokeColor(color style.Color) ProgressOption`：自定义实色填充；覆盖状态色，作用于连续线形填充、`ProgressSteps` 点亮段与 `ProgressCircle` 进度弧；状态徽标/外置文字仍各按语义色；`ProgressValue` 的 300ms 颜色动画与 `ProgressActive` 的高光继续复用。传零值恢复主题色。
  - `func ProgressRailColor(color style.Color) ProgressOption`：未完成轨道（线形 rail、Steps 未点亮段、Circle 底轨）的自定义实色；传零值恢复主题默认。
  - 线形 inner 显式浅色 `strokeColor` 时按 antd `indicator-bright` 改用 `black.Alpha(0.45)` 文字；实现用 YIQ 加权 `(299R+587G+114B)/1000 ≥128` 的亮色判断（@ant-design/fast-color 的亮度思想，边界为近似）；深色/默认主色仍用白字。`ProgressStrokeColor` 不做渐变/数组色与 `success.strokeColor`，godoc 写明。
- `samples/feedback/demo.go::ProgressDemo` 的 start+inner 示例现在显式用 `ProgressStrokeColor(#B7EB8F)` + `ProgressRailColor(#E6F4FF)` 展示浅底深字；其余示例保持默认色。`feedback-04-*` 四张基线预期更新，1556 张总数不变。`api/ant.txt` 已重生。

### 24.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressCustomColors`：40% 连续线形自定义 fill `#7c3aed` 纯色区间 (25..181)、rail `#e9d5ff` (181..418)，填充占整条 fill+rail 轨道 39.6%（≈40%），全图无主题 Accent 残留；`value=100` 自动 success 仍画自定义填充（覆盖成功绿）；Steps(5)60% 的点亮段=fill、未点亮段=rail；Circle(40) 弧=fill、底轨=rail 且两类像素都存在；浅色 `#B7EB8F` inner(60%) 的百分比字形像素含 75 个深色回退像素（白字在浅底上不可读的问题已避免），深色 `#001342` inner 仍采样到白字像素。截图四主题均确认内嵌文字清晰。
- `go test ./ant -count=1`、`feedback-04-*` 更新后 1556 张静态截图、Gallery、文档站、API 覆盖与全量 `go test ./...` PASS（收尾记录见提交说明）；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查通过。

### 24.3 仍保留 / 边界

- 未移植 Progress 渐变 `strokeColor`、数组分段色、`success.strokeColor`、success 分段、`format` 第二参和完整 `size` 档；自定义色亮度边界按加权阈值近似，不提供 antd 的 `style`/语义 DOM 覆盖。Notification 自定义 stack 配置/600ms 容器高度、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 25. Round 16：ProgressSuccess 成功段（2026-12-25，goal round 16）

### 25.1 对照与实现

- antd 6.7.2 `es/progress/Line.js:121-155` 的 `successTrackStyle` 为 `width:${validProgress(successPercent)}%`，但该 `div.ant-progress-track-success` 嵌在已完成 `track`（宽 `${percent}%`）内部且共享绝对定位样式，因此实际宽度是完成填充的 `successPercent%`（整条轨道 `percent%×successPercent%`）；`progress.js` 的 `getSuccessPercent` 缺省 `undefined`。用本机 Edge 无头渲染按 antd CSS 复现 `percent60/success30`（rail360）：绿色63px≈17.5%整轨、蓝色到216px（60%），确认这是 antd 6.7.2 的真实行为而不是误读。`Steps` 不消费 `success`；`Circle` 的 success 走 rc-progress 双段弧，本轮未做。
- `ant/feedback.go` 新增兼容导出：
  - `func ProgressSuccess(percent float64) ProgressOption`：只作用于连续线形；success percent 钳制0–100；在已完成填充内画成功色段，宽度=当前填充宽×percent/100，因此 `Progress(60, ProgressSuccess(30))` 的绿色段约占整轨18%、占当前填充30%；随 `ProgressValue` 的 300ms 宽度动画每帧按 `DrawOver` 的当前 `r.W` 重新计算，成功段同步伸缩。`0` 不显示；`Steps` 不影响（antd 一样不使用 success）；Circle 暂不支持（godoc 写明）。
  - `func ProgressSuccessColor(color style.Color) ProgressOption`：成功段实色的 antd `success.strokeColor`，默认主题 Success，零值恢复默认；不影响整体 status 或自定义 strokeColor 的完成色。
  - 成功段用与线形 h 相同的圆角半径（`h/2`），在 inner 文字之后绘制（与 antd 的 success track 在 DOM 中位于 children 之后一致）；若同时 active，`progressActiveStripe` 再覆盖其上。`api/ant.txt` 已重生。
- `samples/feedback/demo.go::ProgressDemo` 追加 `ant.Progress(60, ant.ProgressSuccess(30), ant.ProgressSuccessColor(#389e0d))` 成功段示例（显式覆盖默认成功绿并满足导出 API 示例覆盖守卫）；`feedback-04-*` 四张基线预计更新，总数仍1556。

### 25.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressSuccessSegment`：静态 `Progress(60, ProgressSuccess(30))` 绿色边界 (25..94)、蓝色到260，完整填充236px、绿色纯色69px占当前填充29.2%（整轨≈18%），绿色在填充左端；ProgressValue 60→80 动态时绿色宽 69→77（80ms 中间帧）→93，占当前填充始终≈30%；`ProgressSuccessColor(#fa541c)` 覆盖默认成功绿；`ProgressSteps(5)` 加 ProgressSuccess 不出现成功色段。
- `go test ./ant -count=1`；`feedback-04-*` 更新后1556张静态截图、Gallery/文档站/API覆盖及全量 `go test ./...` PASS；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API检查通过（收尾记录见提交说明）。

### 25.3 仍保留 / 边界

- 未移植 antd Circle 的 success 双段弧、Progress 渐变/数组色（success.strokeColor 的实色已支持）、`format` 第二参 `successPercent`、完整 `size` 档；成功段沿用 antd 当前嵌套比例（不是绝对百分比），不得在文档里误写为整轨 percent%。Notification 自定义 stack 配置/600ms 容器高度、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 26. Round 17：Circle 的 ProgressSuccess 双段弧（2026-12-25，goal round 17）

### 26.1 对照与实现

- antd 6.7.2 `es/progress/Circle.js` 调 `getPercentage({percent,success})`（`utils.js:34-42`）得到 `[realSuccessPercent, validProgress(percent-successPercent)]`，再由 `@rc-component/progress@1.1.0 es/Circle/index.js`（[Circle/index.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/index.js)、[util.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/util.js)）按 `stackPtg` 从12点起画两段**绝对弧**：成功段 `0→success%`，剩余段 `success%→percent%`；`percentList.map(...).reverse()` 后剩余段先画、成功段后画（圆帽交界处成功色在上）。`getStrokeColor` 返回成功色（主题绿，可由 `success.strokeColor` 覆盖）与剩余色（`strokeColor` 或状态色）。与 Line 的“嵌套在当前填充内”不同，Circle 的 success 独立于整体 percent；`success>percent` 时剩余长度为0但仍画成功弧。
- `ant/feedback.go::ProgressCircle` 的 Draw 回调抽出 `drawArc(start,span,color)`：`cfg.successOn` 时计算 `successFrac=clamp(success)/100`、`remain=max(frac-successFrac,0)`，**先** `drawArc(successFrac,remain,arcColor)`、**后** `drawArc(0,successFrac,successColor)`；成功色取主题 Success 或 `ProgressSuccessColor` 的实色。`frac` 仍取 `ProgressValue` 的 pctAnim 值（整圆目标）及状态 `colorAnim`：动态60→80时成功弧固定0→30%，剩余弧从30%平滑延长到80%。自定义 strokeColor/railColor、状态色外环逻辑、中心文字与 percentPosition.inner 行为不变。`ProgressSuccess` godoc 改为同时描述线形嵌套与 Circle 绝对分段；`ProgressSuccessColor` 同步用于两者。
- `samples/feedback/demo.go::ProgressDemo` 在第一只动态 Circle 旁新增 `ant.ProgressCircle(0, ProgressValue(value), ProgressSuccess(30))`，显示68%时固定的0→30%绿色弧和30→68%蓝色剩余弧；`feedback-04-*` 四张基线预计更新，1556 张总数不变。无需新增公开 API（复用 Round16 的 `ProgressSuccess/ProgressSuccessColor`）。

### 26.2 回归与证据

- 新增 `ant/uiux_progress_motion_test.go::TestUIUXProgressCircleSuccess`：Circle 中心(84,84)、半径57 处顺时针采样：20°（success区）为主题 Success、120°/180°（剩余区）为主色、270°为底轨无色；`ProgressValue` 60→80 时主色弧像素 554→824→924（80ms中间帧后到终态），成功弧像素 577→577→577 固定，证明成功段不随整体伸长；`ProgressSuccessColor(#fa541c)` 在 Circle 上生效；`ProgressCircle(20, ProgressSuccess(30))` 仅绘0→30%成功弧、主色剩余弧像素为0（与 rc-progress 的 `[30,0]` 一致）。四主题截图确认双段弧清晰无断裂。
- 既有 `TestUIUXProgressSuccessSegment`（线形仍为嵌套比例）、Progress 对齐/高度/Format/颜色/Active/Steps 等回归全部 PASS；`go test ./ant -count=1`、`feedback-04-*` 更新后1556张静态截图、Gallery/文档站/API覆盖及全量 `go test ./...` PASS；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API检查通过（收尾记录见提交说明）。

### 26.3 仍保留 / 边界

- Circle 的 success 双段弧已补齐，`ProgressSuccessColor` 实色同时支持 Line/Circle；仍未移植 progress 渐变/数组色、`format(percent, successPercent)` 第二参、完整 `size` 档与 Circle steps；Notification 自定义 stack 配置/600ms 容器高度、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 27. Round 18：NotificationShowProgress 底部倒计时条（2026-12-25，goal round 18）

### 27.1 对照与实现

- antd 6.7.2 `notification/interface.d.ts` 的每通知 `showProgress?: boolean`（默认关）由 `notification/index.js`/`useNotification.js` 透传 rc-notification。`@rc-component/notification@2.1.1 es/Notification.js:171-175` 只在 `showProgress && typeof duration==='number' && duration>0` 时渲染底部 `<progress max=100 value=validPercent>`；`validPercent=100-min(max(percent*100,0),100)`，`useNoticeTimer.js` 用 rAF 把 elapsed/duration 每秒推进并在 pause 时停止 walking、resume 继续。`notification/style/notification.js:203-229` 给进度条绝对定位 `bottom:0`、左右各让出 `borderRadiusLG(8px)`、高 `notificationProgressHeight(2px)`、圆角8；底轨 `rgba(0,0,0,.04)`，进度值用 `progressBg=linear-gradient(90deg, colorPrimaryBorderHover, colorPrimary)`（`index.js:13,35`），剩余条从满宽向右收缩，到期随卡片退场。
- `ant/feedback_more.go` 新增兼容导出 **`func NotificationShowProgress() NotificationOption`**（默认关的无参开关；未传时不画）。`notificationConfig.showProgress` 只在 `timer!=nil`（即 `NotificationDuration` 正数；默认4.5s）时把 `notificationCountdown(t,timer)` 加到卡片最后一子项：绝对底边、`Left/Right` 让出 `ControlRadius(Large)`、高 `t.Space(0.5)`=2px、圆角；Draw 画底轨 `internal.FillQuaternary` 和以 `HoverColor(t,t.Accent)→t.Accent` 的90° `ui.LinearGradient` 填充，宽度=`r.W × timer.fraction()`。`notifTimer.fraction()` 在运行中用 `remaining-(now-started)`，暂停后直接用已冻结的 `remaining`，避免重复扣时。常驻 `NotificationDuration(0)` 与负数没有 ticker，所以传 ShowProgress 也不画（与 rc 条件一致）。
- 倒计时 Draw 在 `timer.running` 时 `p.AnimationFrame()` 逐帧重绘；首次/到期由正常帧驱动。**测试发现的真实缺陷**：悬停暂停后移出，`timer.resume()` 虽已重启 schedule，但卡片没有触发重绘，条会停在暂停宽度直到关闭。修复：`notifTimer.wake func()`，`notificationCountdown` 登记为 `bar.Repaint`，`notifTimer.start()` 成功后调用 wake 请求一帧，后续 Draw 再自行续帧。`NotificationPauseOnHover(false)` 时悬停不调用 pause，条继续收缩。ReduceMotion 下仍按真实剩余时间重绘（它是计时指示，不做运动插值）。
- `samples/feedback/demo.go::GuideDemo` 的 5s 通知显式加 `NotificationShowProgress()`，示例说明注明底部倒计时条；该示例的通知初始可见，因此 `feedback-17-*` 四张静态基线随底部倒计时条全部预期更新（总数仍 1556）。`api/ant.txt` 已重生。

### 27.2 回归与证据

- 新增 `ant/uiux_notification_progress_test.go::TestUIUXNotificationShowProgressCountdown`：1.2s 通知 + ShowProgress，入场后 +400ms 条包围盒 (500,84)-(731,86)、像素462（x500=卡片左492+8，底边 y86=卡片24+61）；+700ms 宽缩到129；运行中 `FrameRequested()==true`；悬停标题后宽129 暂停400ms 仍129 且不再请求帧；移出后（修复 wake）FrameRequested=true，300ms 后宽缩到17；到期通知退场后整图蓝色条像素归零。
- 新增 `TestUIUXNotificationShowProgressDefaultsAndPauseOff`：未传选项的1.2s通知无条；Duration(0)+ShowProgress 无条；900ms通知 + `NotificationPauseOnHover(false)` 悬停时宽226→77继续收缩且仍到期把 open 写回 false。`GuideDemo` 通知初始可见，`feedback-17-light-standard.png` 等四主题静态基线已随底部倒计时条预期更新（总数仍 1556）；视觉抽帧 `.audit/r21-showprogress.png` 确认为卡片底部细圆角渐变条。
- `go test ./ant -count=1`、文档/API覆盖与全量 `go test ./...` PASS（收尾记录见提交说明）；`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API检查通过。

### 27.3 仍保留 / 边界

- showProgress 已补齐；Notification 的 stack=false/自定义 threshold/offset 配置面、列表容器 600ms delay200 高度过渡、鼠标悬停中 `pauseOnHover=false` 的条连续性已由测试覆盖；`showProgress` 的 `styles/classNames` 覆盖不提供。Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 28. Round 19：Notification 列表 stack 配置（2026-12-25，goal round 19）

### 28.1 对照与实现

- antd 6.7.2 `es/notification/interface.d.ts` 的 `NotificationConfig.stack?: boolean | { threshold?: number }` 是**列表级**配置；`useNotification.js:22-24,80-101` 用内部默认 `{offset:8}` 与它合并，`useStackConfig` 在传 `false` 时返回 false，传 `true` 时保留 offset8，传 `{threshold:n}` 时在默认 offset8 上覆盖 threshold。`@rc-component/notification@2.1.1 es/hooks/useStack.js` 的 threshold 缺省3；`NotificationList/index.js` 的 `expanded = stackEnabled && (listHovering || keys.length <= threshold)`；`useListPosition` 仅在 `stackEnabled && !expanded` 时使用叠加定位（新卡的 y 递推 = 前一张底 + offset8 − 自身高），展开或 stack=false 时一律线性 gap 排列。**更正旧记录**：antd 6.7.2 的公开 config 没有 offset 字段，offset 固定由内部默认8传入（本库仍取 `t.Space(2)`=8），本轮不虚构公开 offset  API。
- antd `notification/style/index.js:7,85-86,117-130` 的 `DEFAULT_COLLAPSED_STACK_VISIBLE_COUNT=3`：折叠时 `clip-path` 旧卡自上半裁切、`--notification-scale=1-min(index,2)*.06`，且 `:not(.stack-in-threshold)` 与 `:nth-last-child(n+4)` 都会把卡设为 opacity0/pointer-events:none。因此 **threshold 只决定展开边界与低于3时的可见数**：threshold=5 在6条折叠时仍最多露出最新3条，index=3/4 都隐藏；threshold=1 则 index≥1 都隐藏。`stack:false` 完全不施加上述裁切/缩放/隐藏/指针限制。
- `ant/feedback_more.go` 新增两个兼容导出（均返回 `NotificationOption`）：
  - **`func NotificationStack(b bool) NotificationOption`**：antd stack 开关（默认开启，默认-on 选项用 bool 形式）；`false` 时所有通知始终最新在顶、线性全宽，悬停不改变布局，旧卡可点击。
  - **`func NotificationStackThreshold(n int) NotificationOption`**：antd stack.threshold（默认3；负数归一为0），仅在 stack 启用时生效。折叠条件改为 `len(active)>threshold && !hovering`；隐藏条件改为 `index>=threshold || index>=3`；`pointerEnabled` 使用 `min(threshold,3)`（threshold≤0 时折叠态全部不接指针，与 rc 的 `stackInThreshold` 一致）。
  - 这两个选项作用于**当前 Context 的整个通知列表**（registry 新增 `stack`/`threshold` 字段）。未显式传选项的卡不会重置列表值；多张卡传不同值时后构建的一张覆盖先前值；由 false 恢复默认需再显式传 `NotificationStack(true)`，由自定义阈值恢复需再传 `NotificationStackThreshold(3)`。`registry.configure` 检测到变化后经既有 Post→`rev` 流程重算所有卡，因此信号驱动的 `ui.Dynamic` 可原地切换，不必重新挂载通知。
- `samples/feedback/demo.go::NotificationTypeDemo` 在既有类型按钮下加入「显示4条通知 / 关闭全部 / 关闭堆叠 / 恢复阈值2」真实操作；四条常驻通知位于各自的 `ui.Dynamic`，读取 `stacked` 信号后选择 `NotificationStack(true/false)` 并始终展示 `NotificationStackThreshold(2)`。通知初始关闭，因此静态截图不显示折叠态，但多出的按钮改变初始布局。

### 28.2 回归与证据

- 新增 `ant/uiux_notification_stack_config_test.go` 四组顶层回归：
  - `TestUIUXNotificationStackDisabled`：900×900 下 5 条通知全部宽302px，标题 y=44/191.6/339.2/486.8/634.4（最新在顶、间距147.6），稳态无帧；悬停最新卡前后逐字节相同；最旧卡「查看日志1」动作真实可点并关闭（clicks=[1 0 0 0 0]）；关闭最新卡后下一张上移到 y44 顶部。
  - `TestUIUXNotificationStackThresholdLower`：threshold=1、4条时折叠：标题宽302/283.88(.94)/265.76(.88)/265.76(.88)；悬停最新卡100ms为过渡中间帧，500ms全部变302并线性排到 y44/147.6/251.2/354.8；移出恢复折叠且逐字节一致；关闭三条隐藏旧卡后文本树移除且折叠画面逐字节不变。
  - `TestUIUXNotificationStackThresholdRaised`：threshold=4 时4条自动全宽（y44/147.6/251.2/354.8，非折叠）；6条时折叠缩到 .94/.88，关闭最旧两条（隐藏卡）后剩4条自动恢复全宽线性；同样6条 threshold=4 的折叠截图与默认 threshold=3 逐字节相同，证明「折叠最多3条」上限。
  - `TestUIUXNotificationStackConfigDynamicToggle`：`ui.Dynamic` 中由信号切换 stack=true(threshold2)→false→true；关掉后四条全宽302、y44..354.8；切回后恢复 index1=.94、index2=.88 的折叠比例，两端稳态均不再请求帧。
- 既有默认 stack/悬停展开/声明周期/Notification 计时回归 `go test ./ant -run 'Notification|Stack'` PASS。`NotificationTypeDemo` 的 `feedback-18-*` 四张静态基线随新增按钮与说明更新（960×360，总数仍1556）。`api/ant.txt` 已重生；示例真实调用两个新导出并满足覆盖守卫。
- 全量门禁 `go test ./... -count=1`、`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查以提交前日志为准（通过后提交与推送）。

### 28.3 仍保留 / 边界

- Notification 列表内容容器 `height 600ms delay 200ms` 的容器层过渡仍未复刻（当前每张卡独立 300ms 位移动画）；`styles/classNames` 语义覆盖不提供。Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 29. Round 20：Table 排序指示实心 Caret 与列右缘对齐（2026-12-25，goal round 20）

### 29.1 对照与实现

- antd 6.7.2 `es/table/hooks/useSorter.js` 导入 `CaretUpOutlined`/`CaretDownOutlined`，`sortOrder === ascend/descend` 给对应箭头加 `active`。`es/table/style/sorter.js`：`.column-sorters` 为 `display:flex; flex:auto; align-items:center; justify-content:space-between`，`.column-title` 为 `position:relative; z-index:1; flex:1; minWidth:0`；sorter `marginInlineStart:marginXXS(4px)`、整体 `color:headerIconColor`、`transition:color motionDurationSlow(300ms)`，箭头字号 `fontSizeIcon`、激活 `colorPrimary`，`up + down { marginTop:-0.3em }`；悬停整格时 `.column-sorters:hover .column-sorter { color:headerIconHoverColor }`，激活子节点因自身 colorPrimary 不被继承色覆盖。`theme/util/alias.js:72` 的 `fontSizeIcon=fontSizeSM(12px)`；`table/style/index.js:193,230-231` 的 `headerIconColor=colorIcon(colorTextTertiary)×opacityLoading(.65)`、`headerIconHoverColor=colorIconHover(colorText)×.65`。此前本库用线形 `Up`/`Down`、约 11px、紧贴标题、恒为 `TextMuted(.65)` 且无悬停着色/过渡，未对齐 P2-07 所述的实心 caret。
- `ant/icons_gen.go` 增加两个 outlined SVG 常量 `CaretDown`、`CaretUp`：路径来自 [@ant-design/icons-svg@4.4.2 CaretUpOutlined](https://unpkg.com/@ant-design/icons-svg@4.4.2/es/asn/CaretUpOutlined.js) 与 [CaretDownOutlined](https://unpkg.com/@ant-design/icons-svg@4.4.2/es/asn/CaretDownOutlined.js)，并与 antd 6.7.2 实际依赖的 [@ant-design/icons@6.3.4 CaretUpOutlined](https://unpkg.com/@ant-design/icons@6.3.4/es/icons/CaretUpOutlined.js) / [CaretDownOutlined](https://unpkg.com/@ant-design/icons@6.3.4/es/icons/CaretDownOutlined.js) 核对路径一致；在 `.audit` 临时目录经 `go run ./tools/genicons` 生成常量文本后以补丁加入生成文件。`api/ant.txt` 因新增两个导出常量而重生（纯新增，无破坏性变更）。
- `ant/table.go` 可排序表头：标题包进 `Grow(1)` 的 Row，并按 `cellJustify(col.Align)` 对齐文字（对应 antd `.column-title` flex1 与 th 的 `text-align` 继承）；可排序 `cell` 标记 `Group()`，箭头用 `style.TextColor` + `style.GroupHover(TextColor)` + `ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Colors:true})` 对齐整格悬停颜色与 300ms 过渡。图标为 `CaretUp`/`CaretDown`，尺寸 `internal.Rem(t,0.86)`≈12px，`CaretDown` 的 `MarginTop(-size*0.3)`≈-3.6px（-0.3em）；idle=`internal.TextTertiary(t).Alpha(.65)`，hover=`style.Palette.Text.Alpha(.65)`；激活方向与 hover 都用 `style.Palette.Accent`（激活时悬停仍主色，另一端悬停灰）。非排序表头和单元格保持原路径。

### 29.2 回归与证据

- 新增 `ant/uiux_table_sorter_test.go::TestUIUXTableSorterCaret`：760×260 标准亮色表格中，首个排序箭头像素中心 x=239.5，对应表头列右缘−padding16−6=239.67；idle 最深灰 #b0b0b0（56 个灰像素，0 蓝像素），行轮廓上三角宽 2→4→6→8→8、下三角宽 8→8→6→4→2（实心方向正确，末行49到下首行52仅隔2空行，体现 -0.3em 叠放）；悬停表头100ms 箭头灰为 #7f7f7f 中间态，400ms 到 #676767 且动画结束，移出400ms 回到 #b0 且整图像素与初始逐字节一致。点击表头升序：上箭头 `bluePixels=28, gray=0`、下箭头保持悬停灰103；第二次降序上下互换；第三次取消排序无蓝像素，移出后整图恢复初始。
- 新增 `TestUIUXTableSortableHeaderAlign`：三个180px可排序列表头在左/中/右 align 下标题暗像素范围分别 x=42..81（距单元格左17px）、274..299（中心286.5，与扣除 sorter/gap 后的标题弹性区中心287对齐）、492..531（距标题区右缘约2px内），证明 flex:1 标题区保留列对齐且 sorter 在列右缘。
- `go test ./ant -count=1` PASS。既有 `table-01/02/03/05` 与 `extra-17` 五个可排序表示例 × 四主题共20张静态基线随新 caret/颜色/右对齐更新（总数仍1556，其他1536张不变）；已抽查 `table-01-light-standard`、`table-02-light-standard`、`extra-17-dark-standard`，标题对齐/选择列/行底色未回退。本轮无需新增示例，既有可排序示例直接展示。
- 收尾 `gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查/全量 `go test ./... -count=1` 全部通过（含20张更新基线在内的1556张静态截图、Gallery、文档站与 API 覆盖）。

### 29.3 仍保留 / 边界

- P2-07 的实心 caret 已关闭。Table 的 `TableExpandable + TablePageSize` 组合仍不支持（godoc 已注明）；Notification 列表容器 600ms delay200 高度过渡、Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 30. Round 21：TableExpandable 与 TablePageSize 组合（2026-12-25，goal round 21）

### 30.1 对照与实现

- antd 6.7.2 `es/table/InternalTable.js:288,304,310-329`：`mergedData = getFilterData(sortedData,…)`（树形数据只在这里按**顶层行**排序/过滤），`usePagination(mergedData.length,…)` 按顶层行数算 total/pageCount，`pageData = mergedData.slice((current-1)*pageSize,current*pageSize)` 只切顶层行；rc-table 再渲染 pageData 每一项，并按展开键递归收纳其 `children`。因此展开后的所有后代与该顶层行同页，收起只隐藏后代、不改变页数；分页条也只在顶层行数大于 pageSize 时出现。旧实现先把全部可见行扁平、再按 `cfg.pageSize` 切片，页数与页内容都不符合树形语义，所以此前明确标注组合不支持。
- `ant/table.go`：构造树形关系时并发计算 `expandRoot[i]`（沿 `expandParent` 找到所属顶层根）与 `rootCount`；`pageCount` 对 `TableExpandable` 使用 `rootCount` 计算，非树形保持 `len(rows)`。行区 `ui.Dynamic` 中：树形且分页时，先按已排序的 `order` 收集顶层根并取当前页 `roots[start:end]` 设为 `selectedRoot`，再按排序序输出 `rowVisible(idx) && selectedRoot[expandRoot[idx]]` 的原始行；非树形仍按原逻辑切 `view`。分页条显示条件同样按 `rootCount > pageSize`，否则仅在 `len(rows)>pageSize` 时显示。
- 页面页码仍用既有 `effPage()` 钳在 `[1,pageCount]` 且只读，不写回调用方 `TableCurrent`；展开/收起只影响 `rowVisible`，所以与页数解耦。排序与树形分组同时使用时，后代始终跟随所属顶层根整体进入该根所在的页；`TableVirtualHeightDIP` 也消费同一个已分组 `view`。`TablePageSize` / `TableExpandable` godoc 已更新为支持组合及其顶层行语义（无新公开 API，`api` 基线无需变更）。
- `samples/extrademo/demo.go::TableTreeDemo` 扩为 9 行、4 个顶层行（src/docs/assets/tests，各带子行），调用 `TableExpandable(...)+TablePageSize(2)` 并更新 Description；初始第1页显示 src/docs 与页码 1、2，演示后代的页归属。`extra-38-*` 四张静态基线已重拍，1556 张总数不变。

### 30.2 回归与证据

- 新增 `ant/uiux_data_test.go::TestTableExpandableWithPagination`：8 行只有 3 个顶层根（src=0、docs=4、assets=6），展开集 `{0,1,4,6}` 预置，`TablePageSize(2)`+`TableCurrent(page)`。第1页显示 src/main.go/util.go/ant.go（含孙级 util.go）与 docs/README.md，不显示 assets/logo.svg；分页只有页码1、2（无3）。`page.Set(2)` 后只显示 assets/logo.svg，src/docs 全隐藏。回到第1页 `expanded.Toggle(0)` 收起 src 后仅 src/docs/README.md，main.go/util.go/ant.go 隐藏且仍有第2页。`page.Set(99)` 钳到末页显示 assets/logo.svg，`page.Peek()` 仍为99未被控件写回。
- `go test ./ant -run 'Table|Pagination' -count=1` PASS（含既有 `TestTableExpandable`、各表尺寸/对齐/排序与分页回归）。全量门禁 `go test ./... -count=1`、`gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查见收尾记录；保持 1556 张逐示例基线与既有文档统计。

### 30.3 仍保留 / 边界

- `TableExpandable + TablePageSize` 已支持。Table 的排序递归层级仍沿用现有扁平行排序模型（非树形行序），本轮不扩展排序语义；Notification 列表容器 600ms delay200 高度过渡、Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 31. Round 22：QRCode errorLevel 与中心 icon（2026-12-25，goal round 22）

### 31.1 对照与实现

- antd 6.7.2 `es/qr-code/interface.d.ts` 暴露 `errorLevel?: 'L'|'M'|'Q'|'H'`、`icon?: string`、`iconSize?: number|{width,height}`；`es/qr-code/index.js` 默认 `errorLevel='M'`、`iconSize` 缺省时宽高各40，并把 `imageSettings={src:icon,x:undefined,y:undefined,height/width:iconSize??40,excavate:true}` 交给 `@rc-component/qrcode@~2.0.0`；`type` 仅决定 DOM 用 canvas 还是 SVG。`errorLevel==='L'` 配 icon 时 antd 自己会发开发告警（容错最低）。[rc-qrcode utils.js](https://unpkg.com/@rc-component/qrcode@2.0.0/es/utils.js) 的 `getImageSettings`：`numCells=模块数`、`scale=numCells/size`、`w=h=(iconSize)*scale`、`x=y=numCells/2-w/2`，`excavate` 时取 `floorX/floorY/ceilW/ceilH` 的整数模块矩形；[QRCodeCanvas.js](https://unpkg.com/@rc-component/qrcode@2.0.0/es/QRCodeCanvas.js) 在图标加载后把该矩形内 cells 置 false（`excavateModules`），再按 x/y/w/h 叠画图标。antd 的 margin 默认0（`includeMargin` 未传），所以模块网格从 0 铺满 size。
- `ant/qrcode.go` 新增兼容导出：
  - `type QRCodeErrorLevelKind int` 与四个常量：`QRCodeErrorMedium`（零值默认，15%）、`QRCodeErrorLow`（L，7%）、`QRCodeErrorQuartile`（Q，25%）、`QRCodeErrorHigh`（H，30%）；内部映射到 `qrcode.Medium/Low/High/Highest`（该内部编码器用 High 表示 Q、Highest 表示 H）。**`func QRCodeErrorLevel(level QRCodeErrorLevelKind) QRCodeOption`** 设置级别，未知枚举回落 M。级别纳入位图缓存键，避免同一内容的 L/M/Q/H 错复用旧码图。
  - **`func QRCodeIcon(img *ui.Bitmap) QRCodeOption`**（antd icon；MyGo 不做 URL 图片加载，直接收已解码位图；nil 清除）与 **`func QRCodeIconSizeDIP(dip float32) QRCodeOption`**（默认40 DIP；<=0 恢复默认；仅正方形，antd 的对象宽高暂未分设）。`qrIconLayers` 按上面的 rc 公式把模块坐标换算为 DIP：先叠一层按 `floor/ceil` 矩形、颜色取实际不透明底色的遮罩清掉旧码点（背景带透明度时按与白色面板合成后的颜色完全盖掉原模块），再按精确 x/y/w/h 叠 `ui.Image(icon)`；未传 icon 或 iconSize 时路径不变。
- 同时修复探针发现的 QR 既有超采样缺陷：内部 `QRCode.Bitmap()` 默认带 4 模块 quiet zone（`len=矩阵+8`），原 `qrEncode` 先 `len(Bitmap())` 再 `DisableBorder=true`，使 k 按带边框的模块数算（例：Q 级57而非实际49，k=6 而非7）。现在先关闭 border 再计数，矩阵真正铺满160px（原暗码 bbox 11..148，现 0..159）；同例顶行左 finder 黑 run 从20px 变为与 `round(7×160/49)=23` 一致的23px。`qrBitmap` 返回 `(bmp, modules)` 并把实际模块数供 icon 几何使用；缓存条目改为 `{bmp,modules}`。
- `samples/extrademo/demo.go::QRCodeOptionsDemo` 追加「纠错 H」与「图标 24 · 纠错 Q」两张卡（后者 `QRCodeIconSizeDIP(24)`+纯色16×16 `ui.Bitmap` 图标），Description 同步；`QRCodeLongDemo`/走马灯二维码因超采样修正也随之更清晰。`api/ant.txt` 已重生（3个 option + 类型/4常量，均纯新增）。

### 31.2 回归与证据

- 新增 `ant/uiux_qrcode_options_test.go::TestUIUXQRCodeErrorLevel`：同一长 URL、160px borderless 时内部实际矩阵 L/M/Q/H=37/41/49/53 模块；顶行 finder run 分别30/27/23/21px，均与 `round(7×160/模块数)` 一致；连续四级位图两两不同（验证缓存键含级别）；默认、显式 Medium、未知枚举99与首次 Medium 四张逐字节一致。
- `TestUIUXQRCodeIcon`：16×16橙色图标默认40px渲染为橙色 bbox `(60,60)-(100,100)`、1600像素、中心(80,80)；同内容 Medium 实际25模块、mod=6.40px，icon 6.25模块、x=y9.375，excavation=floor9..ceil7×7模块（像素约57.6..102.4）。逐像素扫描该矩形内图标外的窄白环：无图标原图中被码点占据的暗像素在带 icon 图中全部变回底色白；未挖空 finder 中心仍暗。`QRCodeIconSizeDIP(64)` 橙色块为 `(48,48)-(112,112)` 仍居中；`QRCodeIcon(nil)` 与只传 iconSize 与原图逐字节一致。
- `go test ./ant -run 'QRCode|Extra' -count=1` PASS；`go test ./ant -count=1` 见收尾记录。`extra-08`（走马灯与二维码）、`extra-18`（长文本二维码）、`extra-43`（二维码状态与配色）三个示例×四主题共12张静态基线预期更新，总数仍1556；已目检 light extra08/extra43、dark extra18/extra43 的码点清晰度与图标居中。
- 收尾 `gofmt`/`go vet`/`internal/check`/`golangci-lint`/API 检查/全量 `go test ./... -count=1` 见提交前日志。

### 31.3 仍保留 / 边界

- QRCode `icon`/`errorLevel` 已补齐并关闭相应 P2 项；`type`（canvas/svg DOM 选择）因 MyGo 单一离屏位图渲染不提供一个无行为差异的伪选项；`iconSize` 暂不支持 antd 宽高对象（非正方形），icon 参数由 URL 改为 `*ui.Bitmap`。Notification 列表容器 600ms delay200 高度过渡、Progress 渐变/数组色、`format` 第二参、完整 `size` 档/Circle steps、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 32. Round 23：ProgressFormatWithSuccess 双参 format（2026-12-25，goal round 23）

### 32.1 对照与实现

- antd 6.7.2 `es/progress/progress.js:97-117`：`successPercent=getSuccessPercent(props)`，`textFormatter=format || (number => number + "%")`，统一调用 `textFormatter(validProgress(percent), validProgress(successPercent))`；`progressInfo` 在全局 `Text` 分支消费，线形/Steps/Circle 都经过它；`format` 存在时一定走文字（success/error 亦不换钩/叉徽标）。`validProgress(undefined)` 返回0，因此未传 `success` 时第二参为0；Steps 虽不画 success 段，format 的第二参仍会收到 success 值。`progress.d.ts:55` 的 format 类型是 `(percent?: number, successPercent?: number)=>ReactNode`；本库既有 `ProgressFormat(func(int)string)` 为兼容 Go 无法重载而保留单参简化，并用文档明示。
- `ant/feedback.go` 新增兼容导出 **`func ProgressFormatWithSuccess(fn func(percent, successPercent int) string) ProgressOption`**：与 `ProgressFormat` 共用同一个 antd `format` 槽（`format2` 字段）；后调用者覆盖前者，传 nil 恢复默认 `"%d%%"`。`percent` 保留既有整数约定：当前值钳制0–100并四舍五入；`successPercent` 同样把 `ProgressSuccess` 值钳制/取整（未传 ProgressSuccess 时为0）——这是对 antd JS 保留小数传参的已有 Go 简化口径，不声称浮点原值。`progressText` 在 `format2` 存在时先处理双参；`progressHasFormat` 统一线形 `progressLineIndicator` 与 `progressCircleIndicator` 的“自定义模板强制文字分支”条件，线形/outer/inner/Steps/Circle、ProgressValue 动态刷新均生效。
- `samples/feedback/demo.go::ProgressDemo` 在 `ProgressSuccess(30)` 行之后追加 `ProgressFormatWithSuccess("%d%% · 成功 %d%%")` 示例行；Description 同步提及单参/双参两种模板，`feedback-04-*` 四张基线更新（总数1556不变）。`api/ant.txt` 已重生（仅新增该 option）。

### 32.2 回归与证据

- 新增 `ant/uiux_progress_format_success_test.go::TestUIUXProgressFormatWithSuccess`：`Progress(68.4, ProgressSuccess(30.6),…)` 的回调收到 `(68,31)` 并显示 `68|31`；未传 success 的 `Progress(45)` 收到 `(45,0)` 并显示 `p45 s0`；`Steps + ProgressSuccess(20)` 的 format 第二参收到20并显示 `steps 60/20`；`ProgressValue` 从68.4改为70.6后同帧回调/文字更新为 `(71,31)` / `71|31`，证明第一参跟随目标值且第二参保持。
- 同测试验证 Circle100%（自动 success）双参模板显示 `完成 100 / 30`（回调 `(100,30)`，未退回钩图标）；线形 explicit error 显示 `ERR 50-0`；`ProgressFormatWithSuccess` 后接 `ProgressFormat` 时仅显示“单参覆盖”，反向顺序仅显示“双参覆盖”（旧文案不残留）；`ProgressFormatWithSuccess(nil)` 恢复默认 `50%`。
- 既有 Progress 颜色/动画/Steps/成功段/Circle 全部回归通过；`feedback-04-*` 四张基线已目检：亮色标准/暗色紧凑新增行显示“60% · 成功 30%”，成功段仍绿且无溢出。`api/ant.txt` 新增导出且示例真实调用通过覆盖守卫；收尾全量门禁见提交前日志。

### 32.3 仍保留 / 边界

- `format` 第二参已补齐（整数简化口径），仍未移植 Progress 渐变/数组 strokeColor、完整 `size` 档与 Circle steps；Notification 列表容器 600ms delay200 高度过渡、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 33. Round 24：ProgressCircle 分段圆环 steps 与 gap（2026-12-25，goal round 24）

### 33.1 对照与实现

- antd 6.7.2 `es/progress/Circle.js:30,35,80-90` 把 `steps` 原样交给 rc-progress；有 `steps` 时传 `percent: percentArray[1]`、`strokeColor: strokeColor[1]`（`percentArray = [success, percent-success]`，所以 `ProgressSuccess` 组合按“当前值−成功值”的剩余百分比分段，不画成功弧、不用成功色）。此前本库 `ProgressSteps` 只作用于线形，Circle 会静默忽略；本轮复用既有 `ProgressSteps(n)` 让 Circle 消费它（不新增构造函数重载），线形仍每段14×8、间隔2。
- rc-progress 1.1.0 [Circle/index.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/index.js) `getStepStokeList`：`current=round(stepCount × percentList[0]/100)`，前 `current` 段取点亮色、其余取 `railColor`；`stepPtg=100/n`、累计旋转 `stackPtg=i×stepPtg`；每段用 [Circle/util.js](https://unpkg.com/@rc-component/progress@1.1.0/es/Circle/util.js) `getCircleStyle(..., 'butt', strokeWidth, stepGap)`，`strokeDashoffset=(100-stepPtg)/100×P+gap`，即从 `i×360/n` 起画、段尾扣 gap；`steps>0` 时 `!stepCount` 分支不画整圈 rail。`steps` 为 number 时默认 gap=2 个100-viewBox单位，`object` 时取 `{count,gap}`。
- `ant/feedback.go`：`progressConfig` 增加 `stepsGapDIP/stepsGapSet`，新增兼容导出 **`ProgressStepsGapDIP(dip float32) ProgressOption`**（按仓库 `*Gap` 单位公约使用 DIP 后缀而不是 viewBox 原值；负数→0；只影响 Circle `ProgressSteps(n>0)`）。Circle Draw 按 rc 几何画 n 段等角弧、`ui.ButtCap`、不画整圈底轨；默认段尾 gap 随圆直径按 antd `gap=2` 折算（120px 圆为 2.4 DIP），显式 GapDIP 固定 DIP；`span=1/n−gap/(2πradius)`。取整用 `math.Round` 并钳回 `0..n`，与 JS `Math.round` 的 .5 向上一致。`n≤0` 仍是连续圆环，线形 Steps / 未启用 steps 的 Circle 忽略该 gap。
- 动态：`ProgressValue` 绑定后弧的位置/角度固定，每段各建 `AnimatedColor` 按 antd `.circle-path` 的 300ms ease 在 rail 与 `progressLineColor`（主色/显式 ProgressStrokeColor/状态色）间过渡，并接入统一 `ui.Effect` 重绘；连续圆环的弧长+颜色动画保持。静态调用不建动画。
- **默认 rail 的有意偏差**：antd `Circle.js:35,87` 在未传 `railColor`/`trailColor` 时把 `railColor: undefined` 传给 rc（覆盖 rc 默认 `#D9D9D9`）；rc step 在 jsx 上给未亮段 `stroke: undefined`，而 step 路径共用 `.ant-progress-circle-path { stroke: defaultColor }`，默认未传 strokeColor 时亮段 `null` 也回退该 CSS 色，源码上可能整环同色。本库未复刻这个可疑回退：默认未亮段用 `internal.FillSecondary(t)`（colorFillSecondary）保证分段可读，显式 `ProgressRailColor` 严格生效；不声称默认轨道逐像素等价。
- `ProgressSteps` godoc 已同步覆盖线形与 Circle，新增 `ProgressStepsGapDIP` godoc；`api/ant.txt` 重生（新 option）。未触碰 Circle 既有 120px 默认几何、线形 Steps 或连续/成功弧分支。

### 33.2 示例与回归

- `samples/feedback/demo.go::ProgressDemo` 的进度行新增第三个动态圆环 `ProgressCircle(0, ProgressValue(value), ProgressSteps(8), ProgressStepsGapDIP(4))`（与滑块联动 300ms 逐段点亮），Description 同步；`feedback-04-*` 四张基线更新，1556 张基线总数不变。目检亮色标准/暗色紧凑：8段分隔清晰、68% 显示 5 段亮、无溢出。
- 新增 `ant/uiux_progress_circle_steps_test.go`：
  - `TestUIUXProgressCircleSteps`：120px 圆 steps4/50% 的 45°/135° 为主色、225°/315° 为显式 rail，段起点与 88.8°/178.8°/268.8°/358.8° 段尾 gap 露背景（butt 端帽），无连续底轨；12→0、13→1、62→2、62.5→3、87.5→4 的取整边界；默认 rail 为 FillSecondary、点亮段为 Accent，无 success 色。
  - `TestUIUXProgressCircleStepsGap`：默认与 `GapDIP(2.4)` 逐字节一致；gap 0/2.4/6 DIP 的红+蓝着色像素 1868/1772/1728 依次减少；负值=0；GapDIP(6) 的 gap 中点露背景；线形 Steps 与连续 Circle 忽略 gap（截图逐字节相等）。
  - `TestUIUXProgressCircleStepsDynamic`：ProgressValue 12→75 后 80ms 前三段处于 rail→active 中间色、第四段仍 rail；380ms 后三段 active；随后回 12，80ms 反向中间色、再稳定全部 rail。
  - `TestUIUXProgressCircleStepsSuccess`：60%+ProgressSuccess30%+steps4 仅第0段 Accent、其余 rail、整图无 Success 绿；20%+ProgressSuccess30% 全 rail、无 Accent/Success 弧。
- 既有 Progress 宽度/颜色/Steps/Circle/Active/成功弧/双参 format 全部回归通过；收尾全量门禁见提交前日志。

### 33.3 仍保留 / 边界

- Circle steps 已关闭旧缺口。仍未移植 Progress 渐变/数组 strokeColor、完整 `size` 档（含 Circle 默认线宽 antd 折算约 7.2px 与本库 6px 的差异）；`ProgressSteps` 的 count 仍是 int（antd `{count,gap}` 的 gap 由 `ProgressStepsGapDIP` 表达）；渐变×Circle steps 因 rc 1.1.0 缺 gradient defs 不作承诺。
- TableExpandable 递归排序随后已在 Round 25 关闭；Notification 16px 悬停桥/列表级暂停与容器 600ms delay200 高度过渡、Pagination small 尺寸、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 34. Round 25：TableExpandable 树形递归排序（2026-12-25，goal round 25）

### 34.1 对照与实现

- antd 6.7.2 `es/table/hooks/useSorter.js:238-279` 的 `getSortData`：先对当前层数组按活动 sorter 稳定排序，随后 `.map(record => children ? getSortData(children,…) : record)` 对每个父节点的直接 children 独立递归排序；渲染是父→完整子树→下一兄弟的深度优先前序。父子不互相比较：即使父键为 `""`，父仍永远在自己的子之前；同层同值保持原始顺序（JS 稳定排序）；没有 children 的记录不受影响。`InternalTable.js:268-329` 先排序后按顶层 `mergedData` 分页，一页包含该页根及全部可见后代，页数仍按顶层行计。
- 旧实现 `sortIndexes` 对整张扁平表排序：排序只改 `ord`，但子/孙会按自身键值跨根穿插、甚至排到父之前。例：`根A("")→[根A子]`、`根B("")→[根B子]` 全展开，旧升序 `0,2,3,1` 会把根A子挤到根B子树之后；降序则子出现在父前并被 `TablePageSize(1)` 页内选中，破坏层级。
- `ant/table.go` 新增私有 `tableSortLess`：从原 `sortIndexes` 抽出“列存在检查 + Column.Comparator / 数字优先 / 字符串 + 降序翻转”比较规则，平面与树形共用防漂移；`sortIndexes` 行为不变。新增私有 `sortTreeIndexes(columns, rows, sortOrder, parent)`：无有效排序（未排/列不存在/取消）返回 `[0..n)` 原序；有效排序时用现有 `expandParent` 邻接生成 roots 与 `kids`（按原行号扫描，初始即稳定），对 roots 与每组兄弟各用 `sort.SliceStable`，再 DFS 输出父→子树前序。visited 防环，异常未访问行按原序补回，保证每行恰好一次。
- `order` memo 从树元数据之前挪到之后，按 `cfg.expand != nil` 选择 `sortTreeIndexes(..., expandParent)` 或原 `sortIndexes`。不改变任何行下标身份：`expanded`、选择集、`expandRoot/Depth`、`TableRender` 回调仍用原始行号；排好根序后现有树形分页 `roots[start:end]` 自动得到排序后根页与完整子树。排序不改页数、不重置当前页、不按展开态过滤。
- `TableExpandable` / `Table` godoc 同步声明树形递归排序语义。无新增/改动导出 API，`api/ant.txt` 不需重生。当前 Table 仍只有单一 `ui.SortOrder`；antd 多列 sorter 优先级、controlled/defaultSortOrder、过滤后排序等不在此任务范围；异常环用上述兜底而非算法承诺。

### 34.2 示例与回归

- `samples/extrademo/demo.go::TableTreeDemo` 的名称列改为 `Sortable: true`，Description 说明点击表头体验每层递归排序/子树前序/随根分页；`extra-38-*` 四张基线更新（1556不变）。目检亮色标准：树表表头出现 antd 实心 caret，其余展开/分页布局不变。
- 新增 `ant/uiux_table_tree_sort_test.go`：
  - `TestUIUXTableExpandableRecursiveSort`：10行、3层、4根森林全展开。升序 `assets,logo.svg,docs,README.md,src,ant.go,main.go,util.go,tests,smoke_test.go`（src 子树内 ant.go 先于 main.go，util.go 紧随其父 main.go）；降序 `tests,smoke_test.go,src,main.go,util.go,ant.go,docs,README.md,assets,logo.svg`；第三次点击取消恢复原始前序。
  - `TestUIUXTableExpandableRecursiveSortStable`：根键 `2,2,3` 升/降序都保持 rootB 在 rootA 前（稳定），子键同为1保持 childA1→childA2；显式空 `[]int{}` 与 nil children 均作叶子不丢行；取消恢复原序。
  - `TestUIUXTableExpandableRecursiveSortPagination`：升序第1页 assets/docs 子树、第2页 src/tests 全部后代；第2页切降序后为 docs/assets 子树，第三次取消恢复 assets/tests；排序切换保持 `page=2`，页数仍按4根/每页2=2页。
  - 既有平面排序、比较器/数字排序、TableExpandable 展开/收起、TableExpandable+TablePageSize、sorter aria/第三次点击等 Table 测试全部回归通过；全量门禁见提交前日志。

### 34.3 仍保留 / 边界

- TableExpandable 递归排序已关闭；多列 sorter 优先级与 antd 完整排序状态控制仍未移植。Progress 渐变/数组色与完整 size；Notification 16px 悬停桥/列表级暂停与 600ms 容器高度；Pagination small；ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在。整体 goal 保持 active（目标已包含 ant-mobile，另有并行只读审查供后续轮次选点）。

## 35. Round 27：Input / NumberInput 焦点边框与步进按钮过渡（2026-12-25，goal round 27）

### 35.1 对照与实现

- antd 6.7.2 `es/input/style/index.js:56` 是 `transition: all ${token.motionDurationMid}`，未写 timing-function，所以 `motionDurationMid=0.2s` 配的是 **CSS 默认 ease** `cubic-bezier(.25,.1,.25,1)`，不是 `motionEaseInOut`。`input/style/variants.js:25-39` 的 hover 改 borderColor；`:focus/:focus-within` 同时改 borderColor、boxShadow（activeShadow = 2px 10%）与 backgroundColor。`input-number/style/index.js:46-48` 继承该基本样式，其 action 与内层 input 另声明 `all .2s linear`（`:154` / `:123`）。
- 此前 `ant/input.go:106` 的共享 `inputFrame` 用 `internal.MotionMid()`（antd motionEaseInOut），与真实 CSS ease 的中间帧不同；NumberInput 的自建 `frameAttrs` 更完全没有 `ui.Animate`，点击聚焦后的 1px 状态色边和外侧 2px 10% 光环在下一帧硬切，步进按钮 hover/到达边界禁用颜色也硬切。
- `ant/input.go`：`inputFrame` 的 Transition 改为 `ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`（Colors+Shadow，TextInput/TextArea 等共用）；NumberInput 的 `frameAttrs` 加同款 200ms CSS ease 的 Colors+Shadow Transition；步进按钮 battrs 加 200ms `ui.Linear` + Colors（与 antd action 的 `.2s linear` 一致）。静态外观、尺寸、现有 hover/pressed 配色与步骤逻辑不变，无新导出 API。
- 边界：本轮只对齐既有状态变化的时长/缓动；步进按钮保持此前“常显、hover 用 SurfaceHover 背景+Text 色”的发现性简化，未改 antd 默认 hover 的高度 50%→60% 几何或 hover 仅变主色文字/active 用 colorFillAlter（这些是状态配色/布局差，留待后续控件级审查；其中 active 背景已由 Round 74（§82）补齐）。`MotionMid()` 仍是 antd motionEaseInOut 的共用 helper，其它控件按其各自 antd 源使用，不能全局替换成 CSS ease。Round 107（§115）已补齐步进按钮初始/hover/disabled 配色；常显仍保留；hover 高度 50%→60% 几何已由 Round 108（§116）补齐。

### 35.2 测试与证据

- 新增 `ant/uiux_input_focus_motion_test.go`：
  - `TestUIUXInputFocusMotionCSSEase`（TextInput / NumberInput 子测试）：初始边框 R=217，聚焦后 `Tester.Focus` 自带一帧 + 5 帧（共 96ms）R=65，稳定 R=22；归一进度 `.779` 对齐 `internal.EaseCSS(.48)=.782`（±.035）；旧的 EaseAntdInOut(.48)=.462 或 NumberInput 硬切到 1 都会被拒。96ms 外层光环（y=22）R 从 255→237→231 为中间态。192ms 仍 `Animating()`，208ms 后停止（200ms 上限）。
  - `TestUIUXNumberInputHoverMotionCSSEase`：指针移入外框后 96ms 边框 R=97，hover 终态 R=64，进度 `.784` 对齐 CSS ease；移出后经中间色回落且稳定像素等于初始。
  - `TestUIUXNumberInputStepMotionLinear`：步进按钮 hover 96ms 背景 R=255→250→245，进度 `.500` 对齐 linear 的 `.48`（±.06；CSS ease 会到 .78，硬切会到1）；仅 hover 不改数值。
- 既有 Input/Select/Form 回归通过；静态截图基线应不变（过渡仅影响中间帧，无 golden/API 基线改动）；收尾全量门禁见提交前日志。

### 35.3 仍保留 / 边界

- 本轮已关闭“NumberInput 焦点框无过渡 / inputFrame 用错曲线”缺口。步进按钮常显与 hover 配色/高度几何仍按既有简化（active 背景已由 Round 74（§82）补齐），未冒充逐状态像素对齐；Progress 渐变/数组色与完整 size、Notification 16px 悬停桥/列表级暂停/600ms 容器高度、Pagination small、Menu 300ms 颜色过渡、Alert 高度退场、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。Round 107（§115）已补齐步进按钮配色（初始/hover/disabled）；常显仍保留；高度 50%→60% 几何已由 Round 108（§116）补齐。

## 36. Round 28：Menu / Sidebar / Dropdown 的 300ms 颜色过渡（2026-12-26，goal round 28；Dropdown 条目 200ms 更正见 §100）

### 36.1 对照与实现

- antd 6.7.2 `es/menu/style/index.js:23-38,194-195`：`menu-item` / `submenu-title` 的 `border-color`、`background-color` 及图标/标题 `color` 为 `motionDurationSlow=300ms`，这些声明未写 timing-function，即 **CSS 默认 ease**（`padding` 才另用 `motionEaseInOut`，本库不做该项几何动画）。`menu/style/theme.js:82-98` 给未选中项的 hover/active 背景（itemHoverBg / itemActiveBg），危险项另有状态色；Dropdown 直接复用 Menu 样式（`dropdown/dropdown.js:19,164-176`），Breadcrumb.Item.Menu 与 Transfer 表头菜单也复用本库同一个 `dropdownMenu`。
- 此前 `sidebarItem`（`ant/sidebar.go:209-225`）只有 `s.Hover` / `s.When(chosen)` / `s.Pressed`，`SidebarSection` 可折叠标题（`:326-342`）只有 `s.Hover`，`dropdownMenu` 的普通/危险项行（`ant/nav.go:377-410`）也只有状态样式；切换选中项、hover、按下时颜色都下一帧硬切。选中/悬停的静态配色早已按 antd，无本次修改。
- `ant/nav.go` 新增包内 `menuColorMotion = ui.Animation{Duration:300ms,Ease:internal.EaseCSS}`；给侧栏项、可折叠分区标题、Dropdown/Breadcrumb/Transfer 菜单行统一挂 `ui.Animate(&ui.Transition{Animation: menuColorMotion, Colors:true})`。`Colors` 同时覆盖背景、边框与继承文字/图标色，State（Hover/Pressed/When(chosen)/Disabled）变化会自动过渡；静态终态、尺寸、API 均不变。
- 边界：只补齐颜色/背景过渡；antd Menu 还有 padding（300ms+.1s EaseInOut）、图标 margin/font-size 等几何过渡，以及 SubMenu inline 展开的高度动画，本轮未扩。Sidebar 的键盘焦点/选中语义和既有 geometry 保持不变。

### 36.2 测试与证据

- 新增 `ant/uiux_menu_motion_test.go`：
  - `TestUIUXSidebarMenuColorMotion`：初始 inbox 选中/已发送未选中的背景 R 通道分别为 230/255；点击「已发送」后 96ms（t=.32），新旧两项的归一进度均 `.560`，对齐 `internal.EaseCSS(.32)=.552`（±.05）；第18帧288ms仍 `Animating()`，第19帧304ms停；终态两项背景互换。旧选中项文字 `minG=119→70→31`，证明继承文字色也平滑过渡而非仅背景。
  - `TestUIUXSidebarSectionHoverMotion`：可折叠标题 hover 后 96ms 有中间背景色，288ms 仍动画、304ms 停。
  - `TestUIUXDropdownMenuColorMotion`：普通项 96ms R 进度 `.600`（白→245，10级色差量化误差，±.09）、危险项 G 进度 `.551`（255→157→77，±.04）对齐 CSS ease；按下态 G 进度 `.565`（77→64→54，±.09）也对齐 300ms ease。浮层打开用既有 `uiuxSelSettle` 先稳定，hover/pressed 单独计帧。
- 既有 `Sidebar|Dropdown|Breadcrumb|Transfer` 测试与整个 `go test ./ant -count=1` 通过；仅中途帧变化，静态 golden / API 基线不变（收尾全量门禁见提交前日志）。

### 36.3 仍保留 / 边界

- Menu 颜色过渡已关闭；Menu 几何过渡（padding、icon margin/font-size）、SubMenu 展开高度动画仍未做。Pagination small、Alert 高度退场、Progress 渐变/数组色与完整 size、Notification 16px 悬停桥/列表级暂停/600ms 容器高度、ant-mobile Picker/PickerView loading 与 Popup closeOnSwipe、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 37. Round 29：Pagination size 三档与紧凑 Small 输入框描边（2026-12-26，goal round 29）

### 37.1 先纠错：Alert 高度退场不是缺口

- 开始本轮前计划从 Alert 关闭切入，依据是旧实现注释只提透明度。临时逐帧探针（已删除，日志在 ignored `.audit/`）推翻了这个推断：480×300 的测试视图里，关闭第一条 Alert 后下一条的 Y 是 77.5 → 77.1（第1帧）→ 58.2（第9帧）→ 41.3（第18帧，仍 Animating）→ 41.0（第19帧停止），并在后续帧稳定。MyGo `ui.Transition.props()` 末尾始终把 `propCollapse` 计入动画属性，`style.Collapse` 的 godoc 也明确“在 Column 里收起高度并裁剪内容，在 Enter/Exit 中推动兄弟”。所以 `Alert` 现有的 `Exit(Collapse(true), Opacity(0))` **已经在做约 300ms 的高度+透明度退场**，无需重做。
- 对照 antd 6.7.2 `es/alert/Alert.js:201-220` 与 `style/index.js`，真正的剩余差异是关闭时同时把 padding-top / padding-bottom、margin-bottom、max-height 一起收束。MyGo `Transition` 没有内边距/外边距过渡属性，改这项需要另造内容收缩容器，收益与风险不匹配，本轮不冒险改 Alert。**§35.3、§36.3 与 Round 27/28 handoff 中“Alert 高度退场未做”的待办均为误记，以本节为准。**

### 37.2 antd 6.7.2 对照与实现

- antd `es/pagination/style/index.js:464-474` 用 CSS 变量 `item-size-actual` / `item-spacing-actual` 随 `size` 切换：默认 `itemSize=controlHeight=32`、`item-spacing=marginXS=8`；`small` 用 `itemSizeSM=controlHeightSM=24`、`item-spacing=marginXXS=4`；`large` 用 `itemSizeLG=controlHeightLG=40`、`item-spacing=marginSM=12`。`genPaginationSmallStyle`（:80-94）把 options 的 `marginInlineStart` 从 `margin=16` 改为 `marginXXS/2=2`，并给小档快跳输入框套 `genInputSmallStyle`、宽改为 `controlHeightLG*1.1=44`（高随 Input 24）；`genPaginationLargeStyle`（:96-108）给大档快跳输入框套 `genInputLargeStyle`（高40、宽仍50）。默认快跳框宽 `controlHeightLG*1.25=50`、高32。`Pagination.js:132` 把同一个 `mergedSize` 传给 SizeChanger Select，`SizeContext.d.ts` 的 SizeType 接受 small/middle/large。
- 旧 `Pagination` 把页码项 32×32、项间距8、快跳框50×32、options 左外边距16、每页条数 Select 中档全部写死，没有尺寸选项。本轮在 `ant/pagination.go` 新增 `PaginationSize(s SizeKind) PaginationOption`（`Small`/`Middle`/`Large`，零值即 Middle；非法值归一化为 Middle），用 `t.Space(...)` 表达三套数值：

  | 档位 | 页码 / 箭头 / 省略号 | 项间距 | options MarginStart | 快跳输入框 宽×高 | 每页条数 Select 高 |
  | --- | --- | --- | --- | --- | --- |
  | Small | 24×24 | 4 | 2 | 44×24 | 24 |
  | Middle（默认） | 32×32 | 8 | 16 | 50×32 | 32 |
  | Large | 40×40 | 12 | 16 | 50×40 | 40 |

- 根 Row 的 Gap、页码项 Height/MinWidth（含 padding 仍为6px）、上下箭头宽高、`pagerEllipsis` 的宽/最小宽/高、快跳外框宽、`TextInput Size`、每页条数 Select `Size` 及其两个 options 块的 MarginStart 全部按档取值。圆形/字号沿用原值（antd 这三档只改 item size/spacing 与 Input 尺寸；item padding、圆角和14px 字号不随档变）。`pagerEllipsis` 新增 `itemSize float32` 形参，`ant/table.go` 的调用固定传 `t.Space(8)`，Table footer 的32×32行为不变。紧凑密度的 `t.Space` 单位为3，按比例得到 Small 18/3/1.5/33×18 等，与既有密度机制一致。
- **顺带修复既有紧凑 Small `TextInput` 描边缺口**：新增的 Pagination Small + QuickJumper 在紧凑密度截图里快跳框只剩左右括号。根因不在 Pagination：外框高18、内容区16，而 `TextInput` 内层用 `Height(Fill)` 时 MyGo 仍按约17.2px 的自然单行行高绘制不透明底色，上下盖住1px描边（标准档内容区足够高，所以以前没暴露）。`ant/input.go` 现在仅当 `ContentHeight < FontSize*1.5` 时把内层显式设为 `Height(ControlHeight−2)`，与 NumberInput 的内容高规则一致；标准三档、紧凑 Middle/Large 不触发，既有可访问框矩形与视觉不变。这样紧凑 Small 的完整四边描边恢复，其他密度/尺寸不受影响。
- 新增导出 `PaginationSize` 已写入 `api/ant.txt`（该二进制基线也包含配置里的私有 `sizeKind` 字段）；`go vet` 与 apidiff 通过。没有改 Table footer、没有加 TableSize↔Pagination 的联动。

### 37.3 测试、示例与证据

- 新增 `ant/uiux_pagination_size_test.go`：
  - `TestUIUXPaginationSizeGeometry`（Small / Middle / Large）：42条、每页5条得到9页窗口，9 个页码/箭头/省略号按钮每个都严格等于档位宽高；相邻页码项间距4/8/12；SizeChanger Select 高24/32/40；由 Select、快跳文案的 X 反推 options MarginStart 分别2/16/16；像素扫空输入框中央的外框，实测44×24 / 50×32 / 50×40；三档键盘输入2回车都能跳页。
  - `TestUIUXPaginationSizeNormalization`：不传、显式 Middle、非法值99的画面逐像素相同；Small 与它们不同，证明零值归一化未吞掉小档。
  - `TestUIUXPaginationCompactSmallGeometry`：紧凑 Small 页码高18、箭头宽18、数字页宽≥18；项间距3、两个 options MarginStart 1.5、Select 高18；快跳外框33×18（修复前高度像素扫描找不到上下描边，只见左右括号）。
- `ant/uiux_textinput_test.go` 增 `TestUIUXTextInputFrameAllDensities`：标准 Small/Middle/Large 与紧凑 Small/Middle/Large 共6组，在框顶/底的三处横向采样都要求有描边像素，守住本次紧凑 Small 外框回归。
- `samples/nav/demo.go::PaginationOptionsDemo` 追加 Small（28页，含快跳）与 Large（4页，含快跳）两条，Description 同步；`nav-06-{light,dark}-{standard,compact}.png` 四张 golden 更新，基线仍为1556张。放大目检亮/暗紧凑：快跳框四边闭合，大档页码40px，小档页码24px，无文字/边框溢出。TextInput 修复还使使用小号输入框/搜索框/提及的 `input-04`（尺寸与状态）、`input-14`（输入尺寸）、`input-31`（搜索框尺寸）、`input-60`（提及三档尺寸）的 light/dark compact 共8张基线更新；逐像素 diff 仅落在18px高输入框的上/下1px描边带，标准8张重拍与基线哈希一致，累计本轮12张 golden、总数不变。
- 既有 Pagination/Input/Form 测试与 `go test ./ant -count=1` 通过；静态门禁与全量 `go test ./... -count=1` 见本轮提交前日志。

### 37.4 仍保留 / 边界

- Pagination 已补齐 small/large；尚未做 antd 的 responsive 自动降 small、simple 模式、showQuickJumper 的 goButton 对象、自定义 pageSizeOptions/受控 sizeChanger、Table footer 的尺寸选项。尺寸切档是构造期 Option，不是运行期信号。
- Alert 的高度+透明度退场已存在（§37.1 纠误）；精确的 padding-top/bottom、margin-bottom、max-height 同步收束仍缺。Menu 几何过渡（padding、icon margin/font-size、SubMenu展开高度）、Progress 渐变/数组色/完整 size、Notification 16px 悬停桥与列表级暂停（已由 §38 关闭）/600ms 容器高度、ant-mobile Picker loading/Popup closeOnSwipe、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 38. Round 30：Notification 16px 悬停桥与 stack 列表级暂停（2026-12-26，goal round 30）

### 38.1 对照与缺口

- antd 6.7.2 `es/notification/style/notification.js:62-68` 给 `.ant-notification-notice` 加了透明 `::after`：`position:absolute; insetInline:0; top:-margin; height:margin`。标准主题 `margin=16px`，它把每张卡上方 16px 空隙也变成悬停命中区，使指针从卡片滑入与上一张之间的间隔、或滑出上沿时悬停不中断。此前本库卡片 `OnHover` 只覆盖卡片自身；指针进空隙就离开通知，计时恢复、堆叠列表立即收拢。紧凑密度夹在同一条「主题单位间距」上（3 单位=12px）。
- `@rc-component/notification@2.1.1` `es/NotificationList/index.js`（Content 的 `onMouseEnter/onMouseLeave`→`listHovering`，`NotificationListItem` 传 `hovering: stackEnabled && listHovering`、`pauseOnHover: config.pauseOnHover ?? pauseOnHover`）与 `es/Notification.js`（仅 `pauseOnHover=true` 时受 `forcedHovering`/本卡 `hovering` 控制，`onPause`/`onResume` 冻结/续跑剩余时长）：**默认 stack 开启时，悬停列表中任一通知是列表级状态，会暂停全部启用 pauseOnHover 的计时器**；某卡自己的 `pauseOnHover=false` 仍照常计时。`NotificationStack(false)` 时 `forcedHovering` 为 false，只有指针所在卡自己的计时器暂停。此前本库的 `timer.hover(in)` 只作用于被悬停的那一张，其它卡的定时器会继续到点关闭；`pauseOnHover=false` 与 `stack=false` 的静态语义已正确，但缺这层列表协调。
- 未做：`notification/style/index.js:54-66` 的列表内容容器高度 `height 600ms ease-in-out 200ms`（仅 decrease）以及 pointer over Content 整块区域的 hover 状态仍是后续项。本轮不把它伪装为已对齐。

### 38.2 实现

- `ant/feedback_more.go` 的卡片 `Children` 开头加一枚透明绝对定位子节点：`Position(Absolute)`、`Left(0)`、`Right(0)`、`Top(-t.Space(4))`、`Height(t.Space(4))`，并挂空 `OnHover(func(bool){})` 使其接收指针。它作为卡片子节点继承同一 clip/transform/scale，折叠时随卡片裁切，展开时覆盖上方间距；从卡片移入桥时祖先悬停链仍含卡片，不会先发 `OnHover(false)` 再 true。标准档卡片 top=24、桥覆盖 y∈[8,24)，紧凑按 `t.Space` 等比例缩为 12。
- `notifEntry` 增加当前 `timer` 与 `pauseOnHover`；`notifRegistry` 增加 context 引用、`listHover` 与 `hoverSync`。`setHover` 更新条目后调用 `refreshListHover`：`active := stack && 任一打开卡片 hover`，false→true 时立即暂停所有 **打开且 pauseOnHover=true** 的条目计时器；true→false 经 `Context.Post` 延迟一拍确认，若仍无悬停才恢复这些计时器。延迟续跑避免 MyGo `moveHover` 先发旧祖先 false、再发新祖先 true 时在卡片间移动造成瞬时 resume；这对应 rc 列表容器连续的 `listHovering` 状态。`stack=false` 保持原语义：`setHover` 只暂停/续跑本条目的 timer。
- `setTimer` 登记每次构建/重建的 timer（即使 timer 为 nil 也登记以清除旧引用），并按 `fresh` 与 `listHover` 处理新打开通知：列表已悬停时，新条的首次计时器立即暂停（对应 `forcedHovering` effect）。既有条目重建或 Action 点击后重开不会因为悬停残留而被强制暂停——`useNoticeTimer` 的悬停 effect 依赖未变，刚 reset 的新 walking 会继续走；这保留了既有 `TestNotificationActionReopenRestartsDuration` 的语义。`release` 清空 `listHover/hoverSync`。无导出 API 变化，`api/ant.txt` 不变。
- `NotificationDuration` / `NotificationPauseOnHover` godoc 同步说明默认 stack 的列表级暂停和 stack=false 的局部暂停语义。

### 38.3 测试与证据

- 新增 `ant/uiux_notification_hover_bridge_test.go`：
  - `TestUIUXNotificationHoverBridgePausesTimer`：单个 2s 通知先走 800ms，指针放于卡片 top=24 上方桥中心 `(350,16)`，计时暂停 3s 不关闭；移出到桥上方 `(350,4)` 后按剩余约1.2s续跑：700ms仍开、再600ms关闭。桥不是卡片本体，旧实现必失败。
  - `TestUIUXNotificationStackHoverPausesAllTimers`：两条3s通知，800ms 时悬停最新卡 3s，旧/新都未到点关闭（旧实现会有旧卡到期）；移出列表后1.5s仍未到剩余约2.2s，再1s两张都关闭。
  - `TestUIUXNotificationStackHoverRespectsPauseOnHover`（三组）：旧/新卡 PauseOnHover 为 (false,true)/(true,false)/(false,false)，800ms 后悬停最新卡再走1.3s；到期结果严格跟随各卡自己的开关，而列表悬停仍成立并暂停其它 true 卡。
  - `TestUIUXNotificationStackDisabledHoverPausesOnlyHovered`：两条2s通知、全部 `NotificationStack(false)`，悬停最新卡再走1.5s，旧卡到期关闭、新卡保留；移出再走1.3s后新卡关闭。
- 既有 `TestUIUXNotificationHoverPausesAndResumesTimer`、`TestUIUXNotificationPauseOnHoverOption`、`TestNotificationActionReopenRestartsDuration`、stack 折叠/阈值/动态切换/高度回流/清理、timer/progress 等 Notification 测试全部通过；`go test ./ant -count=1` PASS。悬停桥透明且不影响静态布局，黄金基线应保持 1556 张；静态门禁与全量 `go test ./... -count=1` 见提交前日志。

### 38.4 仍保留 / 边界

- 16px 悬停桥与默认 stack 列表级暂停已关闭；`Notification` 的 `600ms + 200ms delay` 列表内容容器高度过渡仍未做（卡片 300ms Position 补位保留）；列表级状态在 Go 侧由打开卡片的 hover 聚合近似 rc 的 Content `listHovering`，指针只悬停在“刚移除的卡留下的空白列表区”时不单独维持该状态，后续 rehover/指针移动会按剩余可见卡更新。Menu 几何、Progress 渐变/数组色、数值/数组 size（预设 size 已在 §39 补齐）、ant-mobile Picker loading/Popup closeOnSwipe、ReduceMotion、MyGo ghost 退场子树及逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 39. Round 31：Progress 预设尺寸（2026-12-26，goal round 31）

### 39.1 antd 6.7.2 对照

- `es/progress/progress.d.ts:24-35`：`ProgressSize = Exclude<SizeType, 'large'> | 'default'`，所以 antd Progress **没有 large 预设**；`progress.js:32` 未传 `size` 是 `'medium'`。`es/progress/utils.js:39-73` 的 `getSize`：Line 的字符串 size 为 small→高6，否则8（宽仍100%）；Steps 的 small→每段宽2、默认14，高度对两种预设都是 strokeWidth??8；Circle small→60×60，否则120×120。medium/default 与未传相同。Large 不属于类型，但运行时 string fallback 会按默认值走。
- `es/progress/style/index.js:252-261`：`.ant-progress-small.ant-progress-line` 的 indicator / icon 字号取 `fontSizeSM=12px`（默认14）。`Circle.js:36-47,94-105`：直径60/120时中心文字 `fontSize = width*0.15+6` →15/24px，圆环线宽 `max(3/width*100,6)` 是 viewBox 单位（经缩放实际为 max(3,width×.06)：120→7.2px、60→3.6px；§47.1 纠误）；`width<=20` 才隐藏文字并改用 Tooltip，60 的小圆仍显示文字。Steps 两份宽度之间仍保留2px gap。
- 旧实现固定：线形默认 h=`t.Space(2)=8`、indicator=`t.FontSize=14`；Steps 段宽 `t.Space(3.5)=14`；Circle 直径 `t.Space(30)=120`、字体 `Rem(t,1.7)=24`、线宽 `t.Space(1.5)=6`。线形 success/error 状态徽标固定14px（检查/叉纹8px），Circle 中心图标固定24px。`ProgressHeight(units)` 是此前自定义线高的入口，默认/覆盖规则保持不变。

### 39.2 实现

- `ant/feedback.go` 的 `progressConfig` 增 `size SizeKind`；新增兼容导出 **`func ProgressSize(s SizeKind) ProgressOption`**。只实现 antd 的 Small 预设：发出 `size="small"` 的 Line 高6/文字12、Steps 每段2×8、Circle直径60/中心文字15；Middle/零值不动默认像素，Large/未知值也按默认（与 antd 类型不含 large、运行时回退一致）。显式 `ProgressHeight` 仍优先于 Small 的线高预设。

  | 几何 | Small | Middle（默认） |
  | --- | --- | --- |
  | Line 轨道高度 | 6px（`t.Space(1.5)`） | 8px（`t.Space(2)`） |
  | Line / Steps 百分比字号 | 12px（`Rem(t,.86)`） | 14px（`t.FontSize`） |
  | Steps 每段宽 × 高 | 2×8px（`t.Space(.5)`） | 14×8px（`t.Space(3.5)`） |
  | Circle 直径 / 中心字号 | 60 / 15px | 120 / 24px |
  | Line 成功/失败状态徽标 | 12px（纹7px） | 14px（纹8px） |
  | Circle 中心状态图标 | 15px | 24px（既有默认不变） |

- 当时线宽仍6px（后由 §47 校正为随直径缩放），圆角仍走 `Radius(h)`，Steps gap 仍2px；`ProgressValue` 的300ms宽度/弧长/颜色过渡、success、active、inner/steps 的位置逻辑不变。Small 尺寸全部用 `t.Space`/`internal.Rem` 表达（compact 密度随现有间距机制缩放）。
- 与 antd 精度边界：Circle 中心成功/失败图标 browser CSS 是 indicator 字号的 `14/12 = 1.1667em`（120圆约28、60圆约17.5）；本库当时120圆固定24px，Small 取60/120比例缩为15px。该字号链差距已由 §51 关闭；其余上述几何与文字字号按 antd 数值。

### 39.3 测试、示例与证据

- 新增 `ant/uiux_progress_size_test.go`（分辨率标准档）：
  - `TestUIUXProgressSizeLineAndSteps`：扫描红色填充像素。Line 轨道高 未传/Middle/Large回退=8、Small=6；Steps 首段宽14/14/14/2且段高全部8。未传/Middle/Large 三张图 `uiuxSameRGBA` 逐像素一致。
  - `TestUIUXProgressSizeCircle`：由红色50%弧外接框上下跨度实测直径：120/120/120/60；中心“50%”文字 bounds 高31.68→19.80，Small 缩小；未传/Middle/Large 图逐像素一致。
  - `TestUIUXProgressSizeText`：线形与 Steps 的“60%”文字 bounds 高 18.48→15.84（14→12字号）；`Small+ProgressHeight(5)` 红条实测20px，确认显式高度优先。
  - `TestUIUXProgressSizeStatusIcons`：蓝色填充与绿色状态分色后量绿框：线形成功徽标14→12px；Circle成功图标绿框明显缩小（默认`(70,72)-(90,88)`、Small`(45,45)-(56,55)`）。
- `samples/feedback/demo.go::ProgressDemo`（“可交互进度条”）末尾追加 Small 行：`ProgressCircle(42, ProgressSize(Small))` 与右列 `Progress(42, ProgressSize(Small))`、`Progress(60, ProgressSteps(5), ProgressSize(Small))`；Description 已写。`feedback-04-{light,dark}-{standard,compact}.png` 四张 golden 更新（高度随新行增到424px），基线总数仍1556。
- `api/ant.txt` 重生（新增 `ProgressSize`）；API/文档覆盖检查通过。既有全部 Progress 测试（Size 默认、Steps/Circle steps/Gap、success、format、stroke/rail、active、percentPosition、300ms Motion）与 `go test ./ant -count=1` 通过；静态门禁与全量 `go test ./... -count=1` 见本轮提交前日志。

### 39.4 仍保留 / 边界

- Progress 的预设 Small/Middle 已补齐；antd 的数值/数组 size 已由 §47 补齐，`Large` 在 antd ProgressSize 类型之外，本库按默认而非另造160px档。未声明可用的 `strokeWidth`/`gapDegree`/`dashboard` 等仍不在范围。
- `success.strokeColor` 实色已由 Round16/17（§25/§26）的 `ProgressSuccessColor` 支持（antd `SuccessProps.strokeColor` 类型仅 string，无渐变/对象形式）；`strokeColor` 渐变对象后续由 Round35/36（§43/§44）的 `ProgressStrokeGradient` 支持；Steps 的逐段颜色数组已由 §40 补齐。Notification 600ms 列表容器高度、Menu 几何过渡、ant-mobile Picker/Popup、ReduceMotion 引擎边界、MyGo ghost 子树及逐控件精致感等旧 backlog 不变。整体 goal 保持 active。

## 40. Round 32：Progress Steps 的逐段 strokeColor 数组（2026-12-26，goal round 32）

### 40.1 antd 6.7.2 对照

- `es/progress/progress.js:46-47`：`strokeColorNotArray = Array.isArray(strokeColor) ? strokeColor[0] : strokeColor`，`strokeColorNotGradient = typeof string || Array ? strokeColor : undefined`。Line（连续）与 Circle 拿到的是**首项**；Steps 拿到完整数组。
- `es/progress/Steps.js:33-35,39-55`：`color = Array.isArray(strokeColor) ? strokeColor[i] : strokeColor`，第 i 个 `.steps-item` 点亮（`i <= round(steps*percent/100)-1`）时 `backgroundColor: color`；未点亮用 `railColor ?? trailColor`。数组缺项/项为 undefined 时内联色不存在，点亮项回退 `style/index.js:236-243` 的 `.steps-item-active { backgroundColor: token.defaultColor }`（本库 Accent/状态色），不会自动取第一项或前一项。渐变对象不进 Steps（被 `strokeColorNotGradient` 排除），Steps 只支持 `string[]`。
- 本库 `ProgressStrokeColor` 此前只有单实色：Steps 全部点亮段共用这一色，不能按索引表达成功/进度分段的渐变色阶（例如教学/阶梯进度常用 5 段五色）。当轮 antd 的渐变 strokeColor、success.strokeColor 尚未移植，本轮不把它们标成已做。（后续：Round35/36 §43/§44 已补 `ProgressStrokeGradient`；Round16/17 §25/§26 的 `ProgressSuccessColor` 已补 success.strokeColor 实色——antd `SuccessProps` 该字段类型仅 string，无渐变形式。）

### 40.2 实现

- `ant/feedback.go` 的 `progressConfig` 新增 `strokeColors []style.Color` 与 `strokeColorsSet bool`，新增兼容导出 **`func ProgressStrokeColors(colors []style.Color) ProgressOption`**。本库用 `style.Color`（可由主题/`s.Hex` 等产生），不引入裸字符串色；调用时复制切片，之后修改原切片不会影响已构建控件。`ProgressStrokeColor` 设置单色时清空数组，`ProgressStrokeColors` 设置数组时清空单色；两者是同一槽的“后调用者覆盖”，与既有选项风格一致。
- Steps 的每段在 `progressSegmentColor` 中优先读取 `strokeColors[index]`（只在点亮时）；数组短于点亮段或该槽为零值时回退当前 default/status 语义色（Accent / Success / Danger）；未点亮段仍取 ProgressRailColor/默认 rail。空数组恢复默认状态色。`ProgressValue` 绑定时的 `ui.AnimateColorTo` 过渡自然复用新目标色，300ms 逐段亮灭不变。
- 连续 Line/Circle 通过共享 `progressPrimaryStroke` 只取数组第一项；零值首项回退状态色（不偷取后续色）。线形 inner 的 indicator-bright 判断也使用这个有效首色，因此浅色数组首色仍正确切深色百分比文字。无新默认外观变化（未传新选项像素不变），既有无数组颜色路径全保留。

### 40.3 测试、示例与证据

- 新增 `ant/uiux_progress_colors_array_test.go`：
  - `TestUIUXProgressStrokeColorsSteps`：5段、60%（3段点亮），`[]style.Color{红,绿,紫,橙,青}` 的段0/1/2各自出现、像素数与各自包围盒面积一致且从左到右按索引排序；段3/4仍为 rail 色；数组色不污染外置百分比文字（`ProgressShowText(false)`）。
  - `TestUIUXProgressStrokeColorsFallbackAndOrder`：短数组〔红,绿〕→前两段红/绿、第3点亮段回退 Accent；空数组恢复 Accent；`StrokeColor→StrokeColors` 与反向均由后调用者覆盖且无残留；生成 option 后修改原切片不影响渲染；value=100 自动 success + 空数组回退 Success 状态色。
  - `TestUIUXProgressStrokeColorsLineCircleFirst`：Line 的 `[红,绿]` 与单色红整图逐像素一致、无第二色；Circle 同理；首项为零值时回退 Accent 而不是第二色。
- `samples/feedback/demo.go::ProgressDemo` 末尾追加一行五段 `ProgressSteps(5)+ProgressStrokeColors([]s.Color{ #1677ff,#13c2c2,#52c41a,#faad14,#f5222d })`（Description 同步）；目检亮/暗紧凑：60%点亮前三段为蓝/青/绿，后两段保持浅轨，无文字/宽度溢出。`feedback-04-*` 四张 golden 更新（480×440），基线仍1556张。
- `api/ant.txt` 重生（新增 `ProgressStrokeColors`）；`go test ./ant -run Progress` 与新增数组测试通过；静态门禁与全量 `go test ./... -count=1` 见本轮提交前日志。

### 40.4 仍保留 / 边界

- 本轮只补 Steps 的逐段数组实色；antd 的 `strokeColor` 渐变对象（线形/环形）、`success.strokeColor`、圆环 gradient、数值/数组 size、success 渐变仍未移植。`ProgressStrokeColors` 不支持数组元素为渐变或字符串格式，空数组/短数组语义按上；不会自动推断颜色。
- Notification 600ms 列表容器高度、Menu 几何过渡、ant-mobile Popup closeOnSwipe（Picker/PickerView loading 已由 §41 关闭）、ReduceMotion 引擎边界、MyGo ghost 退场子树及逐控件“交互 / 精致感”审查仍在；整体 goal 保持 active。

## 41. Round 33：ant-mobile Picker / PickerView loading 状态（2026-12-26，goal round 33）

### 41.1 antd-mobile v5.43.0 对照

- `es/components/picker-view/picker-view.d.ts` 的 `PickerViewProps` 有 `loading?: boolean`、`loadingContent?: ReactNode`；`picker-view.js` 的 defaultProps 把 `loadingContent` 默认成包含 `<SpinLoading />` 的 `.adm-picker-view-loading-content`，并在 `props.loading` 时用 loadingContent 整体替代 wheels 与 mask。`picker-view.css` 的该容器为 `width:100%; height:100%; display:flex; justify-content:center; align-items:center`，PickerView 基础高 240；`spin-loading.css` 的 SpinLoading 默认 32×32、Weak 色。
- `es/components/picker/picker.d.ts` 的 `PickerProps` 同样有 `loading`/`loadingContent`。`picker.js` 的确定点击处理以 `if (props.loading) return;` 早退；确定按钮同时加 `-disabled` class 与 `aria-disabled=props.loading`，并把 `loading` 传给 PickerView；取消逻辑不受影响。`picker.css` 的禁用按钮为 `opacity:.4; cursor:not-allowed`。
- 此前本库 `PickerOption` 没有 loading 槽，PickerView 总是渲染滚轮、Picker 的确定始终可点击。这个 ant-mobile 审计遗留（docs/16 §12.8 等早期记录）由本轮关闭；只实现默认 loadingContent（SpinLoading），不暴露自定义 loadingContent。

### 41.2 实现

- `ant-mobile/picker.go` 的 `pickerConfig` 新增 `loading bool`，新增兼容导出 **`func PickerLoading(b bool) PickerOption`**（默认 false，传 false 保持原滚轮与确定行为）。`PickerOption` 用于 Picker 与 PickerView；DatePicker / CascadePicker 等使用各自的 Option 类型，本轮不改变它们的签名和外观。
- 内部 `pickerHeader` 末尾加 `okDisabled bool`（datePicker / cascade 调用传 false，原有画面不变）。loading 时确定按钮设 `Disabled(true).DimDisabled(false)` 防止通用禁用淡化再叠层，并按上游加 `Opacity(0.4)`、`Cursor(s.CursorNotAllowed)`；确定回调顶部再以 `cfg.loading` 早退，保证无法写回 selected、触发 onSelect 或 onClose。取消按钮、标题与头部高度位置均保留。
- Picker loading 时在头部下方渲染撑满剩余高度的 `ui.Box`，用生长/收缩与 Align/Justify Center 居中 32×32 `SpinLoading()`，不渲染 `pickerWheelsRow`（滚轮、选项、选中边框与遮罩都消失）；PickerView loading 时提前返回 `Width(Fill)`×`pickerWheelHeightDIP`(240)、主题背景、裁切、居中的 SpinLoading 容器，不创建原滚轮。selected 信号不被改写。未传/ false 仍走原实现，默认截图不变。

### 41.3 测试、示例与证据

- 新增 `ant-mobile/uiux_picker_loading_test.go`（package antmobile）三组：
  - `TestPickerViewLoadingState`：390×260 的 loading PickerView，通过无障碍 `RoleProgress` 找到 SpinLoading，实测 32×32 且中心为 (195,120)（240 高滚轮区中心）；周一/周二/周三全部不在文本树，原 selected=1 未改写。
  - `TestPickerLoadingState`：390×600 的 loading Picker 保留标题「选择」与取消，按钮无障碍 Disabled 中确定=true、取消=false；甲/乙/丙滚轮项消失，SpinLoading 位于头部下方剩余区中点 (195,173.27)；实测点击确定不写回（val 0）、onSelect=0、onClose=0；点击取消 onClose=1。
  - `TestPickerLoadingFalseKeepsWheels`：PickerLoading(false) 的甲/乙/丙滚轮与确定正常，点击确定触发回调。
- `samples/mobile/demos_more.go::PickerViewDemo` 末尾加「加载状态：PickerLoading(true)」文字与一个 loading 的 PickerView（选项甲/乙），并将注册 Description 更新。移动示例不在 goldens 的 8 张 mobile/ 基础截图 shots 中（`ant-mobile/golden_test.go` 自有独立清单，未变），桌面 `feedback-04-*` 四张 golden 仍为本轮之前的 Round 32 基线且未改；总数 1556。
- 另用离屏 Tester 目检 390×320 的 Picker loading（取消正常、确定淡化、SpinLoading 在头部下剩余区居中，无滚轮残影）与 390×1050 的 PickerViewDemo（新增标签/加载区不与前两个滚轮重叠）；并生成 gallery-mobile 的 Picker 详情亮/暗整页图核对入口 Description。
- `api/ant-mobile.txt` 经 apidiff 重生（新增 `PickerLoading`，兼容 addition 校验无输出）。`go test ./ant-mobile -run 'Picker' -count=1`、新三组测试、全量 `go test ./... -count=1` 与静态门禁/lint/文档覆盖检查见本轮提交前日志。

### 41.4 仍保留 / 边界

- loading 只补 antd-mobile Picker / PickerView 的默认 SpinLoading 语义；上游的 `loadingContent` 自定义节点、DatePicker/CascadePicker 系列是否继承 loading 的 API 仍未移植。底部 Popup 的 closeOnSwipe 手势关闭已由 §42 关闭；ReduceMotion 引擎边界、MyGo ghost 退场内容子树与其他逐控件“交互 / 精致感”项仍未做；整体 goal 保持 active。

## 42. Round 34：ant-mobile Popup closeOnSwipe 手势关闭（2026-12-26，goal round 34）

### 42.1 antd-mobile v5.43.0 对照

- `es/components/popup/popup.d.ts` 的 `PopupProps` 在 position 之外有 `closeOnSwipe?: boolean`；`popup.js` 的 defaultProps 为 `closeOnSwipe: false`。`CenterPopupProps`（center-popup.d.ts）只继承 `PopupBaseProps`，没有 closeOnSwipe。
- `popup.js` 把 `useDrag(({swipe:[, swipeY]}) => { if (!props.closeOnSwipe) return; if (swipeY === 1 && position === 'bottom' || swipeY === -1 && position === 'top') props.onClose?.(); }, { axis:'y', enabled:['top','bottom'].includes(position) })` 的 bind 挂在包含 mask 与 body 的 `.adm-popup` 根节点。即只有 top/bottom 响应纵向手势，bottom 向下、top 向上才调 onClose；左右侧与 CenterPopup 不生效。它只在不满足 swipe 判定时发出 onClose，并不让 body 跟手位移。
- `@use-gesture/core` 10.3.0（antd-mobile 依赖 @use-gesture/react 10.3.0）`dragConfigResolver.ts` 的 swipe 默认值是 velocity 0.5、distance 50、duration 250；`DragEngine.ts:pointerUp` 以 `elapsedTime < duration`、末次 delta 速度 > velocity、`|movement| > distance` 设置 swipe 的方向符号。本库没有直接读指针末次 delta，改用整段手势的均速近似；50 DIP / 250ms / 0.5 DIP/ms 的严格阈值一致。
- 此前 PopupOption 只有遮罩点击 / 关闭图标 / onClose，没有 closeOnSwipe，本轮补上。docs/16 的早期 Popup/Picker 遗留只作历史；此条为 Round 34 新增并已关闭的顶层层手势缺口。

### 42.2 实现

- `ant-mobile/popup.go` 的 `popupConfig` 新增 `closeOnSwipe bool`，新增兼容导出 **`func PopupCloseOnSwipe(b bool) PopupOption`**（默认 false；显式 false 与未传均不安装手势；`PopupOnClose(fn)` 的用户交互触发范围同步补充轻扫）。选项对 `CenterPopup` 也可传入但无效果，和上游 CenterPopupProps 不带该属性一致。
- 仅当 closeOnSwipe 为 true 且 position 为 PopupBottom / PopupTop 时，在覆盖整屏的 `layer`（mask + body 的共同祖先）挂 `DragAxis(s.Vertical).OnPointer`。PointerPress（primary button）记录窗口起点与 `Context.Now()`；PointerRelease 时且 open 仍为 true，计算窗口 dy 与按压-松手 elapsed，经 `popupSwipeCloses` 判定成功则先调用 onClose、再 open.Set(false)。PointerCancel 只清除按压态，不触发回调。反向（bottom 向上 / top 向下）、横向、过短、过慢、未启用、左右侧与 Center 都不关闭。
- `popupSwipeCloses` 的严格边界：`elapsed >= 250ms`、`|dy| <= 50 DIP`、或均速 `<= 0.5 DIP/ms` 拒绝；elapsed 为 0 的极短样本在距离够时视为够快。仅新增手势触发，不改遮罩、关闭图标、弹层入场/退场的弹簧、默认外观和焦点模态逻辑；普通点击内容按钮不触发手势关闭。

### 42.3 测试、示例与证据

- 新增 `ant-mobile/uiux_popup_swipe_test.go`：
  - `TestUIUXPopupCloseOnSwipeDirections`（10 组）：bottom 向下 100 DIP/80ms 关闭且 onClose=1；bottom 向上、top 向下、横向、未传/显式 false、left/right/CenterPopup 均不关闭；top 向上关闭。方向表用独立新开的 390×500 Popup，文本在 240×240 内容中心。
  - `TestUIUXPopupCloseOnSwipeThresholds`：50 DIP 拒/51 DIP 收；250ms 拒/249ms 收；均速 0.5 拒/0.505 收；PointerCancel 不关闭（onClose=0）。Tester 的 FingerMove/Advance 末尾会各补 16ms 帧，助手按实测偏移补偿 Advance，使 249/250 的松手时间精确落在边界上。
  - `TestUIUXPopupCloseOnSwipeMouse`：用 PressButton/MoveTo/ReleaseButton 的鼠标纵向拖动也关闭（use-gesture 本就绑 pointer 而不是只绑 touch）；`TestUIUXPopupCloseOnSwipeKeepsContentClicks`：启用 closeOnSwipe 后点 Popup 内按钮仍点击 1 次、open 保持 true、onClose=0。
- `samples/mobile/demos.go::PopupDemo` 的底部 Popup 增加 `PopupCloseOnSwipe(true)`，弹层内容增加「向下轻扫可关闭」提示，注册 Description 更新为包含向下轻扫关闭；CenterPopup 不加入该选项。移动 golden 的 8 个固定截图 shots 不拍这个样例且默认关闭时无外观变化，桌面 1556 张 golden 未改。
- `api/ant-mobile.txt` 经 apidiff 重生并校验兼容（新增 PopupCloseOnSwipe）；`go test ./ant-mobile -count=1`、`go test ./samples/mobile -count=1`、全量 `go test ./... -count=1`、静态门禁/lint/API/文档覆盖检查见本轮提交前日志。

### 42.4 仍保留 / 边界

- closeOnSwipe 已补默认关闭的 top/bottom 快速轻扫判定与 onClose；仍不复制 @use-gesture 的末段采样/delta 计算（本库用 Context.Now 均速近似），也不做拖动跟手、阈值可视化或进度。内嵌 ScrollView/子控件仍按 MyGo 的手势优先级先消费其滚动方向与自身拖动（可在滚动顶端回拉时把整层轻扫交给浮层）。loadingContent、DatePicker/CascadePicker loading，Message/Notification 高度过渡、Menu 几何过渡、Progress Circle 渐变/数值 size（连续 Line 渐变已由 §43 关闭）、ReduceMotion 引擎边界、MyGo ghost 退场内容子树与逐控件精致感仍在；整体 goal 保持 active。

## 43. Round 35：Progress 连续线形的渐变 strokeColor（2026-12-26，goal round 35）

### 43.1 antd 6.7.2 对照

- `es/progress/progress.js:46-47`：`strokeColorNotArray = Array.isArray(strokeColor) ? strokeColor[0] : strokeColor`，`strokeColorNotGradient = typeof strokeColor === 'string' || Array.isArray(strokeColor) ? strokeColor : undefined`；Line 接 `strokeColorNotArray`，Steps 接 `strokeColorNotGradient`，所以 object 渐变只在 Line 生效、Steps 将其忽略。
- `es/progress/Line.js:50-70,110-120`：`handleGradient` 缺省 for/to 都是 `presetPrimaryColors.blue`，缺省 direction 为 `to right`（rtl 才 `to left`），其余百分比键排序成 stops；`backgroundProps` 把 `linear-gradient(...)` 设到 `percentTrackStyle` 的 `background`，而该元素的 `width` 正是 `percent%`、高轨也是填充高。渐变盒因此是填充块自身而不是整条 rail：40% 时终点色在 40% 的填充右端。`strokeColorIsBright` 用 object 第一个颜色值判 inner 的 indicator-bright。
- 本库上一轮已有单实色与 Steps 数组实色；`ProgressStrokeGradient` 是本轮新增的 Line 线性渐变。antd 的 Circle 渐变走 `@rc-component/progress` PtgCircle mask+conic+linear 组合（并把 linecap 改 butt），本轮不实现，仍记在边界。

### 43.2 实现

- `ant/feedback.go` 的 `progressConfig` 新增 `strokeGradient ui.LinearGradient` 与 `gradientSet bool`；新增兼容导出 **`func ProgressStrokeGradient(g ui.LinearGradient) ProgressOption`**。调用时复制 `g.Stops`，防止之后改调用方切片污染构建结果。它和 ProgressStrokeColor / ProgressStrokeColors 共用 `strokeColor` 槽，后调用者清空另两者，先调渐变的单色/数组被覆盖。
- `progressLineGradient`：Stops 非空优先（同 antd rest 分支）；From / To 某边为零值时分别回退主题 Accent（antd 缺省回退 blue），两边都缺省时得到 Accent 实色渐变而非透明。inner 文字亮度取首个有效 Stops 色（否则 From）判断，沿用既有 `progressStrokeIsLight` weighted 阈值；浅色首色就用黑色 45% 文字。
- 连续 Line 的静态填充与 ProgressValue 动态填充分支都改用 `ui.GradientFill(lineGradient)`；ProgressValue 仍通过原 pctAnim 300ms 改变填充宽度，渐变按新填充矩形伸缩（渐变无需独立颜色 tween）。Angle 直接遵循 MyGo：0 自向上、90 左→右（等同 antd 默认 to right）。`progressSuccessSegment` 与 `ProgressActive` 的既有 overlay 仍画在渐变之上；无自定义渐变时沿用 barColor/colorAnim，默认外观逐像素不变。Steps 保持 `strokeColorNotGradient` 语义忽略渐变；Circle 仍用状态色，不把 LinearGradient 伪装为实色或近似 conic。

### 43.3 测试、示例与证据

- 新增 `ant/uiux_progress_gradient_test.go`：
  - `TestUIUXProgressStrokeGradientLine`：40%×432px 轨道的渐变填充实测 x=24..196（173px，期望 172.8px）；中心行左=(248,_,7)、中=(128,_,128)、右=(7,_,248)，红→紫→蓝单调；填充右界外立即回到透明 rail/主题背景（证明不是整轨渐变）。
  - `TestUIUXProgressStrokeGradientStopsAndCopy`：Stops 优先于 From/To（From/To 红，Stops 绿→黄；实测左=(4,177,79)、右=(251,223,1)）；调用选项后再改 Stops 原切片，渲染仍绿→黄。
  - `TestUIUXProgressStrokeGradientFillRelativeDynamic`：25% 时填充右端已到蓝（若按整轨渐变则只会到 25% 的混色）；ProgressValue 25→75 的宽度过渡开始、80ms 宽度居中，停稳后按 75% 新宽再铺满渐变。
  - `TestUIUXProgressStrokeGradientOverrides`：solid→gradient、gradient→solid、array→gradient 都以后调用者为准；Steps+gradient 与未设渐变逐像素等价（忽略）；Circle 渐变未实现时仍回到 Accent，不出现红/蓝假渐变。
  - `TestUIUXProgressStrokeGradientDefaults`：From/To 缺省为 Accent、40% 填充完整约 173px；`TestUIUXProgressStrokeGradientBrightInner`：首色 #B7EB8F 的渐变 inner 文字变深（dark=620 / white-like=31）。
- `samples/feedback/demo.go::ProgressDemo` 末尾新增 `Progress(68, ProgressStrokeGradient(ui.LinearGradient{From:#722ed1, To:#13c2c2, Angle:90}))`，Description 同步；`feedback-04-{light,dark}-{standard,compact}.png` 四张 golden 更新为 480×472（基线仍 1556）。目检亮/暗标准与亮紧凑：渐变终色停在 68% 填充右界、68% 文字可读、无裁切。
- `api/ant.txt` 经 apidiff 重生（新增 `ProgressStrokeGradient`）并校验兼容；全量 Progress 回归、静态门禁/lint/API/文档覆盖及 `go test ./... -count=1` 见本轮提交前日志。

### 43.4 仍保留 / 边界

- 本轮只关闭连续 Line 的 LinearGradient 填充：Circle 的 mask/conic/linear 梯度仍缺（保持状态色），Steps 按上游忽略 object 渐变；`ProgressStrokeColors` 数组元素仍只能是 style.Color，不混合渐变；success.strokeColor 上游类型仅为 string（无渐变对象接口）；数值/数组 size 已由 §47 关闭。渐变颜色本身不做多步颜色过渡（CSS 渐变 background-image 也不是可插值属性）；只有原有填充宽 300ms 过渡继续生效。
- Notification 容器 600ms/200ms delay、Menu 几何过渡、ant-mobile loadingContent/DatePicker/Cascade loading、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 44. Round 36：Progress Circle 的 conic 渐变 strokeColor（2026-12-26，goal round 36）

### 44.1 antd 6.7.2 / rc-progress 1.1.0 对照

- `@rc-component/progress@1.1.0/es/Circle/index.js:51-54,66-96`：`strokeColorList = toArray(strokeColor)`，找到第一个 object 即 `isConicGradient`，随后 `mergedStrokeLinecap = 'butt'`；PtgCircle 以该 color 绘弧（每个 percent 弧取 `strokeColorList[index] || last`）。antd `progress.js:46-47,159` 把 `strokeColorNotArray` 传给 Circle，因此完整 object 不会被当成数组裁到首项。
- `Circle/PtgCircle.js:56-74`：渐变的圆环用 `getPtgColors(color, (360-gapDegree)/360)` 生成 `conic-gradient(from 0deg, ...)`（顶部 0、顺时针一整圈）与 `linear-gradient(to top, ...)` 底层；mask 是原 circle stroke。`gapDegree` 默认 0，所以颜色按整圈比例而不是当前弧长分配；线帽变 butt。本库不暴露 gapDegree/dashboard，故只取整圈 conic 的取色；不透明颜色时顶层 conic 覆盖 linear 底层，alpha 色的两层合成不复刻。
- 上一轮已把 `ProgressStrokeGradient(ui.LinearGradient)` 做到 Line；Circle 当时保守回退状态色。本轮用 MyGo 自带 `StrokePathConicGradient` 把同一个 Stops/From/To 描述映射到 Circle，新增行为不改 API。

### 44.2 实现

- `ant/feedback.go` 新增 `progressCircleGradient(cfg)`：复用 `progressLineGradient` 的 Stops 优先、From/To 缺失回退 Accent 语义；无 Stops 时把 From/To 映成 conic At=0/1，有 Stops 时直接沿用（At 为整圈 0..1）。圆环忽略 `Angle`（对应 antd 固定 from 0deg；Oklab 仍随用户渐变传递）。
- `ProgressCircle` 计算 `circleGradientOn = gradientSet && steps<=0 && !successOn`。仅连续单弧（含 value=100 自动 Success 状态、渐变仍覆盖）走 `drawGradientArc`：把原 1° 折线弧的 `arc.Bounds()` 扩展到半线宽后，把整圈圆心 (cx,cy) 换算成 `ui.ConicGradient.Center` 在该矩形中的比例，再调用 `StrokePathConicGradient(arc, thick, g)`。这个换算是必要的：StrokePathConicGradient 默认以传入路径包围盒中心为圆心，25%/50% 的残缺弧若不校正会按偏移的包围盒中心取色。`arcPath` 抽成闭包供实色/渐变共用；渐变弧 `.Cap(ui.ButtCap)`，实色路径 RoundCap 行为不变。
- `ProgressSteps` 仍不接渐变（antd strokeColorNotGradient）；`ProgressSuccess` + Circle 的两条绝对弧本轮仍走既有成功色/主色实弧，不把 gradient 半途叠入成功分段（边界）。`ProgressValue` 的 300ms 弧长动画继续由 pctAnim 驱动，渐变仅在当前可见弧范围显示，新增弧段自动露出其整圈角度对应颜色；ProgressStrokeColor/Colors 仍与 Gradient 后调用者覆盖。

### 44.3 测试、示例与证据

- 扩展 `ant/uiux_progress_gradient_test.go`（旧「Circle 忽略梯度」断言已由实际逻辑替换）：
  - `TestUIUXProgressStrokeGradientCircleConic`：120 圆 6px 线宽、24 Padding（圆心 84,84、中心线半径57）的 50% 弧，Stops 红0/绿.25/蓝.5/黄1、输入 Angle=23 仍按圆顶起色。采样 t=.02=(234,21,0)、.25=(0,254,1)、.49=(0,13,242)；弧外 .60=(255,255,255) 背景。渐变按 full-circle center 取色，不是按残缺弧包围盒中心。扫描有色像素左界 x=84（圆心 cx=84），未向左伸出 RoundCap 的约 3px，验证 butt 端帽。
  - `TestUIUXProgressStrokeGradientCircleFromToDynamic`：From 红 / To 蓝、无 Stops 的 25% 弧，弧端内 .24 约红3:蓝1；ProgressValue 25→70 开始 300ms 弧长动画、80ms 仍在动画、停稳后 .24 取色保持(±16)，新露出的 .60 已是蓝侧混色（说明整圈相位未随弧长缩放）。
  - `TestUIUXProgressStrokeGradientCircleSuccessBoundary`：Circle+ProgressSuccess+渐变时主弧仍为 Accent 实弧、无红/蓝假色（边界按上）。
- `samples/feedback/demo.go::ProgressDemo` 末行改为「线形 + 圆环共用渐变」：同一 `ui.LinearGradient{From:#722ed1, To:#13c2c2, Angle:90}` 画 68% 线形和 68% 圆环，右侧加「线形 / 圆环共用同一组渐变色」小字，Description 同步。目检亮/暗标准与亮紧凑截图：圆形渐变从顶部紫向弧尾蓝青自然推进、butt 端帽平切，文字与右侧线形不挤压。`feedback-04-*` 四张 golden 更新为 480×576，基线仍 1556。无新增导出 API（`api/ant.txt` 无需改）。

### 44.4 仍保留 / 边界

- Circle 渐变已补整圈 conic 取色 + butt cap；不复刻 PtgCircle 的第二层 linear-gradient 与带 alpha 的合成，不提供 antd `gapDegree`/`dashboard`，`ProgressSuccess` 双弧仍不接渐变，Steps 不接渐变，数组元素仍只接受实色；success.strokeColor 上游类型仅为 string、数值/数组 size 已由 §47 关闭。Circle 渐变不会有额外颜色补间（同 CSS），仅沿用既有 300ms 弧长过渡。
- Notification 容器 600ms/200ms delay、Menu 几何过渡、ReduceMotion 引擎边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”等旧 backlog 不变；ant-mobile Picker 家族 loading 与自定义 loadingContent 已分别由 §45/§46 关闭。整体 goal 保持 active。

## 45. Round 37：ant-mobile DatePicker / Cascade 系列 loading 状态（2026-12-26，goal round 37）

### 45.1 antd-mobile v5.43.0 对照

- `date-picker.d.ts` 的 `DatePickerProps` 用 `Pick<PickerProps, ... 'loading' | 'loadingContent' ...>`，`date-picker-view.d.ts` 的 `DatePickerViewProps` 用 `Pick<PickerViewProps, 'style' | 'mouseWheel' | 'loading' | 'loadingContent'>`；两者把 loading 传给 Picker / PickerView。`date-picker-view.js` 直接把 `loading`/`loadingContent` 传给 `<PickerView>`；DatePicker 同样由 Picker 承载。因此 DatePicker loading 时应禁用头部确定（opacity .4、cursor not-allowed、点击 early return）并保留取消，DatePickerView 用居中 32×32 SpinLoading 替换轮盘。
- `cascade-picker.d.ts` 的 `CascadePickerProps = Omit<PickerProps,'columns'>`、`cascade-picker-view.d.ts` 的 `CascadePickerViewProps = Omit<PickerViewProps,'columns'>`，因此 CascadePicker / CascadePickerView 同样带 loading；行为继承 Pickers：弹层确认禁用、取消可用，内嵌视图为居中 SpinLoading 替换级联滚轮。
- `cascader.d.ts` / `cascader-view.d.ts` 也有 loading；但 CascaderView 的 loading 不是 SpinLoading。`cascader-view.js` 的 `whetherLoading = options => props.loading || options === optionSkeleton` 决定当前 level 内容换成 `.adm-cascader-view-skeleton`（4 行 Skeleton；tabs 保留）；`cascader-view.css` 给该块 padding 16px 12px、每行高18、宽80%/80%/90%/60%、下间距16、圆角2。`cascader.js` 的 confirm onClick 没有 loading 早退，所以 Cascader 头部确定不像 Picker 那样自动禁用。此前只覆盖 Picker/PickerView（Round 33），其余 Picker 家族是 §41.4 的遗留。

### 45.2 实现

- `ant-mobile/picker.go` 抽出两个内部 helper：`pickerLoadingView(tok)` 为 PickerView 形态（宽填满 × 240、主题背景、裁切、AlignSelf Stretch、中心 32×32 SpinLoading），`pickerLoadingBody()` 为 Picker 弹层形态（Stretch/Grow/Shrink + 中心 SpinLoading）；Picker/PickerView 改用它们，输出不变，new 家族复用同一 loading 语义。
- `datePickerConfig` 新增 `loading bool`，新增兼容导出 **`func DatePickerLoading(b bool) DatePickerOption`**。DatePicker：header 传 `cfg.loading`，确定 onOK 顶部 `if cfg.loading { return }`，header 下加载区改为 `pickerLoadingBody()`，否则原 `datePickerWheels(draft,true)`；DatePickerView 在构造滚轮前返回 `pickerLoadingView(tok)`，不再建滚轮/改 value。
- `cascadeConfig` 新增 `loading bool`，新增兼容导出 **`func CascadeLoading(b bool) CascadeOption`**。
  - 滚轮型：CascadePickerViewWith 在 cfg 后早返回 `pickerLoadingView(tok)`（不建级联信号/滚轮）；cascadePopup 给 `pickerHeader` 传 `cfg.loading`，onConfirm 早退，loading 时在 header 下 `pickerLoadingBody()`，否则 `cascadeColumns`。取消/关闭/回滚仍走原路。
  - 列表型：Cascader 把含 loading 的 cfg 传给 `cascaderViewWith`（头部 confirm 不禁用，对齐上游）；CascaderViewWith loading 时 `renderList` 在 Tabs 头下返回 `ui.Column`（宽度填满、Padding(16,12)）里 4 个现有 `skeletonBlock(width,18,true)`，宽依次 80/80/90/60、MarginBottom(16)，自带渐变扫光且 ReduceMotion 下静止。切换 loading=false 恢复原 CheckList/Dynamic 分支。

### 45.3 测试、示例与证据

- 新增 `ant-mobile/uiux_picker_family_loading_test.go` 8 个测试（含 2 个 false 回归）：
  - `TestDatePickerLoadingState`：保留「选择日期」；无「12」月份滚轮文本；SpinLoading 32×32 中心 (195,173.27)；确定 Disabled、取消可用；点确定不改日期/onSelect0/onClose0；点取消 onClose1 且日期不变。`TestDatePickerLoadingFalseKeepsWheels`：仍见「12」，确定触发 onSelect=1。
  - `TestDatePickerViewLoadingState`：无「12」，32×32 SpinLoading 居中 (195,120)，日期值不变。
  - `TestCascadePickerLoadingState`：保留「选择地区」，五组级联标签都不在文本树；32×32 SpinLoading 在 600 高 bottom Popup 的中心 (195,473.27)；确定 Disabled，点确定 open/top/回调全不变；取消后 open=false、onCancel=1、onClose=1、onSelect=0。
  - `TestCascadePickerViewLoadingState`：无五组级联标签，SpinLoading 32×32 居中 (195,120)，selected/onChange 未动；`…LoadingFalseKeepsWheels`：浙A/苏B 滚轮可见、无 RoleProgress。
  - `TestCascadeViewLoadingSkeleton`：loading 时「选项乙」不在文本树、无 RoleProgress；Advance 200ms 后像素变化（Skeleton 扫光），false 后仍见「选项乙」。`TestCascaderLoadingSkeleton`：保留标题、无选项乙/无 RoleProgress；确定 AccessByRole 仍 Disabled=false；入场 600ms 停稳后再 Advance200ms 像素仍变化（持续扫光）。
- 示例：`samples/mobile/demos.go::DatePickerDemo` 增 `DatePickerLoading(true)` 日期弹层；`demos_extra.go::DatePickerViewDemo` 增 loading 内嵌日期滚轮；`demos_more.go::PickerViewDemo` 增 `CascadePickerViewWith(...CascadeLoading(true))`，`CascadeDemo` 增 `CascaderViewWith(...CascadeLoading(true))` 的 Skeleton；对应注册 Description 全部同步。`go test ./samples/mobile -count=1` 通过（原 DatePicker/Cascade 交互测试无歧义）；重新用 GALLERY_MOBILE_SHOTS 渲染并目检 DatePicker/Cascader 页 Description 换行无裁切；无 golden 变更（mobile 固定8张 + 桌面1556张均未改）。
- 另用临时离屏图目检：DatePicker loading（390×320，标题/取消/淡化确定/SpinLoading）、CascadePicker loading（390×600，底部面板/禁用确定）、CascadeView Skeleton（390×400，Tabs + 4行）及 Cascader loading（390×600，保留可点确定）均正常。`api/ant-mobile.txt` 经 apidiff 重生（新增两个导出选项）并校验兼容；全量 `go test ./... -count=1`、静态门禁/lint/API/文档覆盖见本轮提交前日志。

### 45.4 仍保留 / 边界

- 本轮补的是 `loading bool` 与默认 SpinLoading：DatePicker/DatePickerView、CascadePicker/CascadePickerView 继承 Picker 的 SpinLoading 语义，Cascader/CascaderView 用 Skeleton；当时尚未暴露的可定制 `loadingContent` 已由 §46 关闭。loading 是静态切换选项（同 Round 33 PickerLoading），不是动态信号；Cascader 的 loading 头部确定不禁用是上游现状，不是遗漏。
## 46. Round 38：ant-mobile loadingContent 自定义加载内容（2026-12-26，goal round 38）

### 46.1 antd-mobile v5.43.0 对照

- `picker-view.d.ts` 的 `PickerViewProps` 与 `picker.d.ts` 的 `PickerProps` 都带 `loading?: boolean` 与 `loadingContent?: ReactNode`。`picker-view.js` 在 loading 时以 `.adm-picker-view-loading-content` 的居中 flex 容器承载 `loadingContent`，未传时其默认值为 `SpinLoading`；该容器填满原滚轮视图（240 高）。`picker.js` 把 Props 传给 PickerView，并只给头部确定加 loading 禁用与点击早退。本库 Round 33/37 已有默认 SpinLoading，但未暴露内容节点，是当时登记的遗留。
- `date-picker.d.ts` 的 `DatePickerProps` 与 `date-picker-view.d.ts` 的 `DatePickerViewProps` 分别从 PickerProps/PickerViewProps `Pick` 了 `loadingContent`；`cascade-picker.d.ts` 的 `CascadePickerProps = Omit<PickerProps,'columns'>`、`cascade-picker-view.d.ts` 的 `CascadePickerViewProps = Omit<PickerViewProps,'columns'>` 也随之继承。因此 DatePicker/DatePickerView 与滚轮型 CascadePicker/CascadePickerViewWith 要能把自定义 ReactNode 放进同一个居中 loading 容器。
- `cascader.d.ts`、`cascader-view.d.ts` 只有 `loading`，没有 `loadingContent`；列表型 loading 按上游固定显示 Tabs + 4 行动画 Skeleton，不接收自定义加载节点，本库保持该边界。

### 46.2 实现

- 三个 config 增加 `loadingContent func() ui.Element`。新增兼容导出：**`func PickerLoadingContent(content func() ui.Element) PickerOption`**、**`func DatePickerLoadingContent(content func() ui.Element) DatePickerOption`**、**`func CascadeLoadingContent(content func() ui.Element) CascadeOption`**。均对齐其他内容闭包使用 `func() ui.Element` 构建闭包惯例。
- `pickerLoadingView(tok, content)`（内嵌 PickerView 形态）与 `pickerLoadingBody(content)`（Picker 弹层头部下方）在 `content != nil` 时把 `content()` 放进原居中容器并取代默认 32×32 `SpinLoading`；nil 仍画默认 SpinLoading。容器尺寸、240 高主题背景、裁切、Grow/Shrink 与头部/按钮布局均不变。各 Picker 家族只在对应 `loading` 为真时走该分支，loading=false 或未传内容时完全不调用闭包（统一测试）。
- `DatePicker`/`DatePickerView` 用 `datePickerConfig.loadingContent`，`CascadePicker`/`CascadePickerViewWith` 用 `cascadeConfig.loadingContent`。弹层确定仍 40% 禁用、点击早退，取消仍可关闭；PickerView/DatePickerView/CascadePickerViewWith 仍隐藏滚轮。`CascadeLoadingContent` 对 `Cascader`/`CascaderViewWith` 按上游没有 `loadingContent` 而忽略：即使传入闭包，仍只显示 Skeleton 且不调用闭包。
- loadingContent 是静态（非信号）选项：调用方给出一个返单个 `ui.Element` 的构建闭包，只在构建 loading 区域时调用一次，内部布局/尺寸由调用方负责。默认 SpinLoading 不变，不存在运行时切换 loading 的额外信号接口。

### 46.3 测试、示例与证据

- `ant-mobile/uiux_picker_family_loading_test.go` 追加四组（含子测试）：
  - `TestPickerLoadingContent`：PickerView 自定义文本落在 (195,120) 中心且滚轮甲/乙消失、闭包调用 1 次、无 RoleProgress（默认 Spin 被替换）；Picker 保留标题与“加载时段中”自定义文本、确定仍禁用且滚轮隐藏。
  - `TestDatePickerLoadingContent`：DatePicker 保留标题/自定义文本、无“12”、确定仍 Disabled、无 SpinLoading；DatePickerView 自定义文本中心 (195,120)、无滚轮。
  - `TestCascadeLoadingContent`：CascadePicker 保留标题/无级联标签/确定 Disabled、自定义文本可见；CascadePickerViewWith 自定义文本中心 (195,120)、无滚轮；CascaderViewWith 忽略内容，闭包调用 0 次、仍 Skeleton、不显示自定义文本与列表选项。
  - `TestLoadingContentNotCalledWhenNotLoading`：同一闭包传给 Picker/DatePickerView/CascadePickerViewWith 且 loading=false 时调用 0 次、“不应出现”不进入文本树。
- 示例：`samples/mobile/demos_more.go::PickerViewDemo` 的 PickerView loading 用 `PickerLoadingContent` 显示「正在加载选项…」，CascadePickerViewWith loading 用 `CascadeLoadingContent` 显示「正在加载地区…」；`demos_extra.go::DatePickerViewDemo` 的加载态改用 `DatePickerLoadingContent` 显示「正在加载日期…」。三处注册 Description 同步，`go test ./samples/mobile -count=1`、`go test ./ant-mobile -count=1` 通过（日志 `.audit/r42-*`）。DatePicker/CascadeDemo 的默认 SpinLoading/Skeleton 示例保留，默认行为由测试固定。
- `api/ant-mobile.txt` 经 apidiff 重生（新增三个导出选项）并校验兼容；`go test ./tools/docsite -run '^TestSamplesCoverExportedAPI$'` 及全量测试/静态门禁见本轮提交前日志。无 golden 变更（mobile 固定 8 张、桌面 1556 张均未变）。

### 46.4 仍保留 / 边界

- 自定义内容只替换 loading 容器中的默认 SpinLoading；容器仍由组件控制，内容尺寸与内部布局由调用方负责。loadingContent 为静态构建闭包而非动态信号；Cascader/CascaderView 按上游无 loadingContent，传入会被忽略并继续 Skeleton（不是遗漏）。loading bool 的静态切换、Cascader loading 头部确定不禁用等 Round 37 边界不变。
- Notification 容器 600ms/200ms delay、Menu 几何过渡、ReduceMotion 引擎边界、MyGo ghost 退场内容子树、success.strokeColor（上游仅 string）、Progress 数值/数组 size（已由 §47 关闭）与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 47. Round 39：Progress 数值/数组 size 与圆环几何校正（2026-12-26，goal round 39）

### 47.1 antd 6.7.2 / rc-progress 1.1.0 对照

- `es/progress/progress.d.ts` 的 `size?: number | [number | string, number] | ProgressSize | { width?: number; height?: number }`；`utils.js getSize`：Line 的数值给出 `[width,height]=[size,size]`，数组/对象缺 width 时为 `-1`（Line.js 用 `width>0 ? width : '100%'` 回落到整行），height 缺省 8；Steps 的数值给出每段 `size×size`，数组/对象 width 缺省 14、height 缺省 8，随后 `width *= steps` 只用于总量、每段宽仍是数组 width；Circle 数值即正方形直径（数组分支在 `progress.js` 被 warning 明确标为不接受，故本库按用法约束忽略）。
- Line/Steps 的数值/数组尺寸只改变线体：进度百分比字号仍为 14（Small 12），success/error 徽标不跟 size 缩放。Circle 不同：`Circle.js` 中心 `fontSize = width×0.15+6`，`width<=20` 时 `smallCircle` 隐藏全部 children（真实 DOM 另包 Tooltip）。本库本轮复用同一公式并把字号取整以保持 DirectWrite 清晰；≤20 隐藏中心文字/状态图标，但未另包 Tooltip（边界）。
- **Round 31 的线宽结论纠误**：`Circle.js` 传 `strokeWidth = max(3/width×100, 6)` 是 rc-progress 100 单位 viewBox 中的单位，不是 CSS 像素；经 `viewBox 100 → 直径 width` 缩放后实际线宽为 `max(3, width×0.06)` DIP。旧实现固定 6 DIP，因此默认 120 应约 7.2（旧6）、Small 60 应约3.6（旧6）；紧凑档同时受影响（默认直径 90：5.4、Small 45：3）。本轮改为统一公式，默认/紧凑与数值尺寸使用同一几何来源。

### 47.2 实现

- `progressConfig` 新增 `sizeDIP/sizeDIPSet`（数值尺寸）与 `sizeWidth/sizeHeight/sizePairSet`（数组/对象等价对）。新增兼容导出：**`func ProgressSizeDIP(dip float32) ProgressOption`**（antd `size` 数值；Line 总宽+高、Steps 每段宽+高、Circle 直径）与 **`func ProgressSizePairDIP(width, height float32) ProgressOption`**（[width,height]/对象宽高；Line 总宽和轨道高、Steps 每段宽和段高；Circle 忽略）。三个尺寸入口共用槽，后调用的 `ProgressSize` / `ProgressSizeDIP` / `ProgressSizePairDIP` 覆盖前一个；dip≤0 清除数值并恢复默认，Pair 的 0 表示该维沿用默认或 `ProgressHeight`。`ProgressHeight` 仍是主题单位，数组/数值显式 height 优先于它。宽度只收数值，不支持 antd 数组中允许的百分比/CSS 字符串。
- Line：数值/数组 height>0 直接覆盖 `h`（DIP）；数值同时固定外框宽与连续轨道宽，数组 width>0 固定连续 Line 的外层 body 宽（center/outer、inner、普通三种排列都套用），width≤0 时保持原 100%/Fill 宽度。Steps：数值让每段 `Width/Height` 都等于 size；Pair width>0 改每段宽、width≤0 用默认 14 DIP，height>0 覆盖段高（Small/ProgressHeight 回退按上）。
- Circle：`progressCircleDiameter` 取数值 DIP（优先）或预设直径（Small=60 单位、默认=120，仍由 `t.Space` 随密度缩放）；`progressCircleStrokeDIP` 用 `clamp(max(3,D×.06), ≤D)`；`progressCircleFontDIP` 取整 `D×.15+6`，中心文字与现有状态图标（原先与文字同大小）共用此字号缩放，标准 24/15 与既有值一致，紧凑默认 22→20、Small 14→13。窄于等于 20 的圆环不再建中心文字/图标。`ProgressSizePairDIP` 对 Circle 不生效（按上游用法 warning 忽略），也不改变 Circle 的默认/预设/数值几何。
- 示例 `samples/feedback/demo.go::ProgressDemo` 末尾新增「自定义尺寸：ProgressSizeDIP / ProgressSizePairDIP」：96 DIP 的 64% 圆环、220×12 线形 56% 与每段12 DIP 的六段 Steps 60%；Description 同步。页高 576→704。

### 47.3 测试、示例与证据

- 新增 `ant/uiux_progress_size_dip_test.go` 三组（package ant_test）：
  - `TestUIUXProgressSizeDIPLine`：`ProgressSizeDIP(44)` 的 50% 填充实测22×44；`ProgressSizePairDIP(160,12)` 为80×12；数值44与 Pair(44,44)逐像素一致。Pair(0,16)+调用方 Fill=240→50%填充120×16，并与 `ProgressHeight(4)`（4单位=16px）逐像素一致；显式 Pair height12 覆盖 ProgressHeight(5)=20，Pair height=0 回退20；数值44也覆盖 ProgressHeight(5)。
  - `TestUIUXProgressSizeDIPSteps`：数值16→首段16×16；Pair(20,6)→20×6；Pair(0,10)→14×10；Small 后传数值16→16×16，数值16后传 Small→2×8，验证覆盖顺序。
  - `TestUIUXProgressSizeDIPCircle`：默认120 与数值120、Small60 与数值60逐像素一致（覆盖渐变/Steps/Success 既有路径）；默认 50% 红弧的实红线宽扫描=7，D44=3、D200=12，44/200 上下跨度各为44/200；200 中心文字大于默认；Pair 用于 Circle 与默认整图一致；D20 无「50%」文字；紧凑默认=数值90 且直径90（30单位×Spacing3）。
- 重拍并逐张目检 `feedback-04-{light,dark}-{standard,compact}.png`（480×576→480×704）与 `feedback-05`、`feedback-28` 的 8 张 480×360（圆环线宽/中心字号变化）；亮暗和标准/紧凑下新行文字不裁切、96 圆环不压右列、Pair 线未溢出、Steps 六段+外置百分比正常。`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；本轮 golden 共更新12张，基线总数仍1556。
- `api/ant.txt` 经 apidiff 重生（新增两个导出选项）并校验兼容；`go test ./ant -count=1`、静态门禁/lint/API/文档覆盖及全量 `go test ./... -count=1` 见本轮提交前日志。

### 47.4 仍保留 / 边界

- `ProgressSizeDIP` / `ProgressSizePairDIP` 是构造期静态选项而非信号；未实现 responsive `size` 或字符串宽度；Circle 按上游用法 warning 忽略 Pair（antd 实际代码仍能算出数值，但明确不支持数组/对象）。Circle 的 ≤20 直径隐藏文字但没有上游的 Tooltip 包装。中心状态图标的 antd 1.1667em 字号倍率已由 §51 关闭；其更早的“与文字同尺寸”边界不再成立。
- `success.strokeColor` 只是实色 string，无渐变对象接口；不实现 gapDegree/dashboard、成功弧/Steps 渐变；`ProgressValue` 的300ms宽度/弧长/颜色过渡和所有其它既有未变。Notification 容器 600ms/200ms delay、Menu padding/icon margin/font-size 几何过渡（inline SubMenu 展开/收起高度+透明度已由 §48 关闭，标题箭头翻转已由 §49 关闭）、ReduceMotion 引擎边界、MyGo ghost 退场内容子树与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 48. Round 40：Sidebar inline SubMenu 展开/收起高度与透明度动效（2026-12-26，goal round 40）

### 48.1 antd 6.7.2 对照

- `es/style/motion/collapse.js` 的 `.ant-motion-collapse` 为 `overflow:hidden; transition: height 200ms cubic-bezier(.645,.045,.355,1), opacity 200ms ... !important`——即 `motionDurationMid` + `motionEaseInOut`。`es/menu/style/index.js:538` 的 Menu style hook 把 `genCollapseMotion(menuToken)` 与 slide-up/slide-down/zoom-big 一起注册，供 rc-menu inline SubMenu 的 collapse motion 使用。antd 展开与收起都做 height+opacity，不是硬切。
- 本库 `ant/sidebar.go::SidebarSection` 的可折叠分区对应 antd inline SubMenu（分区标题是 submenu-title，子项缩进每层 +24px）。Round 34 已补标题/条目 300ms 颜色，但子项区仍是 `Hidden(!open)`：点击后整块跳出/消失，且旧注释明确“收起后保留挂载以维持子项状态”。本轮补高度+透明度并保留这个状态语义；**不**改成会重建子树的 `ui.Show`。
- `SidebarSectionCollapsible` 与受控 `SidebarSectionOpen` 共用该 body，所以两者同时获得动画。Menu 的 padding / icon margin/font-size 几何过渡（不同项）和标题箭头的旋转仍未做，不冒充已做。

### 48.2 实现

- 子项区仍是构建期一次建好、跨开合一直挂载的持久子树：外层 `body` 的 `.Hidden(!bodyShown)` 只在收起动画完成后隐藏；内层 `inner := ui.Column().Width(Fill)` 持有原 `fn()`，其自然高度 `inner.Size().Get().Height` 不受外层裁切影响。`body` 自身 `Width(Fill), Overflow(Clip)` 仍保持原静态几何。
- 高度用显式 `height := ui.NewAnimated(0, internal.MotionMid())`；`ui.Watch` 跟踪 `ready/open/inner.Size()` 目标，按 `height.Set` 走 200ms EaseAntdInOut。由 `.Height(func() s.Length {...})` 绑定：`ready` 前返回 `s.Auto`；之后返回 `s.Px(height.Get())`（`Px(0)` 是显式零高，`Length(0)` 会被当未设置→Auto，不能用）。Opacity 仍是 `s.Opacity(open?1:0)` + `ui.Animate(&ui.Transition{Animation: motion, Opacity:true})`，两者同长同曲线并发。
- **初始受控展开不做入场动画**：受控示例从 open=true 起画，首帧 `ready=false` 用 Auto 一次排到自然全高；`c.Post` 一帧后把 `ready=true`。初始收起则在同一 Post 把起点显式 prime 成 `Jump(0)`；初始展开/首次测得的自然高度走 `Jump(next)`，不播放过渡。此后用户点击的每次开合走 Set 过渡。该分离修复了曾产生的错误：nav-08/12/18/22 的受控初始展开被当入场动画，截图落在中段（16 张 golden 假失败），最终 1556 张保持原基线。
- 嵌套分区：父级仍展开且高度已 `Settled()` 时，内层 SubMenu 展开使 `inner.Size` 变化应像 CSS auto 高度一样即时跟随，使用 `Jump(next)`；父级自身的 open↔closed 切换才走 Set。此改动让嵌套展开不再重跑父级 200ms，测试 24 帧窗口内完成。
- 收起：`ui.Watch(open.Get)` 关闭时用 `c.After(motion.Duration, …)` 在 200ms 后置 `bodyShown=false`（Hidden）；期间子项仍挂载并放到文本/无障碍树供渐隐。重新打开立即取消旧 hideTimer；`ui.OnCleanup` 取消待执行定时器。`c.Preferences().ReduceMotion` 为真时 delay=0，且 Animated 引擎本身直接到目标，即无高度中间态、立即 Hidden。

### 48.3 测试、示例与证据

- 新增 `ant/uiux_menu_submenu_motion_test.go` 四组（package ant_test）：
  - `TestUIUXSidebarSubmenuExpandCollapseMotion`：320×400 侧栏，两子项下固定「底部条目」Y=44。点击展开后底部条目进入124（两行×40=80px）；记录到多个中间高度（首可见步44→44.887→46.865→…→123.897→124），首步0.89、峰值16.83，验证不是线性硬切并符合 MotionMid 的 EaseAntdInOut 曲线（测量帧后再起步）。收起 124→123.112→121.135→…→44.103→Hidden 回44，中间帧仍有子项文本供渐隐，Hidden 后 `HasText("收件箱")==false`、停稳后 `Animating()==false`。
  - `TestUIUXSidebarSubmenuMotionKeepsNestedState`：外层（受控）内嵌 `SidebarSectionCollapsible` 内层；展开内层→收起外层→重新展开外层，24帧 settle 后「深层条目」仍可见，证明未用 ui.Show 重建。
  - `TestUIUXSidebarSubmenuMotionReduceMotion`：先预悬停并等完颜色过渡隔离 MyGo 颜色边界；点击展开后4帧内无中间高度，底部条目直接44→84，收起3帧内 Hidden 且回44，不等待200ms。
  - `TestUIUXSidebarSubmenuMotionQuickReopenCancelsHide`：展开→收起→48ms内重新展开，停稳并 `Advance(300ms)` 后仍 open 且显示「收件箱」，验证旧 hideTimer 被取消。
- 临时离屏预览（ignored `.audit/r44-submenu-preview`，已删除临时测试）目检 collapsed / opening-mid / open / closing-mid / closed：展开中段文字按高度裁切、渐显且不溢出边缘；收起中段只留半透明内容；箭头与条目终态无误。临时预览测试已删除。
- 影响：`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；最终无 golden 变化（1556）、无导出 API 变化；静态门禁/lint/API/文档覆盖与全量 `go test ./... -count=1` 见本轮提交前日志。

### 48.4 仍保留 / 边界

- 展开/收起 body 保有 200ms 高度+透明度；首个用户展开在测量帧后起步约1帧。嵌套父级已经停稳时子展开即时跟随；若父级子展开同时发生，父目标仍可能继续用 Set 延伸动画（罕见），但终态正确。持久挂载的隐藏 inner 会占少量节点/内存，是保留嵌套状态的必要代价。
- Menu padding/icon margin/font-size 几何过渡仍缺；SubMenu 标题箭头翻转已由 §49 关闭、Alert 精确退场已由 §52 关闭。Notification 600ms/200ms 容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树与逐控件“交互 / 精致感”仍属旧 backlog。整体 goal 保持 active。

## 49. Round 41：Sidebar SubMenu 标题箭头纵向翻转动效（2026-12-26，goal round 41）

### 49.1 antd 6.7.2 对照

- `es/menu/style/index.js:68-107,315-333`：inline SubMenu 箭头是两个伪元素笔画 `.ant-menu-submenu-arrow::before/::after`。收起时伪元素各 `rotate(±45deg)` 拼成 ↓；`.ant-menu-submenu-open ... > .ant-menu-submenu-arrow` 时两条各换到 `rotate(∓45deg)` 并拼成 ↑，容器同时 `translateY(-menuArrowSize×0.2)`。箭头/笔画 `transform` 与 `opacity` transition 均 300ms，笔画 transform 用 `motionEaseInOut`。这是**两条斜线各转90°、视觉上箭头由∨合拢为横线再张成∧**的纵向翻转，不是把整只箭头平面旋转180°；其间也无渐隐换图标。
- 本库 Round 40 已补 inline SubMenu 内容区 200ms height+opacity，但标题右侧箭头仍 `ui.Show(isOpen, Icon(Up), Icon(Down))`：展开/收起瞬间换图标，无过渡。本轮补上 300ms 翻转，同时保持既有 Up/Down 终态（两头像素不变，golden 不变）。

### 49.2 实现

- `ant/sidebar.go::SidebarSection` 在标题构建前创建 `arrowFlip := ui.NewAnimated(1, internal.MotionSlow())`（300ms EaseAntdInOut）与 `lastOpen := open.Peek()`。`ui.Watch(open.Get, …)` 仅在值改变时执行：`arrowFlip.Jump(-arrowFlip.Peek())`，再 `arrowFlip.Set(1)`。触发器与 `ui.Show(isOpen, Up, Down)` 在同一 open 改动里切到目标图标；ScaleY 负值让目标图标先呈现上一朝向，随后纵向展开到恒等 ScaleY=1。收起时同理从 Up 镜像（ScaleY=-1）翻回 Down。终态 `arrowFlip=1`，所以 Up/Down 图标像素与 Round40 完全相同。快速反向时以当前 ScaleY 镜像接续，不重置为固定-1（中途视觉连续）。
- 图标外层 `ui.Box().Style(Width/Height t.Space(3), s.ScaleY(func() float32 { return arrowFlip.Get() }))`；保留原 Up/Down 的 `IconSizeDIP(t.Space(3))` 与 `TextTertiary` 色。`reduceMotion` 时 Animated.Set 直接到1，初始 `arrowFlip=1` 为恒等 ScaleY、无入场动画。中途 ScaleY 经过0时箭头合拢为一条横向细线，对应 antd 两笔画合拢的中间形态。
- 只改图标动效，不修改逻辑 Expanded/aria、颜色 hover、高度/透明度、嵌套 body 状态；不新增导出 API。未复刻 antd 的 -2px 容器位移和伪元素各自 CSS transform/anti-alias 路径（本库用等价 ScaleY，终态旧图标保留）；这是表现近似边界。

### 49.3 测试、示例与证据

- `ant/uiux_menu_submenu_motion_test.go` 追加 `TestUIUXSidebarSubmenuArrowFlipMotion`：空子项、程序改 open、无 hover 干扰，仅看标题箭头。初始不 Animating；展开后 96ms 中段图与收起/展开终态均不逐像素相同，300ms 级别停稳后与收起终态不同；收起 96ms 中段也不同，停稳后整图逐像素==初始 Down 图（恒等 ScaleY 还原）。同时验证切换确实创建动画而不仅是颜色/高度。
- 既有 `TestUIUXSidebarSubmenuExpandCollapseMotion` 的收起断言改为：内容200ms Hidden 后再等箭头300ms停稳（`menuSubmenuWaitUntil` 12帧），说明箭头比内容晚100ms结束；其余嵌套/ReduceMotion/快速重开三组分项测试通过。
- 临时离屏预览 `.audit/r45-arrow-preview`：closed、open-80ms（仍近向下）、open-160ms（两笔画合拢成横向细线）、open-240ms（向上）、opened；目检后已删除临时预览测试。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；golden 仍1556，无 API 基线变化。

### 49.4 仍保留 / 边界

- SubMenu 标题箭头翻转已补（ScaleY 等价纵向折叠，300ms EaseAntdInOut；不复刻 -2px 位移与两条伪元素笔画各自 transform）。Menu padding/icon margin/font-size 几何过渡仍未做；Notification 600ms 容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；Alert 精确退场已由 §52 关闭。整体 goal 保持 active。

## 50. Round 42：BorderBeam 旋转流光描边（2026-12-26，goal round 42）

### 50.1 背景与设计

- `ant/feedback_more.go::BorderBeam` 是本库自建的装饰控件（非 antd 组件），示例页一直称「渐变流光描边」，但旧 godoc 明写「简化：静态渐变，未做旋转动画」，旧 `TestBorderBeamRenders` 还断言 `FrameRequested()==false`。这正对应用户强调的“控件周围一圈边框动画”与精致感：主色→成功→警告的三色 conic 边框是静态的，没有“流”的感觉。
- 无 antd 上游规格可抄，本轮自定**每 3 秒线性顺时针转一整圈、无限循环**：原有渐变 stops 与主题语义色不变（0 primary accent / .35 success / .7 warning / 1 primary accent），不改内外层尺寸、描边宽度、圆角、内容布局。`ReduceMotion` 时完全退回此前的静态 conic（角度0），不创建循环、不请求帧。

### 50.2 实现

- 新增包内 `borderBeamPeriod = 3 * time.Second`，把原内联 Stops 提成 `stops` 切片复用。`BorderBeam` 的 `attrs`（Padding half line、Radius、BorderWidth/Color）不变。
- `!ui.Untrack(c.Preferences).ReduceMotion` 时：`turn := ui.Loop(borderBeamPeriod, ui.Linear)`（自带 RepeatForever 的 0→1 相位），通过 `style.Dynamic(func() style.Attr { return ui.BorderGradient(ui.ConicGradient{Stops: stops, Angle: turn.Get() * 360}) })` 每帧更新边框渐变的 conic 起点角；动态只重算该盒的边框样式，不重建子内容、不改布局。角度随相位递增，色段绕整圈顺时针移动。
- ReduceMotion 时仍走原来的 `ui.BorderGradient(ui.ConicGradient{Stops: stops})`（Angle 0），没有 `ui.Loop`、没有额外样式绑定。无新导出 API、无 API 基线变化。
- `samples/display/demo.go` 两条注册 Description 都更新为“旋转的渐变流光边框”，独立示例正文改“渐变每 3 秒旋转一圈”，保留颜色语义说明；另一示例页卡片/说明不变。

### 50.3 测试、示例与证据

- 更新 `ant/feedback_more_test.go::TestBorderBeamRenders`：初始仍渲染内容，且第一帧后 `FrameRequested()==true`（旧断言相反）；`Advance(750ms)+Frame` 后整图与初始不同（色段旋转四分之一圈）；再 `Advance(2250ms)+Frame` 仍请求帧（无限循环）。新建 Tester 并 `SetReduceMotion(true)` 后：不请求动画帧，`Advance(750ms)+Frame` 整图逐像素保持不变。
- 临时离屏预览（ignored `.audit/r46-borderbeam-preview`，临时测试已删除）保存并目检 `t750ms/t1500ms/t2250ms/t3000ms`：色段沿边框依次移动，四边颜色按主色/成功/警告循环；圆角处描边连续、无缺口，内层白底/内容不变。预览帧相对初帧仅边框像素变化（约880像素），内容与布局不动。
- 持续动画登记：`samples/typography/typography_test.go` 的 `infiniteMotion` 增加 `Display/锚点、瀑布流与边框流光`、`Display/渐变流光描边`；`samples/golden_test.go` 的 `animated` 与 `samples/animated_test.go` 的 `endlessAnimations` 同步登记中文 `数据展示/...` 同名两例。三处都是明确原因注释的单项白名单，不将“持续请求帧”检查放宽到其它示例。
- 预期 golden 更新：`display-15-{light,dark}-{standard,compact}.png`（“锚点、瀑布流与边框流光”内嵌 BorderBeam）与 `display-58-{light,dark}-{standard,compact}.png`（“渐变流光描边”独立页，同时改了示例正文）共8张；亮/暗标准紧凑目检，正文新句完整换行不裁切，边框色段位置因动画相位不同于旧静态图。`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过，总数仍1556，无其它示例变化。

### 50.4 仍保留 / 边界

- BorderBeam 仍是自建装饰非 antd 规格：3s/线性的周期与方向是本轮自定设计，不是 antd token；只旋转整圈 conic 渐变，不做多段拖尾、发光模糊、每段不同速度或方向/速度选项。`ReduceMotion` 保留原静态外观；主题/密度切换仍按既有重建机制。每帧经动态样式重算边框渐变角度，会比较整盒样式但不重建布局/子树；没有独立的 per-frame Painter 优化（实测只改边框像素）。
- Notification 600ms/200ms 列表容器高度、Menu padding/icon margin/font-size 几何过渡、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树及逐控件“交互 / 精致感”仍是旧 backlog；Alert 精确退场已由 §52 关闭；整体 goal 保持 active。

## 51. Round 43：Progress Circle 状态图标按 antd fontSize/fontSizeSM 比例（2026-12-26，goal round 43）

### 51.1 对照与缺口

- Round 39 把 Circle 中心文字与状态图标都按 `width×0.15+6` 缩放，并在 §47.4 登记后者仍是“与文字同字号”的边界。antd 6.7.2 `progress/style/index.js:275` 定义 `circleIconFontSize: token.fontSize / token.fontSizeSM em`，圆形 indicator 中 icon 才用这个倍率（`fontSize: token.circleIconFontSize`，同文件 `circleIconFontSize` 应用处）；text 仍是 `1em`。默认 fontSize=14/fontSizeSM=12，所以中心字号24时状态图标28 DIP（不是24）；Small 字号15时17.5 DIP（不是15）。
- 此前本库默认 120 圆成功/失败图标请求24 DIP（实测外接框20×16），Small 请求15 DIP（11×10）；图标相对圆环偏小约14%。线形 state badge 的字号/徽标（默认14/Small12）不受影响，本轮只改 Circle 的状态图标。

### 51.2 实现

- `ant/feedback.go::progressCircleIconSize` 改为 `font := progressCircleFontDIP(diameter) ; font × t.FontSize / internal.MinFont(12)`（t.FontSize<=0 回退14，避免除零/缺省）。默认 24×14/12=28 → 实测外接框22×18；Small 15×14/12=17.5 → 实测14×12；紧凑/自定义直径随之按同一倍率缩放（紧凑默认字体20、t.FontSize13 →21.67）。`progressCircleText` 仍用原 `progressCircleFontDIP` 不改。线形徽标与 Steps 不受影响。
- 没有新增导出 API。`ProgressSize` 的 godoc 里旧的“状态图标15px”说明同步改为 14/12 倍率与默认/Small 请求尺寸；`ProgressSizeDIP` 文档说明文字按 D×.15+6、图标再乘字体小号比例。

### 51.3 测试与证据

- `ant/uiux_progress_size_test.go::TestUIUXProgressSizeStatusIcons` 的 Circle 子测由“Small 比默认小”升级为精确像素外接框：默认 `(69,71)-(91,89)` 即22×18；Small `(43,44)-(57,56)` 即14×12（此前分别是20×16与11×10）。线形 badge 仍14/12。
- `TestUIUXProgressSizeCircle`（120/60直径与文字）、`TestUIUXProgressSizeDIPCircle`（数值/预设/紧凑/渐变等路径）及 `go test ./ant -count=1` 全通过。只更新 `feedback-05-{light,dark}-{standard,compact}.png` 4张：成功勾/失败叉变大但未超出圆轨、不挤压中心；目检亮暗标准/紧凑无裁切，生成后 `TestControlScreenshots` 通过，总数仍1556。无其它示例/文档文句变化。
- `api/ant.txt` 无变化（未增导出）；全量 `go test ./... -count=1` 与静态门禁/lint/API/文档覆盖见本轮提交前日志。

### 51.4 仍保留 / 边界

- MyGo Theme 无独立 fontSizeSM 字段，本库以 `internal.MinFont(12)` 为小号基准，compact t.FontSize=13 得到13/12倍率；antd compact 算法下的小号字号亦是12，故标准档精确对齐。图标先使用取整后的字号再乘倍率（避免非整数字体栅格化），自定义直径与 antd 的分数 em 可能有 <1px 的取整差。无 Tooltip、gapDegree/dashboard、成功/Steps 渐变等旧边界不变；Notification 容器高度、Menu padding/icon margin/font-size、ReduceMotion 引擎与 MyGo ghost 等旧 backlog 仍保持 active；Alert 精确退场已由 §52 关闭。

## 52. Round 44：Alert 关闭退场同步收束上下内边距（2026-12-26，goal round 44）

### 52.1 对照与缺口

- antd 6.7.2 `es/alert/style/index.js:78-89`：`.ant-alert-motion-leave` 的 transition 同时含 `max-height`、`opacity`、`padding-top`、`padding-bottom`、`margin-bottom`（300ms，`cubic-bezier(.78,.14,.15,.86)`）；`-leave-active` 对应 `maxHeight:0; marginBottom:0; paddingTop:0; paddingBottom:0; opacity:0`。`Alert.js:201-205` 的 `onLeaveStart` 用实测 `node.offsetHeight` 写 max-height；点击关闭时 `setClosed(true)` 与调用 `onClose` 同刻，Alert 自身的 CSSMotion 继续播退场（父组件同刻卸载才会截断）。另核对：`style/index.js` 基础 Alert 没有通用 `margin-bottom`，8px 只属于 `&-with-description .&-title`（`marginXS`，同文件98-103），banner 还显式归0，因此不能给 Alert 外盒补不存在的 margin。
- §37.1 已确认旧实现有 300ms 高度（MyGo 的 Collapse）+透明度退场。本轮探针进一步量到：关闭后标题 y 停在 33.00，直到被盒子从下方裁掉，因为上下内边距不在 Collapse 里。先尝试保留 `style.Exit(Collapse, Opacity)`、再给 Row 绑 `ui.Animated` 的上下内边距，逐帧轨迹与旧实现相同（退出影子不重跑这段动态样式）；故改为原地 live 动画、退场结束再移除节点。

### 52.2 实现

- `ant/feedback.go::Alert` 新增局部 `alertMotion = ui.Animation{Duration:300ms, Ease: internal.EaseInOutCirc}`（非导出）。顶部按原规则算 `padV,padH`（8/12 常规，20/24 with-description）。保留 `visible`，新增 `closing := ui.NewSignal(false)` 与 `padVAnim := ui.NewAnimated(padV, alertMotion)`；`ui.OnCleanup` 取消 `closeTimer`。
- Row 样式：`style.Dynamic` 返回 `style.Padding(padVAnim.Get(), padH)`（高度退场同时收束 padding-top/bottom，左右内边距不变）；另一个 Dynamic 在 closing 时返回 `Collapse(true)+Opacity(0)`，否则 `Collapse(false)+Opacity(1)`；`ui.Animate(&ui.Transition{Animation: alertMotion, Opacity:true})` 让这次 live 样式变更同时走 Collapse 与 Opacity 的 300ms EaseInOutCirc 轨道。`el.AccessHidden(closing)` 让退场当帧立即从无障碍树隐藏（仍绘制，Tester.Find 仍可读布局）。
- 关闭按钮：先 `if closing.Peek() { return }` 防重复；非 ReduceMotion 时 `closing.Set(true); padVAnim.Set(0)`，并用 `c.After(300ms, func(){ visible.Set(false) })` 在退场结束后才移出 `ui.Show` 分支；ReduceMotion 直接 `visible.Set(false)`，不建退场帧、不加 timer。`AlertOnClose` 仍点击当刻调用（同 antd），且只调用一次。
- 示例：`samples/feedback/demo.go` 的 `AlertDescDemo` / `AlertNoIconCloseDemo` 原先在 `AlertOnClose` 里立刻 `hidden.Set(true)`，会在同一事件里从父级卸载 Alert 而截断任何退场。改为 `c.After(300ms, func(){ hidden.Set(true) })`（后者补 `c := ui.Current()`），让占位文案在自身退场结束后出现。没有新增导出 API，无 API 基线变化。

### 52.3 测试、证据

- 新增 `ant/uiux_alert_exit_motion_test.go` 三组。`TestUIUXAlertCloseExitMotion`：8px Gap 的上下两条 Alert，点击关闭后同帧 `tt.Access()` 无标题、`HasText` 仍真、`FrameRequested` true，标题 y 开始低于 33.00；在 Tester 48ms 一档的帧序列中找到标题 y≤29.00 且下方提示 y≤57.48 的中间帧（仍在请求帧）；在途重复点关闭不重复回调；结束时提示移除、无剩余帧请求、下方提示停在 41.00、onClose 恰一次。`TestUIUXAlertCloseExitDescriptionPadding`：with-description 标题 45.00、描述 74.12，退场中间帧二者一起上移≥10px（20px 上内边距收束）且仍在绘制；结束后只剩 下方提示（y=33.00）。`TestUIUXAlertCloseReduceMotion`：SetReduceMotion(true) 后点击立即移除、不请求帧、onClose 一次。
- 更新 `ant/feedback_test.go::TestAlertVariantsAndClose`：点击后 300ms 内仍要求文本存在，`Advance(300ms)` 后才断言消失（旧断言依赖立即移除）。
- `go test ./ant -count=1` 通过。改动只影响关闭后的帧，初始渲染与旧实现逐像素一致：`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过、golden 总数仍1556、无新 golden 变化（未重拍任何图）。离屏日志/预览 `.audit/r48-alert-*` 显示默认标题 33.00→32.91→31.81→26.52→25.22；description 标题 45→28.79、描述 74.12→57.91；下方条目 77.48→…→41.00。静态门禁/lint/API 兼容/文档覆盖与 `go test ./... -count=1` 见收尾日志。
- 新增 `samples/feedback/alert_close_motion_test.go::TestAlertDemoCloseExitMotion`（with-description / no-icon-close 两子测）：点击关闭的同帧 Alert 仍在绘制并请求帧、100ms 时仍未移除、最终切到「提示已关闭」且不再请求帧，验证两个示例的延后卸载确实保住整段退场。

### 52.4 仍保留 / 边界

- 未做不存在的通用 margin-bottom 动画：antd 基础 Alert 为 0；with-description 的标题 margin-bottom 8px 也不在 `-leave-active` 的命中范围（该规则只作用根 Alert 的 padding/margin）。高度用 MyGo Collapse按比例裁切，而非把实测 max-height 写成固定像素；视觉时序同为 300ms EaseInOutCirc，padding 用 `ui.Animated` 显式驱动，同曲线同起止。
- 若调用方在 `AlertOnClose` 里同步卸载 Alert（或祖先），退场仍会被截断——这是调用方生命周期，当前没有 `AlertAfterClose` 可等（本轮未新增 API）；本库两个示例已改为延后 300ms 切换占位。`AlertOnClose` 当刻调用（同 antd）。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 53. Round 45：Mentions 候选行背景色 300ms ease 过渡（2026-12-26，goal round 45）

### 53.1 对照与缺口

- antd 6.7.2 `mentions/style/index.js:54-68`：`.ant-mentions-dropdown-menu-item` 声明 `transition: background-color ${motionDurationSlow} ease`（300ms、CSS `ease`）。`&:hover` 用 `controlItemBgHover`；`&-selected` 也取 `controlItemBgHover`。
- 本库之前只有 `style.Dynamic` 在 active 与 hover 间直接切换 `SelectionBg(t)` / `internal.FillSecondary(t)`，没有 `ui.Transition`：↑/↓ 移动键盘高亮或鼠标悬停候选行都硬切背景（读源码可确认没有过渡属性）。加过渡后的像素探针记录见 §53.3。本轮把它补齐。

### 53.2 实现

- `ant/feedback_more.go::Mentions` 的候选项 `ui.ButtonBase().Style(...)` 增加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`，位于 `style.Dynamic` 之前；其它字样/高度/圆角/内边距与 active 判定不变。`Colors` 覆盖变化的背景色（该项不改变文字/边框色，和只写 `background-color` 的 CSS 过渡等价）。
- 键盘高亮切换（`activeIdx`）与鼠标悬停（`style.Hover`）都会走同一 live 样式变化，因此分别得到 300ms `EaseCSS` 插值；高亮语义本身仍即时更新（无障碍状态不等动画）。无新增导出 API。

### 53.3 测试、证据

- 新增 `ant/uiux_mentions_motion_test.go::TestUIUXMentionsOptionColorTransition`：输入 `@张` 打开候选并等入场停稳；首项选中底与次项普通底必须不同。`KeyDown` 后 `FrameRequested` 为 true，原高亮项在按键首帧即非起/终态，48ms 后仍为另一个中间色且继续请求帧；再 300ms 回 `plain` 底色、新 active 项到 `activeColor`、无帧请求。随后 `Hover("张三")` 同样验证 `FrameRequested`、48ms 中间态和 300ms 稳定 hover 底色（不等于普通底色或中间色）。
- 探针实测：键盘换项时首项 `#e6f4ff → #e9f5ff → #f4faff → #fefeff → #ffffff`；悬停从 `#ffffff → #fefefe → #f4f4f4 → #f0f0f0`。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；初始候选外观不变，1556 张 golden 无变化。静态门禁/lint/API/文档覆盖与全量测试见收尾日志。

### 53.4 仍保留 / 边界

- 只补了候选行的背景色过渡；没有给 Mentions 增加 antd 的 disabled option、`loading`、`onSelect` 或自定义 option 节点等未移植 API。背景插值由 MyGo `Transition.Colors` 完成，RGB 中间值与浏览器合成可能有个别像素取整差。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 54. Round 46：Cascader 选项悬停背景 200ms 过渡（2026-12-26，goal round 46）

### 54.1 对照与缺口

- antd 6.7.2 `cascader/style/columns.js:56-68`：`.ant-cascader-menu-item` 声明 `transition: all ${motionDurationMid}`（200ms；没写 timing-function 即 CSS 默认 `ease`）。`&:hover` 背景 `controlItemBgHover`；`&-active:not(&-disabled)` 的底色 `optionSelectedBg`。
- 本库 `ant/cascader.go::renderCascaderColumns` 的候选项有 `s.Hover(s.Background(hoverBg))` 与 active 的 `SelectionBg(t)`，但没挂 `ui.Transition`，移入移出选项背景硬切。antd 的 `transition: all` 也覆盖 active 变色，但本库 `idx` 改变时外层 `ui.Dynamic` 会整列重建（`cascader.go:198`），节点不能保留做补间；本轮当时明确只补**悬停**。同列 active 过渡的边界随后由 §55 关闭。

### 54.2 实现

- `renderCascaderColumns` 的选项 `attrs` 增加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`，同时为动画字面量导入 `time`。悬停时只改变背景（`t.SurfaceHover`）；`Colors` 负责背景色插值，其它布局、圆角、文字样式、active 判定、disabled 行为不变。
- 选项仍由 `ui.Dynamic` 的列 builder 每次重建；悬停不改变 `idx`，所以选项节点保留、`s.Hover` 的状态变化触发颜色轨道。没有新增导出 API。

### 54.3 测试、证据

- 新增 `ant/uiux_cascader_motion_test.go::TestUIUXCascaderOptionHoverColorTransition`：点击触发器展开并等入场停稳；取「广东」行内 x≈55% 的纯背景像素（避开标签与右箭头）。初始须为 `#ffffff` 且无帧请求。`Hover("广东")` 后 `FrameRequested` 为 true，首帧已开始离开白；`Advance(32ms)` 得到另一个既非初始也非首帧的中间色并仍请求帧；再 200ms 到稳定 hover 灰 `#f5f5f5` 且停帧。`MoveTo(4,4)` 移出后同样有中间色，最终回初始白且停帧。
- 临时像素探针 `.audit/r50-cascader-probe.log`（探针已删）：`#ffffff → #fefefe → #f9f9f9 → #f6f6f6 → #f5f5f5`，请求帧直到稳定。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；初始候选外观未变，1556 张 golden 无变化。静态门禁/lint/API 兼容/文档覆盖与 `go test ./... -count=1` 见收尾日志。

### 54.4 仍保留 / 边界

- **同列 active 过渡已由 §55 关闭**（列改 keyed 保留、同列 active 走动态样式后，旧/新选中底同时 200ms 插值）。antd `transition: all` 还涵盖 fontWeight 等属性，MyGo 字体粗细不参与补间；本库文字色未随 active 变化。跨列/下钻到另一分支时仍换列重建，新列选项不继承旧列表中不存在节点的过渡。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 55. Round 47：Cascader 同列 active 路径颜色过渡（2026-12-26，goal round 47）

### 55.1 为什么改列结构

- §54.4 登记了边界：键盘 ↓/↑ 移动当前路径高亮或下钻后，`idx` 改变会让外层 `ui.Dynamic` 整列重建（`renderCascaderColumns` 顶部读取 `idx.Get()`），旧节点消失，新节点直接带选中底出现；已挂上的 200ms `Transition.Colors` 只能处理节点存活的样式变化，不能补“节点被换掉”的过渡。
- antd 中同一列的选项 `<li>` 节点保留，active 只是 class 变化，所以 `transition: all 200ms` 会让旧项选中底淡出、新项淡入。本轮把列改为按 key 保留，并把 active 从构建期布尔改为动态样式；下钻/换父分支仍按前缀换列（新节点理应直接呈现）。

### 55.2 实现

- `ant/cascader.go` 新增 `cascadeColumn{level int; prefix string; cur []CascaderNode}` 与 `cascadeColumns(nodes, pathIdx)`（复现原逐列循环：沿 `pathIdx` 的有效分支取 children，`prefix` 为父级下标路径字符串）；`ui.PopoverBase` 内层不再是 `ui.Dynamic`，改为 `ui.For(func() []cascadeColumn {...}, key = strconv.Itoa(level)+":"+prefix, row = renderCascadeColumn(...))`。原 `renderCascaderColumns` 整个删除，重建逻辑拆到 `renderCascadeColumn(t, nodes, col, idx, open, path, cfg)`。
- `ui.For` 对同 key 且 item 深等价的列保留节点：`idx` 仅移动同列 active 时，列 0 的 key（"0:"）与 `cur` 都不变；其它列按父前缀重新键控。`renderCascadeColumn` 内：
  - 列右侧 1px 分隔线改为 `s.Dynamic`，读 `idx.Get()` 判断当前 active 节点是否有 children；同列 active 移动时无须重建列即可增删分隔线。
  - 选项底色改为 `s.Dynamic`：读 `idx.Get()` 计算 `active`；`active` 时 `SelectionBg(t)`（hover 同样维持），否则 hover 用 `t.SurfaceHover`；disabled 仍不挂 hover。原来挂上的 200ms `EaseCSS` `Transition.Colors` 保留，于是旧/新 active 底色同时插值；hover 的 200ms 过渡也保留。
  - 选中字重由构建期条件改为 `s.FontWeight(func() s.Weight { active ? s.Semibold : s.Regular })`，语义即时切换（字重不参与 CSS 可插值属性补间）；文字色仍为 `t.Text`（antd 选中色变化未移植）。
  - 点击回调、下钻 `idx.Set(next)`、叶子 `open.Set(false)` / `path.Set(nextPath)` / `onChg` 的原逻辑与顺序不变。
- 无新增导出 API。`ui.For` 自带的按 key 复用只改变列节点的生命周期，不改变布局、间距、焦点、语义。

### 55.3 测试、证据

- 新增 `TestUIUXCascaderActivePathColorTransition`（`ant/uiux_cascader_motion_test.go`）：`Tab` 后 `↓` 打开并高亮浙江，候选项与入场停稳；随后再按 `↓` 使 active 移到广东。断言 `FrameRequested` true；首帧浙江底既非选中蓝也非普通白，广东底也非白/蓝；`Advance(32ms)` 后两者继续为新的中间色且仍请求帧；再 `Advance(200ms)` 旧项回到普通白、新项到选中蓝，`FrameRequested` false。hover 测试提取 `cascaderOptionPoint` 共用采样点。
- 探针 `.audit/r51-cascader-active-probe.log`（临时测试已删）：浙江 `#e6f4ff→#ebf6ff→#f7fcff→#ffffff`；广东 `#ffffff→#fafdff→#eef7ff→#e6f4ff`。既有 9 组 Cascader 测试（列度量、键盘导航、选值/重选、禁用、触发器开合、option 高度按 Size 等）全部通过；`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过，初始外观与 1556 张 golden 无变化。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 55.4 仍保留 / 边界

- 跨列/下钻后新出现的列选项没有旧节点，直接呈现；本库只补同列旧/新 active 的状态过渡。antd `transition: all` 的 `fontWeight` 等离散属性不补间，文字色也保持 `t.Text`。列分隔线宽度为 1px 的显隐，尚未做 border 的逐帧过渡。
- Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、ReduceMotion 引擎对颜色等其它属性边界、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”仍是旧 backlog；整体 goal 保持 active。

## 56. Round 48：Form 校验说明 Enter/Exit 100ms 动效（2026-12-26，goal round 48）

### 56.1 对照与缺口

- antd 6.7.2 `form/style/explain.js` 的 `genFormValidateMotionStyle`：help 容器 opacity `motionDurationFast`(100ms) `motionEaseInOut`；help item 有 `overflow:hidden` 并 `transition: height 100ms ease-in-out, opacity 100ms ease-in-out, transform 100ms ease-in-out !important`；enter/appear 从 `translateY(-5px); opacity:0` 到 `translateY(0); opacity:1`，leave-active 回到 `translateY(-5px)`。
- 本库 `ant/form.go::FormItem` 的动态消息（`FormItemValue` + `Rules` / `Required` / `Depends`）只用 `ui.Show(errMemo.Get()!="", error, help)` 直接换分支：错误出现/修正时整条高度、文字出现和消失都硬切，没有 enter/exit 过渡；静态 `FormItemErrorText` / `FormItemHelp` 不变，本轮不需动。

### 56.2 实现

- `FormItem` 的 `messages` 前新增局部 `explainMotion = ui.Animation{Duration:100ms, Ease:internal.EaseAntdInOut}` 与 `explainHidden()`（返回 `Opacity(0)`、`Collapse(true)`、`Pose(Transform{Y: -t.Space(1.25)})`，标准档 5px）。
- 动态分支的错误 Text 与帮助 Text 都加 `ui.Animate(&ui.Transition{Animation: explainMotion, Opacity:true, Pose:true})` 及 `s.Enter(explainHidden()...)` / `s.Exit(explainHidden()...)`。MyGo 的 Transition 总把 `propCollapse` 计入属性，于是 Collapse 高度过渡 + 透明度 + 上移位移同时 100ms；错误仍保留 `Role(ui.RoleAlert)` live region，帮助/错误的 `Description` 关联、touched 门控、Invalid 描边逻辑不动。
- 默认使用 `t.Space(1.25)` 表达 antd 固定 `-5px`，随密度档缩放（紧凑档小于 5px）；`form.go` 新增 `time` import。无新增导出 API。

### 56.3 测试、证据

- 新增 `ant/uiux_form_explain_motion_test.go` 两组：
  - `TestUIUXFormExplainEnterExitMotion`（无 help）：`name` 从 `"x"` 清空触发 touched；错误出现时同帧 `HasText`/`FrameRequested`、首帧字段下方内容 y 从 90.48 开始下移（91.19）；随后 8 轮帧序列有 106.76 的中间高度并最终稳定在 110.32（>初始+15），错误文字 y 在入场偏上位置 80.86 → 落位 82.48（-5px translate）；约 100ms 后停止请求帧。修正为 `"abc"` 后错误立即离开文本树、下方内容 110.32→109.60→94.04 中间高度→90.48 回到初始，再停帧。
  - `TestUIUXFormExplainSwapMotion`（有 help）：错误出现时 help 立即让位，错误文本 y 92.93 → 84.42 → 82.48 经中间位置落位，之后停帧；修正后 help 回来，help y 84.42 → 82.48，回位到初始 y（82.48），结束停帧。
- `go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；错误/帮助只在交互后出现，初始渲染与 1556 张 golden 无变化（未重拍）。全部既有 Form 校验/touched/Rules/Depends/Invalid/模板测试通过。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 56.4 仍保留 / 边界

- 只动画动态错误/帮助条目的 Enter/Exit；静态 `FormItemErrorText` / `FormItemHelp` 与同为动态分支内“错误文案从 A 变成 B（条件仍为真）”只即时换文字，不重新进入。未单独做 antd `.ant-form-item-explain` 外层容器的 opacity 过渡（本库条目自身已过渡 opacity）。`-5px` 用 `t.Space(1.25)` 随密度缩放，紧凑档与 antd 固定像素略有差。
- MyGo 的 ReduceMotion 只让 Collapse/Pose 等“moves”属性直达，opacity 仍平滑（既有引擎边界）；本轮未给 explain 增加额外 ReduceMotion 分支。Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 57. Round 49：Steps 可点击悬停反馈 300ms 颜色过渡（2026-12-26，goal round 49）

### 57.1 对照与缺口

- antd 6.7.2 `steps/style/index.js:82-85`：`item-title, item-subtitle, item-content, item-rail { transition: all ${motionDurationSlow} }`（300ms，未写 timing-function → CSS 默认 `ease`）；`style/icon.js:32` 对 item-icon 声明 `background-color / border / color / inset / transform` 300ms。可点击步骤 hover 时标题/描述主色、图标底/边框、编号文字换色都由 CSS 过渡。
- 本库 `ant/steps.go` 此前没有 `ui.Animate`：可点击非当前步的 `GroupHover`（图标背景/描边、编号色、title/content 色）全部硬切；本轮只关闭这个悬停状态路径。当前步骤变化（`current.Set`）仍由 `ui.Dynamic` 重建整段 Steps，状态切换的 300ms 过渡当时尚未做（见 §57.4；已由 Round 76 §84 补齐）。

### 57.2 实现

- `ant/steps.go` 新增包级 `stepColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（并导入 `time`）— 对齐 antd 省略 timing-function 时的 CSS `ease`。
- `stepsIcon` 的图标基础 Style 追加入 `ui.Animate(&ui.Transition{Animation: stepColorMotion, Colors: true})`：`GroupHover` 改动的 `Background` / `BorderColor` 走 300ms 插值。编号的 `numAttrs` 在可点击悬停分支中同样附上该 `Transition Colors`，编号文字颜色平滑过渡。
- `stepsTextHover` 返回的 hover attrs 加 `ui.Animate(&ui.Transition{Animation: stepColorMotion, Colors: true})`；所有 title/content 调用点自动得到平滑文字色。该 helper 在无 `onChange` / disabled / active 时仍返回 nil，不改变原 hover 适用范围；`SubTitle` 与 rail 未参与 hover 变色，本轮不改它们的样式。
- 布局、圆角、字重、点击 Wave（稳定 host）、可用性与 API 均不变；`Colors: true` 只负责颜色轨道，不新增位移/border 宽度补间。无新导出 API。

### 57.3 测试、证据

- 新增 `ant/uiux_steps_motion_test.go::TestUIUXStepsHoverColorTransition`：三步 `StepsClickable`（current=0），取第二步可点击项 bounds、其图标内部底点与第二步标题最暗像素。初始标题 `#8c8c8c`、图标底 `#f5f5f5`、无帧请求。`Hover("第二步")` 后 `FrameRequested` true 且首帧标题已离开灰；随后按 16/32/100/200ms 逐段取样，标题 `8c8c8c → 898d90 → 7c8ea4 → 6292cc → 4495f8 → 4096ff`，图标底 `f5f5f5 → e9f1f7 → d4e9fb → bde1fe → bae0ff`，中间样本均不同于首帧/终态，结束后停帧。`MoveTo(714,210)` 移出后再次请求帧，16ms 有中间色，再 300ms 精确回到初始标题/图标色并停帧。
- 既有 `TestUIUXNavigationStepsClickableHover`（悬停曲线/恢复等待色）仍通过；`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过，静态基线 1556 张无变化。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 57.4 仍保留 / 边界

- **本轮只补了可点击步骤的 hover 颜色过渡**。当时 `current` 信号改变时 Steps 仍整段 `ui.Dynamic` 重建，图标/连接线/文字色状态切换仍即时；antd `transition: all` 对其余状态变化（以及 subtitle/rail、transform/inset）的补间未迁移。其中 current 切换的图标/标题/详情/rail 颜色已由 Round 76（§84）用持久 `stepMotion` 补齐；titleBelow/dot 的 overlay rail 已由 Round 77（§85）补齐；dot 尺寸、icon transform/inset 几何仍未迁。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，颜色仍会平滑（既有边界）。Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 58. Round 50：Table 数据行悬停底色 200ms 过渡（2026-12-26，goal round 50）

### 58.1 对照与缺口

- antd 6.7.2 `table/style/index.js:114-116` 给 `tbody > tr > th/td` 声明 `background-color` 与 `border-color` 各 200ms（无 timing-function → CSS 默认 ease）；表头 th 也有 background-color 200ms ease。行悬停时 `rowHoverBg = colorFillAlterSolid`（与表头同 FillAlter），行底色应由白平滑过渡到 #fafafa。
- 本库 `ant/table.go` 数据行（普通路径与限高虚拟化 `ui.List` 路径）只有 `style.Hover(style.Background(internal.FillAlter(t)))` 和选中行 `SelectionBg` 的 When 分支，没有 `ui.Transition`，悬停/选中背景瞬时切换。

### 58.2 实现

- `ant/table.go` 新增包级 `tableColorMotion = ui.Animation{Duration:200ms, Ease:internal.EaseCSS}`（导入 `time`）。普通数据行在 `rowEl.Style(rowStyle...)` 之后追加 `ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true})`；`ui.List` 限高虚拟化的行 Style 同样加该 Transition。
- 只追加颜色过渡，不改行高/分隔线/选中判定/排序/固定列/表头样式。`Colors` 覆盖行级 `Background` 变化（白→FillAlter→BgHoverColor(selected) 等）、因行 Transition 也在选中态变化时生效（与 antd td background-color 过渡一致）。表头、filter dropdown 等其它 Table CSS transition 未迁，见 §58.4。无新导出 API。

### 58.3 测试、证据

- 新增 `ant/uiux_table_hover_motion_test.go::TestUIUXTableRowHoverColorTransition`（800×340，Table「部门/人数」，两行）：在宽列空白点 x=500 取行背景。初始行底 `#ffffff`、表头 `#fafafa`、无帧请求。`Hover("平台研发")` 后 `FrameRequested` true，首帧 `#fefefe`；逐帧采样出现 `#fcfcfc` 等中间色，最后到 `#fafafa`（等于表头 FillAlter）且停帧。`MoveTo(4,330)` 移出后首帧 `#fbfbfb`，继续过 `#fdfdfd` 回 `#ffffff` 并停帧。中间样本均不同于起/终态。
- 既有 `TestTableRowHoverMatchesHeaderFill` 在同帧断言前加 `Advance(300ms)+Frame`（原来只等 `Frame()` 就比终态，加入真实 200ms 过渡后首帧中间色不再等于头底）；`TestTableSelectedRowHover` 仍通过。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过；静止外观不变、1556 张 golden 无变化。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 58.4 仍保留 / 边界

- 只覆盖数据行 hover 的 200ms 底色（普通与限高 `ui.List` 行均挂属性；自动化像素验证只做了普通行）。antd Table 的 filter 下拉 all 300ms、fixed 阴影等尚未迁移；expand 图标 300ms ease-out 旋转已由 Round 75（§83）补齐；可排序表头的 background-color 200ms 过渡已由 Round 65（§73）补齐（普通表头没有状态色变化）；自定义列背景/行状态导致的其它 CSS transition 也未逐项对齐。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 59. Round 51：Tree 节点悬停/选中与 switcher 悬停颜色过渡（2026-12-26，goal round 51）

> **更正（Round 54，§62）：** 本节当时把 Tree 整行 hover 当作 `FillSecondary #f0f0f0`、switcher hover 当作 `SurfaceHover #f5f5f5`；核对 antd alias 后两者正好相反：Tree `nodeHoverBg = controlItemBgHover = colorFillTertiary`（`#f5f5f5`），`switcher:hover:before` 的 `colorBgTextHover = colorFillSecondary`（`#f0f0f0`）。Round 54 已对调修正并更新像素断言；下文 §59.3 的旧数值仅保留为历史记录。

### 59.1 对照与缺口

- antd 6.7.2 `tree/style/index.js:293` 的 `node-content-wrapper` 声明 `transition: all 200ms`（未写 timing-function → CSS 默认 `ease`）：hover 的 `nodeHoverBg` 与选中的 `nodeSelectedBg`（本库对应内层标题胶囊 `SelectionBg`）都由 CSS 补间；`:231` 的 switcher 声明 `transition: all 300ms`，hover 底（本库 `SurfaceHover`，与整个行 hover 的 `FillSecondary` 不同）也是 300ms 渐变。
- 本库 `ant/tree.go` 此前外层 Row 的 `s.Hover(Background(FillSecondary))`、内层标题胶囊的 `s.When(selected==k, Background(SelectionBg))`、switcher 的 `Hover(Background(t.SurfaceHover))` 都没有 `ui.Transition`，悬停与选中背景硬切。本轮只补这些状态颜色路径。

### 59.2 实现

- `ant/tree.go` 新增包级变量 `treeNodeColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}` 与 `treeSwitcherColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（`time` 原本已导入）。
- 树节点整行 Row 的 Style 追加 `ui.Animate(&ui.Transition{Animation: treeNodeColorMotion, Colors: true})`：行 `Hover(FillSecondary)` 底色 200ms 插值。
- 内层标题胶囊（含 `When(selected==k, Background(SelectionBg))` 的 Row）同样追加 200ms `Colors`：程序或点击切换 `TreeSelected` 时，旧胶囊淡出、新胶囊淡入同时发生。
- switcher 的基础 Style 追加 `ui.Animate(&ui.Transition{Animation: treeSwitcherColorMotion, Colors: true})`：其 `Hover(SurfaceHover)` 300ms 插值。不改变 switcher 命中区、展开/选中语义、行高、缩进或布局；无新导出 API。

### 59.3 测试、证据

- 新增 `ant/uiux_tree_motion_test.go` 两组（440×260 Tester；Column padding24 width380；Tree 研发中心(rd)→前端组(fe)/后端组(be)、产品部(pm)；`TreeDefaultExpand`、`TreeSelected(sel)` 初始 `fe`、`TreeOnSelect` 空回调）。Access `后端组` 的 TreeItem bounds 为整行 `{X:24,Y:80,W:332,H:28}`。
- `TestUIUXTreeHighlightColorTransitions`：① 行 hover 采样 `X+W-8`、行中心纯行底：初始 `#ffffff`、无帧请求；`Hover("后端组")` 后 `FrameRequested`，首帧 `#fcfcfc`，随后 `#f5f5f5 → #f1f1f1 → #f0f0f0`（FillSecondary），停帧并出现中间色。② `MoveTo(4,250)`、`Advance(400ms)` 稳定后 `sel.Set("be")`：旧选中胶囊（`fe`）`#e6f4ff → #e8f5ff → #f4faff → #fbfdff → #feffff → #ffffff`；新选中胶囊（`be`）`#ffffff → #eff0f1 → #eaf2f8 → #e8f4fd → #e7f4ff → #e6f4ff`，终态正确、停帧。胶囊纯底采样点为行 X+56、y 为各级行中心（避开文字）。
- `TestUIUXTreeSwitcherHoverColorTransition`：研发中心 TreeItem 内 (`X+2`, 行中心) 采样；`MoveTo` 到 switcher 后 `FrameRequested`，采样含中间色，最终 `#f5f5f5`（SurfaceHover）并停帧；`MoveTo(4,250)`、400ms 后精确回白且无帧请求。
- 探针时序日志 `.audit/r55-tree-probe*.log`（临时 `ant/r55_tree_probe_test.go` 已删除）。既有 Tree/TreeSelect 测试无需改动：`go test ./ant -count=1` 通过；`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过（1556 张 golden 无变化）。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 59.4 仍保留 / 边界

- 只迁 `Colors`（行 hover 200ms、标题胶囊 hover/selected 背景 200ms、switcher hover 底 300ms）；antd `transition: all` 的其它属性未迁：树根 `background-color` 300ms（`tree/style/index.js:71`）无对应动态状态，switcher 箭头 `transform` 300ms 也没做（本库仍用 `ui.Dynamic` 在 `Right`/`Down` 图标间切换，未做旋转补间）。树展开/收起内容布局过渡未做；数据/结构变化仍按原逻辑重建。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition 未迁（§58.4）；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 60. Round 52：Transfer 列表项状态色 300ms 过渡与已选 hover 底色修正（2026-12-26，goal round 52）

### 60.1 对照与缺口

- antd 6.7.2 `transfer/style/index.js:170-175` 的 `list-content-item` 声明 `transition: all 300ms`（未写 timing-function → CSS 默认 `ease`）；`:197-208` 规定 hover=`controlItemBgHover`、checked=`controlItemBgActive`、checked:hover=`controlItemBgActiveHover`。
- 本库 `ant/transfer.go` 的行此前没有 `ui.Transition`：`s.Hover(Background(SurfaceHover))` 与 `s.When(picked, Background(SelectionBg), Hover(Background(SelectionBg)))` 都硬切。并且选中行 hover 仍保持 `SelectionBg #e6f4ff`，与 antd `controlItemBgActiveHover`（本库同源 `BgHoverColor(t,t.Accent)`=`#bae0ff`，Table 选中 hover 已用）不一致，是同一状态路径上的静态色差，本轮一并修正。

### 60.2 实现

- `ant/transfer.go` 新增包级 `transferItemColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（`time` 原本已导入）。
- 列表行 `rowAttrs`（`ui.ButtonBase().Style(rowAttrs...)`）追加 `ui.Animate(&ui.Transition{Animation: transferItemColorMotion, Colors: true})`：行 hover 白→SurfaceHover；选中 `When` 白→SelectionBg；取消选择回白；以及已选行 hover 选中底→ActiveHover，全部 300ms 插值。
- 选中行 `When` 分支的 hover 色由 `SelectionBg(t)` 改为 `BgHoverColor(t, t.Accent)`（antd `controlItemBgActiveHover` / `colorPrimaryBgHover`，与 §58 Table 选中 hover 同源），并更新注释。行高、padding、复选框、搜索、全选、移动/`right` 信号语义均未改；无新导出 API。

### 60.3 测试、证据

- 新增 `ant/uiux_transfer_motion_test.go::TestUIUXTransferListItemColorTransitions`（560×340 Tester；`Transfer(right, A/B/C)`，right 初始为空）。Access `候选 B` RoleButton 的整行 bounds 为 `{X:1,Y:73,W:178,H:32}`；在行右侧纯底点 (163,89) 采样（探针扫描 x=103..163 均为白）。
- ① 未选行 hover：初始 `#ffffff`、无帧请求；`MoveTo` 后 `FrameRequested`，首帧 `#fefefe`，随后 `#fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5`（SurfaceHover/controlItemBgHover）并停帧；`MoveTo(4,330)`、`Advance(500ms)` 后精确回白且无帧请求。
- ② `Focus("候选 B")` 后 `KeySpace`（不移动指针，避免 hover 叠加）：首帧 `#fcfeff`，随后 `#f4faff → #edf7ff → #e9f5ff → #e7f4ff → #e6f4ff`（SelectionBg），停帧。③ 再按 Space 取消选择：首帧 `#e9f5ff`，随后 `#f1f9ff → #f8fcff → #fcfeff → #feffff → #ffffff` 回白，停帧（测试只断言中间色存在与终态，不锁死每一帧）。④ 重新勾选后 `MoveTo` 已选行：`#e6f4ff → #e1f2ff → #d2ebff → #c6e6ff → #bfe2ff → #bce1ff → #bae0ff`（controlItemBgActiveHover）停帧；移出 500ms 后回 `#e6f4ff`，仍为勾选态。
- 探针日志 `.audit/r56-transfer-probe*.log`（临时 `ant/r56_transfer_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1` 通过（1556 张 golden 无变化）；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 60.4 仍保留 / 边界

- 只迁列表项 `Colors` 300ms（hover / checked / checked:hover / 取消）；antd `transition: all` 中的布局类属性不随结构/尺寸变化补间，搜索过滤导致的行增删（`ui.Dynamic`）没有 enter/exit 动画；Transfer 的按钮、头部下拉菜单（已有 §51 前 `menuColorMotion`）等路径未改。
- MyGo ReduceMotion 引擎仅让 moves 属性直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Tree 箭头旋转/树根背景等边界（§59.4）；Table 表头 th/其它 transition（§58.4）；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 61. Round 53：Tree switcher 箭头 300ms 旋转过渡（2026-12-26，goal round 53）

### 61.1 对照与缺口

- antd 6.7.2 `tree/style/index.js:18-24` 对 `.tree-switcher-icon svg` 声明 `transition: transform 300ms`（未写 timing-function → CSS 默认 `ease`）；`:252-254` 在折叠态把同一枚向下箭头 `transform: rotate(-90deg)`，展开时回到基础朝向。§59.4 已登记本库仍用 `ui.Dynamic` 在 `Right` / `Down` 两枚图标间硬切换，没有旋转补间。
- 本库现改为与 Collapse 箭头相同的做法（Round 早期已把 Collapse 的 `Down/Right` 硬切换成统一 `Right` + Rotate + Pose）：常驻同一枚 `Right` 图标，折叠 0°（保持原 Right 静态字形）、展开顺时针 90°（原 Down 朝向），旋转由 `Transition{Pose:true}` 补间。

### 61.2 实现

- `ant/tree.go` 的包级动效变量新增 `treeSwitcherArrowMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`。
- 分支 switcher 内删除 `ui.Dynamic(func(){ arrow := Right; if r.Expanded() { arrow = Down }; Icon(arrow,...) })`，改为同一 `Icon(Right, IconSizeDIP(t.Space(3)), IconColor(internal.TextTertiary(t)))`：`s.Rotate(func() float32 { if r.Expanded() { return 90 }; return 0 })` + `ui.Animate(&ui.Transition{Animation: treeSwitcherArrowMotion, Pose: true})`。旋转作用于 12px 图标本身，Pose 只改变绘制位置，switcher 24px 命中区、28px 行高、缩进/布局与展开/选中语义都不变；无新导出 API。ReduceMotion 下 MyGo 的 Pose 直接到位（既有引擎行为）。

### 61.3 测试、证据

- 新增 `ant/uiux_tree_arrow_motion_test.go::TestUIUXTreeSwitcherArrowRotation`（440×260 Tester；Column padding24 width380；Tree 研发中心(rd)→前端组(fe)/后端组(be)、产品部(pm)；`TreeExpanded(open)` 初始 `ui.NewSet("rd")`、`TreeSelected(sel=fe)`，不依赖 default expand）。研发中心 TreeItem bounds `{X:24,Y:24,W:332,H:28}`，取 switcher 槽 rect `(24,24)-(48,52)` 做帧 diff。
- `open.Toggle("rd")` 折叠：`FrameRequested`；`Advance(100ms)+Frame` 后仍请求帧，mid 与初始/final 都不同；`Advance(400ms)+Frame` 后停帧，final 与初始不同（90°→0°）。再 `Toggle("rd")` 展开：`FrameRequested`，100ms mid 与折叠终态/展开初始都不同，400ms 后停帧且与初始 `motionDiffRect == 0`（逐像素回到 90° 状态）。全程未移动指针，不含 hover 色干扰。
- 静态基线：展开箭头由旧 `Down` 字形改为 `Right` 旋转 90°，与旧图仅箭头抗锯齿像素不同。重新生成并目检 4 个 Tree 示例 × 4 主题组合共 16 张 golden：`extra-01`（树形控件）、`extra-25`（默认展开树）、`extra-26`（受控展开树）、`extra-45`（受控展开集合）。像素 diff 32–105 px/张，变化区域只在各级箭头槽（x17–56，y 对应各分支行），无文字/布局变化；其余 1540 张不变。第一次 `TestControlScreenshots` 报这 16 张不一致，更新后重跑通过（1556 张）。
- `go test ./ant -count=1` 通过；探针日志 `.audit/r57-tree-arrow-probe*.log`（临时探针已删）。静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 61.4 仍保留 / 边界

- 树根 `background-color` 300ms（`tree/style/index.js:71`）仍无动态状态未迁；`transition: all` 的其它属性（节点 wrapper 的 border/line-height 等）与展开/收起内容布局过渡未做。展开箭头改用 RightOutlined 旋转 90°（与 Collapse 一致），不是 antd Tree 默认的 Caret/Outlined Down 字形，但视觉近似，静态 golden 已目检仅箭头抗锯齿差异。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps hover 与 current 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）；Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 62. Round 54：TimeInput 时间格 200ms 背景过渡与 hover 静态色更正（2026-12-26，goal round 54）

### 62.1 对照与缺口

- antd 6.7.2 `date-picker/style/panel.js:478-497` 的 `time-panel-cell-inner` 声明 `transition: background-color 200ms`（未写 timing-function → CSS 默认 `ease`）；hover 取 `cellHoverBg = controlItemBgHover = colorFillTertiary`（亮色 `#f5f5f5`），selected 取 `controlItemBgActive`（`#e6f4ff`）。
- 本库 `ant/picker.go` 的 `TimeInput` 小时 / 分钟选项（`buildColumn`）是 `ui.Box` + `s.Dynamic` 在 `Background(SelectionBg)` 与 `Hover(Background(...))` 间直接切换，没有 `ui.Transition`；且 hover 使用了 `internal.FillSecondary`（`#f0f0f0`）而非 antd `controlItemBgHover`。核对 token 时还发现 Round 51 的 Tree 两个 hover 色也对调了。
- antd alias 确证：`controlItemBgHover = colorFillTertiary`（本库 `t.SurfaceHover`，`#f5f5f5`）；`colorBgTextHover = colorFillSecondary`（本库 `internal.FillSecondary`，`#f0f0f0`）。Tree `nodeHoverBg = controlItemBgHover`（行 `#f5f5f5`），`switcher:hover:before` 用 `colorBgTextHover`（`#f0f0f0`）。Round 51 把两者写反；TimeInput 时间格 hover 沿用了 `FillSecondary`，同样应改 `#f5f5f5`。

### 62.2 实现

- `ant/picker.go` 新增包级 `pickerCellColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`；`TimeInput` 的每个 HH/MM 选项 Box Style 追加 `ui.Animate(&ui.Transition{Animation: pickerCellColorMotion, Colors: true})`，`s.Dynamic` 返回的选中/悬停背景变化走 200ms 插值。hover 分支 `internal.FillSecondary(t)` 改 `t.SurfaceHover`（antd cellHoverBg=controlItemBgHover）。面板 slide、键盘滚动 reveal、选中语义不变；无新 API；只有 HH/MM 自绘时间格，日期/日历仍走 MyGo 原生选择层，不在本轮范围。
- `ant/tree.go` 静态色更正（无布局/行为改动）：节点行 `s.Hover(Background(internal.FillSecondary(t)))` → `s.Hover(Background(t.SurfaceHover))`（nodeHoverBg=controlItemBgHover=`#f5f5f5`）；switcher `s.Hover(Background(t.SurfaceHover))` → `s.Hover(Background(internal.FillSecondary(t)))`（colorBgTextHover=`#f0f0f0`）。注释一并更正。`ant/uiux_tree_motion_test.go` 两个测试增加精确终态断言（行 `f5f5f5`、switcher `f0f0f0`），原中间色断言保留。

### 62.3 测试、证据

- 新增 `ant/uiux_time_cell_motion_test.go::TestUIUXTimeInputCellColorTransitions`（640×580 Tester；Column padding24 width600 height500；`TimeInput(tm=2026-11-27 14:30, AriaLabel("开始时间"))`）。点时钟按钮打开面板、等 slide 稳定；小时选项 bounds 宽 60 高 32，取右侧 x+W-10 纯底点（探针确认 30px 内无字形）。
- `Key(0, ui.KeyDown)` 后 `tm.Hour` 14→15、`AccessSelected` 随之为 15；列表 reveal 滚动 32px（14 由 y129→y97，15 由 y161→y129，采样必须按滚动后的 bounds 重取）。旧 14：`#e6f4ff → #e8f5ff → #f4faff → #fbfdff → #feffff → #ffffff`；新 15：`#ffffff → #fdfeff → #f1f9ff → #eaf6ff → #e7f4ff → #e6f4ff`；逐帧 `FrameRequested`，停帧。未选 16 hover：`#ffffff → #fdfdfd → #f8f8f8 → #f6f6f6 → #f5f5f5`（controlItemBgHover/SurfaceHover），移出 500ms 回白且无帧请求。
- 更正后 Tree 复测（临时探针，已删）：行 hover `#ffffff → #f8f8f8 → #f6f6f6 → #f5f5f5`，switcher hover `#ffffff → #f4f4f4 → #f1f1f1 → #f0f0f0`，均经中间色并停帧；两个既有动画测试通过。探针日志 `.audit/r58-*`（临时 `r58_*_probe_test.go`、`r58_tree_reprobe_test.go` 已删）。
- `go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态无 hover 的 golden 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 62.4 仍保留 / 边界

- 只迁 `TimeInput` HH/MM 单元格的 `Colors`；antd 时间面板其它 transition（列 background、date cells、header button color 等）与 `DateInput` 原生选择层未做；TimeInput 输入区 caret/原生焦点会保持 `FrameRequested`（`Animating()==false`），测试只在过渡段判帧，不把它当作动画。Tree 静态色按 §62.1 已更正；§59 的相关旧数值以本节更正为准。（Round110 §118 已补 DateInput / TimeInput / DateRangeInput 输入区的 outlined focus ring 与 200ms 过渡；面板内部其它 transition 仍如前。）
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）、Menu padding/icon margin/font-size 几何过渡、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 63. Round 55：Upload 上传区/列表行 hover 300ms 颜色过渡与 Dragger hover 色更正（2026-12-26，goal round 55）

### 63.1 对照与缺口

- antd 6.7.2 `upload/style/dragger.js:18` 给 `.ant-upload-drag` 声明 `transition: border-color 300ms`（未写 timing-function → CSS 默认 `ease`），`:36-41` hover/`-hover` 描边取 `colorPrimaryHover`；`picture.js:103` 给 picture-card 上传格（select）声明 `border-color 300ms`，`:111-113` hover 描边取 `colorPrimary`；`list.js:27` 给 list-item 声明 `background-color 300ms`，hover 取 `controlItemBgHover`。
- 本库 `ant/upload.go` 此前 dragger 的 `Hover(BorderColor(s.Palette.Accent))`、picture-card 上传格的 `Hover(BorderColor(s.Palette.Accent))` 以及列表行 `Hover(Background(SurfaceHover))` 都没有颜色过渡（既有三处 `ui.Animate` 只负责增删 Enter/Exit、Size/Opacity）。并且 Dragger hover 用了主色 `Accent #1677ff`，antd 此处是 `colorPrimaryHover #4096ff`；picture-card 上传格用主色才是对的。

### 63.2 实现

- `ant/upload.go` 新增包级 `uploadHoverColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`；Dragger zone Style 与 picture-card「+ 上传」格 Style 各追加 `ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true})`。
- Dragger hover 色改为 `HoverColor(t, t.Accent)`（colorPrimaryHover）；picture-card 上传格继续保持 `s.Palette.Accent`（colorPrimary）。Dragger `s.When(dragOver, ...)` 的既有背景/描边也由同一条 Colors 补间（antd dragger 只声明 border-color；这是 MyGo 颜色整体过渡带来的超出，见 §63.4）。
- Upload 列表行原本已有 `ui.Animate{Animation: 300ms EaseCSS, Opacity:true, Size:true}`（list.js:95 Enter/Exit）。本轮把 `Colors: true` 合并进同一条 Transition：同一元素不能再叠第二条 `ui.Animate`（MyGo 单槽），而且 antd list-item 的 background-color 与 Enter/Exit 同用 300ms 缺省 CSS ease，合并没有缓动误差。行 hover 底色仍 `SurfaceHover #f5f5f5` = controlItemBgHover。

### 63.3 测试、证据

- 新增 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions`，三段子测试（800×420 Tester；Column padding24 width700）：
  - **Dragger**：Access RoleButton `dl.UploadHint` bounds `{24,24,652,127.1}`；顶边 y24 虚线扫描取最深像素 (32,24) 初始 `#d9d9d9`。`Hover(UploadHint)` 后 `FrameRequested`，首帧 `#c9d2dd`，随后 `#95bbea → #6ba9f4 → #539efa → #4699fd → #4196ff → #4096ff`（colorPrimaryHover）停帧；`MoveTo(4,400)+Advance(500ms)` 回 `#d9d9d9` 且无帧请求。
  - **列表行**：文件 `完成.pdf` 的文本 Access bounds 宽 584；取 `x=text.X+text.W-100`（=540）、行中心为纯行底（避开字形/移除按钮）。初始 `#ffffff`；`Hover("完成.pdf")` 后首帧 `#fefefe`，随后 `#fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5` 停帧；移出 500ms 回白。
  - **picture-card 上传格**：Access RoleButton `dl.UploadClick` bounds `{24,24,104,104}`；顶边虚线取最深像素 (36,24) `#d9d9d9`。`Hover(UploadClick)` 后首帧 `#c4cfdd`，随后 `#82adea → #4d93f4 → #2e83fa → #1e7bfd → #1777ff → #1677ff`（colorPrimary）停帧；移出回 `#d9d9d9`。
- 探针日志 `.audit/r59-upload-probe*.log` 与截图 `.audit/r59-{dragger,list,picture}.png`（临时 `ant/r59_upload_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态无 hover 的 golden 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 63.4 仍保留 / 边界

- 只补 Dragger hover / list-item hover / picture-card 上传格（select）hover 的颜色过渡；**已选 picture-card 文件格**（已有 300ms EaseInOutCirc 的 Enter/Exit + Size/Opacity Transition，MyGo 单槽无法再叠 Colors）hover 描边仍硬切，antd picture.js:103 的 border-color 300ms 尚未对已选卡片迁移；upload list.js 的文件名/操作图标 `transition: all 300ms`、list.js:37/51 文本色路径也未做。Dragger 的 Colors 会把 dragOver 的背景色也补间 300ms（antd 此处只声明 border-color）。

> **后续（Round 57，§65）：** 已选 picture-card 文件格 hover 描边已用独立覆盖层关闭；upload list.js 文件名/操作图标与 Dragger dragOver 边界仍如本段。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Tree token 已由 §62 更正；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 64. Round 56：ColorPicker trigger hover / 展开 200ms 颜色与阴影过渡（2026-12-26，goal round 56）

### 64.1 对照与缺口

- antd 6.7.2 `color-picker/style/index.js:203-213` 的 trigger 声明 `transition: all 200ms`（未写 timing-function → CSS 默认 `ease`）：hover 描边转 `colorPrimaryHover`，展开时描边转 `colorPrimary` 并出现 2px 10% 的 `controlOutline` 阴影，全由该 transition 补间。
- 本库 `ant/media.go::ColorPicker` 的 trigger 此前只有 `s.Hover(s.BorderColor(inputStatusColorWith(...)))`（默认 `#4096ff`）和 `s.Dynamic` 在 `open` 时返回 `BorderColor(statusColor #1677ff)+Shadow(spread 2, alpha .1)`，没有 `ui.Animate`，hover 边框、展开描边与光环都硬切。

### 64.2 实现

- `ant/media.go` 导入 `time`；ColorPicker trigger 的 `attrs` 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}, Colors: true, Shadow: true})`。覆盖 hover 边框、open 展开描边与 2px 10% 光环阴影、以及展开态指针移出 hover 后描边色的过渡。
- 不改 trigger 32px 尺寸/圆角/边框、色块、点击开关、Popup/原生 `ui.ColorPicker` 面板与 API。无新导出 API。

### 64.3 测试、证据

- 新增 `ant/uiux_colorpicker_motion_test.go::TestUIUXColorPickerTriggerColorTransitions`（480×320 Tester；Column padding24 width240；`ColorPicker(ui.NewSignal(s.Hex("#1677ff")))`）。Access `选择颜色` RoleButton bounds `{24,24,32,32}`；顶边 y24 scan 得最深描边像素 (30,24) 初始 `#d9d9d9`；光环采样在顶边外 2px 中线 `(x=40,y=22)`。
- ① `Hover` 后 `FrameRequested`，首帧 `#b9cbe1`，逐帧 `#71abf3 → #4e9cfc → #4197ff → #4096ff`（colorPrimaryHover）停帧；hover 不出现 open 光环。
- ② 点击展开（指针仍在 trigger 上，hover 色压过 open 色，border 全程 `#4096ff`）：`FrameRequested`；光环从 `#ffffff` → `#e9f2ff` → `#e7f1ff`（2px 10% 主色叠白结果）淡入并停帧，证明 `Shadow:true` 生效。
- ③ `MoveTo(4,310)` 移出 hover（面板保持打开）：border `#4096ff → #3790ff → #2381ff → #1a7aff → #1677ff`（colorPrimary）停帧。三段断言均含中间色与终态。
- 探针日志 `.audit/r60-colorpicker-probe*.log`（临时 `ant/r60_colorpicker_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态无 hover 的 golden 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 64.4 仍保留 / 边界

- 只迁 ColorPicker **trigger** 的 `all 200ms` 颜色/阴影路径；内部色块 `Background(color)` 换色、清除按钮（index.js:54 `all 50ms`）、presets 色块 `border-color 200ms EaseInBack`/`transform 200ms EaseOutBack` 等 popup 内过渡未做；Popup 内容仍然是 MyGo 原生 `ui.ColorPicker` 面板，未重写。ColorPanel 常驻面板未改。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors/Shadow 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；已选 picture-card 文件格 hover 描边（§63.4）已由 §65 关闭；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 65. Round 57：Upload 已选 picture-card 文件格 hover 描边 300ms（覆盖层解耦单槽 Transition）（2026-12-26，goal round 57）

### 65.1 对照与缺口

- antd 6.7.2 `upload/style/picture.js:103` 给已选 picture-card 文件格（`.ant-upload-select` 同级 `.ant-upload-list-item` 的外层）声明 `transition: border-color 300ms`（缺省 CSS ease）；hover 时 `borderColor: token.colorPrimary`（`#1677ff`）。
- §63.4 已登记：本库 `ant/upload.go` 的已选 picture-card cell 已有一个 300ms `EaseInOutCirc` 的 `Opacity:true, Size:true` Transition 用于 Enter/Exit（upload/style/motion.js），而 MyGo 的 `ui.Animate` 只存一个 Transition；直接再加 Colors 会覆盖或改变原有 Enter/Exit 曲线。本轮用**独立覆盖层**解耦：cell 原 Transition 不动，描边交给覆盖 Box 自己的 300ms Colors。

### 65.2 实现

- `ant/upload.go` 的已选 picture-card cell：
  - cell 保留 `s.BorderWidth(1)` 占位但 `s.BorderColor(s.Transparent)`；删除 cell 上原本硬切的 `s.Dynamic{BorderColor/BorderStyle/Hover}` 块。cell 的 300ms `EaseInOutCirc` `Opacity+Size` Transition 与 Enter/Exit 保持不变。
  - cell.Children 末尾新增一个 `ui.Box()` 覆盖层：`s.Position(s.Absolute)`、`Left/Top/Right/Bottom(-1)`（相对父级 border 内的 padding box，正好盖住外 1px 边框）、相同 `Radius`、`s.BorderWidth(1)`，`.PassThrough(true)` 不抢点击/焦点；挂 `ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Colors: true})` 与 `s.Dynamic`：从原 cell 逻辑迁移状态描边（错误红实线、上传中虚线、其余灰实线），错误/禁用不挂主色；`hovered.Get()` 为真时 hover 色取 `s.Palette.Accent`（colorPrimary）。
- 复用既有 `hovered` 信号（cell.OnHover 写入，原用于显示「移除」文案）；覆盖层透明的其余区域不影响内容。静态像素/布局不变；无新导出 API。状态切换（如 Uploading→Error）的描边色也因同一覆盖层走 300ms Colors；BorderStyle 离散切换（dashed/solid）不补间，与 antd border-color-only 一致。

### 65.3 测试、证据

- 扩展 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions`，新增第四段 `picture_file_border`（800×420 Tester；`Upload(files=[封面.png], UploadPictureCard())`）。Access RoleButton `移除 封面.png` bounds `{24,24,104,104}`；顶边 y24 最深边框像素 (32,24) 初始 `#d9d9d9`。`Hover("封面.png")` 后 `FrameRequested`，首帧 `#c4cfdd`，逐帧 `#82adea → #4d93f4 → #2e83fa → #1e7bfd → #1777ff → #1677ff`（colorPrimary）停帧；移出 500ms 回 `#d9d9d9`。
- 原 `ant/uiux_motion_r4_test.go::TestUIUXMotionUploadPictureKeepsRow` 之前把错误态切换 `Animating()==false` 当作“不重播 Enter”；现在描边色合法地走 300ms，改为：立即检查 bounds 不变，再 `Advance(400ms)+Frame` 等描边结束后断言 `!Animating()` 且 bounds 仍不变（仍能抓整卡重建）。
- 探针日志 `.audit/r61-picture-border-probe.log`（临时 `ant/r61_picture_border_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，静态边框位置/像素无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 65.4 仍保留 / 边界

- 本轮只关闭已选 picture-card 文件格 hover 描边。Upload 列表的文件名/操作图标 `transition: all 300ms`（list.js:37/51）与 list.js:37 文本色路径仍未做；Dragger 的 Colors 对 dragOver 背景的额外补间边界不变（§63.4）。覆盖层让状态切换时描边色也平滑 300ms（新增的合法行为）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

> **后续（Round 58，§66）：** 已选 picture-card 的「移除」提示 hover opacity 0→1 300ms 已关闭；list.js:37/51 的文件名/操作图标与 list.js 文本色路径仍未做。

## 66. Round 58：Upload picture-card「移除」提示 hover opacity 300ms 淡入（2026-12-26，goal round 58）

### 66.1 对照与缺口

- antd 6.7.2 `upload/style/picture.js:157-170`：picture-card item hover 时 `actions` 容器 `opacity: 1`，actions 容器声明 `transition: all 300ms`（默认 CSS ease，line 170），初始 opacity 0；图标子项另有 `all 300ms`。
- 本库 `ant/upload.go` 的已选 picture-card 文件格把「移除」提示做成一个始终占位、固定行高的 `ui.Text`（避免 hover 引起高度跳动），其 `s.Opacity(func() { hovered ? 1 : 0 })` 是硬切。这一 hover 提示对应 antd actions 的 0→1 opacity 过渡，但此前没有 `ui.Animate`。

### 66.2 实现

- 在 `ui.Text(loc().UploadRemove).Style(...)` 的 Style 末尾追加 `ui.Animate(&ui.Transition{Animation: uploadHoverColorMotion, Opacity: true})`（复用 300ms `EaseCSS` 共享动画）。hover 只在透明度 0↔1 间渐变；布局占位、字号、Danger 色、文本内容都不变。
- 仅 picture-card 的「移除」提示；没有给 Upload 列表行移除按钮的 `opacity` 加过渡——antd list.js 的 list action 没有声明 opacity transition（仅 icon color `all 300ms`，不是本轮目标），保持瞬时显示。

### 66.3 测试、证据

- 扩展 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions` 第五段 `picture_file_remove_text_fade`（800×420；`Upload([封面.png], UploadPictureCard())`）。`tt.Find(dl.UploadRemove)` 的 Text bounds `{X:52,Y:95,W:48,H:15.84}`；在矩形内取最深像素的 RGB 和作 opacity 指标（白底/全透明 = 765，全显 Danger #ff4d4f = 255+77+79 = 411）。
- 初始 metric 765（全透明、无帧请求）；`Hover("封面.png")` 后 `FrameRequested`，首帧 727，随后 `608 → 511 → 455 → 425 → 413 → 411` 停帧（中间透明度均异于 765/411）；`MoveTo(4,400)` 移出后 `FrameRequested`，淡出经中间值回 765 停帧。
- 探针日志 `.audit/r62-upload-fade-probe.log`（临时 `ant/r62_upload_fade_probe_test.go` 已删）。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张 golden，静态无 hover 无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 66.4 仍保留 / 边界

- 只给 picture-card actions 的「移除」提示 opacity 铺了 300ms；list.js:37 的 file name `all 300ms` 已由 Round 67（§75）用持久行 TextColor 继承补齐；list.js:51 的 action icon color transition 已由 Round 69（§77）用持久 AnimatedColor 补齐；picture.js:181 的图标 color hover 尚未迁移（部分还在 `ui.Dynamic` 重建路径上）。Upload 列表的移除按钮 opacity 在 antd 中无 transition，故意保持瞬时。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Opacity/Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 67. Round 59：Select 家族下拉选项 300ms 背景过渡（2026-12-26，goal round 59）

### 67.1 对照与缺口

- antd 6.7.2 `select/style/dropdown.js:87` 给 dropdown option 行声明 `background-color 300ms ease`；hover / active 用 `optionActiveBg`（=controlItemBgHover，本库 `#f5f5f5`），selected 用 `optionSelectedBg`（`#e6f4ff`）。
- 本库 Select 家族四控件的下拉选项此前都没有 `ui.Animate`：`ant/select.go` 单选用 `s.Focused(Background(FillTertiary))` + `s.Checked(Background(SelectionBg))`，`ant/select_multi.go` 用 `Focused(Background(SurfaceHover))` + `Checked(SelectionBg)`，`ant/select_search.go` 与 `ant/combobox.go` 用 `s.Dynamic` 在 `Background(SelectionBg)` / `Checked(Background(SurfaceHover))` 间硬切。

### 67.2 实现

- `ant/select.go` 新增包级 `selectOptionColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`，注释引用 dropdown.js:87。
- 四处 option 行 Style 各追加 `ui.Animate(&ui.Transition{Animation: selectOptionColorMotion, Colors: true})`：Select 单选项、SelectMulti 多项、SelectSearch 可搜索选项（`ui.For` 持久项）、Combobox/Autocomplete 候选。仅给已有 Focused/Checked/Dynamic 背景状态加 300ms 颜色补间；不改 option 高度、padding、字体权重、选中/回调、键盘导航，无新 API。

### 67.3 测试、证据

- 新增 `ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionColorTransitions`，六段：`select_hover`、`select_selected_change`、`selectmulti_hover_and_selected_change`、`selectsearch_hover`、`autocomplete_hover`、`combobox_hover`。
- Select 面板 option Access bounds `{X:29,Y:65,W:182,H:32}`（sample x=199），初始未选白。hover 北京：`#ffffff → #fefefe → #fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5`（optionActiveBg）停帧。打开后 active 在旧选中 上海；先 hover 北京移走 active，再 `city.Set("广州")`：旧上海 `#e6f4ff → #e7f4ff → #eef8ff → #f6fbff → #fbfdff → #fdfeff → #ffffff`，新广州 `#ffffff → #feffff → #f7fbff → #eff8ff → #eaf6ff → #e8f5ff → #e6f4ff`，停帧。
- SelectMulti option bounds 宽 216；hover 前端同样经 `#fefefe → … → #f5f5f5`；`tags.Set(["设计"])` 时旧后端 `#e6f4ff→…→#ffffff`、新设计 `#ffffff→…→#e6f4ff` 停帧。SelectSearch / Autocomplete / Combobox 的 option hover（上海 / 北海 / 重启网关）均 `#ffffff → #fefefe → #fbfbfb → #f8f8f8 → #f6f6f6 → #f5f5f5` 停帧。
- 探针日志 `.audit/r63-select-option-probe.log`、`.audit/r63-select-family-probe.log`（临时探针已删）。**截图步骤修正**：`TestControlScreenshots` 发现 `input-08/select-23/select-32` 三个 Autocomplete 示例（`combo:0 type:上/产 wait:200`）在新 transition 的 200ms 中间帧截图，`samples/golden_test.go:142-144` 的 wait 延长为 400ms；只重渲染这三组后所有 PNG 与旧 golden 字节一致（无需更新基线），全 1556 张 `TestControlScreenshots` 通过。
- `go test ./ant -count=1` 通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 67.4 仍保留 / 边界

- 这轮只迁选项的 `background-color` 过渡，未改变 active/focus 的语义：鼠标离开下拉后 antd 的 active option 保持高亮（本库同样保持）。antd `option-selected + option-active` 的静态色当时未修；**Round 61 已修**（§69）：选中项同时 active 时取 `controlItemBgActiveHover #bae0ff`（暗色 `#15417e`），不再是 `SelectionBg #e6f4ff`。menu item font-weight 600 是离散切换（antd 未声明 font-weight transition）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Upload list.js 文件名/操作图标未做（§66.4）；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 68. Round 60：FloatButton / BackTop hover 200ms 颜色过渡（2026-12-26，goal round 60）

### 68.1 对照与缺口

- antd 6.7.2 FloatButton 以 `ant-btn` 外观渲染（`float-button/style/button.js:65-85` 也直接使用 `${antCls}-btn` 选择器）；Button 基础样式 `button/style/index.js:34` 声明 `color / background-color / border-color / box-shadow` 200ms `motionEaseInOut`。因此 FloatButton 的 hover/pressed 配色（含 BackTop 用的默认内容）应从旧色平滑过渡。
- 本库 `ant/feedback_more.go::FloatButton` 复用 `buttonPalette2` 并实现 Hover/Pressed（`Background/TextColor/BorderColor`），但漏了 Button 已有的 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}`。`BackTop` 只是 `FloatButton` 的包装（Up 图标 + 文案），同样缺失。

### 68.2 实现

- `ant/feedback_more.go::FloatButton` 的 `attrs` 追加 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true})`（`internal.MotionMid()` = 200ms antd ease-in-out，与 Button 同一写法）。Hover/Pressed 的 `Background / TextColor / BorderColor` 与可能变化的 Shadow 都平滑过渡；`BackTop` 自动继承。
- 不改 40px 圆形/方形尺寸、图标/文字布局、Hover/Pressed 目标色、点击/Disabled 语义，无新 API。

### 68.3 测试、证据

- 新增 `ant/uiux_floatbutton_motion_test.go::TestUIUXFloatButtonHoverColorTransition` 两段：`FloatButton(FloatInline(), FloatPrimary())` 与 `BackTop(FloatInline(), FloatPrimary())`（300×220 Tester；Column padding24）。
- 按钮 Access bounds `{24,24,40,40}`；实底纯背景点 (56,44)（右缘内 8px、行中心）。初始 `#1677ff`（colorPrimary）。`MoveTo` hover 后 `FrameRequested`，首帧 `#1878ff`，随后 `#2280ff → #3890ff → #3f96ff → #4096ff`（colorPrimaryHover）停帧；移出后同样请求帧、经过中间色平滑回到 `#1677ff`。FloatButton 与 BackTop 两段均通过。
- 探针日志 `.audit/r64-floatbutton-probe*.log`（临时 `ant/r64_floatbutton_probe_test.go` 已删）。默认 outlined 版在探针里也请求过渡帧（文字/描边颜色变化）；本轮像素断言用实底 primary 的背景变化做量化。`go test ./ant -count=1`、`go test ./samples -run '^TestControlScreenshots$' -count=1`（1556 张，无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 68.4 仍保留 / 边界

- 只补 FloatButton（及 BackTop 包装）的 `Colors + Shadow` 200ms 过渡；antd float-button 的进度/Group 组动效、Badge 数字对 FloatButton 叠加、自定义 tooltip 动效未改。BackTop 的滚动显隐 API 未改（当前由调用方控制）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 状态颜色过渡已由 Round 76（§84）补齐；Select option selected+active 静态色已由 Round 61 修复（§69）；Table 表头 th/其它 transition（§58.4）、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 69. Round 61：Select 家族 selected+active 底色更正为 controlItemBgActiveHover（2026-12-26，goal round 61）

### 69.1 对照与缺口

- antd 6.7.2 `select/style/dropdown.js` 的 dropdown option 规则：普通无底、active/hover 用 `optionActiveBg`（=controlItemBgHover，本库 `#f5f5f5`）、selected 用 `optionSelectedBg`（本库 `#e6f4ff`），而 `option-selected + option-active` 叠加用 `controlItemBgActiveHover`（=colorPrimaryBgHover；亮 `#bae0ff`、暗 `#15417e`）。Round 59 只加了 300ms 过渡，选中且 active 的静态底仍是 `SelectionBg`，即 §67.4 留的边界。
- MyGo 的状态没有合并选择器：`SelectBase.Item` 的 `Checked`=已选、`Focused`=实际焦点/active（`SelectParts.Item` 在打开时把焦点给选中项）；`SelectBaseMultiple` 的 active 也是 `Focused`。`ComboboxBase` 正相反：其 `Checked` 是当前高亮（active）。SelectSearch / Combobox / Autocomplete 的选中不是 MyGo 状态，是控件按信号另画，所以要在选中分支里用 `s.Checked(...)` 把 active 时的底色覆盖成 `controlItemBgActiveHover`。

### 69.2 实现

- `ant/select.go` 新增 `selectOptionBackground(t *ui.Theme, selected, active bool, activeBg s.Color) s.Attr`：`selected && active → Background(BgHoverColor(t,t.Accent))`、`selected → Background(SelectionBg(t))`、`active → Background(activeBg)`，否则 `s.Attr{}`（无底）。全部颜色来自主题 token，无新 API。
- 四个 option 的 Style 把原 `s.Focused/s.Checked/Background` 硬切换成一个 `s.Dynamic`：
  - `ant/select.go` 单选（含 SelectGrouped / SelectOf）：`selected.Get() == opt` 且 `item.Focused()`；
  - `ant/select_multi.go`：`slices.Contains(selected.Get(), o)` 且 `item.Focused()`；
  - `ant/select_search.go` 的 `ui.For` 项与 `ant/combobox.go::comboboxCore`（覆盖 Combobox/Autocomplete）：保留 `s.Dynamic` 的选中分支，已选时返回普通 `Background(SelectionBg)` + `s.Checked(Background(BgHoverColor(t,t.Accent)))`；未选时仍是 `s.Checked(Background(SurfaceHover))`（`Checked` = active 高亮，逐项状态，不按值匹配）。
- 移除 option 行上旧的 `s.Focused(...)`/`s.Checked(...)` 底色，改由 Dynamic 按优先级只返回一个 Background；保留 `selectOptionColorMotion` 300ms `EaseCSS` Colors、高度/padding/圆角/布局、选中文字 600 字重与 CheckOutlined、键盘/焦点/AccessSelected 与回调。`item` 先声明再 `item.Style`，使 `s.Dynamic` 闭包能调用 `item.Focused()`。

### 69.3 测试、证据

- `ant/uiux_select_option_motion_test.go` 新增 `TestUIUXSelectOptionSelectedActiveColor` 五段（Select / SelectMulti / SelectSearch / Combobox / Autocomplete），复用 `selectOptionAccess` 的纯背景采样与 `containsOtherThan`：
  - Select 已选“上海”打开并停稳：上海 `#bae0ff`、北京白；`MoveTo` 北京停稳后上海 `#e6f4ff`、北京 `#f5f5f5`；再 `MoveTo` 上海：请求帧，首帧 `#e1f2ff`，经中间色，终态 `#bae0ff`，北京回白。
  - SelectMulti 已选“后端”打开：后端 `#bae0ff`、前端白；悬停前端停稳后后端 `#e6f4ff`、前端 `#f5f5f5`；再悬停后端首帧 `#e1f2ff` → … → `#bae0ff`，前端回白。
  - SelectSearch `city="上海"` 打开：过滤后仅上海，未高亮时 `#e6f4ff`；按 ↓ 高亮它后首帧 `#e1f2ff` → 中间色 → `#bae0ff`。
  - Combobox `q="重启网关"` 打开：已选网关 `#e6f4ff`、服务白；↓ 第一次服务 `#ffffff→…→#f5f5f5`、网关仍 `#e6f4ff`；↓ 到网关后 `#e6f4ff→#e1f2ff→…#bae0ff`、服务回白；指针移到服务后网关 `#bae0ff→#bfe2ff→…#e6f4ff`、服务 `#f5f5f5`。
  - Autocomplete `q="北海"`（过滤后仅北海）打开 `#e6f4ff`；按 ↓ 后 `#e6f4ff→#e1f2ff→…#bae0ff`。
- **golden**：5 个示例×4 主题共 20 张变化：`选择控件/下拉选择 (select-06)`、`多选与可搜索 (select-07)`、`下拉尺寸 (select-33)`、`可清除下拉 (select-39)`、`泛型下拉 (select-41)`。逐像素对比新渲染与旧基线：主差异恰为浅色 `#e6f4ff→#bae0ff`（如 select-06-light-standard 13800 像素）、暗色 `#15325b→#15417e`（13800）；其余为文字/图标抗锯齿随新底色的少量混合差异。按提示删除这 20 张旧 PNG 后重跑 `TestControlScreenshots` 自动重生成，全 1556 张通过。
- 临时探针 `ant/r65_select_selected_active_probe_test.go` 与 `samples/r65_titles_test.go` 已删（日志在 `.audit/r65-*`）。`go test ./ant -count=1` 通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 69.4 仍保留 / 边界

- 只改 selected+active 的静态底色；active 在键鼠间如何移动不改。MyGo `ComboboxBase` 打开时不会把已有值设为高亮（需要键入/↓/指针），本轮未改这个焦点/高亮语义；SelectBase 的打开即聚焦选中项保持原样。
- 只给选项 `background-color` 300ms 过渡；文字 font-weight 600 仍是离散切换（antd 未声明字体过渡）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost、ReduceMotion 下 Colors 仍平滑等旧 backlog 不变；整体 goal 保持 active。

## 70. Round 62：Alert 关闭图标 hover 200ms 颜色过渡（2026-12-26，goal round 62）

### 70.1 对照与缺口

- antd 6.7.2 `alert/style/index.js:170-175` 的关闭图标 `.ant-alert-close-icon .anticon-close` 声明 `colorIcon` 与 `transition: color 200ms`（未写 timing-function → CSS 默认 ease）；hover 时 `colorIconHover`（本库对应 `s.Palette.Text`）。
- 本库 `ant/feedback.go::Alert` 的关闭 ButtonBase 只有 `TextColor(internal.TextTertiary(t))` + `Hover(TextColor(s.Palette.Text))`，子 `Icon(Close)` 继承按钮文字色，因此 hover 是瞬时跳变；Alert 外层已有的 300ms `alertMotion` 只做关闭退场 Opacity/Collapse，不带颜色过渡，二者在不同元素上。

### 70.2 实现

- `ant/feedback.go::Alert` 的关闭 ButtonBase（仅 `cfg.closable`）Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`。使用 `EaseCSS` 而不是 `internal.MotionMid()`（后者是 antd easeInOut，antd 此规则缺省 timing-function 是 CSS ease）。
- 只增加文字色补间（关闭图标继承），初始/终态色、32×32 命中区、Label「关闭」、点击回调与 300ms 退场 `alertMotion` 都不改；无新 API。

### 70.3 测试、证据

- `ant/uiux_alert_exit_motion_test.go` 新增 `TestUIUXAlertCloseIconHoverColorTransition`（480×140 Tester；Column padding24；`ant.Alert("即将关闭的提示", ant.AlertClosable())`）。Access 关闭按钮 RoleButton bounds `{X:427,Y:34.23877,W:16,H:16}`；用 `uploadMinRGBSum` 扫矩形内最深像素的 RGB 和。
- 初始 minSum=`434`（`colorIcon`）；`MoveTo` 按钮中心后请求帧：首帧 `377` → `243` → `180` → `158` → `155`（`colorIconHover`）停帧；移出请求帧：`212` → `343` → `409` → `431` → `434` 停帧，精确回到初始。测试断言初始约 434（400–470）、hover 终态约 155（130–190）、去程/回程都有中间值、回程终态等于初始；既有 Alert 退场/描述内边距/ReduceMotion 三条测试仍通过。
- 临时探针 `ant/r66_alert_closeprobe_test.go` 已删（日志 `.audit/r66-alert-close-probe.log`）。`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过；静态门禁/lint/API 兼容/文档覆盖与全量 `go test ./... -count=1` 见收尾日志。

### 70.4 仍保留 / 边界

- 只补 Alert 关闭图标的 hover 文字色过渡；Alert 的 300ms 退场（既有）与其它 Alert 静态色/布局不变。antd close icon 的 disabled 规则本库 Alert 无 Disabled 选项，不适用。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 71. Round 63：AllowClear 清除图标 300ms 颜色过渡（2026-12-26，goal round 63）

### 71.1 对照与缺口

- antd 6.7.2 `input/style/index.js:307-337 genAllowClearStyle` 给 `.ant-input-clear-icon` 声明 `colorTextQuaternary` 与 `transition: color 300ms`（未写 timing-function → CSS 默认 ease）；hover 转 `colorIcon`、active 转 `colorText`（focus-visible 也转 `colorIcon`）。
- 本库 `ant/input.go::clearIcon()` 用 12px 圆底 Box 的 `Background` 模拟 antd currentColor 的实心圆叉：初始 `internal.TextQuaternary(t)`、Hover `TextTertiary(t)`、Pressed `t.Text`，但 Box 没有 `ui.Animate`，颜色都硬切。`clearControl(t, …)` 是该圆叉的共享按钮，被 TextInput / TextArea / NumberInput / Combobox / SelectSearch 与 native_skins 共 7 处调用，因此一次修复覆盖多个输入类控件。

### 71.2 实现

- `ant/input.go::clearIcon()` 的圆底 Box Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`（CSS ease 对齐 antd 缺省时序）。本库被过渡的可视属性是圆底 Box 的 Background（等价 antd SVG 的 currentColor 填充），所以 hover / active / 移出都统一补间。
- 不改 16×16 清除 Button 的命中区、Label（清除内容）、圆叉/白 X 造型、点击清空行为与 `Disabled` / `Readonly` 门控；无新 API。

### 71.3 测试、证据

- `ant/uiux_input_focus_motion_test.go` 新增 `TestUIUXAllowClearIconHoverColorTransition`（360×160 Tester；Column padding24 width240；`ant.TextInput(ui.NewSignal("abc"), ant.AllowClear())`）。Access 清除按钮 RoleButton 名“清除内容” bounds `{X:188,Y:32,W:16,H:16}`；用 `uploadMinRGBSum` 扫按钮矩形内最深像素的 RGB 和（圆底越深越小）。
- 初始 minSum=`573`（`colorTextQuaternary`）；`MoveTo` 按钮中心后请求帧：首帧 `558` → `504` → `462` → `438` → `426` → `420`（`colorIcon`）停帧；移出请求帧：`435` → `489` → `531` → `555` → `567` → `573` 停帧，精确回到初始，输入值仍为 "abc"。测试断言初始约 573（550–600）、hover 终态约 420（400–440）、去程/回程都有中间值、回程终态等于初始。
- 既有 `TestUIUXInputFocusMotionCSSEase` / `TestUIUXNumberInputHoverMotionCSSEase` / `TestUIUXNumberInputStepMotionLinear` 仍通过；`go test ./ant -count=1` 通过；`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r67_allowclear_probe_test.go` 已删（日志 `.audit/r67-allowclear-probe.log`）。

### 71.4 仍保留 / 边界

- 只补 AllowClear 共享圆叉图标的颜色过渡；PasswordInput 的眼睛图标当时未改（antd `input/style/index.js:411-418` 的 `all 300ms` 颜色路径仍硬切）——**Round 64 已修**（§72）：hover `colorIcon`→`colorIconHover` 与 300ms Colors 已补，保留显示态主色+斜线。其他 Input 的其它 transition（如 TextArea `all 300ms`）与旧 backlog 不变。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 72. Round 64：PasswordInput 眼睛图标 hover 300ms 颜色过渡（2026-12-26，goal round 64）

### 72.1 对照与缺口

- antd 6.7.2 `input/style/index.js:411-418` 的 `.ant-input-password-icon` 声明 `color: colorIcon`、`transition: all 300ms`（未写 timing-function → CSS 默认 ease）、hover `color: colorIconHover`。antd 运行时 alias `colorIconHover: mergedToken.colorText`，即本库 `s.Palette.Text`；`Password.js` 默认二态用 `EyeOutlined` / `EyeInvisibleOutlined`，两枚 outlined 图标都继承这个颜色。
- 本库 `ant/input.go::PasswordInput` 的内置眼睛 Icon 颜色由 `s.TextColor(func())` 在 shown 时 `s.Palette.Accent`、隐藏时 `internal.TextTertiary(t)` 间切换，且没有 hover 颜色和 `ui.Animate`：此前点击显示是硬切，指针悬停眼睛也不变色。保留现有「Eye + 斜线 + 显示态主色」的二态强化，本轮补 antd 的 hover 色和 300ms 补间。

### 72.2 实现

- `PasswordInput` 的 eye 闭包新增 `hover := ui.NewSignal(false)`，`btn.OnHover(func(in bool) { hover.Set(in) })`。
- Icon 的 `s.TextColor(func())` 优先级改为：hover → `s.Palette.Text`（colorIconHover），否则 shown → `s.Palette.Accent`，否则 `internal.TextTertiary(t)`（colorIcon）。同一 Icon Style 追加 `ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true})`，hover 进出与点击显示态换色都平滑。
- 不改 PasswordShow/PasswordHide 读屏名、`shown` 信号、点击显示/隐藏、斜线 Draw（仍是 Accent）、掩码输入语义或 16×16 眼睛按钮几何；无新 API。

### 72.3 测试、证据

- `ant/uiux_input_focus_motion_test.go` 新增 `TestUIUXPasswordEyeHoverColorTransition`（480×100 Tester；Column padding20 width Fill；`ant.PasswordInput(ui.NewSignal("secret"), ant.AriaLabel("密码"))`）。Access 眼睛按钮 RoleButton 名 PasswordShow，bounds `{X:432,Y:28,W:16,H:16}`；`uploadMinRGBSum` 扫按钮矩形内最深像素的 RGB 和。
- 初始 minSum=`459`；`MoveTo` 按钮中心后请求帧：首帧 `429` → `330` → `249` → `204` → `177` → `168`（colorIconHover=`Palette.Text`）停帧；移出请求帧：`195` → `294` → `375` → `420` → `447` → `456` → `459` 停帧，精确回到初始。测试断言初始约 459（440–480）、hover 终态约 168（150–190）、去程/回程都有中间值、回程终态等于初始。既有 `TestUIUXPasswordToggleRevealsValue` 仍通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。
- 临时探针 `ant/r68_password_eye_probe_test.go` 已删（日志 `.audit/r68-password-eye-probe.log`）。文档门禁/lint/API 兼容/全量 `go test ./... -count=1` 见收尾日志。

### 72.4 仍保留 / 边界

- 本轮只补眼睛 Icon 的 hover 颜色过渡与二态换色的平滑；斜线 Draw 仍是固定 Accent（不随 hover 变 colorIconHover），显示态静止色也仍是 Accent 而不是 antd 的 colorIcon（保留原有二态强化）。这两点作为既有视觉适配边界保留。
- 其他 Input transition（例如 TextArea `all 300ms`）与 Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Table 表头其余、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、ReduceMotion 下 Colors 仍平滑等旧 backlog 不变；整体 goal 保持 active。

## 73. Round 65：Table 可排序表头背景 200ms 过渡（2026-12-26，goal round 65）

### 73.1 对照与缺口

- antd 6.7.2 `table/style/index.js:91`（thead `> tr > th, > tr > td`）与 `:142`（tbody `> tr > th`）都声明 `transition: background-color ${motionDurationMid} ease`，即 200ms CSS ease（`motionDurationMid`=200ms）。
- 本库 `tableColorMotion`（200ms `EaseCSS`）此前只挂在数据行（Round 50，§58）：可排序表头的 ButtonBase 有 `When(sorted→FillSecondary)` 与 `Hover(FillContent)` 的背景，但没有 `ui.Animate`，所以 hover / 已排序状态的表头底色硬切。普通非排序列头只继承 header 的 FillAlter、无状态色变化，这条规则在视觉上是空的。

### 73.2 实现

- `tableColorMotion` 注释补记 thead `index.js:91` 同规则；`ant/table.go` 的 `col.Sortable` header cellStyle 在 `style.When(sorted→FillSecondary)` / `Hover(FillContent)` 后追加 `ui.Animate(&ui.Transition{Animation: tableColorMotion, Colors: true})`。同一 cell 只此一个 Transition，不覆盖子级箭头各自的 300ms sorter 颜色 Animate。
- 仅动背景色；表头高度 52.4、列宽、padding、分隔线 DrawOver、排序箭头颜色/排序语义、可排序 cell 的 RoleColumnHeader 与键盘/点击不变；无新 API。

### 73.3 测试、证据

- `ant/uiux_table_hover_motion_test.go` 追加 `TestUIUXTableHeaderHoverColorTransition`（760×260 Tester；`ant.Table` 三列 `部门/人数/备注`，前两列 Sortable，两行数据）。Access RoleColumnHeader 名「部门」bounds `{X:25,Y:25,W:236.66669,H:52.4}`；在 cell 左上内边距处 (X+4,Y+4)=(29,29) 取纯背景（避开标题/箭头/列分隔线），初始 `#fafafa`（FillAlter）。
- `MoveTo` cell 中心后请求帧：首帧 `#f8f8f8` → `#f3f3f3` → `#f1f1f1` → `#f0f0f0`（FillContent）停帧；移出后 `#f2f2f2` → `#f7f7f7` → `#f9f9f9` → `#fafafa` 回初始。测试断言行去程/回程都有中间底色并最终停帧（hover 抽样期间排序箭头的 300ms 颜色过渡仍在跑，所以帧数略多于背景段）。
- 既有 `TestUIUXTableRowHoverColorTransition` 与 `TestUIUXTableSorterCaret`（排序箭头颜色/排序状态）通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r69_table_header_probe_test.go` 已删（日志 `.audit/r69-table-header-probe.log`）。

### 73.4 仍保留 / 边界

- 只补可排序表头背景色路径；非排序列头无状态背景变化故未额外挂动画。Table 其余 CSS transition：filter 下拉 `all 300ms`、fixed 阴影、自定义列/行背景等仍未迁移（§58.4）；expand 图标 transform 已由 Round 75（§83）补齐。
- **Round112 §120 更正**：可排序 `th.ant-table-column-has-sorters` 由更具体的 `sorter.js:11-16 transition: all 300ms` 覆盖通用 thead 的 `index.js:91` 200ms，因此本轮当时用 `tableColorMotion`(200ms) 的时长不对；Round112 改为 300ms CSS ease，行 hover/普通表头仍保留 200ms。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件名/图标、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 74. Round 66：Breadcrumb 链接文字色 200ms 过渡（颜色专用，背景即时）（2026-12-26，goal round 66）

### 74.1 对照与缺口

- antd 6.7.2 `breadcrumb/style/index.js:25-36` 的链接规则：`color: linkColor`、`transition: color 200ms`（未写 timing-function → CSS 默认 ease）、hover `color: linkHoverColor` + `background: colorBgTextHover`。只对 `color` 声明 transition，hover 背景是即时切换的。
- 本库 `ant/nav.go::Breadcrumbs` 的链接此前在 link ButtonBase 上直接 `s.Hover(s.TextColor(s.Palette.Text), s.Background(internal.FillSecondary(t)))`，没有 `ui.Animate`，文字与背景都硬切。简单给 link 加 `Colors` 会把背景也一起补间（antd 没这条），所以本轮把文字色移到 link 内的内容 Row，改用 GroupHover + Colors 单独过渡；link 只保留 Hover(Background)。

### 74.2 实现

- 每个链接先算 `baseColor`（末项可交互 link → `s.Palette.Text`，否则 `internal.TextTertiary(t)`），linkAttrs 的 Hover 改为只有 `s.Background(internal.FillSecondary(t))`；`link := ui.ButtonBase().Style(linkAttrs...).Group()`。
- link.Children 内包一个 `content := ui.Row().Style(s.Align(s.Center), s.Justify(s.Center), s.TextColor(baseColor), s.GroupHover(s.TextColor(s.Palette.Text)), ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 200 * time.Millisecond, Ease: internal.EaseCSS}, Colors: true}))`；原 bcItem 与菜单下拉箭头移进 content.Children。bcItem 的 icon 与文字继承 content 的文字色，因此一起补间。
- 不改链接 padding/margin/radius、分隔符、菜单 hover 打开逻辑（link.OnHover 仍只处理菜单）、整行 wrapping、OnClick/Href、末项纯文本行为或无障碍角色；无新 API。

### 74.3 测试、证据

- 新增 `ant/uiux_breadcrumb_motion_test.go::TestUIUXBreadcrumbLinkColorTransition`（480×100 Tester；Column padding24 Fill；Breadcrumbs 首页(OnClick)/组件(OnClick)/按钮）。`tt.Find("首页")` 文本 rect `{X:24,Y:24,W:28,H:18.47754}`；首页链接按钮 bounds `{X:20,Y:24,W:36,H:18.47754}`；文字用 `uploadMinRGBSum(rect)`，纯背景点取 link 左上 +2：(22,26)。
- 初始文字 minSum=`420`（TextTertiary）、背景白；`MoveTo` 文本中心后请求帧：文字首帧 `333` → `186` → `117` → `90` → `87` 停帧；背景**首帧即为 `#f0f0f0` 并在整个文字过渡期间保持**（断言不参与 Colors）。移出：文字 `159` → `315` → `390` → `417` → `420` 停帧；背景首帧回白并保持。测试断言文字去/回程中间值、终态，以及背景即时切换。
- 既有 `TestBreadcrumbAndTabs`、`TestUIUXR3LeadBreadcrumbLastItemInteractive` 通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r70_breadcrumb_probe_test.go` 已删（日志 `.audit/r70-breadcrumb-probe.log`）。

### 74.4 仍保留 / 边界

- 只补 Breadcrumb 链接文字色路径；静态色仍沿用原实现（非末项 TextTertiary / 末项可交互 Text）。link 的 hover 背景即时（与 antd 一致），未对其它 Breadcrumb 像素/分隔符做改动。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 操作图标/文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 75. Round 67：Upload 列表文件名状态色 300ms 过渡（持久行 TextColor 继承）（2026-12-26，goal round 67）

### 75.1 对照与缺口

- antd 6.7.2 `upload/style/list.js:37` 的 `.ant-upload-list-item-name` 声明 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）；`list.js:82-87` 的 error 态把 `list-item-name` 设为 `colorError`。本库的 Upload 列表文件名在 `ui.Dynamic` 中随 Status 重建：Done 是 direct Text，Uploading/Error 在 Column 中的 Text；旧代码给新 Text 直接 `s.TextColor(nameColor)` 硬切，Dynamic 重建后节点身份不保留，无法在该子 Text 上挂 `ui.Animate`。
- 行本身由 `ForStore` 持久保留，已有 300ms `ui.Animate{Animation: uploadHoverColorMotion(300ms EaseCSS), Opacity: true, Size:true, Colors:true}`（hover / Enter / Exit）。本轮把响应式 `TextColor` 移到这个持久的行 Styles 上，让 Dynamic 重建的新 Text 继承正在补间的行文字色。

### 75.2 实现

- `ant/upload.go` 的 Upload 列表行 `rowAttrs` 追加 `s.TextColor(func() s.Color { f := store.Get(); if f.Status == UploadError { return s.Palette.Danger }; if cfg.disabled { return internal.TextDisabled(t) }; return s.Palette.Text })`。
- 删除 `ui.Dynamic` 内的 `nameColor` 变量和三处文件名 `s.TextColor(nameColor)`；Done 分支的 Text 与 Uploading/Error 分支 Column 内的 name Text 都继承行文字色。现有 row `Colors`（300ms）同时补间 hover 背景与状态文字色，未加第二条 Animate。
- 颜色优先级与旧代码一致：Error→Danger；disabled 时→TextDisabled。不改状态结构、布局/宽度、错误文案、进度条/Percent 动画、删除按钮、点击或读屏语义；无新 API。

### 75.3 测试、证据

- 新增 `ant/uiux_upload_filename_motion_test.go::TestUIUXUploadFilenameStatusColorTransition`（600×260 Tester；Column padding20 Fill；`ant.Upload(ui.NewSignalFunc([]UploadFile{{Name:"a.zip",Path:"/a.zip"}}, slices.Equal))`）。
- `tt.Find("a.zip")` 初始 rect `{X:52,Y:159.87842,W:492,H:18.47754}`（Done）；切 Error 后文件名矩形变 `{X:52,Y:150.95947,W:30.65918,H:18.47754}`（上移到上行），测试固定用初始矩形扫同一行区域（它覆盖 name 仍在的像素、避开 Error 文案红字）。初始 `uploadMinRGBSum=93`（colorText）；`files.Set(Error 网络中断)` 后请求帧，首帧 `105` → `197` → `298` → `359` → `391` → `406` → `411`（colorError）停帧；错误文案出现。再 Set 回 Done：请求帧，首帧 `400` → `307` → `208` → `146` → `112` → `99` → `93` 停帧，文件名矩形回到初始；两向测试均断言行去/回程有中间色、终态及停帧。
- 全 Upload 测试（Percent 动画、picture-card 保持行、hover/允许删除、Disable/Reject 等）通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r71_upload_filename_probe_test.go` 已删（日志 `.audit/r71-upload-filename-probe*.log`）。

### 75.4 仍保留 / 边界

- 只补 list.js:37 的文件名状态色路径；list.js:51 的 action icon color transition 已由 Round 69（§77）补齐；picture.js:181 的图标 color hover 仍未做（部分在 Dynamic 重建/Draw 路径上），文件图标在 Error 下的颜色过渡也未新增（antd list.js 对其无 transition 声明）。其它 Upload 颜色/布局保持。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 操作图标/文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 76. Round 68：Image preview 控制按钮 / 工具条 300ms 过渡（2026-12-26，goal round 68）

### 76.1 对照与缺口

- antd 6.7.2 `image/style/index.js:191-224` 的 `singleBtn`（preview 关闭、上一个、下一个按钮）声明 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）：默认 `colorBgMask@.1`，hover `colorBgMask@.2`，active 回 `.1`。`:306-323` 的 preview actions-action（底部工具条按钮）同样 `all 300ms`，图标默认 `previewOperationColor`（white .65）、hover `.85`；disabled 有专属颜色。
- 本库 `ant/media.go::imagePreview` 的 closeBtn/switchBtn 只有 `s.Background(Mask.Alpha(0.1))` + `Hover(Background(.2))`，没有 `ui.Animate`；切换按钮 atEnd 的 `s.Opacity(.25/1)` 也硬切；工具条 Icon 与 Reset Text 的 `Opacity(.65)` + `GroupHover(.85)` 同样硬切。

### 76.2 实现

- `ant/media.go` 新增包级 `imagePreviewMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`，对齐 antd `all 300ms` 缺省 ease。
- 关闭按钮 Style 追加 `ui.Animate{Animation: imagePreviewMotion, Colors:true}`；上一个/下一个切换按钮追加 `{imagePreviewMotion, Colors:true, Opacity:true}`（hover 背景与 atEnd opacity 共用同一条 transition）。
- 底部工具条 `tool` 的 Icon Style 追加 `{imagePreviewMotion, Opacity:true}`；Reset（1:1）Text Style 同样追加 `{imagePreviewMotion, Opacity:true}`。未改 `Opacity(.65/.85)`、按钮尺寸/挂接、预览切换/缩放/旋转/Reset 行为、键盘 ←→、标签或无障碍语义；无新 API。

### 76.3 测试、证据

- 新增 `ant/uiux_image_preview_motion_test.go::TestUIUXImagePreviewControlTransitions`，三子测试（helper 先点「放大预览」并等打开动画停稳）：
  - 关闭按钮 RoleButton「关闭」bounds `{X:436,Y:12,W:32,H:32}`，采样 (452,17)：初始 `#858585`；hover 后 `#838383` → `#818181` → `#808080` → `#7f7f7f` 停帧；移出 `#828282` → `#848484` → `#858585` 回初始。
  - 下一个按钮 bounds `{X:428,Y:160,W:40,H:40}`，采样 (433,180)：hover `#858585 → #838383 → #818181 → #808080 → #7f7f7f` 停帧，返程回 `#858585`（与关闭同 300ms 背景路径）。
  - 放大工具 RoleButton「放大」bounds `{X:202.10498,Y:296,W:32,H:32}`，采样中心 (218,312)：初始 `#c7c7c7`；hover `#c9c9c9` → `#d0d0d0` → `#d6d6d6` → `#d9d9d9` → `#dbdbdb` → `#dcdcdc`（opacity .85）停帧；移出 `#d3d3d3` → `#cdcdcd` → `#cacaca` → `#c8c8c8` → `#c7c7c7` 回初始。测试断言三组去/回程有中间值、精确终态及停帧。
- 既有 Image 测试（缩略图 hover/focus 遮罩、preview 工具条、组图切换/键盘、Bitmap preview）通过；`go test ./ant -count=1`、`TestControlScreenshots`（1556 张，无变化）通过。临时探针 `ant/r72_image_preview_probe_test.go` 已删（日志 `.audit/r72-image-preview-probe*.log`）。

### 76.4 仍保留 / 边界

- 只补 preview 关闭/切换按钮 hover 背景、工具条图标/1:1 文字 opacity（另给切换按钮 atEnd opacity 同一 `all 300ms`）；未改 Image preview 背景 backdrop-filter blur、入场/落场 mask 的其它 antd transition（预览层本身走既有 Dialog 动画）。缩略图 hover/focus 遮罩 300ms 已有。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors/Opacity 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 77. Round 69：Upload 列表操作图标 error 态颜色 300ms 过渡（持久 AnimatedColor）（2026-12-26，goal round 69）

### 77.1 对照与缺口

- antd 6.7.2 `upload/style/list.js:49-51` 的 actions `iconCls` 声明 `color: actionsColor`（colorIcon）与 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）；`list.js:85-89` 的 error 态把 actions 的 icon（含 `:hover`）设为 `colorError`。因此 Error 态移除（Close）Icon 应从灰色转为 Danger，且是 300ms 补间。
- 本库 `ant/upload.go` 列表操作的 Close Icon 位于随 Status 重建的 `ui.Dynamic` 内，此前 `IconColor(s.Palette.TextMuted)` 恒为灰：Error 态静态色不对也没有过渡；在重建子树上直接挂 `ui.Animate` 无法保留节点身份（与 §75 文件名同一问题）。

### 77.2 实现

- 在 Upload 列表行的 ForStore 闭包（`hovered`/`focused` 旁）创建持久的 `actionColor := ui.AnimateColorTo(func() s.Color { if store.Get().Status == UploadError { return s.Palette.Danger }; return s.Palette.TextMuted }, uploadHoverColorMotion)`（300ms EaseCSS）；它位于 Dynamic 之外，重建前后仍保留同一补间。
- 操作按钮的 Close Icon 从 `IconColor(s.Palette.TextMuted)` 改为 `.Style(s.TextColor(func() s.Color { return actionColor.Get() }))`。Done / Uploading 仍用 TextMuted；Error 转 Danger；:hover 下仍走 button hover 背景，icon 颜色在 Error 自然保持 Danger。不改 20px 按钮/Close 12px 尺寸、Label「移除 a.zip」、点击删除/键盘焦点语义；无新 API。

### 77.3 测试、证据

- 新增 `ant/uiux_upload_action_motion_test.go::TestUIUXUploadActionIconStatusColorTransition`（600×260 Tester；Column padding20 Fill；Upload a.zip Done → Error → Done）。先 hover 文件名让 row hover 显示移除按钮并等行背景 300ms 停稳；RoleButton「移除 a.zip」bounds `{X:552,Y:159.11719,W:20,H:20}`；用 `uploadMinRGBSum` 扫按钮矩形最深像素和。
- Hover 行后初始 minSum=`345`（TextMuted）；`files.Set(Error 网络中断)` 请求帧：首帧 `350` → `387` → `428` → `453` → `464` → `471` → `472`（colorError）停帧；回 Done：`432` → `389` → `369` → `351` → `346` → `345` 停帧回初始。测试断言两端约值（330–360 / 460–480）、中间色、回程精确回初始与停帧。
- **golden**：`缺口控件/上传状态 (extra-29)` 4 主题变化（初始文件含 UploadError，移除图标原为 TextMuted，现为 colorError）。逐像素对比 old/new：仅 21–40 像素，bbox 5–8px，灰色变红（如亮色 compact `#606060→#ff5557`、暗色 `#a7a7a7→#d44244`）。删除这 4 张旧 PNG 后重跑 `TestControlScreenshots` 重生成，全 1556 张通过。
- 全 Upload 测试通过；`go test ./ant -count=1` 通过。临时探针 `ant/r73_upload_action_probe_test.go` 已删（日志 `.audit/r73-upload-action-probe*.log`）。

### 77.4 仍保留 / 边界

- 只补 action icon 的 error 色 300ms；picture.js:181 的图标 color hover 未迁移；文件图标 Error 色过渡未新增（antd list.js 对其无 transition 声明）。Upload 列表动作按钮 opacity 仍按 antd 无 transition（瞬时）设计，未改。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 78. Round 70：Typography 复制按钮 hover 颜色 300ms 过渡（operationUnit）（2026-12-26，goal round 70）

### 78.1 对照与缺口

- antd 6.7.2 `typography/style/index.js:51-76` 把 `typography-expand / collapse / edit / copy` 操作按钮交给 `style/index.js:145-165` 的 `operationUnit(token)`：声明 `transition: all ${motionDurationSlow}`（300ms；未写 timing-function → CSS 默认 ease），`color: colorLink`、`:hover colorLinkHover`、`:active colorLinkActive`。复制成功态按 `typography/style/mixins.js:250` 起保持 `colorSuccess`（含 hover）。
- 本库已实现的 operationUnit 操作只有复制按钮（`ant/typography.go::withCopyAction` 的 Copy / Check）。其 ButtonBase `.Style` 已有 `s.TextColor(base)`、`s.Hover(s.TextColor(hover))`、`s.Pressed(s.TextColor(pressed))`，但没有任何 `ui.Animate`：hover 从 `colorLink` 到 `colorLinkHover` 硬切。

### 78.2 实现

- `ant/typography.go` 新增包级 `typographyActionMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}`，对齐 antd operationUnit 的 `all 300ms` 缺省 ease。
- `withCopyAction` 的 `copyBtn` ButtonBase Style 追加 `ui.Animate(&ui.Transition{Animation: typographyActionMotion, Colors: true})`。Copy 与 Check 两个按钮都经同一 `copyBtn` 构造（`ui.Show(copied, …)`），因此两者均带 300ms Colors；Check（复制成功）三态同为 `colorSuccess`，颜色本身不变。
- 不改 `copyActionColors` 的三态色值、按钮 16×16/图标尺寸、Label、点击/剪贴板、3 秒成功计时、`ui.Show` 的节点切换；无新 API。展开/编辑操作本库未实现，不在本轮。

### 78.3 测试、证据

- 新增 `ant/uiux_typography_action_motion_test.go::TestUIUXTypographyCopyHoverColorTransition`：480×120 Tester，`Row` padding20，`Paragraph("订单号 202411260001", TextCopyable())`，locale zh-Hans。RoleButton「复制」bounds `{X:168.66211,Y:23.0005,W:16,H:16}`；用 `uploadMinRGBSum` 扫按钮矩形最深像素和。
- 初始 minSum=`402`（colorLink `#1677ff` 抗锯齿后约值）。`MoveTo` 按钮中心：请求帧，首帧 `417` → `464` → `502` → `524` → `535` → `540`（colorLinkHover `#69b1ff`）停帧。再移出到 (2,2)：请求帧，首帧 `525` → `479` → `440` → `418` → `407` → `402` 精确回初始并停帧。测试断言静止不请求帧、两端约值（395–410 / 530–550）、两级间有中间色、回程精确回初值、预算内停稳。
- 既有 Typography / Copy 测试全部通过（`TestTypographyCopyTimerResets`、`TestCopyActionColorsFollowOperationUnit`、`TestTitleTypographyOptions`、`TestCopyableButtonInlineWithText`、`TestTypographyThemeAndDensity`）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r74_typography_copy_probe_test.go` 已删（日志 `.audit/r74-*`）。

### 78.4 仍保留 / 边界

- 只补 operationUnit 的 hover 颜色 300ms；本库未实现 Typography 展开/折叠/编辑操作按钮，也未改链接下划线、focus 文字色等 operationUnit 其余属性；复制成功后 `ui.Show` 仍直接换 Check 节点（Success 三态一致，无可见颜色补间）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 83. Round 75：Table 展开箭头 300ms ease-out 旋转（持久 Animated angle）（2026-12-26，goal round 75）

### 83.1 对照与缺口

- antd 6.7.2 `table/style/expand.js:47-90` 的 `row-expand-icon` 是带边框方框的 +/− 双线图标：`&::before, &::after` 声明 `transition: transform 300ms ease-out`（CSS ease-out，非 antd motionEaseOut）；展开态 `::after transform: rotate(90deg)`，collapsed 时 `::before rotate(-180deg)` / `::after rotate(0deg)`。
- 本库 `ant/table.go::buildCells` 的展开列此前在 `ui.Dynamic` 内按 `expanded := expandSet.Has(idx)` 直接选 `Icon(Down)` 或 `Icon(Right)`。点击 toggle 会让 tbody 随展开集合重建，箭头节点每次都是新的，因而既无 transform 过渡、也没有中间旋转帧（§58.4 旧 backlog）。本库沿用 Tree 的 Right chevron 近似（非 antd 方框 +/− 双线：`expand Icon` 造型未改，展开仍为朝下观感）。

### 83.2 实现

- `internal/motion.go` 新增 `EaseOutCSS = cubicBezier(0, 0, 0.58, 1)`（CSS “ease-out”），并在运动曲线注释中登记。
- `ant/table.go` 新增 `tableExpandArrowMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseOutCSS}`。在 `cfg.expand != nil` 构造 `hasChild` 后（`ui.Dynamic` 外）对每个分支行创建持久 `expandAngles[i] = ui.AnimateTo(func() float32 { if expandSet.Has(idx) { return 90 }; return 0 }, tableExpandArrowMotion)`（`expandAngles []*ui.Animated`）。
- `buildCells` 的 toggle 箭头改为始终 `Icon(Right, …, TextMuted).Style(style.Rotate(func() float32 { return angle.Get() }))`；label 仍按 expanded 变为 TableExpand / TableCollapse，点击仍是 `expandSet.Toggle(idx)`。tbody 重建后新箭头读同一持久 Animated 的角度继续补间；展开/收起语义/子行显示/缩进/列宽不变。无新公开 API。

### 83.3 测试、证据

- 新增 `ant/uiux_table_expand_arrow_motion_test.go::TestUIUXTableExpandArrowRotation`：600×320，Column padding16，表 1 父 2 子（名称/大小），TableExpandable。RoleButton「展开行」bounds `{X:17,Y:77.71631,W:32,H:32}`；扫按钮内 16×16 区块中 RGB 均 <190 的箭头 ink bbox（避开 hover 底/focus ring）。
- 初始 Right 箭头 bbox `5×8`（高>宽）。点击「展开行」后请求帧，首帧 `6×8` → `6×7` → `7×7` → `8×7` → `8×6` → `8×6` 停帧（宽>高），子行出现、按钮读屏名改「收起行」。点击「收起行」后请求帧，首帧 `8×7` → `7×7` → `6×7` → `7×7` → `6×8` → `6×8` 回高>宽，子行隐藏。抗锯齿级 ±1px 波动属正常，方向由高>宽转宽>高再回高>宽。
- 测试断言两个方向都有中间角度样本、终态方向、停帧、展开/收起后子行文本与 label 语义不变。全部 Table 测试（TableExpandable/递归排序/分页/虚拟化/选择/排序/header hover 等）通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r79_table_expand_probe_test.go` 已删（日志 `.audit/r79-*`）。

### 83.4 仍保留 / 边界

- 只补展开/收起箭头的 300ms ease-out 旋转（用 Right chevron 旋转 90° 近似 antd 方框 +/− 双线，未复刻 `::before/::after` 两条线的独立 transform 与边框几何）；未改展开列宽/行高/缩进/子行出现时机。
- Table filter 下拉 `all 300ms`（本库无 TableFilter API）、fixed 阴影等其余 transition 未迁；`TableExpandable + TablePageSize` 已支持。MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）；Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 79. Round 71：Modal 关闭按钮图标/背景 200ms 过渡（hover + active）（2026-12-26，goal round 71）

### 79.1 对照与缺口

- antd 6.7.2 `modal/style/index.js:129-166` 的 `.ant-modal-close` 对 `color` 与 `background-color` 各声明 `transition: … 200ms`（motionDurationMid，未写 timing-function → CSS 默认 ease）。`:280-281` 的 `modalCloseIconColor` / `HoverColor` 取 `colorIcon` / `colorIconHover`；hover 背景 `colorBgTextHover`（白底合成约 `#f0f0f0`），active 背景 `colorBgTextActive`（约 `#d9d9d9`，`:active` 只改背景）。
- 本库 `ant/feedback.go::modalElement` 的 Modal 关闭按钮 Style 只有 `Hover(Background(internal.FillSecondary(t)))`，无 `ui.Animate`；Close Icon 显式固定 `IconColor(internal.TextTertiary(t))`，因此 hover 图标不变色、背景硬切，也没有 active 背景。改前探针：hover `FrameRequested=false`、背景 `#ffffff→#f0f0f0`、minSum `423→399`（只是半透明图标叠在灰底上的合成变化）。

### 79.2 实现

- 按钮 Style 增加 `TextColor(internal.TextTertiary(t))`；`Hover(Background(internal.FillSecondary(t)), TextColor(s.Palette.Text))`；`Pressed(Background(internal.Fill(t)))`；并挂 `ui.Animate(&ui.Transition{Animation: 200ms EaseCSS, Colors: true})`。
- Close Icon 去掉固定的 `IconColor(internal.TextTertiary(t))`，改为继承按钮文字色（同 Alert 关闭按钮：TextTertiary ↔ Palette.Text 对应 colorIcon/colorIconHover）。
- 32px 按钮、top/right 12、圆角、居中图标 16px、Label「关闭」与点击关闭语义不变；不新增 API，静态初态不变。`internal.Fill(t)` 即 antd colorBgTextActive（同 pagination 的 pressed 映射）。

### 79.3 测试、证据

- 新增 `ant/uiux_modal_close_motion_test.go::TestUIUXModalCloseHoverColorTransitions`：Modal 以 `open=true` 创建（640×420，locale zh-Hans），等入场停稳；RoleButton「关闭」bounds `{X:536,Y:112,W:32,H:32}`。背景采样按钮左侧中点 `(b.X+3, cy)`（避开 16px 居中图标），图标色用 `uploadMinRGBSum` 扫整个按钮矩形。
- 初始背景 `#ffffff`、最深色 minSum `423`（中心 `#8d8d8d`）。hover：请求帧，首帧 minSum `354` / bg `#fcfcfc` → `192`/`#f5f5f5` → `123`/`#f1f1f1` → `96`/`#f0f0f0` → `93`/`#f0f0f0` 停帧。
- `tt.Press(center,0)`：请求帧，bg 首帧 `#ebebeb` → `#e0e0e0` → `#dbdbdb` → `#d9d9d9` → `#d9d9d9` 停帧。`tt.CancelPress()`（指针仍在按钮上）：首帧 `#e2e2e2` → `#ebebeb` → `#efefef` → `#f0f0f0` 停帧，且「内容」仍在（取消按下不关闭）。
- 移出到 (2,2)：请求帧，首帧 minSum `312` / bg `#fafafa` → `390`/`#fefefe` → `420`/`#ffffff` → `423`/`#ffffff` 精确回初始并停帧。测试断言静止/各段停稳、初始与 hover 终态约值（395–440 / 75–120）、hover/active/release/leave 中间色、终态精确与停帧。
- 既有 Modal / Feedback 测试（含 `TestUIUXMotionModalEnterExit`、窄窗、长文滚动、Esc、OnCancel）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r75_modal_close_probe_test.go`、`ant/r75b_modal_close_pressed_probe_test.go` 已删（日志 `.audit/r75-*`）。

### 79.4 仍保留 / 边界

- 只补 Modal 自身关闭按钮的 hover/active 颜色与背景 200ms 路径；未改 Confirm 的关闭策略、时间/尺寸/位置。Drawer 关闭按钮已由 Round 72（§80）补齐；Tour 关闭按钮已由 Round 79（§87）补齐。未对 active 单独采样图标色（antd `:active` 也只改背景，图标沿 hover 的 colorIconHover）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 80. Round 72：Drawer 关闭按钮图标/背景 200ms 过渡（hover + active）（2026-12-26，goal round 72）

### 80.1 对照与缺口

- antd 6.7.2 `drawer/style/index.js:145-183` 的 `.ant-drawer-close` 与 Modal 关闭按钮同族：`:152` 默认 `colorIcon`，`:163` 声明 `transition: all ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease），`:174-181` hover 为 `colorIconHover` + `colorBgTextHover`、active 为 `colorBgTextActive`（只改背景）。默认尺寸 24×24（fontSizeLG 16 + paddingXS 8）。
- 本库 `ant/drawer.go` 的 36×36 关闭按钮是有意的项目触控口径（项目中已登记的取舍，antd 24），此前只给 `Hover(Background(internal.FillSecondary(t)))`，无 `ui.Animate`；Close Icon 显式固定 `IconColor(internal.TextTertiary(t))`，hover 不变色、背景硬切、无 active。改前探针：hover `FrameRequested=false`、`#ffffff→#f0f0f0`、minSum `423→399`（仅背景合成）。

### 80.2 实现

- `ant/drawer.go` Drawer 标题栏 closeBtn Style 增加 `TextColor(internal.TextTertiary(t))`；`Hover(Background(internal.FillSecondary(t)), TextColor(s.Palette.Text))`；`Pressed(Background(internal.Fill(t)))`；并挂 `ui.Animate(&ui.Transition{Animation: 200ms EaseCSS, Colors: true})`。
- Close Icon 去掉固定的 `IconColor(internal.TextTertiary(t))`，继承按钮文字色（同 Modal / Alert：TextTertiary ↔ Palette.Text 对应 colorIcon/colorIconHover）。
- 项目口径 36px 触控尺寸、圆角、图标 16px、Label「关闭」与点击关闭语义不变；36×36 与 antd 24×24 的既有取舍继续保留；不新增 API，静态初态不变。

### 80.3 测试、证据

- 新增 `ant/uiux_drawer_close_motion_test.go::TestUIUXDrawerCloseHoverColorTransitions`：Drawer `open=false` 创建（720×400，locale zh-Hans），`open.Set(true)` 等入场停稳；RoleButton「关闭」bounds `{X:660,Y:9.5,W:36,H:36}`。背景采样按钮左侧中点 `(b.X+3, cy)`，图标色用 `uploadMinRGBSum` 扫整个按钮矩形。
- 初始背景 `#ffffff`、最深色 minSum `423`（中心 `#8d8d8d`）。hover：请求帧，首帧 minSum `354` / bg `#fcfcfc` → `192`/`#f5f5f5` → `123`/`#f1f1f1` → `96`/`#f0f0f0` → `93`/`#f0f0f0` 停帧。
- `tt.Press(center,0)`：请求帧，bg 首帧 `#ebebeb` → `#e0e0e0` → `#dbdbdb` → `#d9d9d9` → `#d9d9d9` 停帧。`tt.CancelPress()`（指针仍在按钮上）：首帧 `#e2e2e2` → `#ebebeb` → `#efefef` → `#f0f0f0` 停帧，且「抽屉内容」仍在（取消按下不关闭）。
- 移出到 (2,2)：请求帧，首帧 minSum `312` / bg `#fafafa` → `390`/`#fefefe` → `420`/`#ffffff` → `423`/`#ffffff` 精确回初始并停帧。测试断言静止/各段停稳、初始与 hover 终态约值（395–440 / 75–120）、hover/active/release/leave 中间色、终态精确与停帧。
- 既有 Drawer 测试（`TestDrawerOpensAndCloses`、`TestUIUXDrawerWidthFloorAndFlushHeader`、`TestUIUXMotionDrawerSlide`）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r76_drawer_close_probe_test.go` 已删（日志 `.audit/r76-*`）。

### 80.4 仍保留 / 边界

- 只补 Drawer 自身关闭按钮的 hover/active 颜色与背景 200ms；保留 36×36 项目触控口径（antd 24）。未改 Confirm 等其它关闭按钮、宽度/布局/关闭策略（Tour 关闭按钮已由 Round 79 §87 补齐）；未单独采样 active 图标色（antd `:active` 只改背景，图标沿 hover）。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 81. Round 73：Anchor 激活标题文字色 300ms 过渡（持久 AnimatedColor）（2026-12-26，goal round 73）

### 81.1 对照与缺口

- antd 6.7.2 `anchor/style/index.js:29-42` 的 `.ant-anchor-link-title` 声明 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease），常态 `colorText`，`&-active > title` 为 `colorPrimary`。antd 没有 title hover 底色规则（本地既有非激活项 `Hover(Background(FillSecondary))` 是额外交互，未由 antd 声明）。
- 本库 `ant/feedback_more.go::Anchor` 每条目在 `ui.Dynamic` 内随 `active.Get()` 重建，并在每次重建时用静态 `fg := Text / Accent` 设 TextColor：点击后旧选中项立即变 Text、新项立即变 Accent，无中间色。改前探针初始 minSum：概览 396（激活）、设置 93（未激活）；点击「设置」后立即 概览 93 / 设置 396，随后 6 帧仅是已有墨水条补间（标题无颜色中间帧）。

### 81.2 实现

- `ant/feedback_more.go` 新增包级 `anchorTitleMotion = ui.Animation{Duration: 300 * time.Millisecond, Ease: internal.EaseCSS}`。
- Anchor 的 `for _, it := range items` 循环（`ui.Dynamic` 之外、每项持久作用域）创建 `titleColor := ui.AnimateColorTo(func() style.Color { if it.ID == active.Get() { return style.Palette.Accent }; return style.Palette.Text }, anchorTitleMotion)`；Dynamic 内新建的 Text 改用 `style.TextColor(func() style.Color { return titleColor.Get() })`，删除静态 fg 分支。active 切换导致 Dynamic 重建时，新 Text 读取同一持久 AnimatedColor，继续原补间。
- `current` 仍用于 `item.Current(ui.CurrentLocation)`、非激活项 hover 底色与可访问语义；已有墨水条位置 300ms 过渡、条目高度/宽度/文案/点击回调均不变。无新 API，静态初态不变。

### 81.3 测试、证据

- 新增 `ant/uiux_anchor_title_motion_test.go::TestUIUXAnchorTitleColorTransitions`：500×240，Column padding16，`active="a1"`，三项 概览/明细/设置。`tt.Find` rect：概览 `{X:32,Y:21.76123,W:28,H:18.47754}`、设置 `{X:32,Y:81.76123,W:28,H:18.47754}`；`uploadMinRGBSum` 扫文字矩形。
- 初始：激活概览 `396`、未激活设置 `93`；静止不请求帧。点击「设置」后请求帧，首帧 概览 `364` / 设置 `126` → `262`/`227` → `178`/`311` → `130`/`359` → `106`/`384` → `95`/`394` → `93`/`396` 停帧（旧项 Accent→Text，新项 Text→Accent）。
- 再点击「概览」切回：同样请求帧并经过中间色，终态精确回到 概览 `396` / 设置 `93`，停帧后不再请求。测试断言两端约值（385–410 / 85–105）、双向中间色、终态精确与停稳。
- 既有 Anchor 测试（`TestAnchorSelects`、`TestAnchorInkSlidesOver300ms`、`TestAnchorCurrentSemantics`）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r77_anchor_title_probe_test.go` 已删（日志 `.audit/r77-*`）。

### 81.4 仍保留 / 边界

- 只补 antd 声明的 `.ant-anchor-link-title` 颜色 300ms；本地非激活项 hover 浅底仍按原样硬切（antd 无此 hover 规则，未为额外交互新增过渡）。墨水条 300ms ease-in-out（具体曲线已由 Round 88 §96 精确对齐为 CSS ease-in-out）与条目几何/滚读语义不变。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 82. Round 74：NumberInput 步进按钮 active 背景 200ms linear（handleActiveBg）（2026-12-26，goal round 74）

### 82.1 对照与缺口

- antd 6.7.2 `input-number/style/index.js:146-166` 的 step action 声明 `transition: all ${motionDurationMid} linear`（200ms linear），`:active`（未越界/未禁用时）背景为 `handleActiveBg`；`input-number/style/token.js:12` 的 `handleActiveBg: colorFillAlter`。同文件 `:160-162` hover 只把 color 转 `handleHoverColor=colorPrimary`，另 `:205` 起有 hover 高度 50%→60% 几何。本库 Round 27 起有意采用“步进按钮常显、hover 用 SurfaceHover 背景 + Text 色”的发现性简化，不含 antd 的 hover 几何/文字主色。Round 107（§115）已补齐初始/hover/disabled 配色目标；Round 108（§116）已补齐 hover 高度几何；常显仍保留。
- 本库 `ant/input.go::NumberInput` 的 battrs 有 `ui.Animate{200ms, Linear, Colors:true}`（覆盖 hover/到达边界禁用），但没有 `Pressed` 背景。改前探针：RoleButton「增加数值」bounds `{X:92,Y:25,W:21,H:15}`；初始背景 `#ffffff`，hover 停稳 `#f5f5f5`；`tt.Press(center,0)` 后虽然有帧请求，背景全程仍 `#f5f5f5`（无 active 底色），值为 12。

### 82.2 实现

- `ant/input.go` 的步进按钮 battrs 在 `s.Hover(...)` 后补 `s.Pressed(s.Background(internal.FillAlter(t)))`（`internal.FillAlter` 即 colorFillAlter）。沿用按钮已有 `ui.Animate{200ms Linear, Colors:true}`，因此 hover `#f5f5f5` ↔ pressed `#fafafa` 走同一 200ms linear 过渡；无需新增动画变量或 API。（Round 107 §115 已撤销 hover 灰底并改 hover 主色文字；press 仍 FillAlter。）
- 不改既有发现性简化（按钮常显、hover SurfaceHover 背景+Text）、到达边界 Disabled（透明/TextMuted）、按钮尺寸/步进值/键盘/点击逻辑与高度几何。（Round 107 §115 已补齐初始/hover/disabled 配色并撤销 hover 灰底；Round 108 §116 已补齐 hover 高度几何；常显仍保留。）

### 82.3 测试、证据

- 新增 `ant/uiux_numberinput_pressed_motion_test.go::TestUIUXNumberInputStepPressedBackgroundTransition`：360×180，Column padding24，NumberInput 值 12、Range 0–99、AriaLabel「数量」，locale zh-Hans。RoleButton「增加数值」bounds `{X:92,Y:25,W:21,H:15}`；采样点 `(b.X+4, b.Y+b.H/2)`（按钮左侧空背景，避开箭头）。
- 初始 bg `#ffffff`；hover 停稳 `#f5f5f5`。`tt.Press(center,0)`：请求帧，首帧 `#f6f6f6` → `#f7f7f7` → `#f8f8f8` → `#f9f9f9` → `#fafafa` 停帧，此时 value 仍 12。`tt.CancelPress()`：请求帧，首帧 `#f9f9f9` → `#f8f8f8` → `#f6f6f6` → `#f5f5f5` 回 hover 并停帧，value 仍 12。测试断言初始/hover 精确色、按下与取消中间色、终态 handleActiveBg `#fafafa`、停帧及值不被取消的按下修改。
- 既有 NumberInput 测试（`TestUIUXNumberInputHoverMotionCSSEase`、`TestUIUXNumberInputStepMotionLinear`、`TestUIUXNumberInputSteppersAlwaysVisibleInsideFrame`、disabled/readonly、步进/键盘、allowClear、非有限值）全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r78_numberinput_pressed_probe_test.go` 已删（日志 `.audit/r78-*`）。

### 82.4 仍保留 / 边界

- 只补 step action 的 active 背景 colorFillAlter；hover 的发现性简化（SurfaceHover 背景+Text，非 antd 的 colorPrimary 文字）与 hover 高度 50%→60% 几何仍保留（§35.4 旧边界）。未改 disabled/exhausted 透明态、尺寸/布局/步进键盘语义。Round 107（§115）已补齐初始/hover/disabled 配色并撤销 hover 灰底；Round 108（§116）已补齐 hover 高度几何；常显仍保留。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Steps `current` 颜色过渡已由 Round 76（§84）补齐、Upload list.js 文件图标/`picture.js:181` 图标 hover、Table expand 图标旋转已由 Round 75（§83）补齐、Table 其余 transition、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 84. Round 76：Steps current 切换颜色 300ms 过渡（持久 stepMotion）（2026-12-26，goal round 76）

### 84.1 对照与缺口

- antd 6.7.2 `steps/style/index.js:82-85` 的 `item-title / item-subtitle / item-content / item-rail` 与 `style/icon.js:31-35` 的 `item-icon`（`background-color / border / color / inset / transform`）声明 300ms transition（未写 timing-function → CSS 默认 ease）。`current` 从一步切到下一步时，等待步的图标底/描边/编号/标题/详情/rail 从 wait 灰转 process 主色；hover（Round 49）同用到这组状态色。
- 本库 `ant/steps.go` 的整段 Steps 在 `ui.Dynamic` 中按 current 重建：§57.4 已登记图标/连接线/文字状态即时切换；hover 虽然已有 300ms `GroupHover + ui.Animate`，但 current 重建节点、补间丢失。直接用 `ui.AnimateColorTo` 与既有 `ui.Animate` 会双重缓动，因此把 hover 也并入持久颜色 target，移除 GroupHover 过渡。

### 84.2 实现

- `ant/steps.go` 新增 `stepMotion`：每个 StepItem 一个持久 `hovered *ui.Signal[bool]` 与 8 个 `AnimateColorTo`（`bg、border、fg、numFg、title、content、rail、dot`），由 `stepsMotionSet(t, current, items, cfg)` 在 Steps 顶部（Dynamic 外）创建一次；target 的 `status()` 用 `stepsClampCurrent(current.Get(), len(items))` + `stepsStatusOf` 推导，hover 条件保持 `cfg.onChange != nil && !it.Disabled && hovered.Get() && !active()` 并以原色阶（`HoverColor(t,t.Accent)` / `BgHoverColor` / error 的 Danger 对应 helper）返回。
- 提取 `stepsIconPalette`（原 `stepsIcon` 的 state/disabled filled/outlined 配色 switch）供 AnimatedColor target 与动态绑定共用；`stepsDotColor` 产出点状圆点 target。`stepsIcon` 改为 `m *stepMotion`：bg/border/fg 通过 `s.Background/BorderColor/TextColor(func() s.Color)`，dot 色用 `m.dot`；数字用 `m.numFg`（hover 数字色也从此来），Check/Close/自定义图标用 `m.fg`；删除静态颜色 switch 与 `GroupHover/ui.Animate` hover 分支，状态语义/Label/ring 绘制/尺寸不变。
- 标题/详情（`stepsTitle`、`stepsSection`、横向 inline content、竖向 title/content）改用 `m.title/m.content` 绑定；删除 `stepsTextHover`。`stepsRail` 改收 `m.rail` 动态背景（默认横向与竖向 rail 都过渡）；`stepsClickable` 在可点击非禁用步骤挂 `OnHover` 写 `m.hovered`。`stepsWaveColor` 仍按 nextStep 取色（Wave 跨重建保持）。
- 颜色补间使用既有 `stepColorMotion`（300ms EaseCSS）。current 变化触发 Dynamic 重建，但新节点读取同一组持久 AnimatedColor，从旧值继续补间；无新公开 API，初始静态色/布局不变。

### 84.3 测试、证据

- 新增 `ant/uiux_steps_current_motion_test.go::TestUIUXStepsCurrentColorTransitions`：720×240，Column padding24 width680，三步 StepsClickable，current=0。第二步 item bounds `{296,24,256,56.001}`、标题 rect `{336,28.8,48,22.4}`、内容 rect `{296,58,256,22.001}`；图标底采样 `(b2.X+9,b2.Y+16)`、图标 24×24 矩形 `uploadMinRGBSum`、rail 采样 `(b1.X+176,b1.Y+16)=(200,40)`。
- 初始：title/content minSum `420`、icon minSum `258`、图标底 `#f5f5f5`、rail `#bfbfbf`。`cur.Set(1)` 请求帧，title/content `420→408→312→210→147→114→96→93`；icon min `258→262→302→345→373→387→394→396`，图标底 `#f5f5f5→#f4f5f5→#f0f5f8→#ebf4fb→#e8f4fd→#e7f4fe→#e6f4ff`，rail `#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧。`cur.Set(0)` 回程也经中间色并精确回到 `420/420/258/#f5f5f5/#bfbfbf` 停帧。
- 新增 `TestUIUXStepsOutlinedCurrentColorTransition`（同布局 StepsOutlined）：图标 24×24 minSum 自 wait `573` 经 `566→516→458→426→407→398→396` 停到 process Accent 色，验证 border/fg 的持久补间。既有 `TestUIUXStepsHoverColorTransition` 仍完全通过且像素序列与改前一致（title `8c8c8c→898d90→7c8ea4→6292cc→4495f8→4096ff`；icon `f5f5f5→e9f1f7→d4e9fb→bde1fe→bae0ff`）。
- 全部 Steps 测试（布局变体/状态/点击语义/Wave 跨重建/窄屏）/ `go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r80_steps_current_probe_test.go` 已删（日志 `.audit/r80-*`）。

### 84.4 仍保留 / 边界

- 本轮补 `current` 变化下的图标 bg/border/fg、title/content、默认横向与竖向 rail、dot 颜色（既有 hover 合并到同组 AnimatedColor，hover 行为/像素不变）。**未补**：titleBelow/dot 横向用 `overlay.Draw` 画的 rail 当时仍按 current 重建取静态色、即时切换（已由 Round 77（§85）补齐）；subtitle 静态色（不随 current 变化）；glyph 数字↔Check↔Close 仍是离散替换（antd 亦只过渡状态色）。`Progress` 百分比环未包含。**Round 78 更正**：dot active 的 8→10 在 antd 只改未注册的 CSS 变量 `--icon-size`，`steps/style/icon.js:32` 的 transition 列表不含 width/height（故直径在 antd 也是瞬时）；`transform/inset` 仅在 transition 列表声明，`status.js` 无状态改其值。本库保持 dot 直径/几何瞬时且不新增 transform、inset 动画，非漏迁。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 85. Round 77：Steps titleBelow/dot 横向 overlay rail 300ms 过渡（Effect 重绘）（2026-12-26，goal round 77）

### 85.1 对照与缺口

- antd 6.7.2 `steps/style/index.js:82-85` 的 `item-rail` 声明 `transition: all ${motionDurationSlow}`（300ms，缺省 CSS ease）；titleBelow/dot 横向的 rail 同样必须随 current 平滑变色。
- 本库 `ant/steps.go::stepsHorizontal` 的 titleBelow/dot 分支因 rail 跨项，用行级 `overlay.Draw` 画（`cfg.dot` 强制 titleBelow=true），颜色取自构建时 `stepsRailColor(t, stepsRailStatus(items,current,…))`。§84 已让默认横/竖 rail 用持久 `stepMotions[i].rail`，但 overlay 的 Draw 闭包不在样式绑定里：`current.Set(1)` 后整块重建时直接取新态色，rail 从 `#bfbfbf` 一帧硬跳 `#1677ff`（改前探针，720×240 StepsTitleVertical）。

### 85.2 实现

- `stepsHorizontal` 的 overlay.Draw 循环中 `color := stepMotions[i].rail.Get()`（不复用构建期 `stepsRailColor`）。Draw 不是响应式样式绑定，因此紧接着用 `ui.Effect(func() { for i := 0; i+1 < len(items); i++ { stepMotions[i].rail.Get() }; overlay.Repaint() })`：Effect 读取全部 rail AnimatedColor 订阅变化，每次补间帧重绘 overlay。Dynamic 重建时新 overlay 读到同一组持久 rail 值，继续补间。
- 默认横/竖 rail 的 `stepsRail` 路径不动；titleBelow 的 dot 模式共用这条 overlay 路径，因此同步修复。布局/rail 起止几何/宽度/垂直坐标不变；无新公开 API，静态外观不变。`stepsRailColor` 仍由 `stepsMotionSet` 使用（另一路 target）。

### 85.3 测试、证据

- 在 `ant/uiux_steps_current_motion_test.go` 新增 `TestUIUXStepsTitleBelowRailColorTransition`：720×240，Column padding24 Fill，steps `StepsTitleVertical` current=0。以 StepProcess 图标的 bounds `{120,24,32,32}` 取中线 y=40，行内最长 `#bfbfbf` 段 x=155 长185（第一步→第二步 rail），采样 `(247,40)`。
- 初始 rail `#bfbfbf`；`cur.Set(1)` 请求帧，`#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧；`cur.Set(0)` 回程同样经过中间色并精确回到 `#bfbfbf`。测试断言静止不请求帧、两个方向的中间色、终态与停帧。
- 既有 Steps current filled/outlined/ hover/布局/Wave 测试全部通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r81_steps_titlebelow_probe_test.go` 已删（日志 `.audit/r81-*`）。

### 85.4 仍保留 / 边界

- 只补 titleBelow/dot 横向 overlay rail 颜色（默认横/竖 rail、dot 色等在 §84；subtitle 静态、glyph 数字↔Check↔Close 离散切换、Progress 百分比环仍未补；dot 8→10 的 width/height 与 transform/inset 经 Round 78 更正为 antd 本身无状态过渡，不补）。未改 overlay 线起止/宽度/位置。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 86. Round 78：Tag 颜色过渡 200ms 改 CSS ease（含 Steps dot 几何边界更正）（2026-12-26，goal round 78）

### 86.1 对照与缺口

- antd 6.7.2 `tag/style/index.js:32` 的 `.ant-tag` 与 `:42-50` 的 `.ant-tag-close-icon` 都声明 `transition: all ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease）。`&:hover` 把关闭图标 `colorIcon` 改为 `colorTextHeading`。
- 本库 `ant/display.go::Tag` 在 Tag 本体和关闭图标各用 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors:true})`；`internal.MotionMid()` 是 200ms **antd motionEaseInOut**（实为 cubic-bezier(0.645,0.045,0.355,1)，见 internal/motion.go）。旧探针（360×120、`Tag("可关闭", TagClosable())`）最暗像素红通道：初始 156 → 96ms Advance 后 86 → 终态 70，progress 0.814（与 EaseAntdInOut(.64)=0.8205 相符），而非 CSS ease(.64)=0.9103；确认曲线缺失而非硬切。

### 86.2 实现

- `ant/display.go` 新增包级 `tagColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并把 Tag 本体的 `ui.Animate`（Colors+Opacity）与关闭图标的 `ui.Animate`（Colors）从 `internal.MotionMid()` 换为 `tagColorMotion`。
- 不改任何颜色/尺寸/GroupHover 状态、Tag 静态外观、Wave 或回调语义；无新 API。`internal.EaseCSS` 已存在，本轮不改 internal。

### 86.3 测试、证据

- 新增 `ant/uiux_tag_close_motion_test.go::TestUIUXTagCloseHoverColorCSSEase`：360×120，Row padding24，`Tag("可关闭", TagClosable())`，locale zh-Hans；RoleButton「关闭」bounds `{X:71,Y:26.5,W:16,H:16}`，最暗像素 `(76,32)`（`stepsDarkestPixel`）。
- 初始红通道 156；`tt.Hover(关闭)` 后请求帧；`tt.Advance(96ms)` 采样 78（仍在过渡中），`tt.Advance(204ms)` 终态 70 并停帧。按红通道 progress=`(156−78)/(156−70)=0.907`，对齐 CSS ease 理论 `EaseCSS(0.64)=0.910`（旧 easeInOut 约 .814）；测试断言 |progress−0.910|≤0.04、非硬切/终态、停帧。另执行 `Advance(16ms)` 确认 hover 结束后不再请求帧。
- 既有 Tag / Display1 相关测试全部通过（TagPresetFill、TagColorCustomFill、TagVariants、Display1TagGeometry、ClickWaveTag、TagOnClickCloseDoesNotBubble 等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r82_tag_close_probe_test.go` 已删（日志 `.audit/r82-*`）。

### 86.4 边界与更正

- 只修 Tag 两处 200ms 过渡曲线（Tag 本体同为 CSS ease，但当前 Tag API 没有会改其颜色/透明度的状态切换，故像素测试针对可观察的关闭图标 hover）。不改 Tag 的颜色/几何/尺寸/动作语义；Wave 的 400ms 慢速环（§wave）另属既有已对齐项。
- **Steps dot 几何更正**：`steps/style/progress-dot.js:31-47` 的 dot active 通过 `--icon-size` 变量从 dotSize=8 改 dotCurrentSize=10；`steps/style/icon.js:32` 的 transition-property 只有 `background-color, border, color, inset, transform`，不含 width/height，且 CSS 自定义属性未注册为可动画。`steps/style/status.js` 不改变 transform/inset（全仓仅 `progress-dot.js:42` 的固定 translate 和 `progress.js:28` 的静态 inset）。所以 dot 8→10 直径在 antd 也瞬时，`transform/inset` 无状态值可过渡；本库保持瞬时并不是漏迁，前两节旧边界已按此更正，不新增假动画。
- MyGo ReduceMotion 仅让 moves（Pose/Position/Size）直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 87. Round 79：Tour 关闭按钮对齐 antd（22×22 / colorIcon / #f0f0f0 hover / 200ms CSS ease）（2026-12-26，goal round 79）

### 87.1 对照与缺口

- antd 6.7.2 `tour/style/index.js:65-87` 的 `.ant-tour-close`：`color: colorIcon`、`background: none`、无边框、`width/height: closeBtnSize`、`borderRadiusSM`；`transition: color/background-color ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease）；`&:hover { color: colorIconHover; background-color: colorBgTextHover }`，`&:active { background-color: colorBgTextActive }`，并有 `genFocusStyle`。`tour/style/index.js:197-199` 的 `prepareComponentToken` 定义 `closeBtnSize = token.fontSize * token.lineHeight`（默认 14×1.5715≈22）。
- 本库 `ant/feedback_more.go::Tour` 此前直接复用 `Button("", ButtonText(), ButtonIcon(Close), Size(Small), …)`：Small 按钮 24×24（`internal.ControlHeight`），初始/文字为正文色、BgHover 为 `internal.FillTertiary`（#f5f5f5）、active 为 Fill、过渡来自 ButtonBase 的 `internal.MotionMid()`（200ms antd motionEaseInOut）。旧探针（800×500：背景 App 按钮 + Tour，`open=false→true` 等入场停稳，locale zh-Hans）量得 RoleButton「关闭」bounds `{X:731,Y:338.999,W:24,H:24}`、初始 minSum 123、bg #ffffff；hover 背景 `#fcfcfc→#f7f7f7→#f5f5f5` 停帧、minSum 123→117；按下背景 `#f4f4f4→#ededed→#dedede→#d9d9d9` 停帧。与 antd 的尺寸、初始图标色、hover 色及曲线均不一致。

### 87.2 实现

- `ant/feedback_more.go` 新增包级 `tourCloseColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并放在 `Tour` 的 godoc 之前（不截断其注释）。
- Tour 关闭 Button 改为先建 `closeBtn := Button("", ButtonText(), ButtonIcon(Close), Size(Small), AriaLabel(loc().Close), OnClick(...))`，再后置 `closeBtn.Style(...)` 覆盖分层：`style.Width(t.FontSize*bodyLineHeight)`、`style.Height(...)`、`TextColor(internal.TextTertiary(t))`、`Hover(Background(internal.FillSecondary(t)), TextColor(style.Palette.Text))`、`Pressed(Background(internal.Fill(t)), TextColor(style.Palette.Text))`、`ui.Animate(&ui.Transition{Animation: tourCloseColorMotion, Colors: true})`。
- `internal.TextTertiary`/`Palette.Text`/`FillSecondary`/`Fill` 对应 antd `colorIcon`/`colorIconHover`/`colorBgTextHover`/`colorBgTextActive`；Small 的圆角仍为 `ControlRadius(Small)=4`（=borderRadiusSM），图标仍继承按钮 TextColor（图标字号 = Small ControlFont = t.FontSize = 14）。保留 Button 的 RoleButton、可读 Label、焦点/键盘激活、点击关闭、透明描边与图标尺寸；无新公开 API。后置 `Style` 的同名常量层覆盖 Button 自身的 Width/Height/颜色与 Transition（MyGo 的 style 分层语义，见 `Element.Style`）。

### 87.3 测试、证据

- 新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseColorAndGeometry`：800×500、背景 App 按钮 + `Tour(open, …)`，`open=false→true` 等入场停稳。关闭 RoleButton bounds `{X:732.999,Y:340.998,W:22.000977,H:22.001007}`（旧 24×24），初始 bg #ffffff、`uploadMinRGBSum` 435（旧 123，TextTertiary/colorIcon）；静止不请求帧。
- hover 请求帧；`tt.Advance(96ms)`（同 Tag 测试的取样时点）背景 R `255→241→240`（#ffffff→#f1f1f1→#f0f0f0），minSum `435→141→117`，96ms 采样时仍请求帧、300ms 停帧且终态精确 #f0f0f0。背景 R progress=`(255−241)/(255−240)=0.933`，对 `EaseCSS(.64)=.910`（8bit 量化；旧 easeInOut 理论约 .821，会偏离 .04 容差）；测试断言 |progress−.910|≤.04。
- `tt.Press(center,0)` 后逐帧：`#ebebeb→#e0e0e0→#dbdbdb→#d9d9d9→#d9d9d9` 停帧；`tt.CancelPress()` 后：`#e2e2e2→#ebebeb→#efefef→#f0f0f0→#f0f0f0` 停帧，精确回 hover 色；各段断中间色/终态/停帧，hover 结束再 Advance(16ms) 不请求帧。全 Tour 测试（`TestTourInternalCurrent`、`TestTourSteps`、`TestTourKeyboardAndModalFocus`、`TestUIUXMotionTourEnterExit`）通过；`go test ./ant -count=1` 通过；临时探针 `ant/r83_tour_close_probe_test.go` 已删（日志 `.audit/r83-*`）。
- `go test ./samples -run '^TestControlScreenshots$' -count=1`：1556 张中仅 4 张 `feedback-12-{light,dark}-{standard,compact}.png`（「引导文案」Tour）变化，系 24→22 的静态尺寸 + TextTertiary 初色导致；已用 Pillow 比对旧/新 bbox（如 light standard 旧白底 179–334 → 新 181–334，底边固定、卡片因 header 行矮 2px；dark compact 仅 73 px 图标区 x431–442、y238–247 变化），确认后重建这 4 张并核对与审过的新图 SHA256 一致，重新跑全套通过。

### 87.4 仍保留 / 边界

- 只对齐 Tour 关闭按钮自身：尺寸 22×22、圆角/图标字号沿用原 Button Small、初始/hover/active 色及 200ms CSS ease。Round 79 时关闭按钮仍在 header Row 的流式布局中（Grow 标题 + Gap 8）；此后 Round 80（§88）已把它改为 antd `.ant-tour-close` 的绝对定位（top/right=padding）并把 header 宽度改为 calc(100%−closeBtnSize)，24→22 的卡片高度问题随之解决。Tour 卡片定位/目标镂空（待公开 target/placement API）、方向键候选/卡片布局等既有边界不变。
- 不改 Confirm 策略，不改 Tour 其它按钮/文案/回调/退出动画/焦点隔离。ReduceMotion 仅让 moves 直达、Colors 仍平滑（既有引擎边界）。
- MyGo ReduceMotion Colors 仍平滑；Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 88. Round 80：Tour 关闭按钮绝对定位 + header 宽度 calc(100%−closeBtnSize)（2026-12-26，goal round 80）

### 88.1 对照与缺口

- antd 6.7.2 `tour/style/index.js:65-79` 的 `.ant-tour-close` 是 `position:absolute; top:padding; insetInlineEnd:padding`，不占 header 的流式宽度；`:96-102` 的 `.ant-tour-header` 声明 `width:calc(100% - closeBtnSize)`（并 `wordBreak:break-word`）。Round 79 后本库仍把关闭 Button 放在 header Row 里（Title `Grow(1)` + Close + `Gap(t.Space(2))`）：标题内容宽被减少 closeBtnSize+gap=30。
- 改前探针（800×500，Light standard，RoleDialog panel 520 宽）：短标题 panel `{X:256,Y:319.998,W:520,H:156.00201}`、标题 rect `{X:277,Y:341.43988,W:447.99902,H:21.117188}`；close `{X:732.999,Y:340.998,W:22.000977,H:22.001007}`，距 panel 上/右各 21（1px 边框+20px padding）。长标题（31 字）panel `{256,299.76462,520,176.23538}`、标题 `{277,320.76462,447.99902,42.234375}`；close `{732.999,320.76462,22.000977,22.001007}`，仍距上/右 21。即标题宽 448=panel 内宽478−close22−gap8，antd 的 header 宽度基准应为456=478−close22；关闭按钮仍参与 header Row 的流式布局。

### 88.2 实现

- `ant/feedback_more.go::Tour` 在 `panel.Children` 内先算 `closeSize := t.FontSize * bodyLineHeight`（Light standard 22.000977）。header Row 改为 `Width(Fill), Align(Center), MinHeight(closeSize), Padding(0, closeSize, 0, 0)` 并去掉原 `Gap(t.Space(2))`；title 仍是唯一 flow 子级（Grow(1) 占满 header 内容宽）。`PaddingEnd=closeSize` 等价 antd `header width:calc(100%-closeBtnSize)`；`MinHeight(closeSize)` 保持 antd 14×1.5715 标题行高（约22），避免去掉22px按钮后短标题行缩到21.117、整卡矮 0.885px。
- 关闭 Button 从 header.Children 移出，成为 panel 的直接子级（在 head 之后、Description 之前）。它的 Style 在 Round 79 的尺寸/三态色/`tourCloseColorMotion` 之前新增 `style.Position(style.Absolute), style.Top(t.Space(5)), style.Right(t.Space(5))`。MyGo 绝对定位按父级 border 内沿（padding box）起算：1px panel 边框+20px padding → 距 panel 上/右 21，与旧 flow 位置逐像素一致。保留 Button 的 RoleButton、Label/关闭动作、焦点/键盘与 Wave；圆角/图标/`closeSize` 不变；无新公开 API。像素 raster 与 1556 张 golden 无变化。

### 88.3 测试、证据

- 在 `ant/uiux_tour_close_motion_test.go` 新增 `TestUIUXTourCloseAbsolutePositionAndHeaderWidth`，short「欢迎」/ long 31 字两子测（800×500，open→true 停稳，locale zh-Hans）：RoleDialog panel 520 宽，RoleButton「关闭」距 panel 上/右均 `21.000`（容差 .1）；标题宽 `455.999`（旧 448）且等于 `panel.W−42−closeButton.W`（容差 .25，范围 455–457）；长标题高 42.234>40 确认换行、标题 Y 与关闭按钮 Y（320.765）在 .2 内一致（absolute 不随 header 高度移动）。改后探针确认短/长 panel H 仍 156.00201/176.23538，close bounds 仍 `{732.999,340.998,22.000977,22.001007}` / `{732.999,320.76462,…}`。临时探针 `ant/r84_tour_layout_probe_test.go` 已删（日志 `.audit/r84-*`）。
- 现有 `TestUIUXTourCloseColorAndGeometry` 仍通过（bounds/颜色/96ms CSS-ease 进度 .933/按下序列/停帧）；全 Tour 测试（`TestTourInternalCurrent`、`TestTourSteps`、`TestTourKeyboardAndModalFocus`、`TestUIUXMotionTourEnterExit`）通过；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化。

### 88.4 仍保留 / 边界

- 本轮只把 Tour 关闭按钮移出 header flow、改为 antd 的 absolute top/right=padding，并用 header 右留白补 `calc(100%−closeBtnSize)`；未改关闭按钮自身的尺寸/颜色/200ms CSS ease（Round79），也未改 Tour 的定位（右下浮动、无 target/placement API）、文字样式、统一 panel padding20 与其它 padding/结构拆分（antd 的 inner/header/description/footer 各自 padding 未重写）。
- 不改 Confirm/Tour 其它按钮、文案、回调、入退场动画或焦点隔离；ReduceMotion 仅让 moves 直达、Colors 仍平滑（引擎边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 89. Round 81：CardHoverable 200ms 阴影/边框过渡改 CSS ease（2026-12-26，goal round 81）

### 89.1 对照与缺口

- antd 6.7.2 `card/style/index.js:253-259` 的 `.ant-card-hoverable` 声明 `transition: box-shadow 200ms, border-color 200ms`（`motionDurationMid`，未写 timing-function → CSS 默认 ease）：hover 时 `borderColor:transparent` 并换成 `boxShadow:cardShadow`。本库 `ant/display.go` 的 CardHoverable 已有 `Hover(Transparent border, cardShadow)` + `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Shadow: true, Colors: true})`，但 `internal.MotionMid()` 是 200ms **antd motionEaseInOut**（EaseAntdInOut，见 `internal/motion.go`），与 antd 的 CSS 默认 ease 不一致。
- 旧探针（300×200，Column padding16，`Card("悬停查看", Paragraph("说明"), CardHoverable())`）：初始底边框为 `colorBorderSecondary` #f0f0f0，静止不请求帧；Hover 后请求帧，96ms 采样底边框 `#fcfcfc`，300ms 终态白色并停帧。边框红通道 progress=`(240−252)/(240−255)=0.80`，对 EaseAntdInOut(.64)=.821（8bit 量化），而非 CSS ease(.64)=.910。阴影下方固定像素轨迹随模糊/透明度非线性（最高差异像素 .745），不用于曲线断言。

### 89.2 实现

- `ant/display.go` 新增包级 `cardHoverMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`（对齐上述 card/style 的默认 ease），并把 CardHoverable 的 `ui.Animate` 从 `internal.MotionMid()` 换为 `cardHoverMotion`；仍为同一 `Shadow:true, Colors:true` 过渡(200ms)、同一 hover 目标（透明边框 + cardShadow 三层阴影）、同尺寸/布局/语义，无新 API。`display.go` 中 `MotionMid()` 仅此一处使用，无其它 Card 过渡被改。

### 89.3 测试、证据

- 新增 `ant/uiux_card_hover_motion_test.go::TestUIUXCardHoverBorderCSSEase`（300×200，Light standard，locale zh-Hans）：从初始图底向上扫描一条 ≥120px 的 #f0f0f0 连续底边框横线并取中点（避开圆角）。Hover 后 96ms 采样：`240→254→255`，R progress=`(240−254)/(240−255)=0.933`，对 `EaseCSS(.64)=.910`（旧 EaseAntdInOut 同点为 .80）；测试断言 |progress−.910|≤.04、中间非端点、终态 #ffffff、300ms 停帧及 hover 后 Advance16ms 不再请求帧。
- 全 Card 测试通过（`TestDisplay1CardHoverableShadow`、`TestDisplay1CardStateCombinations`、`TestCardLayout` 等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r85_card_hover_probe_test.go` 已删（日志 `.audit/r85-*`）。

### 89.4 仍保留 / 边界

- 只修 CardHoverable 的 200ms 阴影/边框过渡曲线（同一时长、目标与阴影不变）；未迁 `card/style/index.js:72` 的 CardGrid `all 200ms`，也未给 `card-actions`/`card-meta` 的 a/icon hover color 200ms 新加相应路径（本地 actions 内容为调用方任意闭包，沿用既有实现）。Card 尺寸/内边距/阴影形状/标题/extra/actions 布局未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Shadow 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 90. Round 82：Radio 外环 hover 200ms 过渡改 CSS ease（2026-12-26，goal round 82）

### 90.1 对照与缺口

- antd 6.7.2 `radio/style/index.js:143-158`：`.ant-radio` 外环本体（16px）有 `transition: all ${motionDurationMid}`（200ms，未写 timing-function → CSS 默认 ease）；`:188-189` 的未禁 hover 设 `borderColor: colorPrimary`。内点 `:after`（`:161-174`）另走 `300ms motionEaseInOutCirc`，不在本轮改动。
- 本库 `ant/checkbox.go` 的 Radio 外环 `dot`（16px Box）此前挂 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors: true, Shadow: true})`——`internal.MotionMid()` 是 200ms antd EaseAntdInOut，注释只记“圆环另走 200ms”。旧探针（360×140，Column padding24，`val="b"`，RadioGroup：甲/乙/丙）RoleRadio「甲」bounds `{24,24,38,18.47754}`；`Hover("甲")` 后 `FrameRequested=true`，96ms 像素 `(31,25)`：`#dadada(218,218,218) → #3c8bf8(60,139,248) → #1a79ff(26,121,255)`，R/G/B progress `.823/.814/.811`，与 EaseAntdInOut(.64)=.821 相符而非 CSS ease(.64)=.910。静止不请求帧，300ms 停帧。

### 90.2 实现

- `ant/checkbox.go` 顶部新增 `radioRingColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`；把 Radio 外环 `dot` 的 `ui.Animate` 从 `internal.MotionMid()` 换为 `radioRingColorMotion`（仍 `Colors:true, Shadow:true`、200ms）。内点 300ms EaseInOutCirc 路径不动；尺寸/圆角/颜色/disabled/未选 hover 目标（border→Accent）与点击/焦点/波形语义不变，无新 API。

### 90.3 测试、证据

- 新增 `ant/uiux_radio_ring_motion_test.go::TestUIUXRadioRingHoverCSSEase`（360×140，Column padding24，val="b"，RadioGroup 甲/乙/丙）：对未选「甲」`Hover` 后 96ms 在 RoleRadio bounds 内扫描变化最大像素，得 `(31,25)`；R `218→43→26`，progress `.911`，对 `EaseCSS(.64)=.910`（旧 EaseAntdInOut 同点约 .821）。断言中间非端点、终态主色色相、300ms 停帧、之后 Advance16ms 不再请求帧；静止不请求帧。
- 全 Radio/Checkbox 测试通过（`TestRadioGroupSelection`、`TestUIUXSelectionRadioGroupHorizontal`、`TestUIUXClickWaveRadioQuick`、Checkbox 组/重建/禁用等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r86_radio_hover_probe_test.go` 已删（日志 `.audit/r86-*`）。

### 90.4 仍保留 / 边界

- 只改 Radio 外环的颜色过渡曲线；内点 300ms EaseInOutCirc、200ms 时长、目标色、圆形尺寸、焦点环/点击 Wave/选中逻辑均不动。另记录未改的静态目标差异：antd `radio/style/index.js:191-193` 选中 hover 时背景为 `colorPrimaryHover` 且 border 为 `transparent`，本库选中分支当前 hover 仍把 border 设为 HoverColor(Accent)（`s.Hover(...BorderColor(hover))`）——这属静态 hover 目标，本轮只为曲线改名；该目标差已由 Round 93 §101 补齐。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 91. Round 83：Segmented 分段 hover/pressed 200ms 过渡改 CSS ease（2026-12-26，goal round 83）

### 91.1 对照与缺口

- antd 6.7.2 `segmented/style/index.js:76-107`：`.ant-segmented-item` 的 `color` 为 200ms transition（:80），`&::after` 的 `opacity` / `background-color` 也是 200ms（:107）；均 `motionDurationMid` 未写 timing-function → CSS 默认 ease。只有 thumb 的 `transform`/`width` 是显式 `300ms motionEaseInOut`（:198-201）。本库 `ant/segmented.go` 的 item 级 `ui.Animate{Animation: internal.MotionMid(), Colors:true}`（原 :97）用 200ms antd EaseAntdInOut，管的是 Hover/pressed 背景（FillSecondary/Fill）等 Colors；thumb 的 `thumbAnim` 已用 300ms EaseAntdInOut，正确。
- 旧探针（420×180，Column padding24，val=1，Segmented 一/二/三）：未选「一」label rect `{37,30.76123,14,18.47754}`，采样点 `(31,40)` 初始 `#f5f5f5`(245)。Hover→96ms=241→300ms=240（query req=true→false），5 个 RGB 阶的 8bit 量化把旧 .821 与 CSS .910 都压到 .8/1.0，不能判曲线。改以 hover 停稳（#f0=240）后 `tt.Press(pt,0)`（自带一次 Frame，不再额外 Frame）→96ms=221→300ms=217（#d9d9d9，colorFill）：旧 progress `(240−221)/(240−217)=.826`，对应 EaseAntdInOut(.64)=.821（新 CSS ease 应 .910）。

### 91.2 实现

- `ant/segmented.go` 新增包级 `segmentedItemColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并把 item base 的 `ui.Animate(&ui.Transition{Animation: internal.MotionMid(), Colors:true})` 换为该 motion（仍 `Colors:true`，200ms）。`thumbAnim` 的 transform/width 300ms EaseAntdInOut 不变；item 高度/内边距/圆角、hover/pressed 目标色、选中 thumb 的几何/滑移、disabled、焦点/键盘、Wave、无障碍语义均不变，无新 API。

### 91.3 测试、证据

- 新增 `ant/uiux_segmented_item_motion_test.go::TestUIUXSegmentedItemPressedCSSEase`（420×180，Light standard，locale zh-Hans）：初始 p=(31,40)；`Hover("一")` 请求帧并等 300ms 停帧；`Press(pt,0)` 后 96ms=219（中途 req=true），300ms=217（#d9d9d9）且 req=false，progress `(240−219)/(240−217)=.913`，对 `EaseCSS(.64)=.910`（旧 EaseAntdInOut 同法 .826）；断言中间非端点、终态精确 #d9d9d9、之后 Advance16ms 不请求、选中值仍为1。改动后 hover 96ms 采样为 240（5 阶量化变 1.0，不用于断言）。
- 全 Segmented 测试通过（`TestRateAndSegmented`、`TestUIUXSelectionSegmentedHoverAndPressed`、`…Disabled`、`…ItemRadius`、`TestUIUXSelectionSegmentedThumbSlides`）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r87_segmented_hover_probe_test.go` 已删（日志 `.audit/r87-*`）。

### 91.4 仍保留 / 边界

- 只改 Segmented item 的 Colors 200ms 曲线；不改 item 文本的独立 hover 颜色目标（antd itemHoverColor 相关未另加路径）、不改选中 thumb 300ms EaseAntdInOut、container 的 `all 200ms`、尺寸/内边距/圆角/选中逻辑/焦点/Wave。`button.go` / `floatbutton` / Collapse/Collapsible 的 MotionMid 经核对是 antd 显式 easeInOut，未动。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Slider 200/300ms 曲线已由 Round 84（§92）补齐；Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 92. Round 84：Slider rail/track/handle/dot 过渡改 CSS ease（2026-12-26，goal round 84）

### 92.1 对照与缺口

- antd 6.7.2 `slider/style/index.js:49-57` 的 rail / track `background-color` 是 200ms transition；`:85-133` 的 handle `::after` 对 `inset-inline-start / inset-block-start / width / height / box-shadow / outline` 各声明 200ms；`:162-170` 的 dot `border-color` 为 300ms。均 `motionDuration*` 未写 timing-function → CSS 默认 ease。本库 `ant/slider.go` 的 hoverP/activeP 用 `ui.AnimateTo(..., internal.MotionMid())`（200ms EaseAntdInOut），dotP 用 `internal.MotionSlow()`（300ms EaseAntdInOut），曲线不对。
- 旧探针（480×96，Column padding24/Width Fill，value=50，AriaLabel「音量」，Width360；slider rect `{24,24,360,20}`）：① root hover 25% 处：96ms 最大变化像素 `(201,30)` `(145,202,255)→(112,181,255)→(105,177,255)`，R progress `.825`、G `.840`，对 EaseAntdInOut(.64)=.821（CSS .910）；② MoveTo 50% handle center 后：距中心 (+9,0) 的 halo 点 `(213,34)` `(240,240,240)→(204,220,243)→(196,216,243)`，R progress `.818`（G .833），对 EaseAntdInOut；最大差异像素 `(203,28)` 是值气泡文本出现，未用作曲线采样；③ marks 0/50/100 时非激活 100 的 dot 最大差异 `(378,30)` `241→233→218`，R progress `.348`，对 EaseAntdInOut(128/300=.4267)=.329（CSS .719）。

### 92.2 实现

- `ant/slider.go` 顶部新增 `sliderStateMotion = ui.Animation{Duration:200ms, Ease:internal.EaseCSS}` 与 `sliderDotStateMotion = ui.Animation{Duration:300ms, Ease:internal.EaseCSS}`；把唯一 7 处 AnimateTo 的 animation 换掉：单值 Slider 的 hoverP/activeP→sliderStateMotion、dotP→sliderDotStateMotion；RangeSlider 的 hoverP/act0P/act1P→sliderStateMotion、dotP→sliderDotStateMotion。时长/插值目标/各颜色、尺寸与 halo 公式不变；无新 API。
- 注释补明 rail/track/handle（200ms）与 dot（300ms）均默认 CSS ease。未改 Slider/RangeSlider 的几何、命中、按键、焦点、标尺点击、value bubble、disabled 等。

### 92.3 测试、证据

- 新增 `ant/uiux_slider_state_motion_test.go` 三测：`TestUIUXSliderHoverTrackColorCSSEase`（root hover 96ms 自动取 bounds 内最大差异点 `(201,30)`；改后 mid `(109,179,255)`，progress `.900 / .920`）；`TestUIUXSliderHandleActiveHaloCSSEase`（root hover 停稳→MoveTo handle→96ms：halo `(213,34)` mid `(201,218,243)`，R progress `.886`，旧 .818）；`TestUIUXSliderDotBorderCSSEase`（marks 0/50/100→root hover→96ms：dot `(378,30)` mid 224，progress `.739` vs `EaseCSS(128/300)=.719`，旧 .348）。三测各断言中间色、300ms 停帧、之后 Advance16ms 不请求；误差容差 ±.04。
- 全部 Slider/RangeSlider 测试通过（`TestSliderSetValue`、`TestSliderMarksRenders`、`TestUIUXSliderHoverScope`、`TestUIUXSliderKeyboardFocusVisible`、`TestUIUXRangeSliderKeyboardFocusVisible`、气泡/标尺点击/紧凑覆盖等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r88_slider_hover_probe_test.go` 已删（日志 `.audit/r88-*`）。

### 92.4 仍保留 / 边界

- 本轮只改 Slider/RangeSlider 的 200/300ms 曲线，不改插值目标或过渡属性。像素曲线断言使用单值 Slider；RangeSlider 同源 4 处 AnimateTo 一并换为同两个 motion，仅由既有 RangeSlider 测试覆盖（未新增 RangeSlider 像素曲线断言）。Slider marks 的文本颜色旁路（`sliderMarkText` 等）与 dot 的 live/idle 颜色目标不变。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 93. Round 85：Table 排序表头 caret 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 85）

### 93.1 对照与缺口

- antd 6.7.2 `table/style/sorter.js:67-88` 的 `.ant-table-column-sorter`：`color: headerIconColor`、`transition: color ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）；`.active` 为 `colorPrimary`，整列表头 `.column-sorters:hover .column-sorter` 为 `headerIconHoverColor`（hover 整格时箭头从 idle 灰→hover 灰；激活方向保持主色）。
- 本库 `ant/table.go` 的两枚实心 CaretUp/CaretDown 各挂 `ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Colors: true})`——`internal.MotionSlow()` 是 300ms EaseAntdInOut；旧探针（760×260 Table，可排序列 部门/人数，Column padding24，等 400ms 后 Role 区域 idle）MoveTo `部门` 表头 Center→96ms：最深灰 `176→148→103`，progress `.384`（EaseAntdInOut(128/300=.4267)=.329；灰度合成/抗锯齿有量化偏差），CSS ease 应为 .719。

### 93.2 实现

- `ant/table.go` 顶部新增 `tableSorterColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（紧跟 tableColorMotion）；把两枚 CaretUp/CaretDown 的 `ui.Animate{Animation: internal.MotionSlow(), Colors:true}` 换为该 motion。仍 `Colors:true`、300ms；idle/hover/active 色阶、sorter 几何、标题排序循环、aria-sort/键盘、表头背景 200ms `tableColorMotion` 均不变，无新 API。

### 93.3 测试、证据

- 新增 `ant/uiux_table_sorter_motion_test.go::TestUIUXTableSorterColorCSSEase`（760×260，Column padding24，Table 部门/人数/备注），沿用 `uiuxCaretStatIn` 的 sorter 几何采样：`MoveTo(header.Center())`→96ms `darkestGray 176→122→103`，progress `.740`，对 `EaseCSS(128/300)=.719`（旧 .384），300ms 停帧；断言中间值/终态约 103、之后 Advance16ms 不请求帧。`MoveTo` 后 `FrameRequested`、96ms 仍在过渡中均由测试锁定。
- 全 Table 测试通过（`TestUIUXTableSorterCaret` 原有三态/移出/三次点击断言、`TestUIUXTableSorterCaret` 原 hover 100ms 仍通过；`TestUIUXTableHeaderHoverColorTransition`、`TestUIUXTableRowHoverColorTransition`、`TestUIUXTableExpandArrowRotation`、排序/分页/展开/无障碍等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r89_table_sorter_probe_test.go` 已删（日志 `.audit/r89-*`）。

### 93.4 仍保留 / 边界

- 本轮只改排序表头两枚 caret 的 color 300ms 曲线；不改 sorter 位置/大小/实心形状，不改 click 排序方向/aria-sort/键盘，不改表头背景 200ms `tableColorMotion` 或 `sorter.js:16` `.column-has-sorters` 的 `transition: all 300ms` 其它属性/其它 transition。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 94. Round 86：Tabs 线型页签 hover/激活 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 86）

### 94.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:544-546` 的线型 `.ant-tabs-tab-btn` 声明 `transition: all 300ms`（`motionDurationSlow`，未写 timing-function → CSS 默认 ease）；hover/激活改变 color，也由该 transition 补间。卡片页签在 :799 处另显式 `motionEaseInOut`，不应混用；竖向 tabs 由独立 `tabsVertical` 实现。
- 本库 `ant/tabs.go` 的 `tabsLineTab` 原在 attrs 中挂 `ui.Animate(&ui.Transition{Animation: internal.MotionSlow(), Colors: true})`（300ms EaseAntdInOut），并把注释误写为“antd Tabs：页签颜色 / 底色 / 边框 300ms easeInOut 过渡”。旧探针（560×120，Column padding24，val=0，Tabs 概览/明细/设置）：`tt.Find("明细")` rect `{X:84,Y:36,W:28,H:18.47754}`，`stepsDarkestPixel` 得 `(92,40)`；初始 `(31,31,31)`，Hover 后 96ms `(42,71,105)`、300ms `(64,150,255)`（HoverColor Accent），B progress `.330`，对 EaseAntdInOut(128/300=.4267)=.329（CSS ease 应 .719）。

### 94.2 实现

- `ant/tabs.go` 顶部新增包级 `tabsLineColorMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`；把 `tabsLineTab` 的 Colors `ui.Animate` 从 `internal.MotionSlow()` 换为它，并改正注释为“线型 `.ant-tabs-tab-btn` 300ms 默认 CSS ease”。
- 仅这条线型 tab 的 Colors 动画改动；`tabsCardTab` 的 402/439 两处 `MotionSlow()`（antd 明确 easeInOut）保留；`tabsVertical` 的独立实现/墨条/换行/居中 ink 的 EaseCSS 路径均未改；颜色目标、字号/内边距、选中/禁用/键盘/aria、点击切换与布局不变，无新 API。

### 94.3 测试、证据

- 新增 `ant/uiux_tabs_line_motion_test.go::TestUIUXTabsLineItemHoverCSSEase`（560×120，Column padding24，val=0，Tabs 概览/明细/设置）：取未选「明细」rect 的最暗像素 `(92,40)`，`Hover` 后 96ms 为 `(55,117,192)`、300ms `(64,150,255)`，B progress `.719`，对 `EaseCSS(.4267)=.719`（旧 .330）；断言中间非端点、终态 accent 色相、300ms 停帧、之后 Advance16ms 不再请求帧。初始无帧请求。
- 全 Tabs 测试通过（`TestTabsClampsOutOfRange`、`TestTabsDisabledNotSelectable`、`TestTabsOnChange`、`TestUIUXMotionTabsCardUnderline`、`…WrapUnderline`、`…VerticalIndicator`、`TestUIUXNavigationTabs*`/居中 ink/roving、`ExampleTabs` 等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r90_tabs_line_probe_test.go` 已删（日志 `.audit/r90-*`）。

### 94.4 仍保留 / 边界

- 本轮只改线型 Tabs 的 Colors 300ms 曲线；不改卡片 tabs 的 easeInOut/MotionSlow、竖向 tabs、墨条几何/opacity、Tabs 的其它 `all 300ms` 属性、颜色目标、选中/键盘/aria/布局。`line188` 下拉菜单项等其它 Tabs transition 未涉及。
- MyGo ReduceMotion 仅让 moves 直达，Colors 仍平滑（既有边界）。Image 缩略图 hover 遮罩已由 Round 87（§95）补齐；Sidebar 箭头等剩余 MotionSlow/MotionMid 用法仍需后续核对；Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 95. Round 87：Image 缩略图 hover 遮罩 300ms opacity 过渡改 CSS ease（2026-12-26，goal round 87）

### 95.1 对照与缺口

- antd 6.7.2 `image/style/index.js:18-33` 的 `.ant-image-cover` 是 `transition: opacity ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）；根 `:hover, :focus-visible` 把 cover opacity 设 1（初始 0）。本库 `ant/media.go::imageThumb` 的 cover 用 `ui.Animate{Animation: internal.MotionSlow(), Opacity: true}` 驱动 hover GroupHover 与 FocusVisible opacity 1，`MotionSlow()` 是 300ms EaseAntdInOut，曲线不对。
- 旧探针（240×160，白 bitmap，`Image(width=8)`，`display2Rect` 得缩略图 rect `{0,0,32,64}`）：中心 `(16,32)` R 通道初始 255，Hover→96ms 243→300ms 220（mask 略低于纯30%合成；以实际端值为基准），progress `(255−243)/(255−220)=.343`，对 EaseAntdInOut(128/300=.4267)=.329（CSS ease 应 .719）。

### 95.2 实现

- `ant/media.go` 顶部新增 `imageHoverCoverMotion = ui.Animation{Duration: 300ms, Ease: internal.EaseCSS}`（紧跟 imagePreviewMotion）；把 `imageThumb` cover Style 的 `ui.Animate{...Opacity:true}` 从 `internal.MotionSlow()` 换成该 motion。hover/focus-visible 的同一 opacity 过渡都换用 CSS ease；遮罩 30% 黑底、Eye 图标、尺寸/圆角/点击预览与 helper 不变，无新 API。

### 95.3 测试、证据

- 新增 `ant/uiux_image_cover_motion_test.go::TestUIUXImageCoverHoverCSSEase`（240×160，白 bitmap，ImageWidth8，`display2Rect(tt,"放大预览")` 缩略图 `{0,0,32,64}`，采样中心 `(16,32)`）：初始 R255（无帧请求）→Hover 96ms=230、300ms=220，progress `.714`，对 `EaseCSS(128/300)=.719`（旧 .343）；断言中间非端点、终态变暗、300ms 停帧、之后 Advance16ms 不再请求。原 `TestDisplay2ImageHoverAndFocusCover`（hover + focus-visible 遮罩）通过。
- 全 Image 测试通过（`TestImageAndColorPickerRender`、`TestImagePreviewToolbar`、`TestDisplay2ImageGroupSwitch`、`TestUIUXImagePreviewControlTransitions` 三子测等）；`go test ./ant -count=1` 通过；1556 张 `TestControlScreenshots` 通过且无静态变化；临时探针 `ant/r91_image_cover_probe_test.go` 已删（日志 `.audit/r91-*`）。

### 95.4 仍保留 / 边界

- 本轮只改 Image 缩略图 cover 的 opacity 300ms 曲线；不改预览层本身（Dialog 入场/退场、mask backdrop-filter、img transform、preview 控制按钮与工具条已分别走 EaseCSS）。不改遮罩颜色/30% alpha/Eye 图标尺寸/缩略图布局；焦点可见性显示遮罩的行为仍由既有 FocusVisible 绑定。
- MyGo ReduceMotion 仅让 moves 直达，Opacity/Colors 仍平滑（既有边界）。Sidebar 箭头 MotionSlow 与 SidebarSection MotionMid 的 antd 依据已由 Round 88（§96）核对：antd 对应伪元素/折叠规则明确 easeInOut，无需改。Upload list.js 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 96. Round 88：Anchor 墨条 top 300ms 过渡改 CSS ease-in-out（2026-12-26，goal round 88）

### 96.1 对照与缺口

- antd 6.7.2 `anchor/style/index.js:59-64` 的垂直 `.ant-anchor-ink` 声明 `transition: top ${motionDurationSlow} ease-in-out`：300ms，**CSS ease-in-out 关键字**（cubic-bezier(0.42, 0, 0.58, 1)，即 `internal.EaseInOutCSS`）；水平 Anchor（:111-117）的 `left, width` 也是 `ease-in-out`。本库只实现垂直 Anchor。
- `ant/feedback_more.go::Anchor` 的 `inkY` 原用 `ui.Animation{Duration: 300ms, Ease: ui.EaseInOut}`——`ui.EaseInOut` 是 MyGo 的三次方 ease-in-out（t<0.5 时 4t³），不是 CSS 贝塞尔 ease-in-out；注释误写“同 antd motionDurationMid”。旧探针（500×240，Column padding16，Anchor 概览/明细/设置，active=a1）：墨条 top 初始 20，点击「设置」→96ms top 39→300ms top 80；progress `(39−20)/(80−20)=.317`，对三次方 `ui.EaseInOut(128/300=.4267)=.311`（CSS ease-in-out 应 .375）。

### 96.2 实现

- `ant/feedback_more.go` 的 `inkY` AnimateTo 改为 `ui.Animation{Duration: 300ms, Ease: internal.EaseInOutCSS}`，并更正注释为 anchor/style/index.js:59-64 的 `top 300ms ease-in-out`。只改墨条 top 位置曲线；激活项下标→目标 y 的算法、墨条 2px 宽 22px 高几何、标题色 300ms EaseCSS、点击/回读/语义不变。
- 本轮同时核对了前几轮 backlog 中悬而未决的 `MotionSlow/MotionMid`：antd `menu/style/index.js:88-96` 的 SubMenu 箭头伪元素 transform 是 300ms `motionEaseInOut`（:79-86 的容器 transform/opacity 无 easing，但 inline ∨→∧ 实际由伪元素旋转完成；本地 ScaleY 近似用 MotionSlow 正确）；`style/motion/collapse.js:10-13` 的 motion-collapse 为 height/opacity 200ms `motionEaseInOut`（本地 SidebarSection MotionMid 正确）；Segmented thumb `segmented/style/index.js:201` 为 300ms 显式 easeInOut；Upload picture-card `upload/style/motion.js:30-31` 为 300ms easeInOutCirc；Progress 线形 :106 为 300ms easeInOutCirc、steps item :240 为 `all 300ms` 默认 ease（本地分别已用 EaseInOutCirc / EaseCSS）。以上均不改。

### 96.3 测试

- 新增 `ant/uiux_anchor_ink_motion_test.go::TestUIUXAnchorInkCSSEaseInOut`（500×240，padding16，active=a1）：点「设置」后 96ms 墨条 top `20→43→80`，progress `.383` vs `EaseInOutCSS(128/300)=.375`（1px 量化≈.017；旧 `.317`/三次方 `.311`），300ms 停帧、之后 16ms 不再请求。锚点/标题色/几何不变。
- 全 Anchor 相关测试、`go test ./ant -count=1`、1556 张 `TestControlScreenshots`（无静态变化）通过；临时探针 `ant/r92_anchor_ink_probe_test.go` 已删，日志 `.audit/r92-*`。门禁与全量测试随后同 §96 提交记录。

### 96.4 仍保留 / 边界

- 本轮只改垂直 Anchor 墨条 top 的 300ms 曲线；标题色仍走 §81 的 `anchorTitleMotion`（300ms EaseCSS），不改水平 Anchor（本地未实现）、条目几何/滚动/点击语义。其它 MyGo 通用缓动（如 Carousel `ui.EaseOut`）未在本次核对范围内，未动。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Upload `list.js` 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 97. Round 89：Badge processing 脉冲圆环 1.2s 循环 keyframes 改 CSS ease-in-out（2026-12-26，goal round 89）

### 97.1 对照与缺口

- antd 6.7.2 `badge/style/index.js:188-191` 的 `.ant-badge-status-processing::after`：`animationName: antStatusProcessing`、`animationDuration: badgeProcessingDuration`（1.2s）、`animationIterationCount: infinite`、`animationTimingFunction: 'ease-in-out'`（CSS 关键字 cubic-bezier(.42,0,.58,1)，即 `internal.EaseInOutCSS`）；`antStatusProcessing` keyframes（:4-12）为 0% scale(.8)/opacity .5 → 100% scale(2.4)/opacity 0。
- 本库 `ant/display.go::BadgeStatus` 用两个绘制期 `ui.Keyframes` 复刻该脉冲（1200ms、RepeatForever、0.8→2.4 与 .5→0），但 Ease 用 MyGo 三次方 `ui.EaseInOut`（t<.5 → 4t³）：t=.24 时 .0553（CSS .1188），t=.32 时 .1311（CSS .2135）。旧探针（240×40，Row padding8，BadgeStatusProcessing「部署中」，text rect X=22，采样 x<21 的纯 dot/环区域，背景 (255,255,255)，阈值 d>9）：基线 `changed=32, sumDef=10090`；旧 cubic 288ms `changed 32 / sumDef 10264`、384ms `52 / 11568`（maxR² 13→20）。

### 97.2 实现

- `ant/display.go` 中 `BadgeStatusProcessing` 的 scale 与 fade 两个 `ui.Keyframes` 末帧 Ease 改为 `internal.EaseInOutCSS`，并补准注释（badge/style/index.js:188-191 的 `animationTimingFunction: 'ease-in-out'`）。1200ms 时长、RepeatForever、0.8→2.4 / .5→0 端点、1px 环颜色/几何、dot/文字位置、ReduceMotion 时不建动画等均不变，无新 API。

### 97.3 测试与 golden

- 新增 `ant/uiux_badge_ring_motion_test.go::TestUIUXBadgeProcessingRingCSSEaseInOut`（240×40，`ui.Row` padding8）：用与探针相同的三次 96ms Advance（一次 Advance(288ms) 会少算末帧）测 t0 / 288ms / 384ms：`changed/sumDef` 为 `32/10090 → 44/10826 → 60/12336`（旧 cubic `32/10264 → 52/11568`），断言 288ms 色差增量 ≥600、384ms ≥1900 且环像素数增长（旧曲线达不到）。全 Badge 测试（含 `TestDisplay1BadgeProcessingPulse`、`TestDisplay1BadgeCountContrast` 等）通过。
- 4 张 `samples/testdata/golden/controls/display-03-{light,dark}-{standard,compact}.png` 因该示例含 processing Badge，重新生成并通过：以 light-standard 字节对比，旧/新 PNG 仅 12 个像素变化（x16–21、y50–54，即徽标圆环左上区域），其余静态画面完全一致；golden 1556 张随后全过。临时探针 `ant/r93_badge_ring_probe_test.go` 已删，日志 `.audit/r93-*`。

### 97.4 仍保留 / 边界

- 本轮只改 processing 状态脉冲圆环 scale/fade 的 keyframe 曲线；其它 Badge 状态/计数/点、其它动画、data/geometry 均未动。Carousel 的 `ui.EaseOut` 等 MyGo 通用缓动仍未审计。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Upload `list.js` 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 98. Round 90：Carousel 切页 500ms CSS ease + autoplay 点进度 CSS ease-out（2026-12-26，goal round 90）

### 98.1 对照与缺口

- antd 6.7.2 `carousel/index.js` 把 Carousel 属性透传给 `@ant-design/react-slick`（~2.0.0），只显式传 `autoplaySpeed` 等，不覆盖 `speed` / `cssEase`。该包 `es/default-props.js` 默认 **`speed: 500`、`cssEase: "ease"`**；`es/utils/innerSliderUtils.js::getTrackAnimateCSS` 写 `style.transition = "transform " + spec.speed + "ms " + spec.cssEase` → **`transform 500ms ease`**（CSS 默认 ease）。本库 `ant/carousel.go` 的 slide 原用 `250ms ui.EaseOut`（MyGo 三次方），时长与曲线都不对。
- autoplay 当前点进度：antd `carousel/style/index.js:160-166,243-254` 对 `.slick-active::after` 的 width 0→dotActiveWidth 动画声明 `animationTimingFunction: 'ease-out'`（CSS ease-out 关键字）。本库 `dotProgress` 用 16→24 的宽度进度近似，原先也用 `ui.EaseOut`（三次方）。⇒ 改 `internal.EaseOutCSS`。
- 旧探针（600×300，两页 H3「第一页/第二页」+ 默认 dots）：第一页 rect.X=264。Tester 的 Click 自身结束在 t=16ms（末尾 Frame），`Advance(d)` 末尾再 Frame → `Advance(96)` 后 t=128ms。旧 250ms EaseOut 在 t=128ms 得 X=333.73 → progress `(864−333.73)/600=.884`，精确等于 EaseOut(.512)=1−.488³=.8838；约 256ms 到 X=264，~320ms 停帧。autoplay 2s 下 dot 可见宽度（叠加 dot 自身 300ms Size EaseCSS 过渡）128ms=16.406、548ms=18.521。

### 98.2 实现

- `ant/carousel.go` 顶部新增 `carouselSlideMotion = ui.Animation{Duration: 500ms, Ease: internal.EaseCSS}`，`slide := ui.NewAnimated(0, carouselSlideMotion)`；注释 250ms→500ms CSS ease，并注明 slick default-props / getTrackAnimateCSS 依据。
- `dotProgress` 的 Ease 从 `ui.EaseOut` 换为 `internal.EaseOutCSS`（Duration 仍为 `cfg.autoplay`；antd :243-254 的 ease-out 关键字）。仍然只改当前页内容层的滑入与自动点进度；方向判定、页面/Dynamic、dot Size/Colors 300ms、箭头 300ms、点击/键盘/aria 与 API 不变。§11 旧 backlog 的 “Carousel 250/300ms” 中 250ms slide 至此关闭（300ms dots/arrow 已在 §11 完成）。

### 98.3 测试

- 新增 `ant/uiux_carousel_motion_test.go::TestUIUXCarouselSlide500msCSSEase`：点「第 2 页」后 t16 progress `.018` vs `EaseCSS(.032)=.018`；`Advance(96)` 后 t128 X=610.99 → progress `.422` vs `EaseCSS(.256)=.4217`（旧 .884）；再 `Advance(48)` 后 t192 progress `.659` vs `EaseCSS(.384)=.6591`；FrameRequested 持续到累计 ~512ms（断言 448..600，旧 ~320 停），终态 X=264 后停帧、之后 Advance16 不再请求。
- 新增 `TestUIUXCarouselDotProgressCSSEaseOut`（autoplay 2s）：自开始 t128ms width=16.234、t548ms width=17.600（旧 cubic 16.406 / 18.521；叠加 300ms Size 平滑后观测），断言 CSS ease-out 的较早/较慢区间；现有 `TestCarouselDotsAndProgress`、`TestCarouselAutoplay`、`TestCarouselHoverPausesAutoplay` 等全部通过。
- 全 Carousel/ant、1556 张 golden（无静态变化，autoplay 示例截图未受影响）通过；临时探针 `ant/r94_carousel_slide_probe_test.go`、`ant/r94_carousel_dot_probe_test.go` 已删，日志 `.audit/r94-*`。

### 98.4 仍保留 / 边界

- 本轮只对齐 slide 的 500ms/CSS ease 与 dotProgress 的 CSS ease-out；本地仍用“当前页内容从 ±100% 滑回 0”的近似，并非 antd slick 整条 track 同时移动相邻两页；dotProgress 仍是 16→24 宽度近似而非 antd ::after 的 0→dotActiveWidth 分层进度。未新增 `speed`/`cssEase` 公开选项。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Upload `list.js` 文件图标/`picture.js:181` 图标 hover、Menu 几何、Notification 600ms/200ms 列表容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 99. Round 91：Pagination 省略号 hover 双箭头/••• 200ms opacity 交叉过渡（2026-12-26，goal round 91）

### 99.1 对照与缺口

- antd 6.7.2 `pagination/style/index.js:264-301` 的 jump-prev/jump-next 省略号按钮为**常驻双层**：`.ant-pagination-item-link-icon`（双箭头）`opacity: 0`、`transition: all 200ms`（`motionDurationMid`，未写 timing-function → CSS 默认 ease）；`.ant-pagination-item-ellipsis`（•••）`opacity: 1`、同样 `transition: all 200ms`，`&:hover` 时图标 1 / 省略号 0。两层同时存在，hover 做 200ms 交叉淡入淡出，不是 DOM 切换。
- 本库 `ant/pagination.go::pagerEllipsis` 原用 `ui.Dynamic`：`hover` 为真渲染两颗 accent 双箭头，否则渲染 `•••`——状态切换硬切。旧探针（800×120，`Pagination(page,42)` 默认 Middle；无障碍树中 label 同 `PaginationNext` 的前一个候选是省略号按钮 rect `{240,0,32,32}`）：初始 accent 蓝墨量 `ink=310`（blue 8）；`MoveTo` 后**立即** `ink=3028`（blue 28），即首帧已满（无过渡）。

### 99.2 实现

- `ant/pagination.go` 顶部新增 `paginationJumpMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`。`pagerEllipsis` 把 `ui.Dynamic` 改为两层常驻、绝对 inset 0 居中的叠层：省略号 Box + 双箭头 Row；各挂 `ui.Animate{Opacity:true}`、由同一个 `hover` 信号做 opacity `1↔0` 的 200ms 交叉过渡。`PassThrough(true)` 保持点击落在按钮上；`AccessHidden` 用相反的可见条件，读屏只看到当前显示层（未 hover 省略号、hover 双箭头），disabled 时 hover 不设置、始终省略号。按钮的 label/尺寸/点击跳页语义不变。

### 99.3 测试

- 新增 `ant/uiux_pagination_jump_motion_test.go::TestUIUXPaginationEllipsisHoverCrossfade`：初始 `ink=310`（静止无帧；旧硬切 MoveTo 首帧即 3028）；`MoveTo` 结束仍 `310`（hover 样式下一帧起跳）→ `Frame()` 后 `400` → `Advance(96ms)` 后 `2874` → 再 `Advance(104ms)` `3028` 且停帧；移出 `MoveTo(2,100)` 后 `Advance(240ms)` 淡回 `310`。用按钮 rect 内 accent 蓝墨量做像素验证，不依赖文本节点是否存在。
- 既有 `TestPaginationEllipsisHoverAndJump` 的 `!tt.HasText("•••")`（旧 DOM 移除式断言）改为：hover 后 `Advance(200ms)` 按钮区 accent 像素 ≥20（双箭头已显示），随后点击跳 5 页、窗口/回读等原断言不变。全 Pagination/ant、1556 张 golden（无静态变化）通过；临时探针 `ant/r95_pagination_ellipsis_probe_test.go` 已删，日志 `.audit/r95-*`。
- 本轮另行核实、无缺口不改：Upload `list.js:49-51` 的 icon color 在普通/错误态有 300ms 过渡但 hover 不改色（`:77-79` 的 action opacity 本身无 transition）；`picture.js:181` 图标非 hover 同为 `colorTextLightSolid`；ant-mobile v5.43.0 Calendar 的 CSS/JS 源码本身没有月份切换 transition/animation（16-mobile 的“无过渡”不是偏离）。本地无 Menu 独立控件、无 TableFilter/fixed 列 API，相关 antd transition 不适用。

### 99.4 仍保留 / 边界

- 本轮只改 jump-prev/jump-next 省略号按钮 hover 的双层 opacity 曲线/组织方式；Pagination 其它 200ms 颜色/边框过渡与尺寸/页码窗口/点击逻辑不变。文本节点改常驻 opacity 0 后 `tt.HasText` 语义变化已在旧测试改用像素断言记录。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 100. Round 92：Dropdown 菜单项颜色过渡改 200ms CSS ease（2026-12-26，goal round 92）

### 100.1 对照与缺口

- antd 6.7.2 `dropdown/dropdown.js:191-192` 通过 `OverrideProvider prefixCls = \`${prefixCls}-menu\`` 把内嵌 Menu 的类名前缀换成 `ant-dropdown-menu`；因此菜单项生效的是 `dropdown/style/index.js:201-214`：`.ant-dropdown-menu-item` 的 `transition: all motionDurationMid`（**200ms**，未写 timing-function → CSS 默认 ease），而不是 `menu/style/index.js` 的 300ms。`description` / `item-extra` / group title 也各自是 200ms（:161,183,210）。
- 本库 `ant/nav.go::dropdownMenu`（Dropdown、BreadcrumbItem.Menu、Transfer 表头下拉共用）此前沿用 `menuColorMotion`（300ms），并在注释里误写“Dropdown 的菜单项直接复用 Menu 样式”。旧测试 `TestUIUXDropdownMenuColorMotion` 也按 300ms 断言（96ms want EaseCSS(.32)=.552，288ms 仍 Animating）；实测旧 96ms 普通项 R progress `.600`（白→245 只有 10 级，量化粗）、危险项 G `.551`、按下 G `.565`。

### 100.2 实现

- `ant/nav.go` 新增 `dropdownMenuMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`，并把 `dropdownMenu` 菜单项行的 `ui.Animate{Colors:true}` 从 `menuColorMotion` 换成它；更正 `menuColorMotion` 的注释，仍供 Sidebar 的 antd Menu item（`sidebar.go:220,351`，300ms）使用。颜色目标/危险态/按下/禁用/几何/点击/API 均不变。

### 100.3 测试

- 更新 `ant/uiux_menu_motion_test.go::TestUIUXDropdownMenuColorMotion`：96ms 的 want 改为 `EaseCSS(96/200=.48)=.782`；96ms 采样后 6 Frame 到 192ms 仍 Animating、再 1 Frame 208ms 停（普通、危险项 hover 与危险项按下三段均同步）。实测 96ms：普通 R `.800`（色差小、±.09）、危险 G `.781`、按下 G `.783`，均对齐 `.782`；`TestUIUXSidebarMenuColorMotion` 300ms 断言（96ms `.560` vs `.552`）通过，未受牵连。
- 全 Menu/Dropdown/ant、1556 张 golden（无静态变化）通过；本轮只跑旧测试日志 `.audit/r96-*`，无临时探针文件。

### 100.4 仍保留 / 边界

- 本轮只改 Dropdown 共享菜单项（Dropdown/BreadcrumbItem.Menu/Transfer 表头）Colors 过渡的 **200ms** 时长；Sidebar 的 antd Menu 仍是 300ms；菜单几何/子菜单/其他过渡不变。§36 旧记录把 Dropdown 归入 Menu 300ms 属误判，本条更正。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 101. Round 93：Radio 选中项 hover 的 border 目标改 transparent（2026-12-26，goal round 93）

### 101.1 对照与缺口

- antd 6.7.2 `radio/style/index.js:188-193`：未选中项 hover `borderColor: colorPrimary`；`&:hover ${componentCls}-checked:not(disabled)` 为 **`backgroundColor: colorPrimaryHover` + `borderColor: transparent`**。本库 `ant/checkbox.go::Radio` 的选中分支此前 hover / GroupHover 把背景与 border 都设为 `HoverColor(t,t.Accent)`（§90.4 已记为“静态目标差异”），与 antd 的 border transparent 不符。
- 探针（360×140，Column padding24，`val="b"`，RadioGroup 甲/乙/丙）：AccessByRole Radio「乙」bounds `{X:70,Y:24,W:38,H:18.47754}`。`Hover("乙")` 后 96+204ms 稳定，16px 面内蓝像素 215、bbox 不变。旧代码中心行最外缘 `(70,32)` 为 `(64,150,255)`，与填充 `(64,150,255)` 相同；改后最外缘 `(67,152,255)`、填充仍 `(64,150,255)`。差异仅在 1px 外缘抗锯齿（R+3,G+2），肉眼极微，但 hover 目标与 antd 规则一致。

### 101.2 实现

- `ant/checkbox.go` 的 Radio 选中分支中，`s.Hover(s.Background(hover), ...)` 与 `s.GroupHover(...)` 的 BorderColor 从 `hover` 改为 `s.Transparent`，背景仍 `HoverColor(t, t.Accent)`（等于 antd colorPrimaryHover）；并补 antd radio/style/index.js:191-193 注释。未选中项 hover border→Accent、disabled 分支、内点 300ms EaseInOutCirc、外环 200ms 过渡、点击 Wave/焦点/尺寸/点击语义均不变；无新 API。

### 101.3 测试

- 新增 `ant/uiux_radio_checked_hover_test.go::TestUIUXRadioCheckedHoverTransparentBorder`（360×140）：`Hover("乙")` 稳定后扫描面内 accent 像素，断言填充约 `(64,150,255)` 且最外缘 R 严格大于填充 R（旧代码 edge==fill 会失败）；日志 `edge={67,152,255} fill={64,150,255}`。既有 `TestUIUXRadioRingHoverCSSEase`（96ms R progress .911 vs EaseCSS .910）、`TestRadioGroupSelection`、`TestUIUXSelectionRadioGroupHorizontal`、`TestUIUXClickWaveRadioQuick` 全部通过。
- 全 Radio/ant、1556 张 golden（无静态变化）通过；临时探针 `ant/r97_radio_checked_hover_probe_test.go` 已删，日志 `.audit/r97-*`。

### 101.4 仍保留 / 边界

- 本轮只改选中 Radio hover 的 border 目标色；未选中 hover、内点入场、外环 200ms/内点 300ms 过渡、焦点/波形都不改。**如实边界**：border transparent 露出自身 hover 背景，视觉差只在最外缘抗锯齿 1px（R 64→67），不应宣称显著的肉眼观感改善。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 102. Round 94：Select 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 94）

### 102.1 对照与缺口

- antd 6.7.2 `select/style/index.js:48-82` 的 `.ant-select-clear`：`color: colorTextQuaternary`、`transition: color 200ms ease, opacity 200ms ease`（CSS 默认 ease）；`&:hover` / `&:focus-visible` 转 `colorIcon`（本库对应 `TextTertiary`）。本库 `select.go` 的 Select 清除按钮自己设了 `s.TextColor(internal.TextQuaternary(t))` 与 `Hover(TextTertiary)`，但没有 `ui.Animate`；当时触发器自身的 200ms Colors 不覆盖这个另行设置 TextColor 的子按钮，所以 hover 硬切（触发器时长已由 Round 99 §107 更正为 300ms）。
- 旧探针（320×120，Select 值「北京」+AllowClear，`tt.Find("清空选择")` rect `{X:292,Y:8,W:16,H:16}`，`uploadMinRGBSum` 取按钮最暗 RGB 和）：初始 `609` → `Hover` 后**立即** `486`（之后 96/200ms 都是 486 停帧），无过渡。

### 102.2 实现

- `ant/select.go` 顶部新增 `selectClearColorMotion = ui.Animation{Duration: 200ms, Ease: internal.EaseCSS}`；Select core 的清除按钮 Style 追加 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`，并补 antd `.ant-select-clear` 依据注释（hover/focus-visible→colorIcon，无 active 色）。只改清除按钮的颜色过渡；`ui.Show` 显隐、`opacity` 显隐过渡、点击清空/OnChange、尺寸/圆角/label、disabled 与其它 Select 样式不变，无新 API。

### 102.3 测试

- 新增 `ant/uiux_select_clear_motion_test.go::TestUIUXSelectClearHoverColorCSSEase`（320×120）：`Hover("清空选择")` 后 `minSum`：`base 609 → early 603 → Advance96 后 mid 498 → Advance104 后 final 486` 且停帧；progress `.902` 对 `EaseCSS(128/200=.64)=.910`（旧硬切 .000/立即到 486）；移出 `MoveTo(2,110)` + Advance240 淡回基线附近。断言 early 仍近基线、mid 严格在中间、终态区间与停帧。
- 全 Select/ant、1556 张 golden（无静态变化）通过；临时探针 `ant/r99_select_clear_probe_test.go` 已删，日志 `.audit/r99-*`。

### 102.4 仍保留 / 边界

- 本轮只补 Select core 清除按钮 hover 的 Colors 200ms；antd clear 的 `opacity` 过渡（显隐）本库当时仍 `ui.Show` 硬切，未复刻（已由 Round 103 §111 以 v2 有值即显适配补齐）。SelectMulti 的清除按钮已由 Round 95 §103 补齐；Cascader / TreeSelect 的清除按钮已由 Round 96 §104 补齐；SelectSearch 的清除按钮已由 Round 97 §105 补齐。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 103. Round 95：SelectMulti 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 95）

### 103.1 对照与缺口

- antd 6.7.2 的 `.ant-select-clear`（`select/style/index.js:48-82`）对 Select `mode="multiple"` 同样生效：初始 `colorTextQuaternary`，`&:hover` / `&:focus-visible` 转 `colorIcon`，声明 `transition: color 200ms ease, opacity 200ms ease`。本库 `ant/select_multi.go` 的主清除按钮此前 Style 只有尺寸/圆角/居中，子 `Icon(Close, ...)` 写死 `IconColor(internal.TextQuaternary(t))`，既无 hover 色也无 `ui.Animate`，所以悬停完全无响应（也不请求帧）。§102 已修单选 Select，但多选另有实现、未覆盖。
- 旧探针（360×140，`tags=[]string{"北京"}` + SelectMulti AllowClear，`tt.Find("清空选择")` rect `{X:335,Y:8,W:16,H:16}`，`uploadMinRGBSum`）：初始 `609`；`Hover` 后仍 `609`、`FrameRequested=false`；96/200ms 后也恒 609，无过渡。

### 103.2 实现

- `ant/select_multi.go` 的主清除按钮 Style 增加 `s.TextColor(internal.TextQuaternary(t))`、`s.Hover(s.TextColor(internal.TextTertiary(t)))` 与 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS` motion）；子 Close 图标去掉常量 `IconColor`，改为继承父按钮的 `TextColor`。仍只改主 allowClear 按钮的 hover 颜色过渡；每个已选标签内的小 × 移除按钮、`ui.Show` 显隐/opacity、点击清空行为、尺寸/圆角/label/disabled 与 API 不变。

### 103.3 测试

- 新增 `ant/uiux_select_multi_clear_motion_test.go::TestUIUXSelectMultiClearHoverColorCSSEase`（360×140）：`Hover("清空选择")` 后 `minSum`：`base 609 → early 603 → Advance96 后 mid 498 → Advance104 后 final 486` 且停帧；progress `.902` 对 `EaseCSS(128/200=.64)=.910`（旧实现恒 609、无帧请求）；移出 `MoveTo(2,130)` + Advance240 淡回基线附近。断言 early 仅略降、mid 严格在中间、终态区间、停帧与移出回落。
- Select 全族 / 全 `ant`、1556 张 golden（无静态变化）通过；临时探针 `ant/r100_select_multi_clear_probe_test.go` 已删，日志 `.audit/r100-*`。

### 103.4 仍保留 / 边界

- 本轮只补 SelectMulti 主清除按钮的 hover Colors 200ms；antd clear 的 `opacity` 显隐过渡本库当时仍 `ui.Show` 硬切，未复刻（已由 Round 103 §111 以 v2 有值即显适配补齐）。Cascader / TreeSelect（`triggerBox`）的清除按钮已由 Round 96 §104 补齐；SelectSearch 的清除按钮已由 Round 97 §105 对齐 Select 线形 clear；SelectMulti 每个标签内的小 × 也未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 104. Round 96：Cascader / TreeSelect 清除按钮对齐 Select clear hover 目标与 200ms 过渡（2026-12-26，goal round 96）

### 104.1 对照与缺口

- antd 6.7.2 `cascader/index.js:25,168` 与 `tree-select/index.js:23,125` 都导入并调用 `useSelectStyle(prefixCls, rootCls)`，所以二者共享 Select 的 `.ant-select-clear` 规则（`select/style/index.js:48-82`）：初始 `colorTextQuaternary`、`&:hover` / `&:focus-visible`→`colorIcon`、`transition: color 200ms ease, opacity 200ms ease`，无 hover 背景。
- 本库 `ant/trigger.go::triggerBox` 被 Cascader（`cascader.go:64`）与 TreeSelect（`treeselect.go:111`）共用。其清除按钮此前 Style 设 `s.Hover(s.Background(t.SurfaceHover))`，子 `Close` 图标恒定 `IconColor(t.TextMuted)`、无 `ui.Animate`：默认色比 antd Quaternary 深，hover 只出现灰底，图标色不变且无帧请求。
- 旧探针（360×160，Column padding20，Cascader 值 `["zj","hz"]` / TreeSelect `"hz"` + AllowClear，`tt.Find("清空选择")` rect `{X:192,Y:28,W:16,H:16}`）：双控件初始 `minSum=360`，`Hover` 后 345（仅灰背景），96/200ms 同值，`FrameRequested=false`。

### 104.2 实现

- `ant/trigger.go` 的 triggerBox 清除按钮移除 `Hover(s.Background(t.SurfaceHover))`，改为 `TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))` 与 `ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS` motion，即 `colorIcon` 对齐 `TextTertiary`）；子 Close 图标去掉常量 `TextMuted`，改为继承父按钮 TextColor。只改该 clear 的颜色目标/hover 过渡；不改变尺寸/圆角/label、`ui.Show` 显隐、点击清空、占位/下拉箭头和 API。

### 104.3 测试

- 新增 `ant/uiux_trigger_clear_motion_test.go::TestUIUXCascaderTreeSelectClearHoverColorCSSEase`（360×160，Cascader/TreeSelect 两个子测）：rect `{192,28,16,16}`；`minSum` `base 609 → early 603 → Advance96 后 mid 498 → Advance104 后 final 486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`，且基线 ≥560 锁住旧 TextMuted 360；移出 MoveTo(2,150)+Advance240 回基线。全 `ant`、1556 golden（无变化）通过；探针 r101 已删，日志 `.audit/r101-*`。

### 104.4 仍保留 / 边界

- 本轮只补 triggerBox（Cascader / TreeSelect）清除按钮的 hover 颜色、去除灰底并加 200ms Colors；`opacity` 显隐过渡当时仍 `ui.Show` 硬切（已由 Round 103 §111 以 v2 有值即显适配补齐）。SelectSearch 的清除按钮已由 Round 97 §105 对齐 Select 线形 clear；SelectMulti 标签内小 × 未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 105. Round 97：SelectSearch 清除按钮改为 Select 线形 × 并补 200ms CSS ease（2026-12-26，goal round 97）

### 105.1 对照与缺口

- antd 6.7.2 的 SelectSearch 仍是 `Select showSearch`（`select/index.js:74` 接收 showSearch），清除按钮使用 `.ant-select-clear`（`select/style/index.js:48-82`）：`colorTextQuaternary`、`&:hover` / `&:focus-visible`→`colorIcon`、`color/opacity 200ms ease`；不是输入框 `genAllowClearStyle` 的实心圆叉+300ms（`input/style/index.js:307-337`）。本库 `ant/select_search.go` 误用输入类 `clearControl(t, ...)`，渲染成 12px 实心圆叉，颜色 300ms 过渡。
- 旧探针（360×160，Column padding20，`selected="北京"` + SelectSearch AllowClear，`tt.Find("清除内容")` rect `{X:317,Y:28,W:16,H:16}`，rect 内 RGB 和 <700 的暗像素计数）：初始 `dark=120`（实心圆）；`minSum 573 → Hover 567（FrameRequested=true）→ Advance96 462 → Advance200 423（仍请求帧）→ Advance304 420` 才停帧，即 300ms 曲线。

### 105.2 实现

- `ant/select_search.go` 的 overlay 清除按钮替换 `clearControl(...)` 为自绘 `ui.ButtonBase`（16×16，`Radius(Space(2))`）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、`ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`（复用 §102 的 200ms `EaseCSS`），子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承父文字色。只改清除按钮视觉与过渡；保留朗读名 `loc().Clear` 与原有点击（`selected.Set("")`、`query.Set("")`、触发 OnChange）及输入/弹层/箭头/布局/API 不变；共享输入 `clearControl` 未动。

### 105.3 测试

- 新增 `ant/uiux_select_search_clear_motion_test.go::TestUIUXSelectSearchClearHoverColorCSSEase`（360×160，rect `{317,28,16,16}`）：初始 `dark=12`（旧实心圆 120，断言 4..40）；`minSum base 609 → early 603 → Advance96 mid 498 → Advance104 final 486` 停帧；progress `.902` 对 `EaseCSS(.64)=.910`（旧 96ms 进度约 `.725`）；移出 MoveTo(2,150)+Advance240 淡回基线。SelectSearch / AllowClear / Select 全族、全 `ant`、1556 golden（无变化）通过；探针 r102 已删，日志 `.audit/r102-*`。

### 105.4 仍保留 / 边界

- 本轮只改 SelectSearch 清除按钮的线形 ×、颜色目标与 200ms Colors；保留其朗读名 `Clear`（未改成 ClearSelect 以避免跨输入类测试/契约变更），且不改输入、过滤、弹层、箭头、点击逻辑、几何/API。`opacity` 显隐过渡当时仍 `ui.Show` 硬切（已由 Round 103 §111 以 v2 有值即显适配补齐）；SelectMulti 标签内小 × 未改。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 106. Round 98：Combobox / Autocomplete 清除按钮对齐 Select 线形 × 与 200ms CSS ease（2026-12-26，goal round 98）

### 106.1 对照与缺口

- antd 6.7.2 `auto-complete/AutoComplete.js:9,101,152-159` 用 Select 渲染：`prefixCls = getPrefixCls('select', customizePrefixCls)`，`mode: Select.SECRET_COMBOBOX_MODE_DO_NOT_USE`。因此 AutoComplete/Combobox 的清除按钮同样走 `.ant-select-clear`（`select/style/index.js:48-82`）：线形 Close 图标、`colorTextQuaternary`→hover `colorIcon`、`color/opacity 200ms ease`；不是输入类 `genAllowClearStyle` 的 12px 实心圆叉+300ms。本库 `ant/combobox.go::comboboxCore` 被 Combobox 与 Autocomplete 共用（27-29、217-231 行），AllowClear 仍调用 `clearControl(t, ...)`（`input.go:152`）。
- 旧探针（360×160，Column padding20，分别 Combobox / Autocomplete，值「北京」+AllowClear，`tt.Find("清除内容")` rect `{X:312,Y:28,W:16,H:16}`，RGB 和 <700 的暗像素计数）：两者初始 `dark=120`（实心圆）；`minSum 573→Hover567→Advance96 462→Advance200 423`（仍请求帧）→304ms 420 才停，即 300ms。

### 106.2 实现

- `ant/combobox.go::comboboxCore` 的 AllowClear 分支把 `clearControl(t, ...)` 换成自绘 `ui.ButtonBase`（16×16，`Radius(Space(2))`）：`TextColor(internal.TextQuaternary(t))`、`Hover(TextColor(internal.TextTertiary(t)))`、`ui.Animate(&ui.Transition{Animation: selectClearColorMotion, Colors: true})`；子 `Icon(Close, IconSizeDIP(t.Space(2.5)))` 继承父色。保留 Label `loc().Clear` 与原清空逻辑（`selected.Set("")`、committed/notified/dirty 重置、OnChange）；输入、外框、弹层、布局、几何/API 不变，共享输入 `clearControl` 未动。

### 106.3 测试

- 新增 `ant/uiux_combobox_clear_motion_test.go::TestUIUXComboboxAutocompleteClearHoverColorCSSEase`（360×160，Combobox/Autocomplete 双子测，rect `{312,28,16,16}`）：初始 `dark=12`（旧 120，断言 4..40）；`minSum base609→early603→Advance96 mid498→Advance104 final486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`（旧 96ms 约 `.725`）；移出 MoveTo(2,150)+Advance240 淡回基线。Combobox/Autocomplete/AllowClear/全 `ant` 通过；探针 r103 已删，日志 `.audit/r103-*`。
- Golden 首次报告 4 张 `samples/testdata/golden/controls/select-32-{light,dark}-{standard,compact}.png` 差异：`ControlFile` index+1 → i=31「自定义候选」`ComboboxCustomDemo`，含带值 AllowClear Combobox。重新渲染到 `.audit/r103-golden-new` 后 RGB diff：standard bbox `(438,26)-(450,38)` 124px，compact bbox `(449,20)-(458,29)` 69px，其它像素完全一致；6× 裁剪确认旧为灰圆白叉、新为透明底线形 ×。验证绝对路径后删除这 4 张基线并重跑 `TestControlScreenshots` 重生成，二次重跑通过；无其它 golden 变化。

### 106.4 仍保留 / 边界

- 本轮只改 comboboxCore（Combobox / Autocomplete）主清除按钮的线形 ×、颜色目标与 200ms Colors；保留 `Clear` 朗读名。`opacity` 显隐过渡当时仍 `ui.Show` 硬切（已由 Round 103 §111 以 v2 有值即显适配补齐）；SelectMulti 标签内小 × 未改；其它输入控件 `clearControl` 不变。
- MyGo ReduceMotion 仅让 moves 直达，Colors/Opacity 仍平滑（既有边界）。Menu 几何（本地无控件）、Notification 600ms/200ms 容器高度、MyGo ghost 退场内容子树、成功/Steps 渐变与逐控件“交互 / 精致感”等旧 backlog 不变；整体 goal 保持 active。

## 107. Round 99：Select 家族触发器对齐 300ms 边框/光环，修正 focus 目标色并补 SelectMulti 焦点态（2026-12-26，goal round 99）

### 107.1 对照与缺口

- antd 6.7.2 `select/style/select-input.js:104` 的 `.ant-select` 基类为 `transition: all 300ms`（CSS 默认 ease，覆盖 border/color/shadow）；`select/style/token.js:59-61`：`hoverBorderColor=colorPrimaryHover`、`activeBorderColor=colorPrimary`、`activeOutlineColor=controlOutline`；`select-input.js:32` 的聚焦阴影为 `0 0 0 2px <outline>`。
- 本地旧探针（420×140，Column padding24/Width360，7 个控件均带值；边框采样取外框左边中点，高32中点为 (24,40)）：
  - Select core：外框 hover/focus 200ms，但 focus 用 `inputStatusColorWith` 的 primaryHover`(64,150,255)`；93/94 行内联 200ms Animate。
  - SelectSearch / Combobox / Autocomplete 共用 `inputFrame` 的 Input 200ms；焦点目标 primary 正确但时长比 Select 少 100ms。
  - SelectMulti：hover 边框从 `(217,217,217)` 立即跳到 `(64,150,255)`、`FrameRequested=false`；Tab 聚焦后触发器边框仍为 `217`（只有 MyGo 默认焦点外观，未进入 antd focused 边框/光环）。
  - Cascader / TreeSelect 共用 `triggerBox`：hover/focus 全硬切（`FrameRequested=false`），且 focus 最终也用 primaryHover `(64,150,255)` 而非 primary。
  - 旧 200ms 家族 hover 序列：`217→Move后 207,213,220→96ms 78,156,252→200ms 64,150,255` 停；hard-cut 家族 `Move` 后立刻 `64,150,255`。

### 107.2 实现

- `ant/select.go` 新增包级 `selectTriggerMotion = ui.Animation{300ms, internal.EaseCSS}`（对齐 `select-input.js:104`；与只需 200ms 的 `.ant-select-clear` 分开）。Select core 的触发器 `ui.Animate` 换成该 motion + `Colors/Shadow`；`focusCol` 改用 `inputStatusBaseWith`（colorPrimary），`hoverBorder` 改用 `inputStatusColorWith`（colorPrimaryHover），状态 Error/Warning 继续经 helper；Shadow 用 `focusCol.Alpha(.1)`。
- `ant/select_multi.go`：新增 `focus := ui.NewSignal(false)` 并仅在非 disabled 时挂 `trigger.OnFocus`；触发器 Style 加 `selectTriggerMotion` Colors+Shadow；Dynamic 增加 `case focus.Get() || sel.Open()`：`Background(Surface)`、`BorderColor(focusCol)`、`Shadow(BoxShadow{Spread:2, Color:focusCol.Alpha(.1)})`；hover 用 `hoverCol`，disabled/default 保持原样。已有标签换行/删除/几何不变。
- `ant/trigger.go::triggerBox`：基础 Style 加 `selectTriggerMotion` Colors+Shadow；`stateCol` 拆成 `focusCol = inputStatusBaseWith` 与 `hoverCol = inputStatusColorWith`；Hover 用 hoverCol，Focused 与 `When(open)` 用 focusCol + 同一 2px 10% 光环。
- `ant/select_search.go` / `ant/combobox.go`：在 `frame := inputFrame(t,cfg)` 后追加 `frame.Style(ui.Animate(selectTriggerMotion, Colors/Shadow))`，覆盖 Input 的 200ms；不改共享 `inputFrame` 及其它输入控件。无新 API。

### 107.3 测试

- 新增 `ant/uiux_select_trigger_motion_test.go`：`TestUIUXSelectTriggerHoverColorCSSEase`（76 行）与 `TestUIUXSelectTriggerFocusRingCSSEase`（150 行），表驱动覆盖 Select / SelectMulti / SelectSearch / Combobox / Autocomplete / Cascader / TreeSelect；按 Access 的 PopUpButton/ComboBox 找触发器，hover 采样左边框 (24,40)，Tab focus 采样顶边上方 1px (cx,23) 的光环。
- 新值 7 控件一致：hover `217 → 211,215,218 → 96ms 107,169,244 → 约200ms 67,151,254 → 304ms 64,150,255` 停帧，progress `.719` 对 `EaseCSS(128/300=.4267)=.719`；focus 边框 `217 → 210,213,218 → 77,147,244 → 26,121,254 → 22,119,255`（primary）停帧，progress `.718`；光环像素 `mid 238,245,255 → 200ms/final 231,241,255`，且 96/200 仍请求帧。旧实现 200ms 或硬切、focus 目标错误会失败。
- 旧 5 个 clear motion 测试同步：清除按钮自身 200ms 颜色仍按原断言终态，但同一 hover 现在还触发父触发器 300ms（`FrameRequested=true`）；测试 Advance104 后再断言 300ms 停帧、clear 值保持，移出等待由 240 改 320ms 并断言停帧。
- Golden：首次报告 28 张差异 = 7 个聚焦/展开示例 ×4 主题：`select-06/07/33/39/41`、`extra-02/04`（下拉选择、多选与可搜索、下拉尺寸、可清除下拉、泛型下拉、级联选择、树形下拉选择）；`controlInteractions` 均为 combo/popup/click 打开 + wait300。临时重渲染到 `.audit/r104-golden-new` 后 RGB diff：例如 select-06-light-standard bbox `(14,14)-(466,50)`、2892 像素；内缩 4px 后只剩圆角四角 `(18,18),(461,18),(18,45),(461,45)` 4 点，框内文字/背景/选项不变。验证绝对路径后删除这 28 张基线，重跑 `TestControlScreenshots` 重生成，二次重跑通过。

### 107.4 仍保留 / 边界

- 本轮只改 7 个 Select 家族触发器的外框 300ms Colors+Shadow、focus/hover 目标与 SelectMulti 的 Focused/Open 状态；不改选择选项的 300ms 背景过渡、clear 的 200ms 颜色、几何/文案/点击/键盘/弹层/API。SelectSearch/Combobox/Autocomplete 仍用 `inputFrame` 几何与 Hover/Focus helper，仅其 frame 的 Animate 被 300ms Select motion 覆盖；其它 Input 控件的 200ms 不变。当时箭头颜色目标未改（Select/SelectSearch hover/focus 仍变深、triggerBox 默认仍 Tertiary），已由 Round 100 §108 修正。
- SelectMulti 标签内小 ×（已由 Round 102 §110 补齐）、`opacity` 显隐过渡（已由 Round 103 §111 以 v2 有值即显适配补齐）、旧 backlog（Menu 几何、Notification 容器高度、ghost 退场、成功/Steps 渐变等）未改；整体 goal 保持 active。

## 108. Round 100：Select 家族箭头恢复 antd 静态 colorTextQuaternary（去除 hover/focus 变深）（2026-12-26，goal round 100）

### 108.1 对照与缺口

- antd 6.7.2 `select/style/select-input.js:159-164` 的 `.ant-select-suffix` 固定 `color: token.colorTextQuaternary`，`transition: opacity/color 200ms ease` 只是 suffix 显隐/开关用的过渡；select 样式目录没有 suffix 的 `&:hover`/focus 变深规则（`colorTextTertiary` 未出现在 select 样式中；`index.js:81,84` 的 `colorIcon` 属于 `.ant-select-clear`）。因此箭头启用时恒为 Quaternary，不应在 hover/focus 变深。
- 本地旧探针（420×140，Column padding24/Width360，箭头区域取触发框右端 `X=bx+bw-30,Y=by+6,W=24,H=bh-12` 的 `uploadMinRGBSum`）：Select `base 597 → hover 462 → focus 462`；SelectSearch `597 → hover 462 → focus 597`；Cascader/TreeSelect 初始/hover/focus 全 `327`（`t.TextMuted` 即 `TextTertiary`，默认就比 Quaternary 深）；SelectMulti 全 597（已正确）。Combobox/Autocomplete 没有箭头（与 antd AutoComplete 默认无 showArrow 相符）。

### 108.2 实现

- `ant/select.go`：Select core 的 Dynamic focus/hover 分支把箭头继承的 `s.TextColor` 从 `TextTertiary` 改为 `TextQuaternary`（disabled 仍 `TextDisabled`，默认分支本已 Quaternary），并更新箭头注释；value/placeholder 文本各有自己的 `TextColor` 动态，不受影响。
- `ant/select_search.go`：frame 启用分支仅设 `TextColor(TextQuaternary)`，删掉 `Hover(TextColor(Tertiary))`，箭头 hover 不再变深；disabled 分支不变。
- `ant/trigger.go`：triggerBox 启用箭头 `arrowColor` 从 `t.TextMuted` 改为 `internal.TextQuaternary(t)`；disabled 仍 `TextDisabled`。`select_multi.go` 的 Quaternary 箭头保持不动（无改动）；Combobox/Autocomplete 无箭头。
- 只改箭头静态颜色目标；不改几何/尺寸/间距、边框/光环 300ms 过渡、箭头在 AllowClear 显隐切换、clear 200ms、点击/键盘/弹层/API。

### 108.3 测试

- 新增 `ant/uiux_select_arrow_target_test.go::TestUIUXSelectArrowColorNoHoverOrFocusChange`：复用 7 控件表驱动，跳过无箭头的 Combobox/Autocomplete；与外框 test 同布局（420×140，Column padding24/Width360），箭头扫描区域同旧探针。断言初始约 597（590..605）、hover（MoveTo 中心 + Advance350）仍 597±8、focus（移开 -> Tab + Advance350）仍 597±8 且均停帧。旧实现 Select hover/focus 462、SelectSearch hover 462、triggerBox 327 会失败。
- 全 `ant` 通过；golden 首次报告 28 张差异 = `select-06`（下拉选择）/`select-33`（下拉尺寸）/`select-41`（泛型下拉）与 `extra-02`（级联选择）/`extra-04`（树形下拉选择）/`extra-46`（级联选择三档尺寸）/`extra-47`（树形下拉三档尺寸） ×4 主题；`select-07` 未变（打开的是 SelectMulti，箭头本就正确），`select-39` 未变（AllowClear 时箭头被 Clear 替代隐藏）。临时重渲染到 `.audit/r105-golden-new` 后 RGB diff 全部只在箭头字形：如 select-06-light-standard bbox `(441,29)-(451,35)` 26px、compact `(451,22)-(458,27)` 20px；extra-46/47 三档尺寸 bbox standards `(193,25)-(207,111)` 87px、compact `(145,19)-(155,84)` 60px；其余小箭头 extra-02/04 等 20/29px。验证 28 个白名单绝对路径后删除重生成、二次重跑通过。

### 108.4 仍保留 / 边界

- 本轮只改启用态箭头的静态颜色目标（向 Quaternary 对齐）；不做箭头尺寸/位置/几何调整，不改 disabled/clear/text/popup 等其它目标。Select/SelectSearch 的 300ms 外框与 clear 200ms 过渡保持 §107 / §102；SelectMulti 标签内小 ×（已由 Round 102 §110 补齐）、`opacity` 显隐（已由 Round 103 §111 以 v2 有值即显适配补齐）与旧 backlog 未改；整体 goal 保持 active。

## 109. Round 101：Notification 关闭按钮 color/background 200ms 过渡与 hover/active 色目标（2026-12-26，goal round 101）

### 109.1 对照与缺口

- antd 6.7.2 `notification/style/notification.js:178-200` 的 `.ant-notification-notice-close`：`color: colorIcon`、`background: none`、`transition: color/background-color motionDurationMid`（200ms，未写 timing-function → CSS 默认 ease）；`&:hover { color: colorIconHover; backgroundColor: colorBgTextHover }`、`&:active { backgroundColor: colorBgTextActive }`。`theme/util/alias.js:60-63`：`colorBgTextHover=colorFillSecondary`、`colorBgTextActive=colorFill`、`colorIconHover=colorText`。
- 本库 `ant/feedback_more.go` Notification 的关闭 ButtonBase 旧样式只有 `TextColor(TextTertiary)`、`Hover(TextColor(Palette.Text), Background(SurfaceHover))`：无 `ui.Animate`、无 `Pressed`，且 `SurfaceHover` 是 `controlItemBgHover`（亮 #f5f5f5），不是 antd 的 `colorBgTextHover`（`FillSecondary` #f0f0f0）。
- 旧探针（900×600，open=true 的持久 NotificationDuration(0) 通知 + Description，等入场停稳；RoleButton「关闭」bounds `{830,44,22,22}`，背景点 `(b.X+3, cy)`，`uploadMinRGBSum` 扫按钮）：before bg=`ffffff`、min=`435`、`FrameRequested=false`；`MoveTo(center)` 后立刻 bg=`f5f5f5`、min=`117`、`FrameRequested=false`；96/300ms 不变；`Press(center,0)` 后及 240ms 后仍 `f5f5f5`、min117。

### 109.2 实现

- `ant/feedback_more.go` Notification 段新增 `notificationCloseColorMotion = ui.Animation{200ms, internal.EaseCSS}`（注释节引 notification.js:178-200 与 alias）；关闭按钮的 `Hover` 背景从 `t.SurfaceHover` 改为 `internal.FillSecondary(t)`；新增 `Pressed(TextColor(Palette.Text), Background(internal.Fill(t)))`；Style 追加 `ui.Animate(&ui.Transition{Animation: notificationCloseColorMotion, Colors: true})`。默认 TextTertiary、hover Text `Palette.Text`、22×22 几何/Label `Close`/点击关闭与 Notification 的其它行为均不变；无新 API。

### 109.3 测试

- 新增 `ant/uiux_notification_close_motion_test.go::TestUIUXNotificationCloseColorMotion`（21 行）：等待 Notification 入场停稳后测关闭按钮。初始 bg ffffff/min435；`MoveTo(center)` 请求帧；96ms bg=`f1f1f1`、min=`141`、仍请求帧；`Advance204` 后 bg=`f0f0f0`、min=`117` 停帧；红通道 progress `.933` 对 `EaseCSS(.64)=.910`（±.04；旧硬切 1）。`Press` 经中间背景走 200ms 到 `d9d9d9` 停；`CancelPress` 经中间背景回 `f0f0f0` 停，均验证中间色与 stop。旧实现（无 `FrameRequested`、hover f5f5f5、无 Pressed）会失败。
- 全 `ant`、1556 张 golden（无静态变化）通过；临时探针 `ant/r106_notification_close_probe_test.go` 已删，日志 `.audit/r106-*`。

### 109.4 仍保留 / 边界

- 本轮只改 Notification 关闭按钮的 hover 背景目标/active 背景与 200ms Colors 过渡；未改 22×22 尺寸、初始 TextTertiary/hover Text、点击关闭、Notification 的 stack/hover 暂停/timer/progress/动画入场或列表容器 600ms+200ms 高度过渡旧 backlog。其它 Alert/Drawer/Modal/Tour 关闭按钮已各自完成；整体 goal 保持 active。

## 110. Round 102：SelectMulti 标签内小 × 移除图标对齐 antd remove（TextTertiary→hover Text，无灰底/无过渡）（2026-12-26，goal round 102）

### 110.1 对照与缺口

- antd 6.7.2 `select/style/select-input-multiple.js:88-104` 的 `.ant-select-selection-item-remove`：`color: colorIcon`（本库 `TextTertiary`）、`&:hover { color: colorIconHover }`（本库 `Palette.Text`）、无背景、remove 自身没有 `transition`（父 `.selection-item` 的 transition 只列 height/line-height/padding，且不继承）。
- 本库 `ant/select_multi.go` 的标签小 × 旧 ButtonBase：固定 `IconColor(internal.TextQuaternary(t))`，hover 只有 `Background(Palette.Text.Alpha(.08))`，无图标变色；因此初始过淡、hover 只是灰底而非变深色。旧探针（420×140，Column padding24/Width360，SelectMulti 值北京/上海，`tt.Find("移除 北京")` rect `{73,33,14,14}`，bg 点 `(b.X+2,cy)`、`uploadMinRGBSum`）：初始 bg f0f0f0、min594；`MoveTo(center)` 后立即 bg #dfdfdf、min552（父 trigger 300ms 边框仍请求帧，但图标对象未变）；96ms 同；350ms 停帧 min552。

### 110.2 实现

- `ant/select_multi.go` 标签内小 × 的 ButtonBase：删除 hover 灰底；加 `s.TextColor(internal.TextTertiary(t))` 与 `s.Hover(s.TextColor(s.Palette.Text))`；子 `Icon(Close, IconSizeDIP(t.Space(2)))` 删除常量 `IconColor(TextQuaternary)` 改为继承父文字色。按 antd 不给 remove 加 `ui.Animate`（无颜色 transition，hover 应硬切）。14×14 命中框、圆角、Label `移除 <tag>`、点击移除与 disabled guard 均不变；无新 API。

### 110.3 测试

- 新增 `ant/uiux_select_multi_tag_remove_test.go::TestUIUXSelectMultiTagRemoveColorTargets`（第 22 行；布局 420×140 Column padding24/Width360，tags 北京/上海）：`tt.Find` rect `{73,33,14,14}`；初始 bg f0f0f0、min492；MoveTo 后立即 bg 仍 f0f0f0、min276（Palette.Text）；350ms 后 min 仍 276（无颜色 transition）、父框过渡停帧；移出 350ms 后 min492/bg f0f0f0 且停帧。旧实现（初始 594、hover bg #dfdfdf/min552）会失败。
- Golden 首次报告 16 张：`select-07`（多选与可搜索）/`select-22`（多选禁用）/`select-34`（多选尺寸）/`select-37`（多选上限）×4 主题。临时重渲染到 `.audit/r107-golden-new` 后 RGB diff 只在各标签小 × 字形：单个 compact bbox `(57,22)-(61,26)` 16px、standard `(69,29)-(75,35)` 28px；双标签 32/56px；多选尺寸三档 96/168px（=3 倍）。验证白名单绝对路径后删除重生成、二次重跑通过。

### 110.4 仍保留 / 边界

- 本轮只改 SelectMulti 标签 remove 的图标初始/hover 色与去灰底；不改 14×14 几何/圆角/Label/点击/disabled guard，也不给 remove 加过渡（antd 无 transition）。SelectMulti 主 clear 200ms、`opacity` 显隐（已由 Round 103 §111 以 v2 有值即显适配补齐）、Notification 容器高度与其它旧 backlog 未改；整体 goal 保持 active。

## 111. Round 103：Select 家族 clear/arrow 补 200ms opacity 显隐淡化（v2 有值即显适配，沿用 antd 时长与 ease）（2026-12-26，goal round 103）

### 111.1 对照与缺口

- antd 6.7.2 `select/style/index.js:48-88` 的 `.ant-select-clear`：基础 `opacity: 0`，`transition: color 200ms ease, opacity 200ms ease`；`:hover, :focus-within` 与 `@media(hover:none)` 的 `hoverShowClearStyle`（`:15-26`、`:89-90`）把 clear 设为 `opacity: 1`，并把 `.ant-select-suffix:not(:last-child)` 设为 `opacity: 0; pointer-events: none`；`select/style/select-input.js:159-165` 的 `.ant-select-suffix` 也声明 `transition: opacity 200ms ease, color 200ms ease`。但 antd 的 opacity 由 hover/focus 门控，值变化不是触发条件：rc-select 的 `useAllowClear` 在值为空时给 `clearIcon=null`，clear 节点随值存在而挂载、清空即卸载，所以 antd 没有“值切换时 clear 退场淡出/arrow 淡入”的过渡。
- 本库 6 条实现路径（7 个公开入口）此前都用 `ui.Show(clear, arrow)` 切分支：clear 的 `ui.Animate` 只有 `Colors: true`、没有 `Opacity`，arrow 也没有 transition；换分支时新节点直接全量出现、旧节点立即消失。本库 v2 沿用「有值即显 clear、否则 arrow」的既有可发现性取舍，本轮把 antd 的 200ms ease 用到这个值驱动的显隐切换（v2 适配扩展，不是 antd hover/focus 门控原样复刻）。旧探针（320×120 Select 有值）：clear rect `{292,8,16,16}`、minSum 609、`FrameRequested=false`；`Set("")` + Frame 后首帧立即 arrow minSum 597、`FrameRequested=false`，96/200/216ms 仍 597 且不请求帧；再 `Set("北京")` 后首帧 clear 立即 minSum 609、无帧请求。（`minSum` 为 `uploadMinRGBSum`。）

### 111.2 实现

- `ant/select.go:30` 新增 `selectClearVisibilityTransition()`：返回 `&ui.Transition{Animation: selectClearColorMotion, Colors: true, Opacity: true}`（复用 §102 的 200ms `EaseCSS`）。clear 与 arrow 挂 `s.Enter(s.Opacity(0)), s.Exit(s.Opacity(0))`；挂 `ui.Animate(selectClearVisibilityTransition())` 的调用点为：Select core `select.go:206`（arrow）与 `:221`（clear）；SelectMulti `select_multi.go:96`（arrow）与 `:185`（clear）；SelectSearch `select_search.go:120`（arrow）与 `:137`（clear）；Combobox/Autocomplete 共用的 comboboxCore `combobox.go:140`（clear，无 arrow，清空后该栏位淡出为空）；Cascader / TreeSelect 的 triggerBox `trigger.go:99`（clear）与 `:116`（arrow）。
- 依赖 MyGo 的 `ui.Show` 语义：旧分支移除时保留退场 ghost（播 `Exit`，期间不占布局、不接收输入、不向读屏暴露，结束后才移除），新分支从 `Enter` 起播。因此无需改成常驻双层（不需要 Pagination 那种 `PassThrough`），仍由现有 `ui.Show(clear, arrow)` 决定逻辑显隐；`Clear` / `ClearSelect` 朗读名、点击清空/OnChange、宽高/圆角/位置、hover/active 色目标、disabled guard 均不变。arrow 的 `Colors` 同步补上 antd suffix 的 color 200ms（启用/禁用/主题切换颜色也平滑）。同时修正 `triggerBox` godoc 中“有值且悬停/聚焦/触屏才显示”的过期描述为 v2 有值即显。

### 111.3 验证

- 新增 `ant/uiux_select_clear_visibility_motion_test.go:30` 的 `TestUIUXSelectFamilyClearVisibilityOpacityMotion`（360×150，Column padding20）：参数化七入口（Select / SelectMulti / SelectSearch / Combobox / Autocomplete / Cascader / TreeSelect，覆盖 5 条实现路径），初态有值等两帧取 clear rect 与 minSum，再 `set(false)`→Frame、Advance 96ms、Advance 104ms、Advance 16ms 取 0/96/200/216ms 的值；随后 `set(true)` 同法。断言首帧与 96ms 均 `FrameRequested=true`、200ms 后停帧；即时与中间 minSum 不得等于 settled（旧硬切会首帧就终态）；清空终态 `emptyFinal` 为 arrow 597 / 无 arrow 空白 765；重现 clear rect 不变、终态回初始 settled。
  - Select / SelectMulti / Cascader / TreeSelect：clear settled 609；exit 0/96/200 = 609/600/597；enter = 600/612/609。
  - SelectSearch：609；exit 615/609/597；enter 606/618/609。
  - Combobox / Autocomplete：609；exit 618/750/765（无 arrow，淡出至白）；enter 756/624/609；96ms 以白底归一化的 opacity 进度 exit/enter=`0.904/0.904`，对 `EaseCSS(.64)=0.910`（容差 0.04）。
- 全 `ant` 通过；1556 张 golden 通过（settled 终态不变，无 golden 更新）。临时探针 `ant/r108_select_clear_visibility_probe_test.go` 已删，日志 `.audit/r108-*`。

### 111.4 仍保留 / 边界

- 本轮只改 Select 家族主 clear / 下拉箭头在 Show 分支切换时的 opacity 200ms 淡入淡出与 arrow 的 color 200ms；不改 `Clear` vs `ClearSelect` 朗读名、值/点击/过滤/弹层行为、控件几何、静态色目标（Quaternary→hover TextTertiary），也不改输入类 `clearControl` 的实心圆叉、Label、disabled guard。
- 本库 v2 继续采用「有选中值即显示 clear（替代箭头）」的既有可发现性取舍，未复刻 antd `:hover, :focus-within` / `@media(hover:none)` 的 clear 显隐门控、`pointer-events:none` 的 suffix 隐藏，以及 clear 节点随值清空立即卸载的原生时序；本轮值驱动 200ms 淡入/淡出（含清空后 clear ghost 退场）是对 antd 时长/ease 的适配扩展，不是逐帧复刻。Notification 600ms/200ms 列表容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 引擎边界等旧 backlog 不变；整体 goal 保持 active。

## 112. Round 104：ant-mobile Button loading 态并入 disabled 的整体 40% 不透明度（2026-12-26，goal round 104）

### 112.1 对照与缺口

- antd-mobile 5.43.0 `es/components/button/button.js:26`：`const disabled = props.disabled || loading;`；`:54` 给 loading 也加 `adm-button-disabled` class；`button.css:85-87` 的 `.adm-button-disabled { opacity: 0.4 }`。loading 与 disabled 一样，整颗按钮（含 loader/loadingText）40% 不透明度。
- 本库 `ant-mobile/button.go` 的 `guard := cfg.disabled || cfg.loading` 已用于 `el.Disabled(guard)` 与点击拦截，但 `s.Opacity(0.4)` 旧条件只有 `cfg.disabled`；`el.Disabled(guard).DimDisabled(false)` 又关闭了 ButtonBase 自带淡化，因此 loading 主色实底按钮保持全不透明（仅内层 DotLoading 自身 0.6）。旧探针（390×260，Column padding16/gap12，普通/加载/禁用均 primary 实底，采样 `(b.X+4, b.Y+b.H/2)`）：普通 `22,119,255`；loading 也 `22,119,255`（但 Access `Disabled=true`、点击不回调）；disabled 为 40% 合成 `162,201,255`。
- 既有 `Button` godoc 只写 disabled 40%、loading 替换内容并拦截点击，未说明 loading 也要整体 40%。

### 112.2 实现

- `ant-mobile/button.go:186` 把 `if cfg.disabled` 改为 `if cfg.disabled || cfg.loading`，同样追加 `s.Opacity(0.4)`（已有 `150ms EaseCSS` 的 Opacity 过渡复用）。点击 guard、`el.Disabled(guard)`、`DimDisabled(false)`、loader 的 0.6、loadingText/ButtonContent 替换、布局/配色/几何/API 均不变；顶部 godoc 与 `ButtonLoading` godoc 补“整按钮 40% 不透明度”并与 disabled 对齐。

### 112.3 验证

- 新增 `ant-mobile/uiux_button_loading_opacity_test.go:19` 的 `TestUIUXButtonLoadingOpacity`（390×260，普通/加载/禁用 primary 实底）：断言普通像素 `22,119,255`、loading Access 为 Disabled、loading 像素等于 disabled 的 40% 合成 `162,201,255` 且不等于普通（旧实现 loading == 普通，会失败）、差量 ≥50、loading 点击不回调、普通 primary 未被牵连。
- 全 `ant-mobile`（含 `TestMobileScreenshots` 8 示例 ×2 主题）通过；16 张移动 golden 的 button 示例不含 loading，无基线变化。临时探针 `ant-mobile/r110_button_loading_opacity_probe_test.go` 已删，日志 `.audit/r110-*`。`samples/mobile` 的 `BtnLoadDisable` 加载态会按上游从全不透明变为 40%（示例不在 16 张固定截图内）。

### 112.4 仍保留 / 边界

- 本轮只改 ant-mobile Button loading 态的整按钮不透明度（与 disabled 共用 40%）；不改 disabled/loading 的点击语义、loading content 替换、Outer/Inner 配色、尺寸/圆角/描边、press 叠加、过渡时长/曲线或 API，也不改 antd `Button`/其它 ant-mobile 控件。
- antd-mobile 的其它旧 backlog（Picker loading/Popup、ReduceMotion、真实设备验收等）与桌面 Notification 容器高度、Menu 几何、ghost 退场内容子树等不变；整体 goal 保持 active。

## 113. Round 105：Checkbox 选中态 hover 边框对齐 antd transparent（2026-12-26，goal round 105）

### 113.1 对照与缺口

- antd 6.7.2 `checkbox/style/index.js:121-124`（wrapper hover）与 `:142-145`（自身 `:hover`）规定选中项 hover：`backgroundColor: colorPrimaryHover`、`borderColor: transparent`（未选中项 `:116-118` 仍是 border→colorPrimary，mixed/disabled 不变）。
- 本库 `ant/checkbox.go::checkboxFace` 的选中分支此前在两处都是 `s.Hover(s.Background(hover), s.BorderColor(hover))` / `s.GroupHover(..., s.BorderColor(hover))`，与 antd 的透明边框不符。共享 `checkboxFace` 覆盖 Checkbox、CheckboxGroup 子项与全选主框。
- 旧探针（360×140，Column padding24，预勾选 Checkbox「同意协议」）：accent 面 bbox 约 x24–39/y25–40；初始填充 `(22,119,255)`；hover 标签（GroupHover）与 hover 方块（Hover）后填充均 `(64,150,255)`，顶边偏内 `(minX+2,cy0)=(26,25)` 为 `(82,160,255)`；旧、新在直边中心 `(24,32)` 都等于填充，必须看 1px 外缘才区分。新旧 hover 图 RGB 差异仅在 bbox `(24,25)-(40,41)` 的 **28 个边框/圆角像素**；初始图 0 差异。

### 113.2 实现

- `ant/checkbox.go:152-153`：选中分支 `s.Hover` 与 `s.GroupHover` 的 `s.BorderColor(hover)` 改为 `s.BorderColor(s.Transparent)`，背景仍 `HoverColor(t,t.Accent)`（即 colorPrimaryHover），`s.BorderWidth(1)` 不变；未选中/mixed 的 hover→Accent、disabled 分支、300ms Colors 过渡、Wave/焦点/几何/点击语义均不变。无新 API。
- 旧/新 PNG 逐像素比较：hover 后顶边 `(26,25)` 由 `(82,160,255)` 变 `(123,182,255)`（更浅的透明边框抗锯齿），填充仍 `(64,150,255)`；旧→新仅 28 个外缘像素改变。

### 113.3 验证

- 新增 `ant/uiux_checkbox_checked_hover_border_test.go:21::TestUIUXCheckboxCheckedHoverTransparentBorder`：360×140，预勾选 Checkbox，扫描 16px 面求 accent bbox；断言初始填充 `(22,119,255)`；`tt.Hover("同意协议")` 的 GroupHover 与指针落面中心的 Hover 都使填充 `(64,150,255)`、顶边 R≥100 且 `border.R-fill.R≥40`（新 123−64=59；旧 82−64=18 会失败）；移出后填充回初始色。
- 全 `ant` 通过；1556 张 golden 通过（hover-only 改动，无静态基线变化）。临时探针 `ant/r111_checkbox_checked_hover_probe_test.go` 已删，日志 `.audit/r111-*`。

### 113.4 仍保留 / 边界

- 本轮只改 Checkbox 选中态 hover 的 border 目标色；不改变未选中/mixed hover、背景/勾选动画、disabled/焦点/Wave/几何/文字或 API。如实边界：直边中心像素不变，视觉差只在 1px 外缘抗锯齿（28 像素、顶边 R 82→123），不应宣称显著肉眼改善；同 Radio §101 的原则。
- 独立实现的视觉复选框在 Round105 时尚未纳入：`ant/table.go::tableCheckboxFace` 与 `ant/transfer.go::transferSelectAllBox` / `transferCheckbox` 的 checked hover 目标与 300ms Colors 差，已由 Round 106 §114 补齐。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。



## 114. Round 106：Table / Transfer 独立复选框补齐 checked hover 与 300ms Colors 过渡（2026-12-26，goal round 106）

### 114.1 对照与缺口

- antd Checkbox 同一规则：`checkbox/style/index.js:121-124,142-145` 的 checked hover（wrapper hover 与自身 `:hover`）为 `backgroundColor: colorPrimaryHover`、`borderColor: transparent`；`:66` 方块基础 `transition: all 300ms`（默认 CSS ease）。Table 选择列与 Transfer 的复选框在 antd 都直接使用 Checkbox，因此同样适用；Transfer 全选/行框不能例外。
- 本库三个独立视觉复选框仍各有旧差：`ant/table.go::tableCheckboxFace` 的 checked 分支只有 `Background(t.Accent)`+`BorderColor(t.Accent)`+`Hover(Background(t.Accent))`（无 GroupHover、无 Colors Animate；checked hover 完全不改目标）；`ant/transfer.go::transferSelectAllBox` 的 checked hover 已把背景改为 HoverColor，但 border 仍 HoverColor；`transferCheckbox` 的 checked 分支只有 Accent 背景/边框、完全没有 hover 分支，三处均无 300ms Colors。
- 旧探针：Table 420×280、一行「甲」+`TableSelection`，点击行选中全部后移出指针等 320ms：表头「全选」bounds `{1,18.23877,32,16}`、accent box `{minX:9,cy0:18,cy1:33}`，初始 border `(44,131,254)`/fill `(22,119,255)`，hover 标签或方块仍 `(44,131,254)/(22,119,255)`；行「选择第 1 行」bounds `{1,61.71631,32,32}`、box `{minX:9,cy0:70,cy1:85}`，初始 `(42,131,255)/(22,119,255)`，hover 仍 fill22（border 37,129,255 只因行 hover 底变更）。Transfer 600×380、Column padding12、点击「候选 A/B」后：全选「全选 未选」bounds `{25,24.5,16,16}`、box `{minX:25,cy0:25,cy1:40}`，初始 `(44,132,255)/(22,119,255)`，旧 hover `(82,160,255)/(64,150,255)`（背景对、border 非 transparent）；行「候选 A」bounds `{13,53,178,32}`、box `{minX:25,cy0:61,cy1:76}`，初始 `(42,131,255)/(22,119,255)`，旧 label/face hover 均仍 fill22。

### 114.2 实现

- `ant/table.go::tableCheckboxFace`：新建方块挂 `ui.Animate{300ms EaseCSS, Colors:true}`（table.go:978）；checked 分支的 Hover 改为 `Background(HoverColor(t,t.Accent)), BorderColor(style.Transparent)`，并补同值 `GroupHover`（:998-999）。未选中/mixed 的 hover 边框→Accent、disabled 分支/勾/半选图标/几何/点击不变。
- `ant/transfer.go::transferSelectAllBox`：挂 `ui.Animate{transferItemColorMotion, Colors:true}`（:544；已有 `transferItemColorMotion` 为 300ms EaseCSS）；checked Hover 的 `BorderColor` 由 HoverColor 改 `s.Transparent`（:554）。`transferCheckbox`：挂同款 Colors（:626）；checked 分支补 `Hover` 与 `GroupHover` 的 `Background(HoverColor), BorderColor(s.Transparent)`（:639-640）；off/disabled 分支不动。
- Table 两处 ButtonBase（hc/cb）与 Transfer 行已有 `.Group()`，Transfer 全选是自身 Hover；无新导出 API、无状态语义变更。

### 114.3 验证

- 新增 `ant/uiux_table_transfer_checkbox_hover_test.go:57::TestUIUXTableTransferCheckboxCheckedHover`：Table 一行全选后逐项测「全选」与「选择第 1 行」，分别移入 wrapper-only（GroupHover）与方块中心（Hover）；Transfer 点击两行后测「全选 未选」与「候选 A」行框（行标签 GroupHover + 方块中心 Hover）。四路径均断言初始 fill `(22,119,255)`；hover 终态 fill `(64,150,255)`，border R≥90 且 border.R−fill.R≥25（新 R 121/102/123/102；旧 44/37/82/37 会失败）；96ms fill R=52 → progress `.714` 对 `EaseCSS(128/300)=.719`（容差 .04），首帧/96ms `FrameRequested=true`、300ms 后停帧并回初始色。
- 全 `ant` 通过；1556 张 golden 通过（hover-only + mid-frame 改动，无静态变化）。临时探针 `ant/r112_table_transfer_checkbox_hover_probe_test.go` 已删，日志 `.audit/r112-*`。

### 114.4 仍保留 / 边界

- 本轮只补齐 Table/Transfer 三个独立视觉复选框 checked 态的 hover 目标（含 GroupHover）与 300ms Colors 过渡；不改未选中/mixed/disabled、check 图标入场/退场、行/列表项背景过渡、尺寸/圆角/1px 边框、点击/键盘/集合语义或 API。Table 的 `tableColorMotion` 是 200ms（td/th 行底色）与本轮 checkbox 300ms 分开，未混用。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 115. Round 107：InputNumber 步进按钮对齐 antd 初始/hover/disabled 配色（仍保留常显与 hover 高度几何）（2026-12-26，goal round 107）

### 115.1 对照与缺口

- antd 6.7.2 `input-number/style/index.js:146-166` 的 step action：`transition: all ${motionDurationMid} linear`（200ms linear）；`:160-162` hover **只**把文字色转 `handleHoverColor`（`token.js:15` = `colorPrimary`），不改背景；`:163-166` disabled 色 `colorTextDisabled`。`:201-208` 的 input-mode action 初始色 `colorIcon`（`theme/util/alias.js:62` = `colorTextTertiary`），并声明 hover 高度 50%→60%。
- 本库 Round27 起有意保留「步进按钮常显、hover 用 `SurfaceHover` 背景 + `Palette.Text` 色」的发现性简化；`ant/input.go` 旧 battrs 初始 `Palette.TextMuted`（`bridge.go:30` 实为 TextSecondary 0.65）、hover 同时改灰底与 Text、disabled 仍 TextMuted。旧探针（360×180，Column padding24，值12）：初始背景 `ffffff`、arrow 最暗像素 `(101,33)=(142,142,142)`、minSum426；hover 停稳背景 `f5f5f5`、最暗 `(98,98,98)`、minSum294；press 背景 `fafafa`、取消回 f5；移出回初始。

### 115.2 实现

- `ant/input.go:1038` 初始 icon 改 `internal.TextTertiary(t)`（antd colorIcon）；`:1039` hover 改 `s.Hover(s.TextColor(s.Palette.Accent))`（handleHoverColor=colorPrimary，删除 SurfaceHover 背景）；`:1044` disabled 改 `internal.TextDisabled(t)`（colorTextDisabled=TextQuaternary）。沿用已有的 `ui.Animate{200ms, ui.Linear, Colors: true}` 与 `Pressed(Background(FillAlter))`，不改几何/值/键盘/点击逻辑/API。
- **当时未改** hover 高度 50%→60% 与 actions 宽度/opacity 展开（仍沿用本库常显、固定列宽的发现性取舍；其中 hover 高度几何已由 Round 108 §116 补齐）；`TextTertiary` / `TextDisabled` 同步使用高对比度 helper 的既有语义。

### 115.3 验证

- 改写 `ant/uiux_input_focus_motion_test.go:285::TestUIUXNumberInputStepMotionLinear`：以 arrow 固定最暗像素 R 通道验证 200ms linear（初始177→约128ms采样125→终态96，progress `.642` 对 `.640`；旧测试测灰底 255→245）；断言 hover 背景保持 `ffffff`、终态 icon 为 colorPrimary（96,162,255 抗锯齿）、首帧 Animating/FrameRequested 与停帧、值不变。（Round108 加入高度后已改写为 v=99 disabled 固定像素 .559，见 §116.3。）
- 改写 `ant/uiux_numberinput_pressed_motion_test.go:21::TestUIUXNumberInputStepPressedBackgroundTransition`：初始最暗灰177；hover 白底+主色文字；press 背景 `fafafa`（经过中间色），cancel 回 `ffffff`，移出 icon 回177，耗尽 `v=99` 后 icon 变灰 `211,211,211`（colorTextDisabled，比初始更浅）、背景仍白、值不变。旧实现初始142 / hover 灰底 f5 / disabled 与初始同色会失败。（Round108 加入高度后 hover/cancel 改用当前 bounds 内 max(B−R)；见 §116.3。）
- Golden 16 张（`input-03/11/27/45 × light/dark/standard/compact`）只变步进箭头列：compact 单组34、standard32；`input-45` 两组68/64；bbox 宽6–7，无文字/边框/背景差异。验证白名单绝对路径后删除重生成、二次重跑通过。全 `ant` 通过；1556 张 golden 重生成后通过。临时探针 `ant/r113_numberinput_hover_colors_probe_test.go` 已删，日志 `.audit/r113-*`。

### 115.4 仍保留 / 边界

- 本轮只改 NumberInput 步进按钮初始/hover/disabled 的配色目标（及依赖它们的旧测试族）；不改 hover 高度 50%→60%、actions 宽度/opacity 展开、按钮常显、边框/分隔线、步进值/键盘/点击/语义或 API。高度几何当时仍按 §82.4 旧边界保留；Round 108（§116）已补齐 hover 高度几何，actions 展开与常显仍保留。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 116. Round 108：InputNumber 步进按钮补齐 hover 高度 50%→60% 的 flex 等效过渡（2026-12-26，goal round 108）

### 116.1 对照与缺口

- antd 6.7.2 `input-number/style/index.js:146-166` 的 action 自己声明 `transition: all ${motionDurationMid} linear`（200ms linear）；`:201-208` 的 input-mode action 常态 `height:50%`，hover 非 disabled `height:60%`；`:171-183` 的 `.actions` 是 `height:100%; display:flex; flex-direction:column; align-items:stretch; overflow:hidden`，`:187-195` 两项 `flex:auto`。Round 107（§115）已补齐初始/hover/disabled 配色，但仍保留 hover 高度几何作为边界。
- **Edge159 实测**（`.audit/r114-flex-edge.html`，100px actions、两项 `flex:auto;height:50%`，去掉 transition 看终态，因为 headless 虚拟时间不推进 CSS transition）：初始 50/50；hover 上项（height60%）→ 上 **54.5469** / 下 **45.4531**；hover 下项反向对称。原因是 flex-shrink 按基础高 60 + 50 = 110 比例分配，最终为 60/110 与 50/110，不是 50%→60% 字面的 60/40。本库对齐这个浏览器计算终态。
- MyGo 直接 `s.Hover(s.Height(contentH*0.6))` 的探针（360×180，padding24，contentH=30）：hover 上项终态 18/12（60/40），hover 下项颜色已变但上项先声明只压后一项、下项高度仍 15/15。故改为两侧 hover 信号同步驱动高度，不依赖 MyGo Column 只压缩最后一项的行为。

### 116.2 实现

- `ant/input.go:1015` 的 handlers Column 加 `s.Overflow(s.Clip)`（对应 `.actions` 的 overflow:hidden；信号高度恒和 contentH，只作裁切保险）。
- `ant/input.go:1018` 创建两个 `*ui.Signal[bool]`；`:1031-1034` 的 `otherExhausted`；`:1035` 取 `selfHover/otherHover`，按钮创建后 `:1094` `btn.OnHover(func(in bool){ selfHover.Set(in) })`。`:1044-1057` 动态 `s.Height`：`selfBasis, otherBasis` 都从 0.5 起，仅 `hover && !exhausted` 时各自升到 0.6，返回 `contentH*selfBasis/(selfBasis+otherBasis)`。于是无有效 hover 15/15；单侧 hover 60/110 与 50/110（16.363636/13.636364，反向对称）；双方有效 hover 60/120 回 15/15。**复核回归**：耗尽项 basis 仍 0.5 参与 shrink——v=99 悬停下项应 13.636364/16.363636（第一版 early `exhausted→half` 错给 15/16.363636、和 31.363636），v=0 悬停上项对称；不能 early return half。
- `:1070` 的 `s.Hover` 仍只把文字色转 `Palette.Accent`；`:1079-1083` 原有 200ms `ui.Linear` + `Colors` transition 追加 `Height: true`，对应 action `:154` 的 `transition: all ... linear`。无新 API；按钮常显、固定列宽、边框/分隔线、步进/键盘/点击语义均不变。

### 116.3 验证

- 新增 `ant/uiux_numberinput_height_motion_test.go:20::TestUIUXNumberInputStepHoverHeightMotion`（360×180，padding24，v=12，Range0–99）：初始 15/15；上项 hover 后 `tt.Frame()`+96ms → 15.872726/14.127274（progress `.640`，和 30）；停稳 → **16.363636/13.636364**；仍悬停中 `v.Set(99)` → 15/15，`v.Set(12)` 恢复 → 16.363636/13.636364；移出 → 15/15；下项 hover 中间帧 → 14.127274/15.872726，停稳 → 13.636364/16.363636；断言首帧请求/Animating、停帧、中间和及值不变。
- 新增 `ant/uiux_numberinput_height_motion_test.go:175::TestUIUXNumberInputStepExhaustedSiblingHeightMotion`：v=99 悬停可用下项 → 13.636364/16.363636；指针不动 `v.Set(12)` 恢复 → 同上；指针仍在下项时 `v.Set(0)` 自身耗尽 → 15/15；直接移到可用上项（v=0）→ 16.363636/13.636364（下项耗尽仍 50/110）；`v.Set(12)` 恢复 → 同上；直接从上项跨到下项 → 13.636364/16.363636；和恒 30。
- 改写 `ant/uiux_input_focus_motion_test.go:284::TestUIUXNumberInputStepMotionLinear`：高度加入后 arrow 会位移，旧固定最暗像素 `(101,33)` 的 hover 终色已变成 201,224,255、progress `-2.167`；改测 **v=99 耗尽 disabled** 的固定像素颜色 177→96ms **196**→终态 **211**，progress **`.559`** 对 200ms linear `.560`（初始/终态精确区间 172–182 / 205–215），并断言 Animating/FrameRequested/停帧。
- 改写 `ant/uiux_numberinput_pressed_motion_test.go:21::TestUIUXNumberInputStepPressedBackgroundTransition` 的 hover/cancel 判断：固定 arrow 像素会跟随高度移动，改为每次按 `AccessByRole` 当前 bounds 量 `max(B−R)`（初始 0 → hover 159；cancel 后 >100），背景仍断言 hover 白底、press fafafa（经过中间色）、cancel 回 ffffff、移出最暗灰 177、v=99 耗尽 211 灰、值不变。
- 全 `ant` 通过；1556 张 golden 通过且**无静态基线变化**（仅 hover 动态几何）。临时探针 `ant/r114_numberinput_height_probe_test.go` 与 `ant/r114_exhaust_hover_probe_test.go` 已删；日志 `.audit/r114-*`。

### 116.4 仍保留 / 边界

- 本轮只补齐 NumberInput input-mode 步进按钮的 hover 高度几何（200ms linear、等效终态 60/110 与 50/110）；**未做** antd `.actions` 的宽度/opacity 展开（常显仍保留）；边框/分隔线、步进值/键盘/点击/语义或 API 不变；不修改 MyGo Column 的全局布局语义。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 117. Round 109：审查台账校准——关闭 ProgressSuccessColor 与移动端初始偏差的过期记录（2026-12-26，goal round 109）

### 117.1 校准内容

- 本轮不改变任何控件行为/API/视觉基线；在核对当前代码、测试与 antd 6.7.2 类型后发现注释与初始台账互相矛盾：
  - `ant/feedback.go::ProgressStrokeColor` godoc 仍写“success.strokeColor 仍未移植”，但 `ProgressSuccessColor` 已由 Round16/17（§25/§26）实现并支持 `success.strokeColor` 实色（`antd progress/progress.d.ts:40-42` 的 `SuccessProps.strokeColor?: string` 只接受 string，没有渐变/对象形式）。godoc 改为指向 `ProgressSuccessColor`，并注明该字段类型仅 string。
  - docs/20 §40.1 及 §38 旧边界仍把 `success.strokeColor` / `strokeColor` 渐变分别写“未移植/仍未做”。加历史注记：`ProgressSuccessColor`（Round16/17 §25/§26）与 `ProgressStrokeGradient`（Round35/36 §43/§44）后续已关闭，避免读者误当当前缺口。
  - [docs/design/16-mobile.md §12.2](16-mobile.md) 的 10 条“已知偏差”是 2026-12-18 建包快照；其中 §12.4 后已关闭的 #4 NumberKeyboard 右侧列、#5 ImageViewer 缩放、#8 Stepper 换肤、#9 WaterMark 旋转、#10 PickerView/CascadePickerView 选中行高亮与上下 1px 线，直接在旧条目上标注已关闭并加状态提示。未确认关闭的 #1/#2/#3/#6/#7 保留原记录。

### 117.2 验证与边界

- 代码仅改 `ant/feedback.go` 注释与文档；`go test ./ant -run Progress -count=1` 与 `go test ./ant-mobile -count=1` 通过（含 `TestUIUXProgressSuccessSegment`、Circle success/渐变测试、`TestMobileScreenshots` 16 张），`gofmt`/`git diff --check` 通过。无 golden、API、语义变化。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 118. Round 110：DateInput / TimeInput / DateRangeInput 对齐 outlined 焦点环与 200ms 过渡，并修复输入框 hover 覆盖 focus 边色（2026-12-26，goal round 110）

### 118.1 对照与缺口

- antd 6.7.2 `date-picker/style/index.js:94`：picker root 声明 `transition: border / box-shadow / background-color 200ms`（默认 CSS ease）；root 经 `variants.js:6` 套用 `input/style/variants.js:25-39` 的 outlined 规则：hover 只换 `hoverBorderColor` 并维持容器白底，`:focus-within` 为 1px `activeBorderColor`（primary）+ 2px `activeShadow`（controlOutline 10%）。本地 `wrapPickerWidth` 旧实现只管宽高/字号/圆角与 Invalid 边，没有 focus 状态样式或过渡。
- **旧探针**（420×180，Column padding24；DateInput/DateRangeInput 宽 224/304）：初始 top 边 217、外 2px 光环带白；hover 后**背景变 245**（MyGo DateInput 继承的 buttonStyle 灰 hover 底）而边仍 217；聚焦瞬间外环直接变 `145,202,255`（原生即时环）、边仍 217、无 `FrameRequested` / `Animating`。TimeInput hover 无变化；点击小时段聚焦边从 217 **硬切** 22,119,255，无光环。
- **额外发现（全局输入框）**：MyGo 状态合并顺序 `… FocusWithin, Hover, Pressed, Focused …`（`style/attr.go:190-199`），Hover 晚于 FocusWithin 会覆盖同属性。实测 TextInput **先 hover 再聚焦** 时 shadow 到 231,241,255，但边框永久停在 hover 的 64,150,255（不到 primary 22,119,255）；DateInput/DateRangeInput 同理。此前的 focus 测试只用无 hover 的 `tt.Focus`，漏掉了指针悬停中聚焦这条常见路径（hover 信号与聚焦状态并存，与真实点击后的样式状态一致）。

### 118.2 实现

- `ant/input.go:227::inputFocusRing` 不再依赖会被 Hover 覆盖的 `s.Hover(BorderColor)`：`ant/input.go:237::inputFocusBorder` 安装 `ui.NewSignal(false)` + `el.OnHover`，边色由互斥动态层 `s.When(hovered && !el.FocusWithin(), hoverCol)`（`:243`）与 `s.When(el.FocusWithin(), activeCol)`（`:244`）决定；`inputFocusRing` 再叠 `s.FocusWithin` 的 2px 10% `Shadow`。TextInput/TextArea/NumberInput/Combobox/SelectSearch/Native 等所有经 `inputFrame` 或 `inputFocusRing` 的路径统一获得“focus 覆盖 hover”。
- 移除 `inputFrame`（`ant/input.go:92` 起）、TextArea、NumberInput 里的 `s.Hover(s.BorderColor(hover))` 状态边色（保留 200ms Colors/Shadow）；picker 的 `s.Hover` 只覆盖 `Background(bg)`，让 DateInput/DateRangeInput hover 保持白底。
- `ant/picker.go:421::wrapPickerWidth` 改用 `inputFrameColors` 的 bg/border/hover + 200ms `EaseCSS` `Colors+Shadow` transition；新增 `focusHalo` 分支：DateInput/DateRangeInput 走 `inputFocusRing`（`:473`，1px active 边 + 2px halo），TimeInput 走 `inputFocusBorder`（`:475`，只有 1px 边过渡，**不叠外框 halo**）。`el.FocusRing(false)`（`:470`）关闭外层原生即时环，但 MyGo 分段节点自己的焦点 pill/环仍在：键盘 Tab 时若再叠外框 halo 会形成双环，因此 TimeInput 保留其原生分段焦点指示，只补 antd outlined 边框的 200ms 过渡。Invalid/Warning 状态色、disabled 灰底/TextDisabled、只读/标签/值回调/键盘/面板行为均不变，无 API 改变。

### 118.3 验证

- 新增 `ant/uiux_picker_focus_motion_test.go:23::TestUIUXPickerHoverFocusRingMotion`（420×180，Light，四路径 TextInput/DateInput/DateRangeInput/TimeInput）：初始边 217/光环白/背景白；hover 96ms 中间态 → 终态边 **64,150,255**、光环白、背景白；随后指针仍悬停时聚焦（TextInput/Date 用 `tt.Focus`，TimeInput 点击 hours 段）：Animating/FrameRequested、96ms 边框为 hover→primary 中间态 → 终态边 **22,119,255**、背景白；前三者 96ms/终态光环为浅蓝→**231,241,255**；TimeInput 的 `focusHalo=false`，96ms 及终态光环均为白（不双环）。指针移出但焦点仍在时边保持 22,119,255、光环按各自方案保持；再点击空白失焦后 200ms 回边 217、光环白。新增 `:201::TestUIUXTimeInputKeyboardFocusRing`：Light 下 `tt.Key(0, Tab)` 后外框 200ms 到 22,119,255、外 2px 带保持白，同时分段仍保留原生焦点环 145,202,255（防止键盘双环回归）。
- 全 `ant` 通过。1556 golden 首次报 **32 张** 变化：`input-05/08/12/29/50 ×4`（日期与时间、自动补全、提及、日期尺寸、表单内日期）与 `select-21/23/32 ×4`（提及候选、自动补全建议、自定义候选）。用 `GOLDEN_ONLY` 重渲染到 `.audit/r118-golden-new` + Pillow RGB diff 确认：autocomplete/Mentions 12 张只变边框/2px 光环（旧 hover 蓝 64,150,255 → primary 22,119,255；dark 60,137,232 → 22,104,220；changed 558/972px）；DateInput 三组 20 张还包含 hover 背景由旧 245→255（dark 39→20），diff 覆盖整个框内但文本/布局无位移。White-list 验证后删除重生成、二次重跑通过。临时探针 `ant/r118_picker_focus_probe_test.go` 已删；日志 `.audit/r118-*`。

### 118.4 仍保留 / 边界

- 本轮只修 outlined 输入/选择器包装层的 hover/focus 边色与光环过渡（含全局 `inputFocusRing` 的 focus-over-hover 优先级）；不改 DatePicker/TimePicker 面板内部其它 transition、面板打开/选择逻辑、尺寸/padding 或其它非 `inputFrame` 控件（如 Checkbox/Radio/Select trigger 的独立状态层）。原 `s.Hover` 边色改为 `OnHover` 信号 + When 后，所有既有 hover/focus/移出测试与静态/交互 golden 均已复核。
- **TimeInput 边界**：不叠外框 halo，保留 MyGo 分段原生焦点 pill/ring（`FocusRing(false)` 只作用于 wrapper 自身，MyGo 无子节点 ring 开关）；鼠标点击可见分段 pill + 1px primary 边过渡，键盘 Tab 为分段原生环 + 外框边，非 antd 完整外环。这是为避免键盘内外双环的取舍，不宣称 TimeInput 与 antd 整套焦点环完全一致。
- **OnHover 回调边界**：MyGo `Element.OnHover` 是单回调赋值（`ui/engine.go:1860-1864`），无 `Hovered()` 状态读取或叠加 API；`GroupHover` 只作用于组内子孙，重构 inputFrame 包裹层会影响既有布局/标签/尺寸。`inputFocusBorder` 因此预留了调用元素自身的 `OnHover`，若调用方在返回的 ant 输入控件上再次 `.OnHover(...)` 会覆盖内部悬停信号（hover 边色可能不更新），与 Button/Checkbox/Select/Slider 等本库其它内部使用 OnHover 的控件模型一致；本轮未新增叠加回调 API。
- **Round111 §119 更正/补齐**：上文“保留 200ms Colors/Shadow”的 TextArea 实际是自建外框而非 `inputFrame`，当时没有 `ui.Animate`（hover/focus 仍硬切），且 `TextAreaBuffer` 还残留状态 `s.Hover(BorderColor)` 使悬停中聚焦停在 64,150,255。两者已由 Round111 按 antd raw textarea 的 `all 300ms` 补齐，并移除 TextAreaBuffer 的隐式状态边色。
- 其余旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 119. Round 111：TextArea / TextAreaBuffer 对齐 antd 300ms 边框与焦点阴影过渡，并修复 buffer 悬停覆盖 focus（2026-12-26，goal round 111）

### 119.1 对照与缺口

- antd 6.7.2 `input/style/index.js:56` 的共享 Input 基础声明 `transition: all ${motionDurationMid}`（200ms）；`input/style/textarea.js:16` 的 raw `textarea` 另声明 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → **CSS 默认 ease**），覆盖 TextArea 的边框与 `:focus-within` box-shadow 等属性。outlined 目标仍来自 `input/style/variants.js:25-39`：hover `hoverBorderColor`，focus 1px `activeBorderColor`（primary）+ 2px 10% `activeShadow`。
- **旧探针**（420×220，Light，Column padding24/Width420，控件 `.Style(Width360)`；外框 x24..384、topY24、中轴 x204）：TextArea 与 TextAreaBuffer 初始边217/外2px带白 → MoveTo 后**立即**边64,150,255（`FrameRequested=false`、`Animating=false`）→ 聚焦仍无任何过渡。TextArea 聚焦立即22,119,255/光环231,241,255；TextAreaBuffer 因 `ant/native_skins.go:448` 的旧状态 `style.Hover(BorderColor)` 在 MyGo 状态合并中压过 FocusWithin，**悬停中聚焦后边永久停在 64,150,255**（光环已231,241,255）——与 Round110 修复的 `inputFocusRing` 同源，但这条自建外框漏在上一轮清单外。

### 119.2 实现

- `ant/input.go:72` 新增包内 `textAreaMotion = ui.Animation{Duration:300ms, Ease:internal.EaseCSS}`。`ant/input.go:544::TextArea` 的自建 Row 外框在 border 属性后追加 `ui.Animate(&ui.Transition{Animation:textAreaMotion, Colors:true, Shadow:true})`（`:582`）。
- `ant/native_skins.go:412::TextAreaBuffer` 的外框同样追加 300ms Colors+Shadow（`:431`），并删除 `style.Hover(style.BorderColor(...))`；其 hover/focus 边色改由已调用的 `inputFocusRing`（`:514`）互斥 When 动态层处理，因此 focus 可靠覆盖 hover。校验态静态描边、disabled 分支、行高/行数/内边距/清除图标/输入值/回调均不变，无 API 改变。
- 只对 TextArea 家族补动效与边色优先级；TextInput 系仍按共享 outlined `all 200ms`，不把两者时长混用。

### 119.3 验证

- 新增 `ant/uiux_textarea_focus_motion_test.go:19::TestUIUXTextAreaHoverFocusMotion`（TextArea / TextAreaBuffer 两子测试，420×220 Light，外框 topY24、中轴 x204）：初始边217/光环白；MoveTo 后 Animating；96ms 边框 `89,161,249`（217→64 中间态）→ settle 边 **64,150,255**、光环白。悬停中 `tt.Focus("简介")`：FrameRequested/Animating，96ms 边 `29,124,255`（hover→primary 中间态）、光环 `235,243,255`（非白非终态）→ settle 边 **22,119,255**、光环 **231,241,255**。移出但焦点仍在：边/光环保持；点空白失焦：96ms 回落中间态，终态边217/光环白。旧实现同探针下无帧且 TextAreaBuffer 聚焦后停在64（测试会失败）。
- `go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无静态/交互基线变化）；临时探针 `ant/r119_textarea_motion_probe_test.go` 已删，日志 `.audit/r119-textarea-motion-probe-{before,after}.log` / `.audit/r119-textarea-focus-formal-test.log` / `.audit/r119-ant-all.log` / `.audit/r119-golden.log`。

### 119.4 仍保留 / 边界

- 本轮只改 TextArea 与 TextAreaBuffer 外框的边框/阴影颜色补间与 TextAreaBuffer 的 hover→focus 优先级（antd 的 raw textarea `all` 中本库能补间的 Colors/Shadow 属性）；不改 typing/caret/IME、rows/尺寸/行高、校验态目标、disabled/readonly 语义、clear 图标或回调，也不动其它控件。TextAreaBuffer 仍为本库无 antd 对应物的高性能变体，仅外观/焦点动效对齐 TextArea。
- Round110 的 TimeInput 无外框 halo、OnHover 单回调等边界不变；Notification 600ms/200ms 容器高度、Menu 几何、MyGo ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 120. Round 112：可排序 Table 表头背景过渡改为 antd sorter 覆盖的 300ms CSS ease（2026-12-26，goal round 112）

### 120.1 对照与缺口

- antd 6.7.2 `table/style/index.js:91` 的通用 thead th 是 `transition: background-color motionDurationMid ease`（200ms）；但 `table/style/sorter.js:11-16` 的 `.ant-table-wrapper .ant-table-thead th.ant-table-column-has-sorters` 声明 `transition: all motionDurationSlow, left 0s`（**300ms CSS 默认 ease**）。前者选择器是 thead 下通用 th（0,2,3 级），后者多一个 `.ant-table-column-has-sorters` 类（0,3,1 级）且样式更具体，因此可排序表头 hover/已排序的 background 应走 300ms，而不是通用 200ms。
- Round65（§73）给可排序表头挂 `tableColorMotion`(200ms)，Round85（§93）只把排序 caret 色改成 300ms，把可排序 th 背景 200ms 误当成通用规则保留。**旧探针**（760×260，Light，Column padding24，Table 可排序列 部门/人数/备注，采样 header 左上内 4px 纯底）：初始 `fafafa`；MoveTo 后 `f8f8f8`、`Animating=true`；`Advance(96ms)` 后 `f1f1f1`；再 `Advance(104ms)`（到旧 200ms 窗口）终色 `f0f0f0` 且 **`Animating=false / FrameRequested=false`**。可排序表头实际只跑了 200ms。

### 120.2 实现

- `ant/table.go:22-27` 的 `tableSorterColorMotion` 注释补充 `sorter.js:16` 的 `th.column-has-sorters` `all 300ms` 来源；该变量已是 300ms `internal.EaseCSS`，与 caret 共用同一 sorter 时机（`:705,710` 不变）。
- `ant/table.go:634` 的 `col.Sortable` header cellStyle 由 `tableColorMotion` 换为 `tableSorterColorMotion`（仍 `Colors:true`，只补颜色）。通用表体行 hover/选中（`:876`）及普通表头的 200ms 规则不改；静态色、列宽/对齐、排序方向/aria/键盘/点击回调/API 不变。

### 120.3 验证

- 更新 `ant/uiux_table_hover_motion_test.go:126::TestUIUXTableHeaderHoverColorTransition` 注释/报错为可排序 300ms 口径（既有中间色/终态断言保持通过）。新增 `:213::TestUIUXTableSortableHeaderHoverCSSEase300`：同样 760×260/宽度 Fill/可排序三列、采样点 header 左上 +4；初始 `fafafa`，MoveTo 后 `Animating+FrameRequested`；`Advance(96ms)` 得中间色 `f2f2f2`、仍动画中；再 `Advance(104ms)`（旧 200ms 实现此时已停帧）新实现仍须 `Animating+FrameRequested`；随后 settle 到 `f0f0f0` 且停帧，指针移出也经 300ms 回程到 `fafafa`。探针实测新实现 96ms 为 `f2f2f2`、200ms 时仍 `Animating=true`（颜色因 CSS ease 已量化到 `f0f0f0`，但时钟未停）。
- `go test ./ant -run '^TestUIUXTable(SortableHeaderHoverCSSEase300|HeaderHoverColorTransition|RowHoverColorTransition)$'` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r120_table_sort_head_probe_test.go` 已删，日志 `.audit/r120-*`。

### 120.4 仍保留 / 边界

- 本轮只改可排序表头背景的过渡时长（hover 与已排序状态共用 300ms CSS ease，只补 Colors）；不改 sorter 位置/形状/300ms caret、通用表体行与普通表头 200ms、排序/点击/aria、尺寸/列宽或 API。`sorter.js:16 transition: all` 的其它属性/其它 Table transition 旧边界不变。
- `tableColorMotion` 仍用于 tbody 行 hover/选中（本轮不混用）；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 121. Round 113：可排序 Table 表头补齐 focus-visible 文字主色与 300ms 过渡（2026-12-26，goal round 113）

### 121.1 对照与缺口

- antd 6.7.2 `table/style/sorter.js:23-25`：`th.column-has-sorters` 的 `&:focus-visible { color: colorPrimary }`；同一 `th` 在 `:16` 的 `transition: all motionDurationSlow`（300ms CSS 默认 ease）也覆盖 title 的继承颜色，因此只有键盘焦点可见时标题转为 primary 且平滑补间，鼠标点击后的焦点不触发 `:focus-visible`。
- 本库 `ant/table.go` 的可排序表头是 ButtonBase，但标题文字使用 `titleStyle` 的显式 `TextColor(style.Palette.Text)`，父级颜色无法传入；alias 后也没有读取 `cell.FocusVisible()` 的规则。**旧探针**（760×260 Light，可排序列 部门/人数/备注；`tt.Find("部门")` 标题/表头 rect `{X:25,Y:25,W:236.66667,H:52.4}`，用 `uploadMinRGBSum` 取最深文字像素）：初始 RGB 和 90；Tab 后 `tt.Focused("部门")=true` 但 RGB 和仍 90、`FrameRequested=false / Animating=false`，完全没有 focus-visible 变色。

### 121.2 实现

- `ant/table.go:667-681` 的 `titleStyle` 仅对 `col.Sortable` 分支把标题 `TextColor` 改为动态函数：`cell.FocusVisible()` 为真返回 `style.Palette.Accent`（colorPrimary），否则 `style.Palette.Text`；同一标题追加 `ui.Animate(&ui.Transition{Animation:tableSorterColorMotion, Colors:true})`（300ms CSS ease，`:681`）。非排序列标题仍用原静态 TextColor。
- 不改表头背景/caret 的 `tableSorterColorMotion` 路径、列宽/对齐/排序方向/aria-sort/点击与键盘激活、原生焦点环/焦点语义/API；鼠标点击时 `FocusVisible` 为假，标题会平滑回到 Text，不把普通点击误作键盘可见焦点。

### 121.3 验证

- 新增 `ant/uiux_table_hover_motion_test.go:292::TestUIUXTableSorterHeaderFocusVisibleColorTransition`：同样 760×260 Table；`tt.Find("部门")` 扫描正文标题，初始最深 RGB 和 90；`tt.Key(0,Tab)` 后 `tt.Focused("部门")=true`、Animating/FrameRequested、首帧和 102（正文→primary 之间）→`Advance(96ms)` 和 311 →在约 200ms 和 392 且仍 Animating（不是普通 200ms 色变）→再 104ms 停帧、终态和 395（primary 约 396，±16 断言）。鼠标点击同一表头后 `Focused=true` 但 `Animating=true`、和 318 开始回落，settle 到 80–105（正文约 90）。旧实现在 Tab 后无帧且始终 90（该测试会失败）。
- `go test ./ant -run '^TestUIUXTable(SorterHeaderFocusVisibleColorTransition|SortableHeaderHoverCSSEase300|HeaderHoverColorTransition|RowHoverColorTransition)$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r121_table_sorter_focus_probe_test.go` 已删，日志 `.audit/r121-*`。

### 121.4 仍保留 / 边界

- 只补可排序表头标题的 `:focus-visible` 文字色目标与 300ms Colors 过渡；不改背景 hover/已排序 300ms、caret 300ms、表头几何/字体、排序/点击/键盘行为、原生焦点环或其它 Table transition。鼠标点击不激活该颜色（`FocusVisible=false`），但排序照常进行。
- Round112 的 `/sorter/ 300ms` 与通用表体行/普通表头 200ms 边界不变；Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 122. Round 114：Table 展开图标补齐 operationUnit `all 300ms` 的悬停底色过渡（2026-12-26，goal round 114）

### 122.1 对照与缺口

- antd 6.7.2 `table/style/expand.js:48` 的 `.ant-table-row-expand-icon` 先展开 `operationUnit(token)`（`style/index.js:145-165`）：该 unit 声明 `transition: all motionDurationSlow`（300ms，未写 timing-function → CSS 默认 ease），expand.js 还给它 `&:focus, &:hover, &:active { border-color: currentcolor }`；图标两枚伪元素的 `transform 300ms ease-out` 是另一条规则（Round75 §83 已对齐旋转，本库 TypeScript 近似为 Right 图标）。
- 本库 `ant/table.go` 展开按钮的既有表现是 32×32 ButtonBase 上 `Hover(Background(FillSecondary))`（目标色是本地既有可发现性适配），但该按钮没有 `ui.Animate`：行 hover 的 200ms 底色已停稳后，指针移入按钮会立即 `fafafa→f0f0f0`。**旧探针**（600×320 Light，Column padding16/Width Fill，TableExpandable 父级+子A/子B，展开按钮 bounds `{17,77.71631,32,32}`，采样按钮左上内 4px 即 `(21,81)`）：初始白，行 hover settle `fafafa` 且 frame/anim=false；MoveTo 按钮后立即 `f0f0f0`、`FrameRequested=false / Animating=false`（无过渡）。

### 122.2 实现

- `ant/table.go:41` 新增包内 `tableExpandIconColorMotion = ui.Animation{Duration:300ms, Ease:internal.EaseCSS}`；注释引 `expand.js:48` 经 `operationUnit` 的 `all motionDurationSlow`，与箭头 `tableExpandArrowMotion`（300ms EaseOutCSS）分开。
- `ant/table.go:497` 展开按钮 ButtonBase 的 Style 追加 `ui.Animate(&ui.Transition{Animation:tableExpandIconColorMotion, Colors:true})`。只给既有 `Hover(Background(FillSecondary))` 背景补间；不改变按钮 32×32 命中区/箭头造型/焦点/点击/展开语义或 API，也不把 antd 的 `border-color: currentcolor` 目标另加进来。

### 122.3 验证

- 新增 `ant/uiux_table_expand_arrow_motion_test.go:158::TestUIUXTableExpandIconHoverColorTransition`：同 600×320/16 padding 布局；先移到同一行空白列并 `Advance(400ms)`，确认行 hover 底 `fafafa` 且停帧（隔离行 200ms Colors）；再移入展开按钮：Animating/FrameRequested，首帧 `f9f9f9`→`Advance(96ms)` `f3f3f3`→`Advance(104ms)` 到约 200ms 仍 Animating（不是行 200ms）→`Advance(104ms)` 停帧终态 `f0f0f0`。指针移出按钮但仍留行内：300ms 回程经中间色到 `fafafa`。
- `go test ./ant -run '^TestUIUXTableExpand(ArrowRotation|IconHoverColorTransition)$' -count=1 -v` PASS（箭头旋转回归仍通过）；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r122_table_expand_hover_probe_test.go` 已删，日志 `.audit/r122-*`。

### 122.4 仍保留 / 边界

- 本轮只补展开按钮既有 hover 底色的 300ms Colors 过渡；不改箭头 300ms EaseOutCSS Rotate、按钮几何/命中区/先展开图标近似、焦点/点击/展开状态或 API。antd `operationUnit` 的其它属性/focus/active 边框目标不迁移；Table filter/fixed/自定义列等其它 transition 旧边界不变。
- Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 123. Round 115：Table 内嵌 pager 的页码/箭头按钮补齐 hover 200ms Colors 过渡（2026-12-26，goal round 115）

### 123.1 对照与缺口

- antd 6.7.2 `pagination/style/index.js:431-434` 的非当前页 `.ant-pagination-item:not(.ant-pagination-item-active):hover` 声明 `transition: all motionDurationMid`（200ms，缺省 CSS 默认 ease）并 `background: colorBgTextHover`；`:122-135` 的 prev/next `.ant-pagination-item-link` 有 hover/active 底色目标。Table 的 `usePagination`/antd Table 分页直接复用整个 Pagination，所以 Table 内分页没有另一套时长。
- 本库独立 `Pagination` 早已有 200ms EaseCSS Colors（`ant/pagination.go`），但 `ant/table.go::tablePager` 自建的页码按钮与左右箭头 ButtonBase 都没有 `ui.Animate`：通用翻页按钮 hover/按下与已选中的当前页 hover 描边/文字都会硬切。**旧探针**（640×520 Light，5 行×2列，`TablePageSize(2)`，当前默认第1页）：Access 按钮「2」bounds `{528,167.43262,32,32}`、「下一页」`{608,167.43262,32,32}`，采样各自左上内4px；页码2 初始 `ffffff`、无帧/动画 → MoveTo 后立即 `f0f0f0` 且 `FrameRequested=false / Animating=false`；下一页同理。

### 123.2 实现

- `ant/table.go:48` 新增包内 `tablePagerColorMotion = ui.Animation{Duration:200ms, Ease:internal.EaseCSS}`（引 pagination/style 的 200ms motion 依据）。
- `ant/table.go:1122` 的 `tablePager.item` 页码 ButtonBase 与 `:1142` 的 `itemIcon` 左右箭头 ButtonBase 的 Style 各追加 `ui.Animate(&ui.Transition{Animation:tablePagerColorMotion, Colors:true})`。沿用既有 hover/current 目标色（未选中 hover `FillSecondary`、按下 `Fill`、当前页 hover `HoverColor(Accent)`）与点击/页数/省略号逻辑。与独立 Pagination 的 200ms 对齐；为保持组件内一致，当前页的 hover 边/字也统一走 200ms（antd 该过渡只在非当前 hover 选择器上显式声明，属本库既有 Pagination 适配口径）。

### 123.3 验证

- 新增 `ant/uiux_table_pager_motion_test.go:19::TestUIUXTablePagerHoverColorCSSEase`（640×520，同表 5 行×2列，TablePageSize2）：页码2 初始白→MoveTo 后 Animating/FrameRequested、首帧 `fefefe`→Advance(96ms) `f1f1f1` 仍动画中→Advance(104ms) 停帧并到 `f0f0f0`；再移到「下一页」箭头：首帧 `fefefe`→96ms `f1f1f1`→200ms 停帧 `f0f0f0`（两条路径都验）。指针移出 pager 后 200ms 回程经中间色至白并停帧。旧实现 MoveTo 首帧即 `f0f0f0` 且 frame/anim=false（时间/中间色断言会失败）。
- `go test ./ant -run '^TestUIUXTablePagerHoverColorCSSEase$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r123_table_pager_probe_test.go` 已删，日志 `.audit/r123-*`。

### 123.4 仍保留 / 边界

- 本轮只给 Table 内嵌 pager 的页码/箭头既有 hover/pressed/current-hover 颜色变化补 200ms Colors；不改独立 Pagination、省略号（已有200ms opacity 交叉）、按钮几何/32×32、点击跳页/页数/disabled/aria/动态重建或 API。当前页切换仍由 `ui.Dynamic` 重建页码项，切换本身不因新 Transition 变成跨项补间；本过渡针对稳定节点的 hover/按下颜色。
- Table filter/fixed/其它 transition、Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 124. Round 116：Transfer 中间移动按钮补齐 antd Button 的 200ms 颜色过渡（2026-12-26，goal round 116）

### 124.1 对照与缺口

- antd 6.7.2 `transfer/style/index.js:267-277` 的 `.ant-transfer-actions` 直接放 antd `Button`（small primary，24×24）；`button/style/index.js:34` 对 `color/background-color/border-color/box-shadow/opacity` 声明 `motionDurationMid motionEaseInOut`（200ms，EaseAntdInOut）。本库 `ant/transfer.go` 没有用通用 Button，而是按 antd 目标自绘 24×24 ButtonBase（`:383-399`），active 时 Accent 底 hover `HoverColor(Accent)`、pressed `ActiveColor(Accent)`，但完全没有 `ui.Animate`。
- **旧探针**（560×340 Light，3 个候选，先 Click 候选A 使「移到右侧」从禁用灰变 active，再把指针移到外并 Advance600 等选中行 300ms 过渡停稳；若不等会误把行 hover 回程当成按钮动画）：按钮 `{188,74,24,24}`、采样左内4px `(192,86)`；初始 `1677ff`；MoveTo 后**立即 `4096ff` 且 `FrameRequested=false / Animating=false`**——active hover 硬切。

### 124.2 实现

- `ant/transfer.go:392-397` 的 `arrow` 共用 ButtonBase Style 加 `ui.Animate(&ui.Transition{Animation:internal.MotionMid(), Colors:true})`。`internal.MotionMid()` = 200ms `EaseAntdInOut`，对齐 antd Button 的 motionDurationMid + motionEaseInOut。一个 `arrow` 构造同时用于左右两个方向（移到右侧/移回左侧），均获得过渡。
- 只补既有 active/inactive hover/pressed/disabled 配色的 Colors 插值；button 尺寸/圆角/箭头 Icon/禁用灰底/“有勾选项才 active”的判定/点击移动/Selection/回调/API 不变。本地移动按钮无 box-shadow/opacity 状态，故不用 Shadow/Opacity。`s.Hover` 和 `s.Pressed` 的 active 分支在同一 Button 上，随 Transition 一并补间。

### 124.3 验证

- 新增 `ant/uiux_transfer_action_motion_test.go:21::TestUIUXTransferActionHoverColorTransition`：560×340，Click 候选 A 勾选→MoveTo(4,330)+Advance600 settle→`AccessByRole(RoleButton, TransferMoveRight)` bounds 24×24、采样左内4px `(b.X+4, b.Y+b.H/2)`；active 初始 `1677ff`→MoveTo 按钮中心 Animating/FrameRequested、首帧未到 `4096ff`→Advance(96ms) `3890ff`（中间色）仍 Animating→Advance(104ms) 停帧 `4096ff`。移出至空白后 200ms 回程经中间色精确回 `1677ff`。旧实现 MoveTo 首帧即 `4096ff` 且无帧/动画（会失败）。
- `go test ./ant -run '^TestUIUXTransfer(ActionHoverColorTransition|ListItemColorTransitions)$' -count=1 -v` PASS（行 300ms 既有测试保持）；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r124_transfer_action_probe_test.go` 已删，日志 `.audit/r124-*`。

### 124.4 仍保留 / 边界

- 本轮只给 Transfer 中间左右移动 ButtonBase 的 Colors 补 `internal.MotionMid()` 200ms EaseAntdInOut（hover 路径有像素回归；pressed 共用同一 Transition、未另写按下帧测试）；不改 antd Button 的 box-shadow/opacity 等其它属性、按钮几何/图标/禁用/移动/选择/回调/API。
- 不改 Transfer header-dropdown 箭头、search、checkbox、列表行 300ms、popup 内过渡等其它既有路径；Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等旧 backlog 不变；整体 goal 保持 active。

## 125. Round 117：竖向 Tabs 页签本体补齐共享 `tab-btn` 的 300ms CSS ease Colors 过渡（2026-12-26，goal round 117）

### 125.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:526-591` 的 `.ant-tabs-tab` 本体声明 `color: itemColor` 与 `&:hover { color: itemHoverColor }`；对应内容层 `.ant-tabs-tab-btn` 在 `:544-546` 统一 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）。左侧/右侧仅覆盖 `padding` 等布局（`:315-326`），不覆盖该 transition，因此竖向页签 hover/激活时文字色同样走 300ms。本地 `tabsLineTab` 已使用 `tabsLineColorMotion`(300ms EaseCSS) Colors，但独立实现 `tabsVertical` 只在页签内右侧指示条挂 Animate，页签本体（`:477-500` 旧的 hover FillTertiary/HoverColor、Pressed ActiveColor、Active Accent）没有 Transition。
- **旧探针**（420×180 Light，Column padding24，TabsVertical，两项 概览/明细，当前第一项；未选中的「明细」RoleTab bounds `{24,74.47754,371,34.47754}`，右侧内8px `(387,91)` 是纯悬停底采样、拒绝文字/指示条；`uploadMinRGBSum(bounds)` 取最深文字像素）：初始底 `ffffff`、文字 RGB 和 93、frame/anim=false；MoveTo 后立即底 `f5f5f5`、文字和 468、仍 `FrameRequested=false / Animating=false`。文字与底色均硬切。

### 125.2 实现

- `ant/tabs.go:20` 的 `tabsLineColorMotion` 注释补记：tabs/style/index.js:544-546 的基础 `tab-btn` 也作用于 vertical，垂直只覆写布局；本地 `tabsLineTab` 与 `tabsVertical` 共用该 300ms EaseCSS Colors（`tabsLineColorMotion` 定义在 `:18`）。
- `ant/tabs.go:480-486` 的 `tabsVertical` 页签 `attrs` 追加 `ui.Animate(&ui.Transition{Animation:tabsLineColorMotion, Colors:true})`，在既有 TextColor/hover/pressed/active When 规则之上只加颜色补间。横向/卡片/换行、页签几何/选中切换/方向键/RoleTab/aria/指示条 300ms 路径均不变；无新 API。

### 125.3 验证

- 新增 `ant/uiux_tabs_vertical_motion_test.go:20::TestUIUXTabsVerticalHoverColorCSSEase`：同一 420×180 竖向两项布局；初始底白、文字和最暗约93；MoveTo 后 Animating/FrameRequested，首帧底尚未到 `f5f5f5`（文字约107）；Advance(96ms) 底 `f8f8f8`、文字和约364 且仍整理；Advance(104ms) 到约200ms 仍 Animating（不是200ms），Advance(104ms) 停帧底 `f5f5f5`、文字和约468（±范围断言）。移出 (4,170) 后 300ms 回程经中间色至白底/正文色停帧。旧实现 MoveTo 首帧即 f5f5f5/text468 且无帧（失败）。
- `go test ./ant -run '^TestUIUXTabsVerticalHoverColorCSSEase$' -count=1 -v` PASS；`go test ./ant -count=1` PASS（既有 `TestUIUXMotionTabsVerticalIndicator` 等 Tabs 测试保持）；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r125_tabs_vertical_hover_probe_test.go` 已删，日志 `.audit/r125-*`。

### 125.4 仍保留 / 边界

- 本轮只给 `tabsVertical` 页签本体的既有 hover/selected/pressed Colors 补 300ms EaseCSS；不改横向/卡片/换行 Tabs、右侧 2px 指示条逐项交叉淡出几何、antd 单一 ink-bar 的 height/top 过渡、标签几何/字体/点击切换/键盘/aria/API。悬停浅底为本地既有额外交互，沿用既有目标色，仅加颜色过渡。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 126. Round 118：ant.Link 补齐 Typography.Link / operationUnit 的 300ms 颜色过渡（2026-12-26，goal round 118）

### 126.1 对照与缺口

- antd 6.7.2 `typography/style/mixins.js:40-66` 的 `getLinkStyles` 对 `&.ant-typography-link` 展开 `operationUnit(token)`；operationUnit（`typography/style/index.js:145-165`）声明 `transition: all ${motionDurationSlow}`（300ms，未写 timing-function → CSS 默认 ease）以及 `color: colorLink`、`:hover colorLinkHover`、`:active colorLinkActive`。因此 `Typography.Link` 的 hover/active 文字色由同一 300ms 过渡补间。本库 `typography.go` 的复制操作按钮已在 Round70（§78）复用 `typographyActionMotion` 300ms EaseCSS，但 `native.go::Link`（对应 Typography.Link，不是原生 ui.Link）有 Hover/Pressed 色目标却没有 `ui.Animate`。
- **旧探针**（420×120 Light，Column padding24，`ant.Link("示例链接","https://example.com")`；Access RoleLink bounds `{24,24,372,22.001}`，`uploadMinRGBSum(bounds)` 取最深文字像素）：初始 RGB 和 396（colorLink `#1677ff`）、无帧；MoveTo 后**立即 537 且 `FrameRequested=false / Animating=false`**（HoverColor 硬切）。

### 126.2 实现

- `ant/native.go:34-40` 的 `Link` 基础 `attrs` 追加 `ui.Animate(&ui.Transition{Animation:typographyActionMotion, Colors:true})`；`typographyActionMotion`（`ant/typography.go:297`）= 300ms `internal.EaseCSS`。同一过渡覆盖默认→hover、hover→pressed/active 与移出回程；Disabled 分支只有静态 TextDisabled、没有 hover/pressed，不会被错误着色。
- 不改 `ant.Link` 的主色/`HoverLightColor`/`ActiveColor` 目标、无下划线与 lineHeight、RoleLink/Focusable/键盘、OpenURL/OnClick/Disabled 语义/API；不改原生 `ui.Link`、Breadcrumb/Anchor 的各自颜色路径或 Typography 复制按钮的已有动画。

### 126.3 验证

- 新增 `ant/uiux_link_color_motion_test.go:21::TestUIUXLinkHoverColorTransitionCSSEase`（420×120 Light，Column padding24）：初始最深文字 RGB 和 396（385–410）；MoveTo 后 Animating/FrameRequested、首帧 401（介于 colorLink 与 Hover 之间）→Advance(96ms) 498→Advance(104ms) 到约200ms 仍 Animating（排除 200ms）→Advance(104ms) 停帧终态 537（525–550）。移出 (2,110) 后 300ms 回程经中间色精确回初始 396（385–410）并停帧。旧实现 MoveTo 首帧即 537 且无帧/动画（测试失败）。
- `go test ./ant -run '^TestUIUXLinkHoverColorTransitionCSSEase$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r126_link_hover_probe_test.go` 已删，日志 `.audit/r126-*`。

### 126.4 仍保留 / 边界

- 本轮只给 ant.Link 既有 hover/pressed 文字色补 operationUnit 300ms CSS ease Colors（hover 与移出有像素回归；pressed 与 hover 共用同一 Transition、未另写按下采样）；不改 antd Typography.Link 的其它 operationUnit 属性（未实现操作按钮）、下划线/焦点环/链接语义/API。Typography 复制按钮的动画/目标仍按 §78；原生 ui.Link 不在本库 ant.Link 的调色范围。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 127. Round 119：TimeInput 时钟后缀按钮补齐 200ms CSS ease 的悬停底色过渡（2026-12-26，goal round 119）

### 127.1 对照与缺口

- antd 6.7.2 `date-picker/style/index.js:156-171` 的 `.ant-picker-suffix` 声明 `transition: opacity 200ms, color 200ms`（`motionDurationMid`，未写 timing-function → CSS 默认 ease），是 TimePicker/DatePicker 后缀的 200ms 颜色/透明度时序；antd 的 suffix 本身 `pointerEvents:none`（整个 picker 点击打开）。本库 TimeInput 在原生分段输入上另设**显式可点**时钟 ButtonBase（28×28、hover 背景 FillSecondary、用于打开自建 HH/MM 面板），是既有交互适配；但该按钮没有 `ui.Animate`，hover 背景从白硬切 `f0f0f0`。
- **旧探针**（420×180 Light，Column padding24/Width420，`TimeInput(now, AriaLabel("开始时间"))`；Access RoleButton「开始时间」bounds `{216,26,28,28}`，采样顶内2px 中点 `(230,28)` 避开居中16px 时钟图标）：初始 `ffffff`、frame/anim=false；MoveTo 后立即 `f0f0f0` 且仍 `FrameRequested=false / Animating=false`（无任何外层/按钮过渡残留）。

### 127.2 实现

- 复用 `ant/picker.go:18::pickerCellColorMotion`（200ms EaseCSS；原用于时间面板 HH/MM cell）；`:13-18` 注释补记同一 motion 也用于时钟后缀的 picker suffix 200ms 依据。
- `ant/picker.go:84-85` 时钟 ButtonBase Style 在既有 `s.Hover(s.Background(internal.FillSecondary(t)))` 后追加 `ui.Animate(&ui.Transition{Animation:pickerCellColorMotion, Colors:true})`。只给已有 hover 背景补间；不改变按钮 28×28 命中区/Attach 右侧位置/时钟 Icon 色/点击展开/打开态/面板/键盘/aria/Disabled/ReadOnly/API。

### 127.3 验证

- 新增 `ant/uiux_timeinput_clock_motion_test.go:20::TestUIUXTimeInputClockHoverColorTransition`：同 420×180/Column padding24 布局；RoleButton bounds 28×28、采样 `(b.X+b.W/2,b.Y+2)`；初始白→MoveTo 按钮中心 Animating/FrameRequested、首帧 `fefefe`→Advance(96ms) `f1f1f1` 仍动画中→Advance(104ms) 停帧 `f0f0f0`；移出 (2,170) 后 200ms 回程经中间色回白并停帧。旧实现 MoveTo 首帧即 `f0f0f0` 且无帧/动画（失败）。
- `go test ./ant -run '^TestUIUXTimeInputClockHoverColorTransition$' -count=1 -v` PASS；`go test ./ant -count=1` PASS（既有时间面板 cell 200ms 等测试保持）；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r127_timeinput_clock_hover_probe_test.go` 已删，日志 `.audit/r127-*`。

### 127.4 仍保留 / 边界

- 本轮只给 TimeInput 时钟按钮既有 hover 背景补 200ms EaseCSS Colors；不改 antd suffix 的 `pointerEvents:none` / clear 互斥显隐（本地 TimeInput 无 clear，显式时钟按钮是既有适配）、Icon 静态色/面板 slide/时间 cell 200ms/外框 outlined 焦点环（Round110）/Disabled/ReadOnly 不出时钟按钮等；不改按钮几何/点击/aria/API。
- mobile 审定：antd-mobile 5.43.0 CSS 中仅 button/collapse/dropdown/floating-bubble/progress-bar/progress-circle/rate/segmented/switch 含 transition，本地对应已各有 Animate（Rate 300ms、Segmented颜色、Progress 300/350ms、Collapse 箭头、Switch、Button 150ms opacity）；Dropdown 的标题箭头在本地简化 `Dropdown(open, anchor, options)` 无独立箭头节点，不另造 API。其余旧 backlog 不变；整体 goal 保持 active。

## 128. Round 120：EditableText 展示态悬停底色补齐 Typography operationUnit 的 300ms Colors 过渡（2026-12-27，goal round 120）

### 128.1 对照与缺口

- antd 6.7.2 `typography/style/index.js:51-63` 把 `.ant-typography-edit` 归入 `operationUnit(token)`；`es/style/index.js:145-169` 的 operationUnit 声明 `transition: all motionDurationSlow`（300ms，未写 timing-function → CSS 默认 ease）。本库 `ant/native.go::EditableText` 的展示态把文字 + 常驻铅笔做成整行 ButtonBase（单击 / Enter / Space 进入编辑的既有适配，铅笔不再单独占命中区），启用态 hover 背景为 `FillTertiary`，但原先没有 `ui.Animate`，背景从白立即硬切 `f5f5f5`。
- **旧探针**（420×180 Light，Column padding24，`EditableText(value)`）：RoleButton bounds `{24,24,372,22.478}`，采样顶部内 2px 的横向中点 `(210,26)` 避开左对齐的文字与铅笔；初始 `ffffff`、frame/anim=false；MoveTo 到按钮中心后立即 `f5f5f5` 且 `FrameRequested=false / Animating=false`，96/200/304ms 均无变化（无残留动画）。

### 128.2 实现

- `ant/native.go:305-313` 启用态展示 ButtonBase 的既有 `s.Hover(s.Background(internal.FillTertiary(t)))` 同组追加 `ui.Animate(&ui.Transition{Animation:typographyActionMotion, Colors:true})`；复用 `ant/typography.go:297` 的 300ms `internal.EaseCSS`（`ant.Link` 的 operationUnit 颜色过渡同用）。只给既有悬停背景补间，不改变文字/铅笔图标/内边距/按钮几何；Disabled 分支没有 hover 也没有该过渡。

### 128.3 验证

- 新增 `ant/uiux_editable_motion_test.go:22::TestUIUXEditableTextHoverColorTransition`：同 420×180 / Column padding24 布局；初始纯白→MoveTo 启动帧→96ms 中间底色且仍 Animating→约 200ms 仍 Animating（排除 200ms `motionDurationMid`）→约 300ms 停帧为 `FillTertiary` `f5f5f5`；移出 96ms 中间色→300ms 停帧回白。旧实现 MoveTo 首帧即 `f5f5f5` 且无帧（失败）。
- `go test ./ant -run '^TestUIUXEditableTextHoverColorTransition$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant/r128_editable_hover_probe_test.go` 已删，日志 `.audit/r128-*`。

### 128.4 仍保留 / 边界

- 本轮只给启用态 EditableText 展示按钮既有 hover 背景补 300ms EaseCSS Colors；不改编辑态输入框/焦点环/保存取消、单击/键盘进入编辑、Disabled、文字与铅笔静态色/按钮几何/可访问名/API。operationUnit 的其它属性（无中划线下划线、颜色目标等）不另造；整行可点比 antd 独立铅笔按钮更易发现，是保留的既有适配。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 129. Round 121：ant-mobile Button 按压叠层补齐 150ms CSS ease Colors 过渡（2026-12-27，goal round 121）

### 129.1 对照与缺口

- antd-mobile 5.43.0 `es/components/button/button.css:23` 给 `.adm-button` 声明 `transition: opacity ease 0.15s`（CSS ease）；`:40-45` 的空 `::before` 常驻 `opacity:0`，`:active` 时叠层 `opacity:.08`。本库 `ant-mobile/button.go:148-169` 用 `Pressed(Background(pressedBg))` 模拟同一按压层（主色实底 `darken(bg,.08)`，透明底叠黑 8%），实际变化的是 Background。原 `ui.Animate` 在 `:171` 只有 `Opacity:true`，未带 `Colors:true`，因此按压背景没有走该 150ms 过渡。
- **旧探针**（390×160 Light，Column padding16，`Button("确定", ButtonColor(ColorPrimary))`；RoleButton bounds `{16,16,60,39.8}`，采样行中点左侧内边距 `(22,35)`）：初始 `1677ff`、frame/anim=false；`Press` 后**立即 `146deb`、`FrameRequested=false / Animating=false`**；`CancelPress` 立即回 `1677ff` 且无帧（无任何残留动画）。

### 129.2 实现

- `ant-mobile/button.go:171-174` 的 150ms `easeCSS` Transition 在同一对象上补 `Colors:true`（保留原 `Opacity:true`）；注释说明 antd-mobile 按压层是 `::before` opacity `.08` 过渡、本地等价的按压层是 Pressed Background，因此需要颜色补间。按压目标色（实底 darken 8% / 透明底黑 8%）、字号/内边距/圆角/描边、点击守卫/回调、loading/disabled 与 API 均不变。

### 129.3 验证

- 新增 `ant-mobile/uiux_button_press_motion_test.go:18::TestUIUXButtonPressColorTransitionCSSEase`：同 390×160 / Column padding16 主色「确定」；初始 `1677ff` 无帧→`Press` 启动 Animating/FrameRequested 且首帧不是终态→逐帧到停稳，终态 `146deb`，中间存在非端点色；`CancelPress` 启动回程且首帧为中间值→停稳回 `1677ff`，全回程有中间色。旧实现 Press 后已是 `146deb` 且无帧（失败）。
- `go test ./ant-mobile -run '^TestUIUXButtonPressColorTransitionCSSEase$' -count=1 -v` PASS；`go test ./ant-mobile -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）；临时探针 `ant-mobile/r128_button_press_probe_test.go` 已删，日志 `.audit/r128-mobile-button-*`。

### 129.4 仍保留 / 边界

- 本轮只补移动端 Button 既有按压叠层的 150ms CSS ease Colors（像素回归采样主色实底；透明/描边变体共用同一 Transition/按压分支，未另写像素断言）；不改 Pressed 目标色、蓝色主色、按钮几何/文字/回调/disabled/loading，也不改桌面 Button 或其它 ant-mobile 控件/API。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 130. Round 122：复核 ant-mobile 状态过渡并固化真实激活回归测试（2026-12-27，goal round 122）

### 130.1 对照与缺口

- Round121 的 Button 案例说明“有 `ui.Animate`”不等于实际变化属性被覆盖。逐项重读 antd-mobile 5.43.0 CSS 与实际变化属性：Collapse `collapse.css:6` 箭头 `transition: all ease 0.3s` 对应本地 `ant-mobile/collapse.go:60,119-125` 的 300ms CSS ease Pose 旋转；Switch `switch.css:45,60,72` 的 200ms 对应 `switch.go:79,83-89,118,133,141,182`（轨道 Colors、内层/把手 Pose、文字偏移）；Segmented `segmented.css:13,33,79` 的 300ms cubic-bezier 对应 `segmented.go:75-77,142`（item Colors、thumb x/width）；ProgressBar `progress-bar.css:16` width .3s / ProgressCircle `progress-circle.css:32` dashoffset .35s 对应 `progress.go:112,215` 的两个 NewAnimated；Rate `rate.css:23` all .3s 对应 `numeric.go:142` 的 star Colors。FloatingBubble `floating-bubble.css:41` 的 150ms opacity 已由 `float.go:298,318,355,388` 的 NewAnimated 驱动；Dropdown 的独立标题箭头在本地简化形态没有对应节点（§127.4）。
- 旧状：这些组件已有功能测试，但未逐项固定“切换后确实请求帧→中间画面变化→停稳终态变化”。临时探针（各状态信号一次 Set，不检查曲线，仅检查 Animating/FrameRequested 与画面）显示五项在 Set 后均 `anim=true/frame=true`，最终 `anim=false/frame=false`；未发现第二个假覆盖。**本轮无生产源码缺陷需要修**，只把探针转为正式回归测试。

### 130.2 实现（测试）

- 新增 `ant-mobile/uiux_motion_activation_test.go:16::runMobileMotionActivation`：两次 Frame 稳定后复制初态像素；trigger 后 `Frame()` 必须 `Animating && FrameRequested`；`Advance(100ms)+Frame()` 后整图像必须已与初态不同且仍过渡中；循环最多 10×`Advance(100ms)+Frame()` 直至停帧，最终 `Animating/FrameRequested` 为 false 且终态像素与初态不同。
- `ant-mobile/uiux_motion_activation_test.go:52::TestUIUXMobileStateMotionActivation` 五个子测：`:53 Collapse`（active -1→0，含内容展开/箭头旋转）、`:66 Switch`（false→true）、`:74 Segmented`（0→1，多标签）、`:84 Progress`（ProgressBar 10→80 与 ProgressCircle 10→80 同时）、`:99 Rate`（0→3 星色）。仅断言真实激活/中间图/停稳/终态差，不固定这五项的精确 Bezier 曲线或逐毫秒时长；它们沿用 Round119 审计对应并在本轮核过来源的同值 motion。

### 130.3 验证

- `go test ./ant-mobile -run '^TestUIUXMobileStateMotionActivation$' -count=1 -v` PASS（5/5 子测）；`go test ./ant-mobile -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化；本轮无生产源码改动）。临时探针 `ant-mobile/r129_motion_coverage_probe_test.go` 已删，日志 `.audit/r129-mobile-motion-*` 与 `.audit/r129-golden.log`。

### 130.4 仍保留 / 边界

- 本轮仅补测试保护：不声称重新逐像素验证 Collapse/Switch/Segmented/Progress/Rate 的完整 easing/duration（只验证过渡实际启动、100ms 仍中间、最终停稳）；Button 的 150ms 按压已有 Round121 §129 像素测试。FloatingBubble 拖动 opacity、Toast/Popup/Tabs 等其它 MyGo 动画、Dropdown 简化形态、桌面控件不在本轮新增测试范围。
- 无生产源码/API/几何/文案改动；旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 131. Round 123：复核并固化桌面 Button 的 antd 3px 焦点环几何（2026-12-27，goal round 123）

### 131.1 对照与缺口

- antd 6.7.2 `button/style/index.js:63` 对 `&:not(:disabled)` 展开 `genFocusStyle(token)`；`style/index.js:60-66` 的焦点外轮廓为 `outline: lineWidthFocus solid colorPrimaryBorder`、`outlineOffset: 1`，`outline/offset` 的 transition 为 0s。`theme/util/alias.js:74` 的 `lineWidthFocus = lineWidth * 3`（1px 基准 → 3px）；Light 的 `colorPrimaryBorder` 为 `#91caff`。本库 `ant/button.go` 不另写焦点外观，依赖 ButtonBase 默认环；`ant/bridge.go:75-79` 已将 MyGo FocusRing 映射为 `Focus=BorderColor(out,t.Primary)`、`FocusRingWidth=3`、`FocusRingOffset=1`。
- **旧探针**（420×180 Light standard，Column padding24，默认按钮与 `Primary()` 各一）：idle bounds 分别 `{24,24,88,32}`、`{24,56,88,32}`，未聚焦上方 offset -5..-2 全白；Tab 聚焦默认按钮后，顶部中线 y20/21/22=`91caff`，y19 白、y23 白（1px 间隔）、y24 为原边框 `d9d9d9`，左侧中线 x20/21/22 同样；再 Tab 到主色按钮，环仍为 `91caff`（y52-54），不是主色 `1677ff`。与 antd 外轮廓一致，**无生产源码缺口**。

### 131.2 实现（测试）

- 新增 `ant/uiux_button_focus_ring_test.go:19::TestUIUXButtonFocusVisibleRing`：同 420×180 / Column padding24 默认按钮与主色按钮；断言 88×32 bounds、未聚焦外侧无环（offset -5..-2 全白）、Tab 后默认按钮顶部与左侧均外侧 -5 白 + `-4..-2` 3px `#91caff` + `-1` 白间隔；第二次 Tab 后主色按钮顶部同样 3px `#91caff`，外 -5 白。像素采样在直边中点，避开圆角。

### 131.3 验证

- `go test ./ant -run '^TestUIUXButtonFocusVisibleRing$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化；无生产源码改动）。临时探针 `ant/r130_button_focus_probe_test.go` 已删，日志 `.audit/r130-*`。

### 131.4 仍保留 / 边界

- 本轮只固化 Light standard 下默认/主色 Button 的键盘 `:focus-visible` 环像素几何；不重新验证鼠标点击是否无环、disabled 不聚焦、HighContrast（bridge 有意将焦点改为主色/正文色以保证 3:1 可读，非 antd 的 #91caff）、Dark、其它 Button 变体或 API；无生产源码改动。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 132. Round 124：Card Tabs 键盘焦点环改为 antd `genFocusOutline(-3)` 内缩几何（2026-12-27，goal round 124）

### 132.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:6-32` 的 `genCardStyle` 在 `:29` 给卡片页签外层 `.ant-tabs-tab-focus:has(.ant-tabs-tab-btn:focus-visible)` 应用 `genFocusOutline(token, -3)`（`style/index.js:60-66`：3px solid `colorPrimaryBorder`，offset **-3**）；`:30-32` 再关掉内部 tab-btn 的 outline。普通线型页签在 `:595` 使用默认 `genFocusOutline(token)`（offset 1，外扩）。本地 `ant/tabs.go::tabsCardTab` 的 ButtonBase 原先未设 offset，沿用 `bridge.go:78-79` 的主题外扩 `FocusRingOffset=1`，于是卡片页签也画成外环，与 antd 的卡片内缩规则不符；线型 Tabs 本来正确。
- **旧探针**（560×180 Light standard，Column padding24，`Tabs(signal0,[概览,明细])` 与 `Tabs(...,TabsCard())`，Tab 聚焦「概览」）：线型 bounds `{24,24,28,30.478}`，顶部环在 y20-22（外4px），未动；卡片 bounds `{24,24,62,40}`，修复前顶部环 y20-22、左侧 x20-22、底部 y65-67，都是外扩，不是 antd 的内缩。

### 132.2 实现

- `ant/tabs.go:432-437` 仅给 `tabsCardTab` 的 ButtonBase 链追加 `FocusRingOffset(-3)`（`AccessSelected(active)` 之后），注释引用 `tabs/style/index.js:29 genCardStyle` 与普通页签 `:595` 的差异。MyGo `FocusRingOffset` 采用 CSS outline-offset 语义：负值把 3px 环沿页签原圆角向内画；颜色仍由主题 Focus=`BorderColor(Primary)`（Light #91caff）决定。只改卡片页签焦点环位置，不改形状/边框/背景/文字/选中/点击/键盘逻辑/API。

### 132.3 验证

- 新增 `ant/uiux_tabs_focus_ring_test.go:18::TestUIUXTabsFocusRingGeometry`：`:45 line-outside` 验线型 Tab（28×约30.48）环仍在外 top/left offsets -4..-2=`91caff`、-5/-1白；`:71 card-inside` 验 Card Tab（62×40）外部 offsets -4..-1 全白、内沿 top/left offsets0..2 与底部 offsets -3..-1 均 `91caff`、+3 为白。旧实现卡片仍画外环（失败）。
- `go test ./ant -run '^TestUIUXTabsFocusRingGeometry$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r131_tabs_focus_probe_test.go` 已删，日志 `.audit/r131-*`。

### 132.4 仍保留 / 边界

- 本轮只改 Card Tabs（含 `TabsCard`）的键盘焦点环内缩位置；未改普通/换行/竖向 Tabs 的焦点环（线型回归断言确认不误伤），未改颜色目标/尺寸/几何/点击/aria/API。像素断言覆盖 Light standard 的未选中卡片页签；其它尺寸、暗色、HighContrast、disabled/selected 的组合沿用同一 ButtonBase 链/主题，未各写像素测试。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

> **后续更正（Round127 §135）：** 本轮曾把线型 Tabs 的“整枚 ButtonBase 外环”当作正确结论（`line-outside` 子测）；Round127 查 `@rc-component/tabs` TabNode 后确认 antd `:595` 的 `genFocusOutline(token)` 作用在内部 `.ant-tabs-tab-btn` 内容 div（不含外层 tab padding），已改为线型/换行内容区自绘环并把子测更新为 `line-content`。Card Tabs 的 `-3` 内缩规则与结论不变；竖向 Tabs 本轮未改、Round127 亦未改。

## 133. Round 125：可排序 Table 表头分隔线补齐 hover 200ms 淡出（2026-12-27，goal round 125）

### 133.1 对照与缺口

- antd 6.7.2 `table/style/index.js:95-104` 给表头 `th::before` 短竖分隔线声明 `background-color motionDurationMid`（200ms，缺省 CSS 默认 ease）；`table/style/sorter.js:17-21` 的 `th.column-has-sorters:hover::before { background-color: transparent !important }` 让可排序表头 hover 时把这条线变为透明（过渡仍由 ::before 自己的 200ms transition 执行）。本地 `ant/table.go` 的 DrawOver 原先始终用静态 `internal.BorderSecondary(t)` 画 1px 线，只有父表头背景在 300ms 内跑到同色后“看似消失”，线本身没有淡出。
- **旧探针**（760×260 Light standard，Column padding24，可排序列 部门/人数 + 备注；表头「部门」bounds 中 y=51；线在 x=261）：idle 线 `f0f0f0`、底 `fafafa`；hover 首帧线仍 `f0f0f0`（底 `f9f9f9`），16ms 仍 `f0f0f0`（底 `f5f5f5`）；到 96ms 父底 `f0f0f0` 后线与底同色。**暗色 golden** `table-05`（示例「排序变化回调」，点击「姓名」后等 200ms，指针仍悬停）更直接：旧线 `RGB(46,46,46)` 与 hover 底 `RGB(39,39,39)` 不同，线保持可见。

### 133.2 实现

- `ant/table.go:663-693`：可排序表头每格新增 `sortHover = ui.NewSignal(false)`（`:669`），`cell.OnHover` 写入（`:671`）；表头分隔线 `sepColor()` 在可排序格用 `ui.AnimateColorTo`（`:682-688`，200ms `internal.EaseCSS`）在 `sortHover` 为真时目标 `style.Transparent`、否则 `internal.BorderSecondary(t)`；非排序列仍静态色。`cell.DrawOver`（`:690-692`）改画 `sepColor()`，因此线自身随 hover 在 200ms 内淡出/移出淡回；宽度/位置/1.6em 长度/末列不画/排序背景 Arrow 等均不改。

### 133.3 验证

- 新增 `ant/uiux_table_sorter_separator_motion_test.go:21::TestUIUXTableSortableSeparatorHoverFade`：同 760×260 fixture，找线 x=261；idle 线 f0/底 fafafa；hover 首帧线已非 f0 且非邻居底，随后停稳线=底=f0；移出首帧线仍与底同色（旧静态线会留下 f0 差），移出停稳回线 f0/底 fafafa。旧实现会在 hover 首帧 `firstLine == lineRest` 处失败。
- **Golden 审核**：`go test ./samples -run '^TestControlScreenshots$'` 首次只差 `table-05-dark-standard/compact`。用 `GOLDEN_OUT=.audit/r132-golden-new` 渲染并 Pillow 比对：light 两张逐字节相同；dark standard 仅 bbox `(239,46,240,54)` 的 8 像素、compact 仅 bbox `(239,39,240,45)` 的 6 像素，全部 `(46,46,46)→(39,39,39)`，新像素等于相邻 hover 表头底；旧图备份 `.audit/r132-golden-old`，两文件与新候选 SHA256 相等。备份后仅删除这 2 个白名单基线、重跑完整 1556 张截图通过，二次比对通过。
- 其余：`go test ./ant -run '^TestUIUXTableSortableSeparatorHoverFade$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`TestControlScreenshots` PASS（1556，2 张预期暗色表头更新）。临时探针 `ant/r132_table_separator_probe_test.go` 已删，日志 `.audit/r132-*`。

### 133.4 仍保留 / 边界

- 本轮只给可排序 Table 表头的既有短竖分隔线补 hover/移出 200ms CSS ease 颜色淡出；非排序表头、bordered 表头（用 border-inline-end，无这条伪线）、线宽/位置/长度、表头背景 300ms、排序箭头/排序状态、焦点、点击/aria/API 均不改。只像素采样 Light standard 的可排序表头 hover，暗色通过 `table-05` golden 覆盖了最终透明态；未另测其余主题/尺寸中间帧。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 134. Round 126：已排序 Table 表头分隔线在未 hover 时也保持透明（2026-12-27，goal round 126）

### 134.1 对照与缺口

- antd 6.7.2 `table/style/sorter.js:34-39` 的 `.ant-table-thead th.ant-table-column-sort` 把表头底切为 `tableHeaderSortBg`，并同时声明其 `::before { background-color: transparent !important }`；这是与 `:17-21` 的 hover 透明**独立**的条件。Round125 本地 `ant/table.go` 的 `sepAnim` 只在 `sortHover` 时目标 Transparent，排序状态本身未参与：点击排序后把指针移开，线会淡回 `colorBorderSecondary`，与 antd 不符。
- **旧探针**（760×260 Dark standard，Column padding24，可排序列 部门/人数 + 备注；表头 y=51，线 x=261）：idle 线 `2e2e2e` / 底 `1d1d1d`；点击「部门」后已排序且指针仍 hover 时线/底停稳均 `272727`（hover 条件本来透明，正常）；再移开指针、停稳后**底为排序表头色 `303030`，但线回到 `2e2e2e`**（旧实现）；Light 下底与线都量化到 `f0f0f0`，故光看 Light 或原 golden 无法发现。

### 134.2 实现

- `ant/table.go:680-688` 的同一 `AnimateColorTo` 目标条件由 `sortHover.Get()` 扩为 `sortHover.Get() || sortOrder.Get().Column == id`：可排序表头在 hover 或该列正是当前排序激活列时都走向 `style.Transparent`，否则回到 `internal.BorderSecondary(t)`。读取 `sortOrder.Get` 使点击/键盘排序切换会驱动同一 200ms `EaseCSS` 颜色过渡；取消排序后无 hover 时线自动淡回分隔线色。只改该目标条件，不改线宽/位置/长度、排序表头底 300ms、排序箭头、排序循环、焦点/点击/aria/API。

### 134.3 验证

- 新增 `ant/uiux_table_sorted_separator_motion_test.go:19::TestUIUXTableSortedSeparatorStaysTransparent`：Dark standard 同 760×260 fixture，先确认 idle 线 `2e2e2e`/底 `1d1d1d`；`Click("部门")` 进入排序→`MoveTo(4,4)` 移出并等停稳→底须 `303030`、线须等于底 `303030`（旧实现线为 `2e2e2e`，失败）；再点同一表头两次（升序→降序→取消）并移开等停稳→底回 `1d1d1d`、线回 `2e2e2e`。
- `go test ./ant -run '^TestUIUXTableSortedSeparatorStaysTransparent$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r133_table_sorted_separator_probe_test.go` 已删，日志 `.audit/r133-*`。

### 134.4 仍保留 / 边界

- 本轮只补齐 `column-sort` 条件下（不 hover）的分隔线透明持久态与取消排序后的回线色；不再改 hover 淡出本身（Round125 §133 的测试仍覆盖），不改非排序列、bordered 表头、表头/数据格底色、排序算法/箭头/焦点/点击/aria/API。像素仅 Dark standard 未选中已排序表头与取消后终态；未逐帧采样「排序切换本身」的颜色曲线，排序状态由鼠标点击建立（未另测键盘激活排序）。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 135. Round 127：线型/换行 Tabs 焦点环改为围 `.tab-btn` 内容区（2026-12-27，goal round 127）

### 135.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:595` 的 `genFocusOutline(token)` 目标是 `.ant-tabs-tab-btn`；`tabs/style/index.js:526-533` 的 `.ant-tabs-tab` 外层另有上下 `horizontalItemPadding` 12px。`@rc-component/tabs@2.0.0 es/TabNavList/TabNode.js` 证明 `.tab-btn` 是只包 icon/label 的 flex item，外层 tab 的 padding 不在 outline 内。本地 Round124 用 ButtonBase 默认环围了整个 tab 盒子（含顶部 padY），探针 Light standard 560×180：线型 `Tabs([概览,明细])` 的「概览」bounds `{24,24,28,30.478}`，焦点环在顶部 b.Y-4..-2 = y20-22，包围顶部12px padding 并延伸到墨条下方；antd 对应内容区只应是 y32-34（相对 b.Y +8..+10）。
- **旧探针**（同上，Tab 后）：顶部环 y20-22、左侧环 x20-22、底部环 y55-57。**Round124 的 `line-outside` 断言把整盒环视为正确，属误判**；Card Tabs 的 `genFocusOutline(token,-3)`（§132）不受影响。

### 135.2 实现

- `ant/tabs.go:363-370` 的 `tabsLineTab` ButtonBase 链追加 `FocusRing(false)` 关闭整盒自动环；`:394-398` 新增 `DrawOver`：`tab.FocusVisible()` 时用 `p.FocusRing(ui.Rect{X:r.X,Y:r.Y+padY,W:r.W,H:r.H-padY},0)` 画内容区环，沿用主题 3px `colorPrimaryBorder`、offset1。该 builder 同时被普通横向线型与 `TabsWrap` 复用（换行亦受影响）；Card 用独立 `tabsCardTab` 的内缩环，竖向 `tabsVertical` 仍走各自 ButtonBase，未改。

### 135.3 验证

- 更新 `ant/uiux_tabs_focus_ring_test.go:19::TestUIUXTabsFocusRingGeometry`：`:46 line-content` 现在断言顶部旧 `-5..-1` 全白（无 padding 区整盒环）、`+8..+10` 为 `91caff`、`+7/+11` 白；左侧因横向 padding=0 仍 `-4..-2` 为 `91caff`、`-5/-1` 白；`:83 card-inside` 的 62×40 卡片内缩环断言保持通过。新探针读数：顶部新环 y32-34，旧 y20-22 已白；底部 y55-57 保持不变（本地无底部 padding 的紧凑布局）。
- `go test ./ant -run '^TestUIUXTabsFocusRingGeometry$' -count=1 -v` PASS；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r135_tabs_line_content_probe_test.go` 已删，日志 `.audit/r135-*`。

### 135.4 仍保留 / 边界

- 本轮只把横向线型/换行 Tabs（共用 `tabsLineTab`）的键盘焦点环从整枚 ButtonBase 改围内容区；不改 Card Tabs 外层 -3 内缩、竖向 Tabs 的整项环（仍为旧几何，未在本地复刻内容区内环）、Tabs 高度/墨条/文字色/点击/键盘/aria/API。像素断言仅 Light standard 的「概览」未选中/已聚焦页签；其它尺寸/暗色/HighContrast/disabled/选中态未另测；底部环因本地顶部 Padding-only 结构仍在墨条下方，未强行改墨条几何。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

> **后续更正（Round128 §136）：** 本条称“竖向 Tabs 仍为旧整项环”已在下一轮关闭：antd 同一 `:595` 内容 `.tab-btn` 规则也适用于竖向页签，Round128 已将竖向 ButtonBase 的整列宽环改为围居中 `tabsLabel.Bounds()` 的内容区环并新增 `vertical-content` 像素子测。

## 136. Round 128：竖向 Tabs 焦点环由整列收窄到居中 label 内容（2026-12-27，goal round 128）

### 136.1 对照与缺口

- antd 6.7.2 `tabs/style/index.js:595` 的 `genFocusOutline(token)`（`.ant-tabs-tab-focus .ant-tabs-tab-btn:focus-visible`）同样作用于竖向 Tabs；rc-tabs `TabNode.js` 的 `.tab-btn` 只包 icon/label。**旧探针**（420×220 Light standard，Column padding24，`Tabs(..., TabsVertical())`，Tab 聚焦「概览」）：本地 ButtonBase bounds `{24,24,371,34.478}`（整列全宽），默认环在整个外沿——顶部 y20-22、左 x20-22、右 x396-398、底 y59-61（探针旧记录）；而 `tt.Find("概览")` label bounds `{195.5,32,28,18.478}`，antd 的环应只围这块文字内容。旧 Auto 环横跨 371px，明显过宽且碰到竖向右侧指示条附近，属真实视觉偏差。

### 136.2 实现

- `ant/tabs.go:522-528` 的竖向 `tab` ButtonBase 链追加 `FocusRing(false)` 关闭整列自动环；`tabsLabel` 改为返回其 `ui.Row`（仍是私有 helper），`:530-532` 在子构建中保存 `label = tabsLabel(it,font)`；`:547-556` 对每个竖向 tab 挂 `DrawOver`：`tab.FocusVisible()` 时取已布局的 `lr := label.Bounds()`（Size().Get 在 Draw 内取不到有效值时改用 Bounds），`p.FocusRing(lr,0)` 用同一主题 offset1 / 3px `colorPrimaryBorder` 环围内容区。Card/横向线型未动；不改竖向列宽/几何/墨条/文字/点击/键盘/aria/API。

### 136.3 验证

- 更新 `ant/uiux_tabs_focus_ring_test.go:20::TestUIUXTabsFocusRingGeometry` 新增 `:118 vertical-content`（沿用 560×180/Column24 helper，`TabsVertical()`）：竖向 tab bounds 仍全列宽 `>300`/高约34.48，label 宽28/高约18.48；在 label 四向外侧 5px 窄带各恰有3个 `91caff` 像素（顶部实际 y28-30、左侧 x192-194、右侧 x225-227、底部 y51-53）；旧整列边缘左/右/顶不再有 `91caff` 环。探针实测新环相对 label 外扩 1px gap 的3px环，修复后通过。
- `go test ./ant -run '^TestUIUXTabsFocusRingGeometry$' -count=1 -v` PASS（3 子测：line-content/card-inside/vertical-content）；`go test ./ant -count=1` PASS；`go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden 无变化）。临时探针 `ant/r136_tabs_vertical_focus_probe_test.go` 已删，日志 `.audit/r136-*`。

### 136.4 仍保留 / 边界

- 本轮只收窄竖向 Tabs 的键盘焦点环到居中 label 内容区；不改竖向列宽/布局（本地仍全列宽大于 antd 的内容列）、Card Tabs 外层 -3 环、横向线型/换行内容环、Tabs 高度/墨条/文字色/点击/键盘导航/aria/API。像素仅 Light standard 的已聚焦选中「概览」；其它尺寸/暗色/HighContrast/未选中/禁用未另测；tabsLabel 返回值是私有实现细节，无导出 API 变化。
- 旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变；整体 goal 保持 active。

## 137. Round 129：Tree 状态底色收窄到标题胶囊，键盘焦点环改围 active 节点内容（2026-12-27，goal round 129）

### 137.1 对照与缺口

- antd 6.7.2 `tree/style/index.js:79-85` 的 `.ant-tree-list:focus-visible` 先 `outline:none`，只对 `.ant-tree-treenode-active .ant-tree-node-content-wrapper` 用 `genFocusOutline(token)`（默认 3px solid `colorPrimaryBorder` #91caff、offset 1）。`@rc-component/tree@1.5.3 es/Tree.js:824-844` 的 onFocus 把 `activeKey` 设为“可见的已选行，否则第一可见行”，方向键移动时随之更新。内容 `.ant-tree-node-content-wrapper` 是标题胶囊（`:285-301`：minHeight 24、paddingInline 8、圆角6，hover/selected 背景也只在这块上；`:170-172` active 另给 `controlItemBgHover`），**不含缩进和独立 24px switcher**。
- **旧焦点探针**（440×260 Light standard，Column padding24 width380，`TreeDefaultExpand` + 两子一兄弟）：Tree 可访问 bounds `{24,24,332,112}`；Tab 聚焦后本地 List 自动把 3px 环画到**整棵树**外沿，`91caff` 包围盒 `x20..359 / y20..139`（2724 像素）。这与 antd 仅围 active 胶囊不符，视觉上像整块列表被圈住。
- **旧状态底色**：本地 `ui.TreeBase(...).Select(listSel)` 由 MyGo List 的 chosen 样式给整行涂色——聚焦时 `Accent`（#1677ff），失焦时 `SurfacePressed`（Light #f0f0f0 / Dark #303030）；旧探针两次 ↓ 选中子行后截图中整行 332px 变亮蓝，只有胶囊内被本地 `SelectionBg` 覆成 #e6f4ff。外层 row 的 `s.Hover(t.SurfaceHover)` 也把 hover 涂到整行。antd 的 hover、selected、active 三种底色均只落在标题胶囊（hover/active `controlItemBgHover`，selected `nodeSelectedBg=colorPrimaryBg`）。静态 golden `extra-25`（`TreeDefaultDemo` 初始 `TreeSelected("fe")`）旧图正因此把整行涂成 #f0f0f0（Dark #303030），胶囊仍是 #e6f4ff。

### 137.2 实现

- `ant/tree.go:225-259`：记录每个可见行的 `titleWrap` 到 `titleWraps`，`keyVisible` 用 `expanded.Has(nk)` 递归判断 selected 是否当前可见；`activeTreeKey` 优先 `listSel.Get()`（可见 selected），否则复用 rc-tree onFocus 的“第一可见行”即首 root 的 key。`expanded.Has`/`listSel.Get` 保持按 key 的响应式订阅。`@rc-tree` 的首行 active 语义因此在未选时也能显示。
- `ant/tree.go:263,266-278,342-367`：每行新增 `hovered` 信号，移除外层 row 的整行 `s.Hover`；`titleWrap` 的 `s.Background(func() s.Color)` 按优先级返回：`selected.Get()==k → SelectionBg(t)`；否则 `host.Element.FocusVisible() && activeTreeKey()==k → t.SurfaceHover`；否则 `hovered.Get() → t.SurfaceHover`；否则透明。`titleWrap.OnHover` 更新 `hovered`；仍用原有 `treeNodeColorMotion`（200ms EaseCSS `Colors:true`）对胶囊作颜色过渡。选中仍优先于 hover/active。
- `ant/tree.go:379`：`host.SelectionColor(s.Transparent)` 关闭 MyGo List 对 selected 整行的 Accent/SurfacePressed 填充（该调用返回底层 List 类型，故独立调用），文字仍由本地 `s.TextColor(t.Text)` 明确控制；胶囊自己的 `SelectionBg` 负责 #e6f4ff。
- `ant/tree.go:380-393`：`host.Element.FocusRing(false).DrawOver(...)` 关闭整树默认自动环；仅 `FocusVisible()` 时取 `titleWraps[activeTreeKey()].Bounds()`（已布局的标题胶囊；不用 Draw 内可能为 0 的 Size），调用 `p.FocusRing(b, t.Radius)` 画同一主题 3px `#91caff`、offset1、圆角6 的环。`TreeSelect` 在 `ant/treeselect.go:176` 复用 `Tree`，弹层树同样继承该修复；无导出 API 变化。

### 137.3 验证

- 新增 `ant/uiux_tree_focus_ring_test.go:55::TestUIUXTreeFocusRingOnActiveCapsule`（440×260 Light，根胶囊 `{52,26,72,24}`、缩进子胶囊 `{76,54,58,24}`）：`:132 tab-first-then-arrow` 验 Tab 后 Tree 角色 Focused、树 bounds `{24,24,332,112}`，根胶囊四边各3px `#91caff`（顶部 y22-24、左 x48-50、右 x125-127、底 y51-53）、间隔/环外白、胶囊内 active `#f5f5f5`、整行其他位置白，旧整树环位置 12 点均不再出现；第一次 ↓ 根行 Selected 且胶囊变 `#e6f4ff`、环保留、胶囊外白；第二次 ↓ 仅前端组 Selected，环移到子胶囊（`x72..137 / y50..81`），根旧环/旧胶囊位置全白、子胶囊内 `#e6f4ff`、胶囊外白。`:192 visible-selected-child` 验初始已选可见 fe 时 Tab 直接 active 子胶囊并是选中底；`:210 hidden-selected-falls-back` 验 fe 被折叠隐藏时 active 回退首 root、灰底只染 root 胶囊。3 子测全 PASS。
- 更新 `ant/uiux_tree_motion_test.go:34::TestUIUXTreeHighlightColorTransitions`：旧测试在行最右端采样整行 hover；现改为在胶囊内 `rowPt` MoveTo，仍验 hover 首帧已离开白、中间色、200ms 稳定到 #f5f5f5，并新增 `:83 farPt`（行右侧胶囊外）终态必须白。该测试与 `TestUIUXTreeSwitcherHoverColorTransition`/`TestUIUXTreeSwitcherArrowRotation`/新焦点测试定向全 PASS。
- **golden**：完整 golden 初跑只报 `extra-25-{light,dark}-{standard,compact}.png` 4 张不同（1552 张无变化）。隔离重渲染并逐像素对比：旧图外胶囊整行 #f0f0f0→新白（Light）/#303030→#141414（Dark），胶囊 e6f4ff 不变；标准 11208 diff px（bbox x16..463/y44..71）、紧凑 8690 diff px（bbox x12..467/y33..53），其余为零散抗锯齿像素。旧图备份 `.audit/r137-golden-old`、候选 `.audit/r137-golden-new`，仅删除白名单 4 张后重跑完整 `go test ./samples -run '^TestControlScreenshots$' -count=1` PASS（1556 golden）。探针 `ant/r137_tree_focus_probe_test.go` 已删，日志 `.audit/r137-*`。

### 137.4 仍保留 / 边界

- 本轮只改 Tree 节点的状态底色归属与键盘焦点区域（+ 关闭 MyGo 默认 selected 整行填充）；不改行高/缩进/switcher 尺寸、开关分支/选中的事件语义、MyGo TreeBase 既有键盘语义（例如第一次 ↓ 在本地是选中首行，rc-tree 聚焦后的第一下 ↓ 移动 active 到下一行）及 aria/API。active 灰底仅在 `FocusVisible` 时由本控件自绘；指针悬停走 hover 信号，已覆盖相同灰底。未单独为 Dark/Compact/HighContrast 的焦点环另写像素测试，其底色/文字走主题令牌；Dark/Compact 选中态 goldens 已更新审核。旧 backlog（Notification 600ms/200ms 容器高度、Menu 几何、ghost 退场内容子树、ReduceMotion 等）不变，整体 goal 保持 active。
