# 17 · 小步打卡（habit-mobile）：用真实手机 App 验证 ant-mobile 控件

> 状态：Round 1 已交付；Round 2 增强（编辑记录 / 日期切换 / 下次提醒）；Round 3 新增自定义主题；Round 4 四项增强 + Android 模拟器实机调试；Round 5 今日代码审查、缺陷修复与 Android 全功能复验（详见 [18-habit-mobile-review.md](18-habit-mobile-review.md)）；Round 6 严格使用 ant-mobile、自建控件清零与库缺口补齐（详见 [19-habit-strict-ant-mobile.md](19-habit-strict-ant-mobile.md)，含 Round 6.1 全量代码复核） · 2026-12-20；Round 7 审查修复（lastFired / DST / 同步 panic / Android 身份 / 日历键盘焦点，详见 18 号文档 §8 与 §15）· 2026-12-21
> 入口：`go run ./habit-mobile`（390×844 手机视口）
> 相关：[16-mobile.md](16-mobile.md)（控件实现与逐轮台账）、`habit-mobile/README.md`（使用说明）

> **阅读说明**：§1–§13 是 Round 1–5 的历史设计与实现记录，其中「自绘趋势图 / 自绘月历 /
> ButtonBase / 30 个测试 / 24 张截图」等均为当时口径；Round 6 已把这些自建控件清零，当前
> 实现、测试数与截图数量以 **§14**、**§15**、[19-habit-strict-ant-mobile.md](19-habit-strict-ant-mobile.md)
> 与 `habit-mobile/README.md` 为准（当前 Round 7：ant-mobile 376 项、habit 69 项 + reminderplugin 1 项测试，40 张截图）。

## 1. 目标与需求映射

目标：用「一个真实可用的手机 App」验证 mobile 控件的能力，而不仅是控件清单和静态示例。
产品定为**习惯打卡 App「小步打卡」**：选主题 → 打卡 → 设提醒 → 看曲线 → 在日历回看。

| 用户需求 | 产品落点 | 主要控件 / 能力 |
| --- | --- | --- |
| 1. 内置多个主题，例如学习、减肥等 | 内置学习 / 减肥 / 跑步 / 阅读 / 喝水 / 冥想 6 个主题（图标、强调色、单位、每日目标、说明），另支持全局亮 / 暗两套视觉主题；可自建最多 12 个自定义主题（名称 / 说明 / 指标单位 / 每日目标 / 12 图标 / 8 颜色，实时预览，可原地编辑、上移 / 下移排序、级联删除） | `Icon`、`ProgressBar`、`NavBar`、`TabBar`、`Tabs`、`Selector`、`Input`、`Stepper` |
| 2. 为某个主题打卡，记录时间、数值等 | 每个主题「打卡」打开底部面板：日期（前一天 / 后一天 / 今天，可选日历所选日；不可未来）+ 时 / 分 Stepper + 数值 Stepper + 备注 Input；校验 > 0 且不晚于当前；默认沿用最近一次数值或目标；落盘；已保存记录可编辑 / 删除 | `Popup`（bottom）、`Stepper`、`Input`、`Toast` |
| 3. 设置某个主题的提醒（每天定点、每月等等） | 每个主题可管理多条提醒：每天 / 每周几 / 每月几号 + 时 / 分；支持增 / 改 / 删、Switch 启停、发送测试提醒；已开启行显示下一次时间。手机端通过 `habitreminders` 原生插件实现**系统级后台提醒**（Android AlarmManager 精确闹钟 + Receiver + 开机恢复；iOS UNUserNotificationCenter 本地通知），并提供通知权限与 Android 精确闹钟权限引导；桌面 / 不支持时退回应用内定时器 + 提示条 | `Segmented`、`Selector`、`Switch`、`Popup`、`NoticeBar`、`Dialog`、MyGo `Notification`、`permissionflow`、原生插件 |
| 4. 将打卡数据绘制成曲线图（天、月、年等） | 趋势页按主题切换：近 7 天每日 / 近 30 天每日 / 近 12 个月每月；平滑折线 + 面积 + 数据点 + 峰值线；累计 / 打卡 / 日均（月均）与峰值；无数据空态；**点按 / 拖动 / 悬停选点** + 放大点 / 竖向指示线 / 读数条 / 清除；**键盘** ← → Home End Enter Space Esc 读数与读屏朗读。Round 6 起图表由 `ant-mobile.LineChart` 承担（历史自绘已移除） | `Tabs`、`Segmented`、`ant-mobile.LineChart`、`Statistic`、`SectionHeader`、`Empty`（Round 6.1 起 `seriesChart` 参数与刻度均由库处理） |
| 5. 日历上显示打卡数据，如某天打了什么卡 | 周一起始的 6×7 月历；每格显示日期 + 最多两行主题名（最多前三个 + "+N"）；选中日显示时间 / 数值 / 备注明细；可编辑、删除、可「＋ 补记」（ActionSheet 选主题；未来日期不提供补记）；上下月与回到本月。Round 6 起月历由 `ant-mobile.Calendar` 承担（历史自绘已移除） | `ant-mobile.Calendar`（`CalendarWeekStart` 周一起始、`CalendarMonth` 外置月份、`CalendarRenderLabel` 主题标记、`CalendarDayAriaLabel` 朗读名、`CalendarToday` 注入时钟）、`ActionSheet`、`Dialog`、`Empty`、`Stepper` |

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

