package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo/plugins/permissionflow"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	antmobile "github.com/lishuangquan1987/mygo-antdesign/v2/ant-mobile"
	habitreminder "github.com/lishuangquan1987/mygo-antdesign/v2/habit-mobile/reminderplugin"
)

// systemReminderState 汇集系统级后台提醒（Android AlarmManager / iOS 本地通知）
// 与权限流程（permissionflow）。所有函数字段都可在测试中替换为假实现，
// 因此权限 UI 与同步逻辑在桌面 ui.Tester 上也能验证。
type systemReminderState struct {
	supported   bool
	exactNeeded bool // Android 12+ 的精确闹钟权限

	permCheck   func(permissionflow.Permission) (permissionflow.Status, error)
	permRequest func(context.Context, permissionflow.Permission) (permissionflow.Status, error)
	permOpen    func(permissionflow.Permission) error

	exactAllowedFn func(context.Context) (bool, error)
	exactOpenFn    func(context.Context) error
	syncFn         func(context.Context, []habitreminder.Rule) error

	notifPerm *ui.Signal[string] // granted / notdetermined / denied / unknown / pending
	exactPerm *ui.Signal[string] // allowed / denied / unknown
	busy      *ui.Signal[bool]
	note      *ui.Signal[string] // 同步结果 / 授权提示

	booted      bool
	syncStarted bool
	mu          sync.Mutex

	permDone   bool
	permResult permissionflow.Status
	permErr    string

	probePending  bool
	probeHave     bool
	probeNotif    permissionflow.Status
	probeNotifErr string
	probeExact    bool
	probeExactErr string

	opRunning bool
	opDone    bool
	opNote    string

	syncPending bool
	syncOK      bool
	syncErr     string
	syncCount   int
	syncNoteKey string // 已显示的同步结果签名，避免重复覆盖操作提示
}

// newSystemReminderState 按当前平台能力构造默认状态：手机上接真实插件与
// permissionflow，桌面 / WASM 上明确标为 unsupported。
func newSystemReminderState() *systemReminderState {
	s := &systemReminderState{
		supported:   habitreminder.Available(),
		exactNeeded: habitreminder.NeedsExactAlarmPermission(),
		notifPerm:   ui.NewSignal("unsupported"),
		exactPerm:   ui.NewSignal("allowed"),
		busy:        ui.NewSignal(false),
		note:        ui.NewSignal(""),
	}
	if s.supported {
		s.permCheck = permissionflow.Check
		s.permRequest = permissionflow.Request
		s.permOpen = permissionflow.OpenSettings
		s.exactAllowedFn = habitreminder.ExactAlarmAllowed
		s.exactOpenFn = habitreminder.OpenExactAlarmSettings
		s.syncFn = habitreminder.SyncContext
		s.notifPerm.Set("notdetermined")
		if s.exactNeeded {
			s.exactPerm.Set("unknown")
		}
	}
	return s
}

func permissionStatusKey(st permissionflow.Status) string {
	switch st {
	case permissionflow.Granted:
		return "granted"
	case permissionflow.Denied:
		return "denied"
	case permissionflow.NotDetermined:
		return "notdetermined"
	default:
		return "unknown"
	}
}

// systemRules 把已开启的提醒装成交给系统的规则（标题 / 正文与系统通知一致）。
func (a *HabitApp) systemRules() []habitreminder.Rule {
	rules := make([]habitreminder.Rule, 0, len(a.data.Reminders))
	for _, r := range a.data.Reminders {
		if !r.Enabled {
			continue
		}
		if _, ok := a.data.Theme(r.ThemeID); !ok {
			continue
		}
		title, body := a.data.ReminderNotification(r)
		rules = append(rules, habitreminder.Rule{
			ID: r.ID, Title: title, Body: body, Kind: r.Kind,
			Hour: r.Hour, Minute: r.Minute, Weekday: r.Weekday, Day: r.Day, Enabled: true,
		})
	}
	return rules
}

// bootSystemReminders 在真实手机应用启动时同步一次系统提醒（只调用一次）。
func (a *HabitApp) bootSystemReminders() {
	s := a.sys
	if s == nil || !s.supported || s.booted {
		return
	}
	// 只在 View 构建期标记；真正写信号 / 启动同步由主线程定时器做，
	// 避免在组件 body 里写信号（MyGo 会在运行时拒绝）。
	s.booted = true
}

