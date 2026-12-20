# 19 · habit-mobile 严格使用 ant-mobile：自建控件清零与库缺口补齐（2026-12-20）

> 状态：已完成实现、自动化门禁、Android 安装 / UI 冒烟与 8 张 Round 6 Android 实拍；
> 截图与模拟器重启后的 GPU 排查记录见 §6。
> 基线：`d859cfe`（Round 5 审查修复已推送）；本轮为一次任务提交。

## 1. 要求与判定标准

用户要求：**habit-mobile 严格使用 ant-mobile 开发；如果效果达不到，要考虑是不是 ant-mobile
库缺失了什么**。因此本轮不再把「效果达不到」当作在应用层自建控件的理由：能用 ant-mobile
现有控件表达的改用它；现有控件缺选项就补选项；ant-mobile / antd-mobile 确实没有的能力就在
ant-mobile 包内实现为**本地扩展控件**（与现有 Card 页脚、Calendar 月视图等本地扩展同一惯例）。

判定标准：

1. habit-mobile 业务代码中**不允许**出现自建交互控件：`ui.ButtonBase`、`Painter`/`Draw`、
   `OnKey` / `OnPointer`、`ui.Overlay`，以及自定义按钮 / 卡片 / 标签 / 统计块 / 头像徽标 /
   分隔线 / 章节标题 / 色块选择 / 图表 / 月历实现。
2. MyGo `ui` 只保留**布局、排版、状态与根滚动**原语：`Column / Row / Box / Text / ScrollView`、
   `Dynamic / Show / Watch / Signal`、`RoleHeading`、`View` 根入口与滚动状态；不再用它们
   复刻可复用控件。
3. 所有可复用控件与基础视觉（按钮、卡片、标签、头像、分隔线、标题、统计、弹层、
   导航、输入、步进器、开关、选择器、Toast、Empty、Progress、图表、月历、色块单选）都从
   ant-mobile 导入。

## 2. 审计：改造前 vs 改造后

改造前（Round 5 结束）habit-mobile 约 3500 行业务 UI，其中自建控件多达 12 类 helper、
38 处按钮调用、10 处卡片、13 处标签、3 处统计格、8 处主题徽标、9 处分隔线、1 个自绘曲线图、
1 个自绘 6×7 月历与 1 个自建色块单选；`widgets.go` 231 行里只有 2 个纯计算函数。

改造后（`widgets.go` 52 行）：仅剩 `pageColumn`（滚动布局）、`habitCard`（ant-mobile Card 的
薄选项封装）、`themeAvatar`（ant-mobile AvatarIcon + 主题色映射）、`todayPercent/percentText`
两个纯计算；业务文件中**已无** `ui.ButtonBase`、`.Draw(`、`.OnKey(`、`.OnPointer(`、
`ui.Overlay`、`painter`；完整 grep 只剩 `ui.ScrollView` 一个非布局/文本/状态原语。

