# 17 · 小步打卡（habit-mobile）：用真实手机 App 验证 ant-mobile 控件

> 状态：Round 1 已交付；Round 2 增强（编辑记录 / 日期切换 / 下次提醒）；Round 3 新增自定义主题 · 2026-12-20
> 入口：`go run ./habit-mobile`（390×844 手机视口）
> 相关：[16-mobile.md](16-mobile.md)（控件实现与逐轮台账）、`habit-mobile/README.md`（使用说明）

## 1. 目标与需求映射

目标：用「一个真实可用的手机 App」验证 mobile 控件的能力，而不仅是控件清单和静态示例。
产品定为**习惯打卡 App「小步打卡」**：选主题 → 打卡 → 设提醒 → 看曲线 → 在日历回看。

| 用户需求 | 产品落点 | 主要控件 / 能力 |
| --- | --- | --- |
| 1. 内置多个主题，例如学习、减肥等 | 内置学习 / 减肥 / 跑步 / 阅读 / 喝水 / 冥想 6 个主题（图标、强调色、单位、每日目标、说明），另支持全局亮 / 暗两套视觉主题；可自建最多 12 个自定义主题（名称 / 说明 / 指标单位 / 每日目标 / 12 图标 / 8 颜色，实时预览，可级联删除） | `Icon`、`ProgressBar`、`NavBar`、`TabBar`、`Tabs`、`Selector`、`Input`、`Stepper` |
| 2. 为某个主题打卡，记录时间、数值等 | 每个主题「打卡」打开底部面板：日期（前一天 / 后一天 / 今天，可选日历所选日；不可未来）+ 时 / 分 Stepper + 数值 Stepper + 备注 Input；校验 > 0 且不晚于当前；默认沿用最近一次数值或目标；落盘；已保存记录可编辑 / 删除 | `Popup`（bottom）、`Stepper`、`Input`、`Toast` |
| 3. 设置某个主题的提醒（每天定点、每月等等） | 每个主题可管理多条提醒：每天 / 每周几 / 每月几号 + 时 / 分；支持增 / 改 / 删、Switch 启停、发送测试提醒；已开启行显示下一次时间；到点系统通知 + 应用内提示条 | `Segmented`、`Selector`、`Switch`、`Popup`、`NoticeBar`、`Dialog`、MyGo `Notification` |
| 4. 将打卡数据绘制成曲线图（天、月、年等） | 趋势页按主题切换：近 7 天每日 / 近 30 天每日 / 近 12 个月每月；平滑折线 + 面积 + 数据点 + 峰值线；累计 / 打卡 / 日均（月均）与峰值；无数据空态 | `Tabs`、`Segmented`、`Empty` + MyGo `ui/chart` headless 比例尺 + `ui.Painter` 自绘 |
| 5. 日历上显示打卡数据，如某天打了什么卡 | 周一起始的 6×7 月历；每格显示日期 + 最多两行主题名（最多前三个 + "+N"）；选中日显示时间 / 数值 / 备注明细；可编辑、删除、可「＋ 补记」（ActionSheet 选主题；未来日期不提供补记）；上下月与回到本月 | 自绘月历（`ButtonBase` 语义 + 主题色）、`ActionSheet`、`Dialog`、`Empty`、`Stepper` |

不做的事：账号 / 云同步 / 后台推送 / 用户自建主题；这些都不属于「验证 mobile 控件」的最小闭环，
留作后续可选增强。

## 2. 信息架构与交互

底部 4 个页签（`TabBar`，每项带标题朗读名与 selected 语义）：

1. **今日**（NavBar：小步打卡）
   - 主色 hero：按时段问候、日期、连续打卡天数（可含今天未打卡的进行中 streak）、三个摘要数字
     （今日打卡次数 / 完成主题数 / 连续打卡天数）。
   - 到点 / 测试提醒的 `NoticeBar`（可换行、可关闭、Warning 淡色）。
   - 6 个主题的今日进度卡：图标徽标、说明、今日合计 / 目标、百分比、进度条、达标 / 还差多少 / 连续天数、`打卡` 按钮。
   - 今日记录卡：按时间倒序列出主题、时间、备注、数值；空态用 `Empty`。
2. **日历**（NavBar：打卡日历）
   - 月份条：上月 / 下月图标按钮（朗读名「上个月 / 下个月」）、年月标题、本月打卡次数与主题数；
     非本月时出现「回到本月」。
   - 星期表头（一…日）+ 42 格月历（含前后月补齐）。每格是一个 ButtonBase，朗读名包含
     「几月几日 周几，已打卡：主题列表，共 N 条」或「…，无打卡」；视觉上最多两行主题名
     （前三个主题分两行，其余显示 `+N`）。
   - 所选日期明细卡：标题（今天带「· 今天」）、记录数、`＋ 补记` 按钮；每条记录含徽标、主题、
     时间、备注、数值与删除图标按钮。无记录用 `Empty` + 引导补记。