// systemScheduleSync 异步把当前已开启的提醒同步给系统。事件回调在主线程，
// 原生调用放 goroutine；结果由主线程的 systemTimerTick 读取并更新界面。
func (a *HabitApp) systemScheduleSync() {
	s := a.sys
	if s == nil || !s.supported || s.syncFn == nil {
		return
	}
	s.mu.Lock()
	if s.syncPending {
		s.mu.Unlock()
		return
	}
	s.syncPending = true
	s.syncNoteKey = ""
	s.mu.Unlock()
	s.note.Set("正在同步系统提醒…")
	rules := a.systemRules()
	go a.systemRunSync(rules)
}

// systemRunSync 实际调用原生同步（也供测试同步调用）。
func (a *HabitApp) systemRunSync(rules []habitreminder.Rule) {
	s := a.sys
	if s == nil || s.syncFn == nil {
		return
	}
	err := s.syncFn(context.Background(), rules)
	s.mu.Lock()
	s.syncPending = false
	if err != nil {
		s.syncErr = err.Error()
		s.syncOK = false
	} else {
		s.syncErr = ""
		s.syncOK = true
		s.syncCount = len(rules)
	}
	s.mu.Unlock()
}

// systemTimerTick 由 armReminders 的 1–2 秒定时器调用：刷新通知 / 精确闹钟权限、
// 读取授权结果与同步结果并更新信号；只有状态变化才重建内容区。
func (a *HabitApp) systemTimerTick() {
	s := a.sys
	if s == nil || !s.supported {
		return
	}
	if s.booted && !s.syncStarted {
		s.syncStarted = true
		a.systemScheduleSync()
	}
	changed := false
	needSync := false

	s.mu.Lock()
	pd, pr, pe := s.permDone, s.permResult, s.permErr
	ph, pn, pne, pa, pae := s.probeHave, s.probeNotif, s.probeNotifErr, s.probeExact, s.probeExactErr
	od, onote := s.opDone, s.opNote
	sp, sok, serr, scount := s.syncPending, s.syncOK, s.syncErr, s.syncCount
	if ph {
		s.probeHave = false
	}
	s.mu.Unlock()

	if pd {
		s.mu.Lock()
		s.permDone = false
		s.mu.Unlock()
		s.busy.Set(false)
		if pe != "" {
			s.note.Set("请求授权失败：" + pe)
			changed = true
		} else {
			if key := permissionStatusKey(pr); key != s.notifPerm.Peek() {
				s.notifPerm.Set(key)
				changed = true
			}
		}
	}
	if ph && !pd {
		if pne == "" && !s.busy.Peek() {
			if key := permissionStatusKey(pn); key != s.notifPerm.Peek() {
				s.notifPerm.Set(key)
				changed = true
			}
		}
		if s.exactNeeded && pae == "" {
			key := "denied"
			if pa {
				key = "allowed"
			}
			if prev := s.exactPerm.Peek(); key != prev {
				s.exactPerm.Set(key)
				changed = true
				if key == "allowed" && prev == "denied" {
					needSync = true
				}
			}
		}
	}
	if od {
		s.mu.Lock()
		s.opDone = false
		s.mu.Unlock()
		s.note.Set(onote)
		changed = true
	}

	// 同步结果只在「结果签名」变化时写入 note：否则每轮 tick 都会把刚打开的
	// 设置提示 / 等待授权提示覆盖成「已同步…」。开始新同步时清空签名（见
	// systemScheduleSync），所以重试同一数量也会再次回显。
	syncKey, wantNote := "", ""
	if !sp {
		switch {
		case serr != "":
			syncKey, wantNote = "err:"+serr, "系统提醒同步失败："+serr+"（可点「重试同步」）"
		case sok:
			syncKey = fmt.Sprintf("ok:%d", scount)
			if scount == 0 {
				wantNote = "已同步：当前没有已开启的提醒"
			} else {
				wantNote = fmt.Sprintf("已同步 %d 条系统提醒", scount)
			}
		}
	}
	if od {
		// 打开系统设置的提示刚显示：把当前同步结果记为已读，不让它立刻被覆盖。
		s.syncNoteKey = syncKey
	} else if syncKey != "" && syncKey != s.syncNoteKey {
		s.syncNoteKey = syncKey
		s.note.Set(wantNote)
		changed = true
	}
	if needSync {
		a.systemScheduleSync()
		changed = true
	}
	// 权限探测也是为了读取系统状态；所有原生查询都放 goroutine（插件调用在
	// 主线程上可能等待 UI 线程回调而卡死），结果由下一轮 tick 消费。
	a.systemStartProbe()
	if changed {
		a.bumpData()
	}
}