- `go test ./habit-mobile -count=1`：**30 个测试通过**（模型 14 + UI 流程 16；截图测试未设环境变量时跳过）。
- 覆盖：见 `habit-mobile/README.md`「测试」与各测试函数：
  `TestBuiltinThemes`、`TestDemoStateSeeded`、`TestAddDeleteCheckin`、`TestTodayThemesAndStreaks`、
  `TestReminderDueRules`、`TestReminderCRUDAndFiring`、`TestReminderNotification`、
  `TestNextReminderTimes`、`TestBuildSeries`、`TestPersistenceRoundTrip`、`TestCustomThemeLifecycle`、
  `TestCustomThemeLimit`、`TestCustomThemePersistenceAndNormalization`、`TestCustomThemeEditAndSort`；
  `TestHabitInitialView`、`TestHabitTodayCheckinFlow`、`TestHabitCalendarFlow`、`TestHabitTrendViews`、
  `TestHabitReminderFlow`、`TestHabitReminderFiringAndNotice`、`TestHabitThemeToggleAndPersistence`、
  `TestHabitDataManagement`、`TestHabitEditCheckinFromCalendarAndToday`、
  `TestHabitCheckinDateNavigationAndFutureGuard`、`TestHabitCustomThemeFlow`、
  `TestHabitCustomThemeValidationUI`、`TestHabitCustomThemeEditAndSortUI`、`TestHabitTrendChartSelection`、
  `TestHabitSystemReminderUnsupportedView`、`TestHabitSystemReminderSyncAndPermissionFlow`。
- 真实 `ui.Tester` 交互包含：点击卡片按钮、Stepper 输入框键盘 Up/Down、备注 Type、Selector 点选、
  Segmented / Tabs 切换、Switch 点击、ActionSheet 选择、Dialog 确认 / 取消、NoticeBar 关闭、
  ScrollView 滚动、日期格点击、上 / 下月；落盘用临时目录读到 JSON。

### 7.2 截图与目检

- `HABIT_MOBILE_SHOTS` 设定后 `TestRenderHabitPages` 渲染：
  - 亮 / 暗各 4 页（今日 / 日历 / 趋势 / 主题）= 8 张；
  - 打卡面板、每天 / 每周 / 每月提醒面板、新建主题 / 编辑主题面板 = 6 张；
  - 到点提示条 = 1 张；
  - 360×740 小屏：今日 / 日历 / 每周提醒 / 打卡面板 / 新建主题 = 5 张。
  - 附加交互：自定义主题卡（编辑 / 上移 / 下移 / 删除）、曲线选中读数 = 2 张。
  Round 4 实际输出 22 张 Tester 截图，逐项目检；另提交 9 张 Android 模拟器实拍，共 24 张在
  `habit-mobile/screenshots/`（15 张 Tester + 9 张 Android）。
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
  11. Round 4 新增截图：系统后台提醒权限卡（桌面显示「仅应用内」；手机为权限 / 同步卡）、编辑主题
      面板（预填、保存修改）、自定义主题卡（编辑 / 上移 / 下移 / 删除，边界禁用）、曲线选中点与读数条；
      Android 实拍另见 §12.5。

### 7.3 门禁与构建

- `gofmt -l ant-mobile gallery-mobile samples ant gallery internal tools habit-mobile` 为空；
  `go vet ./...`、`go run ./internal/check`、`mygo vet .` 通过；`golangci-lint run` 0 issues。
- `go test ./... -count=1` 全绿（新增 habit-mobile 后全仓再跑）。
- `go build -o .mygopreview/habit-mobile.exe ./habit-mobile` 成功（约 20.1 MB）；
  `GOOS=js GOARCH=wasm go build ./habit-mobile` 成功（约 20.3 MB）——仅构建冒烟，未在浏览器做交互测试。
  Round 4 重新跑过：`gofmt` 空、`go vet ./...` / `internal/check` / `mygo vet .` 通过、`golangci-lint run`
  0 issues、`go test ./... -count=1` 全绿、`TestGalleryBaselines` 通过、`apidiff` 无 `Incompatible changes`
  （ant / internal 无输出，ant-mobile 仅列出此前的兼容新增）。
- 真实窗口启动冒烟：运行构建出的 `habit-mobile.exe` 5 秒进程保持存活，日志输出
  「小步打卡（habit-mobile）dev」，并在 `%AppData%\小步打卡\xiaobu-habits.json` 写出约 53 KB
  的演示状态文件；随后结束进程。窗口内逐操作由 `ui.Tester` 测试覆盖（未做真实鼠标逐步录屏）。
- 本轮仅新增应用代码 / 文档 / 截图，未改动 `ant-mobile` 导出 API（`apidiff` 仍只列出此前的
  兼容新增，无新增 / 无破坏性变更）。

## 8. 已知边界与下一轮候选

1. **提醒的平台边界**：桌面 / WASM 仍只在应用运行期间触发；手机端后台提醒依赖系统权限与调度：
   通知权限被拒时不会显示系统通知（仍有应用内提示与权限引导）；Android 未开精确闹钟时降级为
   非精确闹钟（可能延迟）；Android 14 模拟器重启后精确闹钟授权会被重置为默认，BootReceiver 以
   非精确模式重排并在权限卡提示，重新开启后自动恢复精确；Android 的「强行停止」会清掉闹钟，重新
   打开应用同步恢复；部分厂商省电策略可能进一步延迟；iOS 待发通知上限 64 条（插件限制 60 条），
   每月 29–31 日规则只预排未来 12 个月。
2. **平台验证范围**：Android 14 x86_64 模拟器已完成打包、安装、启动与关键交互验证；iOS 插件源码已写
   但未在 Xcode / iOS 设备编译验证；Android 真机 / 多厂商 ROM / WASM 浏览器未逐控件人工测试。
   自动化由 `ui.Tester` 390×844 + 360×740 覆盖 30 个测试。
