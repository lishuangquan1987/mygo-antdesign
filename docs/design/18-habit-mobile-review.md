# 小步打卡 Round 5：今日改动代码审查与 Android 全功能验收（2026-12-20）

> 目标：检查今天改动的代码有没有 bug、代码质量是否过关，并在 Android NDK 打包的模拟器上
> 逐项验证 habit 的每个功能。审查基线 `ac9b72e`；本轮修复与验收的代码仍在工作区，将作为一次
> 后续提交推送。审查报告是只读审查 + root 复核 + 修复 + 回归测试 + 真机（模拟器）验证的综合记录。

## 1. 范围与方法

- 今日提交范围：`57f2cff..ac9b72e` 共 14 个提交，其中 habit-mobile 4 个
  （`303c682` / `32a65fb` / `3c62ecf` / `ac9b72e`），其余为 ant-mobile / gallery-mobile /
  samples 的控件与可访问性增强。
- 三路独立只读审查：① habit-mobile Go（信号/异步状态机/模型/趋势/日历）；② reminderplugin
  （Kotlin / Swift / Go 包装 / manifest）；③ ant-mobile / gallery-mobile / samples。
  之后由 root 逐条复核、修复、补回归测试并在 Android 上验证。
- 复审后新增 9 个 habit 回归测试 + 3 个 ant-mobile 回归测试；Android 端用
  `android/amd64 -debug` 构建、API 34 x86_64 模拟器（390×844dp，host GPU）逐项操作。
- 说明：iOS Swift 仍无法在 Windows 编译/运行，相关结论是静态审查；Android 真机 / 多厂商 ROM
  未覆盖。

## 2. 已修复问题（附回归测试与 Android 验证）