| 能力 | 改造前（habit 自建） | ant-mobile 原有 | 本轮处置 |
| --- | --- | --- | --- |
| 实心 / 描边 / 文字按钮（38 处） | `filledButton` / `outlineButton` / `textButton` / `textButtonDisabled` 直接 `ui.ButtonBase` + 自定义样式 | `Button`（颜色 / 填充 / 形状 / 尺寸 / 禁用 / Block / Loading / Aria） | 38 处全部改为 `antmobile.Button(...)`；文本 / 图标按钮改用 `ButtonFill(FillNone)` + `ButtonSize(SizeSmall)` + 新 `ButtonContent`；删除 6 个 helper |
| 仅图标 / 复合内容按钮（10+2 处） | `iconButton` / `stepIconButton` 自定义 32px ButtonBase + Icon | `Button` 只有字符串 label，**缺 children / 图标内容能力** | **库缺口**：新增 `ButtonContent(func())`；纯图标按钮传空 label + `ButtonAriaLabel` + `ButtonContent(Icon…)`；禁用走 `ButtonDisabled` |
| 卡片（10 处，含 Hero / 图表卡 / 提示卡） | `cardColumn`：Column + radius16 + 1px border + padding14 + gap10 | `Card` 仅标准白底 / RadiusM / 左右 12px，**缺底色、圆角、描边、flush** | **库缺口**：新增 `CardBackground` / `CardRadiusDIP` / `CardBordered` / `CardFlush`；Hero 用 `CardBackground(Primary)+RadiusDIP(20)+Flush`；普通卡走 `habitCard`（Card + 三个选项 + 正文列内边距与 gap） |
| 胶囊标签（13 处，主题色 / 成功 / 警告 / 危险 / 中性） | `pill(text, fg, bg)`：自定义圆角盒 + 彩色文字 + 淡底 | `Tag` 仅 5 档语义色，**无法表达主题强调色与自定义淡底** | **库缺口**：新增 `TagAccent(fg, bg)`；13 处改为 `antmobile.Tag(..., TagAccent(...), TagRound(true))` |
| 主题图标头像（8 处） | `themeBadge`：自建圆角 Box + 淡色底 + Icon | `AvatarIcon` 固定灰底，**缺底色覆写** | **库缺口**：新增 `AvatarBackground(color)`；`themeAvatar` 改为 `AvatarIcon(..., AvatarBackground(accent alpha .14))` |
| 统计格（趋势 3 格 + Hero 3 格） | `statTile` / hero 内嵌 tile：自定义 Column + 背景 + 字号层级 | Grid 有、**没有 Statistic / 统计数值组件** | **库缺口**：新增本地扩展 `Statistic(label, value, unit, opts…)`（底色 / 数值色 / 次要文字色可覆盖）；使用 `antmobile.Grid(3, …, 3, GridGap(2))` 排布 |
| 章节标题（4 处） | `sectionHeader`：17px 粗体 + 12px 说明，手写 RoleHeading | **没有 SectionHeader / 页面标题组件** | **库缺口**：新增本地扩展 `SectionHeader(title, opts…)` + `SectionHeaderSubtitle`；4 处替换 |
| 细线分隔（9 处） | `hairline`：1px Box | `Divider` 有，但固定上下 16px 外边距 | **库缺口**：新增 `DividerMarginDIP(dip)`；hairline 改为 `Divider("", DividerMarginDIP(0))` |
| 趋势曲线图（交互：点按 / 拖动 / 划过 / ←→ Home End Esc Enter / 读屏朗读 / 峰值 / 选点条） | `view_trend.go` 自绘：`uichart` + `area.Draw(Painter)` + `OnKey/OnPointer` + 选点叠加层（约 290 行） | **没有图表组件**（antd-mobile v5.43 上游也没有） | **库缺口**：新增本地扩展 `LineChart(selected, points, opts…)`（452 行，11 个选项）；habit 只把业务桶映射成 `LineChartPoint` 并提供中文读屏文案（约 80 行），删除全部自绘 / 键鼠事件代码 |
| 月历（周一起始、每日最多 3 个主题名 + `+N`、选中日、月份切换、回到本月、富朗读名） | `view_calendar.go` 自建 42 格 `ButtonBase` + 自定义格子内容 + `monthCells` / `calendarCell`（约 230 行）；仅鼠标点按，无键盘方向键 | `Calendar` 有 6×7 月视图，但**周日开头、无自定义标签 / 自定义朗读名 / 隐藏头部 / 外置月份** | **库缺口**：为 `Calendar` 增加 7 个选项：`CalendarWeekStart`、`CalendarCellHeightDIP`、`CalendarRenderLabel`、`CalendarHideHeader`、`CalendarDayAriaLabel`、`CalendarMonth`、`CalendarOnMonthChange`；habit 直接使用 `Calendar`，只提供标记与朗读文案；同时获得 Calendar 原有的方向键 / Home / End 键盘导航 |
| 主题颜色色块单选 | `sheets.go` 自建 32px 圆形 `ButtonBase` + 选中环 / 对勾（约 40 行） | **没有 SwatchPicker / ColorPicker** | **库缺口**：新增本地扩展 `ColorSwatchPicker(selected, swatches, opts…)` + `ColorSwatch`；主题面板直接使用，同时保留选中环 / 对勾 / 读屏名 |
| 顶栏深浅切换 | `navBar` 内自建 ButtonBase（`亮/暗`） | `NavBarRight` 接受闭包，但按钮仍是自建 | 改为 `antmobile.Button("暗"/"亮", FillNone, SizeSmall, AriaLabel("切换深浅主题"))` |
| 其余：NavBar / TabBar / Tabs / Segmented / Popup / Dialog / ActionSheet / Input / Stepper / Switch / Selector / ProgressBar / NoticeBar / Empty / Toast | 已是 ant-mobile | — | 保持不变 |

