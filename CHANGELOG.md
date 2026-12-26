# 更新日志

本文件记录 mygo-antdesign 的版本变更。格式参考 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.1.0/)，版本号遵循 [语义化版本](https://semver.org/lang/zh-CN/)。**当前版本以 [Releases](https://github.com/lishuangquan1987/mygo-antdesign/releases) 为准**，本文件不手写"当前版本号"，避免与 README / `mygo.json` 漂移。

## [Unreleased]

### Round 129：Tree 状态底色收窄到标题胶囊，键盘焦点环改围 active 节点内容（2026-12-27，goal round 129）

- **焦点环几何**：antd `tree/style/index.js:79-85` 只给 `.ant-tree-treenode-active .ant-tree-node-content-wrapper` 画 `genFocusOutline`（3px #91caff，offset1）；rc-tree 1.5.3 `Tree.js:824-844` activeKey 为可见 selected 否则第一可见行。旧探针 440×260 Light Tree bounds `{24,24,332,112}`，Tab 后整树自动环 bbox x20..359/y20..139；现 `ant/tree.go:225-259,380-393` 关闭 List 整盒环并用 active 标题胶囊 Bounds 自绘，根胶囊 `{52,26,72,24}` 环 bbox x48..127/y22..53，子胶囊 `{76,54,58,24}` 随 ↓ 更新。
- **状态底色**：`ant/tree.go:263,342-367,379` 把 hover 从整行移到胶囊（原 200ms Colors 过渡保留），加 active `t.SurfaceHover` 胶囊底；`SelectionColor(s.Transparent)` 关闭 MyGo List 给选中整行的 Accent（聚焦 #1677ff）/SurfacePressed（失焦 #f0f0f0/#303030），只留本地选中胶囊 SelectionBg #e6f4ff。`TreeSelect` 复用 Tree 自动继承；无导出 API 变化。
- **测试/golden**：新增 `ant/uiux_tree_focus_ring_test.go:55::TestUIUXTreeFocusRingOnActiveCapsule`（3 子测：Tab+↓↓、初始可见选中、隐藏 selected 回退首行）PASS；更新 `ant/uiux_tree_motion_test.go:34::TestUIUXTreeHighlightColorTransitions` 采样胶囊并断言行外白。4 张 `extra-25` golden 因旧整行灰底移除而合理变化（Light #f0f0f0→白、Dark #303030→#141414；标准11208/紧凑8690 diff px），旧图 `.audit/r137-golden-old` 备份、候选 `.audit/r137-golden-new`，白名单更新后1556 golden PASS。探针删、日志 `.audit/r137-*`、docs20 §137。
- **边界**：仅 Tree 节点状态视觉与焦点区域；不改行高/缩进/展开/选择键语义/aria/API；active 灰底仅 FocusVisible 自绘，hover 走信号；Dark/Compact 的焦点环未另写独立像素测；旧 backlog 不变，整体 goal active。

### Round 128：竖向 Tabs 焦点环由整列收窄到居中 label 内容（2026-12-27，goal round 128）

- **焦点对齐**：antd `tabs/style/index.js:595` 同一 `.tab-btn:focus-visible` 规则也覆盖竖向 Tabs（rc-tabs TabNode `.tab-btn` 只包 icon/label）。旧探针 420×220 Light，Column padding24，TabsVertical：ButtonBase bounds `{24,24,371,34.478}`，默认环围整列（顶20-22/左20-22/右396-398）；label bounds `{195.5,32,28,18.478}` 才是 antd 目标。现 `ant/tabs.go:522-528` 竖向 tab 加 `FocusRing(false)`，`tabsLabel` 返回 Row 存到 `label`，`:547-556` DrawOver 在 FocusVisible 用已布局 `label.Bounds()` 调 `p.FocusRing(lr,0)`，同 offset1/3px 主题环；Card/横向不改。
- **测试/证据**：`ant/uiux_tabs_focus_ring_test.go:20::TestUIUXTabsFocusRingGeometry` 新增 `:118 vertical-content`：label四向5px窄带各恰3个 `91caff`（top28-30，left192-194，right225-227，bottom51-53），整列旧环边缘无ring。3子测PASS、full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r136-*`，docs20 §136（§135追加更正注记）。
- **边界**：只收窄竖向Tabs键盘焦点环到label；不改列宽布局/墨条/文字色/点击/键盘/aria/API、Card/横向；其它尺寸/主题/态未另测；旧 backlog 不变，整体 goal active。

### Round 127：线型/换行 Tabs 焦点环改为围 `.tab-btn` 内容区（2026-12-27，goal round 127）

- **焦点几何修正**：antd `tabs/style/index.js:595` genFocusOutline 作用于 `.ant-tabs-tab-btn`；rc-tabs 2.0.0 TabNode 证明其只包 icon/label，不含外层 tab 上下12px horizontalItemPadding。Round124 把本地整枚 ButtonBase（含顶部 padY）外环当正确（`line-outside`）属误判；旧探针 560×180 Light「概览」bounds `{24,24,28,30.478}`，旧环顶部 y20-22；antd 对应内容区应 y32-34。现 `ant/tabs.go:363-370` 加 `FocusRing(false)`，`:394-398` DrawOver 在 FocusVisible 时用 `p.FocusRing(rect扣padY,0)` 画内容区环（3px #91caff, offset1）；Card 的 -3 内缩、竖向 Tabs 不改。
- **测试/证据**：更新 `ant/uiux_tabs_focus_ring_test.go:19::TestUIUXTabsFocusRingGeometry`：`:46 line-content` 旧顶 -5..-1 白、+8..+10 #91caff、+7/+11白，左侧 -4..-2 #91caff/-5,-1白；`:83 card-inside` 保持。底部环因本地无底部padding仍 y55-57。formal/full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r135-*`，docs20 §135 + §124更正注记。
- **边界**：仅修横向线型/换行 Tabs 内容区环；不改竖向 Tabs 的整项环、Card/尺寸/墨条/文本/点击/键盘/aria/API；其它主题尺寸态未另测；旧 backlog 不变，整体 goal active。

### Round 126：已排序 Table 表头分隔线在未 hover 时也保持透明（2026-12-27，goal round 126）

- **缺口/修复**：antd `table/style/sorter.js:34-39` `th.column-sort` 把表头底切 `tableHeaderSortBg` 且其 `::before { transparent !important }`，与 `:17-21` hover 独立。Round125 本地只在 sortHover 时 Transparent，排序后移开指针线回 BorderSecondary。Dark 旧探针（760×260 padding24，表头y51 线x261）：已排序无 hover 底303030但线2e2e2e（Light 均量化 f0 看不出）。现 `ant/table.go:680-688` 同一 AnimateColorTo 目标扩为 `sortHover.Get() || sortOrder.Get().Column == id`，仍200ms EaseCSS；取消排序自动淡回，其它不动。
- **测试/证据**：新增 `ant/uiux_table_sorted_separator_motion_test.go:19::TestUIUXTableSortedSeparatorStaysTransparent`：Dark idle线2e2e2e/底1d1d1d→Click部门→移开停稳底=线303030（旧失败）→再点两次取消+移开停稳底1d1d1d/线2e2e2e。formal/full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r133-*`。
- **边界**：只补 column-sort 非hover持久透明与取消回色，不改hover淡出/非排序/bordered/底色几何/排序/焦点/aria/API；未逐帧采样排序切换曲线或键盘排序；旧 backlog 不变，整体 goal active。

### Round 125：可排序 Table 表头分隔线补齐 hover 200ms 淡出（2026-12-27，goal round 125）

- **缺口/修复**：antd `table/style/index.js:95-104` th::before `background-color motionDurationMid` 200ms（默认 ease），`sorter.js:17-21` 可排序表头 hover 时 `::before` 目标 `transparent !important`；本地 DrawOver 旧静态画 `internal.BorderSecondary(t)`，父背景 300ms 到同色只造成“假消失”（暗色旧线 46,46,46 vs hover 底 39,39,39）。现 `ant/table.go:663-693` 的 sortable cell 增加 `sortHover`（NewSignal/OnHover），`AnimateColorTo` 200ms EaseCSS 在 hover 目标 Transparent/否则 BorderSecondary，DrawOver 用动画色；非排序格保持静态。
- **测试/证据**：新增 `ant/uiux_table_sorter_separator_motion_test.go:21::TestUIUXTableSortableSeparatorHoverFade`：hover 首帧线已离开 f0（且不等于底）、停稳线=底=f0、移出首帧线与底同色、移出停稳回 f0/fafafa；旧实现失败。Golden 审核：light 不变；仅暗色 `table-05` 2 张变化，Pillow 确认 standard 8px/compact6px `46,46,46→39,39,39` 等于 hover 底，备份 `.audit/r132-golden-old` 后白名单重生成并通过 1556 全量。探针删，日志 `.audit/r132-*`。
- **边界**：只补 sortable 表头既有分隔线 hover/移出 200ms 颜色；非排序、bordered、几何/位置、背景300、排序/焦点/点击/aria/API不改；暗色覆盖终态、未另测其它主题/尺寸中间帧；旧 backlog 不变，整体 goal active。

### Round 124：Card Tabs 键盘焦点环改为 antd genFocusOutline(-3) 内缩几何（2026-12-27，goal round 124）

- **焦点对齐**：antd 6.7.2 `tabs/style/index.js:6-32 genCardStyle` 的 `:29` 对卡片页签外层用 `genFocusOutline(token,-3)`（3px colorPrimaryBorder，offset -3），`:30-32` 关掉内层 btn outline；普通线型页签 `:595` 用默认 offset1 外扩。本地 `tabsCardTab` 原依赖主题 `FocusRingOffset=1`，旧探针 560×180 Light padding24：卡片「概览」62×40，Tab 后外环 y20-22/x20-22/底65-67，与卡片内缩不符。现 `ant/tabs.go:432-437` 仅给 card ButtonBase 链加 `FocusRingOffset(-3)`。
- **测试/证据**：新增 `ant/uiux_tabs_focus_ring_test.go:18::TestUIUXTabsFocusRingGeometry`：`:45 line-outside` 线型仍外环；`:71 card-inside` 卡片外侧 -4..-1 全白、top/left内沿0..2及底部-3..-1 为 #91caff、+3白。旧卡片实现失败。formal PASS、full ant PASS、1556 golden PASS无变化；探针删，日志 `.audit/r131-*`。
- **边界**：只改 Card Tabs 焦点环内缩，不改普通/换行/竖向 Tabs、颜色目标/尺寸/点击/aria/API；Light standard 未选中卡像素断言，其它尺寸/暗色/HighContrast/disabled/selected 未各测；旧 backlog 不变，整体 goal active。

### Round 123：复核并固化桌面 Button 的 antd 3px 焦点环几何（2026-12-27，goal round 123）

- **复核/结论**：antd 6.7.2 `button/style/index.js:63` genFocusStyle → `style/index.js:60-66` outline 3px solid colorPrimaryBorder（Light #91caff）、offset1、transition 0s；`alias.js:74` lineWidthFocus=3。本地 Button 依赖 ButtonBase 默认环，`bridge.go:75-79` 已映射 Focus=BorderColor(primary)、宽3、offset1。旧探针（420×180 Light，padding24，default+primary）Tab 后环 y20-22/左侧x20-22=`91caff`，外/内间隔均1px白，主色按钮环也为91caff；与 antd 一致，无生产源码缺口。
- **测试**：新增 `ant/uiux_button_focus_ring_test.go:19::TestUIUXButtonFocusVisibleRing`：默认/idle无环、Tab 后顶部+左侧3px #91caff +1px间隔、再Tab主色按钮同样3px colorPrimaryBorder；bounds88×32。
- **证据/边界**：formal PASS、full ant PASS、1556 golden PASS 无变化（无生产源码改动）；探针删，日志 `.audit/r130-*`。只固化 Light standard 默认/主色键盘焦点环，不覆盖 disabled/HighContrast/Dark/其它变体；旧 backlog 不变，整体 goal active。

### Round 122：复核 ant-mobile 状态过渡并固化真实激活回归测试（2026-12-27，goal round 122）

- **复核/结论**：Round121 的 Button 假覆盖提醒“有 Animate 不等于实际属性被补间”。逐项重读 ant-mobile 5.43 CSS 与本地变化属性：Collapse 箭头 Pose、Switch 轨道 Colors/内层把手 Pose/文字偏移、Segmented item Colors/thumb x,width、ProgressBar width/ProgressCircle dashoffset、Rate 星色均有同值 motion 且真实驱动；FloatingBubble opacity 由 NewAnimated 覆盖，Dropdown 简化形态无独立箭头。临时探针五项 Set 后 `anim/frame=true`，停稳 false，无第二个源码缺口；本轮不猜改生产源码，转为正式回归测试。
- **测试**：新增 `ant-mobile/uiux_motion_activation_test.go:16::runMobileMotionActivation` / `:52::TestUIUXMobileStateMotionActivation` 五个子测（`:53 Collapse`、`:66 Switch`、`:74 Segmented`、`:84 Progress`、`:99 Rate`）：初态→Set 后必须请求帧且 Animating→100ms 整图已变仍过渡→最终停帧且终态图不同。
- **证据/边界**：formal 5/5 PASS、full ant-mobile PASS、1556 golden PASS 无变化（无生产源码改动）；探针删，日志 `.audit/r129-*`。本轮只测激活/中间图/停稳，不固定这五项的完整 easing/时长像素曲线；旧 backlog 不变，整体 goal active。

### Round 121：ant-mobile Button 按压叠层补齐 150ms CSS ease Colors 过渡（2026-12-27，goal round 121）

- **动效对齐**：antd-mobile 5.43.0 `button.css:23` `.adm-button { transition: opacity ease 0.15s }`，`:40-45` 的 `::before` 从 `opacity:0` 到 `:active opacity:.08`。本地用 Pressed Background 模拟按压层（实底 darken 8% / 透明底黑 8%），但原 `ui.Animate` 只有 `Opacity:true`、没有 `Colors:true`，按下硬切。旧探针 390×160 Light，Column padding16：min bounds `{16,16,60,39.8}`、采样 `(22,35)` 初始 `1677ff`→Press 立即 `146deb` 无帧；CancelPress 立即回 `1677ff` 无帧。现 `ant-mobile/button.go:171-174` 同一 150ms CSS ease Transition 补 `Colors:true`。
- **测试/证据**：新增 `ant-mobile/uiux_button_press_motion_test.go:18::TestUIUXButtonPressColorTransitionCSSEase`：主色「确定」初始 1677ff 无帧→Press 中间帧→停稳 146deb；CancelPress 中间→停稳回 1677ff。全 `ant-mobile` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r128-mobile-button-*`。
- **边界**：只补移动端 Button 既有按压叠层 Colors（透明/描边共用路径未另测）；不改目标色/几何/文字/回调/disabled/loading、桌面 Button、其它 mobile 控件/API；旧 backlog 不变，整体 goal active。

### Round 120：EditableText 展示态悬停底色补齐 Typography operationUnit 的 300ms Colors 过渡（2026-12-27，goal round 120）

- **动效对齐**：antd 6.7.2 `typography/style/index.js:51-63` 把 edit 操作归入 `operationUnit(token)`；`es/style/index.js:145-169` 声明 `transition: all motionDurationSlow`（300ms，缺省 CSS 默认 ease）。本地 `ant/native.go::EditableText` 把展示态文字 + 常驻铅笔做成整行 ButtonBase（既有可发现性适配），启用态 hover 背景 `FillTertiary` 原先无 Animate、立即硬切。旧探针（420×180 Light，padding24）：RoleButton bounds `{24,24,372,22.478}`、采样 `(210,26)`，初始 `ffffff`→MoveTo 立即 `f5f5f5` 且无帧/动画。现 `ant/native.go:305-313` 启用态追加 `ui.Animate(typographyActionMotion, Colors:true)`（`typography.go:297` 300ms EaseCSS，和 ant.Link 共用）。
- **测试/证据**：新增 `ant/uiux_editable_motion_test.go:22::TestUIUXEditableTextHoverColorTransition`：初始白→hover 启动帧→96ms 中间色仍 Animating→约 200ms 仍 Animating→300ms 停帧 `f5f5f5`；移出 300ms 中间色停帧回白。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r128-*`。
- **边界**：只补启用态展示按钮既有 hover 背景的 300ms Colors；不改编辑态/焦点环/单击键盘编辑/Disabled/文字铅笔静态色/几何/aria/API；旧 backlog 不变，整体 goal active。

### Round 119：TimeInput 时钟后缀按钮补齐 200ms CSS ease 的悬停底色过渡（2026-12-26，goal round 119）

- **动效对齐**：antd 6.7.2 `date-picker/style/index.js:156-171` picker suffix `transition: opacity/color motionDurationMid`（200ms CSS ease）；本地 TimeInput 显式可点时钟 ButtonBase（28×28，hover FillSecondary）是既有交互适配但无 Animate。旧探针（420×180 Light，padding24）：RoleButton bounds `{216,26,28,28}`、采样 `(230,28)`，初始 `ffffff`→MoveTo 立即 `f0f0f0` 且无帧/动画。现 `ant/picker.go:84-85` 时钟 ButtonBase 详情追加 `ui.Animate(pickerCellColorMotion, Colors:true)`（`:18` 200ms EaseCSS；复用于时间 cell 与 suffix）。
- **测试/证据**：新增 `ant/uiux_timeinput_clock_motion_test.go:20::TestUIUXTimeInputClockHoverColorTransition`：初始白→首帧 fefefe→96ms f1f1f1→200ms停帧 f0f0f0；移出200ms回白。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r127-*`。另复核 antd-mobile 5.43 CSS 全部 transition 组件与本地 Animate 对应，无新移动端缺口改动。
- **边界**：只补时钟按钮既有 hover 底色200ms；不改 28×28命中/Attach/Icon色/点击/面板/Disabled+ReadOnly步骤/aria/API、不迁 suffix pointerEvents none/clear 互斥显隐；旧 backlog 不变，整体 goal active。

### Round 118：ant.Link 补齐 Typography.Link / operationUnit 的 300ms 颜色过渡（2026-12-26，goal round 118）

- **动效对齐**：antd 6.7.2 `typography/style/mixins.js:40-66 getLinkStyles` 对 Link 展开 `operationUnit(token)`，后者在 `typography/style/index.js:145-165` 声明 `transition: all motionDurationSlow`（300ms CSS 默认 ease）及 hover colorLinkHover / active colorLinkActive。本地 Typography 复制按钮 Round70 §78 已有 `typographyActionMotion` 300ms，但 `native.go::Link`（Typography.Link）有 Hover/Pressed 色目标却无 Animate。旧探针（420×120 Light，Column padding24）：RoleLink bounds `{24,24,372,22.001}`，初始最深文字 RGB 和396→MoveTo 立即537且无帧。现 `ant/native.go:34-40` Link attrs 加 `ui.Animate(typographyActionMotion, Colors:true)`（`typography.go:297` 300ms EaseCSS）。
- **测试/证据**：新增 `ant/uiux_link_color_motion_test.go:21::TestUIUXLinkHoverColorTransitionCSSEase`：初始396→首帧401→96ms 498→约200ms仍 Animating→300ms停帧537（525–550）；移出300ms回程经中间色回396。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r126-*`。
- **边界**：只补 ant.Link 既有 hover/pressed 文字色 Colors300ms（hover/移出有像素回归，pressed共用 Transition 未另测）；不改目标色/下划线/焦点/键盘/URL/Disabled/API、原生 ui.Link、Breadcrumb/Anchor 或 Typography 复制按钮既有路径；旧 backlog 不变，整体 goal active。

### Round 117：竖向 Tabs 页签本体补齐共享 `tab-btn` 的 300ms CSS ease Colors 过渡（2026-12-26，goal round 117）

- **动效对齐**：antd 6.7.2 `tabs/style/index.js:544-546` 的 `.ant-tabs-tab-btn transition:all motionDurationSlow`（300ms CSS 默认 ease）是横向/竖向共享基础，vertical 只覆写 padding 等布局；本地独立 `tabsVertical` 只给右侧指示条挂 Animate，页签本体 hover/selected/pressed 文字与浅底硬切。旧探针（420×180 Light，两个竖向页签，明细 bounds `{24,74.47754,371,34.47754}`，采样右下内8px/最深文字）：初始 `ffffff`/RGB和93→MoveTo 立即 `f5f5f5`/468且无帧。现 `ant/tabs.go:486` 的 tabsVertical attrs 加 `ui.Animate(tabsLineColorMotion, Colors:true)`（`:18` 300ms EaseCSS）。
- **测试/证据**：新增 `ant/uiux_tabs_vertical_motion_test.go:20::TestUIUXTabsVerticalHoverColorCSSEase`：MoveTo 启动→96ms 底`f8f8f8`/文字364→约200ms仍 Animating→300ms 停帧底`f5f5f5`/文字约468；移出300ms回白/正文约93。全 `ant` PASS、1556 golden PASS无变化；探针删，日志 `.audit/r125-*`。
- **边界**：只补竖向页签本体 Colors300ms；不改横向/卡片/换行、指示条交叉淡出/antd几何ink、几何/键盘/aria/API；本地悬停浅底目标沿用既有，仅加过渡；旧 backlog 不变，整体 goal active。

### Round 116：Transfer 中间移动按钮补齐 antd Button 的 200ms 颜色过渡（2026-12-26，goal round 116）

- **动效对齐**：antd 6.7.2 `transfer/style/index.js:267-277` 的 actions 使用 antd Button（small primary 24×24）；`button/style/index.js:34` 对 color/background/border/box-shadow/opacity 声明 `motionDurationMid motionEaseInOut`（200ms EaseAntdInOut）。本地 `ant/transfer.go` 自绘 ButtonBase 具备相同 hover/pressed 色目标但无 `ui.Animate`：旧探针（560×340 Light，勾选候选A并移走指针等行300ms settle）active 按钮 `{188,74,24,24}` hover 从 `1677ff` 立即硬切 `4096ff` 且无帧。现 `:397` 的共享 arrow Style 加 `ui.Animate(internal.MotionMid(), Colors:true)`（`:392-397`），左右移动共用。
- **测试/证据**：新增 `ant/uiux_transfer_action_motion_test.go:21::TestUIUXTransferActionHoverColorTransition`：初始 active `1677ff`→MoveTo 后启动、首帧未到终态→96ms `3890ff`→200ms停帧`4096ff`；移出200ms回程精确`1677ff`。现有 Transfer 行 300ms 测试也通过；全 `ant` PASS、1556 golden PASS 无变化；探针删，日志 `.audit/r124-*`。
- **边界**：只补左右移动 ButtonBase 的 Colors200ms EaseAntdInOut；不改尺寸/箭头/禁用判定/移动/选择/回调/API 或 Button 其它属性；hover 有像素回归、pressed 共用同 Transition 未另测；其它 Transfer/旧 backlog 不变，整体 goal active。

### Round 115：Table 内嵌 pager 的页码/箭头按钮补齐 hover 200ms Colors 过渡（2026-12-26，goal round 115）

- **动效对齐**：antd 6.7.2 `pagination/style/index.js:431-434` 非当前页 hover `transition: all motionDurationMid`（200ms CSS ease）+ `colorBgTextHover`，Table 复用该 Pagination；本地独立 Pagination 已有 200ms，但 `ant/table.go::tablePager` 的页码与箭头按钮没有 `ui.Animate`。旧探针（640×520 Light，TablePageSize2）：页码2/下一页按钮32×32，初始白 `ffffff`→hover 立即 `f0f0f0` 且无帧/动画。现 `ant/table.go:48` 新增 `tablePagerColorMotion`（200ms EaseCSS），`:1122` 的 item 与 `:1142` 的 itemIcon 各加 `Colors:true` 过渡；保留原 hover/pressed/current 色与点击/页数/API。
- **测试/证据**：新增 `ant/uiux_table_pager_motion_test.go:19::TestUIUXTablePagerHoverColorCSSEase`：页码2 白→首帧 fefefe→96ms f1f1f1→200ms 停帧 f0f0f0，下一页箭头路径同验，移出200ms 回白。全 `ant` PASS、1556 golden PASS 无变化；探针删，日志 `.audit/r123-*`。
- **边界**：只补 Table 内嵌 pager 页码/箭头的 hover/pressed/current-hover Colors200ms；不改独立 Pagination、ellipsis、几何/点击/disabled/aria/API；当前页切换由 Dynamic 重建、不变成跨项补间；当前页 hover 也走 200ms（沿用本地 Pagination 口径）；旧 backlog 不变，整体 goal active。

### Round 114：Table 展开图标补齐 operationUnit `all 300ms` 的悬停底色过渡（2026-12-26，goal round 114）

- **动效对齐**：antd 6.7.2 `table/style/expand.js:48` 的 row-expand-icon 复用 `operationUnit(token)`（`style/index.js:145-165`）的 `transition: all motionDurationSlow`（300ms CSS 默认 ease）；本地展开按钮的既有 `Hover(Background(FillSecondary))` 无 `ui.Animate`。旧探针（600×320 Light，TableExpandable，按钮32×32，采样左上内4px）：行 hover settle `fafafa` 后移入按钮立即 `f0f0f0` 且 `FrameRequested/Animating=false`。现 `ant/table.go:41` 新增 `tableExpandIconColorMotion`（300ms EaseCSS），`:497` 展开按钮追加 `Colors:true` 过渡；不改按钮几何/箭头/焦点/点击/API 或箭头 `tableExpandArrowMotion`。
- **测试/证据**：`ant/uiux_table_expand_arrow_motion_test.go:158::TestUIUXTableExpandIconHoverColorTransition`：行 hover settle 后移入按钮 `f9f9f9`→96ms `f3f3f3`→约200ms仍 Animating→300ms 停帧 `f0f0f0`；移出按钮但留行内经中间色 300ms 回 `fafafa`。全 `ant` PASS、1556 golden PASS 无变化；探针删，日志 `.audit/r122-*`。
- **边界**：只给既有 hover 底色加 300ms Colors；不改箭头 300ms EaseOutCSS 旋转、几何/命中区/焦点/点击/API 或 antd `operationUnit` 其它属性/inner border 目标；旧 backlog 不变，整体 goal active。

### Round 113：可排序 Table 表头补齐 focus-visible 文字主色与 300ms 过渡（2026-12-26，goal round 113）

- **交互/动效对齐**：antd 6.7.2 `table/style/sorter.js:23-25` 对可排序 `th.column-has-sorters:focus-visible` 声明 `color: colorPrimary`，并由该 th 的 `transition: all motionDurationSlow`（`:16`，300ms CSS ease）补间；鼠标点击后焦点不触发 `:focus-visible`。旧探针（760×260 Light，部门/人数/备注三列）：初始标题最暗 RGB 和90；Tab 后 `Focused("部门")=true` 但仍90且无 Animating/FrameRequested。现 `ant/table.go:667-681` 的可排序 `titleStyle` 以 `cell.FocusVisible()` 动态返回 `Palette.Accent`/`Palette.Text`，标题挂 `tableSorterColorMotion` 300ms `Colors:true`；非排序列不变。
- **测试/证据**：新增 `ant/uiux_table_hover_motion_test.go:292::TestUIUXTableSorterHeaderFocusVisibleColorTransition`：Tab 后首帧和102、96ms 311、约200ms 392 且仍 Animating、300ms 停帧终态395（primary≈396）；鼠标点击后仍 Focused 但颜色从 318 平滑回正文和约90。全 `ant` PASS、1556 golden PASS 无变化；临时探针已删，日志 `.audit/r121-*`。
- **边界**：只补可排序表头标题的键盘 focus-visible 文字色与 Colors 过渡；不改背景 hover/已排序300ms、caret、几何/排序/aria/原生焦点环/API；鼠标点击不启用 focus-visible 色；旧 backlog 不变，整体 goal active。

### Round 112：可排序 Table 表头背景过渡改为 antd sorter 覆盖的 300ms CSS ease（2026-12-26，goal round 112）

- **动效更正**：antd 6.7.2 `table/style/index.js:91` 通用 thead th 是 200ms，但 `table/style/sorter.js:11-16` 的 `.ant-table-thead th.ant-table-column-has-sorters` 更具体，声明 `transition: all motionDurationSlow, left 0s`（300ms CSS 默认 ease），覆盖可排序表头 hover/已排序背景。Round65 误用 `tableColorMotion` 200ms；旧探针 MoveTo `f8f8f8`→96ms `f1f1f1`→再104ms `f0f0f0` 且 `Animating=false`。现 `ant/table.go:634` 可排序表头改用已有 `tableSorterColorMotion`（`:27`，300ms EaseCSS，仅 Colors）；通用表体行/普通表头 200ms 不变，无 API 改变。
- **测试/证据**：更新 `ant/uiux_table_hover_motion_test.go:126` 口径；新增 `:213::TestUIUXTableSortableHeaderHoverCSSEase300`：96ms `f2f2f2` 中间色，Advance(96)+Advance(104) 到旧 200ms 窗口仍须 `Animating/FrameRequested`（旧实现已停），settle 到 `f0f0f0`；移出 300ms 回 `fafafa`。全 `ant` PASS、1556 golden PASS 无变化；探针已删，日志 `.audit/r120-*`。
- **边界**：只改可排序表头背景颜色时长（hover/已排序共用）；不改通用行/普通表头 200ms、sorter caret、排序/布局/aria/API 或 `transition: all` 其它属性；旧 backlog 不变，整体 goal active。

### Round 111：TextArea / TextAreaBuffer 对齐 antd 300ms 边框与焦点阴影过渡，并修复 buffer 悬停覆盖 focus（2026-12-26，goal round 111）

- **动效/状态修复**：antd 6.7.2 `input/style/textarea.js:16` 的 raw `textarea` 为 `transition: all motionDurationSlow`（300ms，CSS 默认 ease），覆盖 outlined 的 border 与 focus box-shadow（单行 Input 是 `input/style/index.js:56` 的 200ms）。旧探针：TextArea 与 TextAreaBuffer 的 hover/focus 边和光环全部硬切、`FrameRequested/Animating=false`；TextAreaBuffer 还残留 `s.Hover(BorderColor)` 使悬停中聚焦边停在 64,150,255（与 Round110 同源）。现 `ant/input.go:72::textAreaMotion`（300ms EaseCSS）挂到 `ant/input.go:544::TextArea` 自建外框（`:582`）与 `ant/native_skins.go:412::TextAreaBuffer` 外框（`:431`，Colors+Shadow）；删除 TextAreaBuffer 状态 hover 边色，由 `inputFocusRing`（`:514`）互斥 When 管 hover/focus。无 API 改变。
- **测试/证据**：新增 `ant/uiux_textarea_focus_motion_test.go:19::TestUIUXTextAreaHoverFocusMotion` 两子测试：初始边217/光环白；hover 96ms 89,161,249→终态64,150,255；悬停中聚焦 96ms 29,124,255 / 光环235,243,255 → 终态22,119,255 / 231,241,255；移出焦点保持、失焦 96ms 中间态→217/白。全 `ant` 通过，1556 golden 通过且无变化；临时探针已删，日志 `.audit/r119-*`。
- **边界**：只补 TextArea/TextAreaBuffer 外框的 Colors+Shadow 300ms 与 priority；不改文本输入/caret/IME、rows/尺寸/行高、校验目标、clear 图标/回调/API；TextAreaBuffer 仍无 antd 对应物。Round110 TimeInput/OnHover 边界与旧 backlog 不变；整体 goal active。

### Round 110：DateInput / TimeInput / DateRangeInput 对齐 outlined 焦点环与 200ms 过渡，并修复输入框 hover 覆盖 focus 边色（2026-12-26，goal round 110）

- **动效/状态对齐**：antd 6.7.2 `date-picker/style/index.js:94` picker root `transition: border / box-shadow / background-color 200ms`（CSS ease），并经 `variants.js` 套用 input outlined：hover 只换 border 并保持白底，`:focus-within` 为 1px primary 边 + 2px 10% 光环。本地 `wrapPickerWidth` 之前无 focus 样式/过渡；DateInput/DateRangeInput 还误继承 MyGo buttonStyle 的灰色 hover 底与偏深即时 focus ring，TimeInput 只有硬切主色边。现 `ant/picker.go:421` 起用 `inputFrameColors`、`FocusRing(false)` 与 200ms EaseCSS Colors+Shadow：DateInput/DateRangeInput 调 `inputFocusRing` 得 1px active 边 + 2px halo；TimeInput 的 `focusHalo=false` 只调 `inputFocusBorder` 过渡边框、不叠外框 halo（保留分段原生 pill/ring，防键盘双环）；picker 的 Hover 仅覆盖 `Background(bg)` 保持白底。无 API/面板行为变更。
- **额外修复（全局输入框）**：MyGo 状态顺序 FocusWithin 早于 Hover（`style/attr.go:190-199`），实测 **TextInput 悬停中聚焦** 边框停在 64,150,255 而非 primary 22,119,255（旧测试只无 hover 的 tt.Focus 未覆盖）。`ant/input.go:237::inputFocusBorder` 改 `OnHover` 信号 + 互斥 `When(focus)` / `When(hover && !focus)`；`inputFocusRing`（`:227`）保留 `FocusWithin` shadow；`inputFrame`/TextArea/NumberInput 移除状态 hover 边色，所有经 inputFrame/inputFocusRing 的输入路径统一 focus 覆盖 hover。
- **测试/证据**：新增 `ant/uiux_picker_focus_motion_test.go:23::TestUIUXPickerHoverFocusRingMotion` 四路径（TextInput/DateInput/DateRangeInput/TimeInput）：初始边217/光环白/背景白；hover 96ms 中间→终态边64,150,255、白底；hover 中聚焦 96ms→终态边22,119,255、白底，前三者光环→231,241,255，TimeInput 不叠外 halo（白）；指针移出但焦点保持时色/环不回落；再失焦回217/白。另 `:201::TestUIUXTimeInputKeyboardFocusRing` 验证键盘 Tab 后外框边22,119,255、外 halo 白，同时分段原生环145,202,255仍在。全 ant 通过；1556 golden 32 张变化（input-05/08/12/29/50、select-21/23/32 ×4），Pillow diff 确认仅边框/光环及 DateInput hover 背景245→255（dark39→20）修复，白名单重生成二次通过；探针已删，日志 `.audit/r118-*`。
- **边界**：只修 outlined 输入/选择器包装层 hover/focus 与全局 inputFocusRing 优先级；不改 picker 面板内部其它 transition、逻辑/API 或 Checkbox/Radio/Select trigger 等独立状态层。TimeInput 不叠外框 halo（保留 MyGo 分段原生 pill/ring；键盘时非 antd 完整外环）；MyGo `OnHover` 是单回调赋值，调用方若在返回的 ant 输入控件上再次 `.OnHover` 会覆盖内部悬停信号（与 Button/Checkbox/Select/Slider 等其它内部占用 OnHover 的控件一致，无叠加 API）。旧 backlog 不变；整体 goal active。

### Round 109：审查台账校准——关闭 ProgressSuccessColor 与移动端初始偏差的过期记录（2026-12-26，goal round 109）

- **台账/注释校准**：`ant/feedback.go::ProgressStrokeColor` 仍写“success.strokeColor 仍未移植”，但 `ProgressSuccessColor` 已由 Round16/17（§25/§26）实现；antd `progress.d.ts:40-42` 的 `SuccessProps.strokeColor?: string` 仅接受 string，无渐变形式。改正 godoc；docs/20 §40.1/§38 旧边界加历史注记（Round35/36 §43/§44 `ProgressStrokeGradient` 等）；docs/16 §12.2 的 2026-12-18 初始偏差清单加状态提示，并标注 §12.4 已关闭的 #4 NumberKeyboard、#5 ImageViewer、#8 Stepper、#9 WaterMark、#10 PickerView 等条目。
- **验证/边界**：仅注释/文档，无行为、API、golden 变化；`go test ./ant -run Progress` 与全 `ant-mobile` 通过。其余旧 backlog 不变；整体 goal active。

### Round 108：InputNumber 步进按钮补齐 hover 高度 50%→60% 的 flex 等效过渡（2026-12-26，goal round 108）

- **几何/动效对齐**：antd 6.7.2 `input-number/style/index.js:146-166,171-208` 的 action 自带 `transition: all 200ms linear`，input-mode 常态 height 50%、hover 非 disabled 60%；`.actions` 为 flex 列、两项 flex:auto、overflow hidden。Edge159 实测 100px 容器 hover 上项终态 **54.5469 / 45.4531**（60/110 与 50/110），不是 60/40。本库 `ant/input.go:1015` 加 overflow clip；`:1018,1035,1094` 两侧 hover 信号，`:1031-1034` `otherExhausted`；`:1044-1057` 动态 Height 以 50/60 basis 比例分配（双方 basis 起始 50，仅非耗尽 hover 升60，`contentH*self/(self+other)`）：无有效 hover 15/15、单侧 16.36/13.64 对称、双方 15/15；耗尽项仍以 50 参与 shrink（v=99 悬停下项→上13.636364/下16.363636，v=0 对称），`:1079-1083` 既有 200ms Linear transition 追加 `Height:true`。移出回 15/15；无新 API。
- **测试/证据**：新增 `uiux_numberinput_height_motion_test.go:20`（初始 15/15；96ms 15.872726/14.127274 progress .640；停稳 16.363636/13.636364；悬停耗尽 15/15、恢复 12 回 16.36/13.64；移出 15/15；下项反向对称）；新增 `uiux_numberinput_height_motion_test.go:175::TestUIUXNumberInputStepExhaustedSiblingHeightMotion`（v=99/v=0 的耗尽 sibling、值恢复、直接跨项；和恒30）。高度加入后旧颜色测试的固定 arrow 像素失效：`uiux_input_focus_motion_test.go:284` 改测 v=99 disabled 固定像素 177→196→211 progress .559/linear .560；`uiux_numberinput_pressed_motion_test.go:21` 的 hover/cancel 改当前 bounds `max(B−R)`（0→159，cancel>100），press/cancel 背景 fafafa↔ffffff、离开177、耗尽211 继续通过。全 ant、1556 golden（无静态变化）通过；探针 r114（含 exhaust_hover）已删，日志 `.audit/r114-*`。
- **边界**：只补 hover 高度几何；`.actions` 宽度/opacity 展开、常显、边框/分隔线、步进/键盘/点击/语义/API 不变；旧 backlog 不变；整体 goal active。

### Round 107：InputNumber 步进按钮对齐 antd 初始/hover/disabled 配色（2026-12-26，goal round 107）

- **状态目标对齐**：antd 6.7.2 `input-number/style/index.js:146-166` action `transition: all 200ms linear`，hover 只转 `handleHoverColor=colorPrimary`（无背景）、disabled `colorTextDisabled`，input-mode 初始 `colorIcon`=`colorTextTertiary`。本库 `ant/input.go:1038-1044` 旧初始 `Palette.TextMuted`（TextSecondary 0.65）、hover `SurfaceHover` 灰底 + `Palette.Text`、disabled 仍 TextMuted。现初始 → `internal.TextTertiary`，hover → `s.Palette.Accent` 且删除灰底，disabled → `internal.TextDisabled`；沿用 200ms Linear Colors 与 Pressed(FillAlter)。未改几何/语义/API；hover 高度 50%→60% 与 actions 展开当时仍未做（边界；hover 高度已由 Round108 §116 补齐，actions 展开仍保留）。
- **测试/证据**：旧探针初始 arrow 最暗 142、hover bg f5/fixed98、minSum294（press fafafa）；新初始177（白底）、hover 96,162,255（白底）、press fafafa、cancel 回白、移出回177、v=99 耗尽 disabled 211 灰。改写 `uiux_input_focus_motion_test.go:285` 线性测试（R progress .642 对 .640）及 `uiux_numberinput_pressed_motion_test.go:21` 按压测试。Golden 16 张 `input-03/11/27/45 ×4` 仅步进箭头像素（compact34/standard32；input-45 两组68/64）更新并重跑通过；全 ant、1556 golden 通过；探针 r113 已删。（Round108 加入高度后线性测试已改测 v=99 disabled；hover/cancel 改 max(B−R)，见 §116.3。）
- **边界**：只改初始/hover/disabled 配色目标；常显、hover 高度 50%→60%、actions 宽度/opacity、按键/语义/API 不变；其余旧 backlog 不变；整体 goal active。（Round108 已补齐 hover 高度 50%→60%；常显与 actions 展开仍保留。）

### Round 106：Table / Transfer 独立复选框补齐 checked hover 与 300ms Colors 过渡（2026-12-26，goal round 106）

- **状态/动效对齐**：Table `tableCheckboxFace`、Transfer `transferSelectAllBox`、`transferCheckbox` 是独立视觉复选框，但 antd 使用同一 Checkbox：checked hover bg `colorPrimaryHover` + border `transparent`，方块 `transition: all 300ms`（`checkbox/style/index.js:66,121-124,142-145`）。三处旧都缺目标/过渡。`table.go:978,998-999` 挂 300ms EaseCSS Colors，table checked Hover/GroupHover 改 HoverColor+Transparent；`transfer.go:544,554`（全选）挂 `transferItemColorMotion` 300ms，checked Hover border→Transparent；`transferCheckbox` `:626,639-640` 挂 300ms 并补 checked Hover/GroupHover。未选中/mixed/disabled/行背景/几何/API 不变。
- **测试/证据**：旧探针 Table 全选/行 checked hover fill仍22、border 44/37；Transfer 全选 fill64/border82（border错）、行框 fill22/border37。新四路径 fill64,150,255，border R 121/102/123/102（R≥90 且 border.R−fill.R≥25），96ms fill R=52 progress .714 对 EaseCSS(128/300)=.719，首帧/96ms 请求帧、300ms 停帧、移出回22,119,255。新增 `ant/uiux_table_transfer_checkbox_hover_test.go::TestUIUXTableTransferCheckboxCheckedHover`，四路径分别覆盖 GroupHover-only 与 Hover。全 `ant`、1556 golden（无静态变化）通过；探针 r112 已删；docs/20 §114。
- **边界**：只补这三个独立视觉复选框的 checked hover 目标及 300ms Colors；不改未选中/mixed/disabled、勾图标动画、行/cell 既有 motion、尺寸/语义/API；旧 backlog 不变；整体 goal active。

### Round 105：Checkbox 选中态 hover 边框对齐 antd transparent（2026-12-26，goal round 105）

- **状态目标对齐**：antd 6.7.2 `checkbox/style/index.js:121-124,142-145` 的选中项 hover（wrapper hover 与自身 hover）为 `backgroundColor: colorPrimaryHover`、`borderColor: transparent`。本库 `ant/checkbox.go::checkboxFace` 选中分支 `s.Hover` 与 `s.GroupHover` 旧都设 `s.BorderColor(hover)`。两处改为 `s.BorderColor(s.Transparent)`（背景仍 `HoverColor(t,t.Accent)`，1px 边框宽度不变），共享覆盖 Checkbox / CheckboxGroup 子项 / 全选主框；未选中/mixed、disabled、300ms Colors、Wave/焦点/几何/API 不变。
- **测试/证据**：旧探针（360×140，预勾选「同意协议」）hover 后填充 `(64,150,255)`、顶边 `(26,25)=(82,160,255)`；新顶边 `(123,182,255)`、填充不变。新旧 hover RGB 差异只在 `(24,25)-(40,41)` 的 28 个边框/圆角像素，初始图 0 差异。新增 `ant/uiux_checkbox_checked_hover_border_test.go::TestUIUXCheckboxCheckedHoverTransparentBorder`，覆盖 GroupHover（hover 标签）与 Hover（hover 方块）、初始/移出回原色，断言顶边 R≥100 且 border.R−fill.R≥40（旧 18 失败）。全 `ant`、1556 golden（无静态变化）通过；探针 r111 已删。
- **边界**：只改 checkboxFace 系列（Checkbox / CheckboxState / CheckboxGroup 子项与全选主框）的选中 hover border transparent；直边像素不变，视觉差仅 1px 外缘抗锯齿 28 像素；未选中/mixed/disabled/动画/几何/API 不变。Table 的 `tableCheckboxFace` 与 Transfer 的 `transferSelectAllBox` / `transferCheckbox` 是独立实现，已在 Round 106 §114 补齐 checked hover 与 300ms Colors；其余旧 backlog 不变；整体 goal active。

### Round 104：ant-mobile Button loading 态并入 disabled 的 40% 整体不透明度（2026-12-26，goal round 104）

- **状态对齐**：antd-mobile 5.43.0 `es/components/button/button.js:26` 的 `disabled = props.disabled || loading` 让 loading 也套用 `adm-button-disabled`；`button.css:85-87` 该 class `opacity:0.4`。本库 `ant-mobile/button.go:186` 旧 `if cfg.disabled` 只给 disabled 加 `s.Opacity(0.4)`，且 `DimDisabled(false)` 关闭 ButtonBase 自身淡化，所以 loading 主色按钮保持全不透明（仅内层 DotLoading 0.6）。改为 `if cfg.disabled || cfg.loading` 共用 40%（复用已有 150ms `EaseCSS` Opacity 过渡）；godoc 同步；点击 guard/Disabled、loader/loadingText、布局/配色/几何/API 不变。
- **测试**：新增 `ant-mobile/uiux_button_loading_opacity_test.go::TestUIUXButtonLoadingOpacity`（390×260）：旧探针 loading `22,119,255` == 普通（Access Disabled=true、点击不回调），disabled 为 `162,201,255`；新 loading 像素 == disabled，普通仍 `22,119,255`、差量 ≥50、点击不回调。全 `ant-mobile`（含 16 张移动 golden）通过，无 golden 变化；临时探针 r110 已删；docs/20 §112、docs/16 §12.21。
- **边界**：只改 ant-mobile Button loading 的整按钮 40% 不透明度（与 disabled 同 class）；不改点击语义、loading 内容替换、配色/几何/API、disabled 或其它 ant-mobile 控件；`samples/mobile` 的 `BtnLoadDisable` 会随上游在示例中变 40%；整体 goal active。

### Round 103：Select 家族 clear/arrow 补 200ms opacity 显隐淡化（v2 有值即显适配）（2026-12-26，goal round 103）

- **动效适配**：antd 6.7.2 `select/style/index.js:48-88` 的 `.ant-select-clear` 与 `select/style/select-input.js:159-165` 的 `.ant-select-suffix` 均有 color/opacity 200ms ease，但 antd 由 `:hover, :focus-within` 门控、值为空时卸载 clear，值切换本身不做淡出。本库 v2 沿用「有值即显 clear、否则 arrow」取舍，把同一 200ms ease 用于该值驱动的显隐：`ant/select.go` 新增 `selectClearVisibilityTransition()`（Colors+Opacity，`EaseCSS`）；Select/SelectMulti/SelectSearch/Combobox·Autocomplete/triggerBox（Cascader·TreeSelect）的 clear 与 arrow 挂 `Enter/Exit Opacity(0)`，依赖 MyGo `ui.Show` 的退场 ghost/Enter，无需常驻叠层。朗读名、点击/OnChange、几何、静态色目标不变；arrow 的 Colors 同步补 suffix color 200ms；并修正 triggerBox 过期 godoc。
- **测试**：新增 `ant/uiux_select_clear_visibility_motion_test.go::TestUIUXSelectFamilyClearVisibilityOpacityMotion`，七入口（Select/SelectMulti/SelectSearch/Combobox/Autocomplete/Cascader/TreeSelect）参数化：Select/SelectMulti/Cascader/TreeSelect exit 0/96/200=609/600/597、enter 600/612/609（clear settled 609、arrow 终态 597）；SelectSearch exit 615/609/597、enter 606/618/609；Combobox/Autocomplete 无 arrow 终态白 765，exit 618/750/765、enter 756/624/609，96ms opacity 进度 .904 对 `EaseCSS(.64)=.910`。旧探针 Select 清空首帧立即 arrow 597、`FrameRequested=false`，重选首帧 clear 609；新首帧/96ms 均请求帧、200ms 停帧。全 `ant` 与 1556 golden（无静态变化）通过；探针 r108 已删。
- **边界**：本实现是 v2「有值即显」取舍下对 antd 时长/ease 的适配扩展，不是 antd hover/focus 门控、`pointer-events:none` suffix 隐藏或 clear 值清即卸载时序的逐帧复刻。只改 Select 家族主 clear/arrow 的 opacity 显隐与 arrow color 200ms；不改静态色目标、几何、朗读名、点击/过滤/弹层、disabled guard 或输入类 clearControl；Notification 容器高度等旧 backlog 不变；整体 goal active。

### Round 102：SelectMulti 标签内小 × 移除图标对齐 antd remove（TextTertiary→hover Text，无灰底/无过渡）（2026-12-26，goal round 102）

- **状态目标对齐**：antd 6.7.2 `select/style/select-input-multiple.js:88-104` 的 `.ant-select-selection-item-remove`：`colorIcon`（TextTertiary）、hover `colorIconHover`（Palette.Text）、无背景、自身无 transition。本库旧实现子图标恒定 `TextQuaternary` + `Hover(Background(Text.Alpha(.08)))`。`select_multi.go` 的标签小 × 改为 Button `TextColor(TextTertiary)` + `Hover(TextColor(Palette.Text))`，删 hover 灰底，子 Close 图标去掉常量色改为继承；不加 Animate（antd remove 无 transition）。14×14 命中框/圆角/Label/点击/disabled guard 不变。
- **测试**：新增 `ant/uiux_select_multi_tag_remove_test.go::TestUIUXSelectMultiTagRemoveColorTargets`（`tt.Find("移除 北京")` rect `{73,33,14,14}`）：初始 bg f0f0f0/min594→新 min492；hover 旧立即 bg #dfdfdf/min552，新 bg 仍 f0f0f0、min276（Palette.Text）且 350ms 仍 276（hard switch）、父框停帧；移出回落。全 `ant` 通过。Golden 16 张（select-07/22/34/37 ×4 主题）仅标签 × 字形 diff（单 × 16/28px、双标签 32/56px、三档尺寸 96/168px=3×）；白名单验证后删除重生成、二次重跑通过。
- **边界**：只改标签 remove 的初始/hover 色与去灰底；不改 14×14 几何/圆角/Label/点击/disabled guard，不给 remove 加过渡；主 clear 200ms、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 101：Notification 关闭按钮 color/background 200ms 过渡与 hover/active 色目标（2026-12-26，goal round 101）

- **状态/动效对齐**：antd 6.7.2 `notification/style/notification.js:178-200` 的 `.ant-notification-notice-close` 有 `color/background-color 200ms`（默认 ease），hover `colorIconHover + colorBgTextHover`（alias `FillSecondary #f0f0f0`），active `colorBgTextActive`（`Fill #d9d9d9`）。本库 Notification 关闭 ButtonBase 旧为 `Hover(Text, SurfaceHover)`、无 Animate、无 Pressed（`SurfaceHover #f5f5f5`）；新增 `notificationCloseColorMotion` 200ms `EaseCSS`，改 hover 背景为 `internal.FillSecondary`，加 `Pressed(Text, Background(internal.Fill))` 并挂 Colors；几何/label/点击/其它 Notification 行为不变。
- **测试**：新增 `ant/uiux_notification_close_motion_test.go::TestUIUXNotificationCloseColorMotion`（持久通知等入场稳定，关闭按钮 bounds `{830,44,22,22}`）：旧探针 hover 立即 `f5f5f5/min117`、`FrameRequested=false`、Press 仍 f5；新初始 ffffff/min435 → 96ms f1f1f1/min141 → 300ms f0f0f0/min117 停，progress `.933` 对 `EaseCSS(.64)=.910`；Press 经中间色到 d9d9d9、CancelPress 经中间色回 f0f0f0 停。全 `ant`、1556 golden（无静态变化）通过；探针 r106 已删。
- **边界**：只改 Notification 关闭按钮 hover 背景/active 背景与 200ms Colors；不改 22×22/初始 TextTertiary/hover Text/点击、Notification stack/hover 暂停/timer/progress/入场动画与列表容器 600ms+200ms 高度旧 backlog；整体 goal active。

### Round 100：Select 家族箭头恢复 antd 静态 colorTextQuaternary（去除 hover/focus 变深）（2026-12-26，goal round 100）

- **状态目标对齐**：antd 6.7.2 `select/style/select-input.js:159-164` 的 `.ant-select-suffix` 恒 `colorTextQuaternary`，源码没有 hover/focus 变深规则。本库旧探针（箭头区 `uploadMinRGBSum`）：Select `597→hover/focus 462`、SelectSearch `597→hover 462`、Cascader/TreeSelect 初始/hover/focus 全 327（TextTertiary）；SelectMulti 已正确恒 597。`select.go` focus/hover 的箭头 `TextColor` 改回 Quaternary（value/placeholder 不变），`select_search.go` frame 删除 `Hover(TextColor(Tertiary))`，`trigger.go` 启用箭头从 `t.TextMuted` 改 `internal.TextQuaternary(t)`；disabled 分支/SelectMulti/无箭头的 Combobox/Autocomplete 不动。
- **测试**：新增 `ant/uiux_select_arrow_target_test.go::TestUIUXSelectArrowColorNoHoverOrFocusChange`（7 控件表跳过无箭头两项，箭头区 `bx+bw-30,by+6,24,bh-12`）：初始约 597、hover/focus 仍 597±8 且停帧；旧 Select/SelectSearch 462 与 triggerBox 327 会失败。全 `ant` 通过。Golden 28 张（select-06/33/41、extra-02/04/46/47 ×4 主题）仅箭头字形 diff（如 select-06 standard bbox `(441,29)-(451,35)` 26px / compact 20px；三档尺寸 extra-46/47 87/60px）；验证白名单后删除重生成，二次重跑通过。
- **边界**：只改启用态箭头的静态颜色目标；不改箭头几何/间距、disabled/clear/text/popup、300ms 外框与 200ms clear 过渡；SelectMulti 标签小 ×、`opacity` 与旧 backlog 不变；整体 goal active。

### Round 99：Select 家族触发器对齐 300ms 边框/光环、修正 focus 目标并补 SelectMulti 焦点态（2026-12-26，goal round 99）

- **状态/动效对齐**：antd 6.7.2 `.ant-select` 基类 `transition: all 300ms`（`select-input.js:104`）；`select/style/token.js:59-60` 的 `activeBorderColor=colorPrimary`、`hoverBorderColor=colorPrimaryHover`。新增 `selectTriggerMotion` 300ms `EaseCSS`，Select / SelectMulti / SelectSearch / Combobox / Autocomplete / triggerBox（Cascader/TreeSelect）的外框 Colors+Shadow 共用；Select core 与 triggerBox 的 focus 由 primaryHover 改为 primary（hover 仍 primaryHover）；SelectMulti 增加 `focus` signal/OnFocus 与 focused/open 的 `colorPrimary` 描边 + 2px 10% 光环（原 hover/开态硬切且无 focused 边框）。
- **测试**：新增 `ant/uiux_select_trigger_motion_test.go` 的两个函数（7 控件 × hover/focus）：hover 新序列 `217→211→107→67→64,150,255`、304ms 停帧、progress `.719` 对 `EaseCSS(.4267)=.719`（旧为 200ms 或硬切）；focus 新序列 `217→210→77→26→22,119,255`、光环 `238→231`、progress `.718`，旧实现焦点目标/时长错误会失败。同步 5 个 clear motion 测试：200ms clear 本身已终态但同 hover 的父框 300ms 仍请求帧，补 Advance104 后停帧，移出等待 320ms。
- **Golden**：28 张聚焦/展开示例（`select-06/07/33/39/41`、`extra-02/04` ×4 主题）按预期更新；RGB diff 仅在触发器边框/光环（内缩 4px 仅四角 4 点变化，文字/背景/选项不变），验证后删除重生成、二次重跑通过。
- **边界**：仅改 7 个 Select 家族触发器的外框 300ms 与 focus/hover 目标、SelectMulti 焦点态；不改选项 300ms 背景、clear 200ms 颜色、几何/文案/点击/键盘/弹层/API；`inputFrame` 其它输入控件 200ms 不变；SelectMulti 标签小 ×、`opacity` 显隐与旧 backlog 不变；整体 goal active。

### Round 98：Combobox / Autocomplete 清除按钮对齐 Select 线形 × 与 200ms CSS ease（2026-12-26，goal round 98）

- **状态/动效对齐**：antd 6.7.2 `auto-complete/AutoComplete.js:9,101,152-159` 用 Select 渲染（`mode: Select.SECRET_COMBOBOX_MODE_DO_NOT_USE`），清除按钮走 `.ant-select-clear`（`colorTextQuaternary`→hover `colorIcon`、200ms ease、线形 ×），不是输入类实心圆叉+300ms。本库 `comboboxCore`（Combobox/Autocomplete 共用）此前用 `clearControl`。改为 16×16 线形 Close 按钮、`TextQuaternary` / hover `TextTertiary`、复用 §102 的 `selectClearColorMotion` 200ms `EaseCSS` Colors；图标继承父色。保留 `Clear` 朗读名与原清空/OnChange，输入/弹层/布局/API 不变。
- **测试**：新增 `ant/uiux_combobox_clear_motion_test.go::TestUIUXComboboxAutocompleteClearHoverColorCSSEase`（360×160，双子测，rect `{312,28,16,16}`）：旧 `dark=120`、`minSum 573→567→462→423→420`（300ms）；新 `dark=12`、`609→603→498→486` 停帧，progress `.902` 对 `.910`；移出淡回基线。Combobox/Autocomplete/AllowClear/全 `ant` 通过；探针 r103 已删。更新 4 张 `select-32-*` golden（`ComboboxCustomDemo`）：RGB diff 仅标准 bbox 12×12=124px / 紧凑 9×9=69px，确认旧灰圆白叉→新透明底线形 ×；删除验证后重生成并二次通过。
- **边界**：只改 comboboxCore clear 视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐仍硬切；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 97：SelectSearch 清除按钮改为 Select 线形 × 并补 200ms CSS ease（2026-12-26，goal round 97）

- **状态/动效对齐**：antd 6.7.2 SelectSearch 仍是 Select `showSearch`，清除按钮走 `.ant-select-clear`（`select/style/index.js:48-82`：`colorTextQuaternary`→hover `colorIcon`，200ms ease），不是输入类的实心圆叉+300ms。本库 `select_search.go` 此前误用 `clearControl`。改为 16×16 线形 Close 按钮，`TextQuaternary` / hover `TextTertiary`，复用 §102 的 `selectClearColorMotion` 200ms `EaseCSS` Colors；图标继承父色。输入/弹层/箭头/点击/布局/API 不变，朗读名保留 `Clear`。
- **测试**：新增 `ant/uiux_select_search_clear_motion_test.go::TestUIUXSelectSearchClearHoverColorCSSEase`（360×160，rect `{317,28,16,16}`）：旧探针 `dark=120`（实心圆）、`minSum 573→Hover567→96ms462→200ms423`（仍动）→304ms420；新 `dark=12`、`minSum 609→603→498→486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`；移出淡回基线。SelectSearch/AllowClear/Select 全族、全 `ant`、1556 golden（无变化）通过；探针 r102 已删。
- **边界**：只改 SelectSearch 清除按钮视觉/过渡；保留 `Clear` 朗读名；`opacity` 显隐仍硬切；SelectMulti 标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 96：Cascader / TreeSelect 清除按钮对齐 Select clear hover 目标与 200ms 过渡（2026-12-26，goal round 96）

- **状态/动效对齐**：antd 6.7.2 Cascader 与 TreeSelect 调用 `useSelectStyle`，共享 `.ant-select-clear`（初始 `colorTextQuaternary`、hover/focus-visible→`colorIcon`、200ms ease、无 hover 背景）。本库 `ant/trigger.go::triggerBox` 清除按钮此前子图标恒定 `TextMuted` 且 `Hover(SurfaceHover)` 灰底、无 `ui.Animate`。改为 `TextColor(TextQuaternary)`、`Hover(TextColor(TextTertiary))`、复用 §102 的 `selectClearColorMotion` 200ms `EaseCSS` Colors 过渡；Close 图标继承父色，移除灰底 Hover。几何/显隐/点击/API 不变。
- **测试**：新增 `ant/uiux_trigger_clear_motion_test.go::TestUIUXCascaderTreeSelectClearHoverColorCSSEase`（360×160，双子测，rect `{192,28,16,16}`）：旧探针 `minSum` 基线 360、hover 灰底 345、无帧请求；新 `609 → 603 → 498 → 486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`，移出淡回基线。全 `ant`、1556 golden（无变化）通过；探针 r101 已删。
- **边界**：只补 triggerBox（Cascader/TreeSelect）clear 的 hover Colors 200ms 并去除灰底；`opacity` 显隐仍硬切；SelectSearch 的输入类 `clearControl` 清除按钮已由 Round 97 §105 对齐 Select 线形 clear；标签内小 × / 旧 backlog 不变；整体 goal active。

### Round 95：SelectMulti 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 95）

- **动效对齐**：antd 6.7.2 的 `.ant-select-clear`（`select/style/index.js:48-82`）对 Select `mode="multiple"` 同样适用：初始 `colorTextQuaternary`、hover/focus-visible→`colorIcon`，`transition: color 200ms ease, opacity 200ms ease`。本库 SelectMulti 主清除按钮此前只有几何样式，子 Close 图标写死 `IconColor(TextQuaternary)`，无 hover 色、无 `ui.Animate`。`select_multi.go` 给父按钮加 `TextColor(TextQuaternary)`、`Hover(TextColor(TextTertiary))` 与复用 §102 的 `selectClearColorMotion`（200ms `EaseCSS`）的 Colors 过渡；Close 图标去掉常量色改为继承。标签内小 ×、显隐、点击清空、几何/API 不变。
- **测试**：新增 `ant/uiux_select_multi_clear_motion_test.go::TestUIUXSelectMultiClearHoverColorCSSEase`（360×140，SelectMulti 北京+AllowClear，rect `{335,8,16,16}`）：`minSum` `609 → Hover 后 603 → Advance96 后 498 → Advance104 后 486` 停帧，progress `.902` 对 `EaseCSS(.64)=.910`（旧实现恒 609、无帧请求）；移出后淡回基线。Select 全族 / 全 `ant`、1556 golden（无变化）通过；探针 r100 已删。
- **边界**：只补 SelectMulti 主清除按钮的 hover Colors 200ms；`opacity` 显隐仍 `ui.Show` 硬切；SelectSearch/Cascader/TreeSelect 的清除按钮未统一，标签内小 × 未改；旧 backlog 不变；整体 goal active。

### Round 94：Select 清除按钮 hover 颜色补 200ms CSS ease 过渡（2026-12-26，goal round 94）

- **动效对齐**：antd 6.7.2 `select/style/index.js:48-82` 的 `.ant-select-clear` 有 `transition: color 200ms ease, opacity 200ms ease`，hover/focus-visible 由 `colorTextQuaternary`→`colorIcon`。本库 Select 清除按钮自设 TextColor + Hover 但无 `ui.Animate`（触发器 Colors 不覆盖），hover 硬切。`select.go` 新增 `selectClearColorMotion`（200ms `EaseCSS`）并挂到清除按钮；只改颜色过渡，显隐/点击/几何/API 不变。
- **测试**：新增 `ant/uiux_select_clear_motion_test.go::TestUIUXSelectClearHoverColorCSSEase`（320×120，Select 值北京+AllowClear，rect `{292,8,16,16}`）：`minSum` `609 → Hover603 → Advance96 mid498 → final486` 停帧，progress `.902` vs `EaseCSS(.64)=.910`（旧 Hover 立即 486 硬切）；移出淡回基线。全 Select/ant、1556 golden（无变化）通过；探针 r99 已删。
- **边界**：只补 Select core clear 的 hover Colors 200ms；`opacity` 显隐仍 `ui.Show` 硬切；SelectMulti/Search/Cascader/TreeSelect 的清除按钮未统一；旧 backlog 不变；整体 goal active。

### Round 93：Radio 选中 hover 的 border 目标改 transparent（2026-12-26，goal round 93）

- **状态样式对齐**：antd 6.7.2 `radio/style/index.js:188-193` 选中项 hover 为 `backgroundColor: colorPrimaryHover` + `borderColor: transparent`；本库选中分支此前 hover/GroupHover 把 border 设为 HoverColor。`ant/checkbox.go` 改 `BorderColor(s.Transparent)`（背景仍 hover），补注释；未选中项/禁用/内点/过渡/Wave/几何不变，无新 API。
- **测试**：新增 `ant/uiux_radio_checked_hover_test.go::TestUIUXRadioCheckedHoverTransparentBorder`（360×140，val=b）：Hover「乙」稳定后填充 `(64,150,255)`、最外缘 `(67,152,255)`（旧与填充同为 64,150,255；差异仅 1px 抗锯齿 R 64→67），断言 edge.R>fill.R。既有 Radio 测试全过。全 Radio/ant、1556 golden（无变化）通过；探针 r97 已删。
- **边界**：只改选中 Radio hover border 目标，视觉差极微（抗锯齿 1px）；其它过渡/旧 backlog 不变；整体 goal active。

### Round 92：Dropdown 菜单项颜色过渡 300ms→200ms CSS ease（2026-12-26，goal round 92）

- **动效曲线/时长对齐**：antd 6.7.2 Dropdown 经 `OverrideProvider` 把 Menu 前缀换为 `ant-dropdown-menu`，生效的是 `dropdown/style/index.js:201-214` 的 `transition: all 200ms`（CSS 默认 ease），不是 Menu 的 300ms。`nav.go` 新增 `dropdownMenuMotion`（200ms `EaseCSS`），`dropdownMenu` 菜单项（Dropdown/BreadcrumbItem.Menu/Transfer 表头）从 `menuColorMotion` 换它；Sidebar 仍 300ms。颜色目标/几何/API 不变。
- **测试**：更新 `TestUIUXDropdownMenuColorMotion`：96ms want `EaseCSS(.48)=.782`，192ms 仍 Animating、208ms 停（普通/危险 hover/危险 pressed）。实测 96ms R `.800`、G `.781`、按下 G `.783`（旧 `.600/.551/.565`，对 .552）；Sidebar 300ms 测试仍过。全 Menu/Dropdown/ant、1556 golden（无变化）通过；日志 `.audit/r96-*`。
- **边界**：只改 Dropdown 共享菜单项的 200ms Colors；Sidebar 300ms 与其它过渡/旧 backlog 不变；整体 goal active。

### Round 91：Pagination 省略号 hover 双层 opacity 200ms 交叉过渡（2026-12-26，goal round 91）

- **动效对齐**：antd 6.7.2 `pagination/style/index.js:264-301` 的 jump-prev/jump-next 省略号按钮是常驻双层——`item-link-icon` 双箭头 opacity 0、`item-ellipsis` ••• opacity 1，均 `transition: all 200ms`（CSS 默认 ease），hover 时 1↔0 交叉淡入淡出。本库 `pagerEllipsis` 原用 `ui.Dynamic` 硬切。`pagination.go` 新增 `paginationJumpMotion`（200ms `EaseCSS`），改为两层 absolute inset0 常驻叠放+Opacity 过渡，AccessHidden 只暴露当前层；几何/点击/label 不变，无新 API。
- **测试**：新增 `ant/uiux_pagination_jump_motion_test.go::TestUIUXPaginationEllipsisHoverCrossfade`（800×120）：accent 蓝墨量 `base310 → MoveTo 仍310（旧硬切3028）→ Frame400 → Advance96 后2874 → 终态3028` 停帧，移出淡回 310；旧 `TestPaginationEllipsisHoverAndJump` 改用 200ms 后 accent 像素代替 `!HasText("•••")`。全 Pagination/ant、1556 golden（无变化）通过；探针 r95 已删。
- **边界**：只改省略号 hover 的交叉过渡；其它 Pagination 过渡/逻辑不变；另核实 Upload 图标 hover 无缺口、ant-mobile Calendar 上游也无月份过渡、本地无 Menu/TableFilter API；旧 backlog 不变；整体 goal active。

### Round 90：Carousel 切页 500ms CSS ease + autoplay 点进度 CSS ease-out（2026-12-26，goal round 90）

- **动效曲线/时长对齐**：antd 6.7.2 Carousel 所用 `@ant-design/react-slick@2.0.0` default-props 为 `speed:500`、`cssEase:"ease"`，getTrackAnimateCSS 生成 `transform 500ms ease`。本库 `carousel.go` slide 原用 `250ms ui.EaseOut`；新增 `carouselSlideMotion`（500ms `EaseCSS`）并替换。autoplay `dotProgress` 的 `ui.EaseOut` 改 `internal.EaseOutCSS`（antd dot :253 `animationTimingFunction:'ease-out'`）；方向/几何/API/其它 Carousel 过渡不变。
- **测试**：新增 `ant/uiux_carousel_motion_test.go::TestUIUXCarouselSlide500msCSSEase`（600×300）：t128 progress `.422` vs `EaseCSS(.256)=.4217`（旧 .884），t192 `.659` vs `.6591`，累计约 512ms 才停帧（旧 ~320），终态 X=264。`TestUIUXCarouselDotProgressCSSEaseOut`：t128/548ms 宽度 16.234/17.600（旧 cubic 16.406/18.521）。全 Carousel/ant、1556 golden（无变化）通过；探针 r94 已删。
- **边界**：只对齐 500ms 曲线与 dot 进度 ease-out；仍为当前页滑入近似（非整条 slick track 双页同移）、dot 宽度 16→24 近似；未新增 speed/cssEase API；旧 backlog 不变；整体 goal active。

### Round 89：Badge processing 脉冲圆环 keyframes 改 CSS ease-in-out（2026-12-26，goal round 89）

- **动效曲线对齐**：antd 6.7.2 `badge/style/index.js:188-191` 的 `.ant-badge-status-processing::after` 为 1.2s 无限循环、`animationTimingFunction: 'ease-in-out'`（CSS 关键字）；`antStatusProcessing` 从 scale(.8)/opacity .5 到 scale(2.4)/opacity 0。本库 `display.go::BadgeStatus` 的 scale/fade 两个 Keyframes 原用 MyGo 三次方 `ui.EaseInOut`；改用 `internal.EaseInOutCSS`，时长/端点/几何不变，无新 API。
- **测试与 golden**：新增 `ant/uiux_badge_ring_motion_test.go::TestUIUXBadgeProcessingRingCSSEaseInOut`：t0/288/384ms 的 `changed/sumDef` 为 `32/10090→44/10826→60/12336`（旧 cubic `32/10264→52/11568`）。含该 processing Badge 的 `display-03` 4 张 golden（亮/暗×标准/紧凑）重新生成并通过，light-standard 旧/新只差 12 个像素（x16–21,y50–54 圆环区域）；全 Badge/ant、1556 golden 通过；探针 r93 已删。
- **边界**：只改 processing 脉冲圆环的 keyframe 曲线；其它 Badge 状态/几何、其它动画与旧 backlog 不变；Carousel `ui.EaseOut` 等 MyGo 通用缓动未审计；整体 goal active。

### Round 88：Anchor 墨条 top 300ms 过渡改 CSS ease-in-out（2026-12-26，goal round 88）

- **动效曲线对齐**：antd 6.7.2 `anchor/style/index.js:59-64` 的 `.ant-anchor-ink` 为 `transition: top 300ms ease-in-out`（CSS ease-in-out 关键字，cubic-bezier(.42,0,.58,1)）；本库 `feedback_more.go::Anchor` 的 `inkY` 原用 MyGo 三次方 `ui.EaseInOut`。改用 `internal.EaseInOutCSS`，只改墨条 top 位置曲线；几何/标题色/点击语义不变，无新 API。
- **测试**：新增 `ant/uiux_anchor_ink_motion_test.go::TestUIUXAnchorInkCSSEaseInOut`（500×240，padding16）：点「设置」96ms 墨条 top `20→43→80`，progress .383 vs `EaseInOutCSS(128/300)=.375`（旧 .317 / 三次方 .311），300ms 停帧。全 Anchor/ant、1556 golden（无变化）通过；探针 r92 已删。
- **边界**：只改垂直 Anchor 墨条 top 曲线；标题色/条目几何/点击/aria 与旧 backlog 不变。本轮已核对 Sidebar 箭头、SidebarSection、Segmented thumb、Upload/Progress 的显式 easeInOut 曲线有 antd 依据，未改；整体 goal active。

### Round 87：Image 缩略图 hover 遮罩 300ms opacity 过渡改 CSS ease（2026-12-26，goal round 87）

- **动效曲线对齐**：antd 6.7.2 `image/style/index.js:18-33` 的 `.ant-image-cover` 为 `transition: opacity 300ms`（未写 timing-function → CSS 默认 ease）；本库 `imageThumb` cover 原用 `internal.MotionSlow()`（EaseAntdInOut）。`ant/media.go` 新增 `imageHoverCoverMotion = ui.Animation{300ms, internal.EaseCSS}` 并替换该 Opacity 动画；遮罩/图标/尺寸/点击语义不变，无新 API。
- **测试**：新增 `ant/uiux_image_cover_motion_test.go::TestUIUXImageCoverHoverCSSEase`（240×160，白 bitmap）：中心 `(16,32)` R `255→230→220`，progress .714 vs `EaseCSS(128/300)=.719`（旧 .343），300ms 停帧。全 Image/ant、1556 golden（无变化）通过；探针 r91 已删。
- **边界**：只改缩略图 cover opacity 曲线；preview 层/背板 blur/img transform、颜色/alpha/图标/布局与旧 backlog 不变；整体 goal active。

### Round 86：Tabs 线型页签 hover/激活 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 86）

- **动效曲线对齐**：antd 6.7.2 `tabs/style/index.js:544-546` 的线型 `.ant-tabs-tab-btn` 声明 `transition: all 300ms`（未写 timing-function → CSS 默认 ease）；卡片 tabs line799 为显式 easeInOut。`ant/tabs.go` 新增 `tabsLineColorMotion = ui.Animation{300ms, internal.EaseCSS}`，替换 tabsLineTab 的 MotionSlow Colors；卡片两处 MotionSlow/竖向/墨条/几何/语义不变，无新 API。
- **测试**：新增 `ant/uiux_tabs_line_motion_test.go::TestUIUXTabsLineItemHoverCSSEase`（560×120，val=0）：未选「明细」最暗像素 `(92,40)`，Hover 96ms B `31→192→255`，progress .719 vs `EaseCSS(.4267)=.719`（旧 .330）。全 Tabs/ant、1556 golden（无变化）通过；探针 r90 已删。
- **边界**：只改线型 tab Colors 曲线；card easeInOut、vertical、墨条/其它 transition 与旧 backlog 不变；整体 goal active。

### Round 85：Table 排序表头 caret 300ms 颜色过渡改 CSS ease（2026-12-26，goal round 85）

- **动效曲线对齐**：antd 6.7.2 `table/style/sorter.js:67-88` 的 `.ant-table-column-sorter` 为 `transition: color 300ms`（未写 timing-function → CSS 默认 ease）；idle→hover→active colorPrimary。`ant/table.go` 新增 `tableSorterColorMotion = ui.Animation{300ms, internal.EaseCSS}`，替换两枚 CaretUp/CaretDown 的 `internal.MotionSlow()`（300ms antd easeInOut）；颜色目标/几何/排序/aria/背景 200ms 过渡不变，无新 API。
- **测试**：新增 `ant/uiux_table_sorter_motion_test.go::TestUIUXTableSorterColorCSSEase`（760×260）：header hover→96ms darkestGray `176→122→103`，progress .740 vs `EaseCSS(128/300)=.719`（旧 .384），300ms 停帧。全 Table/ant、1556 golden（无变化）通过；探针 r89 已删。
- **边界**：只改 sorter caret 颜色曲线；sorter 几何/排序语义/表头背景与其它 transition 不变；旧 backlog 不变；整体 goal active。

### Round 84：Slider rail/track/handle/dot 过渡改 CSS ease（2026-12-26，goal round 84）

- **动效曲线对齐**：antd 6.7.2 `slider/style/index.js:49-57,85-133,162-170` 的 rail/track background-color、handle 的 inset/size/box-shadow/outline 均 200ms，dot border-color 300ms，均未写 timing-function → CSS 默认 ease。`ant/slider.go` 新增 `sliderStateMotion`(200ms EaseCSS) 与 `sliderDotStateMotion`(300ms EaseCSS)，替换 7 处 AnimateTo（单值 Slider 3 + RangeSlider 4）；目标/几何/语义不变，无新 API。
- **测试**：新增 `ant/uiux_slider_state_motion_test.go` 三测：hover track `(201,30)` R progress .900（旧 .825）；handle halo `(213,34)` .886（旧 .818）；dot `(378,30)` `.739` vs `EaseCSS(128/300)=.719`（旧 .348）；300ms 停帧。全 Slider/RangeSlider、ant、1556 golden（无变化）通过；探针 r88 已删。
- **边界**：只改曲线，RangeSlider 仅既有测试覆盖（未加像素曲线断言）；旧 backlog 不变；整体 goal active。

### Round 83：Segmented 分段 hover/pressed 200ms 过渡改 CSS ease（2026-12-26，goal round 83）

- **动效曲线对齐**：antd 6.7.2 `segmented/style/index.js:76-107` 的 item color 与 `::after` opacity/background-color 都是 200ms、未写 timing-function → CSS 默认 ease；只有 thumb transform/width 为显式 300ms EaseInOut。`ant/segmented.go` 新增 `segmentedItemColorMotion = ui.Animation{200ms, internal.EaseCSS}`，替换 item 的 `ui.Animate{internal.MotionMid(), Colors:true}`；时长/状态色/几何/选中逻辑/Wave 不变，thumb EaseAntdInOut 未动，无新 API。
- **测试**：新增 `ant/uiux_segmented_item_motion_test.go::TestUIUXSegmentedItemPressedCSSEase`（420×180，val=1，一/二/三）：hover 停稳后 Press→96ms 背景 R `240→219→217`，progress .913 vs `EaseCSS(.64)=.910`（旧 .826），300ms 停帧/终态 #d9d9d9。全 Segmented/ant、1556 golden（无变化）通过；探针 r87 已删。
- **边界**：只改 item Colors 曲线；thumb 300ms EaseInOut、container all200ms 与其余旧 backlog 不变；整体 goal active。

### Round 82：Radio 外环 hover 200ms 过渡改 CSS ease（2026-12-26，goal round 82）

- **动效曲线对齐**：antd 6.7.2 `radio/style/index.js:143-158` 的 `.ant-radio` 外环为 `transition: all 200ms`（未写 timing-function → CSS 默认 ease），内点另走 300ms EaseInOutCirc。`ant/checkbox.go` 新增 `radioRingColorMotion = ui.Animation{200ms, internal.EaseCSS}`，把 Radio 外环的 `ui.Animate` 从 `internal.MotionMid()`（200ms antd easeInOut）换为它；同一 Colors+Shadow 200ms、hover 目标/圆环几何/焦点/点击/波形不变，无新 API。
- **测试**：新增 `ant/uiux_radio_ring_motion_test.go::TestUIUXRadioRingHoverCSSEase`（360×140，val="b"，RadioGroup 甲/乙/丙）：未选「甲」hover 96ms 后环顶 `(31,25)` R `218→43→26`，progress .911 vs EaseCSS(.64)=.910（旧 .821）。全 Radio/Checkbox、ant、1556 golden（无变化）通过；探针 r86 已删。
- **边界**：只改 Radio 外环曲线；antd 选中 hover border transparent 的静态目标仍留边界；旧 backlog 不变；整体 goal active。

### Round 81：CardHoverable 200ms 阴影/边框过渡改 CSS ease（2026-12-26，goal round 81）

- **动效曲线对齐**：antd 6.7.2 `card/style/index.js:253-259` 的 `.ant-card-hoverable` 为 `transition: box-shadow 200ms, border-color 200ms`（未写 timing-function → CSS 默认 ease）。`ant/display.go` 新增 `cardHoverMotion = ui.Animation{200ms, internal.EaseCSS}`，把 CardHoverable 上 `internal.MotionMid()`（200ms antd easeInOut）换为它；仍是同一 Shadow+Colors 200ms，不改 hover 目标/阴影/布局/任意 API。
- **测试**：新增 `ant/uiux_card_hover_motion_test.go::TestUIUXCardHoverBorderCSSEase`（300×200）：初始扫描底边框 `#f0f0f0` 横线中点，Hover 96ms 后 `240→254→255`，progress .933 vs `EaseCSS(.64)=.910`（旧值 .80）；300ms 停帧、终态白、结束不再请求帧。全 Card/ant 通过；1556 golden 无变化；探针 r85 已删。
- **边界**：只改 CardHoverable 曲线；CardGrid/actions 等其它 Card transition 与全部旧 backlog 不变；整体 goal active。

### Round 80：Tour 关闭按钮绝对定位 + header 宽度 calc(100%−closeBtnSize)（2026-12-26，goal round 80）

- **布局对齐**：antd 6.7.2 `tour/style/index.js:65-79,96-102` 的 `.ant-tour-close` 为 `position:absolute; top/right=padding`，header 宽 `calc(100%-closeBtnSize)`。本库 Round79 后仍把 close 放 header Row（Title Grow + Close + Gap8），标题宽 448（panel 内宽478−close22−gap8），antd 应为456。`ant/feedback_more.go::Tour` 改为 header `MinHeight/PaddingEnd=closeSize`（22.000977，无 Gap），close 成为 panel 直接子级并加 `Position(Absolute), Top(t.Space(5)), Right(t.Space(5))`；MyGo padding-box 语义使上/右仍距21（边框1+padding20）。保留 RoleButton/焦点/键盘/点击/Wave 与 Round79 颜色/过渡；无新 API。
- **测试**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseAbsolutePositionAndHeaderWidth`（short「欢迎」/ long 31字）：标题宽 448→455.999（=panel.W−42−button.W）；close 距 panel 上/右均21；长标题高42.234换行后 close Y 仍等于标题 Y，不随 header 高度移动；panel H 保持156.00201/176.23538。全 Tour/ant 通过；1556 golden 无变化；探针 r84 已删。
- **边界**：只补 absolute 与 header width；未重写 Tour inner/header/body/footer padding 结构，未改定位/目标镂空及其它旧 backlog；整体 goal active。

### Round 79：Tour 关闭按钮对齐 antd（22×22 / colorIcon / #f0f0f0 hover / 200ms CSS ease）（2026-12-26，goal round 79）

- **静态与动效对齐**：antd 6.7.2 `tour/style/index.js:65-87,197-199` 的 `.ant-tour-close` 是 `closeBtnSize=fontSize×lineHeight≈22`、初始 `colorIcon`、hover `colorIconHover+colorBgTextHover`（#f0f0f0）、active `colorBgTextActive`（#d9d9d9）、`color/background-color 200ms`（默认 CSS ease）。本库此前复用 ButtonText/Small：24×24、初始正文深色、hover FillTertiary（#f5f5f5）、200ms easeInOut。`ant/feedback_more.go` 新增 `tourCloseColorMotion`（200ms EaseCSS）并在 Tour 关闭 Button 后置 `Style` 覆盖宽高（`t.FontSize*bodyLineHeight`）、TextTertiary、hover FillSecondary+Text、pressed Fill、Colors transition；保留 RoleButton/焦点/键盘/Wave/点击关闭，无新 API。
- **测试**：新增 `ant/uiux_tour_close_motion_test.go::TestUIUXTourCloseColorAndGeometry`：bounds 22.000977×22.001007；初始 minSum 435/bg #ffffff → hover 96ms 背景 R 255→241→240、minSum 435→141→117，progress .933 vs EaseCSS(.64)=.910（±.04），300ms 停帧；Press #ebebeb→…→#d9d9d9 停，CancelPress #e2e2e2→…→#f0f0f0 停。全 Tour/ant 通过；1556 golden 仅 4 张 feedback-12（Tour「引导文案」）因尺寸/初色预期变化并已重建；探针 r83 已删。
- **边界**：只对齐关闭按钮自身；仍在 header Row 流式布局（非 antd 绝对定位 top/right + header calc），页面/卡片高度收 2px；不改其它按钮/Tour 定位/目标镂空或旧 backlog（Upload picture.js hover、Menu 几何、Notification 容器高度、MyGo ghost、逐控件精致感等）；整体 goal active。

### Round 78：Tag 颜色过渡 200ms 改 CSS ease（含 Steps dot 几何边界更正）（2026-12-26，goal round 78）

- **动效曲线对齐**：antd 6.7.2 `tag/style/index.js:32,42-50` 的 `.ant-tag` 与 `.ant-tag-close-icon` 均为 `transition: all 200ms`（默认 CSS ease）。本库两处用 `internal.MotionMid()`（200ms antd motionEaseInOut），旧探针 96ms progress=.814（理论 .8205）。`ant/display.go` 新增 `tagColorMotion`（200ms EaseCSS）并替换两处 Animations；颜色/尺寸/GroupHover/Wave 等语义不变，无新 API。
- **测试/截图**：新增 `uiux_tag_close_motion_test.go::TestUIUXTagCloseHoverColorCSSEase`：360×120，关闭按钮 bounds `{71,26.5,16,16}`、最暗像素 (76,32)：R 156→78(mid)/70(final)，progress .907 vs `EaseCSS(.64)=.910`（旧 easeInOut .814）；300ms 停帧。全 Tag/Display1、全 ant、1556 golden（无变化）通过；docs/20 §86。
- **边界更正**：antd Steps dot active 只改未注册的 `--icon-size`，icon transition 列表不含 width/height；status.js 不改 transform/inset。dot 直径/几何瞬时在 antd 也如此，不是未迁项；§84.4/§85.4 已更正。

### Round 77：Steps titleBelow/dot 横向 overlay rail 300ms 过渡（Effect 重绘）（2026-12-26，goal round 77）

- **动效对齐**：antd 6.7.2 `steps/style/index.js:82-85` 的 `item-rail` 300ms transition（CSS ease）。本库 titleBelow/dot 横向 rail 用 `overlay.Draw` 画，颜色只取构建期 current，`cur.Set(1)` 时 `#bfbfbf` 一帧跳 `#1677ff`。`ant/steps.go` 让 Draw 读 `stepMotions[i].rail.Get()`，并加 `ui.Effect` 订阅 rail 的 AnimatedColor 后 `overlay.Repaint()`；dot 共用同一路径。几何/布局不变，无新 API。
- **测试/截图**：在 `uiux_steps_current_motion_test.go` 新增 `TestUIUXStepsTitleBelowRailColorTransition`：720×240，StepsTitleVertical，Process图标 `{120,24,32,32}`、rail 采样 `(247,40)`：`#bfbfbf→#b9bcc1→#88a8d4→#5290e8→#3283f5→#217bfb→#1878fe→#1677ff` 停帧，回程经中间色回 `#bfbfbf`。全 Steps/ant、1556 golden（无变化）通过；docs/20 §85。

### Round 76：Steps current 切换颜色 300ms 过渡（持久 stepMotion）（2026-12-26，goal round 76）

- **动效对齐**：antd 6.7.2 `steps/style/index.js:82-85` title/content/rail 与 `steps/style/icon.js:31-35` 图标 bg/border/color 均 300ms transition（CSS ease）。本库 current 变化会 `ui.Dynamic` 重建整段 Steps，状态色硬切。`ant/steps.go` 新增持久 `stepMotion`（每项 hovered 信号 + bg/border/fg/numFg/title/content/rail/dot AnimatedColor，hover 也并入 target），`stepsIconPalette` 提取共用配色；`stepsIcon`/`stepsTitle`/`stepsSection`/`stepsRail` 改读持久颜色，`stepsClickable` 用 `OnHover` 写持久 hovered 信号。无新公开 API，静态色/布局不变。
- **测试/截图**：新增 `uiux_steps_current_motion_test.go::TestUIUXStepsCurrentColorTransitions`（720×240，三步；current0→1→0）：title/content minSum 420→408→312→210→147→114→96→93；icon bg `#f5f5f5→…→#e6f4ff`；rail `#bfbfbf→…→#1677ff`；回程精确回初态。另有 `TestUIUXStepsOutlinedCurrentColorTransition`（icon minSum 573→396）。既有 hover 像素序列不变；全 Steps、全 ant、1556 golden（无变化）通过；docs/20 §84。

### Round 75：Table 展开箭头 300ms ease-out 旋转（持久 Animated angle）（2026-12-26，goal round 75）

- **动效对齐**：antd 6.7.2 `table/style/expand.js:62-87` 展开图标 `&::before, &::after` 为 `transition: transform 300ms ease-out`（CSS ease-out）。本库展开列此前在 `ui.Dynamic` 内按 expanded 切换 `Icon(Down)`/`Icon(Right)`，重建导致无法补间。`internal/motion.go` 新增 `EaseOutCSS`；`ant/table.go` 新增 `tableExpandArrowMotion`（300ms EaseOutCSS），在 Dynamic 外为每个分支行预建持久 `expandAngles[i] := ui.AnimateTo(expanded?90:0)`；箭头统一 Right + `style.Rotate(angle.Get())`（展开90°/折叠0°），label/toggle 语义不变。无新公开 API。
- **测试/截图**：新增 `uiux_table_expand_arrow_motion_test.go::TestUIUXTableExpandArrowRotation`：600×320，1父2子，RoleButton「展开行」bounds `{17,77.71631,32,32}`，扫内区 ink bbox：初始 `5×8` → 展开首帧 `6×8→6×7→7×7→8×7→8×6` 停（宽>高）；点「收起行」反向 `8×7→7×7→6×7→7×7→6×8` 回高>宽；子行出现/隐藏与 label 不变。全 Table 测试、全 ant、1556 golden（无变化）通过；docs/20 §83。

### Round 74：NumberInput 步进按钮 active 背景 200ms linear（handleActiveBg）（2026-12-26，goal round 74）

- **动效/状态色对齐**：antd 6.7.2 `input-number/style/index.js:146-166` 的 step action 为 `all 200ms linear`，`:active` 背景 `handleActiveBg`，`token.js:12` 定义其等于 `colorFillAlter`。本库步进按钮已有 200ms Linear Colors，但缺 `Pressed` 背景（按下后仍 hover 的 `#f5f5f5`）。`ant/input.go` battrs 补 `s.Pressed(s.Background(internal.FillAlter(t)))`；保留既有发现性简化（常显、hover SurfaceHover 背景+Text）与高度/步进语义，无新 API。
- **测试/截图**：新增 `uiux_numberinput_pressed_motion_test.go::TestUIUXNumberInputStepPressedBackgroundTransition`：360×180，step 按钮 bounds `{92,25,21,15}`，采点 `(b.X+4,b.Y+b.H/2)`。初始 `#ffffff`、hover 停稳 `#f5f5f5`；Press 首帧 `#f6f6f6→#f7f7f7→#f8f8f8→#f9f9f9→#fafafa` 停帧；CancelPress `#f9f9f9→#f8f8f8→#f6f6f6→#f5f5f5` 回 hover；value 保持 12。全 NumberInput、全 ant、1556 golden（无变化）通过；docs/20 §82。

### Round 73：Anchor 激活标题文字色 300ms 过渡（持久 AnimatedColor）（2026-12-26，goal round 73）

- **动效对齐**：antd 6.7.2 `anchor/style/index.js:29-42` 的 `.ant-anchor-link-title` 声明 `transition: all 300ms`（motionDurationSlow，缺省 CSS ease），normal colorText、active colorPrimary。本库 Anchor 条目在 `ui.Dynamic` 中随 active 重建，此前静态设置 fg 硬切；`ant/feedback_more.go` 新增 `anchorTitleMotion`（300ms EaseCSS），在条目循环持久作用域创建 `titleColor := ui.AnimateColorTo(active?Accent:Text)`，新建 Text 读取 `titleColor.Get()`。active 语义、墨水条、几何/点击不变，无新 API。
- **测试/截图**：新增 `uiux_anchor_title_motion_test.go::TestUIUXAnchorTitleColorTransitions`：500×240，Column padding16，三锚点。概览 rect `{32,21.76123,28,18.47754}`、设置 `{32,81.76123,28,18.47754}`；初始激活 396 / 未激活 93；点击设置后首帧 364/126 → 262/227 → 178/311 → 130/359 → 106/384 → 95/394 → 93/396 停帧，切回概览反向也有中间色并回 396/93。既有 Anchor 测试、全 ant、1556 golden（无变化）通过；docs/20 §81。

### Round 72：Drawer 关闭按钮图标 / 背景 200ms 过渡（hover + active）（2026-12-26，goal round 72）

- **动效/静态色对齐**：antd 6.7.2 `drawer/style/index.js:145-183` 的 `.ant-drawer-close` 声明 `transition: all 200ms`（motionDurationMid，缺省 CSS ease）；默认 colorIcon、hover colorIconHover / colorBgTextHover、active colorBgTextActive。本库 Drawer 关闭按钮此前图标固定 TextTertiary（hover 不变色）、背景硬切、无 active。`ant/drawer.go` 改为按钮 TextColor（TextTertiary）+ Hover TextColor（Palette.Text）/ Background（FillSecondary）+ Pressed Background（Fill(t)）并挂 200ms EaseCSS `Colors:true`；Close Icon 去掉固定 IconColor 继承按钮色。项目 36×36 触控尺寸/位置/Label/点击关闭不变，无新 API。
- **测试/截图**：新增 `uiux_drawer_close_motion_test.go::TestUIUXDrawerCloseHoverColorTransitions`：720×400、open=false→true 等入场停稳，RoleButton「关闭」bounds `{660,9.5,36,36}`；背景采样 `(b.X+3,cy)`、图标色 `uploadMinRGBSum`。初始 423 / `#ffffff`；hover 首帧 354/`#fcfcfc` → 192/`#f5f5f5` → 123/`#f1f1f1` → 96/`#f0f0f0` → 93/`#f0f0f0` 停帧；Pressed bg `#ebebeb→#e0e0e0→#dbdbdb→#d9d9d9` 停帧；CancelPress 后 `#e2e2e2→#ebebeb→#efefef→#f0f0f0`；移出 312/`#fafafa` → 390/`#fefefe` → 420/`#ffffff` → 423/`#ffffff` 回初始。全 Drawer 测试、全 ant、1556 golden（无变化）通过；docs/20 §80。

### Round 71：Modal 关闭按钮图标 / 背景 200ms 过渡（hover + active）（2026-12-26，goal round 71）

- **动效/静态色对齐**：antd 6.7.2 `modal/style/index.js:129-166` 的 `.ant-modal-close` 对 color 与 background-color 各声明 200ms（motionDurationMid，缺省 CSS ease）；默认 colorIcon、hover colorIconHover / colorBgTextHover、active colorBgTextActive。本库 Modal 关闭按钮此前图标固定 TextTertiary（hover 不变色）、背景硬切、无 active。`ant/feedback.go` 改为按钮 TextColor（TextTertiary）+ Hover TextColor（Palette.Text）/ Background（FillSecondary）+ Pressed Background（Fill(t)）并挂 200ms EaseCSS `Colors:true`；Close Icon 去掉固定 IconColor 继承按钮色。尺寸/位置/Label/点击关闭不变，无新 API。
- **测试/截图**：新增 `uiux_modal_close_motion_test.go::TestUIUXModalCloseHoverColorTransitions`：640×420、等入场停稳，RoleButton「关闭」bounds `{536,112,32,32}`；背景采样 `(b.X+3,cy)`、图标色 `uploadMinRGBSum`。初始 423 / `#ffffff`；hover 首帧 354/`#fcfcfc` → 192/`#f5f5f5` → 123/`#f1f1f1` → 96/`#f0f0f0` → 93/`#f0f0f0` 停帧；Pressed bg `#ebebeb→#e0e0e0→#dbdbdb→#d9d9d9` 停帧；CancelPress 后 `#e2e2e2→#ebebeb→#efefef→#f0f0f0`；移出 312/`#fafafa` → 390/`#fefefe` → 420/`#ffffff` → 423/`#ffffff` 回初始。全 Modal/Feedback 测试、全 ant、1556 golden（无变化）通过；docs/20 §79。

### Round 70：Typography 复制按钮 hover 颜色 300ms 过渡（2026-12-26，goal round 70）

- **动效对齐**：antd 6.7.2 `typography/style/index.js:51-76` 的复制/展开/编辑操作按钮共用 `style/index.js:145-165` 的 `operationUnit`，声明 `transition: all 300ms`（motionDurationSlow，缺省 CSS ease），hover `colorLink→colorLinkHover`。本库 `ant/typography.go` 的复制按钮此前 Hover/Pressed 颜色硬切；新增 `typographyActionMotion`（300ms EaseCSS），给 Copy / Check 的 ButtonBase 挂 `Colors:true`。三态色值、复制内容、3 秒成功计时、按钮尺寸/标签不变，无新 API。
- **测试/截图**：新增 `uiux_typography_action_motion_test.go::TestUIUXTypographyCopyHoverColorTransition`：480×120，RoleButton「复制」bounds `{168.66211,23.0005,16,16}`，用 `uploadMinRGBSum`：初始 `402`（colorLink）；hover 首帧 `417→464→502→524→535→540`（colorLinkHover）停帧；移出 `525→479→440→418→407→402` 回初始并停帧。全 Typography/Copy 测试、全 ant、1556 golden（无变化）通过；docs/20 §78。

### Round 69：Upload 列表操作图标 error 态颜色 300ms 过渡（2026-12-26，goal round 69）

- **动效/静态色对齐**：antd 6.7.2 `upload/style/list.js:49-51` 操作区 icon `transition: all 300ms`（缺省 CSS ease），`:85-89` error 态转 `colorError`。`ant/upload.go` 在 ForStore 行作用域创建持久 `actionColor := ui.AnimateColorTo(Error→Danger / 否则 TextMuted, 300ms EaseCSS)`；移除 Close Icon 改用 `s.TextColor(func(){ return actionColor.Get() })`，重建的 ui.Dynamic 子 Icon 仍承接同一补间。尺寸/Label/点击/disabled 语义不变，无新 API。
- **测试/截图**：新增 `uiux_upload_action_motion_test.go::TestUIUXUploadActionIconStatusColorTransition`：移除按钮 bounds `{552,159.12,20,20}`，初始 minSum 345；Error 350→387→428→453→464→471→472 停帧，Done 432→389→369→351→346→345 回初始。`extra-29`（缺口控件/上传状态）4 张 golden 更新为 error 移除图标 Danger（差异 21–40px 灰色→红），全 1556 通过；全 ant 通过；docs/20 §77。

### Round 68：Image preview 控制按钮 / 工具条 300ms 过渡（2026-12-26，goal round 68）

- **动效对齐**：antd 6.7.2 `image/style/index.js:191-224` 的 preview `singleBtn` `transition: all 300ms`（缺省 CSS ease）——关闭/上一个/下一个按钮 hover 背景 `colorBgMask@.1→.2`；`:306-323` 工具条 action hover 图标 opacity `.65→.85`。`ant/media.go` 新增 `imagePreviewMotion`；关闭按钮加 `Colors`，切换按钮加 `Colors+Opacity`（覆盖 atEnd opacity），底部工具图标与 1:1 Reset Text 加 `Opacity`。不改布局/切换/缩放/键盘/读屏，无新 API。
- **测试**：新增 `uiux_image_preview_motion_test.go::TestUIUXImagePreviewControlTransitions` 三段：关闭/下一个按钮背景 `#858585→#838383→#818181→#808080→#7f7f7f` 停帧、移出回 `#858585`；放大工具 `#c7c7c7→#c9c9c9→…→#dcdcdc` 停帧、移出回 `#c7c7c7`。全 ant、1556 golden（无变化）通过；docs/20 §76。

### Round 67：Upload 列表文件名状态色 300ms 过渡（2026-12-26，goal round 67）

- **动效对齐**：antd 6.7.2 `upload/style/list.js:37` 文件名 `transition: all 300ms`（缺省 CSS ease），error 态 `colorError`。本库文件名在 `ui.Dynamic` 中随 Status 重建，无法在子 Text 上保留过渡；改为在持久 ForStore 行上挂响应式 `s.TextColor(func())`（Error→Danger / disabled→TextDisabled / 否则 Text），删掉子 Text 的硬切 nameColor；新 Text 继承行上既有 300ms `Colors` 的补间文字色。无新 API、布局/Progress/删除语义不变。
- **测试**：新增 `uiux_upload_filename_motion_test.go::TestUIUXUploadFilenameStatusColorTransition`：文件名 rect `{52,159.88,492,18.48}`，初始 minSum 93；Done→Error 首帧 105→197→298→359→391→406→411 停帧；Error→Done 400→307→208→146→112→99→93 回初始。全 Upload 测试、全 ant、1556 golden（无变化）通过；docs/20 §75。

### Round 66：Breadcrumb 链接文字色 200ms 过渡（2026-12-26，goal round 66）

- **动效对齐**：antd 6.7.2 `breadcrumb/style/index.js:25-36` 的链接 `transition: color 200ms`（缺省 CSS ease）只过渡文字色，hover 背景 `colorBgTextHover` 是即时的。`ant/nav.go::Breadcrumbs` 把基础文字色移到 link 内的 content Row（`GroupHover(TextColor)` + 200ms `EaseCSS Colors`），link `.Group()` 且只保留 `Hover(Background)`；文字与图标颜色平滑，背景即时，布局/分隔符/菜单 hover/点击/读屏不变，无新 API。
- **测试**：新增 `uiux_breadcrumb_motion_test.go::TestUIUXBreadcrumbLinkColorTransition`：文字 rect `{24,24,28,18.48}`、link bounds `{20,24,36,18.48}`，纯背景点 (22,26) 首帧即 `#f0f0f0` 且不参与动画；文字 minSum `420→333→186→117→90→87` 停帧，移出 `159→315→390→417→420` 回初始；全 ant、1556 golden（无变化）通过；docs/20 §74。

### Round 65：Table 可排序表头背景 200ms 过渡（2026-12-26，goal round 65）

- **动效对齐**：antd 6.7.2 `table/style/index.js:91/142` 的表头格 `background-color 200ms ease`。给 `ant/table.go` 的 `col.Sortable` 表头 cellStyle（已有 `When(sorted→FillSecondary)` / `Hover(FillContent)`）追加 `ui.Animate{Animation: tableColorMotion(200ms EaseCSS), Colors:true}`；普通表头无状态色变化不额外挂动画，子级排序箭头 300ms sorter 颜色过渡保持不变。无新 API。
- **测试**：`uiux_table_hover_motion_test.go` 追加 `TestUIUXTableHeaderHoverColorTransition`：RoleColumnHeader「部门」bounds `{25,25,236.67,52.4}`，采样 (29,29) 初始 `#fafafa`；hover 首帧 `#f8f8f8→#f3f3f3→#f1f1f1→#f0f0f0` 停帧，移出 `#f2f2f2→#f7f7f7→#f9f9f9→#fafafa` 回初始；全 ant、1556 golden（无变化）通过；docs/20 §73。

### Round 64：PasswordInput 眼睛图标 hover 300ms 颜色过渡（2026-12-26，goal round 64）

- **动效对齐**：antd 6.7.2 `input/style/index.js:411-418` 的密码眼睛图标 `all 300ms`（缺省 CSS ease），hover `colorIcon → colorIconHover`（=colorText，本库 `Palette.Text`）。`ant/input.go::PasswordInput` 新增 eye hover 信号，Icon 的 TextColor 优先级改为 hover→Text / shown→Accent / 默认 TextTertiary，并追加 `ui.Animate{Animation: 300ms EaseCSS, Colors:true}`。保留「Eye+斜线+显示态主色」二态强化，不改点击/读屏名/几何，无新 API。
- **测试**：新增 `TestUIUXPasswordEyeHoverColorTransition`：眼睛按钮 bounds `{432,28,16,16}`，最深像素 RGB 和 `459→429→330→249→204→177→168` 停帧，移出 `195→294→375→420→447→456→459` 回初始；全 ant、1556 golden（无变化）通过；docs/20 §72。

### Round 63：AllowClear 清除图标 300ms 颜色过渡（2026-12-26，goal round 63）

- **动效对齐**：antd 6.7.2 `input/style/index.js:307-337 genAllowClearStyle` 的清除图标声明 `transition: color 300ms`（缺省 CSS ease），`colorTextQuaternary → hover colorIcon → active colorText`。本库共享 `ant/input.go::clearIcon()` 圆底 Box 的 Background 模拟 currentColor 圆叉，此前硬切；追加 `ui.Animate{Animation: 300ms EaseCSS, Colors:true}` 后 hover/pressed/移出平滑，覆盖共享的 TextInput / TextArea / NumberInput / Combobox / SelectSearch 等调用。布局/点击/清空语义不变，无新 API。
- **测试**：`uiux_input_focus_motion_test.go` 新增 `TestUIUXAllowClearIconHoverColorTransition`：清除按钮 bounds `{188,32,16,16}`，最深像素 RGB 和 `573→558→504→462→438→426→420` 停帧，移出 `435→489→531→555→567→573` 回初始；全 ant 与 1556 golden（无变化）通过；docs/20 §71。

### Round 62：Alert 关闭图标 hover 200ms 颜色过渡（2026-12-26，goal round 62）

- **动效对齐**：antd 6.7.2 `alert/style/index.js:170-175` 的关闭图标声明 `transition: color 200ms`（CSS 默认 ease），hover 从 `colorIcon` 转 `colorIconHover`。`ant/feedback.go::Alert` 的关闭 ButtonBase Style 追加 `ui.Animate{Animation: 200ms EaseCSS, Colors:true}`，子 Close Icon 继承色平滑；不改点击/退场 300ms alertMotion/布局，无新 API。
- **测试**：新增 `TestUIUXAlertCloseIconHoverColorTransition`：关闭按钮 bounds `{427,34.24,16,16}`，最深像素 RGB 和 `434→377→243→180→158→155` 停帧，移出 `212→343→409→431→434` 回初始；Alert 既有退场测试通过；1556 golden 无变化。`go test ./ant` 通过；docs/20 §70。

### Round 61：Select 选项 selected+active 底色对齐 controlItemBgActiveHover（2026-12-26，goal round 61）

- **静态色对齐**：关闭 §67.4。`ant/select.go` 新增 `selectOptionBackground`：Select/SelectGrouped/SelectOf 与 SelectMulti 的选项用 `s.Dynamic` 读取每项 `item.Focused()`，按 selected+active → `BgHoverColor(t,t.Accent)`（亮 `#bae0ff`/暗 `#15417e`）、selected → `#e6f4ff`、active → `#f5f5f5` 画底；SelectSearch 与 Combobox/Autocomplete 在已选分支把 `ComboboxBase` 的逐项 `s.Checked`（active 高亮）覆盖为 `BgHoverColor`。保留既有 300ms Colors，布局/键盘/选中语义不变，无新 API。
- **测试/截图**：新增 `TestUIUXSelectOptionSelectedActiveColor` 五段，实测打开即 selected+active、active 移开/移回与 300ms 中间色；20 张 Select golden（5 示例×4 主题）更新为 `controlItemBgActiveHover` 终态，全 1556 张通过。`go test ./ant` 通过；docs/20 §69。

### Round 60：FloatButton / BackTop hover 200ms 颜色过渡（2026-12-26，goal round 60）

- **动效对齐**：antd FloatButton 继承 Button 的 `color/background-color/border-color/box-shadow 200ms easeInOut` transition。`ant/feedback_more.go::FloatButton` attrs 追加与 Button 相同的 `ui.Animate{Animation: internal.MotionMid(), Colors:true, Shadow:true}`，修复漏挂；BackTop 包装自动继承。实底 primary 按钮 hover 背景 `#1677ff→…→#4096ff`，移出平滑回 `#1677ff`。尺寸/布局/交互/语义不变，无新 API。
- **测试**：新增 `ant/uiux_floatbutton_motion_test.go::TestUIUXFloatButtonHoverColorTransition` 两段（FloatButton、BackTop，均验证中间帧/终态/移出回程）。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §68。

### Round 59：Select 家族下拉选项 300ms 背景过渡（2026-12-26，goal round 59）

- **动效对齐**：`ant/select.go` 新增 `selectOptionColorMotion`（300ms `EaseCSS`，对齐 antd `select/style/dropdown.js:87` 的 option `background-color 300ms ease`），给 Select、SelectMulti、SelectSearch、Combobox/Autocomplete 四处 option 行追加 `ui.Transition{Colors:true}`：hover active 底淡入 `#f5f5f5`、programmatic selected 切换旧选中淡出、新选中淡入 `#e6f4ff` 停帧。布局/选中/键盘语义不变，无新 API。
- **测试/截图**：新增 `ant/uiux_select_option_motion_test.go::TestUIUXSelectOptionColorTransitions` 六段（四族 hover + 单/多选选中切换，含中间值断言）。三个 Autocomplete 示例的截图步骤 `wait:200` 落在新 transition 中间帧，`samples/golden_test.go:142-144` 延长到 400ms 后重渲染与旧基线字节一致；全 1556 golden 通过。`go test ./ant` 通过；docs/20 §67。

### Round 58：Upload picture-card「移除」提示 hover opacity 300ms 淡入（2026-12-26，goal round 58）

- **动效对齐**：`ant/upload.go` 已选 picture-card 的 fixed-slot「移除」Text Style 追加 `ui.Animate{Animation: uploadHoverColorMotion, Opacity:true}`（300ms EaseCSS），对齐 antd `upload/style/picture.js:157-170` actions hover opacity 0→1 的 `transition: all 300ms`；不再硬切，行高/占位/文本不变，无新 API。列表行移除按钮 opacity 在 antd 无 transition，故意不加。
- **测试**：`TestUIUXUploadHoverColorTransitions` 新增第五段 `picture_file_remove_text_fade`：最深像素 RGB 和 765（透明白底）→727→608→511→455→425→413→411（全显 Danger #ff4d4f）停帧；移出经中间值回 765。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §66。

### Round 57：Upload 已选 picture-card 文件格 hover 描边 300ms（2026-12-26，goal round 57）

- **动效对齐**：关闭 §63.4 边界。`ant/upload.go` 的已选 picture-card cell 保留 1px 透明边框占位与原 300ms EaseInOutCirc Enter/Exit Transition；描边改由绝对覆盖层 Box（Insets -1、`PassThrough`）独立挂 300ms EaseCSS `Colors`，状态描边（错误红实线/上传中虚线/灰实线）与 hover 主色 #1677ff 都随 300ms 补间。静态像素/布局不变，无新 API。
- **测试**：`TestUIUXUploadHoverColorTransitions` 新增第四段 `picture_file_border`（初始 `#d9d9d9→#c4cfdd→…→#1677ff` 停帧，移出回 `#d9d9d9`）；`TestUIUXMotionUploadPictureKeepsRow` 更新为等待合法描边色过渡后确认未重播 Enter。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §65。

### Round 56：ColorPicker trigger hover / 展开 200ms 颜色与阴影过渡（2026-12-26，goal round 56）

- **动效对齐**：`ant/media.go` 的 ColorPicker trigger 追加 `ui.Animate{Animation: 200ms EaseCSS, Colors:true, Shadow:true}`，对齐 antd `color-picker/style/index.js:203-213` 的 trigger `transition: all 200ms`：hover 描边 `#d9d9d9→…→#4096ff`（colorPrimaryHover）；展开时 2px 10% 光环从白淡入 `#e7f1ff`；展开态指针移出 hover 后描边 `#4096ff→…→#1677ff`（colorPrimary）。trigger 尺寸/圆角/点击/面板不变，无新 API。
- **测试**：新增 `ant/uiux_colorpicker_motion_test.go::TestUIUXColorPickerTriggerColorTransitions`，实测 hover 边框中间色、展开 shadow 中间帧、展开态移出 hover 的边框中间色，`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §64。

### Round 55：Upload 悬停 300ms 颜色过渡与 Dragger hover 色更正（2026-12-26，goal round 55）

- **动效对齐**：`ant/upload.go` 新增 `uploadHoverColorMotion`（300ms `EaseCSS`）：Dragger 上传区与 picture-card「+ 上传」格挂 `ui.Transition{Colors:true}`，hover 描边 `#d9d9d9→…→#4096ff`/`#1677ff` 平滑；Upload 列表行把 `Colors:true` 合入既有 300ms EaseCSS Enter/Exit Transition，hover 行底 `#ffffff→#f5f5f5` 平滑。对齐 antd upload/style/dragger.js:18、picture.js:103、list.js:27。
- **静态色更正**：Dragger hover 描边由 `s.Palette.Accent`（主色 #1677ff）改为 antd `colorPrimaryHover`（`HoverColor(t,t.Accent)` #4096ff）；picture-card 上传格保持主色 #1677ff 不变。无布局/点击语义变化，无新 API。
- **测试**：新增 `ant/uiux_upload_hover_motion_test.go::TestUIUXUploadHoverColorTransitions` 三段，实测边框/行底逐帧中间色与精确终态，并验证移出回原色、停帧。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §63。

### Round 54：TimeInput 时间格 200ms 背景过渡与 hover 静态色更正（2026-12-26，goal round 54）

- **动效对齐**：`ant/picker.go` 新增 `pickerCellColorMotion`（200ms `EaseCSS`），给 TimeInput HH/MM 选项 Box（`s.Dynamic` 选中/悬停背景）挂 `ui.Transition{Colors:true}`：按 ↓ 切换小时时旧选中淡出、新选中淡入，未选格 hover 平滑进入/离开。对齐 antd `date-picker/style/panel.js:478-497` 的 `background-color 200ms`。panel slide/滚动/选中语义不变，无新 API。
- **静态色更正**：核对 antd alias，`controlItemBgHover = colorFillTertiary #f5f5f5`（TimeInput 时间格 hover 与 Tree 节点行 hover），`colorBgTextHover = colorFillSecondary #f0f0f0`（Tree switcher hover）。TimeInput hover 由 `FillSecondary` 改 `SurfaceHover`；Tree 行/switcher 两个 hover 色（Round 51 写反）对调修正，两个 Tree 动画测试增加精确终态断言；§59 加更正注记。
- **测试**：新增 `ant/uiux_time_cell_motion_test.go::TestUIUXTimeInputCellColorTransitions`：按 ↓ 后 14 淡出 `e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff`，15 淡入 `ffffff→fdfeff→f1f9ff→eaf6ff→e7f4ff→e6f4ff`（滚动后重新取点）；未选 16 hover `ffffff→fdfdfd→f8f8f8→f6f6f6→f5f5f5`，移出回白。更正后的 Tree 行 `ffffff→f8f8f8→f6f6f6→f5f5f5`、switcher `ffffff→f4f4f4→f1f1f1→f0f0f0`。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §62。

### Round 53：Tree switcher 箭头 300ms 旋转过渡（2026-12-26，goal round 53）

- **动效对齐**：`ant/tree.go` 对齐 antd `tree/style/index.js:18-24,252-254`（switcher-icon svg `transform 300ms`，折叠 rotate -90°）。删除 `ui.Dynamic` 在 `Right`/`Down` 图标间硬换，改为常驻同一枚 `Right` 图标：折叠 `s.Rotate(0)`、展开 `s.Rotate(90)`，新增 `treeSwitcherArrowMotion`（300ms `EaseCSS`）+ `Pose` 过渡；同一元素连续旋转可逆，switcher 命中区/行高/展开选择语义不变，无新导出 API。展开态静态字形变为 Right 旋转 90°，仅箭头抗锯齿像素与旧 Down 有差。
- **测试/基线**：新增 `ant/uiux_tree_arrow_motion_test.go::TestUIUXTreeSwitcherArrowRotation`（折叠/展开双向 100ms 中间帧、300ms 停帧、展开后逐像素回初始）。`TestControlScreenshots` 初次报 4 个 Tree 示例×4 主题共 16 张 golden 不一致，diff 32–105 px/张且仅在箭头槽；目检后更新 `extra-01/25/26/45` 的新基线，复跑全 1556 张通过。docs/20 §61。

### Round 52：Transfer 列表项状态色 300ms 过渡与已选 hover 底色修正（2026-12-26，goal round 52）

- **动效/视觉对齐**：`ant/transfer.go` 新增 `transferItemColorMotion`（300ms `EaseCSS`，对齐 antd `transfer/style/index.js:175` list-content-item `transition: all 300ms`），列表行挂 `ui.Transition{Colors:true}`：未选 hover 白→`#f5f5f5` SurfaceHover、勾选白→`#e6f4ff` SelectionBg、取消回白均平滑过渡。同时修正已选行 hover 底色：按 antd `:202-204` 由保持 `SelectionBg` 改为 `controlItemBgActiveHover`（`BgHoverColor(t,t.Accent)`，亮色 `#bae0ff`），与 Table 选中 hover 同源。布局/复选框/搜索/移动语义不变，无新导出 API。
- **测试**：新增 `ant/uiux_transfer_motion_test.go::TestUIUXTransferListItemColorTransitions`，量得 hover `ffffff→fefefe→fbfbfb→f8f8f8→f6f6f6→f5f5f5`、勾选 `fcfeff→f4faff→edf7ff→e9f5ff→e7f4ff→e6f4ff`、取消回白、已选 hover `e6f4ff→e1f2ff→d2ebff→c6e6ff→bfe2ff→bce1ff→bae0ff` 并移出回 `e6f4ff`，各段停帧。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §60。

### Round 51：Tree 节点悬停/选中与 switcher 悬停颜色过渡（2026-12-26，goal round 51）

- **动效对齐**：`ant/tree.go` 对齐 antd `tree/style/index.js`：新增 `treeNodeColorMotion`（200ms `EaseCSS`）并给节点整行行悬停底色与标题选中胶囊背景挂 `ui.Transition{Colors:true}`，新增 `treeSwitcherColorMotion`（300ms `EaseCSS`）并给 switcher 的 `SurfaceHover` 悬停底挂同过渡。点击/程序切换 `TreeSelected` 时旧/新胶囊同步淡出淡入；布局、缩进、展开/选中语义不变，无新导出 API。箭头旋转与树根背景等其它 `transition: all` 属性未迁。
- **测试**：新增 `ant/uiux_tree_motion_test.go` 两组：行 hover `ffffff→fcfcfc→f5f5f5→f1f1f1→f0f0f0`（FillSecondary）并停帧；选中胶囊 `e6f4ff→e8f5ff→f4faff→fbfdff→feffff→ffffff` / `ffffff→eff0f1→eaf2f8→e8f4fd→e7f4ff→e6f4ff`；switcher 悬停经中间色到 `f5f5f5`（SurfaceHover），移出精确回白。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §59。

### Round 50：Table 数据行悬停底色 200ms 过渡（2026-12-26，goal round 50）

- **动效对齐**：`ant/table.go` 新增包级 `tableColorMotion`（200ms `EaseCSS`）并给普通数据行与限高 `ui.List` 虚拟化行挂 `ui.Transition{Colors:true}`；行 hover 白底 `#ffffff`→FillAlter `#fafafa` 再移出平滑回白，选中行底色变化也随行过渡。布局/分隔线/选择/排序逻辑不变；无新导出 API。
- **测试**：新增 `ant/uiux_table_hover_motion_test.go::TestUIUXTableRowHoverColorTransition`（采样 `ffffff→fefefe→fcfcfc→fafafa` 与回程 `fbfbfb→fdfdfd→ffffff`，帧请求后停稳）；既有 `TestTableRowHoverMatchesHeaderFill` 改为等 200ms 后比终态。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §58。

### Round 49：Steps 可点击悬停反馈 300ms 颜色过渡（2026-12-26，goal round 49）

- **动效对齐**：`ant/steps.go` 新增包级 `stepColorMotion`（300ms `EaseCSS`，对齐 antd `transition: all 300ms` 缺省 ease）；可点击非当前步骤 hover 时，图标背景/描边、编号文字、title/content 颜色由 `GroupHover` 硬切改为 `Transition.Colors` 300ms 插值并平滑恢复。Wave、布局、disabled/active 语义不变；仅 hover 路径，`current` 变化仍整段重建即时切换。无新导出 API。
- **测试**：新增 `ant/uiux_steps_motion_test.go::TestUIUXStepsHoverColorTransition`，采样标题 `8c8c8c→898d90→7c8ea4→6292cc→4495f8→4096ff`、图标底 `f5f5f5→e9f1f7→d4e9fb→bde1fe→bae0ff`，移出 16ms 中间态并最终回初始色停帧；`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §57。

### Round 48：Form 校验说明 Enter/Exit 100ms 动效（2026-12-26，goal round 48）

- **动效对齐**：`ant/form.go::FormItem` 的动态错误/帮助文案按 antd `form/style/explain.js` 的 100ms `EaseAntdInOut` 接入 `Transition{Opacity, Pose}` + Enter/Exit `Collapse+Opacity+translateY(-5px)`：错误出现撑开高度并落位、修正后收起，help 与错误互相让位/回位。`RoleAlert` live region、touched 门控、Description 关联与 Invalid 描边不变，无新导出 API；静态错误/帮助固定文案仍即时显示。
- **测试**：新增 `ant/uiux_form_explain_motion_test.go` 两组（无 help 的高度 90.48→91.19→106.76→110.32 与退出回 90.48；help 交换时 y 92.93→84.42→82.48，help 回位 82.48）并验证中间态、停帧。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §56。

### Round 47：Cascader 同列 active 高亮路径也走 200ms 过渡（2026-12-26，goal round 47）

- **动效对齐**：消除上轮 active 边界。`ant/cascader.go` 的列由 `ui.Dynamic` 整列重建改为 `ui.For` 按「层级 + 父级下标前缀」keyed 保留（`cascadeColumn` / `cascadeColumns` / `renderCascadeColumn`）：同列 ↑/↓ 移动 active 只更新 `style.Dynamic` 的底色与 dynamic `FontWeight`，旧项选中底淡出、新项淡入各有 200ms `EaseCSS` 插值；列右 1px 分隔线也随有无下一列动态切换。下钻/换分支仍按前缀更换列；悬停、点击、disabled、键盘语义与布局不变。无新导出 API。
- **测试**：`ant/uiux_cascader_motion_test.go` 新增 `TestUIUXCascaderActivePathColorTransition`：Tab+↓ 打开高亮浙江→再↓到广东，断言旧项蓝底进入中间态并回白、新项白底进入中间态并到蓝底、逐帧请求、200ms 停稳；原 hover 测试提取 `cascaderOptionPoint` 复用。探针 `e6f4ff→ebf6ff→f7fcff→ffffff` / `ffffff→fafdff→eef7ff→e6f4ff`；`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §55（并更正 §54 边界）。

### Round 46：Cascader 选项悬停背景 200ms 过渡（2026-12-26，goal round 46）

- **动效对齐**：`ant/cascader.go::renderCascaderColumns` 候选项按 antd `cascader/style/columns.js:56-68` 的 `transition: all 200ms` 加 `ui.Transition{Animation: 200ms EaseCSS, Colors: true}`；悬停背景从硬切改为逐帧插值、200ms 后停稳，移出平滑回白。仅背景色动画，布局/圆角/文字/禁用逻辑不变，无新导出 API。active 路径切换仍随 `ui.Dynamic` 整列重建即时切换（未对齐边界）。
- **测试**：新增 `ant/uiux_cascader_motion_test.go::TestUIUXCascaderOptionHoverColorTransition`，像素断言初始白、悬停首帧/32ms 中间态、`#f5f5f5` 稳定、移出中间态与回白及停帧；`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §54。

### Round 45：Mentions 候选行背景色 300ms ease 过渡（2026-12-26，goal round 45）

- **动效对齐**：`ant/feedback_more.go::Mentions` 的候选行按 antd `mentions/style/index.js:54-68` 的 `transition: background-color 300ms ease` 加入 `ui.Animate(&ui.Transition{Animation: 300ms EaseCSS, Colors: true})`；键盘 ↑/↓ 高亮切换与鼠标悬停不再硬切，逐帧插值 300ms 后停稳。高亮语义仍即时更新，无新导出 API，初始候选外观与 golden 不变。
- **测试**：新增 `ant/uiux_mentions_motion_test.go::TestUIUXMentionsOptionColorTransition`，像素断言起/终/按键后/48ms 中间色不同且 `FrameRequested` 后停稳；探针记录选中蓝 `#e6f4ff → e9f5ff → f4faff → fefeff → ffffff`、hover `ffffff → fefefe → f4f4f4 → f0f0f0`。`go test ./ant`、`TestControlScreenshots`（1556 无变化）通过；docs/20 §53。

### Round 44：Alert 关闭退场同步收束上下内边距（2026-12-26，goal round 44）

- **动效对齐**：`ant/feedback.go::Alert` 的关闭不再只由 `style.Exit(Collapse, Opacity)` 裁盒/淡出。改为 `closing` 信号驱动的原地退场：300ms `EaseInOutCirc` 同时动画 MyGo Collapse 高度、透明度和 `ui.Animated` 的上下内边距（默认 8→0px、with-description 20→0px），退场结束才从 `ui.Show` 分支移除；`AccessHidden(closing)` 当帧脱离无障碍树，重复点击不重复回调；ReduceMotion 立即移除不请求帧。不新增导出 API，不改左右内边距；初始渲染与旧 golden 完全一致（无 golden 变化）。
- **测试/示例**：新增 `ant/uiux_alert_exit_motion_test.go`（默认/with-description 的退场中间帧、无障碍即时隐藏、单次 OnClose、ReduceMotion 静态），`TestAlertVariantsAndClose` 改为 300ms 后消失；`AlertDescDemo` 与 `AlertNoIconCloseDemo` 把 `hidden.Set(true)` 延后到 300ms，避免父级同步卸载截断示例退场；新增 `samples/feedback/alert_close_motion_test.go` 验证两示例退场到占位文案的完整过程。docs/20 §52。

### Round 43：Progress Circle 状态图标按 antd fontSize/fontSizeSM 比例（2026-12-26，goal round 43）

- **细节对齐**：`progressCircleIconSize` 由与中心文字同字号改为 antd `circleIconFontSize = fontSize/fontSizeSM em` 的倍率（`t.FontSize/internal.MinFont(12)`）：默认24中心字号→图标请求28 DIP（实测像素盒22×18，原20×16），Small15→17.5 DIP（14×12，原11×10），紧凑/自定义直径同比例。文字、线形徽标、布局不变；无新导出 API。
- **测试/基线**：`TestUIUXProgressSizeStatusIcons` Circle 子测改为固定像素外接框22×18 / 14×12；重拍目检 `feedback-05` 亮暗标准紧凑4张 golden（成功勾/失败叉不压圆、不裁切），总数1556；docs/20 §51，更新 §39.1/§47.4 旧图标边界。

### Round 42：BorderBeam 旋转流光描边（2026-12-26，goal round 42）

- **动效/精致感**：`ant/feedback_more.go::BorderBeam` 从静态 conic 渐变改为每3秒一圈的线性顺时针旋转（`ui.Loop` 相位 → `style.Dynamic` 的 `ConicGradient.Angle`），保留原三条主题色 stops、描边/圆角/布局；`ReduceMotion` 退回原静态渐变且不请求帧。无新导出 API、无 API 变化。
- **测试/示例/基线**：`TestBorderBeamRenders` 改为验证 750ms 像素变化、继续请求帧与 ReduceMotion 静态；在两个 BorderBeam 示例的 typography/golden/animated 无限动画白名单登记；示例 Description 与独立页正文写明旋转；重拍目检 `display-15`、`display-58` 亮暗标准紧凑8张 golden（正文换行无裁切），总数仍1556。docs/20 §50。

### Round 41：Sidebar SubMenu 标题箭头纵向翻转动效（2026-12-26，goal round 41）

- **动效对齐**：`ant/sidebar.go::SidebarSection` 的 inline SubMenu 箭头由瞬换 Up/Down 改为 300ms `MotionSlow` 纵向翻转（`ui.Animated` + `s.ScaleY`，视觉等价 antd 两笔画 ∨→横线→∧ 的 motion）。切换时先镜像当前 ScaleY 再回1，保留既有 Up/Down 终态像素；ReduceMotion 直接到终态。不新增导出 API，无 golden 变化。
- **测试**：`ant/uiux_menu_submenu_motion_test.go` 增 `TestUIUXSidebarSubmenuArrowFlipMotion`（96ms 中段不同于起终态、300ms 后停稳、收起终态逐像素还原）；更新展开/收起主测试等箭头额外100ms结束。离屏预览目检后已删临时测试；全量测试与门禁通过。docs/20 §49。

### Round 40：Sidebar inline SubMenu 展开/收起高度与透明度动效（2026-12-26，goal round 40）

- **动效对齐**：`ant/sidebar.go::SidebarSection` 的可折叠/受控子项区不再 `Hidden` 硬切；按 antd `motion-collapse` 以 200ms `motionEaseInOut` 同时过渡 Height 与 Opacity。高度用显式 `ui.Animated` + 动态 `s.Px`，Opacity 走 MyGo Transition；子项区持久挂载保留嵌套展开状态。收起完成后或 ReduceMotion 才 Hidden（延迟退出时取消/清理 timer）；首次受控展开首帧 Auto 直接全高，不做假入场；已停稳父级下嵌套展开即时跟随。无新导出 API，无 golden 变化。
- **测试/证据**：新增 `ant/uiux_menu_submenu_motion_test.go` 四组：底部条目展开44→124与收起124→44的多个中间帧/S形缓动/终态文本消失、嵌套分区展开状态保留、ReduceMotion 无中间几何即时隐藏、快速重开取消 hideTimer。`go test ./ant`、samples 截图回归通过；离屏预览目检中间帧。docs/20 §48。

### Round 39：Progress 数值/数组 size 与圆环几何校正（2026-12-26，goal round 39）

- **尺寸/视觉对齐**：新增 `ProgressSizeDIP(dip)` 与 `ProgressSizePairDIP(width,height)`。数值 size 对 Line 同时给总宽/轨道高、对 Steps 给每段宽高、对 Circle 给直径；Pair 对 Line 给总宽/轨道高、对 Steps 给每段宽/段高（width≤0 沿用默认/填充、height≤0 回退 ProgressHeight），Circle 按上游用法 warning 忽略。尺寸选项与 `ProgressSize` 共用槽、后调用者覆盖；显式数值高度优先于 ProgressHeight。同步校正 Circle 几何：线宽按 antd/rc-progress 的 `max(3,D×.06)` DIP（默认120=7.2、Small60=3.6，修正旧固定6 DIP），中心字号取整 `D×.15+6` 并随紧凑直径缩放，直径≤20 隐藏中心文字/图标（无上游 Tooltip）。`api/ant.txt` 重生。
- **测试/示例**：`ant/uiux_progress_size_dip_test.go` 三组覆盖 Line/Steps 宽高、覆盖顺序、Circle 默认/数值等价、D44/D200 线宽3/12、D20 隐藏文字与紧凑90等价。ProgressDemo 增加 96 圆环、220×12 线形与 12×6 Steps 的示例行，Description 更新；重拍并目检 feedback-04/05/28 的亮暗×标准紧凑共12张 golden（04 高度576→704，总数仍1556）。docs/20 §47，并纠正 §39.1 的旧线宽结论。

### Round 38：ant-mobile loadingContent 自定义加载内容（2026-12-26，goal round 38）

- **交互/内容对齐**：新增 `PickerLoadingContent`、`DatePickerLoadingContent`、`CascadeLoadingContent`（分别返回 Picker/DatePicker/Cascade Option），在 loading 容器中调用一次 `func() ui.Element` 内容闭包并取代默认 SpinLoading；nil 保持默认 32×32 SpinLoading，容器尺寸/240 高居中布局、头部确定禁用/取消与滚轮隐藏语义不变；loading=false 时不调用闭包。滚轮型 CascadePicker/CascadePickerViewWith 使用自定义内容；Cascader/CascaderViewWith 上游无 loadingContent，忽略闭包并保持 Skeleton。`api/ant-mobile.txt` 重生。
- **测试/示例**：`ant-mobile/uiux_picker_family_loading_test.go` 增四组（PickerView/Picker、DatePicker/DatePickerView、CascadePicker/CascadePickerViewWith 与 CascaderView 忽略、不 loading 时不调用）；PickerViewDemo/DatePickerViewDemo 的自定义内容示例与 Description 更新；无 golden 变化。docs/20 §46。

### Round 37：ant-mobile DatePicker / Cascade 系列 loading 状态（2026-12-26，goal round 37）

- **交互对齐**：新增 `DatePickerLoading(bool)` 与 `CascadeLoading(bool)`（各自 Option 类型，默认 false）。DatePicker/DatePickerView、CascadePicker/CascadePickerViewWith 继承 Picker/PickerView 的 loading：弹层确定 40% 透明度+禁用+点击不写回或关闭，取消仍可用，SpinLoading 居中替换滚轮；CascadePickerViewWith 早返回不改 selected。Cascader/CascaderViewWith 的 CascadeLoading 用 Tabs 保留 + 4 行动画 Skeleton（80/80/90/60%×18，padding16/12），Cascader 的确定不改上游的可点语义。Picker/PickerView 抽共用 loading view/body。`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_picker_family_loading_test.go` 八组（DatePicker 标题/禁用确定/取消、false 回归、DatePickerView、CascadePicker 确认/取消及 bottom Popup 中心、CascadePickerView、false 回归、CascaderView Skeleton 像素扫光、Cascader loading 头部确定仍可点）；四个 demos 增加载示例并同步描述；无 golden 变化。仍未暴露 `loadingContent`，详见 docs/20 §45。

### Round 36：Progress Circle 的 conic 渐变 strokeColor（2026-12-26，goal round 36）

- **视觉对齐**：`ProgressStrokeGradient(ui.LinearGradient)` 现也作用于连续 Circle：Stops/From-To 按整圈 conic 从圆顶 0° 顺时针取色（Angle 对圆环无效、Oklab 跟随输入），并以 arc 包围盒换算整圈圆心比例，修复残缺弧的 MyGo 渐变中心偏移；渐变弧切换 antd 的 butt 线帽。ProgressValue 300ms 弧长扩展仍按整圈相位露色。Steps 忽略、ProgressSuccess 双弧与带 alpha 的 linear 底层未纳入，仍属边界。无新增导出 API。
- **测试/示例**：扩展 `ant/uiux_progress_gradient_test.go` 三组 Circle 用例（50% 弧红/绿/蓝采样、butt 左界 x=84、25→70 动态整圈相位、Success 边界）；ProgressDemo 末行改线形+圆环共用紫→青渐变并加说明，`feedback-04-*` 四张 golden 更新 480×576（1556 不变）；docs/20 §44。

### Round 35：Progress 连续线形渐变 strokeColor（2026-12-26，goal round 35）

- **视觉对齐**：新增 `ProgressStrokeGradient(ui.LinearGradient)`（`ProgressOption`）。连续 Line 的填充以 `ui.GradientFill` 画线性渐变（Angle 90 即 antd 默认 to right），Stops 优先于 From/To、缺省回退主题 Accent、复制 Stops；与单色/数组色共用槽并后调用者覆盖。渐变以填充块自身宽度铺色且随 ProgressValue 300ms 宽度重算；inner 取首个渐变色判 indicator-bright；Steps 按 antd strokeColorNotGradient 忽略渐变。默认外观不变，`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_gradient_test.go` 六组（40% 端点/插值像素、Stops 复制、25→75 动态相对宽度、覆盖/Steps 忽略/Circle 边界/缺省回退、浅绿 inner 深字）；ProgressDemo 末尾加紫→青 68% 渐变，`feedback-04-*` 四张 golden 更新为 480×472（1556 不变）。Circle 渐变与数值 size 仍未做，详见 docs/20 §43。

### Round 34：ant-mobile Popup closeOnSwipe 手势关闭（2026-12-26，goal round 34）

- **交互对齐**：新增 `PopupCloseOnSwipe(bool)`（`PopupOption`，默认 false）。按 antd-mobile 5.43.0 popup.js / @use-gesture 默认 swipe 阈值，bottom 向下、top 向上在 <250ms 内纵移 >50 DIP 且均速 >0.5 DIP/ms 的快速轻扫会调用 PopupOnClose 并关闭 open；反向、横向、过短/过慢/取消、左右与 CenterPopup 不关闭。不跟手拖动，点内容按钮仍正常。`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_popup_swipe_test.go` 四组（10 方向用例、严格 50/250/0.5 阈值与 PointerCancel、鼠标拖动、内容按钮点击回归）。PopupDemo 底部弹层启用轻扫并加提示，Description 同步；无 golden 更新。仍保留滚动嵌套优先级与近似速度等边界，详见 docs/20 §42。

### Round 33：ant-mobile Picker / PickerView loading 状态（2026-12-26，goal round 33）

- **交互对齐**：新增 `PickerLoading(bool)`（`PickerOption`）。PickerView loading 用宽100%×240、主题背景居中的 32×32 `SpinLoading` 替换滚轮、选项与遮罩；Picker 保留取消/标题/确定，确定 40% 不透明度 + 禁用 + 点击早退（不写回、不触发 onSelect/onClose），取消仍可用；false 保持原滚轮与确定行为。不暴露 antd-mobile 的 `loadingContent` 自定义节点，`api/ant-mobile.txt` 重生。
- **测试/示例**：新增 `ant-mobile/uiux_picker_loading_test.go` 三组（PickerView 居中32×32、选项消失/selected不变；Picker 确定禁用与取消成功；false 原路径回归）；`PickerViewDemo` 加加载态示例并同步 Description。移动 golden 自有8张 shots 未变（该示例不入镜），桌面 golden 总数1556不变。仍保留 Popup closeOnSwipe 等旧 backlog，详见 docs/20 §41。

### Round 32：Progress Steps 的逐段 strokeColor 数组（2026-12-26，goal round 32）

- **颜色对齐**：新增 `ProgressStrokeColors([]style.Color)`，覆盖 antd `strokeColor: string[]` 的 Steps 用法：第 i 个点亮段用 colors[i]，短数组/零值项回退默认状态色，未点亮段仍用 rail；空数组恢复状态色。Line/Circle 按 antd strokeColorNotArray 只取首项；与 ProgressStrokeColor 共用槽、后调用者覆盖；复制切片；动态 300ms 颜色过渡继续沿用。未改默认外观。
- **测试/示例**：新增 `ant/uiux_progress_colors_array_test.go`（三组：Steps 五色顺序/回退/覆盖顺序/切片复制，Line+Circle 首色与单色逐像素一致）；ProgressDemo 加五色 Steps 行，`feedback-04-*`四张 golden 更新（高度440，基线1556不变），`api/ant.txt` 重生。渐变对象与数值/数组 size 仍未做；详见 docs/20 §40。

### Round 31：Progress 预设尺寸（2026-12-26，goal round 31）

- **尺寸对齐**：新增 `ProgressSize(SizeKind)` 的 antd `small` 预设。Line 高6px/百分比字号12；Steps 段宽2×高8（gap仍2）；Circle 直径60、中心字号15；线形成功/失败徽标14→12；Circle中心状态图标默认24→Small15（保留既有默认像素）。Middle/零值、Large/未知回退默认；显式 `ProgressHeight` 仍优先级更高。无默认档视觉变化，`api/ant.txt` 重生。
- **测试/示例**：新增 `ant/uiux_progress_size_test.go`（像素测6/8高、14/2段宽、120/60直径、字号比例、状态图标与默认逐像素一致）；ProgressDemo 末尾展示 Small 圆/线/Steps，`feedback-04-*` 四张 golden 更新（1556不变）。完整 size 的数值/数组形式与渐变/数组 strokeColor 仍未做；详见 docs/20 §39。

### Round 30：Notification 16px 悬停桥与 stack 列表级暂停（2026-12-26，goal round 30）

- **交互对齐**：按 antd 6.7.2 `notification.js:62-68` 给通知卡加透明 `::after` 等价悬停桥（卡片上方 `t.Space(4)`：标准16px、紧凑12px，随 clip/transform 裁切），指针滑过卡片上方空隙不再中断悬停。
- **计时语义**：按 rc-notification 2.1.1 `listHovering`/`forcedHovering`，默认 stack 下悬停任一通知暂停全部启用 `pauseOnHover` 的计时器；`pauseOnHover=false` 的卡照常计时，`NotificationStack(false)` 只暂停指针所在卡。`Context.Post` 延后一拍再续跑，避免卡间移动时瞬时恢复；新卡在已悬停列表中打开时从首帧暂停，并保持既有的 Action 重开整轮计时。无 API 变化。
- **测试**：新增 `ant/uiux_notification_hover_bridge_test.go` 四组用例（桥内暂停/桥上边界续跑、两卡列表级暂停、PauseOnHover 三组合、stack=false 局部暂停）；全部既有 Notification 测试与 `go test ./ant -count=1` 通过。列表内容容器的 600ms 高度过渡（200ms delay）尚未做；详见 docs/20 §38。

### Round 29：Pagination 三档尺寸与紧凑 Small 输入框描边（2026-12-26，goal round 29）

- **功能对齐**：新增 `PaginationSize(SizeKind)`。Small=页码/箭头/省略号24×24、项间距4、options MarginStart 2、快跳框44×24、每页条数 Select高24；Middle/零值=32/8/16/50×32/32；Large=40/12/16/50×40/40。数字均经 `t.Space` 随密度缩放；`pagerEllipsis` 接 itemSize，Table footer 仍固定中档。字号/圆角不变。`api/ant.txt` 重生。
- **修复**：紧凑密度 Small TextInput（18px外框、16px内容区）的 `Height(Fill)` 自然行高溢出会盖住上下描边；仅在 `ControlHeight−2 < FontSize×1.5` 时显式设为内容高（同 NumberInput 规则），标准档与紧凑中/大档不变。Paginator 快捷输入框因此在紧凑下四边完整。
- **测试/示例**：新增 `ant/uiux_pagination_size_test.go`（三档逐项几何/像素外框/间距/Select/键盘，归一化，紧凑 Small）与 `TestUIUXTextInputFrameAllDensities`；PaginationOptionsDemo 增加 Small/Large 两条，`nav-06-*` 四张 golden 更新；受 TextInput 修复影响另更新 `input-04/14/31/60` 的8张紧凑档（逐像素 diff 只在小号输入框上下描边带）。本轮累计12张 golden 更新（总数1556不变）。另纠正：Alert 高度+透明度退场已存在，剩 padding/margin 收束，见 docs/20 §37.1。

### Round 28：Menu / Sidebar / Dropdown 的 300ms 颜色过渡（2026-12-26，goal round 28）

- **动效对齐**：antd Menu 的 item/submenu-title 背景/边框/文字图标颜色为 300ms CSS ease（仅 padding 等几何用 EaseInOut）。新增包内 `menuColorMotion`（300ms EaseCSS），接入 `sidebarItem`、可折叠 `SidebarSection` 标题及复用同一 `dropdownMenu` 的 Dropdown/Breadcrumb/Transfer 菜单行（`ui.Animate Colors:true`）；选中切换、hover/pressed/危险项 hover 不再硬切。无 API/静态外观变化。
- **测试**：新增 `ant/uiux_menu_motion_test.go`：Sidebar 新旧项 96ms 进度 .560 vs EaseCSS(.32)=.552、文字 minG 119→70→31、288ms仍动/304ms停；折叠标题 hover 中间色；Dropdown 普通项 .600、危险项 .551、危险 pressed .565。既有 ant 相关测试全部通过。详见 docs/20 §36。

### Round 27：Input / NumberInput 焦点边框与步进按钮过渡（2026-12-25，goal round 27）

- **动效对齐**：antd Input 是 `transition: all .2s`（CSS ease，非 motionEaseInOut），InputNumber 继承该框过渡且 action 为 `.2s linear`。`inputFrame` 由 `MotionMid()`（EaseInOut）改为 200ms `internal.EaseCSS`；`NumberInput` 外框补 200ms EaseCSS 的 Colors+Shadow Transition（点击聚焦时 1px 状态色边+2px 光环不再硬切）；步进按钮加 200ms `ui.Linear`+Colors 过渡。无 API / 静态外观变化。
- **测试**：新增 `ant/uiux_input_focus_motion_test.go`：TextInput+NumberInput 聚焦 96ms 边框进度 .779 vs CSS ease .782、光环中间态、192ms仍动/208ms停；NumberInput hover 进/出同曲线；步进按钮 hover 96ms .500 vs linear .48。既有 Input/Select/Form 回归通过。详见 docs/20 §35。

### Round 26：Toast spring 淡入淡出与视口居中（2026-12-25，goal round 26）

- **移动端动效对齐**：`ant-mobile.Toast` 根节点接入与 antd-mobile 5.43.0 Mask 同参的 `maskSpring`（mass1/stiffness250/damping30/precision.01）及 `Enter/Exit Opacity(0)`，`ui.For` Exit 保留 ghost 至 spring rest 后卸载；此前显示/清空均一帧硬切。无公开 API 变化，`api/ant-mobile.txt` 不变。
- **修复定位与点击穿透**：Toast 视口补 `Width(Fill)/Height(Fill)`。此前只设 Align/Justify(Center) 而 Column 高度随内容，stable center Toast 实际贴在 Y=0；修复后 300px 高窗口 top/center/bottom 的 centerY 精确为 60/150/240。Toast 根加 `IgnoreInput(true)` 对齐 antd-mobile 默认 `maskClickable=true`：卡片覆盖处仍能点到背后按钮（修复居中后 habit-mobile「主题已更新」Toast 挡住「新建主题」），读屏 RoleStatus/Title 仍可见。
- **测试**：新增 `ant-mobile/toast_motion_test.go`：入场 765→714→360→228、退场 228→633→765、`Animating()`/ghost 保留与 rest 卸载、无残留像素；三档 position 20/50/80% 中心；Toast 矩形内按钮仍可点击且读屏仍在。整个 ant-mobile 包、habit-mobile 回归通过。详见 docs/16 §12.20。

### Round 25：TableExpandable 树形递归排序（2026-12-25，goal round 25）

- **行为对齐**：`TableExpandable` 与表头排序组合现在对齐 antd `getSortData`：每层兄弟独立稳定排序、递归 children 后按父→子树前序输出，父子不互相比较；同值保持原序；取消排序恢复原始行序。现有展开/收起、选择集、行渲染回调与 `TablePageSize` 树形分页沿用原行下标；排序后仍按顶层根分页、后代随根整页、排序不重置当前页。无新增/改动导出 API，`api/ant.txt` 不变。
- **实现**：抽出共用 `tableSortLess`（原 Comparator/数字优先/字符串/降序翻转）；新增私有 `sortTreeIndexes` 用现有 `expandParent` 建邻接表、每层 `SliceStable`、DFS 前序并 visited 防环；`order` memo 仍派生原行下标，平面 `sortIndexes` 完全保留。
- **示例与测试**：`TableTreeDemo` 名称列 `Sortable: true`，`extra-38-*` 四张基线更新（1556不变）。新增 `ant/uiux_table_tree_sort_test.go`：3层4根前序升/降/取消、同值稳定、nil/空 children 叶子、树形分页+排序及切排序保持当前页。详见 docs/20 §34。

### Round 24：ProgressCircle 分段圆环 steps 与 gap（2026-12-25，goal round 24）

- **功能对齐**：既有 `ProgressSteps(n)` 在 `ProgressCircle` 生效（不新增重载）：n 段等角弧、`ButtCap`、不画整圈连续底轨；前 `round(n×value/100)` 段点亮，其余用 rail。新增兼容导出 `ProgressStepsGapDIP(dip float32)`（DIP，负数→0；默认按 antd gap=2 随120px圆折算2.4 DIP；线形 Steps/连续 Circle 忽略；不传播 `{count,gap}` 对象，只加独立 gap 选项）。`ProgressValue` 下每段颜色走300ms ease 过渡、弧位固定。Circle + `ProgressSuccess` 对齐 antd：用 `value−successPercent`（钳0）分段，不画成功弧/成功色。`api/ant.txt` 重生。
- **默认轨道偏差**：antd 6.7.2 未传 `railColor` 时 `Circle.js:35,87` 向 rc 传 undefined，未亮段可能回退 `.circle-path` 默认同色；本库默认用可见的 `internal.FillSecondary(t)` 轨道；显式 `ProgressRailColor` 严格生效。不声称默认 rail 逐像素等价。
- **示例与测试**：`ProgressDemo` 新增动态 Circle steps（8段、GapDIP4），`feedback-04-*` 四张基线更新（1556不变）。新增 `ant/uiux_progress_circle_steps_test.go`：几何/gap/取整、DIP 默认与自定义/负值/忽略、300ms 双向过渡、ProgressSuccess 剩余语义。详见 docs/20 §33。

### Round 23：ProgressFormatWithSuccess 双参 format（2026-12-25，goal round 23）

- **新增兼容 API**：`ProgressFormatWithSuccess(func(percent, successPercent int) string)`，对齐 antd `format(percent, successPercent)`：第一参=当前进度0–100取整，第二参=ProgressSuccess值0–100取整（无 success 为0），线形/inner/Steps/Circle 与 success/error 强制文字分支均生效；与 ProgressFormat 共用槽，后调用覆盖，nil 恢复默认。`api/ant.txt` 重生。
- **示例与测试**：`ProgressDemo` 追加 `ProgressFormatWithSuccess` 行，`feedback-04-*` 四张基线更新（1556不变）。新增 `uiux_progress_format_success_test.go`（68.4/30.6→68/31、无success→0、Steps传20、ProgressValue→71/31、Circle100自动success文字、error文字、覆盖顺序与nil重置）。详见 docs/20 §32。

### Round 22：QRCode errorLevel 与中心 icon（2026-12-25，goal round 22）

- **新增兼容 API**：`QRCodeErrorLevelKind`（Medium零值默认/L/Q/H）与 `QRCodeErrorLevel(level)`，映射内部 L/M/Q/H 纠错编码器并把级别纳入位图缓存键；`QRCodeIcon(*ui.Bitmap)` 与 `QRCodeIconSizeDIP(dip)`（默认40、中心、正方形）按 rc-qrcode `getImageSettings` 模块几何挖空并叠图图标，未知级别回落M、nil/仅size不改变原图。`api/ant.txt` 重生。
- **修复**：`qrEncode` 先 `DisableBorder=true` 再计模块数（此前误把4模块 quiet zone 算进超采样倍率）；同例 Q级实际49模块、k=7，矩阵铺满160px、finder run与新几何一致。`qrBitmap` 返回实际模块数；既有 `extra-08/18` 默认码图更清晰。
- **示例与测试**：`QRCodeOptionsDemo` 加「纠错 H」「图标24·纠错Q」两卡；`extra-08/18/43` 3示例×4主题=12张基线更新（总数1556）。新增 `uiux_qrcode_options_test.go`：四级模块数37/41/49/53与finder run、默认/显式M/未知回落一致；图标40px居中/环带挖空逐像素、64px、nil不生效。详见 docs/20 §31。

### Round 21：TableExpandable 与 TablePageSize 组合（2026-12-25，goal round 21）

- **功能对齐**：`TableExpandable` 可与 `TablePageSize` 组合，按 antd 树形分页语义以顶层行计页数、每页保留其全部可见后代（不再先把所有孩子扁平切片）；收起只隐藏后代不改页数，越界页码只读钳到末页。分页条按顶层行数决定显隐；TableExpandable/TablePageSize godoc 同步。无新 API。
- **示例与测试**：`TableTreeDemo` 扩为4个顶层行、9行并加 `TablePageSize(2)`，`extra-38-*` 四张基线更新（总数1556不变）。新增 `TestTableExpandableWithPagination`（3根/2页、孙级与子行同页、第2页内容、收起不改页数、越界不写回）。详见 docs/20 §30。

### Round 20：Table 排序指示实心 Caret 与列右缘对齐（2026-12-25，goal round 20）

- **视觉/交互修复（P2-07）**：Table 可排序表头原为线形 Up/Down、紧贴标题且无悬停着色；对齐 antd 6.7.2 改用实心 `CaretUp/CaretDown`（新增两个 outlined 图标常量到 `icons_gen.go`，来源 @ant-design/icons-svg 4.4.2 与 @ant-design/icons 6.3.4 一致），12px、down 上叠 -0.3em；默认色 colorTextTertiary×.65，表头 GroupHover 变 colorText×.65 并走 300ms Colors 过渡，激活方向保持主色。可排序标题改 flex:1 弹性区，sorter 推到列右缘并保留 column.align。`api/ant.txt` 重生。
- **基线/测试**：新增 `TestUIUXTableSorterCaret`（位置、实心轮廓、idle #b0→100ms #7f→settled #67、移出恢复、升/降/取消三态蓝/灰）与 `TestUIUXTableSortableHeaderAlign`（左/中/右标题像素位置）；`table-01/02/03/05`、`extra-17` 五示例 × 四主题=20张基线更新，总数仍1556。详见 docs/20 §29。

### Round 19：Notification 列表 stack 配置（2026-12-25，goal round 19）

- **新增兼容 API**：`NotificationStack(b bool) NotificationOption`（antd `stack` 开关，默认开启；false 时始终线性全宽、无缩放/裁切/隐藏/指针限制）与 `NotificationStackThreshold(n int) NotificationOption`（antd `stack.threshold`，默认3，负数按0；折叠时最多露出最新3条）。两者是当前 Context 通知列表的共享设置，显式传值才会覆盖且保留到全部通知卸载，后构建者优先；恢复默认需显式再传 true/3。更正：antd 6.7.2 公开配置不含 offset，offset 固定内部默认8。`api/ant.txt` 已重生。
- **示例与测试**：`NotificationTypeDemo` 加 4 条常驻通知及“关闭堆叠/恢复阈值2”等操作，`feedback-18-*` 四张初始基线随按钮与说明更新（总数1556不变）。新增 `uiux_notification_stack_config_test.go` 四组：stack=false 全宽302/旧卡可点、threshold=1 折叠+悬停展开、threshold=4/6条可见3条上限、Dynamic 运行时 true→false→true。详见 docs/20 §28。

### Round 18：NotificationShowProgress 底部倒计时条（2026-12-25，goal round 18）

- **新增兼容 API**：`func NotificationShowProgress() NotificationOption`（默认关）。仅正 `NotificationDuration` 显示卡片底部 2px 圆角倒计时条；剩余条按 `notifTimer.fraction()` 从满宽向右收缩，底轨 FillQuaternary + HoverColor→Accent 的 90° 线性渐变；悬停暂停冻结、移出恢复续跑、pauseOnHover=false 持续、到期随卡片退场。修复 resume 后条不重绘（timer.wake→bar.Repaint）。`api/ant.txt` 已重生。
- **示例与测试**：`GuideDemo` 5s 通知加 `NotificationShowProgress()`（通知初始可见，`feedback-17-*` 四张基线随倒计时条预期更新，1556 总数不变）。新增两个测试：`TestUIUXNotificationShowProgressCountdown`（+400→+700宽度收缩、悬停冻结、移出续跑、到期清除）、`TestUIUXNotificationShowProgressDefaultsAndPauseOff`（默认/常驻无条、悬停不暂停时仍收缩到期）。详见 docs/20 §27。

### Round 17：Circle 的 ProgressSuccess 双段弧（2026-12-25，goal round 17）

- **补齐**：`ProgressCircle` 支持与 antd 6.7.2 / `@rc-component/progress@1.1.0` 一致的成功双段弧：`getPercentage` 的 `[success, percent-success]` 画成绝对弧（0→success 为成功色，success→percent 为剩余色，后者先绘制、成功色圆帽在上）；`ProgressValue` 动画中成功弧固定、剩余弧平滑延长；`ProgressSuccessColor` 同时作用于 Circle；`success>percent` 仅画成功弧。无新增公开 API，`ProgressSuccess` 的旧“Circle暂不支持”godoc/边界已更新。
- **示例与测试**：`ProgressDemo` 第一只动态 Circle 旁新增成功弧圆环；`feedback-04-*` 四张基线预期更新（1556不变）。新增 `TestUIUXProgressCircleSuccess`（0→30/30→60 区域采样、60→80 主色像素554→824→924且成功弧577固定、自定义色、success>percent）。详见 docs/20 §26。

### Round 16：ProgressSuccess 成功段（2026-12-25，goal round 16）

- **新增兼容 API**：`ProgressSuccess(percent float64)`、`ProgressSuccessColor(style.Color)`。对齐 antd 6.7.2 Line 的嵌套 success track：`Progress(60, ProgressSuccess(30))` 的绿色段占当前填充30%（整轨约18%），随 ProgressValue 的 300ms 宽度动画按比例伸缩；默认主题 Success，可自定义实色；Steps 不使用 success，Circle 暂不支持（godoc 写明）。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 加成功段示例并显式使用 `ProgressSuccessColor(#389e0d)`；`feedback-04-*` 四张基线预期更新（1556不变）。新增 `TestUIUXProgressSuccessSegment`（18%整轨比例、60→80动态69→77→93、自定义色、Steps不叠加）。详见 docs/20 §25。

### Round 15：ProgressStrokeColor / ProgressRailColor 自定义色（2026-12-25，goal round 15）

- **新增兼容 API**：`ProgressStrokeColor(style.Color)`、`ProgressRailColor(style.Color)`。自定义实色覆盖 default/success/error 填充；线形、Steps 点亮段、Circle 弧线，以及线形 rail、Steps 未点亮段、Circle 底轨均生效。零值恢复主题色；`ProgressActive` 与颜色/宽度动画保持。线形 inner 配显式浅色 strokeColor 时按 antd `indicator-bright` 改用黑色45%文字；其余保持白字（亮度为 YIQ 加权阈值近似）。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 的 start+inner 改用 `#B7EB8F` / `#E6F4FF`；`feedback-04-*` 四张基线更新（1556 不变）。新增 `TestUIUXProgressCustomColors`（40%自定义填充/轨道与占比、自动success覆盖、Steps/Circle、浅色inner深字与深色白字）。详见 docs/20 §24。

### Round 14：Message / Notify Toast 入退场 Motion（2026-12-25，goal round 14）

- **动效**：`antToastViewport` 的 Toast root 增加 200ms `internal.EaseAntdInOut` 的 Pose + Opacity 过渡，Enter/Exit 使用 antd 6.7.2 Message（rc-notification top）的 `translateY(-64px)+opacity 0`；Message 与 Notify 共用 root，退场由 MyGo `For` 保留 ghost 至 200ms 后卸载。无公开 API 变化。
- **测试**：新增 `ant/uiux_message_motion_test.go` 的 `TestUIUXMessageMotion` / `TestUIUXNotifyMotion`（首/中/终帧、Animating、默认3s仍显示、Close 后退场、200ms ghost 卸载且区域像素恢复）；既有 Message/Notify 测试 PASS；静态1556基线无变。详见 docs/20 §23。

### Round 13：ProgressFormat 自定义进度文字（2026-12-25，goal round 13）

- **新增兼容 API**：`func ProgressFormat(fn func(int) string) ProgressOption`，对应 antd `format` 的 Go 简化版（仅传入取整钳制后的百分比）。默认 `%d%%`；有模板时 success/error 也显示文字，线形外置文字用主题 success/danger/text 色，inner 白字，Steps inner 强制文字，Circle 使用模板文字。inner 最小宽度按模板实际输出实测，避免长文案被裁。`ProgressValue` 变更时即时调用模板。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 增 `68 / 100` 自定义文案；`feedback-04-*` 四张基线更新（1556 不变）。新增 `TestUIUXProgressFormat`（取整文案、success/danger 状态色像素、inner 长文案 0%、Circle success、ProgressValue 20→70 即时更新）。详见 docs/20 §22。

### Round 12：ProgressPercentPosition 数值位置与 ProgressHeight（2026-12-25，goal round 12）

- **新增兼容 API**：`ProgressAlignKind`（Start/Center/End）、`ProgressPositionKind`（Outer/Inner）、`ProgressPercentPosition(align, placement)` 与 `ProgressHeight(units)`。对齐 antd line 的 percentPosition：默认 end+outer；start 在轨道左、center 在轨道下居中（4px gap）、inner 在填充轨道内白字沿 start/center/end 对齐（padding 4px，min-width 取实测文字宽）；inner 即使 success/error 也显示百分比；Circle/Circle success 沿用共享 Text 分支；Steps 的 inner 只强制文字不分段布局。`ProgressHeight` 默认 2（8px），可加高连续/分段轨道（Circle 忽略）。antd 6.7.2 没有 Progress `loading` 属性，旧台账条目删除。`api/ant.txt` 已重生。
- **示例与测试**：`ProgressDemo` 增 center outer、start inner+Height(5)；`feedback-04-*` 四张基线预期更新（1556 不变）。新增 `TestUIUXProgressPercentPosition`（start/center 外层、inner 三向、白色文字、20px 高、0% 仍可读、success/Circle inner）与 `TestUIUXProgressPercentPositionDynamic`（20→70% 时文字即时、填充中心 67→101.5→175）。详见 docs/20 §21。

### Round 11：Notification 默认 stack 折叠与悬停展开（2026-12-25，goal round 11）

- **对齐默认行为**：antd 6.7.2 的 Notification 默认开启 stack（offset 8、threshold 3）。改为最新通知在顶部；超过 3 条未悬停时按 rc-notification 的 `1-min(index,2)*0.06` 缩放（.94/.88），旧卡只露下半部，超过 threshold 的最旧卡 opacity 0 且不接受指针；悬停任一可见卡后 300ms 展开，移出再收拢。隐藏卡同时归零 MyGo 单独绘制的阴影并整盒裁切，退场使用最后布局缓存；未新增公开 API。
- **测试**：新增 `TestUIUXNotificationDefaultStackCollapse`（5 条→折叠、隐藏卡关闭像素一致、hover 100ms 中间帧、500ms 全展开、移出恢复）；旧堆叠/回流/动态重建/上移测试改为 antd 最新在顶顺序。`go test ./ant` PASS，1556 张静态基线无变；docs/20 §20。仍未暴露 stack 配置面及列表容器 600ms 高度过渡。

### Round 10：ProgressSteps 分段进度（2026-12-25，goal round 10）

- **新增兼容 API**：`func ProgressSteps(n int) ProgressOption`，对应 antd 线形 steps：每段 14×8、间隔 2、无圆角，按 `round(n×percent/100)` 点亮；与 ProgressValue 联用时点亮/熄灭 300ms EaseCSS 过渡；状态色/文字沿用既有语义，分段模式不加 continuous active 扫光。示例 `ProgressStatusDemo` 增加 7 段 60%（点亮 4 段）；`feedback-05-*` 四张基线预期更新，总数仍 1556；`api/ant.txt` 已重生。
- **测试**：新增 `TestUIUXProgressSteps`（单段宽14、60→80% 第4段 80ms 中间色 `#5399fb`→终态主色、文字即时、300ms 后停）。详见 docs/20 §19。

### Round 9：ProgressActive 扫光状态（2026-12-25，goal round 9）

- **新增兼容 API**：`func ProgressActive() ProgressOption`，对应 antd 线形 `status="active"`：在已填充轨道上每 `2.4s` 以 EaseOutQuint 从左侧展开容器色高光并淡出（infinite），显式 active 在 value≥100 也保持；`ProgressCircle` 不带条纹。ReduceMotion 下不绘制/不请求帧。示例 ProgressDemo 已使用；`api/ant.txt` 已重生。
- **测试**：`TestUIUXProgressActiveStripe`（初始主色 `#1677ff` → 600ms `#5ea1ff` → 2.4s 周期回起点；ReduceMotion 静止）。`go test ./ant` 与 1556 张静态基线 PASS；`TestDemoViewsRenderAllThemes` 的 infiniteMotion 白名单登记 `Feedback/可交互进度条`（2.4s 无限扫光）。详见 docs/20 §18。

### Round 8：TagOnClick 与点击 Wave（2026-12-25，goal round 8）

- **新增兼容 API**：`func TagOnClick(fn func()) TagOption`（antd Tag onClick）。只有传了回调的 Tag 才启用 Wave（antd `isNeedWave` 规则）；关闭 × 点击只走 `TagOnClose`，不冒泡触发本体点击。
- **测试**：新增 `ant/uiux_wave_tag_test.go`（Tag 96ms 内外扩 5px、400ms 6px、2.2s 清除；关闭不冒泡）。`samples/display/demo.go::Tags` 默认标签可点击并显示已点选；`api/ant.txt` 已重生；`go test ./ant` 与 1556 张静态基线 PASS（无变更）。详见 docs/20 §17。
- **未采用**：Popover ghost 内容包装试验可保留退场内容但破坏弹出内容的父节点归属/内边距（40 张基线变化），已回退，记录在 §17.3；ghost 子树边界仍在。

### Round 7：NotificationPauseOnHover 开关（2026-12-25，goal round 7）

- **新增兼容 API**：`func NotificationPauseOnHover(b bool) NotificationOption`（默认 true）。`false` 时悬停不冻结自动关闭计时，到 `NotificationDuration` 仍关闭；`true`/默认保持悬停暂停与剩余时长续跑。即使 false 卡片仍参与悬停命中、不漏指针给背后按钮。`api/ant.txt` 已重生；示例显式使用该选项。
- **测试**：新增 `TestUIUXNotificationPauseOnHoverOption`（1.2s 通知悬停 1.5s，disabled 关闭 / enabled 保持）；既有 hover/resume、actions、stack、motion 全过，`TestControlScreenshots` 1556 张无变。详见 docs/20 §16；另记录刚发现的 MyGo ghost 退场子树边界（未修）。

### Round 6：placement 感知 slide 复核与参数清理（2026-12-25，goal round 6）

- **更正**：探针证明原 `PopupPanelSlide(..., originBottom bool)` 在 Transition Pose 中不生效；MyGo 已按 `AttachedPlacement` 实际侧别自动取锚点边。`internal.PopupPanelSlide` 删除该参数与显式 OriginX/Y，11 处调用去除固定 `false`；`api/internal.txt` 已重生（内部签名清理，公开 API 无变）。新增 `TestUIUXMotionSlideFollowsAttachedPlacement`：下方顶边固定、翻上方底边固定、宽度不变、80ms 中间帧、380ms 静止。详见 docs/20 §15。

### Round 5：Progress 动态值、宽度与状态色过渡（2026-12-25，goal round 5）

- **新增兼容 API**：`func ProgressValue(v *ui.Signal[float64]) ProgressOption`（`Progress` 与 `ProgressCircle` 共用；绑定后信号为值来源并忽略位置参数 `value`，未绑定仍静态）。`api/ant.txt` 已重生。
- **线形 Progress**：按 antd 6.7.2 的 track `transition: all 300ms motionEaseInOutCirc`，宽度用持久 `ui.Animated`、轨道色用 `ui.AnimateColorTo`；目标百分比与自动 success/error 徽标即时更新。**环形**：弧长与颜色 300ms EaseCSS，由 `ui.Effect` + `Repaint` 驱动。`samples/feedback/demo.go::ProgressDemo` 改用 `ProgressValue` 后拖动滑块不再整块重建，过渡连续。
- **测试**：新增 `ant/uiux_progress_motion_test.go` 3 组（线宽 85→154→303px、颜色中途非两端、success 徽标；环弧主色像素 389→1066→1323、100% 自动成功图标）。`go test ./ant` 与 1556 张 `TestControlScreenshots` 静态基线 PASS（无基线变更）。详见 docs/20 §14。

### Round 4：Notification 悬停暂停计时（2026-12-25，goal round 4）

- **Notification**：对照 antd 6.7.2 的默认 `pauseOnHover=true` 与 `@rc-component/notification@2.1.1` 的 `useNoticeTimer`，新增未导出 `notifTimer`：打开/重开每轮计满 `NotificationDuration`，指针进入卡片冻结计时并保留已用时长，移到卡片内部其它元素不恢复，移出后按剩余时长继续；显式 `0` 仍常驻。`NotificationDuration` godoc 同步。
- **测试 / 基线**：新增 `TestUIUXNotificationHoverPausesAndResumesTimer`（800ms 后悬停 3s 仍显示、卡片内移动 2s 仍暂停、移出 700ms 未关 / 再 450ms 关闭）；既有 actions/reopen/默认 4.5s/堆叠/motion 回归通过。`feedback-17` 亮暗标准密度 2 张基线因卡片现在参与悬停命中（截获与背后按钮重叠的指针、背后按钮失去蓝色 hover 边框）预期更新，其余 1554 张不变；`TestControlScreenshots` 重跑 PASS。详见 docs/20 §13。

### Round 4 后续（goal round 3）：Upload 行身份与 Notification Motion（2026-12-25）

- **Upload**：列表/图片卡片 `ui.For` → `ui.ForStore`，`Percent`/`Status`/`Error` 原地更新不再重播整行 Enter；进度条采用行内持久 `ui.Animated`，300ms EaseInOutCirc 宽度推进（45%=219px → 80ms258px → 70%=342px）；错误红实线/上传虚线/完成灰线随 Store 动态更新。移除按钮 bounds 与可访问名在 Percent 更新前后稳定。
- **Notification**：对照 `@rc-component/notification@2.1.1` CSS：300ms `translateX(64px)+opacity` 入场/退场，`cubic-bezier(.22,1,.36,1)`（新增 `internal.EaseOutQuintCSS`）；`ui.Show` 换为单行 `ui.For` + Enter/Exit ghost，卡片 stack 增减用 300ms Position 过渡。
- **测试**：新增 `TestUIUXMotionUploadProgress`、`TestUIUXMotionUploadPictureKeepsRow`、`TestUIUXMotionNotificationEnterExit`、`TestUIUXMotionNotificationStackGlide`（motion_r4 文件共 11 个顶层测试）；ant 与 samples 1556 基线 PASS。剩余见 docs/20 §12.3。

### Round 4 后续：Rating / Tabs / Carousel / Tour 动效收口（2026-12-25）

- **Rating**：星芯填色由硬切改为 `ui.AnimateColorTo` 200ms EaseCSS（选中/悬停预览/清零共用）；缩放 easing 同步为 antd 的 CSS 默认 ease。
- **Tabs**：换行页签下划线、竖向指示条由硬切改为 300ms EaseCSS 交叉淡出；卡片选中项 1px 遮线改为常驻 300ms opacity 过渡。水平非换行线型 Tabs 的既有几何墨条保持。
- **Carousel**：指示点宽度 300ms Size + 轨道色 300ms Colors 过渡；箭头 hover opacity 200ms → 300ms。现有自动播放 dot 进度语义保持。
- **Tour**：面板加 zoom-big 200ms 入场 EaseOutCirc / 退场 EaseInOutCirc + ghost 清理；遮罩按 antd Tour Mask 直接显示，不额外淡变。
- **验证**：新增 `ant/uiux_motion_r4_test.go` 7 组回归（逐帧像素/中间宽度/退场清理），`go test ./ant` 与 1556 张 samples 逐示例截图基线均 PASS（静态终态未变）。剩余见 docs/20 §11.3：Progress 静态 API、placement slide、Upload 进度（`ui.For` 换行重建问题，需 ForStore）、Notification/Message 与 ReduceMotion 引擎边界。

### Round 4：点击 Wave 与交互环动画对齐（2026-12-25，进行中）

- **点击波纹**：新增 `ant/wave.go`，按 antd 6.7.2 `_util/wave/style.js` 用 DrawOver 逐帧画 0→6px 外扩环（400ms EaseOutCirc）与 2s opacity 淡出；Checkbox / Radio 图标本体走 300ms EaseInOutCSS quick 版。颜色按点击后的 border → background，无效退回 colorPrimary；ReduceMotion 不启动。
- **接入**：Button（排除 text/link、disabled、loading）、FloatButton、Checkbox / CheckboxState / CheckboxGroup、Radio、Switch、Toggle / ToggleGroup、Steps 可点击图标。Steps 的 current 变化会重建 Dynamic，Wave 状态移至稳定 host，并取新状态的环色；已选 Radio / Radio.Button 重复点击也播，鼠标拖出取消不播。纯文字 / 链接按钮与 Tag（无 onClick API）按 antd 规则不加 Wave。
- **测试 / 基线**：新增 `ant/uiux_wave_test.go`（7 个顶层测试、覆盖时长/6px 几何/颜色/Quick/排除项/键盘/ReduceMotion/Steps 三布局跨重建）；`tools/statecapture` 点击后等 Wave 结束；94 张点击交互的逐示例基线随 Wave 重拍（1556 总数不变），Gallery 基线无变化。
- **范围**：本轮只关闭点击波纹缺口；§9.8 保留的 Progress、placement slide、Upload 进度条、Carousel、Tour/Notification/Message、Tabs 换行、Rating 颜色项仍待下一轮，不能把整体目标当作完成。

### Round 3：NumberInput 截图修复与 v2 审核 P2 清零（2026-12-25）

- **NumberInput（用户截图）**：步进按钮列在 enabled 时常显（disabled/readonly 隐藏），可按 Tab 聚焦并用 Enter 步进，朗读名走 Locale（增加数值 / 减少数值）；外层 frame 与内层 MyGo `TextInput` 的 `MinWidth(80)/MinHeight(28)` 冲突已解决（输入区 `MinWidth(0)/MinHeight(0)` 并扣除 2px 描边），Small/Middle/Large 与紧凑密度的外框四边完整、箭头回到框内。
- **P2 清零**：14 个域并行修复 Round 1/2 遗留（示例覆盖、a11y/键盘、响应式、动效、Visual/Token），并关闭原高优先接受边界：Slider/RangeSlider 值气泡、**TimeInput 时钟按钮 + HH/MM 面板**、Transfer 全选/反选下拉、**ShortcutRecorder 改为 ant 自绘**（AriaLabel/Clear 不再受 MyGo 上游限制）、HighContrast 浅主色焦点回退。True 上游边界保留（Splitter 1px/读屏名、DecimalInput −/+、RangeSlider Tab 单柄焦点、Tour 目标镂空等，见 docs/20 §9.4）。
- **新增导出（兼容新增）**：`SpaceCompactGrowFirst`（`SpaceCompactBlock` 为 Deprecated alias）、`CardActionsEach`、`ImageGroup`、`MeterLabel`、`SearchEnterButton`、`InputShowCount`、`ToggleGroupSolid`、`TableOnSortClear`、`TableExpandable`、`UploadStatus` 及 `UploadDone/UploadUploading/UploadError`、`UploadFile.Status/Percent/Error`、`UploadDisabled`、`UploadOnReject`、`QRCodeStatusKind` 及四个状态常量、`QRCodeColor/QRCodeBgColor/QRCodeBordered/QRCodeStatus/QRCodeOnRefresh`、`TransferItem.Disabled`；`Locale` 新增 `QRCodeExpired/QRCodeScanned/QRCodeRefresh/UploadError`、`NumberIncrease/NumberDecrease`、`TableExpand/TableCollapse`、`TransferSelectAll/DeselectAll/Invert/SelectMenu`。SEL-13 SelectSearch 弹层以 ant 层布局 workaround 锚到外框（3px 重叠消除）。
- **计数 / 基线 / API**：构造 145 → **147**，控件页保持 **105**（Round 3 新示例均并入既有页），示例 365 → **389**（Web 86/341 → **86/356**），逐示例基线 1460 → **1556** 张；`api/ant.txt`/`api/internal.txt`/`api/ant-mobile.txt` 用固定 apidiff 重新生成。
- **测试**：16 域新增/更新回归（`ant/uiux_*_test.go`、`gallery/uiux_*.go`、`samples/pages_test.go`、`tools/docsite/coverage_test.go` 等）；全量重拍 4 张 Gallery 基线 + 1556 张逐示例基线；最终门禁以提交前日志为准。
- **动效**：按用户要求对照 antd 6.7.2 做动效审计并修高优先级项：补齐 EaseOutCirc/EaseInQuint/EaseInBack 缓动；Popup/Tooltip/Modal/Confirm/Drawer 区分进入/退场曲线；TimeInput 面板 slide；Checkbox/Radio 时长与延迟；Collapse/Collapsible 箭头 90° 旋转；Upload 列表/图片卡片增删过渡；`ant/uiux_motion_test.go` 覆盖中间帧与退场（详见 `docs/design/20-ui-ux-audit-v2.md` §9.7–§9.8）。Progress 轨道（静态 value 无信号）、placement 感知 slide、Carousel/Tour/Notification 等留后续；ReduceMotion 下 colors/opacity 仍平滑属 MyGo 引擎边界。

### v2 全控件与 Gallery 深度 UI/UX 审核（2026-12-24 ~ 12-25）

- **审核**：16 个子智能体按域逐项复核 105 个控件页 / 365 个示例与 Gallery 壳层、工具条、示例卡；Round 1 发现 **P0 1 / P1 63 / P2 177**（另有 P3 4、Polish 8），Round 2 同域只读复审又发现 4 项新 P1，均在签收前闭环。完整方法、逐项状态、接受边界与 P2 backlog 见 [docs/design/20-ui-ux-audit-v2.md](docs/design/20-ui-ux-audit-v2.md)；旧 v1.0 台账 `11-antd-audit.md` 增加更正说明。
- **P0/P1 修复（节选）**：CollapseGhost 展开空白；RangeSlider 紧凑残影与 Slider/RangeSlider 焦点/值读数；Title H1–H5 行高、HighContrast 焦点与派生文字；SpaceCompact 自然宽 + 新增 `SpaceCompactBlock`、Anchor 当前项语义；TextArea clear 框内定位、TextInputBuffer 单行裁切、EditableText 重写、`tools/statecapture` 过渡推进；Form 校验时序 / label 关联 / Autocomplete OnChange / Mentions 键盘 / Inline Date 宽度 / ColorPicker / RangeCalendar；ToggleGroup 按 Radio.Button 默认 outline 修正、Checkbox/Radio 焦点、Segmented/ToggleGroup hover、Switch 紧凑文字、RadioGroup 横向；Select/TreeSelect/Cascader 弹出层、多选 Wrap、焦点、暗色浮层；Card/Result/Badge/Avatar；Collapse/Collapsible/Accordion 200ms 高度动效与 aria-expanded；Table 尺寸映射、分页独立信号、Upload 键冲突；Modal/Confirm/Notification 堆叠/Tour 模态/Message/Tooltip/Drawer；Tabs/Steps/Transfer/Sidebar；FindBar/ShortcutRecorder/EditableText；Gallery 搜索空态、选中对比度、工具条换行、密度对比专用 token、skip link、代码区展开、FloatButton 避让、4 个独立示例；Locale 切页泄漏（Dynamic 先建后清）与 Notification Dynamic 重建丢 Watch 等 Round 2 回归。
- **API / 计数**：新增 `SpaceCompactBlock`、`Locale.FindPrevious` / `Locale.FindNext`（均为兼容新增）；控件构造函数 **144 → 145**，README、设计文档、文章与 `api/ant.txt`、`api/internal.txt`、`api/ant-mobile.txt` 基线同步。
- **测试 / 基线**：新增各域 `ant/uiux_*_test.go`、`gallery/uiux_*.go`、`tools/statecapture/main_test.go` 等回归；逐示例基线 1444 → **1460** 张（新增 4 示例 × 4 组合，全量重拍），Gallery 级 4 张重拍；`TestDemoViewsRenderAllThemes` 登记 `BadgeStatusProcessing` 无限呼吸环为有意动效。
- **未清项（Round 1/2 当时）**：P2 177 项未全量清零（panel/Tour/Slider Tooltip、Tree aria-selected、部分示例覆盖、触控尺寸、部分 a11y 细节等），已在 docs/20 §6 分域记录；明确的 P1 接受/后续项（Slider 控件级值气泡、TimeInput 无 antd 面板、Transfer 全选/反选下拉、ShortcutRecorder 上游限制）见 §5。**这些已在后续 Round 3 处理，现状见 docs/20 §9。**

### CI 测试跨平台字体兼容修复（2026-12-23）

- **ant FormItem 同行断言修复**：`review_round2_fix_test.go` 与 `review_round3_fix_test.go`
  中原先要求标签与输入框顶边 `y` 差在 `±0.5px` 内的断言，在 Linux（Noto Sans CJK 行高较大）
  下把横向行内的文字居中偏移（约 2.5px）误判为「退回纵向布局」，导致 `CI / Test` 在
  ubuntu-latest 失败。改为按相对高度判断（输入框顶边不低于标签底边 `dy < lbl.H` 即同一行），
  纵向退回（`dy >= lbl.H`）与 `X` 列宽对齐校验仍会被严格拦截。

### Go 版本下限回退固定（2026-12-23）

- **Go 最低版本回退并固定为 1.27.3**：`go.mod` 的 `go` 指令与 `.github/workflows/ci.yml`
  最低版本矩阵（含 `matrix.go` 条件）由 `1.27.5` 回退到 `1.27.3`，与 MyGo `v1.0.0-beta.14`
  的 `go.mod` 下限保持一致（`x/net v0.64.0` 等依赖仅要求 Go 1.26.0，不受回退影响）。
  明确规则：**禁止**因 `govulncheck` 告警或标准库漏洞修复把 `go.mod` / CI 下限升到
  `1.27.3` 以上（写入 `AGENTS.md` §3 与 §6，`README` / `CONTRIBUTING.md` / FAQ / 设计文档同步）。
- **门禁加固**：`go run ./internal/check` 新增 `checkGoVersionPin`，校验 `go.mod` 的 `go`
  指令等于 `1.27.3`、`ci.yml` 最低版本矩阵与 `matrix.go` 条件不高于 `1.27.3`；`samples/ide`
  示例状态栏文案与对应截图基线同步更新为 `Go 1.27.3`。

### 审查复核修复（2026-12-22）

- **ant**：CheckboxGroup 的子项登记改为独立实体、按实体注销——`ui.Dynamic` 重建分支时旧分支的
  注销不再把新分支（同一信号）的登记一并删掉；此前重建后动态子项掉出组，主框全选 / 取消不再
  作用于它。新增 `TestCheckboxGroupSurvivesDynamicRebuild`（重建 1 / 3 次后全选与取消均生效）。
- **internal/check**：间距门禁收紧——`s.Offset` 与 `internal.CircleRadius` 移出度量白名单（参数
  数字是裸 DIP；`Offset` 仅保留 0 / ±0.5 / ±1 视觉基准），加减表达式里与变量 / 乘法派生并列的
  裸操作数（`font17*6.8+12`、`h/2+4`）同样拦截，乘法缩放（`2*width`）与 ±1 / ±0.5 微调放行；
  违规提示打印实参源码而非指针地址。全仓扫描只多拦 `ant-mobile/form.go` 的
  `Width(font17*6.8+12)`，已改为 `dip12`（像素不变）。
- **tools/geniconsmobile**：严格解析补上两条会静默产出坏 SVG 的路径——字符串子节点必须是单个
  完整消费的字面量（`"a" + "b"` 报错）；非字符串属性值只有数字 / 布尔字面量原样输出，
  `null` / `undefined` / 标识符（`props.fill`）跳过，纯数组字面量与算术表达式报错。用
  antd-mobile-icons 0.3.0 重新生成与 `ant-mobile/icons_gen.go` 逐行一致。
- **ant-mobile**：`Apply` / `Sub` 与 `DialogAlert` / `ModalShow` 的 godoc 写明命令式宿主的安装
  副作用与主题捕获范围（仅输入事件内的同步调用；`c.After` / goroutine 等异步回调取窗口主题）；
  ImageUploader 文案在自定义 Locale 漏填时回退默认（`locOr`）；LineChart godoc 与 Locale 注释修正；
  测试里读 MyGo 私有 `engine.dims` 的两处 helper 标注与 beta.14 的结构耦合及升级提示。
- **文档 / 工具链**：`api/ant-mobile.txt` 同步 4 个兼容新增（`Result*`）；`make api-check` 在
  apidiff 运行失败时不再假绿，`make baselines` 纳入 ant-mobile 的 16 张基线；CHANGELOG 修正
  「Gallery 4 张刷新」为目录迁移（blob 字节未变）；docs/design/15 登记 `Col(12)` 半行语义、
  06 修正 Go 1.27.5 的原因（标准库漏洞）、16 的 mobile 基线张数改为 16；`.gitignore` 注释指向
  实际 skill 路径。
- **复核后维持原设计（已登记）**：habit-mobile 的 LoadState 语义损坏 → 备份并回退演示数据
  （docs/design/17 Round 7、18 §8）与系统提醒 single-flight 超时只提示、不释放在途标记
  （18 §2），均属有意取舍，本次未改动。
- **habit-mobile（测试）**：`TestHabitSystemReminderProbeTimeoutRecovers` 的等待条件补上
  `probeStuck` 信号发布——该信号由 tick 在读取 `probeTimedOut` 后发布，比定时器回调晚一轮，
  只等字段会在发布前返回（全量测试负载下偶发失败）；修复后 20 次重复与整包 3 轮均通过。

### 全库审查修复（Round 7，2026-12-21）

- **ant-mobile**：Tabs / CapsuleTabs / Segmented 方向键改为从焦点项出发并仅在选中值变化时回调；
  TreeSelect 弹层支持遮罩点击 + 右上关闭按钮；WaterMark 对负 / 非有限间距防止平铺死循环，
  极小的有限正步距同样钳到至少半个 tile；
  ImageViewer 改为模态层，支持 Esc 与可聚焦关闭按钮，页码改为只读状态（示例与测试同步）；
  Button / Tag 归一零值及未知 Color/Fill/Shape/Size 枚举；DatePickerView 构建期不再写回零值信号；
  Rate(int)+AllowHalf 不再虚报 OnChange；ResultWaiting / ErrorBlockBusy 改用 Warning 色并新增
  `ResultSuccess/ResultError/ResultInfo/ResultWaiting` 兼容常量；Progress / FloatingBubble /
  FloatingPanel 清洗非有限值避免动画 panic（无效锚点原位占位，anchor / OnAnchor 下标仍对应原
  数组，越界夹到末档）；SetLocale / CurrentLocale 深拷贝隔离调用方；
  Calendar 相邻月格 Enter/Space 切月后保留键盘焦点；Locale 预留字段标注或接线；
  移动端截图基线按 manifest 平台逐字节 / 容差比对并接入 CI。
- **ant**：GridView 单维选项保留另一维 MyGo 默认值（不再塌成 1 DIP）；CollapseGhost 内容区透明；
  Upload 列表移除按钮可由键盘聚焦并删除；Accordion 经 buildScope 支持延迟构建的 AccordionItem
  并统一项间分隔线，同时叠层描边保留圆角外框弧线；Combobox / Autocomplete 键入完整候选后选中
  仍触发 OnChange，外部写值也会同步落定状态（重置后再选同一候选仍回调）；NumberInput
  AllowClear 在已被区间夹到「零」时不虚报 OnChange；TextInputBuffer 只读拦截 OnSubmit；
  TextArea 字数统计按 UTF-16 码元匹配 MaxLength；TextAreaRows(1) 生效且默认 3 行（固定可见行数）；
  Row/Col 按 24 栅格封顶占比，部分 span 留空、sum=24（含 wrap + gutter）保持原几何与同行。
- **habit-mobile / reminderplugin**：LoadState 校验 LastFired（坏值按语义损坏、远未来值拒绝、孤儿键
  清理），AddReminder 清理同 ID 旧键，maxIDSeq 扫描 LastFired，DueReminders 忽略不可信键；
  AddCheckin 拒绝重复 ID；夏令时春跳不存在的墙上时间在 Go / Kotlin 两端一致跳过，打卡面板明确
  报错；systemRunSync 对原生同步 panic 做 recover 并进入可重试失败态；Android 闹钟 Intent data
  URI 与通知 tag 改用完整规则 ID，避免 String.hashCode 碰撞，并在 sync / 排程时一并取消升级前
  无 data URI 的旧 identity 闹钟；日历明细独立重建以保留 Calendar
  键盘焦点；README 与 docs/design/17–19 更新（含秋回重复小时仍未设备实测的已知边界）。
- **gallery / samples / 工具链**：Gallery 预览页与 v1 归档页的站内链接 / favicon 改用相对路径
  （同时适配 GitHub Pages 项目子路径与本地 http.server 预览，不写死生产绝对地址；canonical / OG 保持绝对），
  dev / preview 版本号不再显示成 vdev-/vpreview-；Gallery 概览栅格使用夹取后的侧栏宽，
  同页重复示例标题按索引独立展开，基线统一到 `samples/testdata/golden`（移除过期
  `samples/golden` 副本并更新 docs/02/04/06/07/15）；pkgmeta 按 `-version` 过滤并校验
  SHA256SUMS；visualcheck 清理文件名非法分隔符、未知分组 / 自动检查失败返回非零；
  internal/check 覆盖包级声明、函数字面量与转换 / 调用参数，并拒绝在模块外或目标缺失时假绿；
  geniconsmobile 严格解析跳过属性 / 带引号属性名并对未消费 token 报错；samples.Extract
  使用整行标记边界避免前缀误配；tools/package 使用临时暂存并传播关闭错误；
  `.gitignore` 仅忽略仓库根 `images/`，不再误忽略 `docs/images/`。
- **回归与基线**：新增 ant / ant-mobile / habit-mobile / gallery / tools / internal/check 回归测试；
  全量 `go test ./...`、`go vet ./...`、`golangci-lint run`（0 issues）、`go run ./internal/check`、
  `apidiff`（ant-mobile 仅 4 个 Compatible additions）、`go test ./gallery -run TestGalleryBaselines`
  均通过；`samples/golden/` 的 Gallery 4 张基线**迁移**到 `samples/testdata/golden/`（覆盖该目录
  下的陈旧副本，blob 字节未变，`gallery/app_test.go` 与 manifest 已同步）；刷新受
  Collapse/Accordion 边框、TextArea rows 影响的逐示例截图基线（`display-14`、`input-17`、
  `native-06` 各 4 组合，共 12 张）。概览栅格（`home.go`）的改动不在像素基线覆盖内，
  仅由 `TestGalleryOverviewGridCompactFitsColumns` 结构性守卫。

### 最近一周全量审查修复（2026-12-21）

- ant-mobile：修复 DatePicker 越界年份改写、级联父列索引/取消回滚/OnChange、Input/SearchBar
  清空回调、Stepper NaN/Inf、Picker 越界索引、FormItem 标签关联与 `FormItemConfig.InvalidSignal`、
  CalendarToday/时区日边界、Button loading/表格/树选择/Checkbox 半选等无障碍语义、
  Dialog/Modal 窗口级命令式宿主与关闭回收、Popup 关闭图标、NoticeBar 定时器、Modal 长文滚动、
  InfiniteScroll 重试、Toast OnClose 等。
- ant：修复 Form/CheckboxGroup/Sidebar 在 `ui.Show`/`ui.Dynamic` 延迟构建的作用域、Button
  hover/pressed 前景、Table 选择列无障碍、Cascader/TreeSelect 重复 OnChange、Notification
  重开计时、v1 封装 locale、Popconfirm 辅助技术点击、`BadgeOverflow(0)` 等。
- habit-mobile：损坏状态备份、写盘失败回滚并提示、跨时区日历日期键（stateVersion 2）及 v1
  迁移、原生同步实际排入数、原生调用 single-flight、清空打卡保留 LastFired、LoadState 校验。
- gallery/samples/工具：Gallery 搜索滚动与移动端返回、状态矩阵 83/83 覆盖、示例加载/联动修复、
  Go 1.27.5 与 govulncheck、nightly 固定工具版本、静态文档页数、检查器测试等。

### 全仓审查修复（CI / 检查工具 / 多窗口 Toast / 文档基线）

- 依赖安全：`golang.org/x/net` 升至 **v0.64.0**（修复 GO-2026-7051/7052/6860，连带
  x/crypto v0.60.0、x/text v0.44.0）。Go 最低版本提高到 **1.27.5**（`go.mod` 与 CI matrix
  同步），修复 Go 1.27.3 标准库的 GO-2026-7038/7049/7051/7052/6859；`govulncheck` 在
  1.27.5 下 0 漏洞。
- `ant-mobile` 的 Toast 视口与 MobileToken 主题注册表改用弱引用键并顺带清理死条目，
  消除多窗口/反复建主题时的注册表只增不减。

- 修复 `db99e4b` 编码损坏导致失效的三个 GitHub Actions 工作流
  （`.github/workflows/{ci,preview,release}.yml`）：恢复合法 UTF-8 与原换行，
  MyGo CLI 版本统一到 `v1.0.0-beta.14`，`actionlint` 校验通过。
- CI：竞态检测纳入 `./ant-mobile/...`；覆盖率口径加入 `ant-mobile` 单测
  （实测约 88.2%），门槛由 90 调整为 86 并同步注释。
- 取消跟踪内部代理记忆目录 `.workbuddy/`（保留本地文件）并加入 `.gitignore`。
- `ant-mobile`：Toast 视口安装由进程级布尔改为按窗口（`ui.Context`）幂等记录，
  修复多窗口 / 多 Tester 下仅第一个窗口安装 antd-mobile 视口的问题。
- `internal/check`：裸颜色检查改为按方法名匹配，不再漏检 `s.RGB` / `s.Hex`
  等别名调用；`ant-mobile` 组件中的 36 处固定视觉基准色（遮罩 / 阴影 / 骨架 /
  上传遮罩等）集中到 `cssbase.go`（`overlayBlack` / `darken` 等），豁免清单登记
  `cssbase.go`。
- 文档：`AGENTS.md`、`README*.md`、`CONTRIBUTING.md`、`docs/guides/faq.md`、
  `docs/design/*` 等当前基线由 `v1.0.0-beta.13` 同步为 `v1.0.0-beta.14`
  （历史 tag / 迁移器说明保留原版本）；移除 `ant-mobile/tabs.go` 冗余 `_ = sp`。

### 桌面端 antd 6 / 移动端 antd-mobile 5 交互状态与动效对齐

- **桌面端（antd 6.7.2）**：新增 `internal/motion.go`（精确 CSS/antd 缓动与
  100/200/300ms 动画）；Popover/Popconfirm/ContextMenu 等浮层 `zoom-big` 200ms、
  Select/Dropdown/Cascader/TreeSelect/组合框 `slide-up` 200ms、Tooltip
  `zoom-big-fast` 100ms；Button/Input/Select 200ms 颜色/阴影过渡；
  Checkbox/Radio 勾选图标 200ms `EaseOutBack` 弹出与颜色过渡、Switch 200ms
  ease-in-out、Tabs 页签 300ms 颜色过渡 + 线型页签全局墨条 300ms 滑动、Alert
  关闭 300ms 收起淡出、Modal/Drawer 遮罩淡入 + 面板 300ms 入退场、
  Pagination/Tag/Pagination 箭头 200ms 交互过渡。
- **移动端（antd-mobile 5.43.0）**：PullToRefresh 接入真实下拉手势与刷新文案；
  FloatingBubble 改为默认纵向拖动 / 窗口边界 / 可选磁吸 + spring 与 opacity 过渡
  （新增 `FloatingBubbleAxis/Magnetic/Offset/OnOffsetChange`）；FloatingPanel
  spring 高度动画 + 速度惯性 + `FloatingPanelInertiaFactor`；Collapse 高度 spring
  展开收起；Tabs 墨条 spring 滑动 + 自动滚动居中 + 30px 渐变遮罩 + ←/→ 键切换；
  CapsuleTabs/JumboTabs 自动滚动与遮罩；Segmented thumb 0.3s 品牌曲线平移；
  Input/SearchBar 清除按钮不可聚焦保持输入焦点 + 按压 Weak 色，SearchBar 清除
  按 onlyShowClearWhenFocus；Dropdown 遮罩淡入 + 面板弹簧滑入；PasscodeInput
  聚焦描边光晕 / 光标闪烁 / `PasscodeError` 抖动；VirtualInput 聚焦光标与清除
  显隐；ImageViewer 轻点关闭 + 遮罩淡入；InfiniteScroll threshold 250；
  ToastDuration(0) 常驻；Button opacity 150ms；各进度 / 评分 / 骨架动效曲线按 CSS。
- 同步更新 `docs/design/11-antd-audit.md` §7 与 `docs/design/16-mobile.md` §12.7
  的逐控件交互/动效复核记录及 API 基线。
- 复核修正：`SearchBar` 清除按钮恢复 antd-mobile 默认（有内容即显示，新增
  `SearchBarClearable` / `SearchBarOnlyShowClearWhenFocus`）；`Dropdown` 面板经
  `ui.AttachTo` 定位到锚点下方并自动翻面；`SwipeAction` 展开时点击内容只收起并
  拦截内容点击；`NoticeBar` 默认开启超宽跑马灯（`NoticeBarScroll(false)` 可关）；
  `FloatingBubble` 松手拖动不误触发点击且拖动中持续回调偏移；`IndexBar` 拖动
  松手不被点击覆盖；`ImageViewer` 单击延迟区分双击缩放；`CenterPopup` 裁切圆角；
  `Switch` 加载弧主题色与文字位移改用 `LivePose` 动画。

### 像素级 / 交互级对齐 antd-mobile v5.43.0

- 以 antd-mobile v5.43.0 CSS / JS 真源逐控件校准几何、颜色、状态与过渡：
  Form/List/Collapse（List 行结构与 1px 边、label 6.8em、必填星号、footer 20/12）、
  Checkbox/Radio（主色圆底 + 原生 Check/Indeterminate SVG、禁用样式）、
  Switch（51×31、把手阴影/位移与 200ms 过渡、轨道文字、loading 旋转弧）、
  Rate（原生星形 SVG 31.2×30、半星裁切与拖动、默认可清除、新增 `RateFloat`）、
  Slider（自绘 3px 轨道 + 28px 白圆 thumb + 三竖条图标、默认 step 1）、
  Stepper（100×28 无边框、FillContent 格、2px 中隔、焦点/失焦格式化）、
  Input/TextArea/SearchBar（清除显隐、取消按钮 17px、聚焦描边/占位色）、
  Selector（重写为 antd 小卡片 + 右下勾选三角，新增 `SelectorMulti`，默认流式 / 网格）、
  Segmented（圆角 2、28px 行高、三层阴影 0.3s 过渡）、Tabs/CapsuleTabs/JumboTabs/SideBar/
  IndexBar/PageIndicator（antd 几何与选中态）、Mask/Popup/CenterPopup（55% 遮罩、
  四向弹簧滑入、缩放/淡入动画、默认不点遮罩关闭）、Dialog/Modal（内容并入 CenterPopup
  卡片，标题/正文/按钮 45px 与 49px 规格）、ActionSheet（Popup 弹簧上滑 + 8px 顶部圆角 +
  SafeArea）、Toast（黑 70% 圆角 8、36px 图标 / 48px 加载圈、20%/80% 定位）、NoticeBar
  （默认 Weak 底白字 40px）、Empty/ErrorBlock（嵌入 antd 原形 SVG 插图）、Result、
  Skeleton（45%/18/65% 与 1.4s 扫光）、Steps（8px 状态圆点）、Card/Badge/Tag/Divider/
  Image/ProgressBar/ProgressCircle/Popover（默认浅色，新增 `PopoverDark`）/FloatingPanel/
  ImageUploader/NumberKeyboard/PasscodeInput/VirtualInput/SwipeAction 等。
- 新增 `FormVertical`、`SwitchCheckedText` / `SwitchUncheckedText`、`NoticeBarWrap`、
  `CascaderViewWith`（保留原 `CascaderView` 签名）等兼容 API；样式铁律把组件级 CSS
  像素基准集中登记到 `ant-mobile/cssbase.go`。
- 同步更新 `docs/design/16-mobile.md` §12.6 与 `api/ant-mobile.txt`。
- 全控件复核补漏：Footer/WaterMark（-22°、24×48 gap、120×64 tile、黑 15%）/
  Ellipsis/Avatar/Button/Image（默认 `fit=fill`，新增 `ImageFitFill`）按 antd 默认值
  修正；DialogAlert 单按钮、Modal 正文下边距、ActionSheet 默认无取消区且
  `closeOnAction=false`（新增选项）、NoticeBar 跑马灯（2s/50px/s）与 `NoticeBarOnClose`、
  NumberKeyboard 键区（0 占 2/3 + extra，退格/确认列 48/144）、ImageUploader 上传
  遮罩文案、PasscodeInput 默认密码点/分隔线、SwipeAction 默认 Light 底色、Popover
  默认浅色+阴影、ProgressCircle 0.35s 过渡、SpinLoading 0.8s 旋转 + 1.2s 呼吸、
  Skeleton margin 折叠等效、List/CheckList/Form 文本与箭头细节；Cascader 弹层高度
  裁切修复。
- 复核修正：`DialogAlert` 现在真正只渲染确认按钮（`hideCancel` 生效）；`CenterPopup`
  右上关闭图标可关闭弹层；`CheckList` 对勾作为行尾 extra 右对齐且始终预留 12px
  左间距，禁用仅淡化内容子项；`Selector` 网格末行用占位补齐（列宽与固定列数一致）；
  `Avatar` 修复默认圆角被零值覆盖成直角的问题（默认 4px）；`Button` 无边框样式高度
  按 `border-width=0` 计算；示例 Popup/CenterPopup 补关闭图标与点遮罩关闭。

### 新增 / 修复（移动端 ant-mobile 控件补全）

- **按 `docs/design/16-mobile.md` §6 清单补全移动端控件与真实交互**：
  - 新增 `Card`、`Ellipsis`（可展开收起）、`ScrollMask`、`SpinLoading` / `Loading`、
    `DotLoading`、`Popover`、`Image`、`CheckboxGroup`、`Calendar`、`CascaderView`、
    `CascadePicker`、`CenterPopup` 导出；`inventory_test.go` 新增导出符号存在性校验。
  - `Picker` / `PickerView` 支持多列；`CascadePickerView` 支持任意深度联动；
    `Cascader` / `CascadePicker` 确定回调返回完整路径；`TreeSelect` 支持多选。
  - `Stepper` 换肤为 antd-mobile「− 数值 +」并可输入；`NumberKeyboard` 补右侧竖排
    退格 / 确认列与自定义键；`Swiper` 接 `mobile.PageView` 手势与自动播放 / 循环；
    `SwipeAction` 接 `mobile.SwipeRow` 真实横滑；`WaterMark` 支持旋转；`IndexBar`
    支持按下滑动定位与索引气泡；`FloatingPanel` / `FloatingBubble` 支持拖拽吸附；
    `InfiniteScroll` 经 `InView` 触底并支持加载中 / 失败重试 / 没有更多三态；
    `ImageViewer` 接 `PageView` 与 `Zoomable` 捏合缩放；`CenterPopup` 居中卡片布局修正。
  - 补齐单元测试（含触摸手势）与 `samples/mobile` 示例；更新 `api/ant-mobile.txt`。
  - 复盘修正：IndexBar 单击 onSelect 只触发一次；SwipeAction 默认底色取主题主色；
    Popover 四向箭头贴边；Card 页脚仅顶部分隔线；CalendarPicker 标题生效。
  - 二次复查修正：PasscodeInput 改用 `ui.OneTimeCodeInput` 支持聚焦与键盘输入；
    FormOnSubmit 底部按钮点击生效；List/Form/Selector/Collapse/ActionSheet/Tabs/TabBar
    分隔线改为单边 1px；Popover 支持 Esc 关闭；TreeSelect 子级缩进。
  - 三轮补全：Calendar 改为自建月视图并新增 `CalendarRange` 区间选择、
    `CalendarMinDate` / `CalendarMaxDate` 与月份切换（`Locale` 新增日历文案字段）；
    InfiniteScroll 新增 `InfiniteScrollHasMoreSignal` 信号驱动三态；
    TreeSelect 新增 `TreeSelectOnCheck` 区分勾选 / 取消回调。

## [2.0.0-rc.2] - 2026-12-18

### 修复（模块可下载性）

- **修复 `v2.0.0-rc.1` 无法经 Go 模块代理下载**：`v2.0.0-rc.1` tag 指向的提交仍含 1412 张
  中文 / 全角标点文件名的逐示例截图基线，Go 模块 zip 规则拒绝非 ASCII 路径
  （`malformed file path ... invalid char`），`proxy.golang.org` 与 `goproxy.cn` 打包均
  返回 404。当前 `main` 已将基线文件名改为 ASCII（`internal/golden.ControlFile`），并
  在 `.gitattributes` 将 `samples/testdata` 标为 `export-ignore`；以当前 `main` 重新发布
  **`v2.0.0-rc.2`** 预发布标签，`go get github.com/lishuangquan1987/mygo-antdesign/v2/ant@v2.0.0-rc.2`
  可正常经模块代理下载。`v2.0.0-rc.1` 保留为历史标签，不再修复。
- 其他收录自 `v2.0.0-rc.1` 之后的控件、Gallery 与文档修复（见下方各节）。

### 变更（仓库与发布）

- **`next/v2` 合并入 `main`**（2026-12-17），`main` 成为 v2 主线，`release/v1` 为冻结的
  v1 legacy 维护分支；远端 `next/v2` 删除，CI push 触发分支收敛为 `main` 与 `release/v1`。
- **v2 首个发布标签改为 `v2.0.0-rc.1`（预发布）**：当前 `go.mod` 仍依赖
  `github.com/egoist/mygo v1.0.0-beta.13`，正式版 `v2.0.0` 待 MyGo v1.0.0 发布后升级依赖并
  重跑全量视觉回归再打；预发布 tag 也不会被 `go get .../v2@latest` 误选为稳定版。
- **发布 workflow 双线隔离**：`release.yml` 所有任务限定 `v2.*` tag，误为 v1 tag 建
  GitHub Release 不会构建/发布任何产物，也就不会覆盖 v2 的 Pages、Homebrew、Scoop。
- **在线预览区分 v1 / v2**：根路径 `/` 恒为 v2 主线，v1 旧版预览归档到 `/v1/`——
  每次 v2 发布时从最新 `v1.x.y` tag 用 v1 源码与 mygo v0.11.1 构建只读快照（含
  `/v1/controls/` 静态文档，脚本见 `tools/pages/v1_archive.py`）；两个加载页分别标注
  `v2 · v…` / `v1 旧版 · v…` 并提供互跳链接。
- README、ADR 0004 与 `docs/design/01/06/15` 同步合并后的分支 / 标签 / 预览状态。

### 新增（MyGo 1.x 全面对齐）

- **补齐 MyGo v1.0 新增控件的封装与示例**（对照 `mygo v1.0.0-beta.13` 导出面）：
  - `ant.DateRangeInput`：原生单框 + 双月范围日历，复用 `ControlOption`（Size / Disabled /
    OnChange / AriaLabel / Invalid / Warning）。
  - `ant.RangeCalendar`：常驻范围日历，`RangeCalendarMonths`、`RangeCalendarOnChoose`。
  - `ant.OneTimeCodeInput`：验证码方格，`OneTimeCodeLength` / `Groups` / `Masked` /
    `Alphanumeric` / `Accept` / `OnComplete` / `OnSubmit` / `AriaLabel` / `Disabled`。
  - `ant.ShortcutRecorder`：快捷键录制，`Placeholder` / `AriaLabel` / `Validate` /
    `OnRecording`。
  - `ant.PreviewCard`：悬停 / 聚焦延迟弹出的预览卡片，`Open` / `Delay` / `CloseDelay` /
    `Placement`，面板采用 antd 浮层外观。
  - 每个控件均有 godoc、单元测试、Gallery 独立页与 4 组合截图基线（控件页 100 → 105、
    示例 354 → 361、基线 1416 → 1444、构造函数 139 → 144）；`docs/design/02` / `10` /
    `15` 与 README 同步更新。
- **生产健壮性加固**：`Locale` 改原子指针替换；`QRCode` 位图缓存加 64 条 FIFO 上限；
  `SpaceCompact` 构建期状态改原子读写。

### 工程化与 CI（2026-12-17 审查优化）

- **发布站点模板化**：`release.yml` 内联的加载页 HTML（曾硬编码「100 个控件页」）与
  base64 python 补丁抽取为 `tools/pages`（`index.html.tmpl` + Go 命令）：控件页数 /
  示例数从注册表注入（Web/WASM 口径 86 页 / 337 示例，桌面口径 105 页 / 361 示例），
  wasm gzip 与体积预算（7 MiB）一并校验；示例分组注册统一收拢到 `samples/alldemos`，
  native 分组由 `alldemos_desktop.go` / `alldemos_web.go`（`js && wasm`）按平台自动排除。
- **文档口径修正**：README 的「100 documented control pages」「planned v2.0 will target
  MyGo v1.0」、AGENTS.md 与 `docs/design/06` 中残留的 MyGo v0.11.1 口径均改为 v2 现状；
  `tools/docsite` 守卫新增发布页计数不得硬编码的检查（覆盖 workflow 与模板）。
- **CI 稳定性**：macOS 视觉回归移入新增的 `nightly.yml`（定时 + 手动），主 CI 只跑
  ubuntu 视觉回归，避免 macOS runner 排队把 main 标红；Windows / macOS 任务从
  build + vet 升级为额外跑 `go test ./ant ./internal`；覆盖率步骤加 90% 下限门禁；
  `nightly.yml` 附带 benchstat 趋势对比（与上次产物）与 govulncheck 漏洞扫描。
- **预览通道**：新增 `preview.yml`，`main` push / PR 构建 Web/WASM 站点（含静态文档）
  作为 Actions artifact（`gallery-preview-web`，保留 14 天），并新增 `make web` 本地复现。
- **MyGo 版本一致性检查**：`internal/check` 新增 `checkMygoVersion`，校验 Makefile
  的 `MYGO_VERSION` 与各 workflow 的 `cmd/mygo@v...` 和 `go.mod` 一致（v1 归档固定
  v0.11.1 的行豁免）；`docs/design/15` 补升级 MyGo 依赖的检查清单。
- **主题切换评估**：`docs/design/04` 记录 v2 保留模式下整树重建的原因与「全面动态主题」
  列入 2.x 的结论。
- **v1 回流**：`release/v1` 同步 CI 稳定性修复（`69b7426`：macOS 视觉回归移入 nightly）。
- **测试补强**：`tablePageWindow` 各形态、`inputStatusColor`/构建期校验态分支、Steps
  点击与副标题/详情及竖向/点状/小号布局、Cascader Esc 关闭与 AllowClear、TreeSelect
  清空/禁用/未知 key、构建期全局状态的并行契约（`ui.TakeTurn`）、`tools/pages` 工具、
  `internal/check` 版本漂移检测。
- **Notification 能力补齐**：新增 `NotificationDuration`（到点自动关闭，默认常驻）与
  `NotificationAction`（底部操作按钮，点击先关闭再回调），示例与测试同步；仅剩 key
  就地更新仍由 `Notify` 承担。

### 修复（v2 收尾）

- **Gallery 示例覆盖补齐**：`Tree` 页新增「受控展开集合」示例（`TreeExpanded` 绑定
  `ui.Set[string]`，按钮增删分支并显示已展开数量），覆盖守卫唯一待补白名单清零；
  示例片段 353 → 354、逐示例基线 1412 → 1416（4 张新基线）。
- **`FormItem` 校验错误描边实时跟随**：配合 `FormItemValue` / `FormItemRules` /
  `FormItemDepends` 时，子控件（TextInput / TextArea / NumberInput / Select /
  SelectMulti / Cascader / TreeSelect / DatePicker / ColorPicker / 大文本缓冲输入）
  的校验错误描边随信号即时出现与消失（此前错误文案实时刷新、描边停留在创建时快照）；
  新增 `TestFormItemInvalidBorderReactive` 回归测试。
- **v1.0.2 维护标签**：`release/v1` 反向移植 ASCII 截图基线命名与跨平台视觉容差并打
  `v1.0.2`（tag-only，不建 GitHub Release）；修复 v1.0.1 无法经 Go 模块代理下载的问题。
- **修复 `go get .../v2` 无法通过模块代理下载**：`samples/testdata/golden/controls/`
  下 1412 张逐示例截图基线原文件名含中文与全角标点（`、（）`），Go 模块 zip 规则拒绝
  非 ASCII 路径（`malformed file path ... invalid char`），v1.0.1 与 v2.0.0-rc.1 都因此
  无法被 `proxy.golang.org` 打包。现改为 ASCII 文件名
  `<分组 ASCII 标识>-<示例序号>-<组合>.png`（`internal/golden.ControlFile`，测试与
  `tools/docsite` 共用）；`internal/check` 新增模块路径守卫，禁止再引入非 ASCII 文件名。
- **修复 CI 视觉回归跨平台误报**：逐示例画布按内容自适应高度，Linux / macOS 字体度量
  会让部分示例高度差 8–72px，原比对直接判「尺寸不同」。`internal/golden` 新增
  `CrossPlatformAutoHeight`（固定宽度、允许高度差 ≤128px，超出区域按画布底色补齐后
  计入像素占比），逐示例测试启用；`Exact` 与固定尺寸的 Gallery 比对语义不变。
- **修复 `samples/typography` 的「固定底部」持续请求帧失败**：吸底元素在滚动容器内
  首帧后可能需要一次布局收敛（非持续动画），测试改为允许一帧收敛后再判定。
- **`ModalOnCancel` 不再被程序化 `open.Set(false)` 触发**：Modal 用内部代理信号驱动
  `DialogBase`，区分用户取消（取消 / 关闭按钮、遮罩、Esc）与受控关闭；新增回归测试。
- **MyGo 1.x 合规**：`mygo vet .` 由 351 项降至 **0 项**——
  - 示例与控件里一次性读取 `c.Theme()` / `c.Preferences()` 的视图主体统一标记为
    `ui.Untrack(...)`（视图只运行一次，主题切换由 `ant.Apply` + `DynamicOn` 重建）；
  - `samples/table` 不再在视图主体 `chosen.Add(0)`，改用 `ui.NewSet(0)`；
  - `samples/native` 的返回 / 前进示例改为信号绑定读取 `rt.Location()`，点击后位置
    文本实时更新（此前只读一次）。
  - CI 与 `make mygo-vet` 增加 `mygo vet .` 门禁。
- **CI 单元测试任务安装中文字体**：`gallery` 的窄屏工具条 / 输入框文字墨迹断言依赖
  中文字体度量，Ubuntu runner 默认缺少 `fonts-noto-cjk`，导致 `TestNarrowToolsCompact`
  与 `TestPageSwitchKeepsInputTextInFrame` 失败；与视觉回归任务统一安装。

## [2.0.0-rc.1] - 2026-12-17

> 首个预发布：基于 `github.com/egoist/mygo v1.0.0-beta.13`；MyGo v1.0.0 正式版发布后升级
> 依赖、重跑全量视觉回归并发布正式版 `v2.0.0`。

### 迁移（MyGo 1.0 保留模式 + 信号）

- **`next/v2` 成为独立主版本，模块路径切换为
  `github.com/lishuangquan1987/mygo-antdesign/v2`**；v1.x 继续留在 `release/v1`
  （模块路径 `github.com/lishuangquan1987/mygo-antdesign`，依赖 MyGo **v0.11.1**），
  两条线不能混进同一个二进制。Go 只允许 v2+ 带 `/vN` 主版本后缀，v1 没有 `/v1` 路径
  （`/v1` 会被 Go 判为非法模块 / 版本组合），所以两条线的标准路径就是无后缀的 v1 与
  `/v2` 的 v2。选择依据见
  [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md) 与 README 顶部的
  「Two release lines」/「v1.x / v2.x 双线」。
- 依赖升级为 **`github.com/egoist/mygo v1.0.0-beta.13`**（MyGo 1.x 预发布；正式
  v1.0.0 发布后可升级并重跑视觉回归）。使用官方 `mygo migrate-ui` 完成机械改写
  （上游 `Theme.Space(n)` 与 `ant.Space` 同名的工具 bug 以修补后的临时工具副本
  绕过，不改 MyGo 依赖源码；过程见 [docs/design/15](docs/design/15-v2-migration.md)）。
- **`ant` 全量 API 改写为保留模式**：构造函数不再接收 `c *ui.Context`；
  有状态绑定由 `*T` 改为 `*ui.Signal[T]`（切片用 `ui.NewSignalFunc`，多选用
  `ui.NewSet`）；`open` 等布尔状态为 `*ui.Signal[bool]`；事件走 `OnClick` /
  `OnChange` / `OnSubmit` 回调；样式改 `el.Style(s.X(...))` 与状态属性
  （`s.Hover` / `s.Pressed` / `s.Disabled` / `s.FocusWithin`）；内部状态用
  `ui.NewSignal` 替代 `ui.Local` 与每帧轮询。
- **数据驱动控件**：`List` 改为泛型 `List[T,K,V](items, key, row, opts...)
  *ui.ListElement[T,K]`（`ListSelected(*ui.Signal[K])` / `ListSelection(*ui.Set[K])`）；
  `Table` 保留数据参数与 `TableCurrent(*ui.Signal[int])`、`TableSelection(*ui.Set[int])`、
  `TableSelectionOf(*ui.Set[string])`；`Tree` 新增 `TreeExpanded(*ui.Set[string])`，
  `TreeSelected`/`TreeAllExpanded` 改收信号；`GridView` 改泛型数据驱动；
  `Upload` 收 `*ui.Signal[[]UploadFile]`；`Transfer` 右列收 `*ui.Signal[[]string]`。
  `Modal`/`Drawer`/`Popover`/`Notification`/`Tour`/`Confirm`/`FindBar` 的 `open` 改收信号。
- **v2 行为调整**（逐项见 [docs/design/15](docs/design/15-v2-migration.md) §3.1）：
  选择/输入类 `AllowClear` 有值即显示清除按钮（不再悬停/聚焦门控，触屏可用）；
  `OnChange` 只在值真正变化时触发；`FormItem` 错误/帮助文案实时更新（子控件描边
  在后续修复中已改为实时跟随）；`Breadcrumbs` 的 `Href` 走 `c.OpenURL`
  （`c.Router()` 已移除），站内跳转由调用方 router 在 `OnClick` 处理；
  `ModalOnCancel` 只在用户取消（按钮 / 遮罩 / Esc）时触发；`Carousel` 箭头贴齐内缘、
  自动播放用 `c.After`；`SkeletonActive` 在 v2 Tester 下真正持续呼吸。
- **主题**：`ant.Apply(token)` / `ant.Sub(token)` 不再收 `c`；视图只运行一次，
  启动时在视图内 `ant.Apply(ant.Light())`；运行时切换亮暗/密度/品牌色/字号需在
  事件回调再次 `ant.Apply` 并重建依赖样式的子树（Gallery 用主题修订信号 +
  `ui.DynamicOn` 重建，详见 README 的 v2 使用节与迁移台账）。控件颜色/间距仍走
  主题与 `internal` helper，不新增裸色/裸间距。
- **`ant` 测试全量迁移**：33 个测试文件改用信号与 MyGo 1.0 `ui.Tester` API
  （`ClickAt(ui.Point)` / `MoveTo` / `Press` / `Advance` / `FrameRequested` 等）；
  AllowClear 恒显、Segmented 仅变化回调、骨架持续动画等按 v2 语义更新断言；
  `go test ./ant` 全绿。
- **samples / Gallery / 文档**：14 个示例分组的 `demo.go` 全部迁移（`View` 为 `func()`，
  `TODO(mygo 1.0)` 为 0，示例内容与 tag 保留）；Gallery 状态信号化、主题切换重建根视图、
  窄屏/代码展开/搜索/复制等交互保持；`quickStart`、教程 01、README Quick start /
  Install / Theming 改为 v2 用法并明确 v1.x 对照。`samples/button`、`samples/typography`、
  `tools/docsite`、`docs/tutorial`、`internal` 测试与 Gallery 非基线测试通过。
- **视觉基线 v2 重生成**：`samples/testdata/golden/controls` 1412 张（353 示例×4 组合，
  两次独立渲染逐字节一致后替换；RemoteImage 基线改由本地 httptest 固定图，消除外网
  时序漂移）；`samples/golden` 4 张 Gallery 基线与 `docs/images` 截图同步更新。
  相比 v1：修复 Alert/Tour/Notification/FindBar 的 `ui.Show` 父级挂载、Pagination
  快跳最小宽度、小档输入描边、SelectMulti 禁用观感、Drawer 4px 外距、List 行
  `RowStyle` 被 `SelectionColor` 重置等回归，其余差异为 MyGo 1.0 原生控件/渲染
  变化与有意行为调整（归类见 [docs/design/15](docs/design/15-v2-migration.md) §3.2）。
- **API 基线**：`api/ant.txt`、`api/internal.txt` 已按 v2 导出面重新生成（`apidiff`
  固定版本同 Makefile）；v1.x 的 API 兼容基线保留在 `release/v1`。
- **README**：新增「Two release lines」/「v1.x / v2.x 双线」对照表，详细说明
  v1.x（MyGo v0.11.1，立即模式）与 v2.x（MyGo v1.x，保留模式+信号）的导入路径、
  依赖版本、状态/事件/样式写法与已知行为差异；Quick start/Install/Theming 更新为 v2；
  `docs/tutorial/01-getting-started.md` 全文改 v2 并保留 v1.x 对照小节。
- **发布模型（方案 A）**：合并后 `main` / v2.x 是唯一正常发布主线（GitHub Release、
  Pages、Homebrew/Scoop、预构建安装包只发 v2.x）；`release/v1` 冻结为 legacy 维护线，
  v1 关键 bug 修复通过**仅打 git tag `v1.x.y`、不创建 GitHub Release** 交付。Go module
  按 tag 解析，`go get .../ant@latest` 仍能拿到最新 v1 tag；只有分支提交没有 tag 不会被
  `@latest` 拉取，已固定旧版本需显式升级。详见 [docs/design/15 §3.4](docs/design/15-v2-migration.md)
  与 [ADR 0004](docs/decisions/0004-v2-dual-track-mygo-1.md) 决策 3/5。

### 已知限制（v2.0.0-rc.1）

- 依赖 MyGo v1.0 预发布版 `v1.0.0-beta.13`；MyGo 正式版发布后需升级并重跑视觉回归。
- 控件 `options / groups / nodes / suggestions` 等切片参数为创建时静态数据（需刷新用
  `ui.Dynamic`）；动态选项（信号）列为后续增强。
- `FormItem` 子控件 `Invalid` 描边在 v2.0.0-rc.1 时未随校验结果响应式更新（已修复）；`FindBar` 为自绘 ant 外观；
  `GridView` 收缩旧 `GridState` 选择/滚动能力（用原生
  `ui.GridView().Select/SelectMany/ScrollTo`）。
- 主题/密度/字号/品牌色运行时切换需要重建（Gallery 已封装；应用可直接 `ant.Apply` +
  `ui.DynamicOn`，或事件里重新构建视图）。

## [1.0.1] - 2026-12-16

### 修复（v1.0.1）

- **Markdown 示例的 emoji 基线跨机器不稳定**：「Markdown 语法扩展」示例用系统 emoji
  字体渲染 `✅`，不同 Windows 机器的 Segoe UI Emoji 字体会产出不同字形（白边绿底方框 vs
  彩色勾选），导致 4 张逐示例基线在基线平台也会失配。示例表格状态改用稳定文字「完成」，
  并重生成 4 张基线（此前 v1.0.0 的基线提交在本地也复现不一致）。
- **清理 148 个孤儿截图基线**：`samples/testdata/golden/controls/` 里残留着
  「输入框」分组序号整体后移前的 37 个旧标题 × 4 组合文件（如 `输入框-20-时间禁用`、
  `输入框-44-数字带单位` 等）；它们不被任何示例引用。已按当前注册表实际渲染出的
  文件名集合删除，基线目录从 1560 张回到 **1412 张（353 示例 × 4 组合）**。
  文档中误写的 1560 / 352 同步改为 1412 / 353。
- **发版文档口径对齐**：`docs/design/06`、`07` 的 Go 版本 1.27.4 → 1.27.3、版本状态
  改为 v1.0.0 已发布（2026-12-16）、过期「尚未实现」说明修正。

## [1.0.0] - 2026-12-16

### 新增（wasm 窄屏适配）

- Gallery 编译为 wasm 后在窄于 768px（antd `md` 断点）的浏览器窗口自动切换
  到手机布局：隐藏固定侧栏，顶栏汉堡按钮唤出 `ant.Drawer` 承载导航（点项自动
  关闭）；工具条在窄屏改为每组独占一行；总览卡片不再预留侧栏宽度。桌面因
  `MinWidth=960` 永远走原布局，视觉零变化。详见 `docs/design/07-samples-gallery.md` §12。
- 窄屏下超宽示例（Transfer 双栏、宽表格等固有宽度超出屏宽的内容）不再被卡片
  右缘裁切：示例预览套双向滚动容器（antd 文档 demo 预览区同为 overflow: auto），
  手指左右拖动可见全部内容；竖向拖动仍由页面滚动接管；滚动位置按页保存。
- 总览卡片点击进入控件页时同步 wasm 深链的 URL hash（此前分享链接落在总览）。

### 优化（Gallery 手机端体验）

- **触控目标全部达标**（Apple HIG / Material 44px 标准）：汉堡按钮 44×44；
  抽屉导航项 44px、分类头 36px（仅触屏抽屉，桌面侧栏不变）；工具条分段
  控件 Large 档（36px）；品牌色色板 20→36px 且间距拉开；卡片操作按钮
  24→32px。此前 20–28px 的目标在手机上几乎点不中。
- **总览页两列卡片**：窄屏列宽下限 210→160px 走两列、卡片高度 120→72px
  （宽屏不变）。此前单列 120px 高，7 张「通用」卡片就占满一整屏。
- **亮暗切换收进顶栏**：手机上最常用的操作一键直达，同时工具条纵向占用从
  每组一行（约 265px）压缩到两行（约 100px），首屏多出约 150px 展示内容。
- **安全区**：窄屏根容器读取 `c.SafeArea()` 做内边距，内容不再被刘海 /
  状态栏（顶）与手势条（底）遮挡。
- **卡片内边距收紧**：窄屏把标题区 / 预览区 / 操作条 / 代码区 / 总览页的
  水平内边距从 32px 收紧到 16px，预览视口宽度多出 32px。
- **浏览器返回键 / 返回手势可用**：新增 `hashchange` 监听（`watchHashPage`
  + `applyHashPage`），手机上返回手势、桌面返回键切换控件页立即生效。此前
  返回只改 URL hash、界面不动，看起来「没反应」；深链 `#/页名` 首帧直达不受影响。
- 新增 5 个回归测试：触控目标尺寸阈值（44/36/32px）、顶栏亮暗切换、
  工具条两行紧凑排布、卡片内边距收紧、hash 页名解析（合法 / 未知 / 未变化）。
- 已在真实浏览器以 390×844 视口核对：总览两列卡片、内容页两行工具条、
  Transfer 横向滚动、`#/Table` 深链与 hash 切换均正确，右内缘无裁切。

### 修复（触屏与键盘可达性）

- `AllowClear` 的清除按钮不再依赖悬停：输入类（TextInput / TextArea /
  NumberInput / 大文本缓冲输入）有值即显示（对齐 antd 6.7.2 genAllowClearStyle，
  本就没有悬停门控）；选择类（Select / SelectMulti / SelectSearch / Combobox /
  Autocomplete / Cascader / TreeSelect）改为「悬停或持有焦点或设备不能悬停」
  三条件之一（对齐 antd Select 样式的 `&:hover, &:focus-within` +
  `@media(hover:none)`）。此前手机（触屏无悬停态）上清除按钮永远无法出现，
  键盘 Tab 聚焦时也不显示。新增 `ant/allowclear_test.go` 三个回归测试。

### 新增（第九轮 API 终检，打 tag 前）

- `PresetMagenta` / `ColorMagenta`：官方洋红色板（`generate("#EB2F96")` 亮暗
  两套，先用官方算法逐值验证既有色板后同法生成）；`TagMagenta` 从「紫 + 红」
  混色近似改为官方色板。`ButtonColorKind` 补齐 antd 6.7.2 Button color 枚举
  中的 magenta（其余 9 个取值因本库色板未收录暂不导出，godoc 已注明）。
- godoc 示例守卫 `TestGodocExamplesRun`：解析 example_test.go，断言每个
  Example 的函数体内带 `// Output:` 注释（go/doc 识别的正是这个位置）。

### 变更（破坏性）

- **`SplitSize(*float32)` → `SplitSizeDIP(*float32)`**：分隔面板首栏尺寸是裸
  DIP，按 R5 补 `DIP` 后缀（同 `AffixTopDIP` / `IconSizeDIP`）；初始值改用
  主题单位（50 / 25 单位），紧凑密度下自动缩小。台账见
  `docs/design/14-api-review-1.0.md` §5.15。

### 修复

- Gallery 两个独立的步骤条示例（当前步状态 / 条目状态）此前共用同一个
  `ui.Local` 状态键，点击其中一个会同步改动另一个的当前步；已改用各自的键。
  同时新增 `TestUncontrolledStateIsolation`，固化「库内自管状态在多实例间隔离」这一契约。

### 变更（破坏性，API 易用性第七轮）

- **`PaginationPageSize(*int)` → `PaginationPageSize(n int)`**：每页条数改为调用方
  只给初值、之后由控件自己保存（与 `TablePageSize` 同一约定），常规用法不再需要
  为页码大小声明一个状态变量。台账见 `docs/design/14-api-review-1.0.md` §5.13。

### 新增（API 易用性第七轮）

- `Title(c, s, level, opts ...TypographyOption)`：标题与 `Paragraph` 共用文本属性
  （`TextCopyable` / `TextEllipsis` / 语义色等，antd 的 Title 同样继承 Text 的属性）。
- `PopoverTitle(s)`：气泡标题（600 字重 + 1px 分隔线），不必在内容里手写加粗标题。
- `TagPreset(ant.PresetPurple)`：一行取色板预设色标签（`TagColor` 继续用于任意色值）。
- `BadgeDot(c, fn, opts ...BadgeOption)`：红点颜色可用 `BadgeColor` 覆盖（如「在线」
  用成功色）。
- `SidebarItem` 的 `id` 留空时回退 `label`（与 `AnchorItem.ID` / `TransferItem.Key` /
  `TreeNode.Key` 同一约定）。

### 变更（破坏性，冗余选项移除）

- **移除 `StepsError(i)`**：它只在「第 i 步恰好是当前步」时生效，等于
  `StepsStatus(ant.StepError)` 的一个更弱、更容易踩空的重复写法。步骤状态统一为
  两种表达——当前步用 `StepsStatus(...)`，任意一步用 `StepItem{Status: ...}`。
  台账见 `docs/design/14-api-review-1.0.md` §5.12。

### 补齐（共享选项不再被静默忽略）

以下选项此前传给对应控件会被静默忽略，现已生效（`ControlOption` 的「同一语义、
处处同名」承诺又少了 19 个例外）：

- `AriaLabel`：Link / Checkbox / CheckboxState / CheckboxGroup / Radio / Segmented /
  Toggle / ToggleGroup；并修复 ColorPanel（godoc 一直声明可用，实现漏接）。
- `AllowClear`：SelectSearch / Combobox / Autocomplete（悬停时出现清除按钮，
  SelectSearch 按 antd 以清除按钮替代下拉箭头）、TextInputBuffer / TextAreaBuffer。
- `Placeholder`：TokenField（显示在标签后的输入位）。
- `Invalid` / `Warning`：DateInput / TimeInput / DateRangePicker 显示语义色描边。
- `TablePageSize(n)` 单独传入即分页：页码默认由控件自己保存，不再要求与
  `TableCurrent` 成对使用（此前只传它会被静默忽略）。

### 新增

- `TagColor(ui.Color)`：自定义实底标签（antd `color` 传任意色值），预设色仍用
  `TagSuccess` / `TagPrimary` 等。

### 修复（Gallery）

- 两个写了却从未注册的示例片段（`timelinepending`、`stepperrange`）已清理；
  「指定出错步骤」示例改用 `StepItem.Status`；新增「日期校验态」示例；
  标签 / 标签输入 / 缓冲输入 / 表格分页 / 自定义候选示例展示上述新行为。
  适用矩阵与各控件 godoc 的生效范围声明已逐格对账。

### 变更（破坏性，打 tag 前可选参数降为 Option）

- **可选参数不再要求调用方提供，未指定即用默认值**（用户反馈：API 要对调用者
  简洁，特殊需求用 Option 定制；台账见 `docs/design/14-api-review-1.0.md` §5.11）：
  - `Slider(c, value, lo, hi, opts...)` → `Slider(c, value, opts...)`：取值区间默认
    0–100，用共享选项 `NumberRange(lo, hi)` 调整。
  - `Rating(c, value, max, opts...)` → `Rating(c, value, opts...)`：满分默认 5，
    用 `RatingMax(n)` 调整。
  - `Collapsible(c, label, open, fn)` → `Collapsible(c, label, fn, opts...)`；
    `AccordionItem(c, title, open, fn)` → `AccordionItem(c, title, fn, opts...)`：
    展开状态默认由控件自己保存，调用方不必再声明状态字段；初始展开用
    `CollapsibleDefaultOpen()`，需要程序控制时用 `CollapsibleOpen(*bool)`。
  - `SidebarSection(c, title, open, fn)` → `SidebarSection(c, title, fn, opts...)`：
    默认是不可折叠的分组（原 `open` 传 `nil` 的含义）；可折叠用
    `SidebarSectionCollapsible()`（状态由控件保存）或 `SidebarSectionOpen(*bool)`
    （受控）。
  - `Split` / `SplitVertical` / `SplitPercent` / `SplitVerticalPercent` 的位置指针
    从第二个位置参数移除：分隔条位置默认由控件自己保存；需要程序控制时用
    `SplitSizeDIP(*float32)`（尺寸，裸 DIP）或 `SplitRatio(*float32)`（百分比）绑定。
- **修复 `NumberStep` 对 Slider 不生效**：此前该选项被静默忽略（Gallery 的
  「固定步长」示例声称吸附但实际连续），现在取值按步长吸附。

### 变更（全量 API 终检：简洁性与可定制性）

- **数据条目 Key/ID 留空回退 Label**：`TransferItem.Key` 与 `AnchorItem.ID` 不再
  必填——`Transfer` / `Anchor` 入口把留空的 Key/ID 回退为 Label（不改调用方切片），
  与 `TreeNode.Key` / `CollapseItem.Key` / `ContextMenuItem.ID` / `TableColumn.ID`
  的既有约定对齐；最简用法 `ant.Anchor(c, active, []ant.AnchorItem{{Label: "介绍"}})`。
- **Modal 补齐 antd 可定制项**：新增 `ModalWidth(units)`（面板宽度，默认 130 单位
  = antd 520px，传大宽度不会被默认上限钳回）；新增 `ConfirmDanger()`（确认框的
  确定按钮转危险色，删除类操作用；与 `PopconfirmDanger()` 命名一致）。
  台账见 `docs/design/14-api-review-1.0.md` §5.10。
- 受视觉变化影响的 8 张逐示例基线（反馈-02 / 反馈-19）需在基线平台（Windows）
  `make baselines` 重新生成；非基线平台按 manifest 跳过比对。

### 变更（破坏性，打 tag 前提示类 API 一行化）

- **提示类构造函数的可选文案从位置参数降为 Option**（用户反馈：弹提示应一行
  调用，不应把细节暴露给调用者拼凑；台账见 `docs/design/14-api-review-1.0.md` §5.9）：
  - `Notify(c, title, description string, opts...)` → `Notify(c, title string, opts...)`，
    新增 `NotifyDescription(s)`；一行错误提示即 `ant.Notify(c, "这是一个错误", ant.NotifyType(ant.StatusError))`。
  - `Notification(c, open, title, description string, opts...)` → `Notification(c, open, title string, opts...)`，
    新增 `NotificationDescription(s)`。
  - `Confirm(c, open, title, message string, opts...)` → `Confirm(c, open, title string, opts...)`，
    新增 `ConfirmContent(s)`；只给标题即可弹出确认框。
  - 形态与 `Alert(c, title, opts...) + AlertDescription` 统一，符合 AGENTS.md 2.3
    「可选数据一律走 Option」公约。迁移：第二个文案参数包一层对应 `XxxDescription` /
    `ConfirmContent` 即可；samples、godoc 示例与迁移文档已同步，API 基线已重生成。

### 修复

- **Gallery 101 页逐页 1:1 视觉全检后的修正**（亮 / 暗 / 紧凑 / 窄窗口全覆盖截图，
  对照 antd 6.7.2 源码；台账见 `docs/design/14-api-review-1.0.md` §5.8）：
  - **Badge / BadgeDot** 改画在锚点的 DrawOver 里：此前走窗口级 Overlay，不随
    滚动容器裁剪，滚出视口的徽标会浮在粘性页头上、被边缘避让钳到视口底边叠在一起。
  - **行内表单**的各字段回到同一行（`FormItem` 的字段容器此前建在 inline 分支
    之前，空的 FillWidth 列把每个字段挤成独占一行并多出空行）。
  - **`SidebarItem`** 的选中 / 悬停底色不再越过右侧分割线。
  - 对照 antd 6.7.2 源码对齐：Table 表头内边距随尺寸档、空数据占位居中、带边框线
    色、表头分隔线、排序箭头；QRCode 白底黑码 + 面板样式 + 默认 160 + 整数模块位图；
    Anchor 连续轨道与标题色；Tree 选中文字色与胶囊；Steps 自定义图标、连接线取色
    （按下一步状态）与紧凑档 1px 连接线；Slider 刻度圆点与刻度文字；Rating 星距；
    NumberInput 步进按钮悬停 / 聚焦才显示；禁用态配色（Combobox / Autocomplete /
    SelectSearch / SearchInput / Toggle / Radio）；SelectMulti 标签尺寸与图标色；
    Card 头部高度与小号内边距；Collapse 族内容区顶边线与圆角 8；Descriptions 冒号 /
    标签色 / 线色 / 内边距；Tag 预设色；Pagination 选项间距与快跳宽度；Statistic
    前后缀字号；Spinner 纵向排布；Alert 带描述内边距；Upload 悬停显示移除、圆角与
    缩略图图标；Transfer 操作按钮状态、面板尺寸、头部与空态；Skeleton 度量与
    宽度规则；Tabs 竖向分隔线；Segmented 圆角与选中块；Timeline 待办尾线；
    FloatButton 方形带文字纵排；Switch 禁用把手阴影；Avatar 对齐；Paragraph
    复制图标紧跟文本；ContextMenu 触发行撑满。
  - Gallery：代码区长行自动换行、去掉双层底色；侧栏选中项居中滚入、分类头间距、
    紧凑档最小宽度；底部安全区避免悬浮按钮压住操作条。新增
    `gallery/audit_full_test.go` 全覆盖截图执行器（逐屏滚动扣掉粘性页头）。
  - 示例修正：ColorPicker 硬编码亮色主色、Sidebar 高度与对齐、Tabs / RichText /
    Empty / Accordion / CodeEditor / Collapse 示例内容与描述。
  - 受影响的 549 张逐示例基线与 4 张 Gallery 级基线重生成。

### 变更（破坏性，1.0 冻结前第六轮 API 全检收口）

- **死导出取消导出（apidiff 确认仅此 2 处不兼容）**：`SelectionBgHover`（全仓库
  零调用，色阶映射体系里唯一「只写不读」的导出，选中项悬停底色可由
  `BgHoverColor(t, t.Accent)` 等价取得）；`CodeEditorBuffer`（不出现在任何
  ant 函数签名、无调用场景的别名导出）。api/ant.txt 基线已重生成。
- 其余本轮修复均为行为与文档修正，不触碰导出面；逐条台账见
  `docs/design/14-api-review-1.0.md` §5.7。

### 修复

- **第六轮全检的行为缺陷修复**（8 组并行复核，逐条经主审源码验证）：
  - `Cascader` / `TreeSelect` 触发器再点击可收起浮层（此前只开不关，
    与 SelectMulti / Popconfirm / ColorPicker 的 toggle 不一致）。
  - `ModalOnCancel` 在点遮罩与按 Esc 时也会触发（此前 godoc 声称四条路径、
    实际只有按钮两条生效——原生 Dismissed 边沿此前未被读取）。
  - `TextCopyable` 的复制按钮回到文本同行末尾（此前因 MyGo 元素创建即挂
    父节点，按钮掉到下一行行首；`withCopyAction` 改收构建闭包）。
  - `CarouselAutoplay` 悬停是真暂停（此前截止期挂起，移出立即补翻一页；
    现在移出后重新起算满间隔）。
  - `AllowClear` 的清除按钮统一为「有值且悬停时出现」（godoc 契约；此前
    TextInput / TextArea / Select 家族有值即常显，与 SelectMulti / NumberInput /
    Cascader 的门控分裂）。
  - 禁用态视觉：Checkbox 族 / Slider / RangeSlider / Segmented / ToggleGroup /
    Rating 星级补关 MyGo 的 50% 自动淡出（显式 antd 禁用色不再被再洗一层；
    Rating 此前与自身「不整体淡出」的注释相反）。
  - `TableBordered` 表头单元格间补竖线（此前仅表体画，表头表体列分隔断裂）；
    虚拟滚动路径的行分隔线统一 colorSplit（此前与全量路径不同色）；
    `TableSelectionOf` 误配 `Table` 的校验改为空表也能当场报错（此前
    `len(keys)==len(rows)` 在空表漏网）。
  - `Progress` / `ProgressCircle` 百分比文字钳制到 0–100（此前 150 显示
    「150%」，与 godoc 的截断声称不符）；线形 success / error 徽标的勾叉
    色改固定白（暗色下 t.Surface 是深色，与 alertGlyph 画法不一致）。
  - `SpaceCompact` 单子项保持完整圆角（此前被裁成只有左侧圆角）。
  - `Combobox` / `Autocomplete` / `SelectSearch` 接通 `OnSubmit`（Enter 未
    命中候选时触发；此前静默忽略且无标注）。`TextInputBuffer` 补接
    `Placeholder`（godoc 与矩阵此前已声称生效）。
  - godoc 失实修正约 30 处（StepsPercent 环形进度、SidebarSection 标题色、
    DateInput / TimeInput 的 InputReadOnly / OnSubmit 实为不生效、AlertBanner
    内边距、List 内边距、cellPad 注释、TableColumn.ID 用途、Avatar 字号、
    OnClick 的 v0.10.0 陈述、ButtonAutoInsertSpace 变体清单、MarkdownSyntax
    的默认值与常量名、GridViewHeightDIP 的 0 高语义、cssColor 位数、
    VerticalDivider 生效范围、FormItem 三处前置条件 / 优先级等）。
  - 示例修正：DropdownDelay 示例的标题 / 文案把「关闭延迟」错写成「弹出延迟」
    且标错 antd prop 名；StepsError 示例漏「仅当前步生效」约束。
- 76 张受影响截图基线重生成（禁用态、带边框表格表头、可清除输入悬停门控、
  可复制文本布局、线形进度徽标、下拉延迟示例改名）。

### 变更（破坏性，1.0 冻结前第五轮 API 复核定稿）

- **共享选项适用矩阵补全**（`ant/option_matrix_test.go`）：此前只登记 20 个控件，补齐
  其余 17 个收 `ControlOption` 的构造函数（Checkbox / CheckboxState / CheckboxGroup /
  Radio / Toggle / ToggleGroup / Link / DecimalInput / TextInputBuffer / TextAreaBuffer /
  DateRangePicker / Calendar / ColorPanel / EditableText / TokenField / RangeSlider /
  SwitchWithLabel），新增 `OnClick` 列，并修正 6 个与实现相反的格子（Switch 的
  Loading、SearchInput 的 AllowClear、ColorPicker 的 OnChange 实为生效；Slider 的
  AriaLabel、Rating 的 Size 实为不生效，Rating 的 AriaLabel 实为生效）。新增守卫：
  解析 `ant/` 源码，收 `...ControlOption` 的导出构造函数漏登记即测试失败；每个收
  `ControlOption` 的构造函数 godoc 现在都写明生效 / 不生效的共享选项。
- **改名（R1 / R3 对齐，apidiff 确认仅此 5 处不兼容）**：
  `InputWarning()` → `Warning()`（对 Select / Cascader / TreeSelect 触发器同样生效，
  `Input` 前缀误导，与 `Invalid(true)` 配对）；`SelectMaxCount` → `SelectMultiMaxCount`
  （只对 SelectMulti 生效）；`TourOkText` → `TourFinishText`（antd Tour 最后一步是
  finish 按钮）；`ModalHideCancel()` → `ModalShowCancel(b bool)`、
  `ProgressHideText()` → `ProgressShowText(b bool)`（默认开的属性统一为 bool 形态，
  不再使用倒置的 Hide 形态）。
- 新增导出 `TextKindDisabled`（此前 `TextType` 无法表达禁用态）。

### 修复

- **发版前第五轮 API 全检的行为缺陷修复**（逐控件通读 + Tester 探针复现）：
  - **内存泄漏**：`palette.go` 的 `scaleCache` 以 `*ui.Theme` 指针为键，而 `Apply` /
    `Sub` 每帧经 `toTheme` 生成新的主题指针，缓存每帧新增条目且永不回收。改为按
    亮 / 暗预建的两张静态索引表（同时去掉热路径上的互斥锁）；上一条日志里
    「`scaleCache` 有界」的说法有误，以本条为准。
  - `DecimalInput` 不传 `DecimalBounds` 必然 panic（原生要求步长为正小数）：缺省
    步长改为 1，`lo` / `hi` 空串仍表示不限制。
  - `Select` 的清除按钮在同一帧触发两次 `OnChange`；`SelectOf` 清除后泛型值不归零、
    下一帧触发器回弹旧选项。
  - `TreeSelect` 点击分支节点会「选中分支 + 关闭浮层」，二级节点很难点到：现在点击
    分支只展开 / 折叠，叶子才选中。
  - `SelectSearch` 的 `*selected` 只在首帧读取，程序化改值不生效：现在它是唯一真源；
    `Transfer` 的 `*right` 同样只在首帧读取，调用方的「清空 / 重置」被忽略——现在每帧
    以调用方的值为准。
  - `Dropdown` 在点击触发模式下用内部 `OnClick` 开合菜单，调用方经 `DropdownButtonStyle`
    传入的 `OnClick` 会覆盖它，菜单永远打不开：开合改为直接读取触发器的点击边沿。
  - `Link` 收 `ControlOption` 却忽略 `OnClick`；`SwitchWithLabel` 在 Loading 态点击文字
    仍会切换；`Slider` / `RangeSlider` 忽略 `AriaLabel`；`DecimalInput` / `Calendar` /
    `TokenField` / `EditableText` 忽略 `AriaLabel`；`TextInputBuffer` / `TextAreaBuffer`
    忽略 `Placeholder`。
  - `NumberInput`：清除按钮把值置为 0，`NumberRange` 不含 0 时清出越界值（现在清到
    区间内最近边界）；`Invalid` / `Warning` 只在悬停或聚焦时可见（现在静态可见，与
    TextInput 一致）；补 `OnSubmit`。Buffer 两个输入框同样补齐静态校验描边。
  - `Markdown` 不跳过 nil 选项（违反包级 nil 契约）。
  - `StepsStatus` 的 `StepWait` / `StepProcess` / `StepFinish` 曾是静默空操作，现在都
    作用于当前步；`StepsError(i)` 的 godoc 写明只在该步为当前步时生效。
  - `PasswordInput` 的 godoc 承诺「后传的 InputSuffix 生效」，实际内置眼睛按钮永远
    覆盖调用方的后缀：现在调用方的 `InputSuffix` 可以替换眼睛按钮。
  - `TableBordered` 与 `TableRender` 同用时单元格竖线丢失。
  - 图标 `More` 的子元素带硬编码 `fill="#333"`，暗色主题下几乎不可见：修正常量，
    `tools/genicons` 改为剥离子元素填充色，并修正其写错的 `package icon` 包名；
    新增守卫测试断言所有图标常量不含硬编码填充色。
- **发版前全仓逐文件复核（1.0 冻结前的最后一轮代码质量修复）**：对 `ant/` 全部
  51 个非测试源文件及 `internal/` 逐个通读复核，修复项：
  - 构建期全局状态残留：`ant.Form` 的 `formItemInvalid`、`Accordion` 弹栈、
    `CheckboxGroup` 组栈、`compactJoin` 复位共 4 处改为 `defer` 恢复（用户内容
    闭包 panic 时不再把构建栈/标志泄漏到后续帧）；`checkboxGroupDisabled` 由裸
    `int` 改 `atomic.Int32`，与其他构建期全局态的并发防护公约对齐。
  - 重复实现收敛：TextInput / TextArea / NumberInput 三处清除按钮收敛为共享
    `clearControl`；`Table` 表头全选与行点击两套选择谓词统一为内部 `tableSel`
    （6 个方法）；`Steps` 标题色三处 switch 提取为 `stepsTitleColor`。
  - 冗余代码清理：全仓 26 处 Go 1.22+ 已无必要的循环变量拷贝（`x := x`）
    移除；`Table` 死条件与三重判空收敛；`nav.go` Pagination 冗余嵌套
    `row.Children` 包装移除；`input.go` 一次性 helper `tOf` / `tSpace` 内联、
    数字输入框宽度魔法数提取为命名常量（22.5 / 32 units）；`data.go` 一处
    `wastedassign`。
  - 文档笔误：`divider.go` godoc 示例 `ant.TextLeft()` 更正为
    `ant.DividerTextLeft()`；`stepsSection` 补文档注释；`ant/doc.go` 约定段补记
    `SizeKind` 等类型别名经 internal 转发的已知瑕疵（v1.0 不动，v2 收敛）。
  - `internal/golden`：空图（0×0）比对时 `0/0` 产生 NaN 导致容差比对误判
    失败的边界修复。
  - `.golangci.yml`：在 `standard` 之上启用 `copyloopvar` / `wastedassign` /
    `usestdlibvars` / `misspell` / `nolintlint`；以上修复后全仓 `gcl run`
    0 issues。
  - **视觉变化提示**：NumberInput 的清除图标由裸 `Close` 轮廓统一为实心
    `CloseCircleFilled`（与其余输入类控件一致），对应截图基线需 `make baselines`
    重拍后方可通过像素回归。
  - 记录但未修（避免行为/基线变化，v2 处理）：`qrcode.go` 的 `qrCache` 按
    内容字符串无上限增长，动态内容场景存在内存增长风险（`svgCache` 以进程内
    不可变的图标常量为键，有界）。

### 文档

- **第五轮 API 复核的 godoc 修正**（约 40 处，均为注释与实现不符）：`Card` 示例
  实参顺序错误、`TableRender` / `TableOf` 示例调用了不存在的 `ant.Text`、
  `Popover` / `Drawer` / `Tour` 示例用 view 函数内的局部变量保存 open（即时模式下
  每帧重置）、`ModalOnOk` 的关闭顺序、`TextCopyable` 的出现时机、`BorderBeam` /
  `Masonry` 冒称 antd 组件、`ColorPicker` / `Row` / `Spinner` / `DecimalInput` 补与
  原生同名控件的差异声明、`Combobox` / `Autocomplete` / `SelectSearch` 的分工与
  `OnChange` 触发时机、`Tabs` 不渲染内容面板与互斥选项、`FlexWrap` 纵向无效、
  `Pagination` 的 `total` 随 `PageSize` 改变含义、`TablePageSize` 须与 `TableCurrent`
  成对、`TreeNode.Key` 唯一性、`TreeAllExpanded` 的简化语义、`NumberRange` /
  `NumberStep` 对 Slider 不适用、`Icon` 接收的是常量值而非名字符串、
  `FormItem` 不存在的「三档尺寸」、`SpaceVertical` 重复注释、`FormItemRequired`
  同时是校验规则、`TimelineColor` / `StepStatus` 为何不复用 `ant.Status`、
  `PresetName` 与 `Preset` 无关、`Apply` 的根背景与 toast 视口说明等。
  `ant/doc.go` 约定段补记：事件选项名跟随 antd prop、条目字段跟随 antd、返回值
  可能是包裹容器、枚举常量前缀的例外。
- **逐示例截图补全（1408 张）**：此前固定 480×360 画布，12 个示例被裁掉一部分（「四种结果页」只看得到第一张、「按钮颜色与变体」缺最后几行、「日期范围」「总数与页长」右侧被切），54 个弹出类示例的截图里只有触发按钮（对话框 / 抽屉 / 轻提示 / 通知 / 气泡 / 引导 / 下拉 / 日期 / 取色 / 自动补全 / 提及 / 图片预览 / 折叠展开），5 个含加载动画的示例没有截图。`TestControlScreenshots` 改为：画布按内容自适应（宽 480 起、高 360 起，放不下时加宽 / 加高，铺满与固定定位的示例除外）；弹出类示例按 `controlInteractions` 表先点开触发器（找不到目标直接失败）；用 `ui.TesterOptions{Now}` 固定时钟，动画示例进基线。顺带修正 `animated` 表里 RemoteImage 的分组名笔误（「原生补全」→「原生补充」，此前从未生效，其占位态截图一直在基线里）。`tools/docsite` 改为从 PNG 读实际尺寸写 `<img width height>`；各文档的基线计数同步为 1408。
- **README 截图重拍（2 倍像素密度）**：`docs/images/` 四张图全部按当前 Gallery 重新生成——`home.png`（组件总览）、`gallery.png`（Button 页，亮色，展开第一张卡片的代码）、`gallery-dark.png`（Alert 页，暗色）、`quickstart.png`（最小示例）。此前的截图是旧版 Gallery（99 个控件 / 无工具条），且暗色图出现「内容是 Alert、侧栏高亮 Button」的错位。`TestWriteDocsScreenshots` 改为：每张图独立 `Gallery`（状态不串图）、注册清单复用 `registerAllDemos`（与 `main.go` 一致，含 Theme 分组）、`Tester.SetScale(2)` 以 2 倍像素密度渲染（1280×800 DIP → 2560×1600 PNG，`WRITE_DOCS_SCALE` 可覆盖）、`png.BestCompression` 压缩。英文 README 新增 Screenshots 一节，中英文图注按实际内容改写。

> 本节汇总自 v0.6.0 之后的全部变更：其中 v0.6.1 / v0.7.0 / v0.7.1 三个已发布版本此前未在
> 本文件单独建档，要点见下方对应小节；**1.0 起 `ant` 的公开 API 冻结**（只增不删，破坏性
> 变更只在主版本），0.x → 1.0 的完整改名对照见 `docs/design/08-migration.md` §6，
> 版本基线决策（基于 MyGo v0.11.1）见 `docs/decisions/0003`。

### 变更（破坏性）

- **发版前第四轮复核（导出面逐条重跑 R1 / R3 后的收尾）**：上一轮漏检的 3 个
  默认关的 `bool` 开关改为无参——`InputReadOnly(true)` → `InputReadOnly()`、
  `DropdownDisabled(true)` → `DropdownDisabled()`、`PaginationDisabled(true)` →
  `PaginationDisabled()`（与 `FloatDisabled()` 同形）；输入框前置 / 后置标签选项
  补上控件前缀：`AddonBefore` / `AddonAfter` → `InputAddonBefore` / `InputAddonAfter`
  （与 `InputPrefix` / `InputSuffix` 同族）；取消导出两个 godoc 自述「包内使用」的
  helper `Loc()` / `Sprintf()`（调用方用 `CurrentLocale()` / `DefaultLocale()`）。
  对照表见 `docs/design/08-migration.md` §6 末尾，台账见 `docs/design/14` §5.5。
- **1.0 定稿收尾审核（第三轮，冻结前最后一轮改名）**：按 AGENTS.md 2.3 的 R1–R9
  对导出面做自动化复核（选项命名、位置参数 ≤3、开关选项形态、godoc 完整性与
  同名异义声明），修正 4 处开关型选项形态（R3：默认关的开关应为无参）：
  `FormItemRequired(true)` / `TableBordered(true)` / `PaginationQuickJumper(true)` /
  `TransferSearchable(true)` 改为无参 `FormItemRequired()` / `TableBordered()` /
  `PaginationQuickJumper()` / `TransferSearchable()`（调用方此前全部传 `true`，去掉
  参数即可）；`FloatContent` → `FloatDescription`（对齐 antd 6 的 FloatButton `description`）。
  审核台账见 `docs/design/14-api-review-1.0.md` §5.4。
- **1.0 逐控件审核后的选项定稿（第二轮改名）**：通读 `ant/` 全部控件代码后按
  AGENTS.md 2.3 新增的九条选项规则（控件专属选项必须带控件前缀、禁止
  `With*` / `Opt` 后缀、选项不得像构造函数、语义状态一律 `ant.Status`、默认关
  的开关无参、尺寸统一 `XxxSize(SizeKind)`、内容闭包 `func()`、共享
  `ControlOption` 同名可用、状态指针前置；审核台账见
  `docs/design/14-api-review-1.0.md`）做了一轮改名与收敛，完整迁移表见
  `docs/design/08-migration.md` §6.2。要点：
  - 按钮专属选项加 `Button` 前缀：`Text()` → `ButtonText()`、`Color` / `Variant` /
    `Shape` → `ButtonColor` / `ButtonVariant` / `ButtonShape`（枚举类型改为
    `…Kind`）、`WithIcon` → `ButtonIcon`、`IconPlacement` → `ButtonIconPlacement`；
    `Block(b)` → `Block()`。
  - Modal 专属选项加前缀：`OkText` / `CancelText` / `OnOk` / `OnCancel` / `HideCancel`
    → `ModalOkText` / `ModalCancelText` / `ModalOnOk` / `ModalOnCancel` / `ModalHideCancel`。
  - 排版选项加 `Text` 前缀（`ant.Type` / `ant.Delete` 等裸名不再占用包命名空间）：
    `Secondary` / `Type` / `Delete` / `Strong` / `Underline` / `Italic` / `Marked` /
    `Copyable` / `CopyText` / `Ellipsis` → `TextSecondary` / `TextType` / `TextDelete` /
    `TextStrong` / `TextUnderline` / `TextItalic` / `TextMarked` / `TextCopyable` /
    `TextCopyContent` / `TextEllipsis`；`TextOption` → `TypographyOption`。
    分割线 `Plain` / `TextLeft` / `TextCenter` / `TextRight` → `DividerPlain` /
    `DividerTextLeft` / `DividerTextCenter` / `DividerTextRight`，删除 `DividerVariantOf`。
  - 语义状态枚举统一为 `ant.Status`：删除 `AlertType` 别名与 `AlertInfo…AlertError`、
    `ResultStatus` / `ResultSuccess…`、`ProgressStatus` / `ProgressNormal…`；
    `AlertTypeOpt` → `AlertType(Status)`、`ProgressStatusOpt` → `ProgressStatus(Status)`、
    `Result` / `NotificationType` 改收 `Status`。
  - 名字如实 / 带前缀：`PasswordInput()` 由选项升格为构造函数
    `PasswordInput(c, &v)`；`Rows` / `ShowCount` / `MaxLengthText` → `TextAreaRows` /
    `TextAreaShowCount` / `InputMaxLength`；`MaxCount` → `SelectMaxCount`；
    `OnPageChange` → `PaginationOnChange`；`StepsSizeSmall()` → `StepsSize(SizeKind)`；
    `StepsStatusError()` → `StepsStatus(StepStatus)`；`DropdownButton` → `DropdownButtonStyle`；
    `MenuItemData` → `MenuItem`；`OnTreeNodeSelect` → `TreeOnSelect`；
    `GridMinWidth` / `GridHeight` → `GridViewMinWidth` / `GridViewHeight`；
    `EditorDiffState` → `DiffViewState`；`MarkdownExtensions(e)` → `MarkdownSyntax(e)`；
    `UploadAccept` → `UploadAcceptHint`、`UploadPicker` → `UploadOpenDialog`、
    `UploadExtensions` 改收切片、`FloatButtonOffset` → `FloatOffset`、
    `FloatCircle` / `FloatSquare` → `FloatShapeCircle` / `FloatShapeSquare`。
  - 签名收敛：`Popconfirm(c, message, trigger, opts...)`（必填正文回到位置参数）；
    `ContextMenu` / `Anchor` 的回调与状态指针按公约归位；`Grid(c, GridColumns(n))`；
    `FormLayout(FormLayoutKind)` + `FormLabelWidth` 取代两个 `FormLayoutXxx` 函数；
    `SpaceSize(SizeKind)` / `SpaceGap` 取代 `SpaceSize` 类型与 `Gap` / `GapUnits`；
    `Link` 改收 `ControlOption`（`LinkOption` / `LinkDisabled` 删除）；
    `SidebarIcon` 收图标常量名（`SidebarSVGIcon` 收 `*ui.SVG`）；
    `CollapseDefaultOpen` 改收切片；`AlertClosable` / `TagClosable` 拆成开关 + 回调
    （`AlertOnClose` / `TagOnClose`）；`Confirm` 返回 `ui.Element`；
    `InputError()`、`ProgressShowText()`、`FormRule.PatternHint` 删除。
  - 取消导出：`TagColor` 类型、`BlueHover…GoldActive` / `PurpleColor` / `CyanColor` /
    `YellowColor` 仅亮色常量、`ErrorBgFilledHover`、`CSSVarName` / `CSSColor` / `CSSNumber`。
  - **示例与 Gallery 作为参考**：新增「主题与本地化」示例分组（`Sub` 局部主题、`HighContrast`、
    `WithFollowSystem`、`PresetColor`、`SetLocale`、`WithoutFocusRing` / `WithTextInverse`），其余分组补齐
    1.0 新 API 示例（`MessageKey` / `Dismiss` / `DismissAll`、`NotifyKey`、`FloatType` / `FloatDisabled` /
    `FloatOffset`、`AvatarImage`、`BadgeColor` / `BadgeOverflow`、`SkeletonActive`、`CollapseActiveKeys` /
    `CollapseOnChange`、`SidebarSVGIcon`、`DropdownDelay`、`StepsError`、`CarouselCurrent` /
    `CarouselOnChange`、`TableOf` + `TableSelectionOf`、`TableOnSort`、`RowJustify` / `RowAlign` / `RowWrap`、
    `FlexGrow` / `GridGap`、`DividerTextCenter`、`TextType`、`BackButton` / `ForwardButton`、`DiffView`、
    `ScrollBoth`、`MarkdownSyntax`、`MeterRange`、`SelectOf` 等），控件页 102 → 100、示例 317 → 351。新增示例覆盖守卫
    `tools/docsite/coverage_test.go`：每个导出构造函数与 Option 型导出都必须在示例或 Gallery 中有用法，
    白名单仅平台资源控件（`Video` / `WebView` / `NativeView`）与 `MarkdownLinkMenu`。
  - **删除重复控件（一个概念只留一个入口）**：`SearchField`（原生搜索框薄封装，与 `SearchInput`
    重复）与 `Stepper`（上下箭头步进器，与 `NumberInput` + `NumberStep` 重复）删除，示例改用
    `SearchInput` / `NumberInput`；`Locale` 的 `Increase` / `Decrease` 字段随之删除。
  - **Gallery 逐页视觉审查后的修正（对齐 antd 6.7.2）**：
    - 输入类：禁用态内层此前是白底，现为浅灰底（colorBgContainerDisabled）且占位文字用
      colorTextDisabled；校验态静态 / 聚焦描边改用本色（colorError / colorWarning），仅悬停用
      hover 色阶；`AllowClear` 改为实心圆叉（CloseCircleFilled）；`TextAreaRows(2)` 此前与
      rows=3 同高（内层最小高度 80px），现按行数取高；`NumberInput` 默认宽 90px（antd）且
      带 / 后缀时按内容加宽，禁用 / 只读时隐藏步进按钮；`PasswordInput` 默认带「显示 / 隐藏
      明文」眼睛按钮（`Locale.PasswordShow / PasswordHide`）；`SearchInput` 撑满宽度
      （antd Input.Search `width:100%`），`SpaceCompact` 首个子项占满剩余宽度，前置 / 后置标签组
      的输入框同样撑满；水平表单标签行高 = 控件高度并垂直居中，表单项间距 36 → 24px；
      `Autocomplete` 等选择类在 Column 中不再被拉伸。
    - 按钮与选择类：`Button` 在 Column 中默认按内容宽（antd 行内元素），`Block()` 才撑满；
      禁用实底按钮补 colorBorderDisabled 描边；`ToggleGroup` 连体按钮组去掉按钮间间隙、接缝统一
      1px（选中项四边等宽）；`Switch` / `Tag` / `Segmented` / `Rating` / `Avatar` 在 Column 中不再被
      拉伸；禁用的 `Rating` 保留 yellow-6 实星，禁用的 `Segmented` / `Toggle` 选中项用
      controlItemBgActiveDisabled 保持可辨识。
    - 数据展示：`Badge` 计数 / 红点不再被 MyGo 的窗口边缘避让翻到右下角（`AttachEdgeMargin(0)`）；
      `TagMagenta` 改为红 + 蓝混色；`Timeline` 未指定颜色的节点为灰色、最后一项为主色；
      `Result` 的警告 / 信息图标改为实心圆内的感叹号 / 「i」；ghost 折叠面板不再画分隔线与头部底色；
      `Tree` 选中高亮只包住标题胶囊（antd 非 blockNode）；`Transfer` 两列等高。
    - 导航与反馈：`Steps` 横向连接线移到标题行内并占满剩余宽度、项等宽，竖向连接线贯穿到下一
      图标，自定义图标不再加圆底，`StepsPercent` 改为图标外圈环形进度，当前步 / 错误步描述色按
      antd；线型页签墨条贴导航底线，卡片页签同高（去掉选中项加高 2px 的锯齿），竖向页签分隔线
      改 colorBorder；`Dropdown` 禁用态走按钮禁用样式；分页总数文案不被省略，页码窗口改为
      antd 的 7 项；可折叠侧栏分区标题用 colorText；`Alert` 带描述时图标 / 关闭按钮顶对齐、标题
      16px，横幅无描边且内边距与常规一致；`Progress` 环形描边 6px、轨道 colorFillSecondary、
      文字 24px 常规，`percent ≥ 100` 自动进入 success 态，success / error 以实心圆图标代替百分比；
      水印交错网格；`Carousel` 当前指示点加宽到 24px；`ColorPanel` 套白底面板；`Sub` 局部主题
      容器透明；`SpaceVertical` 子项默认交叉轴拉伸。
    - 表格与上传：行多选（`TableSelection` / `TableSelectionOf`）补表头全选框与行首复选框列
      （`Locale.SelectAll`），`TableSelectionOf` 的行此前不可点击；排序指示改为上下双箭头、激活
      方向高亮；上传图片卡片 104px 虚线上传格，文件列表的删除按钮靠右；
      `CheckboxGroup` 的 `Disabled(true)` 此前只禁用主框，现对组内子项一并生效。
    - 栅格：`ColOffset` 此前被 `FillWidth` 子项挤成 0（偏移不生效），现以最小宽度锁定；示例加
      `RowGutter` 消除相邻列之间的 1px 白缝。
    - 示例与基线：逐示例截图画布改为容器白底 + 16px 内边距（页面灰与 colorFillTertiary /
      colorBgContainerDisabled 同色会让禁用 / 填充态在基线里「隐形」，贴边会裁掉首字）；
      「主题与本地化」分组补齐基线；修正 30 余处示例文案与演示不符、重复的 `sample:` 标记、
      备注复用姓名状态、文件树两条同名同时高亮等问题；分栏示例窗格改为白底面板。
    - **Gallery 真实渲染路径逐页审查后的修正**：紧凑组合（`SpaceCompact` / `SearchInput` /
      前置后置标签 / 选择类触发器）内子项按位置收口接缝侧圆角，不再在接缝处露出两个圆角
      形成的缺口；`Alert` 图标改为 antd 默认的实心圆 + 白色字形；`Anchor` 改为左侧 2px 墨线 +
      主色文字、无整行底色；`Timeline` 未指定颜色的节点此前因零值比较落空仍为主色，现为
      灰色、末项主色；`Steps` 当前步之后的连接线为灰色（已完成步之后才为主色）；`Rating`
      未选中星改为 colorFillContent 实心；环形 `Progress` 的 success / error 态用状态色勾 /
      叉图标；`DateInput` / `TimeInput` / `TokenField` 禁用态补浅灰底与 colorTextDisabled；
      `SplitPercent` / `SplitVerticalPercent` / `SplitVertical` 三个示例页并入「Split 分割面板」；
      Gallery 预览区统一左对齐（对齐 antd demo），切页后侧栏自动滚动到当前项，示例页内专属
      示例排在多控件组合片段之前；修复「经由文本域页再切回输入框页后，输入框文字被画到框外
      一行」——MyGo 按树位置复用节点状态，单行输入与上一页同位置的 TextArea 节点匹配后继承了
      多行编辑器的纵向滚动偏移，现把 `TextInput` / `NumberInput` / 穿梭框搜索框的内层原语包进
      一层 Box 避免匹配，并新增回归测试；`TextAreaBuffer` 内层最小高度清零，不再在限高外框里
      溢出并露出自身的圆角描边（看起来像双边框）；`ContextMenu` 菜单项补悬停浅底；`Modal`
      阴影改为开场缩放动画结束后再绘制（动画期间阴影比面板大一圈，像多出一层边框）；
      含悬浮按钮示例的页面，卡片操作条右侧让出按钮宽度，不再被窗口右下角的悬浮按钮盖住；
      示例排在多控件组合片段之前；Gallery 与截图基线设置 MyGo Locale 为 zh-Hans（原生控件的
      日期 / 时间 / 查找栏文案与格式随之为中文）；修正 30 余处示例文案与编排（基础示例排首位、
      组合示例拆分、重复示例改为演示差异点、过期符号名等）。
  - **文档与契约**：godoc 修正幽灵名（`RadioGroupItem` / `RangeSliderDouble` / `ImageEl`）与
    失实描述（Table「antd v5」、Masonry 分配算法、BackTop 重复段、`Combobox` 误写「输入过滤」、
    `Autocomplete` 重复示例）；`Table` / `Badge` / `Combobox` / `Tree` / `Breadcrumbs` / `RangeSlider` /
    `Tabs` / `Image` 的 godoc 首段声明与原生 `ui.*` 的差异（R9）；`doc.go` 声明 nil 契约
    （nil 选项跳过、状态指针不可为 nil）；`ControlOption` godoc 列全 8 个共享选项；新增
    `ant/option_matrix_test.go` 登记共享选项 × 控件的适用矩阵并逐格构建验证（AriaLabel ✓ 的
    控件按朗读名定位），`Button` 补齐 `AriaLabel` 生效。
  - **行为缺陷修复**：Select / SelectMulti / SelectSearch / Combobox / ColorPicker /
    Mentions 此前忽略 `AriaLabel`，现生效；`InputWarning` 的警告态此前对选择类触发器无效
    （`controlBorder` 只读 `invalid`），现按 `status` 取色；`SelectMulti` 悬停丢错误描边已修；
    `NumberInput` 未传 `NumberRange` 时不再按 0–100 截断（antd InputNumber 无默认上下限）
    并支持 `AllowClear`；`SelectMulti` / Cascader / TreeSelect 支持 `AllowClear`；
    `TablePagination` 删除（统一三个拆分选项，且它会整体覆盖已设的回调）；
    `TableSelectionOf` 误配到 `Table` 时构建期 panic 并提示；只传 `TablePageSize` 不传
    `TableCurrent` 时不再静默只显示首页；`TableOnSort` 只在排序态真正变化时触发（首帧与
    行数变化不触发）；`Mentions` 转发全部共享选项且插入候选后触发 `OnChange`；
    `Upload` 列表模式移除按钮的朗读名带上文件名；全部构造函数统一跳过 nil 选项（R8）。
  - **选择类控件并入 `ControlOption`**：`Cascader` / `TreeSelect` / `Transfer` 改收
    `...ControlOption`，删除复制同义项的 `CascaderDisabled` / `CascaderPlaceholder` /
    `CascaderOnChange`、`TreeSelectDisabled` / `TreeSelectPlaceholder` / `TreeSelectOnSelect`、
    `TransferOnChange`（统一用 `Disabled` / `Placeholder` / `OnChange`，回调里读状态指针）；
    `TransferTitles` / `TransferSearchable` 成为 `ControlOption`；`Transfer(c, &right, items, …)`
    状态指针前置；`CascaderNode` 增加 `Value`（路径存值、显示用 Label）；`TreeSelect` 预设值
    现在在浮层中高亮；三者触发器支持 `Size` / `AriaLabel` / `Invalid` / `AllowClear`。
  - **状态绑定与闭包统一**：`Upload(c, &files, opts...)` 文件列表由调用方持有
    （`UploadInitial` 删除，预置切片初值即回填）；`Collapse` 新增 `CollapseActiveKeys(*[]string)`
    与 `CollapseOnChange(fn)`；`Carousel` 新增 `CarouselCurrent(*int)` / `CarouselOnChange(fn)`，
    `CarouselArrows()` 改无参、`CarouselHeight` 改主题单位。无返回值的子项闭包统一为
    `func()`：`Tooltip` / `Popover` 的 anchor、`ContextMenu` 的 target、`InputPrefix` /
    `InputSuffix`、`CardExtra` / `CardActions`、`EmptyImage` / `EmptyFooter`、`ResultExtra`、
    `TableSummary`、`Masonry` / `Carousel` 的子项（直接使用外层 `c`）。
  - **图标与主题基础 API**：`Icon(c, svg, size, WithColor(col))` →
    `Icon(c, svg, IconSize(size), IconColor(col))`（默认 16 DIP，修正"默认 16 却必填"的
    文档矛盾）；AntToken 的选项类型 `Option` → `ThemeOption`。
  - **`Locale` 迁入 `ant` 包**：`internal.Locale` 别名透传改为 `ant/locale.go` 内定义的
    一等公共类型（`DefaultLocale` / `SetLocale` / `CurrentLocale` 不变），`internal/` 不再
    承载任何公开类型，`api/internal.txt` 基线只剩 `SizeKind` 别名；`SetLocale` godoc 补
    「UI 线程调用、整体替换」契约。`SelectSearchLabel` 的默认朗读名由示例文案「城市选择」
    改为通用的「搜索选择」。
  - Gallery / 示例同步改用新 API，并修正非推荐用法（仅亮色常量、裸字符串状态、
    空回调、合并式分页、示例中的 `internal.*` 引用与裸像素间距）。
  - **第三轮命名收敛（Gallery 审查后）**：按 R1（控件专属选项带控件前缀）、R5（裸 DIP
    的选项带 `DIP` 后缀、参数名 `dip`）、死导出与「状态 / 回调类型一致」再做一轮改名
    （旧名 → 新名；迁移表见 `docs/design/08-migration.md` §6.2 末尾，台账见
    `docs/design/14-api-review-1.0.md` §5.1）：
    - R5 裸 DIP 加后缀：`IconSize(dip)` → `IconSizeDIP(dip)`、`AffixTop` / `AffixBottom` →
      `AffixTopDIP` / `AffixBottomDIP`、`TooltipMaxWidth` → `TooltipMaxWidthDIP`、
      `GridViewMinWidth` / `GridViewHeight` → `GridViewMinWidthDIP` / `GridViewHeightDIP`、
      `TableVirtual(h)` → `TableVirtualHeightDIP(dip)`、`QRCodeSize(px)` → `QRCodeSizeDIP(dip)`。
    - R1 控件前缀：`AutoInsertSpace(b)` → `ButtonAutoInsertSpace(b)`；分割线变体
      `DashedDivider()` / `DottedDivider()` → `DividerDashed()` / `DividerDotted()`。
    - 取消导出：`ButtonType` 类型与 `TypeDefault` / `TypePrimary` / `TypeDashed` / `TypeText` /
      `TypeLink`、`DividerVariant` 类型与 `DividerSolid` / `DividerDashed` / `DividerDotted`
      没有任何公开选项接收（type / variant 只经 `Primary` / `ButtonText` / `DividerDashed` 等
      语法糖设置），改为未导出。
    - 改名：`Dismiss(c, key)` / `DismissAll(c)` → `MessageDismiss(c, key)` / `MessageDismissAll(c)`
      （动词带上作用对象，与 `MessageKey` 同族）；`BreadcrumbCrumb(title)` → `Breadcrumb(title)`
      （与 `Tab(label)` / `Step(title)` 的条目便捷构造一致）；`Export(t)` → `ExportTokens(t)`
      （与 `ExportCSS` / `ThemeName` / `PresetName` 同族，动词带上对象）。
    - Anchor 状态类型与回调一致：`Anchor(c, active *int, …)` → `Anchor(c, active *string, …)`，
      `active` 为当前锚点的 `AnchorItem.ID`（此前是下标，而 `AnchorOnSelect(fn func(id string))`
      回调是 ID）；点击时先写回 `*active` 再回调。
- **控件命名与签名全面对齐 MyGo 原生 `package ui`**（决策与逐控件依据见
  `docs/design/13-api-audit-mygo-alignment.md`，完整迁移表见
  `docs/design/08-migration.md` §6）：
  - 改名对齐原生：`Splitter*` → `Split` / `SplitPercent` / `SplitVertical` /
    `SplitVerticalPercent`；`Input` → `TextInput`（Option 类型见下条「Option
    体系统一」）；`DatePicker` / `TimePicker` → `DateInput` / `TimeInput`；
    `Rate` → `Rating`；`Spin*` → `Spinner*`；`Hyperlink` → `Link`（链接按钮
    变体 `ant.Link()` 同步改 `ant.ButtonLink()`）；`AutoComplete` →
    `Autocomplete`；`CheckboxIndeterminate` → `CheckboxState`；`FormGroup` →
    `Fieldset`；`Breadcrumb*` → `Breadcrumbs*`（`BreadcrumbItem` 不变）。
  - 事件回调进 Option：`Anchor` 的 `onSelect` → `AnchorOnSelect`；`BackTop`
    的 `onClick` → 复用 `FloatOnClick`；`Tour` 的 `current` → `TourCurrent`
    （位置参数 ≤3 公约）。
  - 变体构造函数收敛：删 `SidebarItemWithIcon`（→ `SidebarItem` +
    `SidebarIcon`）、`DashedVerticalDivider` / `DottedVerticalDivider`
    （→ `VerticalDivider(c, ant.DashedDivider())`）、`AffixBottom`
    （→ `Affix` + `AffixBottom` Option，`Affix` 偏移量改 `AffixTop`）、
    `MessageTypeTyped`（→ `Message` + `MessageType(Status)`）。
  - `Markdown` 改 Option 风格：`*MarkdownOptions` 参数 → `opts ...MarkdownOption`
    （`MarkdownOnLink` / `MarkdownLinkMenu` / `MarkdownExtensions`）。
- **`SizeKind` 零值改为 `SizeMiddle`（默认档）**：`internal.SizeOf` 归一化、
  `controlConfig.sizeSet` 标记与构造函数里的 `SizeMiddle` 兜底全部删除。
  修复两个由旧零值（=Small）引发的行为 bug：`TableSize(ant.Small)` 此前被
  归一成中档（单元格内边距 16px 而非 8px）、`AvatarSize(ant.Small)` 同样
  失效；ColorPicker 触发器此前渲染为小号 24px（与其文档「32px」和 antd
  controlHeight 不符），现回归规格。
- **`DropdownTrigger` 收枚举**：`DropdownTrigger("click")` →
  `DropdownTrigger(ant.TriggerClick)`（新增 `ant.Trigger` 类型与
  `TriggerHover` / `TriggerClick` 常量）；悬停关闭延迟经 `DropdownDelay`
  可配（antd mouseLeaveDelay，默认仍 150ms）。
- **`Popconfirm` 签名合规与默认色对齐 antd**：
  `Popconfirm(c, trigger, message, onConfirm, opts...)`（4 个位置参数，违反
  AGENTS.md ≤3 规则）→ `Popconfirm(c, trigger, opts...)`，正文与回调改为
  `PopconfirmMessage` / `PopconfirmOnConfirm`；确认按钮默认改为主色
  （antd okType 默认 primary 非 danger），红色经 `PopconfirmDanger()` 显式开启。
- **语义状态统一为 `ant.Status`**：`MessageType` / `NotifyType` 改收
  `ant.Status`（StatusSuccess / StatusWarning / StatusError / StatusInfo），
  `AlertType` 成为 `Status` 的类型别名（原常量同值保留）；输入校验态
  （`InputError` / `InputWarning`）内部同步收敛到 Status。
- **`TableOnSort` 回调带信息**：`func()` → `func(col string, descending bool)`
  （列标识为 `TableColumn.ID`，留空时为 Title），不再要求调用方读库内私有状态。
- **`WithText` 改名 `DividerText`**：裸名 `With*` 与 AntToken 主题选项
  （WithPrimary / WithDensity）重名易混淆，控件专属选项统一带控件前缀。
- **控件可见文案 / 朗读名全部接入 `internal.Locale`**（新增 Close / Copy /
  CopySuccess / Clear / ClearSelect / SelectPlaceholder / Search / Upload 系 /
  Tour / Steps / Transfer / Steps 状态等约 30 个字段）；`internal/check`
  新增「非 ASCII 字符串字面量」静态检查（排版符号 `•••` / `…` / `→` 豁免），
  CI 门禁防止文案回潮。
- **`SizeOf` / `sizeSet` 删除**：依赖其行为的仓库内代码已同步；外部若有
  引用请改用 `SizeKind` 零值即中档的新语义。

### 新增

- **`FloatInline()`**：`FloatButton` 的新选项，让悬浮按钮在父容器内就地渲染（不固定到
  窗口右下角），供文档站 / Gallery 把按钮放进演示区域（antd 文档站的 demo 同样覆盖了
  固定定位）；实际应用保持默认的固定定位。
- **泛型数据入口 `SelectOf[T]` / `TableOf[T]`**：值与显示文案解耦
  （`SelectItem[T]{Label, Value}`，antd 的 {label, value}）；表格行
  `TableRow[T]{Key, Cells, Value}` 携带稳定行标识与原始数据，
  `TableSelectionOf` 的选中集按 Key（antd rowKey）标识——数据行数变化时
  选中集不再按下标错位，`TableRender` 闭包可直接取回整行。
- **Option 体系统一（`ButtonOption` / `ControlOption` / `TextInputOption` → 一个
  `ControlOption`）**：按钮、选择类、输入类共 50 个构造函数现在接受同一选项类型，
  同一语义的选项在所有控件上同名可用。合并的是配置结构（每个控件只读自己关心的字段），
  不改变任何渲染行为。删除的重复入口与替代：
  - `ControlSize` / `InputSize` → `Size`；`ControlDisabled` / `InputDisabled` → `Disabled`；
    `ControlLoading` → `Loading`；`OnChanged` → `OnChange`
  - `ControlPlaceholder` / `PlaceholderText` → `Placeholder`；
    `ControlAllowClear` / `InputAllowClear` → `AllowClear`
  - `InputNumberRange` / `InputNumberStep` → `NumberRange` / `NumberStep`
  - `ControlLabel` / `InputLabel` → `AriaLabel`（本就是无障碍标签，名字如实）
  - `ControlInvalid` → `Invalid`（在输入框上与 `InputError()` 等价）；`ControlMaxCount` → `MaxCount`
- **`Message` / `Notify` 支持 key 与手动关闭**：新增 `MessageKey` /
  `NotifyKey`（相同 key 就地更新，antd message key）与
  `Dismiss(c, key)`；未指定 key 时改用单调递增序号，修复「两条相同文案
  互相覆盖」。**`Message` / `Notify` 现返回 key**（发送后即可
  `Dismiss(c, key)` 精确关闭）；新增 `DismissAll(c)` 关闭全部提示。
- **Token 导出扩展到派生层**：`Export` 在 13 个基础 token 之外增加交互
  色阶（colorXxxHover/Active/Bg/Border，与控件运行时同一套 palette 派生）、
  度量派生（controlHeight 系 / borderRadius 系 / fontSizeSM/LG）与
  colorFill / colorTextTertiary 等辅助色，`tokens/` 产物已重新生成。
- **Table 分页 Option 拆分**：`TablePageSize` / `TableCurrent` /
  `TableOnPageChange`；`TablePagination` 保留为三者的合并便捷形式。
- **`ant.Default()` 工厂**：`Light` 的别名，替代不可用的零值 `AntToken`；
  **`WithDensity` 不再受选项顺序影响**——只覆盖用户未经 `WithSpacing` /
  `WithRadius` / `WithFontSize` 显式设置的字段。
- **构建期栈并发契约统一**：`formLayouts` / `formItemInvalid` 与
  `sidebarSel` / `sidebarDepth` 一致加锁。
- **感知亮度实现统一**：`internal.Luma`（Rec.709）为唯一实现，IsDark 与
  Tooltip 反差文字共用；`scaleOf` 色板查表改为按主题缓存的 map。
- **等宽字族按平台**：macOS 上 `codeFont` 优先 Menlo / SF Mono。
- **导出 API 兼容守卫（apidiff）**：仓库新增基线 `api/ant.txt`（ant 包）与
  `api/internal.txt`（经 `Locale = internal.Locale` 等别名泄漏进公共面的
  internal 导出符号；实测 ./ant 比对不覆盖 internal 类型字段，须单独建基线）；
  CI 新增 `API compatibility (apidiff)` job（`make api-check`），检出导出 API
  的不兼容变更（删除导出 / 改签名 / 改类型 / 改结构字段）。新增导出不受影响；
  1.0 冻结前有意的破坏性变更经 `make api-baseline` 更新基线并在 PR 说明。

### 修复

- **Gallery 第二轮逐页 1:1 截图审查（100 页 × 亮 / 暗 / 底部 / 窄窗）后的修正**：
  - `Watermark` 的字块越过卡片铺到下一张卡片：`DrawOver` 的画笔在首个绘制调用前没有同步到
    宿主位置，且行末字块会探出宿主右缘；现显式按宿主矩形 `Clip`。
  - 半选复选框（`CheckboxState` / `CheckboxGroup` 主框 / `Table` 行选择表头）描边此前为主色，
    antd 6 为 colorBorder（悬停才变主色）；方块去掉 antd 没有的圆角。
  - `Timeline` 未指定颜色的节点此前「非末项灰色、末项主色」，antd 6 一律主色（灰色需显式
    `TimelineGray`）；「待办节点」示例里已完成的「创建订单」不再显示为灰色。
  - `TagMagenta` 此前混出的是灰紫，改为真正的洋红。
  - 示例：「额外操作与操作栏」把两个按钮包进一个 Row，抵消了 `CardActions` 的均分与分隔线；
    「金色与青色标签」的描述补上实际展示的 `TagMagenta`。
  - 审查工具链：`TestGalleryAuditScreenshots` 漏注册 `theme` 分组（Theme 页从未被截图）、
    截图未设 zh-Hans（日历 / 日期为英文）、只渲染一帧；均已修正。
- **`Notify` 的描述与操作按钮此前不会渲染**：`ant.Apply` 安装的 toast viewport 覆盖了
  MyGo 默认外观，但只画标题，`Notify(c, title, description, NotifyAction(...))` 的
  描述与按钮被静默丢弃（截图基线只含触发按钮，未暴露）。现补画描述（标题加粗、
  描述次要文字色）与文字按钮（点击执行回调并关闭该条），并新增渲染契约测试。
- **Gallery 100 页逐页截图审查（亮 / 暗）后的修正**：
  - `Switch` 暗色主题下滑块把手与深色轨道同为 Surface 色、看起来像「镂空」；antd
    `switch.handleBg` 默认是固定的 `#fff`，现改为白色。
  - `Slider` / `RangeSlider` 的刻度（`SliderMarks`）此前按「首尾贴边、中间均分」排布，
    刻度位置与取值无关（`30` 落在轨道中点）；现按 `(k-lo)/(hi-lo)` 的取值比例定位，
    对齐 antd marks；`RangeSlider` 此前直接忽略 `SliderMarks`，现同样渲染刻度行。
  - `SelectSearch` 触发器没有下拉箭头（被当作纯输入框）；antd `showSearch` 的 Select
    仍是 Select，现改为与 `TextInput` 同款的外框 + 右端箭头，并补齐聚焦光环与校验态描边。
  - `Collapsible` / `Accordion` / `AccordionItem` 此前是 MyGo 原生外观，原生手风琴的
    箭头约定（收起「∨」/ 展开「∧」）与 Collapsible（收起「>」/ 展开「∨」）相反；现基于
    `CollapsibleBase` / `AccordionBase` 自绘 antd Collapse 风格头部（左侧箭头随动画
    旋转、colorFillAlter 底色、项间分隔线），保留原生展开动画与键盘导航。
  - `Descriptions` 非边框模式此前把标签与值上下堆叠（antd 需显式开启的 vertical）；
    现为默认的水平布局（同一行，标签 colorTextTertiary）。
  - `Card` 底部操作栏补上相邻项之间的分隔线（antd actions `li` 的 border-inline-start）。
  - `QRCode` 的位图按内容与配色缓存（`ui.Bitmap` 要求只创建一次），不再每帧重新编码。
  - 示例：悬浮按钮示例改用 `FloatInline()` 在卡片内展示（此前固定在窗口右缘、遮住
    操作条且预览区空白）；「基础水印」的宿主由固定高度改为最小高度，水印不再越出卡片；
    `FindBar` 示例预置查询词以展示「当前 / 匹配数」；「单选禁用」「Notify 通知样式」
    改为如实标题（原「禁用状态」「通知类型」与内容不符 / 重名）；取色器禁用、圆点徽标的
    说明改为与实现一致；上传示例的提示文案不再重复「支持」。
  - 审查中核实为**有意设计**、未改动的项：Slider / RangeSlider 的浅蓝轨道（`colorPrimaryBorder`）
    与 10px 手柄（antd 6 规格）、禁用态 `Rating` 保留黄色实星（antd Rate）、QRCode 暗色
    「白码深底」、`ColorPicker` 禁用态的极浅灰底（antd `colorBgContainerDisabled`）。
- **`Transfer` 的共享选项 `Disabled` / `AriaLabel` 此前声明可用但不生效**（R6）：
  `Disabled(true)` 现禁用整个穿梭框（行、搜索框与移动按钮一并禁用并变灰），
  `AriaLabel` 作用于容器朗读名；适用矩阵同步登记，新增「禁用穿梭框」示例。
- **godoc 缺陷**：`Select` 的注释错挂在 `SelectGroup` 类型上、`SpaceCompact` 无注释、
  `TextInput` 注释首词写成 `Input`；`Icon` / `Modal` / `Segmented` / `Avatar` / `List`
  补写与原生 `ui.*` 的参数映射（R9）；`doc.go` 包注释的稳定性承诺（1.0 起 API 冻结、
  废弃走 `Deprecated:` 并保留两个次版本）与共享选项一览。
- **`TableSize(ant.Small)` / `AvatarSize(ant.Small)` 失效**（SizeKind 零值
  缺陷外溢），见上方破坏性变更条目。
- **Pagination「每页条数」选择器重构**：删除「格式化成 `"10 条/页"` 再用
  `Sscanf` 解析回来」的往返实现，改为整数预设按下标映射——换 Locale /
  改语序不再使选择器失效；当前值不在 10/20/50/100 预设内时（如 25）会
  作为选项列出，显示与实际一致。
- **文档站旧 URL 兼容**：1.0 控件改名后，`controls/rate.html`、
  `breadcrumb.html`、`splitter.html`、`hyperlink.html`、`datepicker.html`、
  `timepicker.html`、`spin.html`、`input.html` 8 个已被收录的旧页面改为
  重定向桩页（meta refresh + canonical 指向新页，不进 sitemap），不再 404；
  画廊里残留的旧名（`Rating` / `Breadcrumbs` godoc、示例描述、页面 ID）同步修正。
- **ColorPicker 触发器高度回归 antd 规格**（24px → 32px，见 SizeKind 条目）。
- **三处注释与实现不符**：`trimName`（「保留末 3 个字符扩展名」→ 实际是
  前缀截断加省略号）、`NumberInput` 文档残留旧名 `NumberInputV`、
  `InputSuffix` / `AllowClear` 文档错位。

### 说明

- **文档跟随 API（发版前复核）**：`docs/design/08-migration.md` §1–5 仍是 v0.1 时代的
  用法（`Text()` / `Block(true)` / `Gap` / `AlertTypeOpt` / `OkText` / `Upload(c, opts...)` /
  `MenuItemData` / `OnPageChange` / 「Confirm 无返回值」等 60 余处），已按 1.0 API 重写；
  `01` / `02` / `06` / `07` / `10` / 文章页 / `antd-demo-*` 的过期计数与旧名
  （`NumberMarks` → `SliderMarks`、`DropdownButton` → `DropdownButtonStyle`、
  「11 个示例分组」「108 页」「324 张基线」等）同步；`docs/README.md` 与两份 README
  的文档索引补齐 11–14。
- **文档跟随 API（第二轮补漏，2026-12-08）**：当面文档仍残留的旧 API 名修正——
  `02` §九覆盖矩阵（`FormGroup` → `Fieldset`、`EditorDiffState` → `DiffViewState`、
  `Icon` 行重复写为 `ant.Icon` / `ant.SVGIcon`）；`03` §一已交付清单
  （`OnPageChange` → `PaginationOnChange` 且页长可配 `PaginationPageSize`、删除
  `MessageTypeTyped` / `DashedVerticalDivider` / `SidebarItemWithIcon` 旧入口、
  `SkeletonActive()` 无参、`Splitter*` → `Split*`、`TreeOnSelect`、二维码内化）；`06`
  §1.3 与 WBS 行（`StepsSizeSmall` / `CardSmall` / `Spin` / 旧包路径 `extra/`+`widgets/`
  / `DatePicker` / `CheckboxIndeterminate` 等）与 §12 已知限制（`UploadPicker` →
  `UploadOpenDialog`）；`10` 清单三行（Divider 变体 / Icon /
  Fieldset）；`09` §4 的 Dropdown 行改为已自绘（早期「原生 `ui.MenuButton` 样式无法
  覆盖」的限制已消除）。历史台账（`11` §4、`antd-demo-plan` / `antd-demo-gap` 头部）
  补「行内控件名为审核 / 编制当时的旧名」声明，现行名对照指向 `08` §6。
- **截图基线**：Popconfirm 默认确认色、Avatar 小档、ColorPicker 触发器
  高度的像素变化需要在基线平台（Windows）重新生成基线；重生成前 CI 的
  跨平台容差比对（GOLDEN_TOLERANCE=1，阈值 32 / 25%）已验证通过。
- **1.0 冻结公约并入 AGENTS.md 2.3**：原生同名同义控件用原生名与参数顺序、
  antd 独有控件用 antd 命名、位置参数 ≤3、事件回调一律 Option（内容闭包除外）、
  列表统一切片、同名不同义须 godoc 声明——新增控件同样遵守。决策记录与实施状态见
  `docs/design/13` §四/§七。
- **契约测试补充**：`Message` / `Notify` 返回 key（指定 / 自动分配）、`Dismiss` /
  `DismissAll`、`Tour` 不设 `TourCurrent` 时的内部状态路径此前无测试覆盖，已补
  （`ant/feedback_key_test.go`）。
- **文档残留修正**：README 控件覆盖表（Rating / Spinner / Breadcrumbs / 补列 Link）、
  `docs/articles/ant-design-for-go.md` 示例（`ant.Input` → `ant.TextInput`）。

### 变更（此前迭代）

- **API 只保留 antd 命名的单一入口，移除全部兼容别名**（项目未到 1.0，兼容不是目标）：
  - `Breadcrumbs(c, []string, chosen)` → `Breadcrumb(c, []BreadcrumbItem, opts...)`（纯文字项 `ant.BreadcrumbCrumb("…")`）；
  - `Tabs(c, &sel, []string)` / `TabsItems` → `Tabs(c, &sel, []TabItem, opts...)`（`ant.Tab("…")`）；
  - `Steps(c, &cur, []string)` / `StepsItems` → `Steps(c, &cur, []StepItem, opts...)`（`ant.Step("…")`）；
  - `AvatarEl` / `AvatarStyled` → `Avatar(c, name, opts...)`（新增 `AvatarImage(img)`）；
  - `CheckboxAll` / `CheckboxState` → `CheckboxIndeterminate`；
  - `NumberInputV` → `NumberInput`，`ProgressLine` → `Progress`，`RangeSliderDouble` → `RangeSlider`，`ImageEl` → `Image`，`Autocomplete` → `AutoComplete`，`Rating` → `Rate`，`Spinner` → `Spin`，`DateInput` / `TimeInput` → `DatePicker` / `TimePicker`，`Split*` → `Splitter*`；
  - 删除无独立必要的入口：`PrimaryButton`（用 `Button(c, label, Primary())`）、`ColorWell`（用 `ColorPicker`）、`MenuButton` / `PopoverMenuButton`（用 `Dropdown` / `DropdownButton`）、`AlertDialog`（用 `Modal` / `Confirm`）、`ToggleBase`、`SplitButton` / `PrimarySplitButton`（用 `Dropdown(c, label, items, DropdownButton(Primary()))`）、`StepSlider`（用 `Slider(c, &v, lo, hi, NumberStep(n))` / `NumberMarks`）。
  - 文档：02-widget-mapping §9.1 命名约定改为「以 antd 命名为准、只保留一个入口」；08-migration / 10-checklist 同步。
- **「原生补充」控件归档**：MyGo 有、antd 没有的控件集中在 `ant/native_skins.go`（原 `mygo_aliases.go`，头注释含分类表与保留理由）与 `ant/subpackages.go`，每个控件注释标明「无 antd 对应物」及原因；示例分组改名「原生补充」，每个示例说明归类理由，并补齐 Scroll / RichText / SVGIcon / TextInputBuffer / FindBar 示例（BackButton / ForwardButton 需 ui.Router，Video / WebView / NativeView 需平台资源，仅在注释中说明用法）。控件页名同步为 antd 命名（DatePicker / TimePicker / AutoComplete / Rate）。

### 新增

- **统一入口包 `ant`（使用者只需一个 import）**：门面现在同时导出 `widgets` / `theme` / `extra` / `icon` 的全部符号（588 个），`go get …/ant@latest` + `import "…/ant"` 即可用控件、主题、缺口控件与图标，不再需要同时 import 四个包。
  - `tools/genfacade` 支持多源包：签名里的自有类型自动加包前缀、泛型函数保留类型参数（`ant.Radio[T]`）、跨包重名显式改名——图标常量与控件同名时加 `Icon` 前缀（`ant.IconCalendar` / `ant.IconUpload` …），`widgets.Icon`（收 `*ui.SVG`）改名 `ant.SVGIcon`。
  - 示例、Gallery、教程、README（中英）全部改为单包引入；`samples` 的 `Package` 标注统一为 `ant`，文档站的 pkg.go.dev 链接指向门面。
  - 门面只做别名 / 转发（该版本四个源包仍可直接导入；v0.7 起已下沉到 `internal/`，见上方“实现包下沉”一条）。
  - 3 个示例的展示代码从 `theme.Apply(...)` 变为 `ant.Apply(...)`，对应 12 张基线已重新生成（纯文案差异）。
- **文档统计守卫**：新增 `tools/docsite/stats_test.go`，用真实注册表对比 README / docs 里手写的「控件页数 / 片段数 / 截图基线张数」，漂移即失败；顺带把过期的 288 片段 / 1132 基线修正为 291 / 1144。
- **覆盖率与选项冒烟测试**：新增 `widgets/options_test.go`、`extra/options_test.go`、`theme/options_test.go`，逐一启用此前未被执行的 Option（按钮色/变体、卡片、折叠、空状态/骨架、表单布局、Tour/Anchor/FloatButton、Transfer/TreeSelect/Upload 等），包覆盖率 79.4% → **85.6%**（达到 awesome-go 的 80% 门槛）。
- **对外推广材料**：新增 `docs/articles/ant-design-for-go.md`（可直接发布的技术文章：架构、三条硬约束、Gallery、Token 导出、与 Fyne/Gio 选型对比）与 `docs/meta/awesome-go.md`（收录门槛逐条对照、当前差距、条目文本与 PR 模板、渠道清单）。
- **包管理器分发**：新增 `packaging/`（Homebrew formula 与 Scoop manifest 模板 + 一次性配置说明）与 `tools/pkgmeta`——读取 Release 的 `SHA256SUMS` 渲染出 `mygo-ant-design-gallery.rb` / `.json`，Release 工作流的 `packaging` 任务自动上传附件；配置 `PACKAGING_PUSH_TOKEN` 后还会把清单推到 `homebrew-tap` / `scoop-bucket`。README「本地运行 Gallery」补 `brew install` 与 `scoop install` 两条命令。
- **在线预览首屏**：加载页改为进度条 + 「已下载 x / y MB」（按 gzip 字节与 `Content-Length` 计算），并跟随系统亮暗；Release 构建默认 `WEB_EXCLUDE_NATIVE=true`，web 产物 gzip 7.0 MB → 5.3 MB（-24%），native 示例的截图与代码仍在静态文档页可查。附实测结论：`-ldflags "-s -w"` 无变化（29.98 MB → 29.98 MB），TinyGo 暂不可行（原因见 FAQ）。
- **截图基线跨平台容差比对**：新增 `internal/golden`（单通道差 > 32 才算不同像素、占比 ≤ 25% 通过，`GOLDEN_DIFF_DELTA` / `GOLDEN_DIFF_RATIO` 可覆盖），并把差异包围盒写进报告；`GOLDEN_TOLERANCE=1` 时 `TestGalleryBaselines` / `TestControlScreenshots` 在非基线平台改走容差比对，CI 新增 `visual` 任务在 Ubuntu（预装 `fonts-noto-cjk`）与 macOS 上运行，macOS / Linux 贡献者也能本地发现布局坍塌类回归。
- **设计 Token 导出（CSS Variables / JSON）**：`theme.Export` / `theme.ExportCSS` / `theme.CSSVarName` 把 `AntToken` 转成 antd v5 命名的键值对与 CSS 自定义属性；新增 `tools/tokens`（`make tokens`）生成 `tokens/light-standard.json`、`dark-standard.json`、`light-compact.json`、`dark-compact.json` 与 `tokens.css`（`:root` + 4 个 `.ant-<预设>` 类）。CI / `make check` 用 `-check` 守卫过期，Release 附带 `mygo-ant-design-tokens-<版本>.zip`，静态文档站 `/tokens/` 与页脚「设计 Token（CSS）」可直接下载。
- **Godoc Example 扩充到 14 个**：新增 `ExampleSelect` / `ExampleSelectMulti` / `ExampleTabs` / `ExampleModal` / `ExampleDrawer` / `ExampleNotification` / `ExampleSteps` / `ExamplePagination`（`widgets`）与 `ExampleTree` / `ExampleUpload` / `ExampleCarousel`（`extra`），全部用 `ui.NewTester` 渲染并带真实 `// Output:`，pkg.go.dev 上可直接运行。

### 变更

- **实现全部并入 `ant/`，不再有生成门面（破坏性：仅影响直接导入 `internal/*` 的仓库内代码，`ant` 的公开 API 不变）**：
  `internal/{widgets,theme,extra,icon}` 四个包的源码与 `internal/variant.go` 直接移入 `ant/`，统一为 `package ant`；删除 `tools/genfacade`、`ant/generate.go` 与 CI 的门面过期检查，**改导出符号后不再需要 `go generate`**。
  - 对外符号与原门面完全一致（含 `SVGIcon`、`IconCalendar` 等改名）；`internal/` 只保留共享 helper（度量、填充色、`SelectionBg`、静态检查、内化二维码、golden）。
  - `internal/check` 改为扫描 `ant/`（豁免 `preset.go`、`icons_gen.go`、`icon.go`、`variant.go`）；CI 的竞态 / 覆盖率口径改为 `./ant` + `./internal`。
  - samples / gallery / tools 中对四个包的直接导入改为 `ant`；README（中英）、AGENTS、CONTRIBUTING、FAQ、设计文档同步。

- **README 改为英文主文档**：`README.md` 重写为英文（定位、架构、安装、快速开始、主题、Token、控件覆盖、目录结构、开发与发版），中文作为补充放在 `README.zh-CN.md` 并在两处互相链接；删除 `README.en.md`。`gallery/quickstart_test.go` 现在同时校验中英两份 README 的「快速开始」代码块。
- **实现包下沉 `internal/`（破坏性）**：`widgets` / `theme` / `extra` / `icon` 移到 `internal/` 下，`ant` 成为**唯一可导入**的包（Go 的 internal 规则在编译期保证）。目录/包名不一致随之消失（`internal/widgets` 的包名就是 `widgets`）。
  - `tools/genfacade` 源目录改为 `internal/*`；`//go:generate` 移到 `ant/generate.go`，命令变为 `go generate ./ant`。
  - 样式铁律检查、CI、Makefile、CONTRIBUTING/AGENTS、中英 README、FAQ、文章与设计文档同步；`internal/check` 扫描目录改为 `internal/widgets` + `internal/extra`。
  - 若你曾直接 import `…/widgets`（包名 ant），请改为 `…/ant`，符号名不变（`widgets.Icon` → `ant.SVGIcon`、图标常量重名项加 `Icon` 前缀的规则不变）。
- **目录结构按开源惯例整理**：
  - `docs/` 分目录：`design/`（01–10 与 antd 差距分析）、`guides/`（FAQ）、`tutorial/`、`articles/`、`decisions/`（ADR）、`meta/`（改进分析、投递材料）；新增 [docs/README.md](docs/README.md) 导航页。
  - 截图基线从 `samples/golden/` 移到 `samples/testdata/golden/`（Go 约定的 `testdata`，不被工具链与 `go list ./...` 当作包）。
  - 开发命令目录 `scripts/` 更名为 `tools/`（genfacade / genicons / tokens / pkgmeta / docsite / package / releasenotes / visualcheck / statecapture），Makefile、CI、`go:generate` 与文档中的路径同步更新。

- **API 统一（破坏性，迁移见 [docs/08](docs/design/08-migration.md)）**：把 12 个「位置参数 ≥ 4」的构造函数改为「必要状态 + Option」，规则写入 `AGENTS.md`（位置参数最多 3 个，取值范围/步长/外观/行为一律走 Option）：

  | 旧签名 | 新签名 |
  | --- | --- |
  | `NumberInputV(c, &v, lo, hi, step, opts...)` | `NumberInputV(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `NumberInput(c, &v, lo, hi, step, opts...)` | `NumberInput(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `Stepper(c, &v, lo, hi, step, opts...)` | `Stepper(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `StepSlider(c, &v, lo, hi, step, opts...)` | `StepSlider(c, &v, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `RangeSlider(c, &lo, &hi, lo, hi, step, opts...)` | `RangeSlider(c, &lo, &hi, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `RangeSliderDouble(c, &lo, &hi, lo, hi, step, opts...)` | `RangeSliderDouble(c, &lo, &hi, NumberRange(lo, hi), NumberStep(step), opts...)` |
  | `DecimalInput(c, &s, lo, hi, step, opts...)` | `DecimalInput(c, &s, DecimalBounds(lo, hi, step), opts...)`（字符串，空串表示不限制） |
  | `Meter(c, v, lo, hi, levels)` | `Meter(c, v, MeterRange(lo, hi), MeterLevels(levels))` |
  | `Notify(c, title, desc, action, onAction, opts...)` | `Notify(c, title, desc, NotifyAction(action, onAction), opts...)` |
  | `Confirm(c, &open, title, msg, onOk)` | `Confirm(c, &open, title, msg, OnOk(onOk))` |
  | `FindBar(c, &open, &query, matches, &current)` | `FindBar(c, &open, &query, FindBarMatches(n), FindBarCurrent(&current))` |
  | `GridView(c, &st, n, minWidth, height, item)` | `GridView(c, &st, n, item, GridMinWidth(w), GridHeight(h))` |

  不传区间/步长时的默认值与旧行为一致（`0–100`、步长 `1`；金额输入不限制），截图基线与示例像素无变化。`samples/`、`gallery/`、教程与 `docs/08` 均已同步。

### 重构

- **拆分 `widgets/select.go`（1058 行）**：按控件拆为 `control.go`（通用选项与配置）、`checkbox.go`（Checkbox / CheckboxAll / Radio）、`switch.go`、`slider.go`（Slider / RangeSliderDouble / Rate）、`segmented.go`（Segmented / Toggle / ToggleGroup）、`select.go`（单选 + core）、`select_multi.go`、`select_search.go`、`combobox.go`（Combobox / AutoComplete）。纯文件移动，不改任何导出 API 与行为。
- **`tools/genfacade` 按符号名排序输出**：门面内容与「符号写在哪个文件」解耦，拆文件/改名不再产生无意义 diff（`go generate ./ant` 幂等）。

### 修复

- **目录重构后的全面一致性检查**：补齐 `internal/` 迁移遗漏的引用——`.github` 的 Issue/PR 模板、`.gitignore` 注释、视觉审计技能文档、设计文档 01–10/ADR 里的包限定调用（`theme.Apply`→`ant.Apply`、`extra.Tree`→`ant.Tree` 等）、`mygo.json` 版本（0.5.4→0.6.0）、Homebrew 模板注释（`scripts/pkgmeta`→`tools/pkgmeta`，tap 仓库已同步）；`docs/meta` 的分析/总结补了「路径为当时状态」的阅读提示。设计文档中已删的旧文件（`mygo_names.go` 等）保留为历史记录。
- **日历示例的截图随日期漂移**：`ui.Calendar` 会给「今天」描边，示例原先展示 2026 年 11 月且当天正好落在网格的 12 月溢出区，跨过午夜后 8 张基线全部失效。两个日历示例改为固定在过去月份（2026-06），基线重拍并补了说明（docs/design/07 §8）。

- **Scoop 清单缺 `extract_dir`**：Windows 归档内含单层目录（`mygo-ant-design-gallery-<版本>-windows-amd64/`），Scoop 默认在原位解压，`bin` 会找不到 exe。manifest 补 `extract_dir`（含 `autoupdate` 的版本变量），`pkgmeta` 测试同步断言。
- **重跑旧 tag 时新任务报错**：`tokens` / `packaging` 任务改用 `tools/` 下的新脚本，早于 v0.7.0 的 tag 没有它们。现在检测到目录不存在时打印说明并跳过，历史版本重跑不会变红。
- **`release.yml` 被 GitHub 判定为 Invalid workflow file**：`secrets` 上下文不能出现在 `if` 表达式里（`if: ${{ secrets.PACKAGING_PUSH_TOKEN != '' }}`），改为在 shell 内判断变量是否为空；CI 新增 `actionlint` 步骤，工作流语法错误在 PR 阶段即可发现。
- **`theme.WithoutFocusRing()` 无效**：桥接层先置空 `Focus` 再调用 `WithAccent`，后者重算焦点色把它覆盖掉，导致静态截图场景仍画焦点环。改为 `WithAccent` 之后再置空，并由 `theme/options_test.go` 断言 `Focus == ui.Transparent`。

- **tag 触发的 Pages 部署仍被环境策略拒绝**：GitHub 的「部署分支与标签」规则要求分支与 tag **分别配置**（`type: branch|tag`），此前加的 `v*` 是 branch 类型规则，v0.6.0 发布时 Pages 任务依旧 0 步失败。已改为 tag 类型规则 `v*`（保留 branch `main`），v0.6.0 的 Release 工作流重跑后部署成功。
- `tools/genfacade` 输出直接 gofmt 格式化；`go:generate` 在包目录内运行需显式 `-src .`，修复 CI 中「gofmt 检查」步骤门面 diff 误报。
- wasm 首页 canonical / og:url 补末尾斜杠，与 Pages 实际地址一致。

## [0.7.1] - 2026-12-03

### 变更（破坏性）

- `SizeKind` 零值重构：零值即中档（`TableSize(ant.Small)` / `AvatarSize(ant.Small)` 此前失效）；
  控件可见文案全量接入 `Locale`；语义枚举统一与一批 API 易用性改进（完整清单已并入上方 1.0.0 小节）。
- CI：`deploy-pages` 查找 artifact 的已知竞态改为带退避重试；清理 golangci-lint 告警。

## [0.7.0] - 2026-12-03

### 变更（破坏性）

- **API 只保留 antd 命名的单一入口**：移除全部兼容别名（`Breadcrumbs` / `TabsItems` / `StepsItems` /
  `AvatarEl` / `NumberInputV` / `Rate` / `Spin` / `DatePicker` …）与 `SplitButton` / `PrimarySplitButton` /
  `StepSlider` 入口，统一走 `DropdownButtonStyle` 与 `Slider` + `NumberStep` / `NumberMarks`。
- MyGo 有、antd 没有的控件归档为「原生补充」分组（`ant/native_skins.go`），每个控件注明无 antd 对应物。
- 视觉按 antd 6.7.2 逐控件对齐（第 5–14 轮审核，99 页全部通过）：Alert / Timeline / Collapse / List /
  Tag / Badge / Card / Descriptions / Statistic / Avatar / Empty / Result / Progress / Modal / Drawer /
  Tooltip / Popover / Table / Tree / Upload / Transfer / Notification / Skeleton 等；`RangeSlider` /
  `ColorPicker` 触发器 / `CheckboxGroup` 主框 / `Rating` 改为自绘 antd 样式。

## [0.6.1] - 2026-12-03

### 变更（破坏性）

- **统一入口包 `ant`**：一次 `import "…/ant"` 即可用控件、主题、缺口控件与图标；随后实现全部并入
  `ant/`（不再有生成门面与 `go generate` 步骤），旧的四包入口下沉到 `internal/`。
- 位置参数 ≥4 的 12 个构造函数改为 Option（如 `NumberInput(c, &v, ant.NumberRange(…), ant.NumberStep(…))`）。
- 新增 Homebrew / Scoop 清单生成与自动发布、截图基线跨平台像素容差比对、文档统计守卫；
  README 改为英文主文档、中文作为补充；在线预览首屏减重 24% 并显示下载进度。

## [0.6.0] - 2026-12-02

### 新增

- **静态控件文档站**（`tools/docsite`）：复用 `samples` 注册表与截图基线，为 99 个控件页生成可被搜索引擎索引的 HTML（中英文名 / 简介 / 示例代码 / 截图 / 在线体验深链），附控件目录、`sitemap.xml`、`robots.txt`、`llms.txt`、favicon 与 OG 图片；随 Release 的 `pages` 任务一起部署到 <https://lishuangquan1987.github.io/mygo-antdesign/controls/>。wasm 首页补 `lang="zh-CN"`、description / canonical / OG 标签与 `<noscript>` 文档入口。
- **`ant` 门面包**：`import "github.com/lishuangquan1987/mygo-antdesign/ant"` 无需再起别名；由 `tools/genfacade` 从 `widgets` 导出符号生成（`go generate ./ant`），`ant/facade_test.go` 与 CI 守卫保证不过期。
- **文档**：英文 `README.en.md`；`docs/guides/faq.md`（平台依赖 / 字体 / Wayland / Gatekeeper / wasm 浏览器要求 / 状态管理 / 基线平台）；`docs/tutorial/01-getting-started.md` 入门教程（3 个完整程序，`docs/tutorial/tutorial_test.go` 在 CI 中逐块编译）；`widgets/doc.go`、`extra/doc.go` 独立包注释。
- **Godoc Example**：`ExampleButton` / `ExampleInput` / `ExampleForm` / `ExampleTable` / `theme.Example`，pkg.go.dev 可直接运行。
- **发布**：Release 附件附 `SHA256SUMS`（新 `checksums` 任务按实际附件生成）与 SLSA 构建来源证明（`actions/attest-build-provenance`）；`tools/releasenotes` 从 CHANGELOG 生成 Release notes；README 补 `go install`、校验与证明验证说明。
- **社区**：新增 `CODE_OF_CONDUCT.md`（Contributor Covenant 2.1）与 `NOTICE.md`（第三方许可汇总：go-qrcode、@ant-design/icons、依赖许可）；README 增加商标免责声明、「稳定性」小节（0.x API 承诺）、FAQ / 教程入口、Discussions 与 `good first issue` 引导；开启 GitHub Discussions、补齐 16 个 topics、homepage 指向在线预览站、关闭空 Wiki、合并 3 个 Dependabot PR、新建 8 个贡献者 Issue。
- **工程**：`Makefile` 新增 `lint` / `style` / `docsite` 目标，`check` 拆为 fmt-check / vet / lint / test / style；CI 改为 PR + push main 触发，Go 矩阵覆盖最低版本与最新稳定版，gofmt 步骤内校验门面是否过期；`go.mod` 下限由依赖决定为 1.27.3。
- **文档口径**：README 构造函数数 141+7 → 150+7（按 `func X(c *ui.Context…)` 统计），截图基线 manifest 路径修正为 `samples/testdata/golden/controls/manifest.json`，快速开始与 `gallery/quickstart.go` 统一为 `ant` 别名。

- **文件按功能重命名**：`widgets/gaps2.go` → `feedback_more.go`、`mygo_names.go` → `mygo_aliases.go`、`native_packages.go` → `subpackages.go`、`new_features_test.go` → `antd_parity_test.go`、`gallery/audit2_test.go` → `audit_screenshots_test.go`；`mygo.json` 版本 0.1.0 → 与 Release 同步。

### 修复

- **发布后网站仍是旧的**：根因有二——`github-pages` 环境的「部署分支策略」只允许 `main`，tag（v0.5.2 / v0.5.3）触发的 Pages 部署在执行任何步骤前即被拒绝（0 步运行、2 秒失败）；且其后 `175b82c` 直接删除了 Pages 工作流，Release 只上传安装包，预览站彻底不再更新（线上停留在 v0.5.3）。现已修复：环境的部署分支策略放行 `v*` tag；`release.yml` 恢复 Pages 部署为 `pages` 任务，发布 Release 与手动触发（填 tag）两个入口都会「重传安装包 + 重新部署在线预览」，README 恢复在线预览链接与徽章。

### 变更

- **发布入口**：发布 Release 与 Actions 页面手动触发（填 tag）两个入口都会同时「重传安装包 + 重新部署在线预览」，预览站与安装包始终同版本。

## [0.5.4] - 2026-12-02

### 变更

- **MyGo 升级 v0.10.0 → v0.11.1**：`go build/vet/test` 全绿，仅 2 张基线（「表单内日期」紧凑档）有 6×6 像素的文字光标杂色差异、无布局位移，已重生成。
- **发布流程只保留 Release 一个 workflow**：删除 Pages 工作流（当时因 tag 触发的部署被环境策略拒绝而移除；已在 Unreleased 中恢复并修复根因）。

## [0.5.3] - 2026-12-02

### 修复

- **发布收敛为 release 单一入口**：push 不再触发 Actions，Actions 页面只保留 Release 一个按钮；修复 Pages 工作流 heredoc 缩进导致的构建失败（tag 触发的部署被环境策略拒绝这一根因当时未解决，见 Unreleased）。

## [0.5.2] - 2026-12-02

### 新增

- **i18n**：`internal.Locale` + `ant.SetLocale`（antd ConfigProvider locale 的轻量等价物），「确定 / 取消 / 暂无数据 / 共 N 条 / 移到右侧 / 跳转到页…」等全部默认文案可替换，默认仍为简体中文。
- **控件能力**：`DateRangePicker`（起止倒挂自动交换）；`TableColumn.Comparator` 自定义排序比较器；`PaginationQuickJumper` 页码快跳；`FormItemDepends` 跨字段校验；`SkeletonActive` 呼吸动画；`UploadPicker` 可注入文件选择器（绕开阻塞式系统对话框，Tester 可回归）。
- **自绘统一**：`AutoComplete` 不再透传原生，改走自绘触发器 + 候选面板（与 Select 同款观感），按输入过滤候选（antd 默认 filterOption）。
- **动效**：Carousel 切页滑入（250ms，ReduceMotion 直接就位）；Descriptions bordered 真实网格线 + 浅灰标签列；ImageEl 预览工具条（缩小 / 放大 / 旋转 / 重置）。
- **无障碍**：Switch（RoleSwitch + 朗读名）、分页箭头（上一页 / 下一页）、Image 预览按钮补 `Label`；新增 `AriaLabel` 选项与 `TestAccessibilityRoles` 回归。
- **工程**：CI 新增 golangci-lint（`.golangci.yml`，当前 0 告警）、`-race` 竞态检测与覆盖率统计；`skip2/go-qrcode` 内化到 `internal/qrcode`（MIT，保留 LICENSE），本库实现零第三方依赖；新增 `BenchmarkSelect1k` / `BenchmarkInput` / `BenchmarkSkeleton` 渲染基准；动画示例冒烟回归（推进时间多帧渲染 + 帧收敛断言）；Select / Combobox 键盘导航测试；Gallery 基线新增「暗色 × 紧凑 × 大字号」组合（基线平台首跑生成）；wasm 在线预览支持 `#/页名` 深链直达控件页；补 `CONTRIBUTING.md` / `SECURITY.md` 与 API 弃用策略。
- **控件能力补全（对齐 antd）**：`Loading`（Switch 加载态，轨道内旋转指示、期间不可切换）、`SliderMarks`（滑轨刻度标注）、`TreeAllExpanded`（受控展开，外部布尔值统一控制全部分支）。
- **示例补全**：按钮式单选（ToggleGroup 等价 Radio.Button 组）、开关加载中、滑块刻度、受控展开树；示例总数达 291 片段 / 99 控件页。
- **能力补全（对齐 antd v5）**：Table 自定义单元格 `TableRender` + 分页 `TablePagination` + 虚拟滚动 `TableVirtual`；Form 即时校验 `FormItemValue`/`FormItemRules`（必填/长度/正则/自定义）；`SelectMulti` 多选、`SelectSearch` 可搜索下拉；Tabs `TabsOnChange`/`TabsCard`；Pagination `Disabled`/`ShowTotal`/`PageSize`；Carousel `Autoplay`/`Arrows`/`Dots`；Upload `Extensions`/`MaxCount`；Transfer `Searchable`；`BadgeStatus` 状态点；Statistic `Formatter` 与千分位；Timeline `Pending` 待办节点；Message/Notify 类型与时长；Notification 类型图标；选择类控件统一占位 `Placeholder`。
- **Gallery 示例**：为新能力补齐 14 个示例（Tabs 卡片式页签、Pagination 选项、Select 多选与可搜索、Badge 状态徽标、Timeline 待办节点、Statistic 格式化、Form 即时校验、Notification 类型、Table 行多选与自定义单元格、Upload 类型与数量限制、Transfer 搜索、Carousel 箭头与自动播放），全部随页入库、代码即源码。

### 修复

- **列表选中行**：`ListState.Selected` 由 MyGo 用主色实底画整行，行内文字仍是正文色（黑字压主色蓝，几乎不可读）。选中行改为 antd 的浅主色底（`colorPrimaryBg`），正文色保持可读；多选与单选共用同一底色。
- **开关**：关闭态滑块被 `ButtonBase` 的默认主轴居中浮在轨道中间（开启态靠 Margin 侥幸贴边）。轨道改 `Justify(Start)`，滑块贴左 2px；关闭态轨道色从 `Border`(#d9d9d9) 改为 antd 的 25% 正文色(#bfbfbf)，白滑块不再「消失」在轨道里。
- **滑动条**：MyGo 原生手柄是 20×16 白色胶囊、只有一层 8% 阴影勾边，白卡片上几乎看不见。改为自绘 antd 手柄（14px 白圆 + 2px 主色环）与 4px `fillSecondary` 轨道，`OnChange`/禁用语义不变。
- **Tooltip 悬停无提示**：`Theme.Inverse` 留零时由引擎回退到 Text，控件里读到的却是零值（全透明），气泡成了「透明底 + 透明字」。改用 `internal.InverseFill/InverseText` 做同样的回退。
- **Tour 没有遮罩**：引导卡片只是一张浮卡，看不出「在引导」。补 antd 的全屏遮罩（黑 45%）并给卡片加浮层阴影；Drawer 遮罩同步改用 `internal.Mask`（原先暗色下会派生出一层浅灰遮罩）。
- **固定表头示例被裁**：`TableVirtual(40)` 比一行还矮，首行文字被表体视口裁掉半行；改为 `Space(30)`（约 3 行）。
- **菜单类选项居中**：Mentions 候选、SelectMulti 选项用 `ButtonBase` 但没定主轴对齐，复选框 + 文字整块居中在面板里；改 `Justify(Start)` 与菜单项一致。
- **浮层灰底**：MyGo 用 `Theme.Background` 画浮层面板（`stylePanel`）、窗口底与未选中复选框，而桥接层把 `Background` 映射成了页面底色 `colorBgLayout`（亮 `#f5f5f5` / 暗 `#000`），于是 Select 多选、Popconfirm、Popover、Cascader、TreeSelect、Mentions、日期/时间面板、取色板、TokenField 候选、Tour 卡片全部带一层页面灰。现在 `Background` 映射为容器色 `colorBgContainer`，页面底色改由 `internal.LayoutBg` 显式提供（Gallery 内容区、Segmented 承托底、表头/斑马纹、滑轨槽等 20 处派生同步迁移）。
- **浮层尺寸**：`ui.Popover` 默认给面板 `MinWidth(锚点宽)` + 页面灰底；自绘浮层改走 `ui.PopoverBase` + `internal.PopupPanel`，面板按内容宽度、容器色、1px 描边与轻阴影（Select 多选面板从整行宽收回到 224px 内容宽）。
- **字号下限（可读性）**：控件/示例/Gallery 里原本用 `internal.Rem(t, 0.86/0.9/0.95)` 直接设文本字号，紧凑档（基准 12）会算成 10–11px，DirectWrite 下笔画发虚。全部文本字号改走 `internal.FontText`（自带 12px 下限，antd `fontSizeSM`），紧凑档实测小字号节点 173 → 0。
- **静态检查**：`internal/check` 新增「文本字号低于 12px」规则（`FontSize(10)` 与 `FontSize(Rem(…, <1))`），防止再退化。
- **Gallery 工具条**：并排对比入口（docs/06 F2）此前只有 `g.compare` 状态、没有 UI 入口，文档承诺的亮暗/密度并排对比无法触达；工具条补回「对比：单栏 / 亮暗 / 密度」，并让总览页也具备主题 / 尺寸 / 品牌色工具条（原先总览页无法切主题）。
- `samples/divider` 垂直分割线示例改用 `internal.ControlHeight` + `t.Space`：裸 `Height(32)` 在大尺寸（按钮 40）下比控件矮一截。
- README 构造函数数 144→148（与 docs/06 对齐）；CHANGELOG 0.6.0 未打 tag 移入 Unreleased；docs/06 三处过期表述（逐控件示例 / IDE 示例 / 逐控件基线）清理。
- `docs/design/antd-demo-gap.md` 按 `samples.Pages()` 重算：99 页 / 291 片段 / 聚合 308 处，汇总表逐行更新。
- README 截图基线平台声明修正：基线由 Windows 生成（`samples/testdata/golden/controls/manifest.json` 为准），Linux / CI 只渲染不比对。
- Pagination 快跳输入框嵌套在行容器内时 `Submitted()` 不传播的坑：改用 `OnSubmit` 回调（排坑记录见 docs/06 §11.4）。
- **按钮交互态色阶**：outlined/dashed/text/link 变体的 hover 原先用派生色（#1369E0，偏暗）或直接用 active 色，与 antd v5「hover 提亮一档（5 号色 #4096FF）、active 加深一档（7 号色 #0958D9）」不符。`internal.ButtonPalette2` 中四类变体统一改为 `lighten`/`darken` 派生，实底/描边/文字/链接 hover 一致提亮、pressed 一致加深。
- **控件页示例收敛**：删去「更多录入控件」大杂烩片段（同时演示 Hyperlink/DecimalInput/SearchField/Stepper/TokenField/EditableText/Calendar 7 个控件，被复制到 7 个控件页，页面内容与标题不符）。SearchField、Stepper 各自新增专属示例，Calendar 恢复为「基础日历」，`pageOverrides` 同步清理该映射。
- **逐示例截图基线孤儿清理**：示例索引位移后 280 个旧基线文件不再被引用，按合法文件名集合删除；新增 148 个。
- `Watermark` 把水印铺满整个窗口（含侧栏与工具条）：覆盖层改用宿主矩形，只在包裹内容内平铺。
- `FormItemRequired` 只画必填星号、不参与校验（标了必填却放行空值）：星号同时作为「必填」规则，空值即报错。
- `Pagination` 禁用态看不出禁用（选中页码仍是主色实底）：文字与选中底色一并置灰。
- `Select` 触发器右侧下拉箭头被单行文本挤出可视区：文本改 `Grow(1)`，箭头稳定贴右端。
- `UploadExtensions` 需要写「.png」才匹配：改为带点/不带点等价，均不区分大小写。
- Gallery 的 Form 示例用函数内局部变量存值，每帧重建导致输入被清空：改用 `ui.Local` 跨帧保存。
- `TableVirtual` 的 30 行门槛去掉：现在等价于 antd 的 `scroll.y`（任何行数都可限高滚动）。

### 变更

- **性能**：`icon.Icon` 增加解析缓存（mygo 的图片缓存以 `*SVG` 指针为键，此前每帧重复解析且栅格化缓存全程 miss）。
- **视觉统一**：Button loading 走 `ant.Spin`；Alert/Notification 图标改为 SVG + 矢量字形；Stepper/Statistic 趋势/搜索框/表格排序/级联箭头改用 icon 包 SVG。
- **一致性与可维护性**：`Confirm` 改用自绘 Modal（与 Modal 同一观感）；`sample.Register` 重名 panic、`All()` 返回副本、新增 `Sample.Page` 声明式页归属；Gallery 拆分为 app/sidebar/home/codepanel/compare，对比模式补 Scroll 兜底；快速开始与 README 逐字同源（测试守卫）。

## [0.5.1] - 2026-11-27

### 新增

- **Gallery 每控件一页**：`samples/pages.go` 把 13 组 / 84 片段聚合为 **99 个控件示例页**（页名对齐 antd 官网、MyGo 命名优先，同控件多片段合并、一片段多控件展开共享代码）；侧栏「开始」首页入口 + 每控件条目（含示例数）；新增首页（主视觉 / 特性卡片 / 统计 / 快速开始）；新增 `docs/images/home.png`。
- **控件改造清单** `docs/design/10-checklist.md`：MyGo 原生控件（111 个构造函数，含 Base 底座结论）与 antd 缺口控件（35 个）的双清单打勾总览，全部完成；后续新增控件先加 `[ ]` 再打勾。

## [0.5.0] - 2026-11-27

### 变更

- **UI 细节对齐 antd v5**：自绘 Table（表头底色/16px 内边距/行分隔线/悬停选中/排序 caret）、自绘 Tabs（32px 间距/主色下划线）、Input 双边框与焦点环修复、Progress 线形换算与环形 120px、Alert 语义图标、Card/Modal 间距与阴影、Gallery 整体重构（品牌区/搜索/分类目录/工具条/卡片/暗色截图）。详见 [docs/09](docs/design/09-antd-parity.md)。
- **第二批控件校准**：Pagination（32×32 页码 + 翻页箭头 + 悬停主色描边）、Steps（32px 图标/2px 连线）、Empty/Result（64/72px 插画、14/24px 文字）、FormItem（纵向标签 + 红色必填星号 + 24px 项距）、Collapse（44px 头 + `#fafafa` 底）、Checkbox（8px 间距 + 标签可点击）。
- **第三批校准**：Drawer（378px 宽/56px 头/24px 体）、List（12/16 内边距 + 悬停选中）、Descriptions（14px 标签 + 16px 内边距）、Timeline（10px 圆点/2px 连线）、Gallery 默认窗口 1280×800。
- **第四批校准**：Switch 自绘 44×22 轨道 + 18px 滑块（补鼠标悬停单测）；Tooltip 补充悬停交互测试（箭头受原生 tooltip 层限制，记录在 docs/09）。
- **第五批校准**：Tag（22 高/7 内边距/关闭按钮悬停反馈）、Badge（20×20 角标/12px 字号）、Gallery 新增「字号 小/中/大」全局切换与工具条换行；`theme.WithFontSize` 补充单测。
- **第六批校准**：Select 改为 `ui.SelectBase` 自绘（32px 高/11px 内边距/右侧箭头/32px 选项/选中浅底），保留键盘导航与原有点击交互测试。
- **第七批校准**：Drawer 打开时 220ms 从右侧滑入、Modal 打开时 200ms 缩放淡入（`AnimateTo`，尊重 ReduceMotion）；Drawer 测试补充动画帧断言与等待。
- **第八批校准（extra 缺口控件）**：Transfer（方形复选框/32px 行/40px 浅灰表头/箭头按钮）、Upload（96px 拖放区/40px 图标/16px 文案/文件行悬停）、Cascader/TreeSelect 触发器（chevron 图标 + 悬停主色描边）。
- **第九批校准**：Combobox 改为 `ui.ComboboxBase` 自绘（32px 输入框/11px 内边距/32px 候选面板），修复选中项未写回输入框的问题；AutoComplete 维持原生。
- **MyGo 全量覆盖审计**：docs/02 新增 §九 完整覆盖矩阵（111 个 `package ui` 构造函数逐项状态）与「同类型以 MyGo 命名」规则；新增 `widgets/mygo_names.go` 24+ 个 MyGo 命名入口（Breadcrumbs/Avatar/NumberInput/Progress/Rating/Spinner/RangeSlider/StepSlider/CheckboxGroup/Toolbar/GridView/SplitButton 等）；新增 `samples/native` 分组 5 个示例，示例总数 79、逐示例基线 308 张。
- **第十批：子包与 Buffer 输入适配**：`TextInputBuffer` / `TextAreaBuffer` 复用 Input/TextArea 外框；新增 `widgets/native_packages.go` 适配 `ui/markdown`（Markdown）、`ui/editor`（CodeEditor/DiffView）、`ui/chart`（ChartPlot）、`ui/richtext`（RichTextEditor）、`ui/netimage`（RemoteImage）、`ui/video`（OpenVideo）；`samples/native` 增加 Markdown 示例（共 6 个），示例总数 80、基线 312 张。
- **第十一批：子包示例补齐**：`samples/native` 增加 CodeEditor、ChartPlot、RichTextEditor、RemoteImage 示例（共 10 个）；RemoteImage 因网络依赖加入基线排除表；示例总数 84、基线 324 张。
- **第十二批：按文档计划收尾**：Gallery 新增「尺寸 小/中/大」全局切换，代码区改为 `ui/editor` 只读代码视图（语法高亮 + 行号）；主题新增 `theme.HighContrast()` 高对比预设与 `WithTextInverse`（桥接 `InverseText`）；docs/01、03、04、06、07 的状态与 TODO 同步更新。
- **README 截图更新**：`docs/images/gallery.png`（1280×800 亮色）、`gallery-dark.png`、`quickstart.png` 由 `WRITE_DOCS_SCREENSHOTS=1 go test ./gallery -run TestWriteDocsScreenshots` 重新生成。
- **Release 工作流说明**：`release` 事件使用 tag 内 workflow 版本；旧 tag 失败时可在 Actions 手动触发（main 最新 workflow）并填入该 tag 重传。（后续已取消手动入口，改为只认 `release` 事件，见 Unreleased「发布流程收敛为单一入口」。）

- **README 重写**为标准开源项目结构：徽章、特性、Gallery 本地构建/运行、安装、快速开始、控件覆盖表、主题与密度、开发测试、项目结构、文档索引、发布与贡献。
- **CI/Release 工作流重写**：Release 发布自动构建 5 平台 Gallery 安装包并上传附件；`workflow_dispatch` 支持填入已发布 tag 手动构建并上传到对应 Release；补充并发控制、Release 存在性校验与构建摘要。
- 新增 `Makefile`（`run`/`build`/`test`/`check`/`baselines`）与 `.gitattributes`（统一 LF、二进制标记）。
- Gallery 注册缺失的 IDE 示例分组；截图基线按 LF 源码重新生成。

### 计划中

- 系统亮暗自动跟随（MyGo `ui` 暂未暴露系统外观 API，见 ADR 0002）。
- Gallery 全局尺寸切换（各控件尺寸选项无统一注入点）与 `ui/editor` 代码视图。

## [0.4.0] - 2026-11-27

### 变更

- README 与 CI/Release 工作流重写；Release 打包改为纯 Go 工具（`tools/package`），修复跨平台归档；新增 `Makefile` 与 `.gitattributes`。
- 逐示例截图基线扩展为 4 组合（亮/暗 × 标准/紧凑，288 张）；Drawer/Modal 开场动效；Select 自绘对齐 antd；第二至五批 antd 细节校准。

## [0.3.1] - 2026-11-27

### 变更

- antd v5 细节对齐与 Gallery 重构，重拍 README 截图。

## [0.3.0] - 2026-11-27

### 新增

- **antd 缺口控件（P1）**：`Empty`、`Result`、`Skeleton`、`Statistic`、`Descriptions`、`Timeline`、`Spin`。
- **antd 缺口控件（P2）**：`Tooltip`、`Popconfirm`、`Collapse`、`Form` / `FormItem` / `FormGroup`、`List`、`Sidebar` 系列、`Splitter` 系列、`AutoComplete`、`Drawer`、`ImageEl`、`ColorPicker` / `ColorPanel`、`ProgressCircle`、`Toggle` / `ToggleGroup`、`Affix`。
- **antd 缺口控件（P3）**：`Watermark`、`Mentions`、`Tour`、`Notification`、`FloatButton`、`Anchor`、`BorderBeam`、`Masonry`。
- **原生控件补全包装**：`Hyperlink`、`DecimalInput`、`SearchField`、`Stepper`、`Calendar`、`TokenField`、`EditableText`、`Meter`、`Collapsible`、`Accordion` / `AccordionItem`、`Popover`、`ContextMenu`。
- **主题**：`theme.WithFollowSystem()`（跟随系统强调色/高对比/文字缩放，默认关闭，见 ADR 0002）。
- **Gallery**：侧栏分类分组 + 搜索 + 每组示例数、代码复制按钮、亮暗对比与密度对比、按平台生效的截图基线。
- **示例**：新增 `samples/ide`（紧凑型 IDE 布局）；`tools/visualcheck` 可把任意示例分组渲染为 PNG 供人工核对；每个控件均有示例（12 组 / 74 片段）。
- **逐示例截图基线**：`samples/golden_test.go` 按亮/暗 × 标准/紧凑 4 组合渲染 288 张逐示例 PNG（含平台 manifest），含动画的 2 个示例不纳入逐字节比对。

### 变更

- `samples/testdata/golden/` 改为 3 张稳定基线（亮标准、暗标准、亮紧凑）；并排对比含加载动画，逐帧像素不稳定，改由交互测试覆盖。
- 文档全面校对：版本、计数（106 个控件构造函数 / 12 个分组 / 66 个片段）、API 签名与已知限制。

### 修复

- 截图基线在 Linux CI 上因字体栈差异永久失败：改为带平台清单（`manifest.json`），跨平台只渲染不比对。
- `ant.Toggle` / `ant.ColorPicker` 在拉伸容器中被撑满宽度：改为内部 `Row` 包裹，恢复内容宽度。

## [0.2.0] - 2026-11-27

### 新增

- 缺口控件首批：`Tree`、`Upload`、`Transfer`、`Carousel`、`QRCode`、`Cascader`、`TreeSelect`（`extra/` 包）。
- Release 工作流：5 平台交叉编译安装包，release 后自动附加。
- 截图基线按平台生效（`samples/testdata/golden/manifest.json`）。

- README 快速开始与安装说明重写；文档补充 API 勘误表与状态列。

## [0.1.0] - 2026-11-26

### 新增

- 主题层：`AntToken` → `ui.Theme` 桥接，亮/暗、品牌色、标准/紧凑密度。
- 9 组原生控件换肤：Button、Typography、Divider、布局、输入、选择、数据展示、表格、反馈、导航。
- 44 个 antd 图标常量（`icon/`）。
- Gallery 示例应用骨架 + 全部设计文档（`docs/01`–`docs/08`、ADR）。

[Unreleased]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v2.0.0-rc.2...HEAD
[2.0.0-rc.2]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v2.0.0-rc.1...v2.0.0-rc.2
[2.0.0-rc.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v1.0.1...v2.0.0-rc.1
[1.0.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v1.0.0...v1.0.1
[1.0.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.0...v1.0.0
[0.7.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.7.0...v0.7.1
[0.7.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.1...v0.7.0
[0.6.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.6.0...v0.6.1
[0.6.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.4...v0.6.0
[0.5.4]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.3...v0.5.4
[0.5.3]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.2...v0.5.3
[0.5.2]: https://github.com/lishuangquan1987/mygo-antdesign/compare/0.5.1...v0.5.2
[0.5.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.5.0...0.5.1
[0.5.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.4.0...v0.5.0
[0.4.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.3.1...v0.4.0
[0.3.1]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.3.0...v0.3.1
[0.3.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/lishuangquan1987/mygo-antdesign/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/lishuangquan1987/mygo-antdesign/releases/tag/v0.1.0