| # | 严重度 | 问题 | 修复 | 回归测试 | Android 验证 |
| --- | --- | --- | --- | --- | --- |
| 1 | 高 | **ID 序号重启回退**：`seq = len(Checkins)+len(Reminders)+1` 未扫描已有自定义主题，也不持久化；空状态建主题 → 重启再建得到同一个 `theme-N`，报「主题 ID 重复」；打卡 ID 可能静默重号，编辑/删除命中错误记录 | `model.go` 新增 `idSeqOf/maxIDSeq` 扫描全部打卡/提醒/自定义主题的数字尾号；构造与恢复演示数据用 `maxIDSeq`；`newID` 循环跳过已有 ID；`SaveNewTheme` 编辑分支不再无谓消耗新 ID | `TestIDSequenceSurvivesReloadAndDeletes`（空状态建主题→重启再建→删除后重启再建；混合旧 ID 的 seq 推进） | 建 Yoga（`theme-400`）→ 加 21:00 提醒 → 杀进程重启 → 再建 Read2 成功且 ID `theme-402`；排序后 JSON 顺序与 ID 均正确 |
| 2 | 高 | **同步在途丢更新**：`systemScheduleSync` 见 `syncPending` 直接 return，不记 dirty；首轮同步未完成时暂停/删除/新增提醒，完成后系统仍是旧规则快照，提示却显示旧数量 | 新增 `syncDirty`；在途时置位；tick 读到完成结果且 dirty 时**不展示旧结果**，立即用最新 `a.systemRules()` 补跑；补跑成功后才显示最终「已同步 N 条」 | `TestHabitSystemReminderSyncCoalescesLatestRules`（gate 卡住首轮 → 暂停 water → 放行 → 断言最后一次规则只有 r1、提示 1 条） | 由同一套逻辑覆盖；模拟器实测暂停/恢复、删除/新增提醒后闹钟数量与界面一致 |
| 3 | 高 | **精确闹钟被撤销后不重排**：只在 denied→allowed 重同步；Android 在用户关闭「闹钟和提醒」权限时会取消精确闹钟，此时应用只把 UI 改为未开启，提醒可能一条都不响 | 精确权限只要从已知状态变化（denied↔allowed）就 `needSync`；首次 `unknown→denied/allowed` 不额外同步（首轮已按实际权限排） | `TestHabitSystemReminderExactRevokedResync`（denied→allowed→denied 三次同步） | 在系统设置关闭精确权限 → 返回应用：卡片变「未开启」，**5 条闹钟以非精确形式重排**（`window=+1h0m flags=0x20`）；再经「去开启」恢复后回到 5 条精确（`window=0 exactAllowReason=permission flags=0x5`） |
| 4 | 中 | **编辑自定义主题不重新同步**：系统通知文案缓存了主题名/目标/单位；改名或改目标后已排通知仍是旧文案 | `SaveNewTheme` 编辑成功分支 `commit()` 后调用 `systemScheduleSync()` | `TestHabitThemeEditResyncsSystemRules`（Yoga 15 → Yoga Pro 16，断言 title/body 更新） | 编辑 Yoga→Yoga_Pro、目标 16、青色并保存；`shared_prefs/habit_reminders_rules.xml` 的 r-401 标题/正文立即变为「小步打卡 · Yoga_Pro」「目标 16 min」，21:00 提醒保留 |
| 5 | 中 | **排序主题后趋势选中漂移**：`trendTheme` 存索引，`MoveCustomTheme` 只交换切片；当前选中自定义主题被移动/被其它主题挤位后趋势静默变成相邻主题，`chartSel` 还指向旧序列 | 排序前记录选中主题 ID，交换后按 ID 找回新索引；索引变化时清 `chartSel`。删除主题 `askDeleteTheme`、恢复演示、清空打卡也清 `chartSel` | `TestHabitTrendStateAfterThemeMutation`（排序、删除选中、恢复演示、清空打卡） | 趋势选中 Read2（索引 6）→ 到主题页下移 Read2 → 回趋势仍显示「Read2 · 最近 12 个月」/空态（未变成 Yoga_Pro），且无残留选点 |
| 6 | 中 | **补记主题列表陈旧**：`pickThemeSheet` 的 `Dynamic` 只依赖 `pickDate`；关闭后增删主题、对同一天再次打开 `pickDate` 未变 → 仍是旧 actions（新主题选不到、已删主题还在） | `Dynamic` 回调开头显式 `_ = a.dataRev.Get()` 登记依赖 | `TestHabitPickThemeSheetRefreshesAfterThemeChanges` | 12月19日打开补记（列表有 Read2/Yoga_Pro）→ 关闭 → 删除 Read2 → 同日再开：列表只剩已存在主题，Read2 消失 |
| 7 | 中 | **通知授权请求失败卡 pending**：请求异常时 `busy` 清了但 `notifPerm` 停在 `pending`，界面只剩「等待授权…」，没有重试入口 | 新增 `notifPrev`，请求前记录原状态；失败时恢复原状态并显示错误提示；`preserveNote` 让该提示不被在途同步旧结果冲掉 | `TestHabitSystemReminderRequestFailureRestoresRetry`（失败→恢复「允许通知」→重试成功） | 真机授权弹窗「Allow 小步打卡…」→ 点 Allow，`POST_NOTIFICATIONS: granted=true`，卡片自动变「已允许」 |
| 8 | 中 | **探测 / 请求 / 打开设置可永久卡住**：原生调用阻塞或 panic 时 `probePending` / `busy` / `opRunning` 不恢复，权限卡与设置按钮永久失效 | `probeTimeout=3s`、`requestTimeout=3m`、`opTimeout=10s`（测试可调小）；内层 goroutine + select 超时 + recover；probe 失败后 10s 退避；`probeEpoch` 丢弃授权/设置操作前启动的旧探测结果；`defer` 清 `probePending` | `TestHabitSystemReminderProbeTimeoutRecovers`（阻塞 permCheck 60ms → 超时复位 → 手动重新检查恢复） | 「重新检查」在探测后退避时仍立即生效；真机权限全流程无卡死 |
| 9 | 中 | 每 2 秒无条件做两次原生权限桥接（全天约 8.6 万次），与是否显示权限卡无关 | 仅主题页可见（`tab==3`）或手动「重新检查」时探测；手动检查清退避并强制 probe；其余页签仅运行提醒 / 同步状态机 | 既有 30 项 + 新增回归全部通过 | 权限卡自动刷新、返回自动重同步在主题页仍即时；其他页签不探测 |
| 10 | 低 | 跨午夜不刷新：页面只在 `dataRev` 变化时用 `now()` 取日期，整夜打开后仍显示昨天 | `HabitApp.uiDay`；`CheckReminders(now)` 发现日期变化即 `bumpData()` | `TestHabitMidnightRefresh`（切到 12月21日 09:00 后今日页日期刷新、旧日期消失） | 未专门等跨午夜（自动化覆盖）；`CheckReminders` 为桌面/手机共用路径 |
| 11 | 低 | Kotlin `loadRules` 不校验字段（损坏/旧数据按「每天 00:00」误排）；`onReceive` 发通知异常会跳过下次续排；缺 TIME_SET / TIMEZONE_CHANGED 重排；BootReceiver `exported=true` 暴露面过大 | `loadRules` 与 `sync` 同样校验 kind/hour/minute/weekday/day；`onReceive` 用 try/catch/finally 保证 `scheduleNext`；BootReceiver 加 TIME_SET + TIMEZONE_CHANGED，`exported=false` | 通过插件编译、APK 实测 | `adb install -r` 前后闹钟 5→5（MY_PACKAGE_REPLACED 仍送达非导出 Receiver）；`adb reboot` 后系统启动 `HabitReminderBootReceiver`，约 1 分钟后 5 条闹钟恢复为精确（`window=0 flags=0x5`）；`dumpsys package` 显示 BootReceiver filter 已含新 action |
| 12 | 高（ant-mobile） | **Dialog/Modal/ActionSheet 是伪模态**：仅标 `RoleDialog`，未 `.Modal()`，焦点仍在背景、Tab 能逃出弹层、读屏能读背景 | `Popup` 的 Overlay 内容包一层全屏 `Column.Fill.Modal()`；Dialog / Modal / ActionSheet / 底部面板全部经 Popup 受益 | `TestPopupModalFocusTrapAndRestore`（打开→焦点进入→Tab 5 轮不出弹层→Esc 关闭→焦点回到触发按钮）；ant-mobile 全量 238 测试通过 | 重新打包后的 APK 上，通知权限弹窗、补记 ActionSheet、删除确认框、编辑/提醒底部面板全部正常打开/操作/关闭（弹窗与底部面板均走新 Modal 层） |
| 13 | 中（ant-mobile） | Stepper 输入框的 ↑↓/Home/End 未过滤修饰键，Shift/Ctrl/Alt 组合被劫持为步进/跳边界 | `if cfg.disabled || k.Mods != 0 { return false }` | `TestStepperModifiedKeysDoNotStep`（Shift+Home、Ctrl+End、Alt+Down、Shift+Up 均不改值；裸键仍生效） | 仅 Tester 覆盖（habit 的 Stepper 在模拟器上验证了裸点击 / 输入取值） |
| 14 | 中（ant-mobile） | CalendarPickerView 仅设置远期 minDate（未设 maxDate）时，默认上限早于下限 → `minM=maxM` 把范围塌缩到被全部禁用的默认月份 | 未设 maxDate 且默认 maxM 早于 minM 时，将 maxM 设为 `minM+6 月` | `TestCalendarPickerViewFarMinDate`（minDate 起月份可见、minDate 当天可选） | 未在 habit 使用 CalendarPickerView（habit 为自绘月历），仅 Tester 回归 |