// systemStartProbe 在 goroutine 里查询通知权限与精确闹钟权限；结果由下一轮
// systemTimerTick 消费并更新信号。每轮最多一个探测在途。
func (a *HabitApp) systemStartProbe() {
	s := a.sys
	if s == nil || !s.supported {
		return
	}
	s.mu.Lock()
	if s.probePending {
		s.mu.Unlock()
		return
	}
	s.probePending = true
	pc, ea, needExact := s.permCheck, s.exactAllowedFn, s.exactNeeded
	s.mu.Unlock()
	go func() {
		var st permissionflow.Status
		var ne string
		if pc != nil {
			var err error
			st, err = pc(permissionflow.Notifications)
			if err != nil {
				ne = err.Error()
			}
		}
		allowed := true
		var ae string
		if needExact && ea != nil {
			var err error
			allowed, err = ea(context.Background())
			if err != nil {
				ae = err.Error()
			}
		}
		s.mu.Lock()
		s.probeNotif, s.probeNotifErr = st, ne
		s.probeExact, s.probeExactErr = allowed, ae
		s.probeHave = true
		s.probePending = false
		s.mu.Unlock()
	}()
}

// requestNotifPermission 请求系统通知权限（系统弹窗）。原生请求会阻塞，放
// goroutine；结果由 systemTimerTick 读取；期间 busy 防止重复点击。
func (a *HabitApp) requestNotifPermission() {
	s := a.sys
	if s == nil || !s.supported || s.permRequest == nil || s.busy.Peek() {
		return
	}
	s.busy.Set(true)
	s.notifPerm.Set("pending")
	s.note.Set("已向系统请求通知权限，请在系统弹窗中允许")
	s.mu.Lock()
	s.permDone = false
	s.permErr = ""
	s.mu.Unlock()
	req := s.permRequest
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		defer cancel()
		st, err := req(ctx, permissionflow.Notifications)
		s.mu.Lock()
		s.permDone = true
		s.permResult = st
		if err != nil {
			s.permErr = err.Error()
		}
		s.mu.Unlock()
	}()
}

// openNotifSettings 打开系统里本应用的通知设置页（用户拒绝后只能去设置开启）。
func (a *HabitApp) openNotifSettings() {
	s := a.sys
	if s == nil || !s.supported || s.permOpen == nil {
		return
	}
	s.mu.Lock()
	if s.opRunning {
		s.mu.Unlock()
		return
	}
	s.opRunning = true
	fn := s.permOpen
	s.mu.Unlock()
	s.note.Set("正在打开系统通知设置…")
	a.bumpData()
	go func() {
		err := fn(permissionflow.Notifications)
		note := "已打开系统通知设置；开启后返回应用会自动刷新"
		if err != nil {
			note = "打开通知设置失败：" + err.Error()
		}
		s.mu.Lock()
		s.opRunning = false
		s.opDone = true
		s.opNote = note
		s.mu.Unlock()
	}()
}

// openExactAlarmSettings 打开 Android「闹钟和提醒」授权页。
func (a *HabitApp) openExactAlarmSettings() {
	s := a.sys
	if s == nil || !s.supported || s.exactOpenFn == nil {
		return
	}
	s.mu.Lock()
	if s.opRunning {
		s.mu.Unlock()
		return
	}
	s.opRunning = true
	fn := s.exactOpenFn
	s.mu.Unlock()
	s.note.Set("正在打开「闹钟和提醒」设置…")
	a.bumpData()
	go func() {
		err := fn(context.Background())
		note := "已打开「闹钟和提醒」设置；允许后返回应用会自动重新同步"
		if err != nil {
			note = "打开精确闹钟设置失败：" + err.Error()
		}
		s.mu.Lock()
		s.opRunning = false
		s.opDone = true
		s.opNote = note
		s.mu.Unlock()
	}()
}

// retrySystemSync 手动重试同步（同步失败或权限变化后）。
func (a *HabitApp) retrySystemSync() {
	s := a.sys
	if s == nil || !s.supported {
		return
	}
	s.mu.Lock()
	s.syncOK = false
	s.syncErr = ""
	s.mu.Unlock()
	a.systemScheduleSync()
}

