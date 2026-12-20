package main

import (
	"bytes"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

const habitPhoneW, habitPhoneH = 390, 844

// 截图使用的固定时间（与验收时的日期一致，便于稳定复跑）。
func shotNow() time.Time {
	return time.Date(2026, 12, 20, 15, 30, 0, 0, testLoc)
}

// newHabitTestApp 构造使用演示数据的测试应用（不落盘、不启用真实计时器）。
func newHabitTestApp(t *testing.T, dark bool, data *AppData) (*HabitApp, *ui.Tester, *[]string) {
	t.Helper()
	var d AppData
	if data != nil {
		d = *data
	} else {
		d = DemoState(shotNow())
	}
	d.Dark = dark
	notified := &[]string{}
	app := newHabitAppWithData(d, "", shotNow, func(title, body string) {
		*notified = append(*notified, title+"|"+body)
	})
	app.autoRem = false
	tt := ui.NewTester(app.View, habitPhoneW, habitPhoneH)
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	return app, tt, notified
}

func settleHabit(tt *ui.Tester) {
	tt.Advance(450 * time.Millisecond)
	tt.Frame()
	tt.Advance(150 * time.Millisecond)
	tt.Frame()
}

func encodeTester(t *testing.T, tt *ui.Tester) []byte {
	t.Helper()
	img := tt.Image()
	if img == nil {
		t.Fatal("无渲染帧")
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("编码 PNG 失败: %v", err)
	}
	return buf.Bytes()
}

func writeShot(t *testing.T, dir, name string, tt *ui.Tester) {
	t.Helper()
	out := filepath.Join(dir, name+".png")
	if err := os.WriteFile(out, encodeTester(t, tt), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("已输出 %s", out)
}

// TestRenderHabitPages 把各页签与弹层渲染为 PNG 供人工目检：
//
//	$env:HABIT_MOBILE_SHOTS='.mygopreview/habit-shots1'; go test ./habit-mobile -run TestRenderHabitPages -count=1
func TestRenderHabitPages(t *testing.T) {
	dir := os.Getenv("HABIT_MOBILE_SHOTS")
	if dir == "" {
		t.Skip("HABIT_MOBILE_SHOTS 未设置")
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, dark := range []bool{false, true} {
		suffix := ""
		if dark {
			suffix = "-dark"
		}
		t.Run("light="+map[bool]string{false: "on", true: "off"}[dark], func(t *testing.T) {
			// 今日
			_, tt, _ := newHabitTestApp(t, dark, nil)
			writeShot(t, dir, "today"+suffix, tt)

			// 日历
			if err := tt.Click("日历"); err != nil {
				t.Fatalf("点击日历: %v", err)
			}
			tt.Frame()
			writeShot(t, dir, "calendar"+suffix, tt)

			// 趋势
			if err := tt.Click("趋势"); err != nil {
				t.Fatalf("点击趋势: %v", err)
			}
			tt.Frame()
			writeShot(t, dir, "trend"+suffix, tt)

			// 主题
			if err := tt.Click("主题"); err != nil {
				t.Fatalf("点击主题: %v", err)
			}
			tt.Frame()
			writeShot(t, dir, "themes"+suffix, tt)
		})
	}

	// 弹层：亮色下依次打开打卡面板、提醒面板（每天 / 每周 / 每月）。
	t.Run("sheets", func(t *testing.T) {
		app, tt, _ := newHabitTestApp(t, false, nil)
		app.OpenCheckin("study", time.Time{})
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "sheet-checkin", tt)
		app.CloseCheckin()
		tt.Frame()
		settleHabit(tt)

		app.OpenNewReminder("study")
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "sheet-reminder-daily", tt)
		app.remKind.Set(1)
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "sheet-reminder-weekly", tt)
		app.remKind.Set(2)
		app.remDay.Set(31)
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "sheet-reminder-monthly", tt)
		app.CloseReminder()
		tt.Frame()
		settleHabit(tt)

		app.OpenNewTheme()
		app.thIcon.Set(6)  // 星星
		app.thColor.Set(7) // 粉色
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "sheet-theme", tt)
		app.CloseTheme()
		tt.Frame()
		settleHabit(tt)
	})

	// 到点提醒的应用内提示条。
	t.Run("notice", func(t *testing.T) {
		d := NewEmptyState()
		if err := d.AddReminder(Reminder{ID: "r-due", ThemeID: "study", Kind: ReminderDaily, Hour: 15, Minute: 30, Enabled: true}); err != nil {
			t.Fatal(err)
		}
		app, tt, _ := newHabitTestApp(t, false, &d)
		app.CheckReminders(shotNow())
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "today-notice", tt)
	})

	// 较小屏幕（360×740）：检查页签与两个底部面板在较矮视口下不被裁切。
	t.Run("compact", func(t *testing.T) {
		d := DemoState(shotNow())
		app := newHabitAppWithData(d, "", shotNow, nil)
		app.autoRem = false
		tt := ui.NewTester(app.View, 360, 740)
		tt.SetLocale("zh-Hans")
		tt.Frame()
		tt.Frame()
		writeShot(t, dir, "compact-today", tt)
		if err := tt.Click("日历"); err != nil {
			t.Fatalf("小屏点击日历: %v", err)
		}
		tt.Frame()
		writeShot(t, dir, "compact-calendar", tt)
		if err := tt.Click("主题"); err != nil {
			t.Fatalf("小屏点击主题: %v", err)
		}
		tt.Frame()
		app.OpenNewReminder("study")
		app.remKind.Set(1)
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "compact-reminder-weekly", tt)
		app.CloseReminder()
		tt.Frame()
		settleHabit(tt)
		app.OpenCheckin("study", time.Time{})
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "compact-checkin", tt)
		app.CloseCheckin()
		tt.Frame()
		settleHabit(tt)
		app.OpenNewTheme()
		tt.Frame()
		settleHabit(tt)
		writeShot(t, dir, "compact-theme", tt)
	})
}