3. **自定义主题**：可原地编辑、上移 / 下移排序，但只在自定义主题之间（内置顺序固定）；创建 / 编辑时
   名称、说明、单位与目标为文本 / 数值输入，没有自定义指标公式；最多 12 个；无多主题叠加曲线、
   无导入导出。
4. **记录编辑不换主题、不可未来**：编辑时主题固定；时间不可晚于当前、日期不可选未来；
   如需给另一主题补记，在日历选中日期后走「＋ 补记」。
5. 后续可打磨：iOS 真机 / Xcode 编译与 UNUserNotificationCenter 月度边界实测、Android 真机与
   OEM 后台策略、自定义主题拖拽排序 / 更多图标颜色、应用图标启动图与正式签名发布、打卡时长快捷预设。

## 9. 关键文件

| 文件 | 职责 |
| --- | --- |
| `habit-mobile/main.go` | 应用入口：MyGo 窗口 390×844、用户数据路径、系统通知注入 |
| `habit-mobile/model.go` | 主题 / 记录 / 提醒、演示数据、校验、统计（连续天数 / 趋势桶）、持久化 |
| `habit-mobile/app.go` | HabitApp 状态与信号、View / root、页签 / NavBar、打卡与提醒动作、确认框、定时提醒 |
| `habit-mobile/system_reminders.go` | 系统后台提醒状态：原生同步调度、异步权限探测 / 授权请求、权限卡 UI、Toast 去重 |
| `habit-mobile/reminderplugin/` | MyGo 手机插件 `habitreminders`：Go 包装 + Android AlarmManager / Receiver / BootReceiver（Kotlin）+ iOS UNUserNotificationCenter（Swift）+ `mygo-plugin.json` |
| `habit-mobile/mygo.json` | 手机应用配置：名称 / slug / identifier / Android 启动配色 |
| `habit-mobile/view_today.go` | 今日页：hero、主题进度卡、今日记录 |
| `habit-mobile/view_calendar.go` | 日历页：月历、日期格、明细、补记 ActionSheet |
| `habit-mobile/view_trend.go` | 趋势页：主题 Tabs、范围 Segmented、统计格、曲线 |
| `habit-mobile/view_themes.go` | 主题页：系统提醒权限卡、自定义主题（编辑 / 排序 / 删除）、提醒管理、数据管理 |
| `habit-mobile/sheets.go` | 打卡 / 提醒 / 新建·编辑主题底部面板 |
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

## 12. Round 4：四项增强 + Android 实机调试（2026-12-20）

这一轮把上一轮列出的候选全部落地：自定义主题编辑与排序、曲线点按 / 键盘读数、系统级后台提醒与
权限流程，并完成了 NDK 安装、Android 打包、模拟器安装启动与实机交互验证。

### 12.1 自定义主题编辑与排序

- 模型：`UpdateCustomTheme(id, Theme) error` 原地替换自定义主题（保留 ID / 位置 / 记录 / 提醒），
  trim 后走 `validateCustomTheme`；同名检查排除自身；内置主题返回「内置主题不可修改」，不存在返回
  「主题不存在」，失败不改数据。`MoveCustomTheme(id, delta) bool` 只在 `CustomThemes` 内交换相邻项
  （delta -1 上移 / +1 下移）；边界、内置主题、非法 delta 返回 false。顺序即 JSON 数组顺序，所有页面
  （今日 / 日历 / 趋势 Tabs / ActionSheet / 提醒）通过 `Themes()` 自动跟随，持久化自然保留。
- 编辑器状态：新增 `thEditing *ui.Signal[bool]`。`OpenNewTheme` 清空并设 false；`OpenEditTheme(th)`
  按 `themeIconChoices` / `themeColorChoices` 反查索引并预填名称 / 说明 / 单位 / 目标 / 图标 / 颜色；
  面板标题、副标题、主按钮（创建主题 / 保存修改）、取消 aria（取消新建主题 / 取消编辑主题）用
  `ui.Dynamic` 跟随信号——**不能在外层用普通字段算标题**，否则 Popup 内容在 root 构建期就固化了
  「新建主题」（本轮实际踩到：编辑时按钮仍叫「创建主题」）。
- 卡片底部：编辑主题 / 上移 / 下移 / 删除主题。新增 `textButtonDisabled`（禁用不触发点击、变浅、
  `DimDisabled(false)`）；第一张自定义卡「上移」禁用、最后一张「下移」禁用。`OpenEditTheme` 只接受
  自定义主题；`SaveNewTheme` 按 `thEditID` 分支调用 Add / Update，Toast「主题已创建 / 主题已更新」。
- 测试：`TestCustomThemeEditAndSort`（改名称 / 说明 / 图标 / 颜色 / 单位 / 目标、保留 ID 与关联记录与
  提醒、重名 / 内置同名校验、缺单位 / 超长说明等失败不改数据、内置 / 不存在拒绝、上下移动与边界 /
  非法 delta / 内置不参与、Themes() 顺序、持久化往返）；`TestHabitCustomThemeEditAndSortUI`
  （预填、重名拦截并保留面板、重新输入、目标 Stepper、图标 / 颜色重选、保存后 Toast / 数据 / 提醒不变、
  下移 / 上移、边界按钮 `Disabled`、`Themes()` 顺序、再次打开新建回到初始态）。

### 12.2 曲线点按 / 键盘读数

