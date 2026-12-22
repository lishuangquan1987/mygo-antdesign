package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/permissionflow"
	"github.com/egoist/mygo/ui"
	habitreminder "github.com/lishuangquan1987/mygo-antdesign/v2/habit-mobile/reminderplugin"
)

// nyLocation 固定用 America/New_York 验证夏令时春跳 / 秋回行为。
// 极端精简环境缺 tzdata 时跳过，避免误报。
func nyLocation(t *testing.T) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Skipf("缺少 America/New_York 时区数据: %v", err)
	}
	return loc
}

// H1：LastFired 必须指向现存提醒且是真实日历日；格式坏值按语义损坏走备份回退，
// 远未来值（仅 loadStateAt / NewHabitApp 有时钟时）同样视为损坏，孤儿键直接清理。
func TestLoadStateValidatesLastFired(t *testing.T) {
	now := time.Date(2026, 12, 21, 9, 0, 0, 0, testLoc)
	writeState := func(t *testing.T, raw string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "state.json")
		if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	const reminderJSON = `"reminders":[{"id":"r1","themeId":"study","kind":"daily","hour":8,"minute":0,"enabled":true}]`
	stateWith := func(lastFired string) string {
		return `{"version":2,` + reminderJSON + `,"lastFired":` + lastFired + `}`
	}

	t.Run("malformed value is semantic corruption", func(t *testing.T) {
		for _, bad := range []string{"zzz", "2026-12-20T00:00:00Z", "2026-02-30", "2026-1-5"} {
			path := writeState(t, stateWith(`{"r1":"`+bad+`"}`))
			_, found, err := LoadState(path)
			if err == nil || !found || !strings.Contains(err.Error(), "1 项") {
				t.Errorf("bad LastFired %q: found=%v err=%v，期望语义错误（1 项）", bad, found, err)
			}
		}
	})

	t.Run("malformed value backs up in NewHabitApp", func(t *testing.T) {
		raw := stateWith(`{"r1":"not-a-date"}`)
		path := writeState(t, raw)
		app := NewHabitApp(path, func() time.Time { return now }, nil)
		if app.corruptBackup == "" {
			t.Fatalf("坏 LastFired 未进入备份回退路径: notice=%q", app.notice.Peek())
		}
		if got, err := os.ReadFile(app.corruptBackup); err != nil || string(got) != raw {
			t.Fatalf("备份内容不符: err=%v got=%q", err, got)
		}
		if !strings.Contains(app.notice.Peek(), "已将原文件备份为") {
			t.Errorf("首屏未提示备份: %q", app.notice.Peek())
		}
	})

	t.Run("far future rejected by loadStateAt and backed up by NewHabitApp", func(t *testing.T) {
		raw := stateWith(`{"r1":"9999-12-31"}`)
		path := writeState(t, raw)
		if _, found, err := loadStateAt(path, now); err == nil || !found {
			t.Fatalf("远未来 LastFired 应被 loadStateAt 拒绝: found=%v err=%v", found, err)
		}
		if _, found, err := LoadState(path); err == nil || !found {
			t.Fatalf("LoadState（当前时钟）也应拒绝远未来 LastFired: found=%v err=%v", found, err)
		}
		app := NewHabitApp(path, func() time.Time { return now }, nil)
		if app.corruptBackup == "" {
			t.Fatalf("远未来 LastFired 未触发备份回退: notice=%q", app.notice.Peek())
		}
		if got, err := os.ReadFile(app.corruptBackup); err != nil || string(got) != raw {
			t.Fatalf("备份内容不符: err=%v got=%q", err, got)
		}
		if _, ok := app.data.LastFired["r1"]; ok {
			t.Errorf("回退演示数据后不应保留坏 LastFired: %v", app.data.LastFired)
		}
	})

	t.Run("clock rollback tolerance is two calendar days", func(t *testing.T) {
		for _, tc := range []struct {
			val     string
			wantErr bool
		}{
			{"2026-12-21", false}, // 当天
			{"2026-12-23", false}, // now + 2
			{"2026-12-24", true},  // now + 3
		} {
			path := writeState(t, stateWith(`{"r1":"`+tc.val+`"}`))
			_, found, err := loadStateAt(path, now)
			if (err != nil) != tc.wantErr || !found {
				t.Errorf("lastFired=%s: found=%v err=%v wantErr=%v", tc.val, found, err, tc.wantErr)
			}
		}
	})

	t.Run("orphan keys are pruned without error", func(t *testing.T) {
		raw := stateWith(`{"r1":"2026-12-20","ghost":"2026-12-20","r-1":"9999-12-31"}`)
		path := writeState(t, raw)
		got, found, err := loadStateAt(path, now)
		if err != nil || !found {
			t.Fatalf("仅孤儿 LastFired 不应视为损坏: found=%v err=%v", found, err)
		}
		if len(got.LastFired) != 1 || got.LastFired["r1"] != "2026-12-20" {
			t.Errorf("孤儿键未清理: %+v", got.LastFired)
		}
	})
}

