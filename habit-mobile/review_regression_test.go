package main

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// countSaturatedPixels 统计矩形内高饱和（彩色）像素数，用于验证相邻月选中日的
// 主题标记确实有颜色，而不是白字画在白底上。
func countSaturatedPixels(img *image.RGBA, b ui.Rect) int {
	if img == nil {
		return 0
	}
	n := 0
	for y := int(b.Y + b.H/2); y < int(b.Y+b.H); y++ {
		for x := int(b.X); x < int(b.X+b.W); x++ {
			if x < 0 || y < 0 || x >= img.Bounds().Dx() || y >= img.Bounds().Dy() {
				continue
			}
			px := img.RGBAAt(x, y)
			hi, lo := int(px.R), int(px.R)
			for _, v := range []int{int(px.G), int(px.B)} {
				if v > hi {
					hi = v
				}
				if v < lo {
					lo = v
				}
			}
			// 排除接近白 / 灰的标题与辅助色；只看明显带色相的主题标记。
			if hi-lo > 55 && lo < 220 {
				n++
			}
		}
	}
	return n
}

// 跨月方向键：可见月份切换后焦点必须落到新月份的日期格（不能被整页重建丢掉），
// 再次反向跨月同样保持焦点；选中日（旧月份）的相邻月格主题标记必须可见。
func TestHabitCalendarKeyboardCrossMonthFocus(t *testing.T) {
	app, tt, _ := newHabitTestApp(t, false, nil)
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()

	dec31 := time.Date(2026, 12, 31, 0, 0, 0, 0, testLoc)
	jan1 := time.Date(2027, 1, 1, 0, 0, 0, 0, testLoc)
	dec31Label := app.calendarDayAria(dec31)
	jan1Label := app.calendarDayAria(jan1)
	if err := tt.Focus(dec31Label); err != nil {
		scrollHabitTo(t, tt, dec31Label)
		if err2 := tt.Focus(dec31Label); err2 != nil {
			t.Fatalf("聚焦 12/31 失败: %v（滚动后: %v）", err, err2)
		}
	}
	tt.Frame()
	// 先把选中日切到 12/31：跨月后它会作为 1 月网格第一行的相邻月灰格出现，
	// 便于验证「旧月份选中日」的标记配色。
	if err := tt.Click(dec31Label); err != nil {
		t.Fatalf("选中 12/31 失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	if !sameDay(app.selDay.Get(), dec31) {
		t.Fatalf("选中后 selDay = %v, want 12/31", app.selDay.Get())
	}
	if err := tt.Focus(dec31Label); err != nil {
		t.Fatalf("重新聚焦 12/31 失败: %v", err)
	}
	tt.Frame()
	tt.Key(0, ui.KeyRight)
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()

	if !sameMonth(app.calMonth.Get(), jan1) {
		t.Fatalf("Right 后 calMonth = %v, want 2027-01", app.calMonth.Get())
	}
	if !sameDay(app.selDay.Get(), dec31) {
		t.Errorf("仅移动焦点不应改变选中日，selDay = %v, want 12/31", app.selDay.Get())
	}
	if !tt.HasText("2027年1月") {
		t.Errorf("Right 后头部未显示 2027年1月")
	}
	if !tt.Focused(jan1Label) {
		t.Errorf("跨月 Right 后焦点应落在 %q（旧实现整页重建后焦点丢失）", jan1Label)
	}

	// 选中日 12/31 此时是 1 月网格第一行的相邻月格：其主题标记必须是可见的彩色，
	// 不能因为在 selDay 中而写成白字（白底不可见）。
	info, ok := tt.AccessByRole(ui.RoleButton, dec31Label)
	if !ok {
		t.Fatalf("1 月网格中找不到相邻月的选中日 12/31（%q）", dec31Label)
	}
	tt.Frame()
	img := tt.Image()
	if n := countSaturatedPixels(img, info.Bounds); n < 20 {
		t.Errorf("相邻月选中日 12/31 格下半部彩色像素 = %d，期望 >= 20（此前白字白底不可见）", n)
	}

	// 反向跨月：从 1/1 按 Left 回 12/31，焦点应回到目标格，月份回到 12 月。
	tt.Key(0, ui.KeyLeft)
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
	tt.Frame()
	if !sameMonth(app.calMonth.Get(), dec31) {
		t.Errorf("Left 后 calMonth = %v, want 2026-12", app.calMonth.Get())
	}
	if !tt.Focused(dec31Label) {
		t.Errorf("跨月 Left 后焦点应回到 %q", dec31Label)
	}
	if !tt.HasText("2026年12月") {
		t.Errorf("Left 后头部未回到 2026年12月")
	}
}

// 关键图标按钮 / 导航栏切换 / 补记与底部面板动作的触控高度不能被 ButtonSize(Small)
// 缩到 27px：须至少达到 antd-mobile middle ≈ 38px（导航切换保持旧 44px）。
func TestHabitCriticalButtonsTouchHeights(t *testing.T) {
	_, tt, _ := newHabitTestApp(t, false, nil)
	height := func(label string) float32 {
		t.Helper()
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("找不到按钮 %q", label)
		}
		return info.Bounds.H
	}
	if h := height("切换深浅主题"); h < 43 {
		t.Errorf("导航栏深浅切换高度 = %.1f，期望 >= 44（旧实现 44）", h)
	}
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	for _, label := range []string{"上个月", "下个月"} {
		if h := height(label); h < 36 {
			t.Errorf("日历导航 %q 高度 = %.1f，期望 >= 36（旧 32，Button small 只有 27）", label, h)
		}
	}
	if err := tt.Click("今日"); err != nil {
		t.Fatalf("点击今日失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	if err := tt.Click("打卡：学习"); err != nil {
		t.Fatalf("打开打卡面板失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	for _, label := range []string{"关闭打卡面板", "前一天", "后一天", "取消打卡", "保存打卡"} {
		if h := height(label); h < 36 {
			t.Errorf("打卡面板 %q 高度 = %.1f，期望 >= 36", label, h)
		}
	}
}

// 日历选日后的编辑 / 删除图标按钮同样不低于 36px 高（旧 32px）。
func TestHabitCalendarRecordIconButtonsTouchHeights(t *testing.T) {
	_, tt, _ := newHabitTestApp(t, false, nil)
	if err := tt.Click("日历"); err != nil {
		t.Fatalf("点击日历失败: %v", err)
	}
	settleHabit(tt)
	tt.Frame()
	for _, label := range []string{"编辑打卡：阅读 14:40", "删除打卡：阅读 20页"} {
		info, ok := tt.AccessByRole(ui.RoleButton, label)
		if !ok {
			t.Fatalf("找不到日历记录图标按钮 %q", label)
		}
		if info.Bounds.H < 36 {
			t.Errorf("%q 高度 = %.1f，期望 >= 36", label, info.Bounds.H)
		}
	}
}