### 其他质量整理

- `armReminders` 注释「每 10 秒」更正为 2 秒；`NextReminderAt` 注释明确「不早于 now 的整分钟、
  当前分钟已过则下一次；原生到点续排严格 > now」，避免误导。
- Kotlin `nextTrigger` 注释同步写明严格大于 now。
- `SaveNewTheme` 仅创建分支才生成新 ID（原编辑分支也会 `newID` 空耗序号）。
- 系统提醒错误路径使用 `log.Printf` 记录探测/请求失败原因，便于 `adb logcat` 诊断。

## 3. 审查发现但未在本轮修复（ backlog / 需平台验证）

以下为经代码证实的真实问题或风险，受本轮范围（Android 可验证、无 macOS）限制未改，建议后续处理：

1. **iOS 60 条上限按「请求数」截断，且 Go 丢弃原生 `scheduled` 计数**（高，iOS）：
   `HabitReminderPlugin.swift` 先 `rules.prefix(60)`，月度 29–31 日每条展开最多 12 个请求，达到 60 后
   后续整条规则被丢弃；Go `Sync` 传 `nil` reply、`systemRunSync` 用 `len(rules)`，UI 仍显示全部
   已同步。Android 单条 `scheduleNext` 失败时同样只减少原生 count 而 UI 不知情。建议 `Sync` 返回
   `(requests, rulesScheduled)`，iOS 全局按首次触发时间取最前 60 条，UI 对 `rulesScheduled < len(rules)`
   显示「仅排入 X/Y」。
   **【2026-12-21 更新】**已修：`Sync` 返回 `SyncResult{Requests, RulesScheduled, Complete}`，iOS / Android
   均回报实际排入量，Go 权限卡显示「部分同步：…至少覆盖 X/Y…」；iOS 不再先 `prefix(60)` 丢规则而是逐条
   排入到 60 上限并标记未完整。仍保留的边界：iOS 按 rules 数组顺序消耗 60 条额度（未按首次触发时间重排），
   见 §8。