// H1：孤儿 LastFired {"r-1":"9999-12-31"} 不再污染复用的新提醒 r-1；新提醒保存后
// 当场到点应能触发。
func TestHabitOrphanLastFiredPrunedAndNewReminderFires(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	now := time.Date(2026, 12, 21, 8, 0, 0, 0, testLoc)
	raw := `{"version":2,"checkins":[],"reminders":[],"lastFired":{"r-1":"9999-12-31","r-old":"2026-12-20"}}`
	if err := os.WriteFile(path, []byte(raw), 0o600); err != nil {
		t.Fatal(err)
	}
	app := NewHabitApp(path, func() time.Time { return now }, nil)
	app.autoRem = false
	if app.corruptBackup != "" {
		t.Fatalf("孤儿 LastFired 应被清理而非视为损坏: backup=%q notice=%q", app.corruptBackup, app.notice.Peek())
	}
	if len(app.data.LastFired) != 0 {
		t.Fatalf("孤儿键未清理: %v", app.data.LastFired)
	}
	if app.seq != 0 {
		t.Fatalf("孤儿键清理后 seq = %d，期望 0", app.seq)
	}
	tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()

	app.OpenNewReminder("study")
	app.remHour.Set(8)
	app.remMinute.Set(0)
	app.bumpData()
	tt.Frame()
	tt.Frame()
	if err := tt.Click("保存提醒"); err != nil {
		t.Fatalf("点击保存提醒失败: %v", err)
	}
	settleHabit(tt)
	if app.remOpen.Peek() {
		t.Fatalf("保存提醒未成功: note=%q", app.notice.Peek())
	}
	if len(app.data.Reminders) != 1 || app.data.Reminders[0].ID != "r-1" {
		t.Fatalf("新提醒应复用 r-1 且唯一: %+v", app.data.Reminders)
	}
	if v, ok := app.data.LastFired["r-1"]; ok {
		t.Fatalf("新提醒继承了陈旧 LastFired: %q", v)
	}
	if fired := app.CheckReminders(now); len(fired) != 1 {
		t.Fatalf("新提醒 08:00 未触发: fired=%d lastFired=%v", len(fired), app.data.LastFired)
	}
	if len(app.data.Checkins) != 0 {
		t.Fatalf("触发提醒不应写入打卡: %+v", app.data.Checkins)
	}
}