3. **趋势**（NavBar：趋势）
   - 说明标题；主题 `Tabs`（学习…冥想）；范围 `Segmented`（天 / 月 / 年，`SegmentedAriaLabel("统计范围")`）。
   - 图表卡：主题徽标 + 「主题 · 范围」+ 目标说明；三个统计格（累计 / 打卡 / 日均或月均）；
     曲线图（无数据换成 `Empty`）；口径说明 + 峰值（含日期）。
   - 「三种视角」说明卡。
4. **主题**（NavBar：主题与提醒）
   - 汇总标题（主题数、已开启提醒数）。
- 汇总下方一行「内置 6 个主题 · 自定义 N / 12 个」+ `＋ 新建主题`；每个主题（内置 + 自定义）一张管理卡：
  徽标、说明、今日合计 / 目标、连续天数、进度条（自定义主题带「自定义」胶囊，卡片底部有「删除主题」）；提醒区标题 + `＋ 添加提醒`；
     每条提醒：铃铛图标（暂停时 BellMute + Weak）、摘要（`每天 20:00` / `每周一 07:30` /
     `每月 1 日 08:00`）、状态文案、`Switch`（朗读名「提醒开关：摘要」）、`编辑`、删除图标按钮；
     无提醒有空文案；含 29–31 日月提醒时显示月末触发说明。
   - 数据与提醒卡：当前条数、持久化与提醒说明、`清空打卡` / `恢复演示数据`（均走确认 `Dialog`）。

三个底部面板（`Popup` bottom，带遮罩、圆角顶、下拉横条、SafeAreaBottom）：

- **打卡面板**：主题徽标 + 「记录一次『主题』」+ 关闭（朗读名「关闭打卡面板」）；打卡时间（日期文案 +
  「改为今天」+ 小时 / 分钟 Stepper）；本次数值（大号当前值 + 单位 + 目标提示 + Stepper +
  还差多少提示）；备注 Input（最多 60 字，可清空）；校验错误条；取消 / 保存打卡。
- **提醒面板**：添加 / 编辑标题 + 主题 + 关闭（「关闭提醒面板」）；重复方式 `Segmented`；
  每周时出现 4 列 `Selector`（周一…周日，两行）、每月时出现每月几号 Stepper + 月末说明；
  提醒时间（时 / 分 Stepper + 动态预览「将在『每周五 18:00』提醒你」）；启用 Switch；
  「发送测试提醒」；取消 / 保存提醒。
- 日历的 **补记主题选择**：`ActionSheet`（extra「补记打卡 · 12月18日 周五」），6 个主题动作
  （名称 + 目标 / 说明），`ActionSheetCloseOnAction(true)`；选择后关闭并打开打卡面板，日期固定为所选日。
- **新建主题面板**：头部主题徽标实时预览（按所选图标 / 颜色动态重建）+ 「新建主题」+ 说明「选个喜欢的图标和颜色，实时预览」+ 关闭（「关闭主题面板」）；
  主题名称 Input（≤8 字）、一句话说明 Input（≤24 字，可空）、指标单位 Input（≤4 字）与每日目标 Stepper 并排、
  `Selector` 12 个图标标签（4 列 × 3 行）、8 个颜色圆点（ButtonBase + `AccessSelected`，选中显示对勾与外环）、错误条、取消 / 创建主题。
- **确认 Dialog**：标题「请确认」，正文由信号动态给出（删除某条打卡 / 删除某条提醒 / 清空 / 恢复），
  按钮取消 / 确认；Esc 取消（沿用控件本轮已补齐的 Dialog 语义）。

视图结构：`View` 里 `Watch(dark)` → `Apply(Light/Dark)` + `themeRev++`；`DynamicOn(themeRev)` 重建
`root`；`root` = NavBar（`Dynamic` 随页签改标题）+ `ScrollView.TrackScroll`（内容 `Dynamic`
按 `tab` + 各页信号重建，数据变化只重建内容区、保留滚动位置）+ TabBar + Dialog / 三个底部面板 /
ActionSheet。编辑面板挂在 root 上，内容区重建不打断已打开的面板；面板内容随打开时读取的
`ciThemeID` / `remEditID` / 信号状态构建。切页签时 `ScrollTo(0,0)`，避免沿用上一页滚动位置。

## 3. 数据模型与持久化（`model.go`）

```go
type Theme struct { ID, Name, Desc, IconKey, ColorKey, Unit string; Target float64 }
type Checkin struct { ID, ThemeID string; At time.Time; Value float64; Note string }
type Reminder struct { ID, ThemeID, Kind string; Hour, Minute int; Weekday, Day int; Enabled bool }
type AppData struct { Version int; Dark bool; CustomThemes []Theme; Checkins []Checkin; Reminders []Reminder; LastFired map[string]string }
```

