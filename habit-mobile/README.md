# 小步打卡（habit-mobile）

用 `ant-mobile` 控件搭出的手机应用验证样例：一个完整的习惯打卡 App，而不是控件清单。
内置学习、减肥、跑步、阅读、喝水、冥想六个主题，围绕「记录 → 提醒 → 趋势 → 日历回看」
跑通一条真实使用链路。手机端已接入系统级后台提醒（Android AlarmManager / iOS 本地通知）
与通知授权流程，并已完成 Android 模拟器打包、安装与调试。

```bash
go run ./habit-mobile        # 390×844 手机视口窗口
go test ./habit-mobile -count=1
```

## 功能

| 需求 | 实现 |
| --- | --- |
| 1. 内置多个主题 | 六个内置主题（学习 / 减肥 / 跑步 / 阅读 / 喝水 / 冥想），各自有图标、强调色、指标单位与每日目标；另可点「＋ 新建主题」自建最多 12 个主题（名称、说明、指标单位、每日目标、12 个图标与 8 个颜色可选，带头部实时预览）。自定义主题可**原地编辑**（保留 ID / 记录 / 提醒，重名与各项校验同新建）、**上移 / 下移排序**（只在自定义主题之间，边界按钮禁用，所有页面同步新顺序），可删除并级联清理其记录 / 提醒。首次启动写入一份相对当前日期的演示数据，日历与曲线开箱可见。 |
| 2. 主题打卡，记录时间、数值等 | 任意主题点「打卡」打开底部面板：打卡日期可在面板内「前一天 / 后一天」切换（不可移到未来），也可从日历选某天补记；调整时 / 分、Stepper 记录数值、可选备注；数值 > 0 且时间不晚于当前才允许保存；默认沿用该主题最近一次数值或目标值。已保存记录可编辑日期、时分、数值与备注（保留原 ID），也可删除。 |
| 3. 设置主题提醒（含系统级后台提醒） | 每个主题可添加多条提醒：每天 / 每周几 / 每月几号，任意时分；支持开启 / 暂停、编辑、删除、发送测试提醒。已开启的提醒行显示「下次：今天 20:00 / 明天 07:30 / 2027年1月1日 08:00」。手机上已开启的提醒会同步交给系统调度：**应用关闭 / 在后台时，到点仍由系统发出通知**（Android `AlarmManager` 精确闹钟 + `BroadcastReceiver`；iOS `UNUserNotificationCenter` 本地通知）。「主题」页顶部有「系统后台提醒」权限卡：通知权限（系统弹窗授权 / 被拒后打开系统设置）、Android 精确闹钟权限（跳转「闹钟和提醒」设置，未开启时退化非精确并提示可能延迟）、同步状态与重试。桌面 / WASM 仍为应用运行期间触发并在应用内显示可关闭提示条。 |
| 4. 打卡数据曲线图（可交互读数） | 「趋势」页按主题查看：天（近 7 天每日）、月（近 30 天每日）、年（近 12 个月每月）三种范围；平滑折线 + 淡面积 + 数据点 + 峰值竖线；累计 / 打卡次数 / 日均（或月均）、峰值说明、口径说明与无数据空态。**点按 / 拖动曲线**选最近的桶，显示竖向指示线、放大的选中点与读数条（日期 / 月份、数值、打卡次数，无记录显示「无打卡记录」）并可「清除」；**键盘**：Tab 聚焦图表后 `←` `→` 逐点移动、`Home` / `End` 到首尾、`Enter` / `Space` 在未选时开始、`Esc` 清除；每次键盘选点由读屏 `Announce` 朗读，图表描述含当前选中；切换主题或范围会清除选点。 |
| 5. 日历上显示打卡数据 | 「日历」页月历的每一格直接显示当天打卡的主题名（最多两行、前三个主题 + 剩余数量）；选中某天查看明细（时间、数值、备注），可编辑、删除、为该天补记（未来日期显示「未来日期」、不提供补记）；支持上 / 下个月与回到本月。 |

## 页面

- **今日**：问候与日期、连续打卡天数、今日打卡次数 / 完成主题数、各主题（含自定义）的今日进度卡（点击「打卡」）、今日记录列表。
- **日历**：月历 + 所选日期的打卡明细；从「＋ 补记」打开主题选择 ActionSheet，再进入打卡面板。
- **趋势**：主题 Tabs（可横向滑动，含自定义主题）+ 天 / 月 / 年 Segmented + 统计格 + 可点按 / 键盘读数的曲线图 + 读数条 + 三种视角说明。
- **主题**：顶部系统后台提醒权限卡；六个内置 + 自定义主题的今日进度、提醒列表（开关 / 编辑 / 删除 / 添加提醒）；自定义主题的「编辑主题 / 上移 / 下移 / 删除主题」与 `＋ 新建主题`；数据管理（清空打卡、恢复演示数据）。
- **全局**：NavBar 深浅主题切换（自动落盘）；底部 TabBar；到点提醒的 NoticeBar；操作反馈 Toast；删除 / 清空 / 恢复均走确认 Dialog。

## 截图

截图来自 `HABIT_MOBILE_SHOTS` 渲染测试（固定 2026-12-20 15:30、390×844，另有 360×740 小屏校验）。

![今日（亮色）](screenshots/today.png)
![日历（亮色）](screenshots/calendar.png)
![趋势（亮色）](screenshots/trend.png)
![主题与提醒（亮色）](screenshots/themes.png)