// H1：in-memory 陈旧 LastFired 在 AddReminder 时清除；maxIDSeq 扫描 LastFired 键，
// 远未来 / 损坏格式在 DueReminders 中不再压制触发，而 2 天内的超前仍去重。
func TestLastFiredDefenseInDepth(t *testing.T) {
	now := time.Date(2026, 12, 21, 8, 0, 0, 0, testLoc)
	t.Run("AddReminder clears stale entry and maxIDSeq scans LastFired", func(t *testing.T) {
		d := NewEmptyState()
		d.LastFired = map[string]string{"r-7": "2026-12-20"}
		if got := maxIDSeq(&d); got != 7 {
			t.Fatalf("maxIDSeq 应扫描 LastFired 键: got %d want 7", got)
		}
		app := newHabitAppWithData(d, "", func() time.Time { return now }, nil)
		if app.seq != 7 {
			t.Fatalf("seq = %d want 7", app.seq)
		}
		if id := app.newID("r"); id != "r-8" {
			t.Fatalf("newID 应避开 LastFired 中出现的 r-7: got %s", id)
		}
		if err := app.data.AddReminder(Reminder{ID: "r-7", ThemeID: "study", Kind: ReminderDaily, Hour: 8, Minute: 0, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		if v, ok := app.data.LastFired["r-7"]; ok {
			t.Fatalf("AddReminder 应清除同 ID 陈旧 LastFired: %q", v)
		}
		if fired := app.data.DueReminders(now); len(fired) != 1 {
			t.Fatalf("清理后 08:00 应触发: fired=%d", len(fired))
		}
	})

	t.Run("DueReminders ignores corrupt or far-future values", func(t *testing.T) {
		d := NewEmptyState()
		if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 8, Minute: 0, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		for _, bad := range []string{"9999-12-31", "zzz", "2026-12-20T00:00:00Z"} {
			d.LastFired["r1"] = bad
			if fired := d.DueReminders(now); len(fired) != 1 {
				t.Errorf("LastFired=%q 不应压制触发: fired=%d", bad, len(fired))
			}
			if got := d.LastFired["r1"]; got != "2026-12-21" {
				t.Errorf("LastFired=%q 触发后应覆盖为当天: got %q", bad, got)
			}
		}
		for _, ahead := range []string{"2026-12-21", "2026-12-22", "2026-12-23"} {
			d.LastFired["r1"] = ahead
			if fired := d.DueReminders(now); len(fired) != 0 {
				t.Errorf("超前 %s 在 2 天容忍内应去重: fired=%d", ahead, len(fired))
			}
		}
		d.LastFired["r1"] = "2026-12-24"
		if fired := d.DueReminders(now); len(fired) != 1 {
			t.Errorf("超前 3 天应视为损坏并触发: fired=%d", len(fired))
		}
	})
}

// O2：AddCheckin 与 AddReminder / LoadState 一致，拒绝重复 ID。
func TestAddCheckinRejectsDuplicateID(t *testing.T) {
	d := NewEmptyState()
	at := time.Date(2026, 12, 20, 9, 0, 0, 0, testLoc)
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "study", At: at, Value: 10}); err != nil {
		t.Fatalf("首条 AddCheckin: %v", err)
	}
	err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "study", At: at.Add(time.Hour), Value: 20})
	if err == nil || !strings.Contains(err.Error(), "打卡 ID 重复") {
		t.Fatalf("重复 ID 应被拒绝: err=%v", err)
	}
	if len(d.Checkins) != 1 || d.Checkins[0].Value != 10 {
		t.Fatalf("拒绝重复后数据不应改变: %+v", d.Checkins)
	}
	if err := d.AddCheckin(Checkin{ID: "  ", ThemeID: "study", At: at, Value: 1}); err == nil {
		t.Error("空白 ID 应被拒绝")
	}
	if updated, err := d.UpdateCheckin(Checkin{ID: "c1", ThemeID: "study", At: at, Value: 12}); err != nil || !updated {
		t.Fatalf("UpdateCheckin 不应受重复校验影响: updated=%v err=%v", updated, err)
	}
	if len(d.Checkins) != 1 || d.Checkins[0].Value != 12 {
		t.Fatalf("更新后数据不对: %+v", d.Checkins)
	}
}

