package ant_test

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/lishuangquan1987/mygo-antdesign/v2/ant"
	"github.com/lishuangquan1987/mygo-antdesign/v2/internal"
)

// TestUIUXSelectMultiClearHoverColorCSSEase：antd 6.7.2 的 .ant-select-clear
// 对 Select mode="multiple" 同样适用（select/style/index.js:48-82）：color 初始
// colorTextQuaternary、hover / focus-visible→colorIcon，transition color 200ms
// ease。本库 SelectMulti 的清除按钮此前只给子图标常量 IconColor
// (TextQuaternary)，无 hover 色、无过渡；旧探针 minSum 恒 609、req=false。
func TestUIUXSelectMultiClearHoverColorCSSEase(t *testing.T) {
	tags := ui.NewSignalFunc([]string{"北京"}, slices.Equal)
	tt := ui.NewTester(func() {
		ant.Apply(ant.Light())
		ant.SelectMulti(tags, []string{"北京", "上海"}, ant.AllowClear())
	}, 360, 140)
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	rect, ok := tt.Find(ant.CurrentLocale().ClearSelect)
	if !ok {
		t.Fatal("找不到 SelectMulti 的清除按钮")
	}
	minSum := func() int { return uploadMinRGBSum(tt.Image(), rect) }
	base := minSum()
	if tt.FrameRequested() {
		t.Fatal("静止 SelectMulti 不应请求帧")
	}
	if err := tt.Hover(ant.CurrentLocale().ClearSelect); err != nil {
		t.Fatalf("悬停清除按钮失败：%v", err)
	}
	if !tt.FrameRequested() {
		t.Fatal("SelectMulti 清除按钮 hover 应启动 200ms Colors 过渡")
	}
	early := minSum()
	tt.Advance(96 * time.Millisecond)
	mid := minSum()
	if !tt.FrameRequested() {
		t.Fatal("SelectMulti 清除按钮 hover 96ms 时应仍在 200ms 过渡中")
	}
	tt.Advance(104 * time.Millisecond)
	final := minSum()
	// 清除按钮自身 200ms Colors 已到终态；同一 hover 还触发触发器
	// 300ms 边框过渡（selectTriggerMotion），此刻窗口仍应请求帧。
	if !tt.FrameRequested() {
		t.Fatal("SelectMulti 清除按钮 200ms 已到终态，但触发器 300ms 边框过渡仍应请求帧")
	}
	tt.Advance(104 * time.Millisecond)
	if tt.FrameRequested() {
		t.Fatal("SelectMulti 触发器 300ms 边框过渡结束后应停帧")
	}
	if got := minSum(); got != final {
		t.Errorf("SelectMulti clear 300ms 后 minSum=%d，应保持在 200ms 终态 %d", got, final)
	}
	want128 := float64(internal.EaseCSS(0.64))
	got128 := (float64(base) - float64(mid)) / (float64(base) - float64(final))
	t.Logf("SelectMulti clear minSum: base=%d early=%d mid=%d final=%d progress(t128)=%.3f want EaseCSS(.64)=%.3f",
		base, early, mid, final, got128, want128)
	if early >= base || early < 560 {
		t.Errorf("SelectMulti clear hover 首帧 minSum=%d，应仅略低于基线 %d 而非无响应或跳到终态", early, base)
	}
	if mid <= final || mid >= base {
		t.Errorf("SelectMulti clear hover 96ms minSum=%d 已到终态 %d（应仍在中间色）", mid, final)
	}
	if inputMotionAbs(got128-want128) > 0.04 {
		t.Errorf("SelectMulti clear hover 96ms 进度=%.3f，want CSS ease %.3f", got128, want128)
	}
	if mid < 460 || mid > 540 || final > 510 {
		t.Errorf("SelectMulti clear minSum 中间/终态=%d/%d 不在预期区间", mid, final)
	}
	// 移出后原路淡回 colorTextQuaternary。
	tt.MoveTo(ui.Point{X: 2, Y: 130})
	tt.Advance(320 * time.Millisecond)
	if got := minSum(); got > base+15 {
		t.Errorf("SelectMulti clear 移出后 minSum=%d，应淡回基线约 %d", got, base)
	}
	if tt.FrameRequested() {
		t.Error("SelectMulti clear 移出 320ms 后应停帧")
	}
}
