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
	syncFn         func(context.Context, []habitreminder.Rule) (habitreminder.SyncResult, error)

	notifPerm  *ui.Signal[string] // granted / notdetermined / denied / unknown / pending
	exactPerm  *ui.Signal[string] // allowed / denied / unknown
	busy       *ui.Signal[bool]
	note       *ui.Signal[string] // 同步结果 / 授权提示
	probeStuck *ui.Signal[bool]   // 权限探测超过阈值仍被原生调用阻塞
	notifPrev  string             // 请求授权前的通知状态（失败时恢复，避免卡在 pending）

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
	probeWorker   int // 单次探测 worker 的身份；timeout 只看本 worker + pending，不看 epoch
	probeHave     bool
	probeTimedOut bool
	probeNotif    permissionflow.Status
	probeNotifErr string
	probeExact    bool
	probeExactErr string

	opRunning bool
	opDone    bool
	opNote    string

	syncPending   bool
	syncOK        bool
	syncErr       string
	syncCount     int // 本次要求原生排入的规则数
	syncScheduled int // 原生回报实际至少排入一个请求的规则数
	syncRequests  int
	syncComplete  bool
	syncDirty     bool   // 同步在途时又有变更：完成后必须用最新规则再同步一次
	syncNoteKey   string // 已显示的同步结果签名，避免重复覆盖操作提示
	syncWait      time.Duration
	syncStartedAt time.Time
	syncTimedOut  bool

	permCallRunning bool // 原生授权请求仍在执行；超时后也不并发再发起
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
		probeStuck:     ui.NewSignal(false),
		probeTimeout:   3 * time.Second,
		requestTimeout: 3 * time.Minute,
		opTimeout:      10 * time.Second,
		probeBackoff:   10 * time.Second,
		syncWait:       habitreminder.SyncTimeout,
	}
	if s.supported {
		s.permCheck = permissionflow.Check
		s.permRequest = permissionflow.Request
		s.permOpen = permissionflow.OpenSettings
		s.exactAllowedFn = habitreminder.ExactAlarmAllowed
		s.exactOpenFn = habitreminder.OpenExactAlarmSettings
		s.syncFn = func(ctx context.Context, rules []habitreminder.Rule) (habitreminder.SyncResult, error) {
			return habitreminder.SyncContext(ctx, rules)
		}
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
	s.syncScheduled = 0
	s.syncRequests = 0
	s.syncComplete = false
	s.syncStartedAt = time.Now()
	s.syncTimedOut = false
	s.mu.Unlock()
	s.note.Set("正在同步系统提醒…")
	rules := a.systemRules()
	go a.systemRunSync(rules)
}

// callSyncSafely 把 syncFn 的 panic 转成错误：探测 / 授权请求 / 打开设置都已
// 有 recover，同步也不能让桥接异常打死进程；调用方照常清理 in-flight 状态。
func callSyncSafely(fn func(context.Context, []habitreminder.Rule) (habitreminder.SyncResult, error), rules []habitreminder.Rule) (result habitreminder.SyncResult, err error) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("system reminder sync panic: %v", r)
			result = habitreminder.SyncResult{}
			err = fmt.Errorf("系统提醒同步异常: %v", r)
		}
	}()
	return fn(context.Background(), rules)
}

// systemRunSync 实际调用原生同步（也供测试同步调用）。
func (a *HabitApp) systemRunSync(rules []habitreminder.Rule) {
	s := a.sys
	if s == nil || s.syncFn == nil {
		return
	}
	result, err := callSyncSafely(s.syncFn, rules)
	s.mu.Lock()
	s.syncPending = false
	s.syncTimedOut = false
	if err != nil {
		s.syncErr = err.Error()
		s.syncOK = false
	} else {
		s.syncErr = ""
		s.syncOK = true
		s.syncCount = len(rules)
		s.scheduledResult(result, len(rules))
	}
	s.mu.Unlock()
}