![打卡面板](screenshots/sheet-checkin.png)
![每周提醒面板（添加）](screenshots/sheet-reminder-weekly.png)
![新建主题面板](screenshots/sheet-theme.png)
![编辑主题面板](screenshots/sheet-theme-edit.png)
![自定义主题卡（编辑 / 排序 / 删除）](screenshots/themes-custom.png)
![曲线选点与读数条](screenshots/trend-selected.png)
![到点提醒提示条](screenshots/today-notice.png)

![今日（暗色）](screenshots/today-dark.png)
![日历（暗色）](screenshots/calendar-dark.png)
![趋势（暗色）](screenshots/trend-dark.png)
![主题与提醒（暗色）](screenshots/themes-dark.png)

重新生成全部截图：

```powershell
$env:HABIT_MOBILE_SHOTS='.mygopreview/habit-shots'
go test ./habit-mobile -run TestRenderHabitPages -count=1
```

输出包括 4 个页签的亮 / 暗 8 张、6 个编辑面板截图（打卡 / 每周提醒（添加）/ 新建主题 / 编辑主题等）、到点提示条、360×740 小屏 5 张，以及自定义主题卡 / 曲线选点 2 张，共 **22 张**。Android 模拟器实拍截图见下文「手机打包与调试」。

Android 模拟器实拍（API 34 x86_64，624×1350 @240dpi = 390×844dp，`-gpu host`）：

![Android：后台到点的系统通知（应用进程已结束）](screenshots/android-bg-notification.png)
![Android：通知权限系统弹窗](screenshots/android-permission-dialog.png)
![Android：通知 + 精确闹钟权限已允许并同步](screenshots/android-permissions-granted.png)
![Android：点按曲线选点与读数条](screenshots/android-trend-selected.png)
![Android：自定义主题编辑后下移排序](screenshots/android-custom-sorted.png)
![Android：日历与含自定义主题的当日明细](screenshots/android-calendar.png)

更多实拍：[今日](screenshots/android-today.png)、[自定义主题卡](screenshots/android-custom-themes.png)、[编辑主题面板](screenshots/android-theme-edit.png)。仓库 `screenshots/` 共 **40 张**（Tester 渲染 15 + Android R4 实拍 9 + R5 实拍 8 + R6 实拍 8）；R4/R5 为重构前历史实拍，当前界面见 R6 与 Tester 图。

Round 5 复审 / 修复后的实拍（同一 API 34 模拟器）：

![Android R5：真实系统通知授权弹窗](screenshots/android-r5-notif-dialog.png)
![Android R5：应用进程被 kill 后到点的系统通知](screenshots/android-r5-bg-notification.png)
![Android R5：编辑主题后系统通知文案同步](screenshots/android-r5-custom-edited.png)
![Android R5：运行时撤销精确权限后的权限卡与兜底重排](screenshots/android-r5-exact-revoked.png)

更多：[自定义主题排序](screenshots/android-r5-custom-sorted.png)、[趋势选点读数](screenshots/android-r5-trend-selected.png)、[含自定义主题的补记列表](screenshots/android-r5-picker.png)、[补记保存后的日历](screenshots/android-r5-calendar.png)。

> **Round 6 截图口径**：上面 15 张 Tester 渲染图已全部刷新为「严格使用 ant-mobile」后的界面
> （包括 Hero / 趋势统计格 / 月历主题标记 / 标准 ant-mobile 按钮与卡片）；**Round 6.1 复核
> 修复后再次刷新 Tester 图并重拍下面 8 张 R6 实拍**（主题头像改为正确的强调色淡底、图标按钮
> 恢复触控高度等）。`android-*.png`
> （R4 9 张 + R5 8 张）是重构前的历史实拍，保留作审查与后台提醒证据，**不再代表当前界面**；
> 下面 8 张 R6 实拍为当前严格 ant-mobile 界面的 Android 真机（模拟器）证据。

Round 6 严格 ant-mobile 后的 Android 实拍（API 34 模拟器，`-gpu host -no-window -no-snapshot`，暗色主题）：

![Android R6：今日页（Card Hero + Grid/Statistic + 标准 ant-mobile 按钮与卡片）](screenshots/android-r6-today.png)
![Android R6：趋势页（Tabs + Segmented + Statistic + LineChart）](screenshots/android-r6-trend.png)
![Android R6：点按 LineChart 选点后的读数条](screenshots/android-r6-trend-selected.png)
![Android R6：周一开头 Calendar + 主题标记 + 选中日实底](screenshots/android-r6-calendar.png)

更多 R6 实拍：[点选 12月19日 的日历明细](screenshots/android-r6-calendar-day19.png)、[主题页卡片 / 标签 / 权限卡](screenshots/android-r6-themes.png)、[阅读打卡底部面板](screenshots/android-r6-checkin-sheet.png)、[新建主题面板（ColorSwatchPicker / 头像预览）](screenshots/android-r6-theme-sheet.png)。

### Round 6 严格使用 ant-mobile：自建控件清零、库缺口补齐（2026-12-20）

按用户要求把 habit-mobile 收紧为**严格使用 ant-mobile**：能用现有控件表达的立即替换；现有控件
缺选项就补选项；ant-mobile / antd-mobile 确实没有的能力（趋势曲线、月历自定义标记、统计格、
章节标题、色块单选等）全部上收到 ant-mobile 包，不再在应用层自建。

- habit 业务文件中已无 `ui.ButtonBase`、`ui.Painter` / `Draw`、`OnKey` / `OnPointer`、
  `ui.Overlay`；`widgets.go` 从 231 行降到 52 行（只剩布局列、Card 薄封装、主题头像映射与
  2 个纯计算函数）。