2. **iOS 异步 sync 超时后并发交错**（中）：8s 超时后 Go 可再次发起 sync，旧回调仍可能在
   `getPending → remove → add` 之间交错；需 generation token / 串行队列，只允许最新一次生效。
   **【2026-12-21 更新】**Go 侧已改为 single-flight + `SyncContext` 等待原生真正 completion（超时只提示、
   不释放 in-flight），不再因 8s 阈值从 Go 发起第二个并发 sync；Swift 代码本身仍未加 generation token，
   属于防御性残留（若宿主层未来提前返回仍可能交错）。
3. **iOS 月度 29–31 日只预排未来 12 个月**：超过约 11–12 个月不打开应用，月末提醒会停止；属 64 条
   pending 上限下的已知边界，建议文档/UI 明示。
4. **DST 切换日 02:xx 两端不一致**（中）：Go `time.Date` 与 Java `Calendar` 对不存在/重复本地时间
   的解析不同（如 America/New_York 2027-03-14 02:30），原生排程与 UI「下次」差 1 小时。建议由 Go
   计算 `nextAt` 下发给原生，或两端显式同一 gap/overlap 规则。Android 端未在本时区模拟器验证。
   **【2026-12-21 更新】**春跳 gap 已统一为「跳过该日」：Go `NextReminderAt` 校验 `time.Date` 规范化后的
   年月日 / 时 / 分，不匹配（如 02:30→01:30）则跳过；Kotlin `nextTrigger` 同样校验 `HOUR_OF_DAY/MINUTE`
   不匹配（Java 21 实测 02:30→03:30）即跳过，UI 预览与 Android 排程一致。秋回重复小时仍保留策略差异：
   Go 取较早一次（EDT），Java `Calendar` 取较晚一次（EST），墙上时间标签相同但 Android 原生触发可能晚
   约 1 小时（已在 README / §8 记录，未在设备实测春跳 / 秋回）。
5. **iOS 使用 `Calendar.current`**：用户启用替代日历（非公历）时月度 day/month 与 Go 的公历语义
   不一致；建议显式 `.gregorian` + 当前时区并设置 `DateComponents.calendar/timeZone`。
6. **通知权限不在提醒开启流程中自动请求**（中/UX）：首次安装后用户若从未进主题页，可添加并
   「开启」提醒、系统闹钟也已排好，但到点因未授权而被静默跳过。可在首次开启提醒时自动请求，或
   在提醒编辑面板显示明显「未允许通知」提示。
7. **Tabs / CapsuleTabs / JumboTabs / Segmented / Cascader 页签缺少 roving tabindex**（高 a11y）：
   容器只有 `RoleTabList` 没有 `FocusGroup`；方向键以已选索引而非当前焦点索引计算；无 Home/End。
   同时 `TabsContent` 等面板没有 Label / tab.Controls 关联；Calendar 每个可选日期都是 Tab stop，
   Home/End 遇 min/max 禁用时不回退到首个合法可选日；RadioGroup 缺 roving；Checkbox
   `indeterminate` 未暴露 `AccessMixed`；纯图标 NavBar 返回按钮空名；空标题 Modal 正文同时作为
   Label / Description 重复朗读。以上均为 ant-mobile 可访问性语义缺口，不影响本轮 habit 触摸主路径。
8. **gallery-mobile 暗色「回归测试」只断言标题存在与出帧**：不能检出颜色/对比度回归，建议至少
   采样背景断言或纳入 golden。
9. **Android 前台会同时出现系统横幅/通知与应用内提示条**：Go 侧仅避免再发本地即时通知，原生
   Alarm 到点仍会展示系统通知；若产品要求前台仅应用内提示，需要原生前台检测或 Go 不再设提示条。
10. **提醒条数无上限**：Android `sync` / `rescheduleAll` 在主线程 O(N) 次 PendingIntent 操作，iOS 60
    条截断；建议 UI/模型加合理上限（如 100）并显示截断提示。

## 4. 本轮 Android 全功能验收（修复后 APK）

APK：最终 2026-12-20 20:56:20 构建，33,741,233 字节，`com.lishuangquan.xiaobuhabit` 1.0.0，debug，
x86_64，minSdk 26 / targetSdk 36（全功能在 20:07:55 构建上实测；之后仅一处 lint 清理
`var st`，20:56 最终构建重新安装、启动、校验 5 条闹钟保留。两次构建字节数相同）。
设备 `habit_api34`（Android 14 x86_64），624×1350 @240dpi
（390×844dp），Emulator 37.4.4 `-gpu host`。安装后各步骤实拍存于
`.mygopreview/review2-*.png`，提交时择要纳入 `habit-mobile/screenshots/`（见 §5）。

### 4.1 首次启动与今日 / 打卡