- 状态：`chartSel *ui.Signal[int]`（-1 未选）；切换主题 Tabs 或天 / 月 / 年 Segmented 时重置为 -1。
- `seriesChart` 在 `uichart.Plot` 的内层 plot area 上直接交互（坐标与绘制坐标系一致）：
  - `OnPointer`：主按钮 Press / Move 时用 `uichart.Nearest(fracs, ev.X / area.Bounds().W)` 选最近的桶；
    离开区域**保留**选择（点按后读数不会立刻消失）；手指 / 鼠标划过可连续读数。
  - `Focusable().OnKey`：无修饰键时 ← → 逐点（未选时←到末点、→到首点），Home / End 到首尾，
    Enter / Space 在未选时从第 0 点开始，Esc 清除；每次移动调用 `c.Announce(pointDesc(i))`。
  - `RoleImage` + `.Label("学习趋势图")`，`Description(func() string)` 未选时仍是原概览（既有测试不变），
    选中后追加「当前选中：12月17日 周四：90 分钟，打卡 1 次。」。桶名优先 `FullLabel`、空则 `Label`。
- 绘制：`area.Draw` 保持静态网格 / 面积 / 折线 / 原数据点；`ui.Dynamic` 运行时叠加竖向指示线
  （`Left(Percent(100*xAt(i)))`）与 16px 外环点（`Background(tok.Background)` + `BorderColor(accent)`）。
  下方 `selectedPointView` 用 `ui.Dynamic` 切换：未选显示提示条；选中显示 `pill(日期)` +
  「数值 单位 · 打卡 N 次」或「无打卡记录」+「清除」按钮（`aria=清除选点`）。
- 注意：级联的 `Children(func(){...})` 里不要调用 `.Get()`（`mygo vet` 会报「view body 只运行一次」）；
  在 `ui.Dynamic` 回调顶部把信号读入局部变量后再传给 children（权限卡同样处理）。
- 测试：`TestHabitTrendChartSelection` 用 `AccessByRole(RoleImage)` 的 Bounds 计算坐标点按无记录桶 /
  有记录桶，断言选点、读数条、读屏描述、清除；`Focus("学习趋势图")` 后 Home / → / End / ← / Esc /
  Enter；切换月范围 / 主题重置；清除按钮。Android 实拍另见 §12.5。

### 12.3 系统级后台提醒与权限流程

**原生插件 `habit-mobile/reminderplugin/`（MyGo 手机插件，id `habitreminders`）**

- `mygo-plugin.json`：Android `permissions: [SCHEDULE_EXACT_ALARM, RECEIVE_BOOT_COMPLETED]`，
  `application` 注册 `dev.mygo.HabitReminderReceiver`（exported=false，显式广播）与
  `dev.mygo.HabitReminderBootReceiver`（exported=true，BOOT_COMPLETED + MY_PACKAGE_REPLACED
  intent-filter）；iOS 注册 `HabitReminderPlugin.swift`。
- Go 包装：`Rule{ID,Title,Body,Kind,Hour,Minute,Weekday,Day,Enabled}`、`Available()`、
  `Sync/SyncContext(rules)`、`ExactAlarmAllowed(ctx)`、`OpenExactAlarmSettings(ctx)`、
  `NeedsExactAlarmPermission()`（`//go:build android` 为 true，其余 false）；桌面 / WASM 上
  `Available=false`，`Sync` 为 no-op，`ExactAlarmAllowed=true`。
- **Android Kotlin**：`HabitReminderPlugin.call` 支持 `sync` / `exactAllowed` / `openExactSettings`；
  `HabitReminders.sync` 先取消旧 ID 的 PendingIntent，再存 `SharedPreferences("habit_reminders_rules")`
  并为每条已开启规则调用 `scheduleNext`。`setExactAndAllowWhileIdle`（`canScheduleExactAlarms` 为假或
  抛 SecurityException 时退化为 `setAndAllowWhileIdle`）；`nextTrigger` 与 Go `NextReminderAt` 同规则
  （daily / weekly（Java 周日=1→应用周一=0）/ monthly `min(day, 当月天数)`，严格晚于 now，最多找 400 天）。
  `HabitReminderReceiver` 到点用 `NotificationManager` 发通知（channel `habit_reminders` 高重要性、
  BigText、点击打开 `MyGoActivity`），随后 `scheduleNext` 排下一天 / 下一月；通知权限未开时跳过。
  `HabitReminderBootReceiver` 开机 / 应用更新后 `rescheduleAll`。`openExactSettings` 跳
  `ACTION_REQUEST_SCHEDULE_EXACT_ALARM?package=…`。
- **iOS Swift**：`sync` 先 `getPendingNotificationRequests` 过滤 `habit.reminder.` 前缀并移除，再为
  64 条上限内最多 60 条创建 `UNNotificationRequest`：daily / weekly / monthly（1–28）用重复
  `UNCalendarNotificationTrigger`（weekday 映射 `((w+1)%7)+1`），monthly 29–31 用未来 12 个月
  钳制后的显式年月日（月内不存在则月末）；`exactAllowed=true`、`openExactSettings` 空操作。
  **未在 Xcode / 真机编译验证**。

**Go 侧状态与权限流（`system_reminders.go`）**

- `HabitApp.sys *systemReminderState`：可注入的函数字段 `permCheck / permRequest / permOpen /
  exactAllowedFn / exactOpenFn / syncFn` + 信号 `notifPerm`（granted / notdetermined / denied /
  unknown / pending / unsupported）、`exactPerm`（allowed / denied / unknown）、`busy`、`note`。
  默认由 `habitreminder.Available()` 决定：手机接真实 `permissionflow` + 插件；桌面显示「仅应用内」。