- 38 处自建按钮 → `antmobile.Button`（新增 `ButtonContent` 支持仅图标 / 任意子内容）；
  10 张自建卡片 → `antmobile.Card`（新增 `CardBackground / CardRadiusDIP / CardBordered /
  CardFlush`）；13 处自建胶囊 → `antmobile.Tag` + 新 `TagAccent`；主题徽标 →
  `antmobile.AvatarIcon` + 新 `AvatarBackground`；细线 → `antmobile.Divider` +
  `DividerMarginDIP(0)`。
- 趋势图 → ant-mobile 本地扩展 **`LineChart`**（平滑曲线 / 面积 / 峰值 / 数据点 / 选点叠加层，
  点按、拖动、划过、←→/Home/End/Enter/Escape 键盘选点与读屏 Announce 全部在控件内）；
  月历 → `antmobile.Calendar` + 新选项 `CalendarWeekStart(Monday)`、`CalendarRenderLabel`、
  `CalendarHideHeader`、`CalendarMonth`、`CalendarDayAriaLabel`、`CalendarCellHeightDIP`、
  `CalendarOnMonthChange`、`CalendarToday`（同时获得 Calendar 的方向键 / Home / End 键盘导航）；
  统计格 → 本地扩展 **`Statistic`** + `Grid`；章节标题 → **`SectionHeader`**；
  主题颜色圆点 → **`ColorSwatchPicker`**。`M-Extensions` 示例分组新增 6 个可运行片段，
  ant-mobile 测试 238 → 265 项，habit 40 项与全仓门禁全部通过。
- **Round 6.1 全量代码复核**（目标完成后）：3 路只读审查 + root 动态 / 像素探针，修复了
  `AvatarBackground` 对 `AvatarIcon` 无效、日历跨月方向键焦点丢失 / 相邻月选中标签白字不可见、
  自定义底色可点击卡片按压闪灰、`CardFlush` 圆角未裁剪与标题贴边、LineChart 非有限 / 负值 /
  单点 / 透明色、Statistic 长文本溢出与 token 字号、Calendar 自定义标签溢出 / 固定时钟、
  图标按钮与导航切换触控高度下降等；补 12 个 ant-mobile + 3 个 habit 回归测试，最终
   **ant-mobile 277 项、habit 43 项（当轮）**，并重建 Android APK（23:32:52、33,901,073 字节）、重拍
  R6 8 张实拍。详见 19 号文档 §8。
- 真实缺口与逐项处置、截图目检发现的 `Statistic` 在 Grid 中高度塌缩修复、Android 构建/冒烟与
  残余边界见 [docs/design/19-habit-strict-ant-mobile.md](../docs/design/19-habit-strict-ant-mobile.md)。

### Round 7 审查修复（2026-12-21）

- 数据 / 持久化：`lastFired` 格式坏值视为语义损坏（备份 → 回退演示）；`loadStateAt`（`NewHabitApp`）
  把超前超过 2 个日历日的未来值同样视为损坏；孤儿提醒键清理；`AddReminder` 清同 ID 陈旧键、`maxIDSeq`
  扫描 `lastFired` 键、`DueReminders` 忽略损坏 / 远未来值（2 天内超前仍去重）；`AddCheckin` 拒绝重复 ID。
- 夏令时：`NextReminderAt` 与 Kotlin `nextTrigger` 都跳过春跳不存在的墙上时间（Go / Java 21 行为已核对）；
  `SaveCheckin` 拒绝春跳不存在的打卡时刻并保留面板；秋回重复小时策略见「已知边界」。
- 系统提醒：`systemRunSync` 对原生 `syncFn` panic 做 recover 并走失败 / 可重试状态；Android 闹钟
  PendingIntent 用规则 ID 的 Intent data URI、通知用规则 ID 作 tag，避免 `String.hashCode()` 碰撞。
- 日历键盘：相邻月 / 同月日期格 Enter·Space 选中后焦点保持（`ant-mobile.Calendar` `pendingTarget` +
  habit 选中日不再重建 Calendar），回归见 `review_regression_test.go`。
- 完整发现、证据与 backlog 更新见 [docs/design/18-habit-mobile-review.md](../docs/design/18-habit-mobile-review.md) §8；
  Android Kotlin 改动因本机无构建 / 模拟器环境仅静态核对。

## 用到的控件

全部来自 ant-mobile：`NavBar`、`TabBar`、`Tabs`、`Segmented`、`Selector`、`Stepper`、`Input`、
`Switch`、`Button`（含 `ButtonContent` / 颜色 / 填充 / 尺寸 / 禁用 / Loading）、`Card`（含
`CardBackground` / `CardRadiusDIP` / `CardBordered` / `CardFlush`）、`Tag`（含 `TagAccent` /
`TagRound`）、`AvatarIcon`（含 `AvatarBackground`）、`Divider`（含 `DividerMarginDIP`）、
`SectionHeader`、`Statistic`、`Grid`、`LineChart`、`Calendar`（含 `CalendarWeekStart` /
`CalendarRenderLabel` / `CalendarHideHeader` / `CalendarMonth` / `CalendarDayAriaLabel` /
`CalendarCellHeightDIP` / `CalendarOnChoose` / `CalendarAllowClear`）、`ColorSwatchPicker`、
`ProgressBar`、`Empty`、`NoticeBar`、`Toast`、`Popup`（底部面板）、`ActionSheet`（补记选主题）、
`Dialog`（删除 / 清空 / 恢复确认）、`Icon`。