- 冷启动（wipe 后）：今日页正常；演示数据 4 次今日打卡、2/6 完成、17 天连续；6 个主题 / 5 条已开启
  提醒。深浅切换：从今日页底部切暗色 → 整页 token 正确，杀进程重启后仍为暗色（`Dark` 落盘）。
- **今日打卡新增**（在修复前同代码构建 19:20 验证；修复后补记新增使用同一 sheet 再次验证）：
  减肥 打卡 → 面板默认今天、19:18、数值 300、目标提示；备注输入 `emu_checkin`（软键盘弹出后
  `保存打卡` 可点）；保存后 今日打卡 4→5、完成主题 2→3、减肥 300/300 已达标 / 连续 1 天。
- **编辑**：今日记录 → 编辑「减肥 19:18」→ 面板带入原值，标题「保存修改」、后一天禁用；数值
  减少 300→299（预览「距离目标还差 1 千卡」），备注追加 `_v2`；保存后记录为 `299 千卡 /
  emu_checkin_v2`，进度回到 299/300。
- **删除**：点删除 → 确认框「确定删除这条「减肥」打卡（299 千卡）吗？删除后不可恢复。」；
  先「取消」保留记录，再「确认」后记录消失、今日打卡回到 4 次、减肥 0/300。
- **清空 / 恢复**：主题页底部「清空打卡」→ 确认（提醒保留）→ 主题页「当前共 0 条打卡记录、
  7 条提醒」，今日页 0 次、空态；「恢复演示数据」→ 确认 → 398 条记录 / 6 条提醒 / 6 个主题 /
  自定义 0，今日恢复 4 次，系统闹钟同步回 5 条。屏幕键盘、Stepper 点按、保存 / 编辑 / 删除弹窗
  在 Modal 改造后均正常。

### 4.2 自定义主题：创建、编辑、删除、排序、重启

- 新建：名称 `Yoga`、说明 `Daily_yoga`、单位 `min`、目标 20、图标「心愿」、粉色 → 创建成功；
  7 个主题 / 自定义 1 / 12，卡片显示 0/20 min、无提醒。
- 添加提醒：Yoga → 添加提醒（默认每天 21:00）→ 保存；卡片出现「每天 21:00 / 下次：今天 21:00」，
  系统同步 6 条；`dumpsys alarm` 出现 21:00 闹钟。
- 编辑：编辑主题 → 预填 Yoga / Daily_yoga / min / 20 / 心愿 / 粉色；名称追加 `_Pro`（Yoga_Pro）、
  目标减到 16、颜色改青色 → 保存修改：卡片立即变 Yoga_Pro / 目标 16 min / 青色；提醒 21:00 保留；
  **系统 prefs 中该规则 title/body 同步为 Yoga_Pro / 目标 16 min**（问题 4 修复实测）。
- 杀进程重启（后台收到 20:22 通知后重新打开）→ 再建 `Read2`（阅读 / 绿 / 20 pg）：**成功**，
  自定义 2/12；JSON ID 为 `theme-400`（Yoga_Pro）与 `theme-402`（Read2）不冲突（问题 1 修复实测）。
- 排序：初始 [Yoga_Pro, Read2]；Yoga_Pro 上移禁用、下移可用；点「下移主题：Yoga_Pro」→ Toast
  「已下移主题」，顺序变 [Read2, Yoga_Pro]，上移/下移禁用态互换，JSON 顺序一致；后续选着 Read2
  再把它下移 → 顺序 [Yoga_Pro, Read2]，趋势页仍选中 Read2（问题 5 修复实测）。
- 删除：删除 Read2 → 确认框「它的 1 条打卡记录和 0 条提醒也会一并删除」→ 确认后自定义 1、
  本月 72→71 次、7→6 个主题，19 日 Read2 记录被级联删除；同日补记列表不再出现 Read2
  （问题 6 修复实测）。

### 4.3 提醒：编辑、新增、每月 31 日钳制、测试通知、暂停/恢复、删除

- 编辑学习：20:00 → 分钟 +22 → 预览「将在『每天 20:22』提醒你」→ 保存：行显示「每天 20:22 /
  下次：今天 20:22」，`dumpsys alarm` 立刻出现 `2026-12-20 20:22:00.000 window=0
  exactAllowReason=permission flags=0x5`。
- 新增每月：减肥 → 添加提醒 → 重复方式「每月」→ 日 20→31（11 次 +）→ 预览「将在『每月 31 日
  21:00』提醒你」→ 保存：提醒（2）、`每月 31 日 21:00`、下次：`12月31日 21:00`；系统闹钟出现
  `2026-12-31 21:00:00.000` 精确闹钟（月长钳制由 Go 预览与 Kotlin 下次触发共同保证）。