- 内置主题（ID / 名称 / 单位 / 目标 / 强调色 / 图标）：
  study 学习 60 分钟 · blue/edit；fitness 减肥 300 千卡 · orange/fire；running 跑步 5 公里 ·
  red/run；reading 阅读 20 页 · green/book；water 喝水 8 杯 · cyan/drop（应用内自绘水滴 SVG，
  因为 ant-mobile 图标集无水滴）；meditation 冥想 15 分钟 · violet/calm。
  `theme.go` 为每个强调色给出亮 / 暗两套值（应用层常量；控件包本身仍只用 Token）。
- 校验：未知主题 / 数值 ≤ 0 / NaN / Inf / > 9999 / 零值时间拒绝；备注 `TrimSpace`；
  提醒重复方式未知、时 / 分越界、周一…周日越界、每月日越界拒绝；非 weekly 清 weekday，
  非 monthly 清 day。
- 自定义主题：`CustomThemes` 存用户创建的主题（内置六个始终可用）；`Themes()` 返回内置 + 自定义，
  `Theme(id)` 统一查找；校验 `validateCustomTheme`：ID 非空且不重复（内置 ID 保留）、名称 trim 后
  1–8 字且不与任何主题同名、说明 ≤24 字（可空，留空时应用默认「每天进步一点点」）、单位 trim 后
  1–4 字、目标 1–9999、图标与颜色必须来自 `theme.go` 的 12 项 / 8 项可选表；最多 12 个自定义主题。
  `AddCheckin` / `UpdateCheckin` / `AddReminder` 等改为通过 `d.Theme` 校验，因此自定义主题完整支持
  打卡、提醒、连续天数、天 / 月 / 年曲线、日历格与通知。`DeleteTheme(id)` 只接受自定义主题，
  级联删除它的打卡、提醒与 `LastFired` 键（内置主题返回 false）。
- 日期语义：`At` 存 RFC3339；日期键按记录自身年月日比较；`TodaySum` / `CheckinsOn` 以传入
  日期的 Location 换算；连续天数在今日未打卡时从昨天起算（保留进行中的 streak）。
- 提醒到点：`reminderDue` 要求 `Enabled`、时 / 分匹配、规则匹配（daily 每天；weekly
  `weekdayIndex` 周一起；monthly `min(day, 当月天数)`，29–31 日自动落月末，闰年 2 月 29 日）。
  `DueReminders` 用 `LastFired[提醒ID] = 2006-01-02` 去重：同一天（或时钟回拨到更早日期）
  不重复触发；更新提醒清除该 ID 的 LastFired；删除提醒同时清理。
- 持久化：`SaveState` 同目录 `.tmp` + `Rename` 原子写（0600，目录 0755，缩进 JSON）；
  `LoadState` 缺失文件返回 `found=false`，损坏 JSON 返回错误，并过滤未知主题 / 坏规则 / 零值记录。
  `NewHabitApp`：文件不存在 → `DemoState(now)` 并写盘；解析失败 → 日志 + 回退演示数据并重写；
  正常加载 → 使用文件；空 path 表示仅内存（测试 / 截图）。
- 演示数据 `DemoState(now)` 确定性生成：今天 4 条（学习 45 / 喝水 4 / 跑步 5 / 阅读 20），
  最近 90 天按主题节奏生成，并在第 17 / 46 / 83 天留出「休息日」；更早至 320 天稀疏生成，
  保证「年」视图约 12 个月都有数据；6 条演示提醒覆盖每天（学习 20:00、喝水 9:00 / 15:00）、
  每周一 07:30（减肥）、每月 1 日 08:00（跑步）、每周日 21:00 暂停（阅读）。

## 4. 提醒运行时（`app.go` / `main.go`）

- `View` 在 `autoRem` 为 true 时 `armReminders`：`c.After(2s)` 后每 10 秒 `CheckReminders(now)`，
  `ui.OnCleanup` 取消定时器。测试与截图构造的 app 把 `autoRem` 置 false，直接调用
  `CheckReminders(now)` 验证，避免真实定时器让测试不稳定。
- `CheckReminders` → `DueReminders`；每条到点提醒：调用注入的 `notify(title, body)`
  （真实 main 用 `systemNotifier`：`mygo.NotificationsSupported()` 为真时
  `mygo.NewNotification(...).Show()`，失败仅记日志）；拼一条应用内 `notice`
  （「到点提醒：学习 每天 15:30。现在就去打卡吧！」）；`commit()` 落盘并重建内容区，
  今日 / 日历 / 趋势 / 主题页顶部出现可关闭 `NoticeBar`。
- 测试提醒（「发送测试提醒」）：使用当前编辑器里的规则（不必先保存）立即调用同一 `notify`，
  同时设置 `notice`（「测试提醒：…」）与 Toast；不写 `LastFired`。
- 应用启动时清除旧 `LastFired` 的保留策略：LastFired 只增日期比较（`last >= key` 跳过），
  跨天自动可再次触发；删除 / 更新规则时清理相应键。
- 已知边界：这是**应用运行期间**的提醒，不是操作系统后台调度。应用未运行时到点不会补发。
  日历 / 应用重启时会话有记录仍在，但错过的提醒不会补发。