MyGo `ui` 仅用于布局（`Column / Row / Box`）、文本排版（`Text`）、状态绑定
（`Signal / Watch / Dynamic / Show`）与根滚动（`ScrollView`）；不再自建任何交互控件、
图表或月历。`LineChart` / `Statistic` / `SectionHeader` / `ColorSwatchPicker` 是 ant-mobile 的
本地扩展（antd-mobile v5.43 上游没有对应组件），与新增的控件选项一起在文档 19 中登记。

## 数据与提醒

- 状态保存在本机用户数据目录的 `xiaobu-habits.json`：Windows 为 `%AppData%\小步打卡\`（由
  `mygo.App.Path(mygo.PathUserData)` 决定，失败时回退 `os.UserConfigDir()/xiaobu-habit/`）。
  首次启动自动写入演示数据；「主题」页可清空打卡或恢复演示数据（都需确认，且不改变当前深浅主题）。
  状态文件无法解析或含无法安全加载的语义坏记录时，不会用演示数据悄悄覆盖原文件：先复制为同目录的
  `xiaobu-habits.json.corrupt-<时间>` 并首屏提示备份位置，再用演示状态原子替换。备份失败则保留原文件、
  首屏说明，并禁止本次自动保存（保存操作会明确失败并保留表单，不会假成功或覆盖原文件）。
  `lastFired` 同样按语义数据校验：值为非法日期（或不是 `YYYY-MM-DD`）按损坏处理；找不到对应提醒的孤儿键
  直接清理（避免 ID 复用时污染新提醒）；比当前日期超前超过 2 个日历日的未来值（超过时钟回拨 / 跨时区可
  解释的范围）在 `LoadState`（当前本地时钟）/ `NewHabitApp`（注入时钟）加载时也按损坏备份回退。添加提醒会清掉同 ID 的陈旧 `lastFired`，ID 序号
  也会扫描 `lastFired` 的键，避免新 ID 命中旧键。
- 打卡记录字段：`id` / `themeId` / `date`（创建时的 YYYY-MM-DD 日历日）/ `at`（RFC3339 时间）/
  `value` / `note`。`date` 保证切换设备时区后历史记录仍在原来的生活日；编辑旧记录也保留其原时区的时分。
  打卡记录 ID 在记录集合内唯一（`AddCheckin` 与加载校验一样拒绝重复 ID）。
- 自定义主题字段：`customThemes[]`，每项为 `id`（`theme-N`）/ `name`（≤8 字）/ `desc`（≤24 字）/
  `iconKey` / `colorKey` / `unit`（≤4 字）/ `target`（1–9999）；名称在全部主题中唯一，内置主题 ID
  与名称保留。删除自定义主题会级联删除它的打卡、提醒与 LastFired；「恢复演示数据」也会清空自定义主题。
  数组顺序就是自定义主题的显示顺序（上移 / 下移交换相邻项并落盘）；编辑原地替换该主题
  （保留 ID / 位置与关联数据），重名与各项校验同新建。
- 提醒规则字段：`id` / `themeId` / `kind`（daily / weekly / monthly）/ `hour` / `minute` /
  `weekday`（周一起 0..6，仅 weekly）/ `day`（1..31，仅 monthly）/ `enabled`。
- 每月 29–31 日的提醒在当月没有该日时落在月末最后一天（如 31 日规则在 2 月 28 / 29 日触发）。
- 提醒到点判断以分钟为单位；同一规则同一天只触发一次；手动发送测试提醒不写去重记录。
- **夏令时**：春跳当天不存在的本地墙上时间（如 `America/New_York` 2027-03-14 02:30）不视为下一次触发——
  预览与下一次提醒都跳过该日（`NextReminderAt` 不再把 `time.Date` 规范化出的 01:30 当作 02:30），应用内
  到点判断当天也不会命中；Android 原生 `nextTrigger` 同样校验规范化后的时 / 分并跳过该日，与 UI 一致。
  秋回重复小时（如 11-07 01:30）Go 取较早一次（夏令时偏移），应用内由 `lastFired` 保证同一天只触发一次；
  Java `Calendar` 对重复小时取较晚一次（标准时偏移），两侧墙上时间文案相同，但 Android 原生触发可能比
  应用内晚约 1 小时（Windows 上按 Java 21 行为静态核对，未在设备 / 模拟器实测）。**打卡时间**落在本地不
  存在的墙上时间时，`SaveCheckin` 会明确报错并保留面板，不会静默保存成 01:30。
- **系统级后台提醒**（`habit-mobile/reminderplugin/`，MyGo 手机插件 `habitreminders`）：
  - 开启 / 暂停 / 编辑 / 删除 / 恢复演示数据后，Go 把「已开启」的提醒（ID、标题、正文、规则、时分）
    同步给原生插件；插件取消旧闹钟 / 通知后按当前规则重新安排，并回报实际写入的通知请求数与覆盖的
    规则数。若容量截断或单条调度失败导致未全量成功，权限卡显示「部分同步：已写入 N 个通知请求，
    至少覆盖 X/Y 条系统提醒，但未完整排入」而不是成功。同步的 Go 等待不设超时：原生回报前保持
    single-flight（超时阈值只提示仍在等待），重试只合并为下一次串行同步，不会并发启动第二份。
  - **Android**：`AlarmManager.setExactAndAllowWhileIdle`（无精确闹钟权限时退化为
    `setAndAllowWhileIdle`）→ 到点由 `HabitReminderReceiver` 用 `NotificationManager` 发通知，
    并安排该规则下一次；规则存 `SharedPreferences`，开机 / 应用更新由
    `HabitReminderBootReceiver` 恢复。Manifest 增加 `SCHEDULE_EXACT_ALARM`、`RECEIVE_BOOT_COMPLETED`
    （`POST_NOTIFICATIONS` 由 MyGo 宿主默认声明）。闹钟身份不依赖可能碰撞的 `String.hashCode()`：
    PendingIntent 的 Intent 携带按完整规则 ID 生成的 data URI（`mygo-habit://reminder/<id>`），取消 / 更新 /
    重排使用同一 URI；通知以规则 ID 为 tag（`notify(ruleId, 0, …)`），点击通知的 PendingIntent 固定
    requestCode 共用一个（只需打开应用）。因此任意两个规则 ID 的 hashCode 碰撞不会再互相覆盖或误取消。
    升级前旧构建排下的是无 data URI 的 identity：`cancelAlarm` / `scheduleNext` 会额外按旧 identity
    （action + receiver + 同 requestCode）清理同 ID 的遗留闹钟，避免改时间 / 暂停后旧闹钟按老时间再响
    （静态核对，未在设备重装实测）。
    Kotlin 改动本轮未重新打包 / 在设备实测（当前会话无 Android 构建与模拟器环境），结论为静态审查 +
    Java 21 行为核对。
  - **iOS**：`UNUserNotificationCenter` 本地通知。每天 / 每周 / 每月 1–28 日用重复
    `UNCalendarNotificationTrigger`；每月 29–31 日为遵守「月末钳制」逐条排入未来 12 个月的实际月末
    日期（共最多 60 条，避开系统 64 条待发上限）。iOS 源码已随插件提供，但本机为 Windows +
    Android 环境，**尚未在 Xcode / iOS 设备上编译验证**。
  - **权限流程**：通过 MyGo 官方 `plugins/permissionflow` 检查 / 请求通知权限；被拒后打开系统设置。
    Android 12+ 的精确闹钟权限用插件 `exactAllowed` / `openExactSettings`（跳转
    `ACTION_REQUEST_SCHEDULE_EXACT_ALARM`）检查与引导；返回应用后定时器（1–2 秒）自动刷新状态并
    重新同步。授权请求 / 原生同步在 goroutine 中执行，结果由主线程定时器读取后更新界面。
  - **前台不重复通知**：手机插件可用时，应用运行期到点只更新应用内提示条，不重复调用本地即时通知；
    系统后台通知照常由系统发出。桌面 / WASM / 插件不可用时仍由应用内定时器触发并在到点时发系统通知。
  - 定时器同时负责应用内到点检查（启动 1 秒后，此后每 2 秒）；应用关闭后 Android / iOS 由系统调度。

