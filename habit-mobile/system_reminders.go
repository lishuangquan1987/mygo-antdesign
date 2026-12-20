package main

import (
	"context"
	"fmt"
	"log"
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
	notifPrev string             // 请求授权前的通知状态（失败时恢复，避免卡在 pending）

	booted      bool
	syncStarted bool
	mu          sync.Mutex

	// 原生调用可能因系统服务 / 桥接异常而阻塞或 panic；这些超时与退避保证
	// UI 不会永久停在 busy / 等待授权 / 探测中。测试可临时调小。
	probeTimeout   time.Duration
	requestTimeout time.Duration
	opTimeout      time.Duration
	probeBackoff   time.Duration
	probeNext      time.Time
	probeEpoch     int
	forceProbe     bool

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
	syncDirty   bool   // 同步在途时又有变更：完成后必须用最新规则再同步一次
	syncNoteKey string // 已显示的同步结果签名，避免重复覆盖操作提示
}

// newSystemReminderState 按当前平台能力构造默认状态：手机上接真实插件与
// permissionflow，桌面 / WASM 上明确标为 unsupported。
func newSystemReminderState() *systemReminderState {
	s := &systemReminderState{
		supported:      habitreminder.Available(),
		exactNeeded:    habitreminder.NeedsExactAlarmPermission(),
		notifPerm:      ui.NewSignal("unsupported"),
		exactPerm:      ui.NewSignal("allowed"),
		busy:           ui.NewSignal(false),
		note:           ui.NewSignal(""),
		probeTimeout:   3 * time.Second,
		requestTimeout: 3 * time.Minute,
		opTimeout:      10 * time.Second,
		probeBackoff:   10 * time.Second,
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
		// 不丢弃在途同步期间的变更：置 dirty，完成当前快照后由 tick 用最新
		// 规则立即补跑一次。
		s.syncDirty = true
		s.mu.Unlock()
		return
	}
	s.syncPending = true
	s.syncDirty = false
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
	sp, sok, serr, scount, sd := s.syncPending, s.syncOK, s.syncErr, s.syncCount, s.syncDirty
	if ph {
		s.probeHave = false
	}
	s.mu.Unlock()

	preserveNote := false
	if pd {
		s.mu.Lock()
		s.permDone = false
		s.mu.Unlock()
		s.busy.Set(false)
		if pe != "" {
			// 请求异常 / 超时：恢复请求前状态，重新给出可点的权限入口，不能
			// 一直停在「等待授权…」。探测结果可能随后覆盖为真实系统状态。
			prev := s.notifPrev
			if prev == "" || prev == "pending" || prev == "unsupported" {
				prev = "notdetermined"
			}
			if s.notifPerm.Peek() != prev {
				s.notifPerm.Set(prev)
			}
			s.notifPrev = ""
			changed = true
			s.note.Set("请求授权失败：" + pe)
			// 请求失败提示优先于在途同步的旧结果，避免下一轮被「已同步…」冲掉。
			preserveNote = true
		} else {
			if key := permissionStatusKey(pr); key != s.notifPerm.Peek() {
				s.notifPerm.Set(key)
				changed = true
			}
			s.notifPrev = ""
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
				// 允许→拒绝时 Android 会取消已排的精确闹钟，也要按新权限重排
				// （退化为非精确）；首次 unknown→denied/allowed 不额外同步，
				// 首次启动同步已经按当时的实际权限排过。
				if prev != "unknown" && key != prev {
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
	if !sp && !sd {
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
	if od || preserveNote {
		// 打开系统设置 / 请求失败的提示刚显示：把当前同步结果记为已读，不让它立刻被覆盖。
		s.syncNoteKey = syncKey
	} else if !sd && syncKey != "" && syncKey != s.syncNoteKey {
		s.syncNoteKey = syncKey
		s.note.Set(wantNote)
		changed = true
	}
	// sd：刚完成的是旧快照的结果，不展示旧数量；立即用最新规则再同步。
	if needSync || sd {
		a.systemScheduleSync()
		changed = true
	}
	// 权限探测也是为了读取系统状态；所有原生查询都放 goroutine（插件调用在
	// 主线程上可能等待 UI 线程回调而卡死），结果由下一轮 tick 消费。
	// 只有主题页（权限卡）可见时才需要 2 秒轮询；其它页签不做无谓的原生桥接。
	s.mu.Lock()
	force := s.forceProbe
	s.forceProbe = false
	if force {
		s.probeNext = time.Time{}
	}
	s.mu.Unlock()
	if force || a.tab.Peek() == 3 {
		a.systemStartProbe()
	}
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
	if !s.probeNext.IsZero() && time.Now().Before(s.probeNext) {
		s.mu.Unlock()
		return
	}
	timeout := s.probeTimeout
	if timeout <= 0 {
		timeout = 3 * time.Second
	}
	backoff := s.probeBackoff
	s.probePending = true
	epoch := s.probeEpoch
	pc, ea, needExact := s.permCheck, s.exactAllowedFn, s.exactNeeded
	s.mu.Unlock()
	go func() {
		st := permissionflow.Unknown
		ne, ae := "", ""
		allowed := true
		timedOut := false
		defer func() {
			if r := recover(); r != nil {
				msg := fmt.Sprintf("权限检查异常: %v", r)
				if ne == "" {
					ne = msg
				}
				if ae == "" {
					ae = msg
				}
				log.Printf("system reminder probe panic: %v", r)
			}
			s.mu.Lock()
			if epoch == s.probeEpoch {
				s.probeNotif, s.probeNotifErr = st, ne
				s.probeExact, s.probeExactErr = allowed, ae
				s.probeHave = true
				if timedOut && backoff > 0 {
					s.probeNext = time.Now().Add(backoff)
				} else {
					s.probeNext = time.Time{}
				}
			}
			s.probePending = false
			s.mu.Unlock()
		}()
		if pc != nil {
			// permissionflow.Check 没有 context；放进内层 goroutine + 超时选择，
			// 即使原生桥接永久阻塞也不会把 probePending / 权限卡卡死。
			type result struct {
				st  permissionflow.Status
				err error
			}
			ch := make(chan result, 1)
			go func() {
				defer func() {
					if r := recover(); r != nil {
						ch <- result{permissionflow.Unknown, fmt.Errorf("权限检查异常: %v", r)}
					}
				}()
				rst, rerr := pc(permissionflow.Notifications)
				ch <- result{rst, rerr}
			}()
			select {
			case r := <-ch:
				st = r.st
				if r.err != nil {
					ne = r.err.Error()
				}
			case <-time.After(timeout):
				timedOut = true
				ne = "权限检查超时"
			}
		}
		if needExact && ea != nil {
			type result struct {
				ok  bool
				err error
			}
			ch := make(chan result, 1)
			go func() {
				defer func() {
					if r := recover(); r != nil {
						ch <- result{false, fmt.Errorf("精确闹钟权限检查异常: %v", r)}
					}
				}()
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				defer cancel()
				ok, err := ea(ctx)
				ch <- result{ok, err}
			}()
			select {
			case r := <-ch:
				allowed = r.ok
				if r.err != nil {
					ae = r.err.Error()
				}
			case <-time.After(timeout):
				timedOut = true
				allowed = false
				ae = "精确闹钟权限检查超时"
			}
		}
		if ne != "" || ae != "" {
			log.Printf("system reminder probe failed: notif=%q exact=%q", ne, ae)
		}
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
	s.notifPrev = s.notifPerm.Peek()
	s.notifPerm.Set("pending")
	s.note.Set("已向系统请求通知权限，请在系统弹窗中允许")
	s.mu.Lock()
	s.permDone = false
	s.permErr = ""
	s.probeEpoch++
	timeout := s.requestTimeout
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}
	s.mu.Unlock()
	req := s.permRequest
	go func() {
		var st permissionflow.Status
		var err error
		type result struct {
			st  permissionflow.Status
			err error
		}
		ch := make(chan result, 1)
		go func() {
			defer func() {
				if r := recover(); r != nil {
					ch <- result{permissionflow.Unknown, fmt.Errorf("授权请求异常: %v", r)}
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			rst, rerr := req(ctx, permissionflow.Notifications)
			ch <- result{rst, rerr}
		}()
		select {
		case r := <-ch:
			st, err = r.st, r.err
		case <-time.After(timeout):
			st, err = permissionflow.Unknown, fmt.Errorf("授权请求超时")
		}
		s.mu.Lock()
		s.permDone = true
		s.permResult = st
		if err != nil {
			s.permErr = err.Error()
		} else {
			s.permErr = ""
		}
		s.mu.Unlock()
	}()
}

// openSystemSettings 在 goroutine 里打开系统设置页；带超时与 panic 兜底，
// 避免 opRunning 永久为 true 导致两个「去设置」按钮都失效。
func (a *HabitApp) openSystemSettings(fn func(context.Context) error, openingNote, okNote, failPrefix string) {
	s := a.sys
	if s == nil || !s.supported || fn == nil {
		return
	}
	s.mu.Lock()
	if s.opRunning {
		s.mu.Unlock()
		return
	}
	s.opRunning = true
	s.probeEpoch++
	timeout := s.opTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	s.mu.Unlock()
	s.note.Set(openingNote)
	a.bumpData()
	go func() {
		errCh := make(chan error, 1)
		go func() {
			defer func() {
				if r := recover(); r != nil {
					errCh <- fmt.Errorf("打开设置异常: %v", r)
				}
			}()
			ctx, cancel := context.WithTimeout(context.Background(), timeout)
			defer cancel()
			errCh <- fn(ctx)
		}()
		var err error
		select {
		case err = <-errCh:
		case <-time.After(timeout):
			err = fmt.Errorf("打开设置超时")
		}
		note := okNote
		if err != nil {
			note = failPrefix + err.Error()
		}
		s.mu.Lock()
		s.opRunning = false
		s.opDone = true
		s.opNote = note
		s.mu.Unlock()
	}()
}

// openNotifSettings 打开系统里本应用的通知设置页（用户拒绝后只能去设置开启）。
func (a *HabitApp) openNotifSettings() {
	s := a.sys
	if s == nil || !s.supported || s.permOpen == nil {
		return
	}
	fn := s.permOpen
	a.openSystemSettings(func(context.Context) error {
		return fn(permissionflow.Notifications)
	}, "正在打开系统通知设置…", "已打开系统通知设置；开启后返回应用会自动刷新", "打开通知设置失败：")
}

// openExactAlarmSettings 打开 Android「闹钟和提醒」授权页。
func (a *HabitApp) openExactAlarmSettings() {
	s := a.sys
	if s == nil || !s.supported || s.exactOpenFn == nil {
		return
	}
	fn := s.exactOpenFn
	a.openSystemSettings(fn, "正在打开「闹钟和提醒」设置…",
		"已打开「闹钟和提醒」设置；允许后返回应用会自动重新同步", "打开精确闹钟设置失败：")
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

// recheckSystemPermissions 手动立即探测一次权限（清除探测退避）。
func (a *HabitApp) recheckSystemPermissions() {
	if s := a.sys; s != nil {
		s.mu.Lock()
		s.forceProbe = true
		s.probeNext = time.Time{}
		s.mu.Unlock()
	}
	a.systemTimerTick()
}

// systemPermissionCard 是「主题」页顶部的系统后台提醒权限卡片。
func (a *HabitApp) systemPermissionCard(tok *antmobile.MobileToken) ui.Element {
	sys := a.sys
	return habitCard(func() {
		head := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8))
		head.Children(func() {
			antmobile.Icon(antmobile.IconSoundOutline, antmobile.IconColor(tok.Primary), antmobile.IconSizeDIP(17))
			ui.Text("系统后台提醒").Style(s.FontSize(14), s.FontWeight(700), s.TextColor(tok.Text))
			ui.Box().Style(s.Grow(1))
			if sys == nil || !sys.supported {
				antmobile.Tag("仅应用内", antmobile.TagAccent(tok.TextSecondary, tok.Border.Alpha(0.5)), antmobile.TagRound(true))
			} else {
				antmobile.Tag("系统调度", antmobile.TagAccent(tok.Success, tok.Success.Alpha(0.12)), antmobile.TagRound(true))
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
					antmobile.Tag("已允许", antmobile.TagAccent(tok.Success, tok.Success.Alpha(0.12)), antmobile.TagRound(true))
				case "pending":
					antmobile.Tag("等待授权…", antmobile.TagAccent(tok.Primary, tok.Primary.Alpha(0.12)), antmobile.TagRound(true))
				case "denied":
					antmobile.Tag("已拒绝", antmobile.TagAccent(tok.Danger, tok.Danger.Alpha(0.10)), antmobile.TagRound(true))
					antmobile.Button("打开设置", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("打开通知设置"), antmobile.ButtonOnClick(func() { a.openNotifSettings() }))
				default:
					antmobile.Tag("未授权", antmobile.TagAccent(tok.Warning, tok.Warning.Alpha(0.12)), antmobile.TagRound(true))
					antmobile.Button("允许通知", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("允许通知"), antmobile.ButtonOnClick(func() { a.requestNotifPermission() }))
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
						antmobile.Tag("已允许", antmobile.TagAccent(tok.Success, tok.Success.Alpha(0.12)), antmobile.TagRound(true))
					} else {
						antmobile.Tag("未开启", antmobile.TagAccent(tok.Warning, tok.Warning.Alpha(0.12)), antmobile.TagRound(true))
						antmobile.Button("去开启", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("开启精确闹钟权限"), antmobile.ButtonOnClick(func() { a.openExactAlarmSettings() }))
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
			antmobile.Button("重新检查", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("重新检查系统提醒权限"), antmobile.ButtonOnClick(func() { a.recheckSystemPermissions() }))
			antmobile.Button("重试同步", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("重新同步系统提醒"), antmobile.ButtonOnClick(func() { a.retrySystemSync() }))
		})
	})
}
