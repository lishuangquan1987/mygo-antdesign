# 小步打卡（habit-mobile）

用 `ant-mobile` 控件搭出的手机应用验证样例：一个完整的习惯打卡 App，而不是控件清单。
内置学习、减肥、跑步、阅读、喝水、冥想六个主题，围绕「记录 → 提醒 → 趋势 → 日历回看」
跑通一条真实使用链路。

```bash
go run ./habit-mobile        # 390×844 手机视口窗口
go test ./habit-mobile -count=1
```

## 功能

| 需求 | 实现 |
| --- | --- |
| 1. 内置多个主题 | 六个内置主题（学习 / 减肥 / 跑步 / 阅读 / 喝水 / 冥想），各自有图标、强调色、指标单位与每日目标；首次启动写入一份相对当前日期的演示数据，日历与曲线开箱可见。 |
| 2. 主题打卡，记录时间、数值等 | 任意主题点「打卡」打开底部面板：选择打卡日期（今天，或从日历选某天补记）、调整时 / 分、Stepper 记录数值、可选备注；数值 > 0 才允许保存；默认沿用该主题最近一次数值或目标值。 |
| 3. 设置主题提醒 | 每个主题可添加多条提醒：每天 / 每周几 / 每月几号，任意时分；支持开启 / 暂停、编辑、删除、发送测试提醒。应用运行期间到点发送系统通知（若系统支持）并在应用内显示可关闭的提示条。 |
| 4. 打卡数据曲线图 | 「趋势」页按主题查看：天（近 7 天每日）、月（近 30 天每日）、年（近 12 个月每月）三种范围；平滑折线 + 淡面积 + 数据点 + 峰值竖线；累计 / 打卡次数 / 日均（或月均）、峰值说明、口径说明与无数据空态。 |
| 5. 日历上显示打卡数据 | 「日历」页月历的每一格直接显示当天打卡的主题名（最多两行、前三个主题 + 剩余数量）；选中某天查看明细（时间、数值、备注），可删除、可为该天补记；支持上 / 下个月与回到本月。 |

## 页面

- **今日**：问候与日期、连续打卡天数、今日打卡次数 / 完成主题数、六个主题的今日进度卡（点击「打卡」）、今日记录列表。
- **日历**：月历 + 所选日期的打卡明细；从「＋ 补记」打开主题选择 ActionSheet，再进入打卡面板。
- **趋势**：主题 Tabs + 天 / 月 / 年 Segmented + 统计格 + 曲线图 + 三种视角说明。
- **主题**：六个主题的今日进度、提醒列表（开关 / 编辑 / 删除 / 添加提醒）、数据管理（清空打卡、恢复演示数据）。
- **全局**：NavBar 深浅主题切换（自动落盘）；底部 TabBar；到点提醒的 NoticeBar；操作反馈 Toast；删除 / 清空 / 恢复均走确认 Dialog。

## 截图

截图来自 `HABIT_MOBILE_SHOTS` 渲染测试（固定 2026-12-20 15:30、390×844，另有 360×740 小屏校验）。

![今日（亮色）](screenshots/today.png)
![日历（亮色）](screenshots/calendar.png)
![趋势（亮色）](screenshots/trend.png)
![主题与提醒（亮色）](screenshots/themes.png)

![打卡面板](screenshots/sheet-checkin.png)
![每周提醒编辑](screenshots/sheet-reminder-weekly.png)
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

输出包括 4 个页签的亮 / 暗 8 张、4 个编辑面板截图、到点提示条、以及 360×740 小屏下的今日 / 日历 / 每周提醒 / 打卡面板。

## 用到的控件

`NavBar`、`TabBar`、`Tabs`、`Segmented`、`Selector`、`Stepper`、`Input`、`Switch`、
`ProgressBar`、`Empty`、`NoticeBar`、`Toast`、`Popup`（底部面板）、`ActionSheet`（补记选主题）、
`Dialog`（删除 / 清空 / 恢复确认）、`Icon`。曲线图使用 MyGo 的 headless `ui/chart`
（`NewLinear` / `Nice` / `Ticks` / `Plot` / `Line` / `Area`）与 `ui.Painter` 自绘，避免引入
桌面 `ant` 包或第三方图表依赖。

## 数据与提醒

- 状态保存在本机用户数据目录的 `xiaobu-habits.json`：Windows 为 `%AppData%\小步打卡\`（由
  `mygo.App.Path(mygo.PathUserData)` 决定，失败时回退 `os.UserConfigDir()/xiaobu-habit/`）。
  首次启动自动写入演示数据；「主题」页可清空打卡或恢复演示数据（都需确认，且不改变当前深浅主题）。
- 打卡记录字段：`id` / `themeId` / `at`（RFC3339 时间）/ `value` / `note`。
- 提醒规则字段：`id` / `themeId` / `kind`（daily / weekly / monthly）/ `hour` / `minute` /
  `weekday`（周一起 0..6，仅 weekly）/ `day`（1..31，仅 monthly）/ `enabled`。
- 每月 29–31 日的提醒在当月没有该日时落在月末最后一天（如 31 日规则在 2 月 28 / 29 日触发）。
- 提醒到点判断以分钟为单位；同一规则同一天只触发一次；手动发送测试提醒不写去重记录。
- 注意：提醒由应用内定时器（启动 2 秒后检查，之后每 10 秒）驱动，**只在应用运行期间生效**；
  不是系统级后台定时任务。系统通知依赖平台支持，不支持时仍有应用内提示条。

## 测试

- `model_test.go`：六主题定义、演示数据确定性与边界、打卡增删 / 排序、连续天数、
  今日汇总、提醒三种重复规则与月末钳制 / 闰年、去重与时钟回退、提醒增删改 / 启停、
  通知文案、天 / 月 / 年聚合与跨年窗口、持久化往返 / 坏数据过滤 / 损坏 JSON。
- `app_test.go`：真实 `ui.Tester` 走完整流程：首屏读屏名、今日 UI 打卡（Stepper 键盘
  步进、备注输入、校验错误、取消、落盘）、日历日期格 / 明细 / 删除确认 / 补记
  ActionSheet / 上下月 / 回到本月、趋势三范围与读屏描述 / 切换主题 / 空态、提醒新增
  （每天 / 每周 Selector / 每月 31 日）/ 编辑 / 开关 / 测试提醒 / 删除、到点触发与
  提示条关闭 / 去重、深浅主题切换与落盘、清空与恢复演示数据。
- `render_test.go`：`TestRenderHabitPages` 仅在 `HABIT_MOBILE_SHOTS` 设置时输出截图，普通测试跳过。

## 已知边界

- 只内置六个主题，暂不支持用户自建主题 / 指标。
- 已保存的打卡记录不支持直接改时间 / 数值，可删除后重新添加；打卡面板里日期只能在「今天」或
  日历所选日期之间选择（要补记其他日期，请到日历选中那一天再点「＋ 补记」）。
- 提醒仅应用运行期间生效，没有后台唤醒 / 推送服务；未在各 Android / iOS 真机与模拟器上
  做逐控件人工测试（需对应工具链与设备）。
- 演示数据在首次启动写入（约 10 个月、数百条），便于直接看到曲线和日历；可在「主题」页
  一键清空。真实使用时数据只保存在本机，不含云同步与导入导出。