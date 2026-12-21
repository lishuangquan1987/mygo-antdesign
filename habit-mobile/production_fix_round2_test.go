package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"

	habitreminder "github.com/lishuangquan1987/mygo-antdesign/v2/habit-mobile/reminderplugin"
)

// backupCorruptState 失败时不能把“禁止落盘”伪装成 path=="" 的仅内存测试模式。
func TestHabitBackupFailureBlocksSavesWithoutFalseSuccess(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	original := `{"version":1,"checkins":[`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	// 预先占满 100 个备份候选，确定性制造 backupCorruptState 失败。
	base := path + ".corrupt-" + testNow().Format("20060102-150405")
	for i := 0; i < 100; i++ {
		candidate := base
		if i > 0 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		if err := os.WriteFile(candidate, []byte("occupied"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	app := NewHabitApp(path, testNow, nil)
	app.autoRem = false
	if app.corruptBackup != "" {
		t.Fatalf("备份应失败，但得到 %q", app.corruptBackup)
	}
	if app.persistBlocked == "" {
		t.Fatal("备份失败后必须标记持久化不可用")
	}
	if err := app.persist(); err == nil {
		t.Fatal("备份失败后 persist 必须报错而不是返回 nil")
	}
	tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if !habitHasSubstring(tt, "无法备份原文件") {
		t.Fatalf("首屏未说明无法备份: %v", tt.Texts())
	}

	beforeCheckins := len(app.data.Checkins)
	scrollHabitTo(t, tt, "打卡：学习")
	if err := tt.Click("打卡：学习"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	app.ciValue.Set(30)
	tt.Frame()
	if err := tt.Click("保存打卡"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	if !app.ciOpen.Get() || len(app.data.Checkins) != beforeCheckins {
		t.Fatalf("备份失败时打卡保存不得关闭或修改内存: open=%v checkins=%d/%d", app.ciOpen.Get(), len(app.data.Checkins), beforeCheckins)
	}
	if got := app.ciErr.Peek(); !strings.Contains(got, "保存失败") || !strings.Contains(got, "无法备份损坏的状态文件") {
		t.Fatalf("打卡面板未显示持久化不可用原因: %q", got)
	}
	if err := tt.Click("取消打卡"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)

	beforeReminders := len(app.data.Reminders)
	app.OpenNewReminder("study")
	tt.Frame()
	settleHabit(tt)
	if err := tt.Click("保存提醒"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	if !app.remOpen.Get() || len(app.data.Reminders) != beforeReminders {
		t.Fatalf("备份失败时提醒保存不得关闭或修改内存: open=%v reminders=%d/%d", app.remOpen.Get(), len(app.data.Reminders), beforeReminders)
	}
	app.CloseReminder()
	tt.Frame()
	settleHabit(tt)

	beforeThemes := len(app.data.CustomThemes)
	app.OpenNewTheme()
	app.thName.Set("阻塞测试")
	app.thUnit.Set("次")
	tt.Frame()
	settleHabit(tt)
	if err := tt.Click("创建主题"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	if !app.themeOpen.Get() || len(app.data.CustomThemes) != beforeThemes {
		t.Fatalf("备份失败时主题保存不得关闭或修改内存: open=%v themes=%d/%d", app.themeOpen.Get(), len(app.data.CustomThemes), beforeThemes)
	}
	if got := app.thErr.Peek(); !strings.Contains(got, "保存失败") {
		t.Fatalf("主题面板未显示保存失败: %q", got)
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != original {
		t.Fatalf("备份失败后原状态文件被改写: err=%v got=%q", err, got)
	}
}

// 语法合法但语义坏的文件也必须进入备份/告知路径，不能静默丢一部分后整份重写。
func TestNewHabitAppSemanticCorruptionBacksUpBeforeRewrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	raw := `{"version":1,"checkins":[{"id":"ok","themeId":"study","date":"2026-12-20","at":"2026-12-20T08:00:00+08:00","value":5},{"id":"ok","themeId":"study","date":"2026-12-20","at":"2026-12-20T09:00:00+08:00","value":6}],"reminders":[{"id":"r","themeId":"study","kind":"daily","hour":8,"minute":0,"enabled":true},{"id":"r","themeId":"study","kind":"daily","hour":9,"minute":0,"enabled":true}]}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	app := NewHabitApp(path, testNow, nil)
	if app.corruptBackup == "" {
		t.Fatalf("语义坏文件没有备份: notice=%q", app.notice.Peek())
	}
	if got, err := os.ReadFile(app.corruptBackup); err != nil || string(got) != raw {
		t.Fatalf("语义坏文件备份不完整: err=%v got=%q", err, got)
	}
	if !strings.Contains(app.notice.Peek(), "已将原文件备份为") {
		t.Fatalf("没有告知用户语义坏文件已备份: %q", app.notice.Peek())
	}
	// 原路径在备份之后才被演示状态替换；之后若是坏文件仍会再次被备份，不会静默整份覆盖。
	if _, found, err := LoadState(path); err != nil || !found {
		t.Fatalf("备份后原路径应已写入可用于阅读的新状态: found=%v err=%v", found, err)
	}
}

// Date 与 At 的日期字段冲突时优先信任 Date，并修复 At；不能因轻微不一致丢掉整条记录。
func TestLoadStateRepairsDateMismatchFromDate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	raw := `{"version":1,"checkins":[{"id":"c1","themeId":"study","date":"2026-12-21","at":"2026-12-20T23:30:00+08:00","value":5}]}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	got, found, err := LoadState(path)
	if err != nil || !found {
		t.Fatalf("LoadState: found=%v err=%v", found, err)
	}
	if len(got.Checkins) != 1 {
		t.Fatalf("可修复的 Date/At 冲突不应丢记录: %+v", got.Checkins)
	}
	c := got.Checkins[0]
	if c.Date != "2026-12-21" || c.At.Format(time.RFC3339) != "2026-12-21T23:30:00+08:00" {
		t.Fatalf("应信任 Date 并修复 At: %+v at=%s", c, c.At.Format(time.RFC3339))
	}
}

// 备份采用先复制再原子替换原文件，复制完成后原文件仍可读，不存在 rename 留下的无文件窗口。
func TestBackupCorruptStateCopiesAndKeepsOriginal(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	original := `{"version":1,"checkins":[`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}
	backup, err := backupCorruptState(path, testNow())
	if err != nil {
		t.Fatalf("backupCorruptState: %v", err)
	}
	if backup == path {
		t.Fatal("备份路径不能等于原路径")
	}
	if got, err := os.ReadFile(path); err != nil || string(got) != original {
		t.Fatalf("备份后原文件不应消失或被改: err=%v got=%q", err, got)
	}
	if got, err := os.ReadFile(backup); err != nil || string(got) != original {
		t.Fatalf("备份内容不对: err=%v got=%q", err, got)
	}
}

func TestHabitSystemReminderSyncTimeoutDoesNotOverlapRetry(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	hooks := &fakeSystemHooks{notif: permissionflow.Granted, exact: true}
	st := hooks.state()
	st.syncWait = 25 * time.Millisecond
	gate := make(chan struct{})
	var calls, active, maxActive atomic.Int32
	st.syncFn = func(_ context.Context, rules []habitreminder.Rule) (habitreminder.SyncResult, error) {
		calls.Add(1)
		n := active.Add(1)
		for {
			old := maxActive.Load()
			if n <= old || maxActive.CompareAndSwap(old, n) {
				break
			}
		}
		<-gate // 模拟仍在执行的原生 sync；只有真正 completion 才返回
		active.Add(-1)
		return habitreminder.SyncResult{Requests: len(rules), RulesScheduled: len(rules), Complete: true}, nil
	}
	app.sys = st
	app.systemScheduleSync()
	deadline := time.Now().Add(2 * time.Second)
	for calls.Load() == 0 {
		if time.Now().After(deadline) {
			t.Fatal("首个同步未启动")
		}
		time.Sleep(time.Millisecond)
	}
	waitSystemUntil(t, app, tt, "同步超过等待阈值只提示、不释放 in-flight", func() bool {
		st.mu.Lock()
		timedOut, pending := st.syncTimedOut, st.syncPending
		st.mu.Unlock()
		return timedOut && pending && strings.Contains(st.note.Peek(), "同步仍在等待系统返回")
	})
	if calls.Load() != 1 {
		t.Fatalf("首个同步调用数 = %d", calls.Load())
	}
	app.retrySystemSync()
	for i := 0; i < 5; i++ {
		app.systemTimerTick()
		time.Sleep(5 * time.Millisecond)
	}
	if calls.Load() != 1 || maxActive.Load() != 1 {
		t.Fatalf("超时后重试叠起了原生调用: calls=%d maxActive=%d", calls.Load(), maxActive.Load())
	}
	st.mu.Lock()
	pending, dirty := st.syncPending, st.syncDirty
	st.mu.Unlock()
	if !pending || !dirty {
		t.Fatalf("等待中原生应保持 single-flight 且记录 dirty: pending=%v dirty=%v", pending, dirty)
	}
	close(gate)
	waitSystemUntil(t, app, tt, "原生完成后按最新规则串行补跑", func() bool {
		return calls.Load() >= 2 && maxActive.Load() == 1 && app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
}

func TestHabitThemeToggleRollsBackOnPersistFailure(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	app.path = habitBlockedStatePath(t)
	if err := tt.Click("切换深浅主题"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	if app.dark.Get() || app.data.Dark {
		t.Fatalf("写盘失败的深浅主题应回滚: dark=%v data.Dark=%v", app.dark.Get(), app.data.Dark)
	}
	if notice := app.notice.Peek(); !strings.Contains(notice, "保存深浅主题失败") || !strings.Contains(notice, "已恢复原设置") {
		t.Fatalf("回滚提示缺失: %q", notice)
	}
}

func TestHabitReminderCommitFailureKeepsLastFiredAndPersistsLater(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 15, Minute: 30, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	app, _, notified := newHabitTestApp(t, false, &d)
	app.path = habitBlockedStatePath(t)
	if fired := app.CheckReminders(shotNow()); len(fired) != 1 {
		t.Fatalf("首次提醒未触发: %+v", fired)
	}
	if got := app.data.LastFired["r1"]; got != "2026-12-20" {
		t.Fatalf("触发提醒后应保留内存 LastFired 防重复: %q", got)
	}
	if notice := app.notice.Peek(); !strings.Contains(notice, "保存提醒触发状态失败") {
		t.Fatalf("写盘失败应显式提示: %q", notice)
	}
	if fired := app.CheckReminders(shotNow()); len(fired) != 0 || len(*notified) != 1 {
		t.Fatalf("同一分钟不应因写盘失败重复触发: fired=%d notified=%d", len(fired), len(*notified))
	}
	// 策略：保留内存去重状态直到存储恢复；之后任一成功 commit 会把 LastFired 一并落盘。
	goodPath := filepath.Join(t.TempDir(), "state.json")
	app.path = goodPath
	if err := app.commit(); err != nil {
		t.Fatalf("存储恢复后的 commit 失败: %v", err)
	}
	loaded, found, err := LoadState(goodPath)
	if err != nil || !found || loaded.LastFired["r1"] != "2026-12-20" {
		t.Fatalf("恢复后的成功 commit 应持久化 LastFired: found=%v err=%v last=%q", found, err, loaded.LastFired["r1"])
	}
}

// request/open 递增 probeEpoch 后，旧阻塞 worker 的超时仍必须暴露为 stuck 并禁用重检。
func TestHabitProbeTimeoutStuckSurvivesEpochBump(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	if err := tt.Click("主题"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	scrollHabitTop(t, tt)

	hooks := &fakeSystemHooks{notif: permissionflow.NotDetermined, exact: true}
	st := hooks.state()
	st.probeTimeout = 40 * time.Millisecond
	gate := make(chan struct{})
	var calls atomic.Int32
	st.permCheck = func(permissionflow.Permission) (permissionflow.Status, error) {
		calls.Add(1)
		<-gate
		return permissionflow.Granted, nil
	}
	app.sys = st
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()
	scrollHabitTop(t, tt)
	waitSystemUntil(t, app, tt, "启动阻塞探测", func() bool {
		return calls.Load() == 1
	})

	// 模拟 request/open 在探测仍阻塞时递增 epoch。
	st.mu.Lock()
	st.probeEpoch++
	st.mu.Unlock()
	waitSystemUntil(t, app, tt, "epoch 递增后超时仍进入可见 stuck", func() bool {
		st.mu.Lock()
		pending, timedOut := st.probePending, st.probeTimedOut
		st.mu.Unlock()
		return pending && timedOut && app.sys.probeStuck.Peek()
	})
	if !habitHasSubstring(tt, "权限检查超时：上一次系统权限查询仍未返回，暂时无法重新检查。") {
		t.Fatalf("epoch bump 后超时文字未显示: %v", tt.Texts())
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "重新检查系统提醒权限"); !ok || !info.Disabled {
		t.Fatalf("epoch bump 后重新检查按钮应禁用: ok=%v info=%+v", ok, info)
	}
	app.recheckSystemPermissions()
	if calls.Load() != 1 {
		t.Fatalf("epoch bump 后 blocked 重检又发起了探测: calls=%d", calls.Load())
	}

	// 切离主题页避免回收后自动开下一轮；旧 worker 返回后 stuck 必须解除。
	app.tab.Set(0)
	close(gate)
	waitSystemUntil(t, app, tt, "epoch 变更的旧 worker 返回后解除 stuck", func() bool {
		st.mu.Lock()
		pending, timedOut := st.probePending, st.probeTimedOut
		st.mu.Unlock()
		return !pending && !timedOut && !app.sys.probeStuck.Peek() && calls.Load() == 1
	})
}
