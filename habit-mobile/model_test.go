package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var testLoc = time.FixedZone("CST", 8*3600)

func testNow() time.Time {
	return time.Date(2026, 12, 20, 15, 30, 0, 0, testLoc)
}

func TestBuiltinThemes(t *testing.T) {
	themes := BuiltinThemes()
	if len(themes) != 6 {
		t.Fatalf("内置主题数 = %d，期望 6", len(themes))
	}
	seen := map[string]bool{}
	names := map[string]bool{}
	for _, th := range themes {
		if th.ID == "" || th.Name == "" || th.Unit == "" || th.Target <= 0 || th.IconKey == "" || th.ColorKey == "" {
			t.Errorf("主题定义不完整: %+v", th)
		}
		if seen[th.ID] {
			t.Errorf("主题 ID 重复: %s", th.ID)
		}
		seen[th.ID] = true
		names[th.Name] = true
		if got, ok := builtinTheme(th.ID); !ok || got != th {
			t.Errorf("builtinTheme(%q) = %+v/%v，期望 %+v", th.ID, got, ok, th)
		}
	}
	for _, want := range []string{"学习", "减肥", "跑步", "阅读", "喝水", "冥想"} {
		if !names[want] {
			t.Errorf("内置主题缺少 %q", want)
		}
	}
}

func TestDemoStateSeeded(t *testing.T) {
	now := testNow()
	d := DemoState(now)
	if len(d.Checkins) < 100 {
		t.Fatalf("演示记录过少: %d", len(d.Checkins))
	}
	today := d.CheckinsOn(now)
	if len(today) != 4 {
		t.Fatalf("今日演示记录 = %d，期望 4", len(today))
	}
	wants := map[string]float64{"study": 45, "water": 4, "running": 5, "reading": 20}
	for id, want := range wants {
		if got := d.TodaySum(id, now); got != want {
			t.Errorf("今日 %s 合计 = %v，期望 %v", id, got, want)
		}
	}
	for _, c := range d.Checkins {
		if c.At.After(now) {
			t.Errorf("演示数据不应有未来时间: %+v (now=%v)", c, now)
		}
		if _, ok := builtinTheme(c.ThemeID); !ok {
			t.Errorf("演示数据主题未知: %+v", c)
		}
	}
	if len(d.Reminders) != 6 {
		t.Fatalf("演示提醒 = %d，期望 6", len(d.Reminders))
	}
	kinds := map[string]int{}
	for _, r := range d.Reminders {
		if err := ValidateReminder(r); err != nil {
			t.Errorf("演示提醒无效: %+v: %v", r, err)
		}
		kinds[r.Kind]++
	}
	for _, k := range []string{ReminderDaily, ReminderWeekly, ReminderMonthly} {
		if kinds[k] == 0 {
			t.Errorf("演示提醒缺少 %s 规则", k)
		}
	}
	// 年视图 12 个月都应有数据（演示数据横跨约 10 个月）。
	year := BuildSeries(&d, "study", now, TrendYear)
	nonZero := 0
	for _, b := range year.Buckets {
		if b.Count > 0 {
			nonZero++
		}
	}
	if nonZero < 10 {
		t.Errorf("年视图有数据的月份 = %d，期望至少 10：%+v", nonZero, year.Buckets)
	}
	// 两个 DemoState 调用应产生一致的数据。
	again := DemoState(now)
	if len(again.Checkins) != len(d.Checkins) || again.Checkins[0] != d.Checkins[0] || again.Reminders[0] != d.Reminders[0] {
		t.Error("DemoState 应为确定性数据")
	}
}

func TestAddDeleteCheckin(t *testing.T) {
	d := NewEmptyState()
	now := testNow()
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "nope", At: now, Value: 1}); err == nil {
		t.Error("未知主题应报错")
	}
	for _, v := range []float64{0, -1, math.NaN(), math.Inf(1), 10000} {
		if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "study", At: now, Value: v}); err == nil {
			t.Errorf("非法数值 %v 应报错", v)
		}
	}
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "study", Value: 30}); err == nil {
		t.Error("零值时间应报错")
	}
	if len(d.Checkins) != 0 {
		t.Fatalf("非法记录不应写入: %+v", d.Checkins)
	}
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "study", At: now.Add(-2 * time.Hour), Value: 30, Note: "  背单词  "}); err != nil {
		t.Fatalf("添加有效记录失败: %v", err)
	}
	if err := d.AddCheckin(Checkin{ID: "c2", ThemeID: "water", At: now.Add(-time.Hour), Value: 2}); err != nil {
		t.Fatalf("添加有效记录失败: %v", err)
	}
	if d.Checkins[0].Note != "背单词" {
		t.Errorf("备注应去除首尾空白，得到 %q", d.Checkins[0].Note)
	}
	got := d.CheckinsOn(now)
	if len(got) != 2 || got[0].ID != "c2" || got[1].ID != "c1" {
		t.Errorf("CheckinsOn 应按时间从新到旧: %+v", got)
	}
	yesterday := now.AddDate(0, 0, -1)
	if len(d.CheckinsOn(yesterday)) != 0 {
		t.Error("昨天不应有记录")
	}
	if d.DeleteCheckin("missing") {
		t.Error("删除不存在的记录应返回 false")
	}
	if !d.DeleteCheckin("c1") || len(d.Checkins) != 1 || d.Checkins[0].ID != "c2" {
		t.Errorf("删除 c1 后记录不对: %+v", d.Checkins)
	}
	// 更新记录：校验数值 / 时间 / 主题，保留 ID 与原位置；找不到返回 false。
	updatedAt := now.Add(-30 * time.Minute)
	updated, err := d.UpdateCheckin(Checkin{ID: "c2", ThemeID: "water", At: updatedAt, Value: 3, Note: "  改过备注  "})
	if err != nil || !updated {
		t.Fatalf("UpdateCheckin 有效记录失败: updated=%v err=%v", updated, err)
	}
	if len(d.Checkins) != 1 || d.Checkins[0].ID != "c2" || d.Checkins[0].Value != 3 || !d.Checkins[0].At.Equal(updatedAt) || d.Checkins[0].Note != "改过备注" {
		t.Errorf("更新后的记录不对: %+v", d.Checkins)
	}
	if updated, err := d.UpdateCheckin(Checkin{ID: "missing", ThemeID: "water", At: updatedAt, Value: 3}); updated || err != nil {
		t.Errorf("更新不存在 ID: updated=%v err=%v，期望 false/nil", updated, err)
	}
	if _, err := d.UpdateCheckin(Checkin{ID: "c2", ThemeID: "water", At: updatedAt, Value: 0}); err == nil {
		t.Error("更新为非法数值应报错")
	}
	if _, err := d.UpdateCheckin(Checkin{ID: "c2", ThemeID: "water", At: time.Time{}, Value: 3}); err == nil {
		t.Error("更新为零值时间应报错")
	}
	if _, err := d.UpdateCheckin(Checkin{ID: "c2", ThemeID: "ghost", At: updatedAt, Value: 3}); err == nil {
		t.Error("更新为未知主题应报错")
	}
	if d.Checkins[0].Value != 3 {
		t.Error("非法更新不应修改原记录")
	}
}