计数对照（业务非测试文件）：ant-mobile 导出符号/选项使用从约 88 个增至 **143 个**（含新扩展、
选项与颜色/尺寸常量）。`antmobile.Button` 成为唯一按钮控件，`antmobile.Card` 成为唯一卡片容器，
`antmobile.Tag` 成为唯一标签，`antmobile.AvatarIcon` 成为唯一主题图标头像，
`antmobile.Calendar` / `antmobile.LineChart` 分别承担月历与趋势图。

## 3. ant-mobile 新增能力清单

### 3.1 现有控件的新选项（不改变默认行为）

- **Button**：`ButtonContent(func())` — 替代 label 文本子项的自定义内容（图标、图标+文字）；
  loading 仍优先显示加载圈 + loadingText。新增于 `button.go` / `control.go`。
- **Tag**：`TagAccent(fg, bg s.Color)` — 自定义强调色前景 / 淡底，覆盖语义配色；`TagRound` 仍生效。
- **Avatar**：`AvatarBackground(s.Color)` — 覆盖文字 / 图标头像底色（`AvatarText` / `AvatarIcon`）。
- **Card**：`CardBackground` / `CardRadiusDIP` / `CardBordered` / `CardFlush`；默认值保持上游
  antd-mobile 外观不变。
- **Divider**：`DividerMarginDIP(dip)` — 覆盖横 / 竖分隔线的主外边距，`0` 即无额外间距细线。
- **Calendar**（`calendar.go`，默认输出不变）：
  - `CalendarWeekStart(day time.Weekday)`：默认 Sunday；旋转星期行与网格偏移，并贯穿
    `CalendarPickerView` / `CalendarPicker`；
  - `CalendarCellHeightDIP`：月视图格子高度（默认 48，可设 64 容纳标签）；
  - `CalendarRenderLabel(func(day) ui.Element)`：类似 antd-mobile `renderLabel`，在日期数字下
    渲染自定义标签（全部 42 格；零值元素回退为空占位）；
  - `CalendarHideHeader(bool)`：隐藏内置四箭头 + 标题头部，保留星期行与网格；
  - `CalendarDayAriaLabel(func(day) string)`：自定义日期格朗读名；空串回退 ISO 日期；
  - `CalendarMonth(*ui.Signal[time.Time])`：绑定外部可见月份信号（归一为当月 1 日零点）；
    非 nil 时不再由 day 自动翻月；内置翻页 / 相邻月点击会回写；
  - `CalendarOnMonthChange(func(month))`：内置交互导致可见月份变化时回调（外部 Set 不触发）。
  新增 9 个测试函数覆盖默认保持、周一开头、42 格标签、隐藏头部、外置月份、回调、同日点击与
  picker 贯通。

### 3.2 本地扩展控件（inventory 84 项不变，单列在 `samples/mobile` 的 M-Extensions 分组）

| 扩展 | 文件 | 导出 API | 说明 |
| --- | --- | --- | --- |
| `LineChart` | `ant-mobile/linechart.go` | `LineChartPoint`、`LineChartOption`、`LineChart`；选项 `LineChartColor / HeightDIP / AriaLabel / Overview / DescribePoint / Description / XTicks / ShowPeak / Unit / ValueFormat` | 平滑面积折线图 + 峰值强调 + 数据点 + 选点竖线 / 圆环；点按 / 拖动 / 划过最近点；←→/Home/End/Enter/Space/Esc，带 Mods 守卫、键盘选点 Announce、RoleImage + 动态 Description。沿用 habit 原几何与视觉；默认描述为 ASCII 通用文本，业务文案经回调注入以支持本地化 |
| `Statistic` | `ant-mobile/statistic.go` | `Statistic(label, value, unit string, opts…)`；`StatisticBackground / Color / SecondaryColor` | 本地统计格（antd 桌面有 Statistic，antd-mobile 无）；默认 FillContent 底 / 圆角 12 / token 间距 |
| `SectionHeader` | `ant-mobile/sectionheader.go` | `SectionHeader(title string, opts…)`；`SectionHeaderSubtitle` | 章节标题 + 可选说明；标题 RoleHeading；token 间距 |
| `ColorSwatchPicker` | `ant-mobile/colorswatch.go` | `ColorSwatch{Color, Label}`、`ColorSwatchOption`、`ColorSwatchPicker(selected *ui.Signal[int], swatches, opts…)`；`ColorSwatchSizeDIP / GapDIP / OnChange` | 一排圆形色块单选；选中环 + 对勾；每块 Label 即朗读名；nil 信号 panic |