## 5. 曲线图（`view_trend.go`）

不引入 `ant` 桌面包或第三方图表：直接用 MyGo `ui/chart` 的 headless 比例尺与路径工具，
在 `area.Draw` 里用 `ui.Painter` 绘制。

- 范围桶：`TrendDay` = 今天往前 7 天（周一…周日标签）；`TrendMonth` = 往前 30 天（`11/21`…标签）；
  `TrendYear` = 最近 12 个月（`1月`…，含跨年，如 2026-01 的窗口从 2025-02 起）。
- `BuildSeries`：按主题过滤 → 按日 / 月聚合成 `Value`（求和）+ `Count`；计算 `Total` /
  `Average = Total / 桶数` / `Max` + `MaxLabel` / `HasData`。月视图窗口外的记录（如 11/20）
  不计入月，但年视图计入 11 月——测试有专门断言。
- 图表：`y := chart.NewLinear(0, max(峰值,1)).Nice(4)` → `Left: y.Ticks(4)`；
  x 用自定义 `[]chart.Tick`（7 天全标、30 天取 0/5/10/15/20/25/29、12 月隔月 0/2/4/6/8/10），
  `At` 用两端 5.5% / 4.5% 内缩避免端点标签裁切；`chart.Plot` 左 / 下轴，标签 `NoWrap`、
  10px Weak 色（`NoWrap` 才能让零宽轴格正确出字，`SingleLine` 在轴布局里会消失——本次实际踩坑）。
- 自绘：横向网格线（每 y 刻度）→ 峰值淡竖线（accent α.18）→ `chart.Area(..., CurveMonotone)`
  accent α.13 淡填 → `chart.Line(..., CurveMonotone)` 2.5px → 有记录的桶画点（数据点外圈卡片底、
  内圈 accent；峰值更大）。高度 214。
- 读屏：`RoleImage` + Label「学习趋势图」+ 动态 Description（累计 / 打卡次数 / 日均或月均 /
  峰值与日期），测试精确断言。空数据显示 `Empty`，不渲染图表。
- 顶部：主题 `Tabs` + 范围 `Segmented`（均有 role / selected / 键盘）；`TabsOnChange` /
  `SegmentedOnChange` 触发内容重建；统计格用 `FillContent` 底，亮 / 暗均自适应。

## 6. 日历（`view_calendar.go`）

- `monthCells`：从当月 1 日所在周的周一（`weekdayIndex`）起生成 42 个 `time.Time`；
  前后月补齐日期用 `tok.Light` + 标签 55% 透明度，点击会自动切到该月。
- 每格 `ButtonBase`（Grow / Shrink / Basis(0) / MinWidth(0) / Height 64 / Overflow Clip），
  Label 为完整无障碍文案（含全部主题、条数或「无打卡」）；视觉：
  日期数字（选中 / 今天主色，其他月 Light）+ 两行标签列（每行高 12，最多前三个主题名；
  4 个及以上第二行带 `+N`）。等宽约束是本次修复重点：不设 `MinWidth(0)` + `Overflow Clip`
  时 NoWrap 文本会把格子撑开、把右侧列挤出页面；两行布局则解决了「日历上只看到第一个主题」的问题。
- 颜色语义：主题/选中用 `tok.Primary` 淡底 + 边框；今天用主色淡边框；主文案仍用文字名，
  不只靠颜色表达。
- 月份切换 `shiftMonth` 把所选日设为今天（本月）或该月 1 日；`goThisMonth` 同。
  本月统计遍历记录算次数与主题 set；空月显示「本月还没有打卡记录」。
- 「＋ 补记」→ `pickOpen` + `pickDate` 信号 → `ActionSheet`（`Dynamic` 跟随日期更新 extra）；
  选主题后 `OpenCheckin(theme, date)`；打卡面板显示「补记 · 日期」、默认 09:00，可「改为今天」。
- 删除单条：`askDeleteCheckin` 设置 `confirmBody` 与 `confirmAction` → 通用 `Dialog`；
  确认后 `DeleteCheckin` + `commit` + Toast；取消清空 action。
- 明细与日历格都用 `CheckinsOn(day)`（倒序）；明细行复用今日记录的徽标 / 数值样式。

## 7. 验证

### 7.1 自动化

- `go test ./habit-mobile -count=1`：**25 个测试通过**（模型 13 + UI 流程 12；截图测试未设环境变量时跳过）。
- 覆盖：见 `habit-mobile/README.md`「测试」与各测试函数：
  `TestBuiltinThemes`、`TestDemoStateSeeded`、`TestAddDeleteCheckin`、`TestTodayThemesAndStreaks`、
  `TestReminderDueRules`、`TestReminderCRUDAndFiring`、`TestReminderNotification`、
  `TestNextReminderTimes`、`TestBuildSeries`、`TestPersistenceRoundTrip`、`TestCustomThemeLifecycle`、
  `TestCustomThemeLimit`、`TestCustomThemePersistenceAndNormalization`；
  `TestHabitInitialView`、`TestHabitTodayCheckinFlow`、`TestHabitCalendarFlow`、`TestHabitTrendViews`、
  `TestHabitReminderFlow`、`TestHabitReminderFiringAndNotice`、`TestHabitThemeToggleAndPersistence`、
  `TestHabitDataManagement`、`TestHabitEditCheckinFromCalendarAndToday`、
  `TestHabitCheckinDateNavigationAndFutureGuard`、`TestHabitCustomThemeFlow`、
  `TestHabitCustomThemeValidationUI`。