// H2：春跳不存在的墙上时间跳过该日；秋回重复小时取较早一次并由 LastFired 去重。
func TestNextReminderAtDST(t *testing.T) {
	loc := nyLocation(t)
	daily := func(hour, minute int) Reminder {
		return Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: hour, Minute: minute, Enabled: true}
	}

	t.Run("spring forward skips nonexistent wall time", func(t *testing.T) {
		// 2027-03-14 02:00 EST → 03:00 EDT；02:30 不存在。
		now := time.Date(2027, 3, 13, 20, 0, 0, 0, loc)
		r := daily(2, 30)
		next := NextReminderAt(r, now)
		if got, want := next.Format(time.RFC3339), "2027-03-15T02:30:00-04:00"; got != want {
			t.Fatalf("daily 02:30 春跳后 next = %s，期望 %s", got, want)
		}
		if label := ReminderNextLabel(r, now); label != "3月15日 02:30" {
			t.Errorf("preview label = %q，期望 %q", label, "3月15日 02:30")
		}
		if next.Hour() != 2 || next.Minute() != 30 {
			t.Errorf("next 钟点被规范化: %v", next)
		}

		// 已进入春跳当天凌晨（仍不存在 02:30）同样跳到次日。
		early := time.Date(2027, 3, 14, 1, 0, 0, 0, loc)
		if got := NextReminderAt(r, early).Format(time.RFC3339); got != "2027-03-15T02:30:00-04:00" {
			t.Errorf("春跳当天 01:00 的 next = %s", got)
		}

		// 每周日 02:30：2027-03-14 是周日，跳过到 03-21。
		weekly := Reminder{ID: "r2", ThemeID: "study", Kind: ReminderWeekly, Hour: 2, Minute: 30, Weekday: 6, Enabled: true}
		if got, want := NextReminderAt(weekly, now).Format(time.RFC3339), "2027-03-21T02:30:00-04:00"; got != want {
			t.Errorf("weekly 周日 02:30 春跳 next = %s，期望 %s", got, want)
		}

		// 每月 14 日 02:30：2027-03-14 春跳跳过到 04-14。
		monthly := Reminder{ID: "r3", ThemeID: "study", Kind: ReminderMonthly, Hour: 2, Minute: 30, Day: 14, Enabled: true}
		if got, want := NextReminderAt(monthly, now).Format(time.RFC3339), "2027-04-14T02:30:00-04:00"; got != want {
			t.Errorf("monthly 14 日 02:30 春跳 next = %s，期望 %s", got, want)
		}
	})

	t.Run("fall back uses earlier occurrence and dedupes repeated hour", func(t *testing.T) {
		// 2027-11-07 02:00 EDT → 01:00 EST；01:30 出现两次，Go time.Date 取较早的 EDT 一次。
		now := time.Date(2027, 11, 6, 20, 0, 0, 0, loc)
		r := daily(1, 30)
		next := NextReminderAt(r, now)
		if got, want := next.Format(time.RFC3339), "2027-11-07T01:30:00-04:00"; got != want {
			t.Fatalf("秋回 next = %s，期望较早一次 %s", got, want)
		}
		if label := ReminderNextLabel(r, now); label != "明天 01:30" {
			t.Errorf("秋回 preview label = %q", label)
		}
		// 应用内按墙上时间命中：首次 01:30 EDT 触发并记 LastFired；第二次 01:30 EST 不重复。
		d := NewEmptyState()
		if err := d.AddReminder(r); err != nil {
			t.Fatal(err)
		}
		if fired := d.DueReminders(next); len(fired) != 1 || d.LastFired["r1"] != "2027-11-07" {
			t.Fatalf("首次 01:30 EDT 应触发并记录: fired=%d last=%v", len(fired), d.LastFired)
		}
		second := next.Add(time.Hour) // 01:30 EST
		if second.Format(time.RFC3339) != "2027-11-07T01:30:00-05:00" {
			t.Fatalf("测试前提失败: second = %s", second)
		}
		if fired := d.DueReminders(second); len(fired) != 0 {
			t.Errorf("重复小时第二次不应再次触发: fired=%d", len(fired))
		}
	})
}