// systemPermissionCard 是「主题」页顶部的系统后台提醒权限卡片。
func (a *HabitApp) systemPermissionCard(tok *antmobile.MobileToken) ui.Element {
	sys := a.sys
	card := cardColumn(tok)
	card.Children(func() {
		head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
		head.Children(func() {
			antmobile.Icon(antmobile.IconSoundOutline, antmobile.IconColor(tok.Primary), antmobile.IconSizeDIP(17))
			ui.Text("系统后台提醒").Style(s.FontSize(14), s.FontWeight(700), s.TextColor(tok.Text))
			ui.Box().Style(s.Grow(1))
			if sys == nil || !sys.supported {
				pill("仅应用内", tok.TextSecondary, tok.Border.Alpha(0.5))
			} else {
				pill("系统调度", tok.Success, tok.Success.Alpha(0.12))
			}
		})
		if sys == nil || !sys.supported {
			ui.Text("当前平台不支持系统级后台提醒（Android / iOS 可用）。提醒只在应用运行期间触发，到点显示应用内提示条；桌面仍可发送系统通知。").Style(
				s.FontSize(12), s.TextColor(tok.TextSecondary), s.LineHeight(1.5),
			)
			return
		}
		ui.Text("已开启的提醒会交给系统调度：应用关闭后，到点仍由系统发出通知。请允许通知；Android 还建议开启精确闹钟。").Style(
			s.FontSize(12), s.TextColor(tok.TextSecondary), s.LineHeight(1.5),
		)

		ui.Dynamic(func() {
			st := sys.notifPerm.Get()
			notifRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 2))
			notifRow.Children(func() {
				info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
				info.Children(func() {
					ui.Text("通知权限").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(tok.Text))
					ui.Text("允许后，到点的系统通知才会出现在通知栏。").Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
				})
				switch st {
				case "granted":
					pill("已允许", tok.Success, tok.Success.Alpha(0.12))
				case "pending":
					pill("等待授权…", tok.Primary, tok.Primary.Alpha(0.12))
				case "denied":
					pill("已拒绝", tok.Danger, tok.Danger.Alpha(0.10))
					textButton("打开设置", "打开通知设置", tok.Primary, func() { a.openNotifSettings() })
				default:
					pill("未授权", tok.Warning, tok.Warning.Alpha(0.12))
					textButton("允许通知", "允许通知", tok.Primary, func() { a.requestNotifPermission() })
				}
			})
		})

		if sys.exactNeeded {
			ui.Dynamic(func() {
				allowed := sys.exactPerm.Get() == "allowed"
				exactRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Padding(4, 2))
				exactRow.Children(func() {
					info := ui.Column().Style(s.Grow(1), s.Shrink(1), s.MinWidth(0), s.Gap(2))
					info.Children(func() {
						ui.Text("精确闹钟").Style(s.FontSize(13), s.FontWeight(600), s.TextColor(tok.Text))
						ui.Text("未开启时后台提醒可能被系统延迟；开启「闹钟和提醒」后更准时。").Style(s.FontSize(11), s.TextColor(tok.TextSecondary))
					})
					if allowed {
						pill("已允许", tok.Success, tok.Success.Alpha(0.12))
					} else {
						pill("未开启", tok.Warning, tok.Warning.Alpha(0.12))
						textButton("去开启", "开启精确闹钟权限", tok.Primary, func() { a.openExactAlarmSettings() })
					}
				})
			})
		}

		ui.Dynamic(func() {
			note := sys.note.Get()
			if note == "" {
				return
			}
			failed := strings.HasPrefix(note, "系统提醒同步失败") || strings.HasPrefix(note, "请求授权失败") ||
				strings.HasPrefix(note, "打开通知设置失败") || strings.HasPrefix(note, "打开精确闹钟设置失败")
			color := tok.TextSecondary
			if failed {
				color = tok.Danger
			}
			statusRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(2, 2))
			statusRow.Children(func() {
				antmobile.Icon(antmobile.IconExclamationCircleFill, antmobile.IconColor(color), antmobile.IconSizeDIP(13))
				ui.Text(note).Style(s.FontSize(11), s.TextColor(color), s.LineHeight(1.4))
			})
		})

		actions := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4))
		actions.Children(func() {
			textButton("重新检查", "重新检查系统提醒权限", tok.Primary, func() { a.systemTimerTick() })
			textButton("重试同步", "重新同步系统提醒", tok.TextSecondary, func() { a.retrySystemSync() })
		})
	})
	return card
}
