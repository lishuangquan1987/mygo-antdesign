package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"
)

// 损坏文件必须保留原内容：先备份，再启动新的演示状态；阅读失败的提示要能到达首屏。
func TestNewHabitAppCorruptStateBacksUpInsteadOfOverwriting(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	original := `{"version":1,"checkins":[`
	if err := os.WriteFile(path, []byte(original), 0o600); err != nil {
		t.Fatal(err)
	}

	app := NewHabitApp(path, testNow, nil)
	if app.corruptBackup == "" {
		t.Fatalf("损坏状态未产生备份: notice=%q", app.notice.Peek())
	}
	if app.corruptBackup == path {
		t.Fatal("备份路径不应等于原路径")
	}
	backup, err := os.ReadFile(app.corruptBackup)
	if err != nil {
		t.Fatalf("读取备份失败: %v", err)
	}
	if string(backup) != original {
		t.Fatalf("备份内容被改动:\n got %q\nwant %q", backup, original)
	}
	if notice := app.notice.Peek(); !strings.Contains(notice, "备份") || !strings.Contains(notice, filepath.Base(app.corruptBackup)) {
		t.Fatalf("启动提示未说明备份位置: %q", notice)
	}
	app.autoRem = false
	tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if !habitHasSubstring(tt, "已将原文件备份为") {
		t.Fatalf("首屏未告知用户原文件已备份: %v", tt.Texts())
	}
	// 初始演示状态写入的是原路径的新文件，不能覆盖备份。
	if _, found, err := LoadState(path); err != nil || !found {
		t.Fatalf("还原演示状态失败: found=%v err=%v", found, err)
	}
	if err := app.persist(); err != nil {
		t.Fatal(err)
	}
	again, err := os.ReadFile(app.corruptBackup)
	if err != nil || string(again) != original {
		t.Fatalf("后续保存改动了备份: err=%v got=%q", err, again)
	}
}