// H3：春跳不存在的墙上时间不能静默保存为 01:30；SaveCheckin 拒绝并保留面板。
func TestHabitCheckinRejectsDSTGapTime(t *testing.T) {
	loc := nyLocation(t)
	now := time.Date(2027, 3, 14, 12, 0, 0, 0, loc) // 春跳当天中午
	d := NewEmptyState()
	app := newHabitAppWithData(d, "", func() time.Time { return now }, nil)
	app.autoRem = false

	app.OpenCheckin("study", time.Time{})
	if !sameDay(app.ciDate.Peek(), now) {
		t.Fatalf("面板日期应为 2027-03-14（纽约本地）: %v", app.ciDate.Peek())
	}
	app.ciHour.Set(2)
	app.ciMinute.Set(30)
	app.ciValue.Set(10)
	app.SaveCheckin()
	if len(app.data.Checkins) != 0 {
		t.Fatalf("不存在的 02:30 不应写入记录: %+v", app.data.Checkins)
	}
	if !app.ciOpen.Peek() {
		t.Fatal("校验失败后打卡面板应保持打开")
	}
	errText := app.ciErr.Peek()
	if !strings.Contains(errText, "不存在") || !strings.Contains(errText, "夏令时") {
		t.Fatalf("缺少时钟拨快校验提示: %q", errText)
	}

	// 合法时刻（03:30 EDT）和普通日期的 02:30 仍应被接受。
	app.ciHour.Set(3)
	app.ciMinute.Set(30)
	if at, ok := app.checkinAt(); !ok || at.Format(time.RFC3339) != "2027-03-14T03:30:00-04:00" {
		t.Errorf("03:30 EDT 应合法: ok=%v at=%s", ok, at.Format(time.RFC3339))
	}
	prevDay := time.Date(2027, 3, 13, 0, 0, 0, 0, loc)
	app.ciDate.Set(prevDay)
	app.ciHour.Set(2)
	app.ciMinute.Set(30)
	if at, ok := app.checkinAt(); !ok || at.Format(time.RFC3339) != "2027-03-13T02:30:00-05:00" {
		t.Errorf("前一天 02:30 EST 应合法: ok=%v at=%s", ok, at.Format(time.RFC3339))
	}
	// 秋回重复的 01:30 是合法墙上时间，应接受（Go 取较早一次）。
	app.ciDate.Set(time.Date(2027, 11, 7, 0, 0, 0, 0, loc))
	app.ciHour.Set(1)
	app.ciMinute.Set(30)
	if at, ok := app.checkinAt(); !ok || at.Format(time.RFC3339) != "2027-11-07T01:30:00-04:00" {
		t.Errorf("秋回 01:30 应合法: ok=%v at=%s", ok, at.Format(time.RFC3339))
	}
}

// H4：系统提醒同步的原生调用 panic 必须被 recover 并走既有失败状态机，不能打死进程。
func TestHabitSystemReminderSyncPanicRecovered(t *testing.T) {
	d := NewEmptyState()
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	app, tt, _ := newHabitTestApp(t, false, &d)
	hooks := &fakeSystemHooks{notif: permissionflow.Granted, exact: true}
	st := hooks.state()
	origSync := st.syncFn
	st.syncFn = func(context.Context, []habitreminder.Rule) (habitreminder.SyncResult, error) {
		panic("native bridge panic")
	}
	app.sys = st

	app.systemScheduleSync()
	waitSystemUntil(t, app, tt, "同步 panic 转为失败状态并恢复可重试", func() bool {
		st.mu.Lock()
		pending, serr := st.syncPending, st.syncErr
		st.mu.Unlock()
		note := app.sys.note.Peek()
		return !pending && strings.Contains(serr, "系统提醒同步异常") &&
			strings.Contains(note, "系统提醒同步失败") && strings.Contains(note, "native bridge panic")
	})
	st.mu.Lock()
	syncOK := st.syncOK
	st.mu.Unlock()
	if syncOK {
		t.Error("panic 后 syncOK 应为 false")
	}
	// 恢复原生实现后「重试同步」应正常成功，确认失败状态未卡死。
	st.syncFn = origSync
	app.retrySystemSync()
	waitSystemUntil(t, app, tt, "panic 后重试同步成功", func() bool {
		return hooks.ruleSets() == 1 && app.sys.note.Peek() == "已同步 1 条系统提醒"
	})
}