- **不在主线程同步调用任何插件方法**：permissionflow 的 `Check` / `Request` / `OpenSettings` 与
  插件 `Call` 最终都经 `mygo.Native`，Kotlin 插件在 UI 线程执行；在 UI 事件 / 定时器回调里同步
  `Call` 会死锁（本轮模拟器实测：旧 APK 在首次 tick 调用 `permCheck` 后界面冻结、输入无响应）。
  因此：`syncFn` 在 goroutine；`permRequest` 在 goroutine；`permCheck + exactAllowedFn` 由
  `systemStartProbe` goroutine 每轮最多一个探测在途；打开系统设置也放 goroutine；仅普通字段在锁内
  回传，信号只由主线程 tick / 事件回调写。
- **启动写入信号**：`bootSystemReminders` 在 View body 只设 `booted=true`；真正启动同步放到首次
  `systemTimerTick`（定时器里，写信号合法）。否则 MyGo 运行时报
  `writes a signal while a component's body…`（本轮首版 APK 实测日志）。
- `systemTimerTick` 每 1–2 秒：消费授权结果（pending → granted/denied）、探测结果、打开设置结果、
  同步结果；更新 `notifPerm / exactPerm / busy / note` 并仅在变化时 `bumpData()`。精确闹钟由
  denied→allowed 时自动 `systemScheduleSync()` 把非精确换成精确。`retrySystemSync` 清错误重试。
- **note 去重**：`syncNoteKey` 记录已显示的同步结果签名（`ok:N` / `err:…`），只在结果变化或新一轮同步
  开始时显示；否则每轮 tick 会把「等待授权…」「已打开系统设置…」覆盖成「已同步…」（本轮实测后
  修复）。打开设置提示显示时把当前同步签名记为已读。
- 同步时机：启动首次 tick、保存 / 启停 / 删除提醒、删除自定义主题（级联提醒）、恢复演示数据；
  `booted` 仅一次。`systemRules()` 只取 Enabled 且主题存在的规则；标题 / 正文用 `ReminderNotification`。
- 前台去重：`CheckReminders` 在 `sys.supported` 时只更新应用内提示条，不再调用 `notify`；系统后台
  通知照常由系统发。桌面 / 不支持时保持原行为。`TestReminder` 仍立即发送测试通知。
- **权限卡**（主题页顶部、`systemPermissionCard`）：
  - 标题「系统后台提醒」+ 右侧「系统调度 / 仅应用内」胶囊 + 说明。
  - 通知权限行：未授权 →「允许通知」（`requestNotifPermission`）；等待授权 →「等待授权…」；
    已允许 → 绿胶囊；已拒绝 →「已拒绝」+「打开设置」（`openNotifSettings`）。
  - 精确闹钟行（`exactNeeded`）：未开启 →「去开启」；已允许 → 绿胶囊。
  - 状态行（`note` 动态）+「重新检查」（`systemTimerTick`）+「重试同步」。
  - 通知权限行 / 精确闹钟行用 `ui.Dynamic` 读信号（先读到局部变量），`mygo vet` 通过。
- 测试：`TestHabitSystemReminderUnsupportedView`（桌面卡片文案 / 无手机按钮）；
  `TestHabitSystemReminderSyncAndPermissionFlow` 用 `fakeSystemHooks`（可阻塞的 fake 授权、同步失败、
  精确权限开关）验证规则同步、未授权 / 等待授权 / 已允许、精确闹钟打开设置并返回后自动重新同步、
  暂停 / 恢复同步空 / 非空规则、已拒绝 → 打开设置 → 返回自动刷新、同步失败与重试、到点不重复本地
  通知而只更新提示条。30 个测试全绿；`mygo vet` 0 issue。

### 12.4 NDK / SDK / 模拟器安装与打包

- **NDK**：从 `dl.google.com` 下载 `android-ndk-r27c-windows.zip`（781,511,249 字节）→
  `D:\Install\Android_NDK\android-ndk-r27c`（Pkg.Revision 27.2.12479018）；下载包保留在
  `D:\Install\Android_Tools\`。设置用户环境 `ANDROID_HOME` / `ANDROID_SDK_ROOT`
  （`D:\Install\Andorid_SDK`，目录名原样）与 `ANDROID_NDK_HOME`。
- **SDK**：已有 `platforms;android-34/35`、`build-tools;35.0.0`、`platform-tools 35.0.1`、JDK 21；
  用下载的 `cmdline-tools 12.0`（`D:\Install\Andorid_SDK\cmdline-tools\latest`）装
  `platforms;android-36` 与 `build-tools;36.0.0`（MyGo Gradle 模板 compileSdk 36）；把
  `D:\Android\android-sdk\system-images` 链接进 SDK；`avdmanager` 创建 `habit_api34`
  （Pixel 6 / Android 14 / google_apis_playstore / x86_64）。
- **Gradle**：模板要 Gradle 9.1.0（AGP 8.13.2 / Kotlin 2.2.21）。本机直连 `services.gradle.org`
  超时；curl 从腾讯镜像下载到 `D:\Install\Android_Tools\gradle-9.1.0-bin.zip`（134,528,013 字节，
  PK 头校验）后，用临时本地 HTTP 服务 `http://127.0.0.1:8765` 作为 `android.gradle.mirror` 供
  wrapper 拉取（Java wrapper 直连镜像收到反爬 HTML，zip 987 字节 →「no valid zip file」）。
  **该临时 mirror 仅用于本机构建，不提交**；依赖仍由 Gradle 从 Google / Maven 成功下载。