- 发送测试提醒：面板「发送测试提醒」→ 通知栏/dumpsys 出现 `小步打卡 · 测试提醒`
  「「减肥」每天 21:00：今天的 减肥 目标 300 千卡，别忘了记录。」。
- 暂停 / 恢复（每月 31 日）：关 → 12/31 闹钟从 dumpsys 消失；开 → 重新出现，总闹钟回到 6。
- 删除该提醒 → 确认「确定删除提醒『每月 31 日 21:00』吗？」→ 确认后提醒（1）、12/31 闹钟消失，
  总数回到 5。
- 既有每周一 07:30（减肥）、每月 1 日 08:00（跑步）等种子提醒在列表中显示正确、对应精确闹钟存在；
  weekly 的新增/选择器由既有 UI 自动化覆盖，未在模拟器单独新建一条 weekly（说明见 §6）。

### 4.4 系统通知权限、精确闹钟与后台送达

- 新装（wipe 后）权限卡：通知「未授权」+「允许通知」；精确闹钟「未开启」+「去开启」；已同步 5 条。
- 点「允许通知」→ 系统真实权限弹窗「Allow 小步打卡 to send you notifications?」→ 点 Allow：
  `POST_NOTIFICATIONS: granted=true`，卡片自动变「已允许」，按钮消失（问题 7 的 Request 正常路径）。
- 点「开启精确闹钟权限」→ 系统 Alarms & reminders（小步打卡）→ 打开开关 → 返回：`appops
  SCHEDULE_EXACT_ALARM: allow`，卡片自动「已允许」，自动重同步，5 条闹钟全部变为
  `window=0 exactAllowReason=permission flags=0x5`（时间 07:30 / 09:00 / 15:00 / 20:00 /
  2027-01-01 08:00）。
- **后台到点**：学习提醒设为 20:22 后按 Home → `am kill`（pidof 为空、前台 Launcher），20:22 闹钟
  仍在；到点系统通知栏出现「小步打卡 · 学习」/「到点啦！今天的「学习」目标 60 分钟，去打个卡吧。」
  （`dumpsys notification`: pkg=com.lishuangquan.xiaobuhabit，id=-1557318318，importance=4；
  同时保留 20:13 的测试提醒），下一闹钟重排为 `2026-12-21 20:22:00.000 window=0 … flags=0x5`。
  重新打开应用回到今日页，数据仍为 4 次 / 2/6 / 17 天；主题页学习提醒显示「每天 20:22 / 下次：
  明天 20:22」的持久化状态（21:00 Yoga 提醒也保留）。
- **运行时撤销精确权限**（问题 3 修复实测）：在系统设置关闭「闹钟和提醒」→ 返回应用：`Uid mode
  deny`，卡片变「未开启」+「开启精确闹钟权限」，总闹钟仍 5 条但全部变为 `window=+1h0m0s
  flags=0x20` 的非精确兜底（不再是一条都没有）。
- **再次授权**：点卡片「去开启」→ 打开开关 → 返回：`Uid mode allow`，自动重同步回 5 条
  `window=0 exactAllowReason=permission flags=0x5`。
- **覆盖安装恢复**：`adb install -r` 新 APK：安装前 5 条、安装后 5 条（MY_PACKAGE_REPLACED 仍送达
  `exported=false` 的 BootReceiver），顺序/时间保持。
- **重启恢复**：`adb reboot` 后（系统广播在冷启动后会延迟）约 1 分钟时 `Start proc
  com.lishuangquan.xiaobuhabit for broadcast {…HabitReminderBootReceiver}`，随后 5 条闹钟恢复，
  且为精确（`window=0 exactAllowReason=permission flags=0x5`，07:30 / 09:00 / 15:00 / 20:00 /
  2027-01-01 08:00）；`Uid mode SCHEDULE_EXACT_ALARM: allow` 本次重启后保持。特别说明：`exported=false`
  的 Receiver 仍能收到系统 BOOT_COMPLETED，实测成立，但系统投递可能晚于 boot_completed 数十秒。

### 4.5 趋势页

- 天（默认）：点按曲线周四附近 → 选中点环形高亮 + 竖线 + 读数条「12月17日 周四 · 75 分钟 ·
  打卡 1 次」+「清除选点」；`input keyevent 21`（DPAD ←）→ 读数切到「12月16日 周三」，
  下方峰值说明同步更新；点「清除选点」→ 恢复提示条，无选中读数。