新增 27 个 ant-mobile 测试（LineChart 9、Calendar 扩展 9、小选项/扩展 9），包测试总数
**265**（原 238）。habit 测试保持 **40** 项；samples/mobile 全通过，Gallery 搜索/元数据/
官方页守卫通过（本地扩展页加入白名单：官方 77 + 本地 5 = 82）。

## 4. 示例与文档

- 新增 `samples/mobile/demos_extensions.go`（嵌入源码 + `// sample:` 标记），注册 `M-Extensions`
  分组：页面 `M-LineChart`、`M-Statistic`、`M-SectionHeader`、`M-ColorSwatchPicker`、
  `M-SurfaceExtras`（6 个片段：LineChart / Statistic / SectionHeader / ColorSwatchPicker /
  ButtonContent+TagAccent+AvatarBackground / Card 变体 + 紧凑 Divider）。
- `samples/mobile/coverage_test.go` 的 `TestOfficialComponentPages` 明确区分官方 77 页与本地
  扩展 5 页（本地扩展必须归 `CatOther`），总数 82；未放宽官方页面清单。
- 本轮文档：本文件 + `docs/design/16-mobile.md` 本地扩展登记（§12.18）+ habit README /
  `17` 的严格 ant-mobile 说明；`18` 保留上一轮审查证据并注明截图口径变化。

## 5. 测试与静态门禁（最终结果）

- `gofmt -l ant-mobile habit-mobile samples/mobile`：空。
- `go test ./ant-mobile -count=1`：**265** 项通过（新增 27）。
- `go test ./habit-mobile -count=1`：**40** 项通过（未改测试断言，重构后全部通过）。
- `go test ./samples/mobile -count=1`、`go test ./gallery-mobile -count=1`：通过（含新示例渲染、
  搜索、暗色页）。
- `go test ./... -count=1`、`go vet ./...`、`golangci-lint run`（0 issues）、
  `go run ./internal/check`、`go test ./gallery -run TestGalleryBaselines`：全部通过。
- `apidiff api/ant-mobile.txt ./ant-mobile`：仅 **Compatible changes**（新增导出 / 选项）；
  无删除 / 签名变更。inventory 仍 84。
- 截图回归（Tester）：`TestRenderHabitPages` 重新生成 22 张并目检亮 / 暗关键页；提交的 15 张
  Tester 截图已全部刷新为 ant-mobile 控件版。Android 实拍新增 8 张（见 §6），截图共 40 张。

### 5.1 截图目检中发现并修复的布局缺陷

首次生成截图发现 Hero 与趋势页统计块高度塌缩、数值溢出卡片：`Statistic` 沿用了旧 `statTile`
的 `Grow(1) / Shrink(1) / Basis(0)`，放进 `Grid` 的自动高度 cell 后纵向 basis=0 压扁了统计格。
移除 `Statistic` 的纵向 flex 伸缩（保留 `AlignSelf(Stretch)` 与 `Grid` 等分宽度）后，Hero 与趋势
页统计格完整显示；重新生成截图确认亮 / 暗均正常。该问题仅截图目检可见，自动化文本断言未捕获，
已作为「改控件必看截图」的实例记录。

## 6. Android 构建与冒烟

- **构建**：`mygo build -platform android/amd64 -debug -o .mygopreview/android-debug ./habit-mobile`
  （MyGo CLI 1.0.0-beta.14）→ 成功，APK `22:13:49`、**33,898,225 字节**（较上轮 +156,992 字节），
  同目录 AAB 8.7 MB。最终 `mygo.json` 已还原为无本地 mirror 的提交版本。