## 测试

- `model_test.go`：六主题定义、演示数据确定性与边界、打卡增删改 / 排序 / 校验、连续天数、
  今日汇总、提醒三种重复规则与月末钳制 / 闰年、去重与时钟回退、提醒增删改 / 启停、
  通知文案、下一次提醒时间（今天 / 明天 / 跨年 / 月末钳制 / 无效规则）、天 / 月 / 年聚合与
  跨年窗口、持久化往返 / 坏数据报错并经 NewHabitApp 备份 / 损坏 JSON；自定义主题的校验（空名 / 超长 / 重名 /
  保留 ID / 非法图标颜色 / 目标边界）、12 个上限、级联删除、持久化往返与坏主题报错；
  自定义主题编辑（改名称 / 说明 / 图标 / 颜色 / 单位 / 目标、保留 ID 与关联数据、重名校验、
  内置主题不可改、失败不改数据）与排序（上移 / 下移、边界、非法 delta、内置不参与、持久化）。
- `app_test.go`：真实 `ui.Tester` 走完整流程：首屏读屏名、今日 UI 打卡（Stepper 键盘
  步进、备注输入、校验错误、取消、落盘）、编辑记录（从日历明细与今日记录进入，保存后
  原 ID 保留、其余记录不动）、今日记录删除、打卡日期「前一天 / 后一天」与未来时间拦截、
  日历未来日期；日历日期格 / 明细 / 删除确认 / 补记 ActionSheet / 上下月 / 回到本月、
  趋势三范围与读屏描述 / 切换主题 / 空态、提醒新增
  （每天 / 每周 Selector / 每月 31 日）/ 编辑 / 开关 / 测试提醒 / 删除、到点触发与
  提示条更新 / 关闭 / 去重、下一次提醒提示、深浅主题切换与落盘、清空与恢复演示数据；
  自定义主题完整流程（新建面板输入 / Stepper / 图标与颜色选择 / 空名称拦截 / 重名拦截 /
  重置 / 创建后出现在今日 / 日历 / 趋势 / 提醒并可用 / 取消保留 / 确认级联删除 / 趋势回退）；
  编辑面板（预填、改名重名拦截、保存后保留 ID / 记录、目标 Stepper、图标与颜色重选、再次打开
  新建重置）与排序（下移 / 上移、边界按钮 disabled、Themes() 顺序同步）。
- 曲线交互（`TestHabitTrendChartSelection`）：点按无记录点显示「无打卡记录」、点按有记录点显示
  日期 / 数值 / 次数且读屏描述含当前选中、`清除选点`、Tab 聚焦图表后 `Home` / `→` / `End` / `←` /
  `Esc` / `Enter` 的选点与清除、切换范围 / 主题清除旧选点。