- 真实 `ui.Tester` 交互包含：点击卡片按钮、Stepper 输入框键盘 Up/Down、备注 Type、Selector 点选、
  Segmented / Tabs 切换、Switch 点击、ActionSheet 选择、Dialog 确认 / 取消、NoticeBar 关闭、
  ScrollView 滚动、日期格点击、上 / 下月；落盘用临时目录读到 JSON。

### 7.2 截图与目检

- `HABIT_MOBILE_SHOTS` 设定后 `TestRenderHabitPages` 渲染：
  - 亮 / 暗各 4 页（今日 / 日历 / 趋势 / 主题）= 8 张；
  - 打卡面板、每天 / 每周 / 每月提醒面板、新建主题面板 = 5 张；
  - 到点提示条 = 1 张；
  - 360×740 小屏：今日 / 日历 / 每周提醒 / 打卡面板 / 新建主题 = 5 张。
  本轮实际输出 19 张，逐项目检；重点截图 12 张提交在 `habit-mobile/screenshots/`。
- 目检记录与修正：
  1. 初版日历格主题名被 Row 高度裁切 → 提升格高 / 标签行高为两行；随后发现 NoWrap 文本把
     格子撑宽溢出右边界 → 加 `MinWidth(0)` + `Overflow Clip`，并把展示策略改为两行最多三个主题 + `+N`。
  2. 图表底部 x 轴标签不显示（轴格用零宽布局，`SingleLine(true)` 测量为 0）→ 标签改用 `NoWrap(true)`。
  3. 提醒面板每周 Selector 7 列时显示「…」→ 改 4 列两行（周一…周日完整可读）。
  4. 每月 31 日时预览「将每月 31 日 16:0…」被 Stepper 行挤掉 → 预览另起一行，完整显示
     「将在『每月 31 日 16:00』提醒你」。
  5. 每周 / 每月切换后预览仍显示「每天」→ `editorReminder` 改读 `.Get()`（在动态文本里登记依赖），
     预览与 Selector 条件区都实时跟随。
  6. 连续打卡 92 天过于夸张 → 演示数据加入 3 个「休息日」，首屏显示 17 天。
  7. 补记 ActionSheet 的日期 extra 在 root 构建时被捕获为 year 1 → `pickDate` 改信号 + `Dynamic` 包裹。
  8. 记住 `navTitle` 必须用 `tab.Get()`（而不是 `Peek()`）才能让自动重建的 NavBar 跟随页签；
     初版截图日历页标题仍是「小步打卡」。
  9. 暗色下逐页检查：卡片 / 进度 / 图标 / 日历文字 / 图表网格 / 面板底色均随 Token；
     头像类彩色强调用应用层亮暗两套（绿 / 青 / 紫等）保证深色下可读。
  10. Round 2 截图复核：打卡面板「‹ 今天 · 12月20日 周日 ›」日期条与禁用的「后一天」、
      日历明细的编辑 / 删除图标、主题提醒行的「下次：今天 20:00 / 明天 07:30 /
      2027年1月1日 08:00」在 390×844 与 360×740 下均完整显示、不挤压换行。

### 7.3 门禁与构建