func TestTodayThemesAndStreaks(t *testing.T) {
	d := NewEmptyState()
	now := testNow()
	add := func(theme string, daysAgo int, value float64, hour int) {
		t.Helper()
		at := dayStart(now).AddDate(0, 0, -daysAgo).Add(time.Duration(hour) * time.Hour)
		if err := d.AddCheckin(Checkin{ID: theme + "-" + dayKey(at), ThemeID: theme, At: at, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	// 学习：昨天、前天有，今天还没有 → 连续 2 天。
	add("study", 1, 50, 9)
	add("study", 2, 70, 9)
	// 阅读：今天两次，共 35 页，达到目标 20 → Done；连续 1 天。
	add("reading", 0, 15, 8)
	add("reading", 0, 20, 12)
	// 喝水：只在 3 天前 → 连续 0 天。
	add("water", 3, 8, 10)
	if got := d.ThemeStreak("study", now); got != 2 {
		t.Errorf("study 连续天数 = %d，期望 2（今天未打卡沿用昨天）", got)
	}
	if got := d.ThemeStreak("running", now); got != 0 {
		t.Errorf("running 连续天数 = %d，期望 0", got)
	}
	add("study", 0, 60, 11)
	if got := d.ThemeStreak("study", now); got != 3 {
		t.Errorf("study 今日打卡后连续天数 = %d，期望 3", got)
	}
	if got := d.OverallStreak(now); got < 1 {
		t.Errorf("整体连续天数 = %d，期望至少 1", got)
	}
	themes := d.TodayThemes(now)
	byID := map[string]TodayTheme{}
	for _, v := range themes {
		byID[v.Theme.ID] = v
	}
	if v := byID["reading"]; !v.Done || v.Sum != 35 || v.Count != 2 || v.Progress != 100 {
		t.Errorf("阅读今日汇总不对: %+v", v)
	}
	if v := byID["study"]; !v.Done || v.Sum != 60 || v.Count != 1 || math.Abs(v.Progress-100) > 1e-9 {
		t.Errorf("学习今日汇总不对: %+v", v)
	}
	if v := byID["water"]; v.Sum != 0 || v.Done || v.Progress != 0 {
		t.Errorf("喝水今日汇总不对: %+v", v)
	}
	sum := d.TodaySummary(now)
	if sum.CheckinCount != 3 || sum.ThemesDone != 2 || sum.ThemeCount != 6 || sum.Streak < 1 {
		t.Errorf("TodaySummary = %+v", sum)
	}
}

func TestReminderDueRules(t *testing.T) {
	monday := time.Date(2026, 12, 21, 8, 0, 0, 0, testLoc) // 周一
	if weekdayIndex(monday.Weekday()) != 0 {
		t.Fatalf("测试日期应为周一: %v", monday.Weekday())
	}
	daily := Reminder{ID: "d", ThemeID: "study", Kind: ReminderDaily, Hour: 8, Minute: 0, Enabled: true}
	feb28 := time.Date(2027, 2, 28, 8, 0, 0, 0, testLoc)
	feb27 := time.Date(2027, 2, 27, 8, 0, 0, 0, testLoc)
	jan31 := time.Date(2027, 1, 31, 8, 0, 0, 0, testLoc)
	monthsOn31 := Reminder{ID: "m31", ThemeID: "running", Kind: ReminderMonthly, Day: 31, Hour: 8, Minute: 0, Enabled: true}
	monthsOn30 := Reminder{ID: "m30", ThemeID: "running", Kind: ReminderMonthly, Day: 30, Hour: 8, Minute: 0, Enabled: true}
	weeklyMon := Reminder{ID: "w", ThemeID: "fitness", Kind: ReminderWeekly, Weekday: 0, Hour: 8, Minute: 0, Enabled: true}
	weeklySun := Reminder{ID: "ws", ThemeID: "reading", Kind: ReminderWeekly, Weekday: 6, Hour: 8, Minute: 0, Enabled: true}
	cases := []struct {
		name string
		r    Reminder
		at   time.Time
		want bool
	}{
		{"daily due", daily, monday, true},
		{"daily wrong minute", daily, monday.Add(time.Minute), false},
		{"daily disabled", Reminder{ID: "x", ThemeID: "study", Kind: ReminderDaily, Hour: 8, Minute: 0, Enabled: false}, monday, false},
		{"weekly due monday", weeklyMon, monday, true},
		{"weekly not tuesday", weeklyMon, monday.AddDate(0, 0, 1), false},
		{"weekly sunday", weeklySun, monday.AddDate(0, 0, -1), true},
		{"monthly day 31 jan", monthsOn31, jan31, true},
		{"monthly day 31 feb clamps to 28", monthsOn31, feb28, true},
		{"monthly day 31 feb 27 no", monthsOn31, feb27, false},
		{"monthly day 30 clamps to feb 28", monthsOn30, feb28, true},
	}
	for _, tc := range cases {
		if got := reminderDue(tc.r, tc.at); got != tc.want {
			t.Errorf("%s: reminderDue(%s @ %v) = %v，期望 %v", tc.name, tc.r.Kind, tc.at, got, tc.want)
		}
	}
	// 闰年 2 月 29 日：31 号规则也应落在 29 日。
	leap := time.Date(2028, 2, 29, 8, 0, 0, 0, testLoc)
	if !reminderDue(monthsOn31, leap) {
		t.Error("闰年 2 月的 31 号提醒应落在 29 日")
	}
}

func TestReminderCRUDAndFiring(t *testing.T) {
	d := NewEmptyState()
	now := time.Date(2026, 12, 21, 8, 0, 0, 0, testLoc)
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "nope", Kind: ReminderDaily, Hour: 8}); err == nil {
		t.Error("未知主题应报错")
	}
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: "yearly", Hour: 8}); err == nil {
		t.Error("未知重复方式应报错")
	}
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 24}); err == nil {
		t.Error("非法小时应报错")
	}
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderWeekly, Hour: 8, Weekday: 7}); err == nil {
		t.Error("非法星期应报错")
	}
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "study", Kind: ReminderMonthly, Hour: 8, Day: 0}); err == nil {
		t.Error("非法日期应报错")
	}
	r1 := Reminder{ID: "r1", ThemeID: "study", Kind: ReminderDaily, Hour: 8, Minute: 0, Enabled: true}
	r2 := Reminder{ID: "r2", ThemeID: "water", Kind: ReminderWeekly, Hour: 8, Minute: 0, Weekday: 0, Enabled: true}
	r3 := Reminder{ID: "r3", ThemeID: "running", Kind: ReminderMonthly, Hour: 8, Minute: 0, Day: 21, Enabled: false}
	for _, r := range []Reminder{r1, r2, r3} {
		if err := d.AddReminder(r); err != nil {
			t.Fatalf("AddReminder(%+v): %v", r, err)
		}
	}
	if err := d.AddReminder(r1); err == nil {
		t.Error("重复 ID 应报错")
	}
	if got := ReminderSummary(r1); got != "每天 08:00" {
		t.Errorf("ReminderSummary daily = %q", got)
	}
	if got := ReminderSummary(r2); got != "每周一 08:00" {
		t.Errorf("ReminderSummary weekly = %q", got)
	}
	if got := ReminderSummary(r3); got != "每月 21 日 08:00" {
		t.Errorf("ReminderSummary monthly = %q", got)
	}
	// 周一 08:00：r1、r2 响，r3 暂停。
	fired := d.DueReminders(now)
	if len(fired) != 2 || fired[0].ID != "r1" || fired[1].ID != "r2" {
		t.Fatalf("首次触发 = %+v，期望 r1,r2", fired)
	}
	if d.LastFired["r1"] != "2026-12-21" || d.LastFired["r2"] != "2026-12-21" {
		t.Errorf("LastFired 未记录: %+v", d.LastFired)
	}
	// 同一分钟再检查不应重复触发。
	if again := d.DueReminders(now); len(again) != 0 {
		t.Errorf("同一分钟重复触发: %+v", again)
	}
	// 第二天同一时间：r1 再响；r2 周一规则不响。
	next := now.AddDate(0, 0, 1)
	if fired := d.DueReminders(next); len(fired) != 1 || fired[0].ID != "r1" {
		t.Errorf("周二触发 = %+v，期望仅 r1", fired)
	}
	// 开启 r3：21 号每月规则应可响。
	if !d.SetReminderEnabled("r3", true) {
		t.Error("SetReminderEnabled r3 应成功")
	}
	if fired := d.DueReminders(now); len(fired) != 1 || fired[0].ID != "r3" {
		t.Errorf("开启后 r3 应触发: %+v", fired)
	}
	if d.SetReminderEnabled("missing", true) {
		t.Error("不存在的提醒应返回 false")
	}
	// 更新 r1 时间：清除 LastFired，新时间可再次触发。
	r1updated := r1
	r1updated.Hour = 9
	if !d.UpdateReminder(r1updated) {
		t.Error("UpdateReminder r1 应成功")
	}
	if _, ok := d.LastFired["r1"]; ok {
		t.Error("更新提醒后应清除 LastFired")
	}
	at9 := time.Date(2026, 12, 21, 9, 0, 0, 0, testLoc)
	if fired := d.DueReminders(at9); len(fired) != 1 || fired[0].ID != "r1" {
		t.Errorf("新时间应触发 r1: %+v", fired)
	}
	if d.UpdateReminder(Reminder{ID: "missing", ThemeID: "study", Kind: ReminderDaily, Hour: 9}) {
		t.Error("UpdateReminder 不存在的 ID 应返回 false")
	}
	if got := d.RemindersForTheme("study"); len(got) != 1 || got[0].ID != "r1" || got[0].Hour != 9 {
		t.Errorf("RemindersForTheme(study) = %+v", got)
	}
	if !d.DeleteReminder("r2") || len(d.Reminders) != 2 || len(d.RemindersForTheme("water")) != 0 {
		t.Errorf("DeleteReminder r2 后不对: %+v", d.Reminders)
	}
	if d.DeleteReminder("missing") {
		t.Error("删除不存在的提醒应返回 false")
	}
}