func habitBlockedStatePath(t *testing.T) string {
	t.Helper()
	blocker := filepath.Join(t.TempDir(), "blocker")
	if err := os.WriteFile(blocker, []byte("not a directory"), 0o600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(blocker, "state.json")
}

// 写盘失败时表单面板保持打开、内存数据回滚、错误可见，不能关闭或弹成功提示。
func TestHabitSaveFailureKeepsFormOpenAndRollsBack(t *testing.T) {
	badPath := habitBlockedStatePath(t)

	t.Run("checkin", func(t *testing.T) {
		d := NewEmptyState()
		app, tt, _ := newHabitTestApp(t, false, &d)
		app.path = badPath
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
		if !app.ciOpen.Get() {
			t.Fatal("保存失败后打卡面板不应关闭")
		}
		if len(app.data.Checkins) != 0 {
			t.Fatalf("写盘失败后内存打卡应回滚: %+v", app.data.Checkins)
		}
		if errText := app.ciErr.Peek(); !strings.Contains(errText, "保存失败") {
			t.Fatalf("打卡面板未显示保存失败: %q", errText)
		}
	})

	t.Run("reminder", func(t *testing.T) {
		d := NewEmptyState()
		app, tt, _ := newHabitTestApp(t, false, &d)
		app.path = badPath
		app.OpenNewReminder("study")
		tt.Frame()
		settleHabit(tt)
		if err := tt.Click("保存提醒"); err != nil {
			t.Fatal(err)
		}
		settleHabit(tt)
		if !app.remOpen.Get() {
			t.Fatal("保存失败后提醒面板不应关闭")
		}
		if len(app.data.Reminders) != 0 {
			t.Fatalf("写盘失败后内存提醒应回滚: %+v", app.data.Reminders)
		}
	})

	t.Run("theme", func(t *testing.T) {
		d := NewEmptyState()
		app, tt, _ := newHabitTestApp(t, false, &d)
		app.path = badPath
		app.OpenNewTheme()
		app.thName.Set("练字")
		app.thUnit.Set("页")
		tt.Frame()
		settleHabit(tt)
		if err := tt.Click("创建主题"); err != nil {
			t.Fatal(err)
		}
		settleHabit(tt)
		if !app.themeOpen.Get() {
			t.Fatal("保存失败后主题面板不应关闭")
		}
		if len(app.data.CustomThemes) != 0 {
			t.Fatalf("写盘失败后内存主题应回滚: %+v", app.data.CustomThemes)
		}
		if errText := app.thErr.Peek(); !strings.Contains(errText, "保存失败") {
			t.Fatalf("主题面板未显示保存失败: %q", errText)
		}
	})
}

// 在 +08:00 的 00:30 打卡，切到 -05:00 后仍归属 12 月 20 日；编辑保存后
// 仍保持原时区的 00:30，不因设备时区换算而跳日 / 改钟点。
func TestCheckinCalendarDateSurvivesTimezoneChange(t *testing.T) {
	east := time.FixedZone("UTC+8", 8*3600)
	west := time.FixedZone("UTC-5", -5*3600)
	at := time.Date(2026, 12, 20, 0, 30, 0, 0, east)
	d := NewEmptyState()
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "study", At: at, Value: 5}); err != nil {
		t.Fatal(err)
	}
	if got := d.Checkins[0].Date; got != "2026-12-20" {
		t.Fatalf("AddCheckin 应持久化明确日历日，得到 %q", got)
	}
	path := filepath.Join(t.TempDir(), "state.json")
	if err := SaveState(path, d); err != nil {
		t.Fatal(err)
	}
	loaded, found, err := LoadState(path)
	if err != nil || !found {
		t.Fatalf("LoadState: found=%v err=%v", found, err)
	}
	if got := loaded.Checkins[0].Date; got != "2026-12-20" {
		t.Fatalf("Date 未往返: %q", got)
	}

	nowWest := time.Date(2026, 12, 20, 12, 0, 0, 0, west)
	app := newHabitAppWithData(loaded, path, func() time.Time { return nowWest }, nil)
	app.autoRem = false
	tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	if got := app.data.TodaySum("study", dayStart(nowWest)); got != 5 {
		t.Fatalf("切时区后今日合计 = %v，期望 5", got)
	}
	if got := len(app.data.CheckinsOn(nowWest.AddDate(0, 0, -1))); got != 0 {
		t.Fatalf("原 12 月 20 日记录不应漂到 12 月 19 日，得到 %d 条", got)
	}
	series := BuildSeries(&app.data, "study", nowWest, TrendDay)
	if series.Buckets[len(series.Buckets)-1].Value != 5 || series.Total != 5 {
		t.Fatalf("切时区后趋势桶漂移: %+v", series)
	}

	app.OpenEditCheckin(app.data.Checkins[0])
	settleHabit(tt)
	if app.ciHour.Peek() != 0 || app.ciMinute.Peek() != 30 {
		t.Fatalf("编辑面板钟点被时区换算: %.0f:%.0f", app.ciHour.Peek(), app.ciMinute.Peek())
	}
	if !sameDay(app.ciDate.Peek(), nowWest) {
		t.Fatalf("编辑面板日期应保持 12 月 20 日: %v", app.ciDate.Peek())
	}
	app.ciValue.Set(7)
	app.ciNote.Set("travel note")
	tt.Frame()
	if err := tt.Click("保存修改"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	if app.ciOpen.Get() {
		t.Fatalf("编辑保存失败: %q", app.ciErr.Peek())
	}
	got := app.data.Checkins[0]
	if got.Date != "2026-12-20" || got.Value != 7 || got.Note != "travel note" {
		t.Fatalf("编辑后日历日/字段不对: %+v", got)
	}
	if stamp := got.At.Format(time.RFC3339); stamp != "2026-12-20T00:30:00+08:00" {
		t.Fatalf("编辑后应保留原时区钟点，得到 %s", stamp)
	}
	reloaded, _, err := LoadState(path)
	if err != nil {
		t.Fatal(err)
	}
	if reloaded.Checkins[0].Date != "2026-12-20" || reloaded.Checkins[0].At.Format(time.RFC3339) != "2026-12-20T00:30:00+08:00" {
		t.Fatalf("编辑保存后磁盘记录时区漂移: %+v", reloaded.Checkins[0])
	}
}