- **安装**：`adb install -r` 成功（`Success`）；启动 `pid 4428`；`dumpsys alarm` 保留 5 条已排闹钟。
- **模拟器重启排查**：首次用 `-no-snapshot-load` 冷启动时，host GPU 的 gfxstream 报
  `glTexImage2D / glReadPixels` 错误、`screencap` 全黑，但应用与 uiautomator 正常；软件 GPU
  (`-gpu swiftshader_indirect`) 启动后进程退出（与上一轮记录一致）；加载 quickboot snapshot
  启动即退出。最终用 **`-gpu host -no-window -no-snapshot`** 冷启动成功，截图恢复正常。
- **Android 实拍**（`habit-mobile/screenshots/`，新增 8 张）：`android-r6-today.png`（暗色今日页：
  ant-mobile Card Hero + Grid/Statistic + 标准按钮）、`android-r6-trend.png`（Tabs +
  Segmented + Grid/Statistic + LineChart）、`android-r6-trend-selected.png`（点按曲线选点后
  「12月17日 周四 / 清除选点」读数条）、`android-r6-calendar.png`（周一开头 Calendar +
  自定义主题标记 + 选中日主色实底）、`android-r6-calendar-day19.png`（点 19 日后明细切换）、
  `android-r6-themes.png`（新卡片 / 标签 / 权限卡）、`android-r6-checkin-sheet.png`（底部面板 +
  ant-mobile 按钮）、`android-r6-theme-sheet.png`（新建主题面板：ColorSwatchPicker 色块单选、
  头像实时预览、ButtonContent 关闭图标）。
- **Android UI 操作验证**（uiautomator + input tap）：今日页 UI 树含 Hero 统计三格（4 次 / 2/6 /
  17 天）与各主题「打卡：…」按钮；趋势页点按图表 (334,780) 选中周四并出现「12月17日 周四 /
  清除选点」；日历页点击 12月19日 格中心 → 明细切为「12月19日 周六 · 共 4 条打卡记录」并列出
  编辑/删除按钮；主题页显示 6 主题 / 5 提醒 / 精确闹钟已同步 5 条；打开阅读打卡面板（记录一次
  「阅读」/ 取消打卡 / 保存打卡 / 关闭打卡面板）后关闭；打开新建主题面板（头像预览、12 图标
  Selector、8 色 ColorSwatchPicker 选中「蓝色」带对勾、创建主题）后关闭。
- **清理**：本地 Gradle mirror HTTP 服务与模拟器 job 在收尾时停止；临时 `mygo.json` mirror
  字段已移除；`.mygopreview/` 不入库。

## 7. 边界与后续

- `LineChart` 只支持非负单序列（纵轴从 0 起）；`Count` 只控制是否画圆点；无 tooltip / 双指缩放 /
  多序列。足够当前趋势页；若未来需要多序列，可扩展 `LineChartPoint` 之外的 series API。
- `CalendarRenderLabel` / `CalendarCellHeightDIP` / `CalendarHideHeader` / `CalendarDayAriaLabel`
  只作用于 `Calendar` / `CalendarRange` 月视图；`CalendarPickerView` 列表视图未加 renderLabel，
  但继承 `CalendarWeekStart`。`CalendarMonth` / `OnMonthChange` 对 CalendarRange、Picker 的边界
  由现有测试覆盖，未来可按需推广。
- `ColorSwatchPicker` 为单行、不换行；超过一行宽度需调用方分组或后续加 wrap 选项。
- 本地扩展（LineChart / Statistic / SectionHeader / ColorSwatchPicker）不属于 antd-mobile v5.43
  上游 84 项清单；inventory 仍为 84，文档与示例明确标注「本地扩展」。
- habit 中允许保留的 MyGo 原语：布局（Column/Row/Box）、文本（Text）、状态绑定
  （Signal/Watch/Dynamic/Show）、根入口（View）与滚动（ScrollView）。ant-mobile 没有 Text /
  通用 Flex 包装控件；这些原语用于在 ant-mobile 控件正文内做排版与数据绑定，不再承担任何
  可复用控件或自绘视觉。如对「严格」的定义是连 Text / Row / Column 也不允许，则需在
  ant-mobile 再补 Typography/Flex 包装层，属于下一阶段范围。
- 截图口径：**40 张** = Tester 15（本轮已刷新）+ Android 历史 R4 9 + R5 8 + **R6 8**（当前界面）。
  R4/R5 实拍保留作上一轮审查与后台通知证据，最新界面以 R6 实拍与 Tester 图为准。