- 月：点「月」→「学习 · 最近 30 天」、按天汇总；年：点「年」→「学习 · 最近 12 个月」、
  统计格出现「月均」、按月汇总；切范围均清空选点。
- 自定义空态：选中 Read2（自定义，无记录）→「Read2 · 最近 12 个月」+ 空态「最近 12 个月还没有
  Read2 打卡记录，去打个卡吧」+ 说明卡；排序后选中项仍为 Read2（见 4.2）。
- 键盘：`←/→/Home/End/Esc/Enter` 逻辑由 `TestHabitTrendChartSelection` 覆盖；模拟器实测点按、
  DPAD 左键、清除、Tabs/Segmented 切换。

### 4.6 日历页

- 月历 2026 年 12 月：71 次打卡 / 6 个主题（当时数据）；日期格显示主题名 + `+N`，选中日期
  详情显示条数、记录、编辑/删除按钮；点击 12月19日 切换选中；「下个月」→ 2027年1月（1月1日
  可点、无打卡），「上个月」回 2026年12月。
- 补记：选中 12月19日 →「补记：12月19日 周六」→ ActionSheet 列出 8 个主题（含自定义
  Yoga_Pro / Read2）→ 选 Read2 → 打卡面板「补记 · 12月19日 周六」、默认 09:00 / 20 pg →
  保存：本月 72 次打卡 / 7 个主题，19 日格出现 Read2、「共 5 条打卡记录」，JSON 与界面一致。
- 打开过补记列表 → 删除 Read2 → 同日再次打开补记：Read2 消失（问题 6 修复实测）。
- 删除自定义主题级联：删除 Read2 后 19 日恢复 4 条 / 本月 71 次 / 6 个主题（见 4.2）。
- 日历记录的编辑 / 删除入口与今日页共用同一面板/确认框；本轮在今日页完整验证，日历详情中
  「编辑打卡：…」「删除打卡：…」按钮可见并可点（`ui.xml` 验证）。

### 4.7 其他

- **数据管理**：清空打卡 / 恢复演示数据均通过 UI 确认并验证结果（见 4.1）。
- **持久化**：进程被 `am kill`、`adb install -r`、`adb reboot` 后，自定义主题 / 记录 / 提醒 /
  权限状态 / 暗色设置保持；`theme-400`、`r-401` 等 ID 无回退。
- **稳定性**：修复后 APK 全程无 `writes a signal`、无 `FATAL` / panic / ANR；冷启动 wipe 后曾出现
  一次系统进程 ANR（非本应用），点 Wait 后正常。

## 5. 本轮新增 / 更新的实拍与文档

- 新增 8 张模拟器实拍（修复后 APK，已提交到 `habit-mobile/screenshots/`）：
  `android-r5-notif-dialog.png`（系统授权弹窗 + 等待授权）、`android-r5-exact-revoked.png`
  （运行时撤销精确权限后的权限卡）、`android-r5-bg-notification.png`（后台到点通知）、
  `android-r5-custom-sorted.png`（自定义主题排序）、`android-r5-custom-edited.png`（编辑主题后的
  卡片/系统文案）、`android-r5-trend-selected.png`（曲线选点读数）、`android-r5-picker.png`
  （含自定义主题的补记列表）、`android-r5-calendar.png`（补记保存后日历明细）。截至 Round 5
  仓库截图共 32 张（Tester 15 + Android R4 9 + Android R5 8）；Round 6 严格使用 ant-mobile
  重构后 Tester 15 张已刷新、新增 Round 6 Android 实拍 8 张（共 40 张），Android R4/R5 实拍
  保留为历史证据（见 19 号文档 §6）；详见 `habit-mobile/README.md`。
- 同步更新 `habit-mobile/README.md` 的测试数量、Android 章节与本轮修复/验证摘要；
  Round 4 设计记录保留在 17 号文档，本轮审查与修复细节以本文件为准。

## 6. 已知未在 Android 实测的项目与边界

- **iOS**：无 Xcode，Swift 插件未编译/未真机验证；第 3 节 iOS backlog 均基于静态审查。
- **weekly 新建**：种子 weekly 与编辑/列表显示在模拟器验证；新增一条 weekly 的选择器流程由
  `TestHabitReminderFlow` 等自动化覆盖，未在模拟器逐步新建。
- **通知权限拒绝→设置→返回**：上一轮已在模拟器验证；本轮验证了系统弹窗 Allow 路径与自动化
  denied→open settings 路径，未在修复后 APK 再走一遍拒绝路径。