- `gofmt -l ant-mobile gallery-mobile samples ant gallery internal tools habit-mobile` 为空；
  `go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；`golangci-lint run` 0 issues。
- `go test ./... -count=1` 全绿（新增 habit-mobile 后全仓再跑）。
- `go build -o .mygopreview/habit-mobile.exe ./habit-mobile` 成功（约 20.9 MB）；
  `GOOS=js GOARCH=wasm go build ./habit-mobile` 成功（约 21.0 MB）——仅构建冒烟，未在浏览器做交互测试。
- 真实窗口启动冒烟：运行构建出的 `habit-mobile.exe` 5 秒进程保持存活，日志输出
  「小步打卡（habit-mobile）dev」，并在 `%AppData%\小步打卡\xiaobu-habits.json` 写出约 53 KB
  的演示状态文件；随后结束进程。窗口内逐操作由 `ui.Tester` 测试覆盖（未做真实鼠标逐步录屏）。
- 本轮仅新增应用代码 / 文档 / 截图，未改动 `ant-mobile` 导出 API（`apidiff` 仍只列出此前的
  兼容新增，无新增 / 无破坏性变更）。

## 8. 已知边界与下一轮候选

1. **提醒仅前台运行期间有效**：无系统级后台调度 / 通知权限引导 / 错过提醒补发；
   如后续要做真机后台提醒，需要各平台原生调度能力与权限流程（超出本轮 ant-mobile 验证范围）。
2. **真机 / 模拟器未跑**：本轮在 Windows 上用 `ui.Tester` 390×844 + 360×740 渲染与操作验证；
   Android / iOS 真机、WASM 交互未逐控件人工测试（需工具链 / 设备）。
3. **自定义主题边界**：创建后不可原地改名 / 改图标 / 改颜色（可删除后重建）；名称、说明、单位与目标
   是文本 / 数值输入，没有自定义公式；最多 12 个；无多主题叠加曲线、无导入导出。
4. **记录编辑不换主题、不可未来**：编辑时主题固定；时间不可晚于当前、日期不可选未来；
   如需给另一主题补记，在日历选中日期后走「＋ 补记」。
5. 后续可打磨：趋势图点按 / 键盘读数（MyGo chart selection 已提供 base）、打卡时长快捷预设、
   自定义主题排序 / 编辑、应用图标启动图与发布打包。

## 9. 关键文件

| 文件 | 职责 |
| --- | --- |
| `habit-mobile/main.go` | 应用入口：MyGo 窗口 390×844、用户数据路径、系统通知注入 |
| `habit-mobile/model.go` | 主题 / 记录 / 提醒、演示数据、校验、统计（连续天数 / 趋势桶）、持久化 |
| `habit-mobile/app.go` | HabitApp 状态与信号、View / root、页签 / NavBar、打卡与提醒动作、确认框、定时提醒 |
| `habit-mobile/view_today.go` | 今日页：hero、主题进度卡、今日记录 |
| `habit-mobile/view_calendar.go` | 日历页：月历、日期格、明细、补记 ActionSheet |
| `habit-mobile/view_trend.go` | 趋势页：主题 Tabs、范围 Segmented、统计格、曲线 |
| `habit-mobile/view_themes.go` | 主题页：提醒管理、数据管理 |
| `habit-mobile/sheets.go` | 打卡 / 提醒底部面板 |
| `habit-mobile/widgets.go` / `theme.go` | 应用卡片 / 按钮 / 徽标 / 胶囊与亮暗强调色、图标映射 |
| `habit-mobile/*_test.go` | 模型、UI 流程、截图渲染测试 |
| `habit-mobile/README.md` + `screenshots/` | 使用说明与验收截图 |

## 10. Round 2 增强（2026-12-20）

Round 1 交付后，把三条已登记的体验边界收掉，并验证更多控件交互：

### 10.1 编辑 / 删除已有打卡

- 模型新增 `UpdateCheckin(ci) (updated bool, err error)`：按 ID 原地替换，复用 `validateCheckin`
  （主题 / 数值 / 时间 / 备注校验），保留记录位置；找不到 ID 返回 `false/nil`；与 `AddCheckin`
  共用 `validateCheckin` 避免两套校验漂移。
- 状态新增 `ciEditID`：`OpenEditCheckin(ci)` 带出主题、日期、时 / 分、数值、备注；`OpenCheckin`
  与 `CloseCheckin` 清空。面板标题在编辑时变为「编辑『学习』打卡」，主按钮变为「保存修改」；
  保存成功 Toast「打卡已更新」并原位更新，不新增记录、不改变其它记录。
- 日历明细与今日记录行都增加编辑（朗读名「编辑打卡：主题 HH:MM」）与删除入口；删除复用
  确认 `Dialog`（正文含主题 / 数值）；今日页记录卡从 6px 间距、32px 徽标 + 信息 + 数值 +
  编辑 / 删除两个图标按钮，长备注单行裁切不挤掉数值。读屏/键盘完整。
- `TestHabitEditCheckinFromCalendarAndToday`：从日历编辑（改数值 45→75、时间 09:00→08:15、
  备注）→ 原 ID 保留、列表仍 2 条、另一条 water 不动 → 今日页再次编辑 75→80 → 删除 80 分钟
  记录 → 仅剩 water、今日计数为 1。

### 10.2 打卡面板日期导航 + 未来校验

- 打卡时间块改为 `‹ [日期文案] ›` 日期条（`Dynamic` 跟随 `ciDate` 信号）：前一天始终可点，
  后一天在今天时禁用（可访问 disabled），过去日期可回今天；`改为今天` 仍在非今天时显示。
  这样无需绕到日历也能补记昨天 / 前天，且不会误选未来。
- `SaveCheckin` 新增未来校验：`at.After(now)` → 「打卡时间不能晚于当前时间」并保持面板打开。
  日历未来日期：明细头部显示「未来日期」胶囊而不是「＋ 补记」，空态为「这一天还没有到来」；
  `askPickThemeForDate` 也拒绝未来日期（双保险）。过去 / 今天的日期格与补记行为不变。
- `TestHabitCheckinDateNavigationAndFutureGuard`：今天「后一天」disabled、前一天到 12/19
  （「补记 · 12月19日 周六」）、后一天回今天（重新 disabled）、补记昨天 30 保存后时间落在
  昨天且今日合计仍 0、把今天时间改为 23:59 被拦截且不写记录、取消保持 1 条；下个月到 2027-01、
  选中 1 月 2 日显示「未来日期 / 这一天还没有到来」且无补记按钮。

### 10.3 提醒下次时间

- 抽出 `reminderMatchesDate(r, date)` 供 `reminderDue` 与 `NextReminderAt` 共用：daily 任意日；
  weekly 周一起 weekday 匹配；monthly `min(day, 当月天数)`。`NextReminderAt(r, now)` 从今天起
  逐日找第一条 ≥ now 的触发时刻（不看 Enabled，暂停也可预览；无效规则返回零值）。
  `ReminderNextLabel` 输出「今天 20:00 / 明天 07:30 / 12月31日 08:00 / 2027年1月1日 08:00」。
- 主题页提醒行第二行由「已开启 · 到点提醒」换成「下次：今天 20:00」；暂停仍为「已暂停」。
  长跨年文案在 390×844 下完整显示（实测「下次：2027年1月1日 08:00」不挤掉开关 / 编辑 / 删除）。
- `TestNextReminderTimes` 覆盖 10 个相对时间用例 + 暂停预览 + 2 月末钳制（2/28 08:05 → 3/31；
  2/28 07:59 → 当天 08:00）+ 无效规则零值。`TestHabitReminderFlow` 补断言：每天 07:30 →
  「下次：明天 07:30」、每周五 18:00 → 「下次：12月25日 18:00」、每月 31 日 08:00 →
  「下次：12月31日 08:00」、改为每月 15 日 06:45 → 「下次：2027年1月15日 06:45」；暂停 / 恢复
  时提示随状态切换。到点提示条在第二轮触发后应更新为跑步 15:31（`noticeView` 改 `Dynamic`，
  修掉 `ui.Show` 只在首次显示时构建文案的问题；同时消除 `mygo vet` 的信号未跟随告警）。

### 10.4 回归

- `go test ./habit-mobile -count=1`：20 个测试全过（新增 3 个）；全仓 `go test ./... -count=1` 全绿。
- `gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .`（0 issue）、
  `golangci-lint run`（0 issues）通过；native / WASM 重新构建通过。
- `HABIT_MOBILE_SHOTS` 重新输出 17 张截图，重点 11 张刷新到 `habit-mobile/screenshots/`。

## 11. Round 3：自定义主题（2026-12-20）

把「内置多个主题」再往前推一步：除了六个内置主题，用户可以自己建主题（如练字、背单词、早睡），
让主题的数量、图标、颜色、指标单位和目标真正「自由发挥」，同时验证 `Selector`、`Input`、
`Stepper`、`Popup`、`Dialog` 与动态预览的组合交互。

### 11.1 模型

- `AppData.CustomThemes []Theme` 持久化自定义主题；`Themes()` = 内置 + 自定义；`Theme(id)` 统一查找。
  验证 / 统计 / 提醒 / 通知 / 序列全部改走 `d.Theme`，所以自定义主题与内置主题能力完全一致：
  `AddCheckin` / `UpdateCheckin` 可记录，`TodayThemes` / `TodaySummary` / `BuildSeries` 纳入统计，
  `AddReminder` / `DueReminders` / `ReminderNotification` 可设提醒并发系统 / 应用内通知，
  日历、趋势、ActionSheet 自动出现。
- `validateCustomTheme` 规则：ID 非空且唯一（内置 ID 保留）；名称 trim 后 1–8 字、全局不重名；
  说明 ≤24 字（留空默认「每天进步一点点」）；单位 1–4 字；目标 1–9999；图标 ∈ 12 项、颜色 ∈ 8 项；
  最多 12 个自定义主题。`AddCustomTheme` 做校验与 trim；`LoadState` 先规范化自定义主题，再过滤
  引用它们的坏记录 / 坏提醒（保存文件里夹带坏主题不会让界面脏）。`NewEmptyState` 现初始化
  `LastFired` 空表，便于测试与序列化。
- 主题删除：`DeleteTheme(id)` 仅限自定义主题，级联移除 `CustomThemes` 项、该主题全部打卡、
  提醒以及对应 `LastFired` 键；内置主题返回 false。`askDeleteTheme` 在确认框里说明将删除
  N 条记录 / M 条提醒；确认后若趋势当前正选中该主题，回退到第一个主题；若选的是其它主题则保持指向。
- 「恢复演示数据」会一并清空自定义主题（确认正文已更新为「打卡记录、自定义主题与提醒设置」）。

### 11.2 主题编辑器与界面

- 主题页标题下新增一行「内置 6 个主题 · 自定义 N / 12 个」+ `＋ 新建主题`；`themesPage` 遍历
  `Themes()`，自定义主题卡名称旁带「自定义」胶囊，卡片底部多一个「删除主题」危险文字按钮
  （确认框说明级联数量）；其余进度 / 提醒 / 添加提醒 / 开关逻辑完全复用。
- 新增第三个底部面板 `themeSheet`（`Popup` bottom）：头部 `themeBadge` 按 `thIcon` / `thColor`
  实时重建预览；字段：主题名称 Input（≤8）、说明 Input（≤24）、指标单位 Input（≤4）与每日目标
  Stepper 并排（1–9999）、图标 `Selector` 12 项（4 列 × 3 行：学习 / 热量 / 运动 / 阅读 / 喝水 /
  冥想 / 星星 / 心愿 / 目标 / 记录 / 礼物 / 音乐）、颜色圆点 8 个（蓝 / 橙 / 红 / 绿 / 青 / 紫 /
  金 / 粉，ButtonBase + Label「主题颜色：粉色」+ `AccessSelected`，选中显示白勾 + 深色外环）、
  错误条、取消 / 创建主题。错误条用动态 Text 跟随 `thErr`。
- 输入 aria 名与可见字段标签区分：`输入主题名称` / `输入主题说明` / `输入指标单位` /
  `自定义主题每日目标`——避免读屏与测试里可见标签（非聚焦文本）抢同名焦点；`Focus` 用唯一朗读名。
- `View` / root 增加 `themeSheet`；`OpenNewTheme` 重置全部表单与错误；`SaveNewTheme` 读取信号值，
  trim 后构造 `theme-N` ID 调 `AddCustomTheme`，成功落盘 + Toast「主题已创建」；失败留在面板
  显示错误（空名 / 重名 / 太长 / 目标越界等）。
- 修复 / 打磨：
  1. 图标 `Selector` 6 列时 12 项仍显示「…」→ 改 4 列 3 行，完整显示中文标签；面板在 844 与
     740 高度都能容纳（`sheet-theme.png` / `compact-theme.png` 目检）。
  2. 表单可见标签「主题名称」与 Input 的 aria 名相同导致 `Focus` 命中不可聚焦的标签文本 →
     aria 改为「输入主题名称 / 输入主题说明 / 输入指标单位 / 自定义主题每日目标」。
  3. 副标题在 360 宽下被单行裁切 → 缩短为「选个喜欢的图标和颜色，实时预览」。
  4. 自定义主题新增后趋势 Tabs 为 7 项，第 7 项在横向滚动末端；测试用 `Tester.Scroll` 横向滚到
     可见后再点击，验证真实用户可滑动页签到达。

### 11.3 测试

- `TestCustomThemeLifecycle`：创建 / trim / 查找 / 今日汇总 / 趋势 / 下次通知 / 14 种非法输入逐一
  拦截（空名、超长名 / 说明 / 单位、重名内置、重名自定义、空单位、目标 0 / 10000、坏图标 /
  坏颜色、空 ID、重复 ID、保留内置 ID）/ 内置不可删 / 级联删除仅清自定义、保留内置数据与 LastFired。
- `TestCustomThemeLimit`：12 个上限与第 13 个提示「最多创建 12 个自定义主题」。
- `TestCustomThemePersistenceAndNormalization`：自定义主题 + 记录 + 提醒往返；加载后可继续打卡；
  坏颜色 / 重复 ID 自定义主题被过滤，引用它的记录与提醒同步清理。
- `TestHabitCustomThemeFlow`（真实 Tester）：空名校验 → 输入名称 / 说明 / 单位 → 目标 Stepper
  键盘 Down×2 / Up×2 → 点「星星」→ 点「主题颜色：粉色」→ 创建 → 主题页显示「自定义」与计数 →
  为它添加每天 21:00 提醒并显示「下次：今天 21:00」→ 今日打卡默认 20 / 达标 → 日历日期格
  「已打卡：练字，共 1 条」→ 趋势横向滚到「练字」并出现描述「累计 20 页，打卡 1 次」→
  删除取消保留 → 确认后级联清空、计数归零、趋势回退到学习。
- `TestHabitCustomThemeValidationUI`：重名「学习」拦截 + 保留面板 → 取消 → 重新打开表单 /
  错误完全重置。

### 11.4 验证与边界

- `go test ./habit-mobile -count=1`：**25 个测试全过**（模型 13 + UI 12）；全仓 `go test ./... -count=1`
  全绿。`gofmt`、`go vet ./...`、`go run ./internal/check`、`mygo vet .`、`golangci-lint run`
  （0 issues）通过；native / WASM 重新构建通过。
- `HABIT_MOBILE_SHOTS` 输出 19 张截图（新增 `sheet-theme.png`、`compact-theme.png`）；重点 12 张
  刷新 / 新增到 `habit-mobile/screenshots/`；`themes.png` 确认新计数行与「＋ 新建主题」排版正常。
- 边界：自定义主题创建后不能编辑（删除重建）；没有自定义公式 / 多主题叠加 / 导入导出；上限 12 个；
  恢复演示数据会清掉自定义主题；提醒仍是前台运行期触发；真机 / 模拟器人工测试仍未执行。