- 系统后台提醒（`TestHabitSystemReminderUnsupportedView`、`TestHabitSystemReminderSyncAndPermissionFlow`）：
  桌面显示「仅应用内」且无手机权限按钮；用可注入的假原生钩子验证未授权 / 未开启精确闹钟的卡片、
  首次同步的规则内容（标题 / 正文 / 时分 / 只含已开启）、点击「允许通知」的等待授权态与授权后
  「已允许」、打开精确闹钟设置并返回后自动重新同步、暂停 / 恢复提醒后同步空 / 非空规则、
  已拒绝 →「打开通知设置」→ 返回后自动刷新、同步失败文案与重试成功；以及系统插件可用时到点
  不重复调用本地通知而只更新应用内提示条。
- `production_fix_round3_test.go`（Round 7，2026-12-21）：`lastFired` 格式坏值 / 远未来值 → 语义损坏备份回退、
  孤儿键清理、2 天时钟回拨容忍、陈旧键在 `AddReminder` / `maxIDSeq` / `DueReminders` 的防护、孤儿 `r-1`
  复用后新提醒当场触发；`AddCheckin` 重复 ID 拒绝；`America/New_York` 春跳跳过（每日 / 每周 / 每月）与
  秋回取较早一次并去重；春跳不存在时刻的打卡被拒绝；`systemRunSync` panic 恢复并进入失败状态、随后重试成功。
- `review_regression_test.go`（Round 7 追加）：`TestHabitCalendarAdjacentMonthEnterFocus` 与
  `TestHabitCalendarSameMonthEnterKeepsFocus` 覆盖相邻月 / 同月日期格 Enter·Space 选中后焦点保持
  （依赖 `ant-mobile.Calendar` 的 `pendingTarget`；habit 选中日不再整页重建 Calendar）。
- `render_test.go`：`TestRenderHabitPages` 仅在 `HABIT_MOBILE_SHOTS` 设置时输出截图，普通测试跳过。

当前 `go test ./habit-mobile -count=1` 为 **69 项**（常规 68 + 截图测试 1；截图测试未设
`HABIT_MOBILE_SHOTS` 时跳过）；`go test ./habit-mobile/... -count=1` 另含 reminderplugin 的
1 个 SyncContext 原生 seam 测试，共 **70 项**（常规通过 69 + 跳过 1）。`ant-mobile` 当前为 **376 项**
（Round 7 新增 17 个回归；Round 6 当轮为 277）。

### Round 5 代码审查与回归修复（2026-12-20）

对今天全部改动的只读审查（habit Go / 原生插件 / ant-mobile 三路）发现并修复了以下问题，
新增 `regression_test.go`（9 个）+ ant-mobile 3 个回归测试，并在重新打包的 Android APK 上复测：

- **ID 重启回退**：`seq` 改为扫描所有打卡 / 提醒 / 自定义主题 ID 的最大数字尾号；`newID` 跳过已用 ID。
  模拟器上建 Yoga → 杀进程重启 → 再建 Read2 成功（`theme-400` / `theme-402`）。
- **同步在途丢更新**：`syncDirty` 在首轮同步未完成时置位，完成后用最新规则自动补跑，不展示旧结果。
- **精确权限撤销不重排**：denied↔allowed 任意变化都重新同步。模拟器实测：关闭「闹钟和提醒」后
  5 条闹钟自动降级为非精确（`window=+1h flags=0x20`），重新开启后回到精确（`window=0 flags=0x5`）。
- **编辑主题不刷新系统通知文案**：编辑保存后调用系统同步；实测 prefs 规则标题 / 正文更新为
  「Yoga_Pro / 目标 16 min」。
- **排序后趋势选中漂移**：`MoveCustomTheme` 按主题 ID 重映射 `trendTheme` 并清 `chartSel`；
  删除主题 / 恢复演示 / 清空打卡也清选点。模拟器上选中 Read2 后把它下移，趋势仍显示 Read2。
- **补记主题列表陈旧**：`pickThemeSheet` 登记 `dataRev` 依赖；删除 Read2 后同日重开补记，列表已无 Read2。
- **授权失败卡 pending / 异步超时**：请求失败恢复原状态并给重试按钮；探测 / 请求 / 打开设置加
  3s / 3min / 10s 超时、panic 兜底、探测失败退避与 epoch 丢弃旧结果。
- **性能与边界**：仅在主题页可见或手动「重新检查」时探测权限（不再所有页签每 2s 桥接原生）；
  跨午夜自动刷新今日；Kotlin `loadRules` 校验坏数据、到点通知异常仍续排下一闹钟；BootReceiver
  增加 TIME_SET / TIMEZONE_CHANGED、改为 `exported=false`（实测 BOOT_COMPLETED 与
  MY_PACKAGE_REPLACED 仍送达）；ant-mobile 的 Popup 改为真正 `.Modal()` 焦点陷阱（Dialog /
  Modal / ActionSheet / 底部面板全部受益）、Stepper 修饰键不再被步进劫持、
  CalendarPickerView 远期 minDate 不再塌缩月份范围。

完整发现、未修复 backlog（iOS 60 条截断 / DST / 替代日历、Tabs roving 等）、测试证据与 Android
全功能矩阵见 [docs/design/18-habit-mobile-review.md](../docs/design/18-habit-mobile-review.md)。

## 手机打包与调试（Android 模拟器）

本机已完成 NDK 安装、APK 打包、模拟器安装启动与实机交互验证。环境与步骤（2026-12-20）：