- **时区 / 手动改时间**：Kotlin 已加 TIME_SET / TIMEZONE_CHANGED 重排，未在模拟器实际切时区验证。
- **Doze / 厂商省电**：未强制进入 Doze 或真机 OEM 测试；精确闹钟在模拟器上验证 `setExactAndAllowWhileIdle`；
  非精确兜底 `window=+1h` 表示系统可延后，权限卡文案已提示。
- **跨午夜**：由自动化 `TestHabitMidnightRefresh` 覆盖，未在模拟器等待过夜。
- **Tabs roving 等 ant-mobile backlog**：未修复，见第 3 节第 7 条。

## 7. 验证命令与结果（提交前最终一次）

- `gofmt -l ant-mobile habit-mobile`：空。
- `go test ./habit-mobile -count=1`：40 项（含 1 项截图测试，默认 skip）全部通过；本轮新增 9 个
  regression 测试。
- `go test ./ant-mobile -count=1`：238 项全部通过；本轮新增 3 个回归测试。
- 全仓 `go test ./... -count=1`、`go vet ./...`、`go run ./internal/check`、`mygo vet .`、
  `golangci-lint run`、`go test ./gallery -run TestGalleryBaselines`、`apidiff`（无
  Incompatible changes）——提交前结果见提交说明/最终回复。
- Android：`mygo build -platform android/amd64 -debug -o .mygopreview/android-debug ./habit-mobile`
  （最终 20:56:20，33,741,233 字节；全功能实测于 20:07:55 同字节数构建）；`aapt2 dump xmltree`
  确认 BootReceiver `exported=false` 且 filter 含 BOOT_COMPLETED / MY_PACKAGE_REPLACED / TIME_SET /
  TIMEZONE_CHANGED。最终构建安装后 5 条闹钟保留，启动日志正常、无 `writes a signal`。

## 8. 后续修复（2026-12-21，Round 7 审查修复）

task-3 的只读审查结论已落地；本节记录对第 3 节 backlog 的更新与新增修复（细节见 `habit-mobile/README.md`）：

- **LastFired 校验**：`LoadState` 拒绝格式坏的 `lastFired` 值为语义损坏（备份 → 回退演示），并按当前
  本地时钟把超前超过 2 个日历日的未来值视为损坏（`NewHabitApp` 通过 `loadStateAt` 用注入时钟）；孤儿提醒键清理；`AddReminder` 清理同 ID
  陈旧键；`maxIDSeq` 扫描 `lastFired` 键；`DueReminders` 对损坏 / 远未来值不再永久压制触发（2 天内超前
  的时钟回拨仍去重）。
- **AddCheckin 重复 ID**：与 `AddReminder` / `LoadState` 一致，拒绝重复 ID。
- **DST gap（Go + Kotlin）**：`NextReminderAt` / `nextTrigger` 跳过被规范化的春跳不存在时刻；秋回策略
  差异记录在 README「已知边界」。**H3 打卡**：`SaveCheckin` 对本地不存在的墙上时间明确报错并保留面板。
- **系统同步 panic 恢复**：`systemRunSync` 经 `callSyncSafely` recover，panic 转为失败提示并清理
  `syncPending`，可重试；与探测 / 授权 / 打开设置的 recover 对齐。
- **Android 提醒身份**：PendingIntent 用完整规则 ID 的 Intent data URI，通知用规则 ID 作 tag、点击通知
  固定共享 PendingIntent，避免 `String.hashCode()` 碰撞互相覆盖 / 误取消（本轮未重新打包 / 模拟器实测，静态核对）。
- **Android 升级清理旧 identity**（二轮复核）：旧构建的 PendingIntent 没有 data URI；升级后首次
  `sync` / `cancelAlarm` / `scheduleNext` 现在同时按旧 identity（无 data、同 requestCode）查找并
  取消遗留闹钟，避免已改时间 / 暂停的规则在旧时间再响一次。仍属静态核对（未在设备重装实测）。
- **日历相邻月 Enter/Space 焦点**（原 H5）：`ant-mobile.Calendar` 在 Enter/Space 切月前设置 `pendingTarget`
  （与跨月方向键同一延迟聚焦路径）；habit 的 `view_calendar.go` 不再在选中日时 `bumpData` / 在页面根读取
  `selDay`，明细独立 `Dynamic`，Calendar 实例跨选中存活。`review_regression_test.go` 新增
  `TestHabitCalendarAdjacentMonthEnterFocus` 与同月 `TestHabitCalendarSameMonthEnterKeepsFocus` 回归。
- 测试计数以 `habit-mobile/README.md` 与 `docs/design/17-habit-mobile.md` 文首「当前」为准。