func TestReminderNotification(t *testing.T) {
	title, body := ReminderNotification(Reminder{ID: "r", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Enabled: true})
	if title != "小步打卡 · 学习" {
		t.Errorf("通知标题 = %q", title)
	}
	if !strings.Contains(body, "学习") || !strings.Contains(body, "60 分钟") {
		t.Errorf("通知正文缺少主题目标: %q", body)
	}
}

func TestNextReminderTimes(t *testing.T) {
	now := testNow() // 2026-12-20 周日 15:30
	mk := func(kind string, hour, minute, weekday, day int) Reminder {
		return Reminder{ID: "r", ThemeID: "study", Kind: kind, Hour: hour, Minute: minute, Weekday: weekday, Day: day, Enabled: true}
	}
	cases := []struct {
		name string
		r    Reminder
		want time.Time
		text string
	}{
		{"daily later today", mk(ReminderDaily, 20, 0, 0, 0), time.Date(2026, 12, 20, 20, 0, 0, 0, testLoc), "今天 20:00"},
		{"daily at now minute", mk(ReminderDaily, 15, 30, 0, 0), time.Date(2026, 12, 20, 15, 30, 0, 0, testLoc), "今天 15:30"},
		{"daily passed -> tomorrow", mk(ReminderDaily, 15, 29, 0, 0), time.Date(2026, 12, 21, 15, 29, 0, 0, testLoc), "明天 15:29"},
		{"weekly today", mk(ReminderWeekly, 21, 0, 6, 0), time.Date(2026, 12, 20, 21, 0, 0, 0, testLoc), "今天 21:00"},
		{"weekly tomorrow", mk(ReminderWeekly, 7, 30, 0, 0), time.Date(2026, 12, 21, 7, 30, 0, 0, testLoc), "明天 07:30"},
		{"weekly passed -> next week", mk(ReminderWeekly, 7, 30, 6, 0), time.Date(2026, 12, 27, 7, 30, 0, 0, testLoc), "12月27日 07:30"},
		{"monthly this month", mk(ReminderMonthly, 8, 0, 0, 31), time.Date(2026, 12, 31, 8, 0, 0, 0, testLoc), "12月31日 08:00"},
		{"monthly next year", mk(ReminderMonthly, 8, 0, 0, 1), time.Date(2027, 1, 1, 8, 0, 0, 0, testLoc), "2027年1月1日 08:00"},
		{"monthly next year 15", mk(ReminderMonthly, 6, 45, 0, 15), time.Date(2027, 1, 15, 6, 45, 0, 0, testLoc), "2027年1月15日 06:45"},
		{"monthly passed today", mk(ReminderMonthly, 8, 0, 0, 20), time.Date(2027, 1, 20, 8, 0, 0, 0, testLoc), "2027年1月20日 08:00"},
	}
	for _, tc := range cases {
		got := NextReminderAt(tc.r, now)
		if !got.Equal(tc.want) {
			t.Errorf("%s: NextReminderAt = %v，期望 %v", tc.name, got, tc.want)
		}
		if text := ReminderNextLabel(tc.r, now); text != tc.text {
			t.Errorf("%s: ReminderNextLabel = %q，期望 %q", tc.name, text, tc.text)
		}
	}
	// 暂停的提醒仍可预览下一次时间（只是不触发）。
	paused := mk(ReminderDaily, 20, 0, 0, 0)
	paused.Enabled = false
	if got := NextReminderAt(paused, now); !got.Equal(time.Date(2026, 12, 20, 20, 0, 0, 0, testLoc)) {
		t.Errorf("暂停提醒的下次时间 = %v", got)
	}
	// 月末钳制下的下一次：2027-02-28 08:00 已过 → 下一次 3 月 31 日。
	feb28 := time.Date(2027, 2, 28, 8, 5, 0, 0, testLoc)
	if got, want := NextReminderAt(mk(ReminderMonthly, 8, 0, 0, 31), feb28), time.Date(2027, 3, 31, 8, 0, 0, 0, testLoc); !got.Equal(want) {
		t.Errorf("月末钳制下次时间 = %v，期望 %v", got, want)
	}
	if got, want := NextReminderAt(mk(ReminderMonthly, 8, 0, 0, 30), time.Date(2027, 2, 28, 7, 59, 0, 0, testLoc)), time.Date(2027, 2, 28, 8, 0, 0, 0, testLoc); !got.Equal(want) {
		t.Errorf("2 月 30 日规则应落在 2 月 28 日 08:00: got %v want %v", got, want)
	}
	// 无效规则返回零值 / 空文案。
	bad := mk(ReminderDaily, 24, 0, 0, 0)
	if !NextReminderAt(bad, now).IsZero() || ReminderNextLabel(bad, now) != "" {
		t.Error("非法规则应返回零值 / 空文案")
	}
}