- **模拟器**：SDK 自带 34.2.16 在软件 GPU（swiftshader_indirect / angle_indirect / guest）下渲染
  本应用时 qemu `0xc0000005` 崩溃，且软件 GPU 下 SVG 图标不显示；改用下载的 **Emulator 37.4.4**
  （`D:\Install\Android_Tools\emulator-37\emulator\emulator.exe`，zip 452,412,185 字节）+
  `-gpu host`，图标正常且稳定运行超过 30 分钟。启动参数：`-avd habit_api34 -no-snapshot-load
  -no-boot-anim -gpu host -no-window -no-audio -no-metrics -memory 2048`；
  `wm size 624x1350`、`wm density 240`（=390×844dp 验证视口；`input tap` 用该视口坐标，控件精确
  位置可用 `uiautomator dump` 的 bounds 确认，截图目测易差 ~30px）。
- **构建**：`go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 build -platform android/amd64
  -debug -o .mygopreview/android-debug ./habit-mobile`（`-o` 相对应用目录）。产出
  `habit-mobile/.mygopreview/android-debug/android/xiaobu-habit-1.0.0.apk`（Round 4 时约 32.2 MB
  debug 签名；Round 6.1 最终 23:32:52 / 33,901,073 字节见 §14，
  x86_64）+ `.aab` 8.7 MB；`aapt2 dump badging`：包名 `com.lishuangquan.xiaobuhabit`、version 1.0.0、
  minSdk 26、targetSdk/compileSdk 36；`aapt2 dump xmltree` 确认 POST_NOTIFICATIONS /
  SCHEDULE_EXACT_ALARM / RECEIVE_BOOT_COMPLETED 与两个 Receiver 及 BOOT_COMPLETED、
  MY_PACKAGE_REPLACED filter 已合并。
- 首次全量 Gradle 构建约 11m42s（下载依赖），之后增量约 30–60 秒。

### 12.5 模拟器实机验证证据

设备：Android 14（API 34）x86_64 AVD `habit_api34`，Emulator 37.4.4，`-gpu host`，
624×1350 @240dpi（390×844dp）。9 张实拍提交在 `habit-mobile/screenshots/android-*.png`。

1. **启动 / 今日 / 日历 / 趋势 / 主题**：各页正常渲染并响应触摸；日历 2026 年 12 月显示 73 次打卡 /
   7 个主题，12 月 20 日明细 8 条（含自定义 Yoga 12 min）；趋势曲线带可见点、峰值线、读数提示。
2. **通知权限**：初始卡片「未授权」→ 点「允许通知」→ 系统授权对话框
   「Allow 小步打卡 to send you notifications?」（`GrantPermissionsActivity`，实拍
   `android-permission-dialog.png`；后台卡片处于「等待授权…」）。另一条实测路径：已拒绝时点
   「打开设置」→ App info → Notifications → 打开开关 → 返回 → 卡片自动变「已允许」，状态栏
   通知图标出现，提示「已打开系统通知设置；开启后返回应用会自动刷新」。
3. **精确闹钟权限**：未开启时点「去开启」→ 系统 **Alarms & reminders**（小步打卡）→ 打开开关 →
   返回后卡片变「已允许」，`appops get … SCHEDULE_EXACT_ALARM → allow`，自动重新同步
   「已同步 5 条系统提醒」（实拍 `android-permissions-granted.png`）。
4. **精确闹钟调度**：`dumpsys alarm` 中 6 条已开启提醒对应 `RTC_WAKEUP … com.lishuangquan.xiaobuhabit`，
   tag `*walarm*:dev.mygo.habitreminders.FIRE`，`window=0 exactAllowReason=permission flags=0x5`；
   学习 20:00、减肥 07:30、喝水 09:00 / 15:00、跑步每月 1 日 08:00、Yoga 21:30 等时间正确。
5. **后台到点（应用进程不在）**：模拟器把学习提醒编辑为 18:15（Stepper 点击；预览「将在『每天 18:15』
   提醒你」）→ 保存后闹钟立即重排为 `2026-12-20 18:15:00.000 window=0 exactAllowReason=permission`。
   按 Home → `am kill com.lishuangquan.xiaobuhabit` → `pidof` 为空、前台 Launcher，闹钟仍在。
   18:15 系统通知栏出现「小步打卡 · 学习」/「到点啦！今天的「学习」目标 60 分钟，去打个卡吧。」
   （`dumpsys notification`: pkg=com.lishuangquan.xiaobuhabit，channel=habit_reminders，importance=4，
   title/text 如上），下一闹钟已重排为 `2026-12-21 18:15:00.000 window=0 …`；重新打开应用，学习提醒
   显示「每天 18:15 / 下次：明天 18:15」。实拍 `android-bg-notification.png`。
6. **重启恢复**：`adb reboot` 后 `HabitReminderBootReceiver` 收到 BOOT_COMPLETED，按
   SharedPreferences 重新排入 6 条闹钟（`dumpsys alarm` 可见 21:30、次日 07:30、09:00、15:00、
   18:15、下月 1 日 08:00）。Android 14 本模拟器重启后把 SCHEDULE_EXACT_ALARM appop 重置为默认，
   因此这些重排闹钟是退化的非精确（`window=+1h flags=0x20`），权限卡点「去开启」后会自动恢复精确；
   通知权限仍为 granted。重启后模拟器显示合成花屏，实拍图均取自重启前，恢复仅以 `dumpsys alarm` 验证。
7. **曲线点按 / 键盘读数**：点按周四峰值 → 环点 + 蓝色竖线 + 读数条「12月17日 周四 · 90 分钟 ·
   打卡 1 次」+「清除」；随后 `input keyevent 22/21`（DPAD 左右）→ 读数切到「12月16日 周三 ·
   30 分钟 · 打卡 1 次」/ 回到周四，确认 Android 键盘方向键也能驱动选点。实拍
   `android-trend-selected.png`。