// v1 无 date 的文件要从原时区的 At 补齐，同时把 v1 版本号升级。
func TestLoadStateMigratesV1CheckinDate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "v1.json")
	raw := `{"version":1,"checkins":[{"id":"old","themeId":"study","at":"2026-12-20T00:30:00+08:00","value":5}],"reminders":[{"id":"r1","themeId":"study","kind":"daily","hour":8,"minute":0,"weekday":5,"day":19,"enabled":true}]}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	got, found, err := LoadState(path)
	if err != nil || !found {
		t.Fatalf("LoadState: found=%v err=%v", found, err)
	}
	if got.Version != stateVersion {
		t.Fatalf("v1 状态未升级: version=%d want=%d", got.Version, stateVersion)
	}
	if len(got.Checkins) != 1 || got.Checkins[0].Date != "2026-12-20" {
		t.Fatalf("v1 打卡未补齐日历日: %+v", got.Checkins)
	}
	if len(got.Reminders) != 1 || got.Reminders[0].Weekday != 0 || got.Reminders[0].Day != 0 {
		t.Fatalf("非 weekly/monthly 提醒的旧字段未归一: %+v", got.Reminders)
	}
}

func TestHabitSystemReminderPartialSyncShowsWarning(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddReminder(Reminder{ID: "r2", ThemeID: "water", Kind: ReminderDaily, Hour: 9, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	if err := tt.Click("主题"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	hooks := &fakeSystemHooks{notif: permissionflow.Granted, exact: true}
	hooks.setSyncDrop(1)
	app.sys = hooks.state()
	app.bootSystemReminders()
	app.bumpData()
	tt.Frame()
	tt.Frame()
	waitSystemUntil(t, app, tt, "首轮同步报告部分成功", func() bool {
		return hooks.ruleSets() == 1 && strings.Contains(app.sys.note.Peek(), "部分同步：已写入 1 个通知请求，至少覆盖 1/2 条系统提醒")
	})
	tt.Frame()
	if !habitHasSubstring(tt, "部分同步：已写入 1 个通知请求，至少覆盖 1/2 条系统提醒，但未完整排入") {
		t.Errorf("权限卡未显示部分同步警告: %v", tt.Texts())
	}
	app.sys.mu.Lock()
	scheduled, complete := app.sys.syncScheduled, app.sys.syncComplete
	app.sys.mu.Unlock()
	if scheduled != 1 || complete {
		t.Fatalf("部分同步状态不对: scheduled=%d complete=%v", scheduled, complete)
	}

	hooks.setSyncDrop(0)
	hooks.setSyncIncomplete(true)
	before := hooks.ruleSets()
	app.retrySystemSync()
	waitSystemUntil(t, app, tt, "规则都排入但原生确认截断时仍显示部分同步", func() bool {
		return hooks.ruleSets() > before && strings.Contains(app.sys.note.Peek(), "部分同步：已写入 2 个通知请求，至少覆盖 2/2 条系统提醒，但未完整排入")
	})

	hooks.setSyncIncomplete(false)
	before = hooks.ruleSets()
	app.retrySystemSync()
	waitSystemUntil(t, app, tt, "重试后全量成功", func() bool {
		return hooks.ruleSets() > before && app.sys.note.Peek() == "已同步 2 条系统提醒"
	})
}

func TestHabitPermissionRequestSingleFlightAfterTimeout(t *testing.T) {
	d := NewEmptyState()
	app, tt, _ := newHabitTestApp(t, false, &d)
	hooks := &fakeSystemHooks{notif: permissionflow.NotDetermined, exact: true}
	st := hooks.state()
	st.requestTimeout = 40 * time.Millisecond
	gate := make(chan struct{})
	var calls atomic.Int32
	st.permRequest = func(context.Context, permissionflow.Permission) (permissionflow.Status, error) {
		calls.Add(1)
		<-gate // 模拟不遵守 ctx 的原生调用
		return permissionflow.Granted, nil
	}
	app.sys = st

	app.requestNotifPermission()
	waitSystemUntil(t, app, tt, "授权请求超时后恢复重试入口", func() bool {
		return !app.sys.busy.Peek() && strings.Contains(app.sys.note.Peek(), "授权请求超时")
	})
	if calls.Load() != 1 {
		t.Fatalf("首次请求调用数 = %d", calls.Load())
	}
	st.mu.Lock()
	stillRunning := st.permCallRunning
	st.mu.Unlock()
	if !stillRunning {
		t.Fatal("超时后仍应标记原授权调用在执行")
	}
	// 超时恢复按钮后再次发起，也不能叠起第二个挂起的原生调用。
	app.requestNotifPermission()
	if calls.Load() != 1 {
		t.Fatalf("超时后重复请求叠起了原生调用: calls=%d", calls.Load())
	}
	if !strings.Contains(app.sys.note.Peek(), "仍在等待系统返回") {
		t.Fatalf("重复请求未提示等待上一次调用: %q", app.sys.note.Peek())
	}

	close(gate)
	deadline := time.Now().Add(2 * time.Second)
	for {
		st.mu.Lock()
		stillRunning = st.permCallRunning
		st.mu.Unlock()
		if !stillRunning {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("挂起请求返回后 permCallRunning 未回收")
		}
		time.Sleep(5 * time.Millisecond)
	}
	app.requestNotifPermission()
	waitSystemUntil(t, app, tt, "挂起请求返回后可再次请求", func() bool {
		return calls.Load() == 2 && !app.sys.busy.Peek() && app.sys.notifPerm.Peek() == "granted"
	})
}

func TestHabitOpenSettingsSingleFlightAfterTimeout(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	hooks := &fakeSystemHooks{notif: permissionflow.NotDetermined, exact: true}
	st := hooks.state()
	st.opTimeout = 40 * time.Millisecond
	gate := make(chan struct{})
	var calls atomic.Int32
	st.permOpen = func(permissionflow.Permission) error {
		calls.Add(1)
		<-gate // 模拟不遵守 ctx 的系统设置调用
		return nil
	}
	app.sys = st

	app.openNotifSettings()
	waitSystemUntil(t, app, tt, "打开设置超时后展示失败", func() bool {
		return strings.Contains(app.sys.note.Peek(), "打开通知设置失败：打开设置超时")
	})
	if calls.Load() != 1 {
		t.Fatalf("首次打开设置调用数 = %d", calls.Load())
	}
	st.mu.Lock()
	stillRunning := st.opRunning
	st.mu.Unlock()
	if !stillRunning {
		t.Fatal("超时后仍应标记原系统设置调用在执行")
	}
	app.openNotifSettings()
	if calls.Load() != 1 {
		t.Fatalf("超时后重复打开设置叠起了原生调用: calls=%d", calls.Load())
	}
	if !strings.Contains(app.sys.note.Peek(), "仍在等待系统返回") {
		t.Fatalf("未提示上一次系统设置调用仍在执行: %q", app.sys.note.Peek())
	}

	close(gate)
	deadline := time.Now().Add(2 * time.Second)
	for {
		st.mu.Lock()
		stillRunning = st.opRunning
		st.mu.Unlock()
		if !stillRunning {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("挂起的系统设置调用返回后 opRunning 未回收")
		}
		time.Sleep(5 * time.Millisecond)
	}
	app.openNotifSettings()
	waitSystemUntil(t, app, tt, "挂起调用返回后可再次打开设置", func() bool {
		return calls.Load() == 2 && strings.Contains(app.sys.note.Peek(), "已打开系统通知设置")
	})
}

func TestHabitClearCheckinsKeepsReminderLastFired(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 15, Minute: 30, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "study", At: shotNow(), Value: 30}); err != nil {
		t.Fatal(err)
	}
	app, tt, notified := newHabitTestApp(t, false, &d)
	if fired := app.CheckReminders(shotNow()); len(fired) != 1 {
		t.Fatalf("首次提醒未触发: %+v", fired)
	}
	if len(*notified) != 1 || app.data.LastFired["r1"] != "2026-12-20" {
		t.Fatalf("提醒去重状态不对: notified=%d last=%q", len(*notified), app.data.LastFired["r1"])
	}

	if err := tt.Click("主题"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	scrollHabitTo(t, tt, "清空全部打卡记录")
	if err := tt.Click("清空全部打卡记录"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	if err := tt.Click("确认"); err != nil {
		t.Fatal(err)
	}
	settleHabit(tt)
	if len(app.data.Checkins) != 0 {
		t.Fatalf("清空未生效: %d", len(app.data.Checkins))
	}
	if app.data.LastFired["r1"] != "2026-12-20" {
		t.Fatalf("清空打卡不应清提醒去重状态: %+v", app.data.LastFired)
	}
	if fired := app.CheckReminders(shotNow()); len(fired) != 0 {
		t.Fatalf("同一分钟再次触发提醒: %+v", fired)
	}
	if len(*notified) != 1 {
		t.Fatalf("清空后重复通知: notified=%d", len(*notified))
	}
}

// JSON 语法合法但语义损坏的记录必须在加载时报错，不能再静默过滤。
func TestLoadStateRejectsMalformedRecordIdentityAndValues(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad-records.json")
	raw := `{
  "version":1,
  "checkins":[
    {"id":"ok","themeId":"study","at":"2026-12-20T08:00:00+08:00","value":5},
    {"id":"ok","themeId":"study","at":"2026-12-20T09:00:00+08:00","value":6},
    {"id":"","themeId":"study","at":"2026-12-20T10:00:00+08:00","value":4},
    {"id":"huge","themeId":"study","at":"2026-12-20T11:00:00+08:00","value":1e300},
    {"id":"negative","themeId":"study","at":"2026-12-20T11:30:00+08:00","value":-1},
    {"id":"baddate","themeId":"study","date":"2026-02-30","at":"2026-02-28T11:00:00+08:00","value":3},
    {"id":"mismatch","themeId":"study","date":"2026-12-21","at":"2026-12-20T12:00:00+08:00","value":4},
    {"id":"edge","themeId":"study","date":"2026-12-20","at":"2026-12-20T13:00:00+08:00","value":1}
  ],
  "reminders":[
    {"id":"r","themeId":"study","kind":"daily","hour":8,"minute":0,"enabled":true},
    {"id":"r","themeId":"study","kind":"daily","hour":9,"minute":0,"enabled":true},
    {"id":"","themeId":"study","kind":"daily","hour":10,"minute":0,"enabled":true},
    {"id":"badhour","themeId":"study","kind":"daily","hour":24,"minute":0,"enabled":true},
    {"id":"badweek","themeId":"study","kind":"weekly","hour":8,"minute":0,"weekday":7,"enabled":true},
    {"id":"badday","themeId":"study","kind":"monthly","hour":8,"minute":0,"day":0,"enabled":true},
    {"id":"norm","themeId":"study","kind":"daily","hour":7,"minute":0,"weekday":4,"day":19,"enabled":true}
  ]
}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	_, found, err := LoadState(path)
	if err == nil || !found {
		t.Fatalf("语义坏记录应报错并 found=true: found=%v err=%v", found, err)
	}
	if !strings.Contains(err.Error(), "10 项") {
		t.Fatalf("语义坏记录报错未包含数量: %v", err)
	}
}