func TestBuildSeries(t *testing.T) {
	now := testNow()
	d := NewEmptyState()
	add := func(theme string, at time.Time, v float64) {
		t.Helper()
		if err := d.AddCheckin(Checkin{ID: theme + at.Format("20060102"), ThemeID: theme, At: at, Value: v}); err != nil {
			t.Fatal(err)
		}
	}
	dec14 := time.Date(2026, 12, 14, 9, 0, 0, 0, testLoc)
	add("study", dec14, 60)
	add("study", now.Add(-2*time.Hour), 45)
	add("water", now.Add(-3*time.Hour), 8)
	// 添加窗口之外的记录，不应进入统计。
	add("study", time.Date(2026, 11, 20, 23, 0, 0, 0, testLoc), 999)
	add("study", time.Date(2026, 1, 1, 9, 0, 0, 0, testLoc), 30) // 年窗口首月内

	day := BuildSeries(&d, "study", now, TrendDay)
	if len(day.Buckets) != 7 || day.Buckets[0].Start != dayStart(dec14) || day.Buckets[6].Start != dayStart(now) {
		t.Fatalf("天桶不正确: %+v", day.Buckets)
	}
	if day.Buckets[0].Value != 60 || day.Buckets[0].Count != 1 || day.Buckets[6].Value != 45 {
		t.Errorf("天桶合计不对: first=%+v last=%+v", day.Buckets[0], day.Buckets[6])
	}
	if day.Total != 105 || day.Count != 2 || math.Abs(day.Average-15) > 1e-9 {
		t.Errorf("天统计 total=%v count=%v avg=%v", day.Total, day.Count, day.Average)
	}
	if day.Max != 60 || day.MaxLabel != "12月14日 周一" {
		t.Errorf("天最大值 = %v @ %q", day.Max, day.MaxLabel)
	}
	if !day.HasData || day.Buckets[0].Label != "周一" || day.Buckets[6].Label != "周日" {
		t.Errorf("天标签/HasData 不对: %+v", day.Buckets)
	}

	month := BuildSeries(&d, "study", now, TrendMonth)
	if len(month.Buckets) != 30 || month.Buckets[0].Start != time.Date(2026, 11, 21, 0, 0, 0, 0, testLoc) {
		t.Fatalf("月窗口起点不对: %+v", month.Buckets[0])
	}
	if month.Buckets[0].Label != "11/21" || month.Buckets[29].Label != "12/20" {
		t.Errorf("月桶标签 = %q..%q", month.Buckets[0].Label, month.Buckets[29].Label)
	}
	if month.Total != 105 || month.Count != 2 {
		t.Errorf("月窗口合计 = %v/%v，期望排除 11/20 的 999：%+v", month.Total, month.Count, month.Buckets[0])
	}
	if math.Abs(month.Average-105.0/30.0) > 1e-9 {
		t.Errorf("月均 = %v", month.Average)
	}
	// 日均基础上再验证月视图里 60 在 12/14。
	foundDec14 := false
	for _, b := range month.Buckets {
		if b.Start.Equal(dayStart(dec14)) && b.Value == 60 {
			foundDec14 = true
		}
	}
	if !foundDec14 {
		t.Error("月视图未包含 12/14 的 60")
	}

	year := BuildSeries(&d, "study", now, TrendYear)
	if len(year.Buckets) != 12 || year.Buckets[0].Start != time.Date(2026, 1, 1, 0, 0, 0, 0, testLoc) || year.Buckets[11].Start != time.Date(2026, 12, 1, 0, 0, 0, 0, testLoc) {
		t.Fatalf("年桶范围不对: %+v .. %+v", year.Buckets[0], year.Buckets[11])
	}
	// 11/20 在 30 天窗口之外，但属于年窗口的 2026-11，应计入 999。
	if year.Buckets[0].Value != 30 || year.Buckets[10].Value != 999 || year.Buckets[11].Value != 105 || year.Total != 1134 || year.Count != 4 {
		t.Errorf("年聚合不对: %+v total=%v count=%v", year.Buckets, year.Total, year.Count)
	}
	if year.Buckets[0].Label != "1月" || year.Buckets[11].Label != "12月" || year.Buckets[0].FullLabel != "2026年1月" {
		t.Errorf("年标签不对: %+v", year.Buckets[0])
	}
	if math.Abs(year.Average-1134.0/12.0) > 1e-9 {
		t.Errorf("年均（月均） = %v", year.Average)
	}
	if got := year.Theme.Name; got != "学习" {
		t.Errorf("series theme = %q", got)
	}

	empty := BuildSeries(&d, "meditation", now, TrendDay)
	if empty.HasData || empty.Total != 0 || len(empty.Buckets) != 7 || empty.MaxLabel != "" {
		t.Errorf("空主题 series 不对: %+v", empty)
	}
	// 跨年：现在的 12 个月窗口是 2026-01..2026-12；1 月的 30 应计入。
	jan := BuildSeries(&d, "study", time.Date(2026, 1, 15, 12, 0, 0, 0, testLoc), TrendYear)
	if len(jan.Buckets) != 12 || jan.Buckets[0].Start != time.Date(2025, 2, 1, 0, 0, 0, 0, testLoc) || jan.Buckets[11].Start != time.Date(2026, 1, 1, 0, 0, 0, 0, testLoc) {
		t.Errorf("跨年窗口不对: %+v .. %+v", jan.Buckets[0], jan.Buckets[11])
	}
	if jan.Buckets[11].Value != 30 {
		t.Errorf("跨年窗口的 2026-01 = %v，期望 30", jan.Buckets[11].Value)
	}
}

func TestPersistenceRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "nested", "state.json")
	if _, found, err := LoadState(path); err != nil || found {
		t.Fatalf("缺失文件应 found=false: found=%v err=%v", found, err)
	}
	now := testNow()
	d := DemoState(now)
	d.Dark = true
	d.LastFired = map[string]string{"seed-r-study": "2026-12-20"}
	if err := SaveState(path, d); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Errorf("临时文件应已清理: err=%v", err)
	}
	got, found, err := LoadState(path)
	if err != nil || !found {
		t.Fatalf("LoadState: found=%v err=%v", found, err)
	}
	if !got.Dark || len(got.Checkins) != len(d.Checkins) || len(got.Reminders) != len(d.Reminders) {
		t.Errorf("往返后不一致: dark=%v checkins=%d/%d reminders=%d/%d", got.Dark, len(got.Checkins), len(d.Checkins), len(got.Reminders), len(d.Reminders))
	}
	if !got.Checkins[0].At.Equal(d.Checkins[0].At) || got.Checkins[0].ID != d.Checkins[0].ID || got.Checkins[0].Value != d.Checkins[0].Value || got.Checkins[0].Note != d.Checkins[0].Note {
		t.Errorf("首条记录往返不一致: %+v vs %+v", got.Checkins[0], d.Checkins[0])
	}
	if got.LastFired["seed-r-study"] != "2026-12-20" || got.Version != stateVersion {
		t.Errorf("LastFired/Version 往返不一致: %+v v=%d", got.LastFired, got.Version)
	}
	// 陈旧数据过滤：未知主题、零值、非法规则应被剔除。
	bad := `{"version":1,"checkins":[{"id":"bad","themeId":"ghost","at":"2026-12-20T08:00:00+08:00","value":3},{"id":"ok","themeId":"study","at":"2026-12-20T09:00:00+08:00","value":4}],"reminders":[{"id":"rbad","themeId":"study","kind":"daily","hour":30,"minute":0,"enabled":true}]}`
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	got, found, err = LoadState(path)
	if err != nil || !found || len(got.Checkins) != 1 || got.Checkins[0].ID != "ok" || len(got.Reminders) != 0 {
		t.Errorf("坏记录清理不对: found=%v err=%v checkins=%+v reminders=%+v", found, err, got.Checkins, got.Reminders)
	}
	if err := os.WriteFile(path, []byte("{oops"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, found, err := LoadState(path); err == nil || !found {
		t.Errorf("损坏 JSON 应报错并 found=true: found=%v err=%v", found, err)
	}
}

func TestCustomThemeLifecycle(t *testing.T) {
	d := NewEmptyState()
	th := Theme{ID: "theme-1", Name: " 练字 ", Desc: " 每天练字 20 分钟 ", IconKey: "star", ColorKey: "pink", Unit: " 页 ", Target: 20}
	if err := d.AddCustomTheme(th); err != nil {
		t.Fatalf("AddCustomTheme: %v", err)
	}
	got, ok := d.Theme("theme-1")
	if !ok || got.Name != "练字" || got.Desc != "每天练字 20 分钟" || got.Unit != "页" || got.Target != 20 || got.IconKey != "star" || got.ColorKey != "pink" {
		t.Errorf("自定义主题 trim / 存储不对: ok=%v %+v", ok, got)
	}
	if len(d.CustomThemes) != 1 || len(d.Themes()) != 7 {
		t.Errorf("主题数量不对: custom=%d all=%d", len(d.CustomThemes), len(d.Themes()))
	}
	if _, ok := d.Theme("study"); !ok {
		t.Error("内置主题查询应仍可用")
	}
	if _, ok := d.Theme("missing"); ok {
		t.Error("不存在的主题不应查到")
	}

	now := testNow()
	if err := d.AddCheckin(Checkin{ID: "cc1", ThemeID: "theme-1", At: now, Value: 5}); err != nil {
		t.Fatalf("自定义主题应可打卡: %v", err)
	}
	if err := d.AddReminder(Reminder{ID: "cr1", ThemeID: "theme-1", Kind: ReminderDaily, Hour: 9, Minute: 0, Enabled: true}); err != nil {
		t.Fatalf("自定义主题应可设提醒: %v", err)
	}
	d.LastFired["cr1"] = "2026-12-20"
	themes := d.TodayThemes(now)
	last := themes[len(themes)-1]
	if last.Theme.ID != "theme-1" || last.Sum != 5 || last.Theme.Target != 20 || last.Progress != 25 {
		t.Errorf("自定义主题今日汇总不对: %+v", last)
	}
	if summary := d.TodaySummary(now); summary.ThemeCount != 7 {
		t.Errorf("TodaySummary.ThemeCount = %d，期望 7", summary.ThemeCount)
	}
	series := BuildSeries(&d, "theme-1", now, TrendDay)
	if !series.HasData || series.Total != 5 || series.Theme.Name != "练字" || series.Buckets[6].Value != 5 {
		t.Errorf("自定义主题趋势不对: %+v", series)
	}
	title, body := d.ReminderNotification(Reminder{ID: "cr1", ThemeID: "theme-1", Kind: ReminderDaily, Hour: 9, Enabled: true})
	if title != "小步打卡 · 练字" || !strings.Contains(body, "20 页") || !strings.Contains(body, "练字") {
		t.Errorf("自定义主题通知不对: %q / %q", title, body)
	}

	// 各类非法输入都应拒绝，且不污染已有自定义主题。
	long := func(n int) string { return strings.Repeat("字", n) }
	invalid := []struct {
		name string
		th   Theme
		want string
	}{
		{"empty name", Theme{ID: "x1", Name: "  ", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "请填写主题名称"},
		{"long name", Theme{ID: "x2", Name: long(9), IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "主题名称最多 8 个字"},
		{"long desc", Theme{ID: "x3", Name: "新主题三", Desc: long(25), IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "主题说明最多 24 个字"},
		{"dup builtin name", Theme{ID: "x4", Name: "学习", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "已有同名主题"},
		{"dup custom name", Theme{ID: "x5", Name: "练字", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "已有同名主题"},
		{"empty unit", Theme{ID: "x6", Name: "新主题六", IconKey: "star", ColorKey: "pink", Unit: " ", Target: 20}, "请填写指标单位"},
		{"long unit", Theme{ID: "x7", Name: "新主题七", IconKey: "star", ColorKey: "pink", Unit: long(5), Target: 20}, "指标单位最多 4 个字"},
		{"zero target", Theme{ID: "x8", Name: "新主题八", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 0}, "每日目标需在 1–9999 之间"},
		{"too large target", Theme{ID: "x9", Name: "新主题九", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 10000}, "每日目标需在 1–9999 之间"},
		{"bad icon", Theme{ID: "x10", Name: "新主题十", IconKey: "nope", ColorKey: "pink", Unit: "页", Target: 20}, "请选择主题图标"},
		{"bad color", Theme{ID: "x11", Name: "新主题十一", IconKey: "star", ColorKey: "nope", Unit: "页", Target: 20}, "请选择主题颜色"},
		{"empty id", Theme{ID: " ", Name: "新主题十二", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "主题 ID 不可为空"},
		{"dup id", Theme{ID: "theme-1", Name: "新主题十三", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "主题 ID 重复"},
		{"reserved builtin id", Theme{ID: "study", Name: "新主题十四", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}, "主题 ID 重复"},
	}
	for _, tc := range invalid {
		err := d.AddCustomTheme(tc.th)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: err=%v，期望包含 %q", tc.name, err, tc.want)
		}
	}
	if len(d.CustomThemes) != 1 {
		t.Errorf("非法输入后自定义主题数 = %d，期望 1", len(d.CustomThemes))
	}

	// 删除自定义主题：级联清理记录 / 提醒 / LastFired；内置主题不可删，其它数据保留。
	if err := d.AddCheckin(Checkin{ID: "bc1", ThemeID: "study", At: now, Value: 30}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddReminder(Reminder{ID: "br1", ThemeID: "study", Kind: ReminderDaily, Hour: 20, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	d.LastFired["br1"] = "2026-12-20"
	if d.DeleteTheme("study") {
		t.Error("内置主题不应可删除")
	}
	if !d.DeleteTheme("theme-1") {
		t.Fatal("DeleteTheme 自定义主题应成功")
	}
	if d.DeleteTheme("theme-1") {
		t.Error("已删除的主题再次删除应返回 false")
	}
	if len(d.CustomThemes) != 0 || len(d.Themes()) != 6 {
		t.Errorf("删除后主题数量不对: custom=%d all=%d", len(d.CustomThemes), len(d.Themes()))
	}
	if _, ok := d.Theme("theme-1"); ok {
		t.Error("删除后主题仍可查到")
	}
	if len(d.Checkins) != 1 || d.Checkins[0].ID != "bc1" {
		t.Errorf("删除自定义主题应只清它的打卡: %+v", d.Checkins)
	}
	if len(d.Reminders) != 1 || d.Reminders[0].ID != "br1" {
		t.Errorf("删除自定义主题应只清它的提醒: %+v", d.Reminders)
	}
	if _, ok := d.LastFired["cr1"]; ok {
		t.Error("删除自定义主题应清理它的 LastFired")
	}
	if d.LastFired["br1"] != "2026-12-20" {
		t.Error("内置主题的 LastFired 不应被清")
	}
	if len(d.CheckinsOn(now)) != 1 {
		t.Error("今日记录应只剩内置主题的 bc1")
	}
}

func TestCustomThemeLimit(t *testing.T) {
	d := NewEmptyState()
	for i := 0; i < maxCustomThemes; i++ {
		th := Theme{ID: fmt.Sprintf("custom-%d", i), Name: fmt.Sprintf("自定%d", i), IconKey: "star", ColorKey: "blue", Unit: "个", Target: 1}
		if err := d.AddCustomTheme(th); err != nil {
			t.Fatalf("添加第 %d 个自定义主题失败: %v", i+1, err)
		}
	}
	if len(d.CustomThemes) != maxCustomThemes {
		t.Fatalf("自定义主题数 = %d，期望 %d", len(d.CustomThemes), maxCustomThemes)
	}
	extra := Theme{ID: "custom-extra", Name: "超出上限", IconKey: "star", ColorKey: "blue", Unit: "个", Target: 1}
	if err := d.AddCustomTheme(extra); err == nil || !strings.Contains(err.Error(), "最多创建 12 个自定义主题") {
		t.Errorf("超出上限应报错，得到 %v", err)
	}
	if len(d.CustomThemes) != maxCustomThemes {
		t.Error("超出上限不应追加")
	}
}

func TestCustomThemePersistenceAndNormalization(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	d := NewEmptyState()
	if err := d.AddCustomTheme(Theme{ID: "theme-1", Name: "练字", Desc: "每天练字 20 分钟", IconKey: "heart", ColorKey: "pink", Unit: "页", Target: 20}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "theme-1", At: testNow(), Value: 6}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "theme-1", Kind: ReminderDaily, Hour: 9, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	if err := SaveState(path, d); err != nil {
		t.Fatalf("SaveState: %v", err)
	}
	got, found, err := LoadState(path)
	if err != nil || !found {
		t.Fatalf("LoadState: found=%v err=%v", found, err)
	}
	if len(got.CustomThemes) != 1 || got.CustomThemes[0] != d.CustomThemes[0] {
		t.Errorf("自定义主题往返不一致: %+v", got.CustomThemes)
	}
	if th, ok := got.Theme("theme-1"); !ok || th.IconKey != "heart" || th.ColorKey != "pink" {
		t.Errorf("加载后查不到自定义主题: ok=%v %+v", ok, th)
	}
	if len(got.Checkins) != 1 || got.Checkins[0].ThemeID != "theme-1" || len(got.Reminders) != 1 || got.Reminders[0].ThemeID != "theme-1" {
		t.Errorf("自定义主题的记录 / 提醒应保留: checkins=%+v reminders=%+v", got.Checkins, got.Reminders)
	}
	if err := got.AddCheckin(Checkin{ID: "c2", ThemeID: "theme-1", At: testNow().Add(time.Hour), Value: 7}); err != nil {
		t.Errorf("加载后应可继续为自定义主题打卡: %v", err)
	}

	// 坏自定义主题应被过滤，并且引用它的记录 / 提醒一并被清理。
	bad := `{
	  "version":1,
	  "customThemes":[
	    {"id":"bad-color","name":"坏颜色","iconKey":"star","colorKey":"nope","unit":"页","target":20},
	    {"id":"t-ok","name":"练字","desc":"","iconKey":"heart","colorKey":"pink","unit":"页","target":20},
	    {"id":"t-ok","name":"重复 ID","iconKey":"star","colorKey":"blue","unit":"个","target":1}
	  ],
	  "checkins":[
	    {"id":"c1","themeId":"bad-color","at":"2026-12-20T09:00:00+08:00","value":5},
	    {"id":"c2","themeId":"t-ok","at":"2026-12-20T10:00:00+08:00","value":6}
	  ],
	  "reminders":[
	    {"id":"r1","themeId":"bad-color","kind":"daily","hour":8,"minute":0,"enabled":true},
	    {"id":"r2","themeId":"t-ok","kind":"daily","hour":8,"minute":0,"enabled":true}
	  ]
	}`
	if err := os.WriteFile(path, []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	got, found, err = LoadState(path)
	if err != nil || !found {
		t.Fatalf("LoadState 坏自定义主题: found=%v err=%v", found, err)
	}
	if len(got.CustomThemes) != 1 || got.CustomThemes[0].ID != "t-ok" {
		t.Errorf("坏自定义主题未过滤干净: %+v", got.CustomThemes)
	}
	if len(got.Checkins) != 1 || got.Checkins[0].ID != "c2" {
		t.Errorf("引用坏主题的打卡未清理: %+v", got.Checkins)
	}
	if len(got.Reminders) != 1 || got.Reminders[0].ID != "r2" {
		t.Errorf("引用坏主题的提醒未清理: %+v", got.Reminders)
	}
}

func TestCustomThemeEditAndSort(t *testing.T) {
	d := NewEmptyState()
	for _, th := range []Theme{
		{ID: "theme-1", Name: "练字", Desc: "每天练字 20 分钟", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20},
		{ID: "theme-2", Name: "背单词", Desc: "背 20 个单词", IconKey: "book", ColorKey: "cyan", Unit: "个", Target: 20},
		{ID: "theme-3", Name: "早睡", Desc: "早点休息", IconKey: "calm", ColorKey: "violet", Unit: "分", Target: 30},
	} {
		if err := d.AddCustomTheme(th); err != nil {
			t.Fatalf("AddCustomTheme %s: %v", th.Name, err)
		}
	}
	now := testNow()
	if err := d.AddCheckin(Checkin{ID: "c1", ThemeID: "theme-1", At: now, Value: 6}); err != nil {
		t.Fatal(err)
	}
	if err := d.AddReminder(Reminder{ID: "r1", ThemeID: "theme-1", Kind: ReminderDaily, Hour: 21, Minute: 0, Enabled: true}); err != nil {
		t.Fatal(err)
	}

	// 原地修改：ID / 位置 / 关联的记录和提醒保留。
	upd := Theme{ID: "ignored", Name: " 练字进阶 ", Desc: " 每天练字 30 分钟 ", IconKey: "heart", ColorKey: "cyan", Unit: " 行 ", Target: 30}
	if err := d.UpdateCustomTheme("theme-1", upd); err != nil {
		t.Fatalf("UpdateCustomTheme: %v", err)
	}
	got, ok := d.Theme("theme-1")
	if !ok || got.ID != "theme-1" || got.Name != "练字进阶" || got.Desc != "每天练字 30 分钟" || got.Unit != "行" ||
		got.Target != 30 || got.IconKey != "heart" || got.ColorKey != "cyan" {
		t.Errorf("修改后主题不对: ok=%v %+v", ok, got)
	}
	if d.CustomThemes[0].ID != "theme-1" || len(d.CustomThemes) != 3 {
		t.Errorf("修改不应改变位置或数量: %+v", d.CustomThemes)
	}
	if len(d.Checkins) != 1 || d.Checkins[0].ThemeID != "theme-1" || len(d.Reminders) != 1 || d.Reminders[0].ThemeID != "theme-1" {
		t.Errorf("修改主题不应影响其记录 / 提醒: checkins=%+v reminders=%+v", d.Checkins, d.Reminders)
	}
	if series := BuildSeries(&d, "theme-1", now, TrendDay); series.Theme.Name != "练字进阶" || series.Theme.Unit != "行" || series.Total != 6 {
		t.Errorf("修改后统计未跟随: %+v", series)
	}
	// 同名检查：不能改成其它主题名字；保持自身名字可以保存。
	if err := d.UpdateCustomTheme("theme-1", Theme{Name: "背单词", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}); err == nil || !strings.Contains(err.Error(), "已有同名主题") {
		t.Errorf("改成其它主题同名应拒绝: %v", err)
	}
	if err := d.UpdateCustomTheme("theme-1", Theme{Name: "学习", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 20}); err == nil || !strings.Contains(err.Error(), "已有同名主题") {
		t.Errorf("改成内置主题同名应拒绝: %v", err)
	}
	keep := got
	keep.Desc = "保持名字只改说明"
	if err := d.UpdateCustomTheme("theme-1", keep); err != nil {
		t.Errorf("保持自身名字应可保存: %v", err)
	}
	if err := d.UpdateCustomTheme("theme-1", Theme{Name: "练字", Desc: strings.Repeat("长", 25), IconKey: "heart", ColorKey: "cyan", Unit: "行", Target: 30}); err == nil || !strings.Contains(err.Error(), "主题说明最多 24 个字") {
		t.Errorf("修改也应走完整校验: %v", err)
	}
	if err := d.UpdateCustomTheme("study", Theme{Name: "改名", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 1}); err == nil || !strings.Contains(err.Error(), "内置主题不可修改") {
		t.Errorf("内置主题不可修改: %v", err)
	}
	if err := d.UpdateCustomTheme("ghost", Theme{Name: "幽灵", IconKey: "star", ColorKey: "pink", Unit: "页", Target: 1}); err == nil || !strings.Contains(err.Error(), "主题不存在") {
		t.Errorf("不存在的主题应报错: %v", err)
	}
	if d.CustomThemes[0].Name != "练字进阶" {
		t.Errorf("失败的更新不应改动已有主题: %+v", d.CustomThemes[0])
	}

	// 排序：只在自定义主题之间上移 / 下移；前后边界、内置主题与非法 delta 返回 false。
	order := func() string {
		ids := make([]string, len(d.CustomThemes))
		for i, th := range d.CustomThemes {
			ids[i] = th.ID
		}
		return strings.Join(ids, ",")
	}
	if !d.MoveCustomTheme("theme-2", -1) || order() != "theme-2,theme-1,theme-3" {
		t.Errorf("theme-2 上移失败: %s", order())
	}
	if d.MoveCustomTheme("theme-2", -1) {
		t.Error("已在最前的主题不应再上移")
	}
	if d.MoveCustomTheme("theme-3", 1) {
		t.Error("已在最后的主题不应再下移")
	}
	if !d.MoveCustomTheme("theme-1", 1) || order() != "theme-2,theme-3,theme-1" {
		t.Errorf("theme-1 下移失败: %s", order())
	}
	if d.MoveCustomTheme("study", -1) || d.MoveCustomTheme("study", 1) {
		t.Error("内置主题不应参与自定义排序")
	}
	if d.MoveCustomTheme("theme-1", 0) || d.MoveCustomTheme("theme-1", 2) || d.MoveCustomTheme("ghost", -1) {
		t.Error("非法 delta 或不存在的主题应返回 false")
	}
	names := make([]string, 0, len(d.Themes()))
	for _, th := range d.Themes() {
		names = append(names, th.Name)
	}
	if strings.Join(names[6:], ",") != "背单词,早睡,练字进阶" {
		t.Errorf("Themes() 未跟随排序: %v", names[6:])
	}

	// 更新与排序结果应持久化。
	path := filepath.Join(t.TempDir(), "state.json")
	if err := SaveState(path, d); err != nil {
		t.Fatal(err)
	}
	loaded, found, err := LoadState(path)
	if err != nil || !found {
		t.Fatalf("LoadState: found=%v err=%v", found, err)
	}
	if len(loaded.CustomThemes) != 3 || loaded.CustomThemes[0].ID != "theme-2" || loaded.CustomThemes[2].ID != "theme-1" ||
		loaded.CustomThemes[2].Name != "练字进阶" || loaded.CustomThemes[2].Target != 30 {
		t.Errorf("更新 / 排序后的主题未正确往返: %+v", loaded.CustomThemes)
	}
}