8. **自定义主题编辑 / 排序**：创建与文本输入由 Tester 覆盖；模拟器上先将 Yoga / Read2 两个自定义主题
   写进已落盘的状态文件（`files/小步打卡/xiaobu-habits.json`，经 `run-as`）再冷启，主题页显示
   8 个主题 / 自定义 2 / 12，卡片有自定义胶囊、进度、提醒与「编辑主题 / 上移 / 下移 / 删除主题」，
   首卡上移 / 末卡下移为禁用灰色。打开编辑：预填 Yoga / Daily yoga / min / 15 / 心愿 / 粉色 → 改青色、
   目标 +1（16）→ 保存修改 → Toast「主题已更新」，卡片变青色 12 / 16 min，21:30 提醒与 12 分钟记录
   保留；再点「下移」→ Toast「已下移主题」，Read2 变第一、Yoga 第二，上移 / 下移禁用态互换。
   实拍 `android-custom-themes.png`、`android-theme-edit.png`、`android-custom-sorted.png`。
9. **报表**：实拍 `android-today.png`、`android-calendar.png` 等见 `habit-mobile/screenshots/`。

### 12.6 验证与边界

- `go test ./habit-mobile -count=1`：**30 个测试全过**（模型 14 + UI 16）；全仓 `go test ./... -count=1`
  全绿；`gofmt` / `go vet ./...` / `go run ./internal/check` / `mygo vet .` / `golangci-lint run`
  （0 issues）通过；native / WASM 重新构建通过。
- Tester 渲染 22 张 + Android 实拍 9 张，共 24 张提交（15 Tester + 9 Android）。
- 未验证 / 边界：iOS Swift 未在 Xcode / 真机编译；Android 真机与多厂商 ROM、WASM 浏览器逐控件人工
  测试未做；Android 14 重启后精确闹钟授权重置（自动降级非精确 + 权限卡可恢复）；强行停止会清闹钟
  （重开应用恢复）；部分厂商省电策略可能延迟；iOS 待发上限 60 条、月度 29–31 仅排未来 12 个月；
  模拟器软件 GPU 下 SVG 图标不显示 / qemu 崩溃，属 emulator 问题，`-gpu host` 后正常。

## 13. Round 5：代码审查、修复与 Android 全功能复验（2026-12-20）

> 完整审查报告、逐条修复 / backlog、Android 验证矩阵见 [18-habit-mobile-review.md](18-habit-mobile-review.md)。

- 范围：今日全部改动 `57f2cff..ac9b72e`（habit 4 个提交 + ant-mobile / gallery-mobile / samples
  10 个提交）；三路独立只读审查 + root 修复 + 回归测试 + 模拟器复验。
- 修复摘要：ID 序号重启回退（`maxIDSeq` / 扫描已有 ID）；同步在途丢更新（`syncDirty` + 最新规则
  补跑）；精确闹钟允许→拒绝不重排；编辑自定义主题不刷新系统通知；排序 / 删除 / 恢复 / 清空后
  `trendTheme` / `chartSel` 漂移；补记主题列表缺 `dataRev` 依赖；授权请求失败卡 `pending`；
  探测 / 请求 / 打开设置无超时兜底；全页签每 2s 探测原生权限；跨午夜不刷新；Kotlin `loadRules`
  校验 / 到点异常仍续排 / TIME_SET + TIMEZONE_CHANGED / BootReceiver `exported=false`；
  ant-mobile Popup 真正 `.Modal()` 焦点陷阱、Stepper 修饰键守卫、CalendarPickerView 远期 minDate。
- 新回归：`habit-mobile/regression_test.go` 9 项 + ant-mobile 3 项；habit 现为 **40 项**（常规 39 +
  截图测试 1），ant-mobile 238 项，全部通过。Android 修复后 APK（最终 20:56:20，33,741,233 字节）
  重跑：通知授权真实弹窗 / 精确闹钟权限 / 后台到点通知 / 重启与覆盖安装恢复 / 精确撤销与重授 /
  自定义主题创建-编辑-排序-删除 / 提醒编辑-新增月末-测试通知-暂停恢复-删除 / 趋势点按与键盘 /
  日历补记与月切换 / 清空与恢复演示 / 暗色持久化。
- 仍未修复的 backlog 见 18 号文档 §3（iOS 60 条截断与 DST / 替代日历、原生 `scheduled` 计数、
  Tabs roving 等 a11y 语义、通知权限自动请求、提醒条数上限等）。

## 14. Round 6：严格使用 ant-mobile（自建控件清零 + 库缺口补齐，2026-12-20）

> 完整对照、缺口清单、测试与 Android 冒烟见 [19-habit-strict-ant-mobile.md](19-habit-strict-ant-mobile.md)。

- 用户要求 habit-mobile 严格使用 ant-mobile；效果达不到时先判断 ant-mobile 缺什么。本轮把
  自建按钮 / 卡片 / 胶囊 / 统计块 / 徽标 / 分隔线 / 章节标题 / 色块选择 / 趋势图 / 月历
  **全部**替换为 ant-mobile 控件或新增能力：habit 业务文件不再含 `ui.ButtonBase`、`Draw`、
  `OnKey`、`OnPointer`、`Overlay`；`widgets.go` 231 → 52 行，仅剩布局列、Card 薄封装、
  主题头像映射与纯计算函数。
