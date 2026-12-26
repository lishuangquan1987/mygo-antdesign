package antmobile

import (
	"bytes"
	"testing"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// runMobileMotionActivation 验证一次移动端状态切换确实驱动 MyGo 帧循环：
// 切换后 Animating/FrameRequested 为真，100ms 时画面已离开初态但仍未停稳，
// 最终停帧且终态不同于初态。此测试针对 Round119 复核过的 CSS transition
// 对应控件；Round121/122 的 Button 假覆盖教训说明不能只凭 Animate 存在。
func runMobileMotionActivation(t *testing.T, tt *ui.Tester, trigger func()) {
	t.Helper()
	defer tt.Close()
	tt.SetLocale("zh-Hans")
	tt.Frame()
	tt.Frame()
	before := append([]byte(nil), tt.Image().Pix...)
	trigger()
	tt.Frame()
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("状态切换应启动 MyGo 过渡动画")
	}
	tt.Advance(100 * time.Millisecond)
	tt.Frame()
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("状态切换 100ms 后画面尚未离开初态")
	}
	if !tt.Animating() || !tt.FrameRequested() {
		t.Fatal("状态切换 100ms 时应仍在过渡中")
	}
	for i := 0; i < 10 && tt.FrameRequested(); i++ {
		tt.Advance(100 * time.Millisecond)
		tt.Frame()
	}
	if tt.Animating() || tt.FrameRequested() {
		t.Fatal("状态过渡超过预期仍未停稳")
	}
	if bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("状态过渡停稳后画面应与初态不同")
	}
}

// TestUIUXMobileStateMotionActivation 覆盖 antd-mobile 5.43 的所有本地实际
// 可触发 transition：Collapse 箭头 rotate 300ms ease；Switch 轨道/内层/
// 文字/把手 200ms；Segmented 文字/thumb 300ms；ProgressBar width 300ms；
// ProgressCircle dashoffset 350ms；Rate 星色 300ms。
func TestUIUXMobileStateMotionActivation(t *testing.T) {
	t.Run("Collapse", func(t *testing.T) {
		active := ui.NewSignal(-1)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Padding(16)).Children(func() {
				Collapse(active, []CollapseItem{{
					Title:   "高级",
					Content: func() { ui.Text("内容") },
				}})
			})
		}, 390, 220)
		runMobileMotionActivation(t, tt, func() { active.Set(0) })
	})
	t.Run("Switch", func(t *testing.T) {
		on := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Padding(16)).Children(func() { Switch(on) })
		}, 390, 160)
		runMobileMotionActivation(t, tt, func() { on.Set(true) })
	})
	t.Run("Segmented", func(t *testing.T) {
		selected := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Padding(16)).Children(func() {
				Segmented(selected, []string{"日", "周", "月"})
			})
		}, 390, 160)
		runMobileMotionActivation(t, tt, func() { selected.Set(1) })
	})
	t.Run("Progress", func(t *testing.T) {
		bar := ui.NewSignal[float32](10)
		circle := ui.NewSignal[float32](10)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Padding(16)).Children(func() {
				ProgressBar(bar)
				ProgressCircle(circle)
			})
		}, 390, 220)
		runMobileMotionActivation(t, tt, func() {
			bar.Set(80)
			circle.Set(80)
		})
	})
	t.Run("Rate", func(t *testing.T) {
		value := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			Apply(Light())
			ui.Column().Style(s.Padding(16)).Children(func() { Rate(value) })
		}, 390, 160)
		runMobileMotionActivation(t, tt, func() { value.Set(3) })
	})
}