// scheduledResult 记录原生回报的实际排入量；原生未确认全量成功时 UI 显示部分同步。
func (s *systemReminderState) scheduledResult(result habitreminder.SyncResult, requested int) {
	synced := clampInt(result.RulesScheduled, 0, requested)
	s.syncScheduled = synced
	s.syncRequests = max(result.Requests, 0)
	s.syncComplete = requested == 0 || (result.Complete && synced >= requested)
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
	stuck := s.probeTimedOut
	od, onote := s.opDone, s.opNote
	sp, sok, serr, scount, sched, srequests, scomplete, sd := s.syncPending, s.syncOK, s.syncErr, s.syncCount, s.syncScheduled, s.syncRequests, s.syncComplete, s.syncDirty
	syncWasTimedOut := s.syncTimedOut
	if sp && !s.syncTimedOut && s.syncWait > 0 && !s.syncStartedAt.IsZero() && time.Since(s.syncStartedAt) >= s.syncWait {
		s.syncTimedOut = true
	}
	syncNowTimedOut := s.syncTimedOut
	if ph {
		s.probeHave = false
	}
	s.mu.Unlock()

	if s.probeStuck != nil && s.probeStuck.Peek() != stuck {
		s.probeStuck.Set(stuck)
		changed = true
	}
	if sp && syncNowTimedOut && !syncWasTimedOut {
		// 只提示仍在等待，不释放 syncPending；原生 completion 返回前不允许重试叠起新调用。
		s.note.Set("同步仍在等待系统返回；完成前不会再次发起（可稍后重试同步）")
		changed = true
	}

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
			if scount == 0 {
				syncKey = "ok:0"
				wantNote = "已同步：当前没有已开启的提醒"
			} else if scomplete && sched >= scount {
				syncKey = fmt.Sprintf("ok:%d", scount)
				wantNote = fmt.Sprintf("已同步 %d 条系统提醒", scount)
			} else {
				syncKey = fmt.Sprintf("partial:%d/%d:%d:%t", sched, scount, srequests, scomplete)
				wantNote = fmt.Sprintf("部分同步：已写入 %d 个通知请求，至少覆盖 %d/%d 条系统提醒，但未完整排入（可点「重试同步」或减少提醒）", srequests, sched, scount)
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

// systemStartProbe 在单个 worker goroutine 里查询通知权限与精确闹钟权限；
// 结果由下一轮 systemTimerTick 消费并更新信号。超时只发布错误状态，不释放
// probePending：原生调用真正返回前不再启动第二个调用，避免超时叠加泄漏。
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
	s.probeTimedOut = false
	s.probeWorker++
	worker := s.probeWorker
	epoch := s.probeEpoch
	pc, ea, needExact := s.permCheck, s.exactAllowedFn, s.exactNeeded
	s.mu.Unlock()
	go func() {
		done := make(chan struct{})
		timer := time.AfterFunc(timeout, func() {
			select {
			case <-done:
				return
			default:
			}
			log.Printf("system reminder probe timed out after %s", timeout)
			s.mu.Lock()
			// epoch 只用于丢弃授权/打开设置前启动的旧结果；timeout/stuck 是
			// 这个 worker 仍在运行的事实，不能因 epoch 递增而消失。worker 身份
			// 防止旧 timer 在下一轮 worker 启动后误标记。
			if s.probePending && s.probeWorker == worker {
				s.probeTimedOut = true
				s.probeNotif = permissionflow.Unknown
				s.probeNotifErr = "权限检查超时"
				s.probeExact = false
				s.probeExactErr = "精确闹钟权限检查超时"
				s.probeHave = true
				if backoff > 0 {
					s.probeNext = time.Now().Add(backoff)
				}
			}
			s.mu.Unlock()
		})
		st := permissionflow.Unknown
		ne, ae := "", ""
		allowed := true
		func() {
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
			}()
			if pc != nil {
				// permissionflow.Check 没有 context；直接同步调用，超时由上面的
				// timer 只发布状态，不丢弃这个唯一在途的 worker。
				rst, rerr := pc(permissionflow.Notifications)
				st = rst
				if rerr != nil {
					ne = rerr.Error()
				}
			}
			if needExact && ea != nil {
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				ok, err := ea(ctx)
				cancel()
				allowed = ok
				if err != nil {
					ae = err.Error()
				}
			}
		}()
		timer.Stop()
		close(done)
		s.mu.Lock()
		if epoch == s.probeEpoch {
			s.probeNotif, s.probeNotifErr = st, ne
			s.probeExact, s.probeExactErr = allowed, ae
			s.probeHave = true
		}
		s.probePending = false
		s.probeTimedOut = false
		s.mu.Unlock()
		if ne != "" || ae != "" {
			log.Printf("system reminder probe failed: notif=%q exact=%q", ne, ae)
		}
	}()
}