- ant-mobile 新增：本地扩展 `LineChart`（452 行，曲线绘制 + 点按/拖动/划过 + 键盘 +读屏）、
  `Statistic`、`SectionHeader`、`ColorSwatchPicker`；既有控件选项 `ButtonContent`、`TagAccent`、
  `AvatarBackground`、`CardBackground/CardRadiusDIP/CardBordered/CardFlush`、`DividerMarginDIP`、
  Calendar 8 项（Monday 起始 / 自定义标签 / 隐藏头 / 外置月份 / 自定义 aria / 格高 / 月变化回调 /
  `CalendarToday` 固定今天）。
  inventory 仍 84（本地扩展单列）；`M-Extensions` 5 页 6 片段；移动端控件页 77 → 82。
- 测试：Round 6 实现后 ant-mobile 238 → 265（+27），habit 40 项；**Round 6.1 全量代码复核**
  修复 `AvatarBackground` 对 `AvatarIcon` 无效、日历跨月键盘焦点丢失 / 相邻月选中标签白字、
  可点击自定义底色卡片按压闪灰、`CardFlush` 圆角裁剪、LineChart 非有限 / 负值 / 单点 /
  透明色、Statistic 长文本溢出、日历标签裁剪与固定时钟、图标按钮触控高度、CardFlush 标题
  页脚边距等，补 12 个 ant-mobile + 3 个 habit 回归 → **ant-mobile 277、habit 43**（Round 6.1
  当轮口径；42 常规通过 + 1 截图测试默认跳过；Round 7 后当前计数见文首与 §15）；samples/mobile 与 gallery-mobile 通过；
  全仓 `go test ./...`、vet、lint、`internal/check`、Gallery 基线全部通过；apidiff 仅 Compatible
  additions。Tester 截图重新生成并目检（修复 `Statistic` 在 Grid 中纵向塌缩）；15 张已提交 Tester
  截图已刷新且 R6 8 张重拍，Android R4/R5 实拍保留为历史证据。
- Android：最终 APK **23:32:52、33,901,073 字节**（复核修复后重建；首版 22:13:49、33,898,225
  字节），`install -r` 成功、启动正常；
  `-gpu host -no-window -no-snapshot` 冷启动后截图恢复；uiautomator 验证今日页 / 趋势点按选点 /
  日历 19 日切换 / 主题 / 阅读打卡面板 / 新建主题面板（ColorSwatchPicker）；新增 8 张 Round 6
  Android 实拍（`android-r6-*.png`，截图共 40 张），详见 19 §6。
- 遗留：LineChart 单序列非负；Calendar 扩展仅月视图；ColorSwatchPicker 单行；本地扩展不属于
  antd-mobile 上游 84；habit 仍用 MyGo 布局 / 文本 / 绑定 / ScrollView 原语（无 Text / Flex
  包装，见 19 §7）。

## 15. Round 7：审查修复与回归（2026-12-21）

> 只读审查 task-3 的修复落地；完整发现、证据、backlog 更新见
> [18-habit-mobile-review.md](18-habit-mobile-review.md) §8。

- 模型 / 持久化：`LoadState` 拒绝格式坏的 `lastFired` 值（按语义损坏备份 → 回退演示），并按当前本地
  时钟拒绝超前超过 2 个日历日的未来值（`NewHabitApp` 经 `loadStateAt` 用注入时钟；2 天内超前保留为
  时钟回拨 / 跨时区去重）；
  孤儿提醒键清理；`AddReminder` 清同 ID 陈旧 `lastFired`；`maxIDSeq` 扫描 `lastFired` 键；`DueReminders`
  忽略损坏 / 远未来值；`AddCheckin` 拒绝重复 ID。
- 夏令时：`NextReminderAt` 跳过春跳不存在的墙上时间（每日 / 每周 / 每月；不再把 02:30 规范化成 01:30），
  Kotlin `nextTrigger` 同样校验规范化后的时 / 分并跳过（Java 21 实测 02:30→03:30）；秋回重复小时 Go 取
  较早一次并由 `lastFired` 去重、Java `Calendar` 取较晚一次（墙上时间标签相同，Android 原生可能晚约 1 小时，
  见 README 已知边界）；`SaveCheckin` 对春跳不存在的打卡时刻明确报错并保留面板。
- 系统提醒运行时：`systemRunSync` 对 `syncFn` panic 做 recover，转成错误走既有失败 / 可重试状态并清理
  `syncPending`；Android 闹钟 PendingIntent 使用按完整规则 ID 生成的 Intent data URI，通知以规则 ID 为
  tag、点击通知固定共享 PendingIntent，避免 `String.hashCode()` 碰撞（静态核对；本轮未重新打包 / 模拟器实测）。
- 日历键盘焦点：`ant-mobile.Calendar` 相邻月格 Enter/Space 切月前设置 `pendingTarget`；habit 的
  `view_calendar.go` 明细改独立 `Dynamic`、去掉 `CalendarOnChoose` 的 `bumpData` 与页面根 `selDay` 读取，
  选中日不再重建 Calendar。`review_regression_test.go` 新增相邻月与同月 Enter/Space 焦点回归，均通过。
- 测试：新增 `production_fix_round3_test.go`（7 个）+ `review_regression_test.go`（2 个）；当前
  `go test ./habit-mobile -count=1` **69 项**（68 常规通过 + 1 截图默认跳过），`go test ./habit-mobile/... -count=1`
  共 **70 项**（另 1 个 plugin seam 测试）；ant-mobile 当前 **376 项**（Round 7 task-8 新增 17 个回归，当轮 277）。
  `gofmt -l habit-mobile` 空、`go vet ./habit-mobile/...` 通过、`go test -race`（`./habit-mobile/...`）通过。
- 遗留：秋回重复小时的 Android 原生触发时刻差异（未实测）；Kotlin / Swift 未在设备编译验证；
  iOS 60 条上限仍按 rules 顺序消耗（详见 18 §3 / §8）。