- **Android SDK**：`D:\Install\Andorid_SDK`（目录名原样如此）。通过 SDK Manager 安装
  `platforms;android-36`、`build-tools;36.0.0`；已有 `platform-tools 35.0.1`、JDK 21
  （`D:\Install\java21\jdk-21.0.6`）。把 `D:\Android\android-sdk` 的 `system-images` 链接进 SDK；
  `emulator` 使用单独下载的新版。已设置用户环境变量 `ANDROID_HOME`、`ANDROID_SDK_ROOT`、
  `ANDROID_NDK_HOME`。
- **NDK**：下载 `android-ndk-r27c-windows.zip`（781,511,249 字节）并解压到
  `D:\Install\Android_NDK\android-ndk-r27c`，`source.properties` 确认为 r27c
  `Pkg.Revision=27.2.12479018`；下载包保留在 `D:\Install\Android_Tools\`。
- **Gradle / CLI**：`cmdline-tools 12.0` 装在 `D:\Install\Andorid_SDK\cmdline-tools\latest`；
  Gradle 9.1.0 发行包（134,528,013 字节）下载到 `D:\Install\Android_Tools\gradle-9.1.0-bin.zip`。
  本机直连 `services.gradle.org` 超时、镜像对 Java wrapper 返回反爬页，因此构建时用临时本地
  HTTP 镜像提供该 zip（`android.gradle.mirror: http://127.0.0.1:8765`），**该临时配置不提交**；
  仓库里的 [mygo.json](mygo.json) 只保留应用名 / slug / identifier / 启动配色。原生依赖由 Gradle
  正常从 Google / Maven 下载。