// requestNotifPermission 请求系统通知权限（系统弹窗）。原生请求会阻塞，放
// goroutine；结果由 systemTimerTick 读取。busy 负责 UI 的等待态，
// permCallRunning 则覆盖超时后的真实原生调用，防止再次点击叠起第二个请求。
func (a *HabitApp) requestNotifPermission() {
	s := a.sys
	if s == nil || !s.supported || s.permRequest == nil || s.busy.Peek() {
		return
	}
	s.mu.Lock()
	if s.permCallRunning {
		s.mu.Unlock()
		s.note.Set("上一次通知授权请求仍在等待系统返回，请稍后再试")
		return
	}
	s.permCallRunning = true
	s.permDone = false
	s.permErr = ""
	s.probeEpoch++
	timeout := s.requestTimeout
	if timeout <= 0 {
		timeout = 3 * time.Minute
	}
	s.mu.Unlock()
	s.busy.Set(true)
	s.notifPrev = s.notifPerm.Peek()
	s.notifPerm.Set("pending")
	s.note.Set("已向系统请求通知权限，请在系统弹窗中允许")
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
			rst := permissionflow.Unknown
			var rerr error
			func() {
				defer func() {
					if r := recover(); r != nil {
						rst = permissionflow.Unknown
						rerr = fmt.Errorf("授权请求异常: %v", r)
					}
				}()
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				defer cancel()
				rst, rerr = req(ctx, permissionflow.Notifications)
			}()
			s.mu.Lock()
			s.permCallRunning = false
			s.mu.Unlock()
			ch <- result{rst, rerr}
		}()
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		select {
		case r := <-ch:
			st, err = r.st, r.err
		case <-timer.C:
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

// openSystemSettings 在 goroutine 里打开系统设置页；超时先发布失败状态，
// 但 opRunning 保持到原生调用真正返回，保证同一时刻只有一个设置调用在途。
func (a *HabitApp) openSystemSettings(fn func(context.Context) error, openingNote, okNote, failPrefix string) {
	s := a.sys
	if s == nil || !s.supported || fn == nil {
		return
	}
	s.mu.Lock()
	if s.opRunning {
		s.mu.Unlock()
		s.note.Set("上一次系统设置调用仍在等待系统返回，请稍后再试")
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
			var callErr error
			func() {
				defer func() {
					if r := recover(); r != nil {
						callErr = fmt.Errorf("打开设置异常: %v", r)
					}
				}()
				ctx, cancel := context.WithTimeout(context.Background(), timeout)
				defer cancel()
				callErr = fn(ctx)
			}()
			s.mu.Lock()
			s.opRunning = false
			s.mu.Unlock()
			errCh <- callErr
		}()
		timer := time.NewTimer(timeout)
		defer timer.Stop()
		var err error
		select {
		case err = <-errCh:
		case <-timer.C:
			err = fmt.Errorf("打开设置超时")
		}
		note := okNote
		if err != nil {
			note = failPrefix + err.Error()
		}
		s.mu.Lock()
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
	s := a.sys
	if s == nil || !s.supported {
		return
	}
	s.mu.Lock()
	if s.probePending {
		s.mu.Unlock()
		s.note.Set("权限检查仍在等待系统权限查询返回，暂时无法重新检查")
		return
	}
	s.forceProbe = true
	s.probeNext = time.Time{}
	s.mu.Unlock()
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
			partial := strings.HasPrefix(note, "部分同步")
			color := tok.TextSecondary
			if failed {
				color = tok.Danger
			} else if partial {
				color = tok.Warning
			}
			statusRow := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(2, 2))
			statusRow.Children(func() {
				antmobile.Icon(antmobile.IconExclamationCircleFill, antmobile.IconColor(color), antmobile.IconSizeDIP(13))
				ui.Text(note).Style(s.FontSize(11), s.TextColor(color), s.LineHeight(1.4))
			})
		})

		ui.Dynamic(func() {
			blocked := sys.probeStuck.Get()
			if blocked {
				row := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6), s.Padding(2, 2))
				row.Children(func() {
					antmobile.Icon(antmobile.IconExclamationCircleFill, antmobile.IconColor(tok.Danger), antmobile.IconSizeDIP(13))
					ui.Text("权限检查超时：上一次系统权限查询仍未返回，暂时无法重新检查。").Style(s.FontSize(11), s.TextColor(tok.Danger), s.LineHeight(1.4))
				})
			}
			actions := ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(4))
			actions.Children(func() {
				antmobile.Button("重新检查", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonColor(antmobile.ColorPrimary), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("重新检查系统提醒权限"), antmobile.ButtonDisabled(blocked), antmobile.ButtonOnClick(func() { a.recheckSystemPermissions() }))
				antmobile.Button("重试同步", antmobile.ButtonFill(antmobile.FillNone), antmobile.ButtonSize(antmobile.SizeSmall), antmobile.ButtonAriaLabel("重新同步系统提醒"), antmobile.ButtonOnClick(func() { a.retrySystemSync() }))
			})
		})
	})
}