- **模拟器**：`avdmanager` 创建 `habit_api34`（Android 14 / API 34 / google_apis_playstore / x86_64，
  Pixel 6 设备档，内存 2048）。SDK 自带的 Emulator 34.2.16 在软件 GPU 下渲染本应用时 qemu 多次
  `0xc0000005` 崩溃，改用下载的 **Emulator 37.4.4**
  （`D:\Install\Android_Tools\emulator-37\emulator\emulator.exe`）并加 `-gpu host` 后稳定运行，
  图标等 SVG 也正常显示；软件 GPU（swiftshader / angle_indirect）下图标不显示。启动命令：

  ```powershell
  & 'D:\Install\Android_Tools\emulator-37\emulator\emulator.exe' -avd habit_api34 `
    -no-snapshot-load -no-boot-anim -gpu host -no-window -no-audio -no-metrics -memory 2048
  adb shell wm size 624x1350; adb shell wm density 240   # 390×844dp 验证视口
  ```
- **打包**（`-o` 相对应用目录，输出在 `habit-mobile/.mygopreview/android-debug/android/`）：

  ```powershell
  $env:ANDROID_HOME='D:\Install\Andorid_SDK'; $env:ANDROID_SDK_ROOT=$env:ANDROID_HOME
  $env:ANDROID_NDK_HOME='D:\Install\Android_NDK\android-ndk-r27c'
  go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.14 build -platform android/amd64 -debug -o .mygopreview/android-debug ./habit-mobile
  ```

  产物：`xiaobu-habit-1.0.0.apk`（32.3 MB / 33,901,073 字节，debug 签名，x86_64）、`.aab` 8.7 MB；`aapt2 dump badging`
  确认包名 `com.lishuangquan.xiaobuhabit` / version 1.0.0 / minSdk 26 / targetSdk 36 / compileSdk 36。
  APK manifest 含 `POST_NOTIFICATIONS`、`SCHEDULE_EXACT_ALARM`、`RECEIVE_BOOT_COMPLETED` 与
  `dev.mygo.HabitReminderReceiver` / `HabitReminderBootReceiver`（含 BOOT_COMPLETED、
  MY_PACKAGE_REPLACED intent-filter）。安装启动：

  ```powershell
  adb install -r habit-mobile\.mygopreview\android-debug\android\xiaobu-habit-1.0.0.apk
  adb shell am start -n com.lishuangquan.xiaobuhabit/dev.mygo.MyGoActivity
  ```

**模拟器实际验证结果**：

1. **启动与页面**：冷启动后正常进入今日页（390×844dp，图标 / 进度 / TabBar 正常）；深 / 浅色切换与
   本地数据持久化正常；日历页显示 2026 年 12 月 73 次打卡 / 7 个主题，日期格带主题名（`+N`），
  12 月 20 日明细列出 8 条记录（含自定义 Yoga），见实拍图。
2. **通知权限流程**：初始授权卡「通知权限 未授权」→ 点「允许通知」弹出系统权限对话框
   「Allow 小步打卡 to send you notifications?」（`GrantPermissionsActivity`，实拍）；授权后
   「已允许」。另一路径：权限为已拒绝时点「打开设置」进入本应用系统设置 → Notifications → 开启
   → 返回应用，卡片自动刷新为「已允许」，提示「已打开系统通知设置；开启后返回应用会自动刷新」。
3. **精确闹钟权限**：初始「精确闹钟 未开启」→ 点「去开启」跳到系统 **Alarms & reminders**（小步打卡）
   → 打开 Allow setting alarms and reminders → 允许后返回应用，卡片变「已允许」，并自动重新同步
   （`appops get … SCHEDULE_EXACT_ALARM` 为 `allow`；返回后提示「已同步 5 条系统提醒」；预置
   自定义主题后为 6 条）。
4. **系统闹钟**：`adb shell dumpsys alarm` 可见多条 `RTC_WAKEUP … com.lishuangquan.xiaobuhabit`，
   tag `*walarm*:dev.mygo.habitreminders.FIRE`，`window=0 exactAllowReason=permission flags=0x5`
   （精确、Doze 可唤醒），时间对应各提醒的「下次」。把学习提醒编辑为 18:15 后，闹钟随即重排为
   `2026-12-20 18:15:00.000 window=0 exactAllowReason=permission`。
5. **后台到点（应用进程已结束）**：按 Home 后 `adb shell am kill com.lishuangquan.xiaobuhabit`，
   `pidof` 为空、当前前台为 Launcher，18:15 的精确闹钟仍在。到点后系统通知栏出现
   **小步打卡 · 学习**：「到点啦！今天的「学习」目标 60 分钟，去打个卡吧。」（`dumpsys notification`
   `channel=habit_reminders importance=4`）；同时该规则的下一闹钟已由 Receiver 重排为
   `2026-12-21 18:15:00.000` 精确闹钟。重新打开应用后提醒显示「每天 18:15 / 下次：明天 18:15」。
6. **重启恢复**：`adb reboot` 后 `HabitReminderBootReceiver` 正确把 6 条已开启提醒重新排入
   AlarmManager。注意 Android 14 在本模拟器重启后把 `SCHEDULE_EXACT_ALARM` 授权重置为默认：
   重启后这些闹钟以非精确模式重排（`window=+1h`），权限卡显示「未开启」，重新去开启后恢复精确；
   通知权限保持 granted。这是系统行为，也是权限卡继续提示 / 自动重同步的原因。
7. **曲线交互**：点按周四峰值 → 选中点放大并出现竖向指示线，读数条显示「12月17日 周四 · 90 分钟 ·
   打卡 1 次」与「清除」；随后发送 `KEYCODE_DPAD_LEFT` → 读数切到「12月16日 周三 · 30 分钟 ·
   打卡 1 次」，确认实体 / 键盘方向键读数链路可用。
8. **自定义主题编辑与排序**：为验证模拟器上的编辑 / 排序，将两个自定义主题（Yoga / Read2）预置进本机
   数据文件后冷启动（创建与文本输入由 Tester 自动化覆盖；adb 文本输入会弹软键盘、坐标变化较大）。
   主题页显示 8 个主题 / 自定义 2 / 12；Yoga 卡有提醒与打卡、首张卡「上移」禁用，Read2 末张卡
   「下移」禁用。打开「编辑主题」→ 预填 Yoga / Daily yoga / min / 15 / 心愿 / 粉色 → 改青色、
   目标 15→16 → 保存 → Toast「主题已更新」，卡片变青色 12 / 16 min，提醒 21:30 与 12 分钟记录保留；
   再点「下移」→ Toast「已下移主题」，顺序变为 Read2、Yoga，边界禁用态互换（实拍）。数据文件
   `customThemes` 顺序与界面一致。

调试备注：模拟器进程重启后曾出现显示合成花屏；实拍图均在重启前采集，重启后的闹钟恢复通过
`dumpsys alarm` 验证（未用花屏截图）。Round 6 再次重启时 `-no-snapshot-load` 出现截图全黑、
软件 GPU 启动退出；改用 `-gpu host -no-window -no-snapshot` 冷启动后恢复截图并取得 R6 实拍
（应用与 uiautomator 在黑屏状态下也一直正常，属模拟器 GPU 状态问题）。iOS 源码未在本机编译。

## 已知边界

- 自定义主题可原地编辑与排序，但排序只发生在自定义主题之间（六个内置主题顺序固定）；名称、说明、
  单位与目标均为文本 / 数值输入，没有自定义指标公式；最多 12 个自定义主题。
- 记录编辑不更换主题；如需给另一个主题补记，请在日历选中日期后点「＋ 补记」重新选主题。
  日期不可选择未来，时间也不可晚于当前时间。
- 桌面 / WASM 没有系统级后台调度，提醒只在应用运行期间触发。手机端的后台提醒依赖系统权限与调度：
  用户拒绝通知权限时无法显示系统通知（应用内提示与权限引导仍在）；Android 未开精确闹钟时会退化
  为非精确闹钟、可能被系统延迟；部分厂商的省电策略可能进一步延迟；应用被「强行停止」后 Android
  会清掉闹钟，需重新打开应用恢复；iOS 待发本地通知上限 64 条（插件限制最多排 60 条），每月 29–31
  日的规则只预排未来 12 个月；重启手机后的恢复只在 Android 由广播接收器实现。
- 夏令时秋回重复小时的 Android 原生触发时刻可能比应用内晚约 1 小时（Go 取较早一次、Java `Calendar`
  取较晚一次；两者墙上时间标签相同）；春跳不存在时刻两侧都跳过。Kotlin 改动（夏令时校验与碰撞安全身份）
  本轮未重新打包 / 模拟器实测，仅做静态审查与 Java 21 行为核对，待有工具链时再实测。
- Android 模拟器（API 34 x86_64）已验证；iOS 源码未在 Xcode / 真机编译验证；Android 真机与多厂商
  ROM 未逐一测试。桌面之外的界面由 `ui.Tester` 390×844 + 360×740 覆盖。
- Android 14 模拟器重启后可能重置精确闹钟授权；此时自动降级为非精确闹钟（可能延迟最多约 1 小时），
  权限卡会显示「未开启」，重新开启后自动恢复精确调度。Android 的「强行停止」会清掉该应用的闹钟，
  重新打开应用即会同步恢复（本验证用的是 `am kill`，闹钟保留并成功送达）。
- 演示数据在首次启动写入（约 10 个月、数百条），便于直接看到曲线和日历；可在「主题」页
  一键清空。真实使用时数据只保存在本机，不含云同步与导入导出。
